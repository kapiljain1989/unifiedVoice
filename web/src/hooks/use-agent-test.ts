"use client";

import { useCallback, useRef, useState } from "react";
import { getAccessToken } from "@/lib/api/client";
import { useAgentCanvasStore } from "@/stores/agent-canvas-store";

interface AgentTestMessage {
  type: string;
  text?: string;
  token?: string;
  session_id?: string;
  agent_name?: string;
  version?: number;
  tool_name?: string;
  call_id?: string;
  duration_ms?: number;
  status?: string;
  turn_count?: number;
  end_reason?: string;
  code?: string;
  message?: string;
  node_id?: string;
  node_type?: string;
  event?: string;
}

interface TranscriptEntry {
  role: "user" | "agent" | "system";
  text: string;
  isPartial?: boolean;
}

interface AgentTestState {
  isConnected: boolean;
  isRecording: boolean;
  isSpeaking: boolean;
  sessionId: string;
  agentName: string;
  transcript: TranscriptEntry[];
  error: string | null;
}

export function useAgentTest(agentId: string, version?: number) {
  const [state, setState] = useState<AgentTestState>({
    isConnected: false,
    isRecording: false,
    isSpeaking: false,
    sessionId: "",
    agentName: "",
    transcript: [],
    error: null,
  });

  const wsRef = useRef<WebSocket | null>(null);
  const mediaStreamRef = useRef<MediaStream | null>(null);
  const processorRef = useRef<ScriptProcessorNode | null>(null);
  const captureCtxRef = useRef<AudioContext | null>(null);
  const playbackCtxRef = useRef<AudioContext | null>(null);
  const audioQueueRef = useRef<ArrayBuffer[]>([]);
  const isPlayingRef = useRef(false);

  const playNextChunk = useCallback(() => {
    const ctx = playbackCtxRef.current;
    if (!ctx || audioQueueRef.current.length === 0) {
      isPlayingRef.current = false;
      setState((prev) => ({ ...prev, isSpeaking: false }));
      return;
    }

    if (ctx.state === "suspended") {
      ctx.resume().then(playNextChunk);
      return;
    }

    isPlayingRef.current = true;
    setState((prev) => ({ ...prev, isSpeaking: true }));

    const chunk = audioQueueRef.current.shift()!;
    const int16 = new Int16Array(chunk);
    const float32 = new Float32Array(int16.length);
    for (let i = 0; i < int16.length; i++) {
      float32[i] = int16[i] / 32768;
    }

    const buffer = ctx.createBuffer(1, float32.length, 16000);
    buffer.copyToChannel(float32, 0);
    const source = ctx.createBufferSource();
    source.buffer = buffer;
    source.connect(ctx.destination);
    source.onended = playNextChunk;
    source.start();
  }, []);

  const stopPlayback = useCallback(() => {
    audioQueueRef.current = [];
    isPlayingRef.current = false;
    setState((prev) => ({ ...prev, isSpeaking: false }));
  }, []);

  const startAudioCapture = useCallback(
    (stream: MediaStream, ws: WebSocket, audioContext: AudioContext) => {
      const source = audioContext.createMediaStreamSource(stream);
      const processor = audioContext.createScriptProcessor(4096, 1, 1);
      processorRef.current = processor;

      processor.onaudioprocess = (e) => {
        if (ws.readyState !== WebSocket.OPEN) return;
        const float32 = e.inputBuffer.getChannelData(0);
        const int16 = new Int16Array(float32.length);
        for (let i = 0; i < float32.length; i++) {
          const s = Math.max(-1, Math.min(1, float32[i]));
          int16[i] = s < 0 ? s * 0x8000 : s * 0x7fff;
        }
        ws.send(int16.buffer);
      };

      source.connect(processor);
      processor.connect(audioContext.destination);
    },
    []
  );

  const setupWebSocket = useCallback(
    (stream: MediaStream | null) => {
      const token = getAccessToken();
      if (!token) {
        setState((prev) => ({ ...prev, error: "Not authenticated" }));
        if (stream) stream.getTracks().forEach((t) => t.stop());
        return;
      }

      const wsBase =
        process.env.NEXT_PUBLIC_AGENT_ENGINE_WS_URL ||
        `${window.location.protocol === "https:" ? "wss:" : "ws:"}//${window.location.host}`;
      const versionParam = version ? `&version=${version}` : "";
      const wsUrl = `${wsBase}/v1/agents/${agentId}/connect?token=${token}${versionParam}`;

      const ws = new WebSocket(wsUrl);
      wsRef.current = ws;
      ws.binaryType = "arraybuffer";

      let captureCtx: AudioContext | null = null;

      ws.onopen = () => {
        setState((prev) => ({ ...prev, isConnected: true }));
      };

      ws.onmessage = (event) => {
        if (event.data instanceof ArrayBuffer) {
          audioQueueRef.current.push(event.data);
          if (!isPlayingRef.current) {
            playNextChunk();
          }
          return;
        }

        const msg: AgentTestMessage = JSON.parse(event.data);

        switch (msg.type) {
          case "session_started":
            setState((prev) => ({
              ...prev,
              sessionId: msg.session_id ?? "",
              agentName: msg.agent_name ?? "",
              isRecording: !!stream,
            }));
            if (stream) {
              captureCtx = new AudioContext({ sampleRate: 16000 });
              captureCtxRef.current = captureCtx;
              if (captureCtx.state === "suspended") {
                captureCtx.resume();
              }
              startAudioCapture(stream, ws, captureCtx);
            }
            break;

          case "partial":
            setState((prev) => {
              const t = [...prev.transcript];
              const last = t[t.length - 1];
              if (last?.role === "user" && last.isPartial) {
                t[t.length - 1] = {
                  role: "user",
                  text: msg.text ?? "",
                  isPartial: true,
                };
              } else {
                t.push({
                  role: "user",
                  text: msg.text ?? "",
                  isPartial: true,
                });
              }
              return { ...prev, transcript: t };
            });
            break;

          case "transcript_final":
          case "stt_final":
            setState((prev) => {
              const t = [...prev.transcript];
              const last = t[t.length - 1];
              if (last?.role === "user" && last.isPartial) {
                t[t.length - 1] = { role: "user", text: msg.text ?? "" };
              } else {
                t.push({ role: "user", text: msg.text ?? "" });
              }
              return { ...prev, transcript: t };
            });
            break;

          case "llm_token":
            setState((prev) => {
              const t = [...prev.transcript];
              const last = t[t.length - 1];
              if (last?.role === "agent" && last.isPartial) {
                t[t.length - 1] = {
                  role: "agent",
                  text: last.text + (msg.token ?? ""),
                  isPartial: true,
                };
              } else {
                t.push({
                  role: "agent",
                  text: msg.token ?? "",
                  isPartial: true,
                });
              }
              return { ...prev, transcript: t };
            });
            break;

          case "tts_start":
            setState((prev) => ({ ...prev, isSpeaking: true }));
            break;

          case "tts_end":
            setState((prev) => {
              const t = [...prev.transcript];
              const last = t[t.length - 1];
              if (last?.role === "agent" && last.isPartial) {
                t[t.length - 1] = { ...last, isPartial: false };
              }
              return { ...prev, transcript: t };
            });
            break;

          case "tts_stop":
            stopPlayback();
            break;

          case "tool_call_start":
            setState((prev) => ({
              ...prev,
              transcript: [
                ...prev.transcript,
                {
                  role: "system" as const,
                  text: `Calling tool: ${msg.tool_name}`,
                },
              ],
            }));
            break;

          case "tool_call_end":
            setState((prev) => ({
              ...prev,
              transcript: [
                ...prev.transcript,
                {
                  role: "system" as const,
                  text: `Tool ${msg.call_id} ${msg.status} (${msg.duration_ms}ms)`,
                },
              ],
            }));
            break;

          case "session_end":
            setState((prev) => ({
              ...prev,
              isConnected: false,
              isRecording: false,
              isSpeaking: false,
            }));
            useAgentCanvasStore.getState().clearTrace();
            break;

          case "trace":
            useAgentCanvasStore.getState().pushTraceEvent({
              nodeId: msg.node_id ?? "",
              nodeType: msg.node_type ?? "",
              event: msg.event ?? "",
              durationMs: msg.duration_ms,
              timestamp: Date.now(),
            });
            break;

          case "error":
            setState((prev) => ({
              ...prev,
              error: msg.message ?? "Unknown error",
            }));
            break;
        }
      };

      ws.onerror = () => {
        setState((prev) => ({
          ...prev,
          error: "WebSocket connection failed",
          isConnected: false,
          isRecording: false,
        }));
      };

      ws.onclose = () => {
        setState((prev) => ({
          ...prev,
          isConnected: false,
          isRecording: false,
          isSpeaking: false,
        }));
      };
    },
    [agentId, version, startAudioCapture, playNextChunk, stopPlayback]
  );

  const connect = useCallback(
    async (withMic = true) => {
      try {
        useAgentCanvasStore.getState().clearTrace();
        setState((prev) => ({
          ...prev,
          error: null,
          transcript: [],
          sessionId: "",
        }));

        const playbackCtx = new AudioContext({ sampleRate: 16000 });
        playbackCtxRef.current = playbackCtx;
        if (playbackCtx.state === "suspended") {
          await playbackCtx.resume();
        }

        let stream: MediaStream | null = null;
        if (withMic) {
          try {
            stream = await navigator.mediaDevices.getUserMedia({
              audio: {
                sampleRate: 16000,
                channelCount: 1,
                echoCancellation: true,
              },
            });
            mediaStreamRef.current = stream;
          } catch {
            // Mic denied — continue in text-only mode
          }
        }

        setupWebSocket(stream);
      } catch (err) {
        const message =
          err instanceof Error ? err.message : "Failed to connect";
        setState((prev) => ({ ...prev, error: message }));
      }
    },
    [setupWebSocket]
  );

  const sendText = useCallback((text: string) => {
    const ws = wsRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) return;
    ws.send(JSON.stringify({ type: "text_input", text }));
  }, []);

  const disconnect = useCallback(() => {
    stopPlayback();
    if (processorRef.current) {
      processorRef.current.disconnect();
      processorRef.current = null;
    }
    if (captureCtxRef.current) {
      captureCtxRef.current.close();
      captureCtxRef.current = null;
    }
    if (playbackCtxRef.current) {
      playbackCtxRef.current.close();
      playbackCtxRef.current = null;
    }
    if (mediaStreamRef.current) {
      mediaStreamRef.current.getTracks().forEach((t) => t.stop());
      mediaStreamRef.current = null;
    }
    useAgentCanvasStore.getState().clearTrace();
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: "end_session" }));
      wsRef.current.close();
      wsRef.current = null;
    }
    setState((prev) => ({
      ...prev,
      isConnected: false,
      isRecording: false,
      isSpeaking: false,
    }));
  }, [stopPlayback]);

  return {
    ...state,
    connect,
    disconnect,
    sendText,
  };
}
