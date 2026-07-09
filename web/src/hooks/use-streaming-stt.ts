"use client";

import { useCallback, useRef, useState } from "react";
import { getAccessToken } from "@/lib/api/client";

interface TranscriptSegment {
  text: string;
  is_final: boolean;
  start_ms?: number;
  end_ms?: number;
  confidence?: number;
  speaker_id?: string;
}

interface StreamingState {
  isConnected: boolean;
  isRecording: boolean;
  sessionId: string;
  partial: string;
  segments: TranscriptSegment[];
  error: string | null;
}

export function useStreamingSTT() {
  const [state, setState] = useState<StreamingState>({
    isConnected: false,
    isRecording: false,
    sessionId: "",
    partial: "",
    segments: [],
    error: null,
  });

  const wsRef = useRef<WebSocket | null>(null);
  const mediaStreamRef = useRef<MediaStream | null>(null);
  const processorRef = useRef<ScriptProcessorNode | null>(null);
  const audioContextRef = useRef<AudioContext | null>(null);

  const startAudioCapture = useCallback((stream: MediaStream, ws: WebSocket, audioContext: AudioContext) => {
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
  }, []);

  const connect = useCallback(async (language: string = "auto") => {
    try {
      setState((prev) => ({ ...prev, error: null, segments: [], partial: "" }));

      const stream = await navigator.mediaDevices.getUserMedia({
        audio: { sampleRate: 16000, channelCount: 1, echoCancellation: true },
      });
      mediaStreamRef.current = stream;

      // Create AudioContext during user gesture to avoid suspension
      const audioContext = new AudioContext({ sampleRate: 16000 });
      audioContextRef.current = audioContext;
      if (audioContext.state === "suspended") {
        await audioContext.resume();
      }

      const token = getAccessToken();
      if (!token) {
        setState((prev) => ({ ...prev, error: "Not authenticated" }));
        stream.getTracks().forEach((t) => t.stop());
        audioContext.close();
        return;
      }

      const wsUrl =
        (process.env.NEXT_PUBLIC_STREAMING_STT_WS_URL || "ws://localhost") +
        `/v1/stream/stt?token=${token}`;

      const ws = new WebSocket(wsUrl);
      wsRef.current = ws;

      ws.onopen = () => {
        setState((prev) => ({ ...prev, isConnected: true }));
        ws.send(JSON.stringify({ language, sample_rate: 16000, encoding: "pcm_s16le" }));
      };

      ws.onmessage = (event) => {
        const msg = JSON.parse(event.data);

        switch (msg.type) {
          case "session_started":
            setState((prev) => ({
              ...prev,
              sessionId: msg.session_id,
              isRecording: true,
            }));
            startAudioCapture(stream, ws, audioContext);
            break;

          case "partial":
            setState((prev) => ({ ...prev, partial: msg.text || "" }));
            break;

          case "final":
            setState((prev) => ({
              ...prev,
              partial: "",
              segments: [
                ...prev.segments,
                {
                  text: msg.text,
                  is_final: true,
                  start_ms: msg.start_ms,
                  end_ms: msg.end_ms,
                  confidence: msg.confidence,
                  speaker_id: msg.speaker_id,
                },
              ],
            }));
            break;

          case "session_end":
            setState((prev) => ({
              ...prev,
              isConnected: false,
              isRecording: false,
            }));
            break;

          case "error":
            setState((prev) => ({
              ...prev,
              error: msg.message || "Streaming error",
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
        }));
      };
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to access microphone";
      setState((prev) => ({ ...prev, error: message }));
    }
  }, [startAudioCapture]);

  const disconnect = useCallback(() => {
    if (processorRef.current) {
      processorRef.current.disconnect();
      processorRef.current = null;
    }
    if (audioContextRef.current) {
      audioContextRef.current.close();
      audioContextRef.current = null;
    }
    if (mediaStreamRef.current) {
      mediaStreamRef.current.getTracks().forEach((t) => t.stop());
      mediaStreamRef.current = null;
    }
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: "end_of_stream" }));
      wsRef.current.close();
      wsRef.current = null;
    }
    setState((prev) => ({
      ...prev,
      isConnected: false,
      isRecording: false,
    }));
  }, []);

  return {
    ...state,
    connect,
    disconnect,
  };
}
