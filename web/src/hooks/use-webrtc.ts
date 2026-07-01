"use client";

import { useState, useRef, useCallback, useEffect } from "react";
import apiClient from "@/lib/api/client";
import type { CallState } from "@/lib/api/console-types";

export interface RTCStats {
  rtt: number;
  jitter: number;
  packetsLost: number;
  audioLevel: number;
  remoteAudioLevel: number;
  codec: string;
  bytesReceived: number;
  bytesSent: number;
}

export interface UseWebRTCReturn {
  callState: CallState;
  callId: string;
  dial: (number: string, agentId?: string) => Promise<void>;
  bridge: (siprecCallId: string, agentId?: string) => Promise<void>;
  answer: (callId: string) => Promise<void>;
  hangup: () => void;
  mute: () => void;
  unmute: () => void;
  isMuted: boolean;
  sendDTMF: (digit: string) => void;
  stats: RTCStats;
  error: string | null;
}

const defaultStats: RTCStats = {
  rtt: 0, jitter: 0, packetsLost: 0,
  audioLevel: 0, remoteAudioLevel: 0,
  codec: "", bytesReceived: 0, bytesSent: 0,
};

const GW = "/gateway";

export function useWebRTC(): UseWebRTCReturn {
  const [callState, setCallState] = useState<CallState>("idle");
  const [callId, setCallId] = useState("");
  const [isMuted, setIsMuted] = useState(false);
  const [stats, setStats] = useState<RTCStats>(defaultStats);
  const [error, setError] = useState<string | null>(null);

  const pcRef = useRef<RTCPeerConnection | null>(null);
  const localStreamRef = useRef<MediaStream | null>(null);
  const remoteAudioRef = useRef<HTMLAudioElement | null>(null);
  const statsIntervalRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const dtmfSenderRef = useRef<RTCDTMFSender | null>(null);

  useEffect(() => {
    if (!remoteAudioRef.current) {
      const audio = document.createElement("audio");
      audio.autoplay = true;
      audio.style.display = "none";
      document.body.appendChild(audio);
      remoteAudioRef.current = audio;
    }
    return () => {
      if (remoteAudioRef.current) {
        remoteAudioRef.current.remove();
        remoteAudioRef.current = null;
      }
    };
  }, []);

  const cleanup = useCallback(() => {
    if (statsIntervalRef.current) {
      clearInterval(statsIntervalRef.current);
      statsIntervalRef.current = null;
    }
    if (localStreamRef.current) {
      localStreamRef.current.getTracks().forEach(t => t.stop());
      localStreamRef.current = null;
    }
    if (pcRef.current) {
      pcRef.current.close();
      pcRef.current = null;
    }
    dtmfSenderRef.current = null;
    setStats(defaultStats);
  }, []);

  const collectStats = useCallback(async () => {
    const pc = pcRef.current;
    if (!pc) return;

    try {
      const report = await pc.getStats();
      let rtt = 0, jitter = 0, packetsLost = 0;
      let audioLevel = 0, remoteAudioLevel = 0;
      let codec = "", bytesReceived = 0, bytesSent = 0;

      report.forEach(stat => {
        if (stat.type === "candidate-pair" && stat.state === "succeeded") {
          rtt = stat.currentRoundTripTime ? stat.currentRoundTripTime * 1000 : 0;
        }
        if (stat.type === "inbound-rtp" && stat.kind === "audio") {
          jitter = stat.jitter ? stat.jitter * 1000 : 0;
          packetsLost = stat.packetsLost || 0;
          bytesReceived = stat.bytesReceived || 0;
          remoteAudioLevel = stat.audioLevel ? stat.audioLevel * 100 : 0;
        }
        if (stat.type === "outbound-rtp" && stat.kind === "audio") {
          bytesSent = stat.bytesSent || 0;
        }
        if (stat.type === "codec" && stat.mimeType?.includes("opus")) {
          codec = stat.mimeType;
        }
        if (stat.type === "media-source" && stat.kind === "audio") {
          audioLevel = stat.audioLevel ? stat.audioLevel * 100 : 0;
        }
      });

      setStats({ rtt, jitter, packetsLost, audioLevel, remoteAudioLevel, codec, bytesReceived, bytesSent });
    } catch {
      // stats collection is best-effort
    }
  }, []);

  const dial = useCallback(async (target: string, agentId?: string) => {
    setError(null);
    setCallState("dialing");

    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      localStreamRef.current = stream;

      const pc = new RTCPeerConnection({
        iceServers: [{ urls: "stun:stun.l.google.com:19302" }],
      });
      pcRef.current = pc;

      const audioTrack = stream.getAudioTracks()[0];
      const sender = pc.addTrack(audioTrack, stream);
      dtmfSenderRef.current = sender.dtmf || null;

      pc.ontrack = (event) => {
        if (remoteAudioRef.current && event.streams[0]) {
          remoteAudioRef.current.srcObject = event.streams[0];
        }
      };

      pc.oniceconnectionstatechange = () => {
        if (pc.iceConnectionState === "connected") {
          setCallState("connected");
        } else if (["failed", "disconnected", "closed"].includes(pc.iceConnectionState)) {
          setCallState("disconnected");
          cleanup();
        }
      };

      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);

      await new Promise<void>((resolve) => {
        if (pc.iceGatheringState === "complete") { resolve(); return; }
        pc.onicegatheringstatechange = () => {
          if (pc.iceGatheringState === "complete") resolve();
        };
        setTimeout(resolve, 3000);
      });

      const res = await apiClient.post<{ call_id: string; sdp: string; type: string }>(
        `${GW}/api/webrtc/offer`,
        {
          sdp: pc.localDescription?.sdp,
          type: pc.localDescription?.type,
          agent_id: agentId || "console",
          target,
        },
      );

      setCallId(res.data.call_id);

      await pc.setRemoteDescription({
        type: res.data.type as RTCSdpType,
        sdp: res.data.sdp,
      });

      statsIntervalRef.current = setInterval(collectStats, 2000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Call failed");
      setCallState("idle");
      cleanup();
    }
  }, [cleanup, collectStats]);

  const bridge = useCallback(async (siprecCallId: string, agentId?: string) => {
    setError(null);
    setCallState("dialing");

    try {
      if (!navigator.mediaDevices?.getUserMedia) {
        throw new Error("Microphone access requires HTTPS or localhost.");
      }

      const stream = await navigator.mediaDevices.getUserMedia({
        audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true },
      });
      localStreamRef.current = stream;

      const pc = new RTCPeerConnection({
        iceServers: [{ urls: "stun:stun.l.google.com:19302" }],
      });
      pcRef.current = pc;

      const audioTrack = stream.getAudioTracks()[0];
      pc.addTrack(audioTrack, stream);

      pc.ontrack = (event) => {
        if (remoteAudioRef.current && event.streams[0]) {
          remoteAudioRef.current.srcObject = event.streams[0];
        }
      };

      pc.oniceconnectionstatechange = () => {
        if (pc.iceConnectionState === "connected") {
          setCallState("connected");
        } else if (["failed", "disconnected", "closed"].includes(pc.iceConnectionState)) {
          setCallState("disconnected");
          cleanup();
        }
      };

      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);

      await new Promise<void>((resolve) => {
        if (pc.iceGatheringState === "complete") { resolve(); return; }
        pc.onicegatheringstatechange = () => {
          if (pc.iceGatheringState === "complete") resolve();
        };
        setTimeout(resolve, 3000);
      });

      const res = await apiClient.post<{ call_id: string; sdp: string; type: string }>(
        `${GW}/api/webrtc/bridge`,
        {
          sdp: pc.localDescription?.sdp,
          type: pc.localDescription?.type,
          agent_id: agentId || "console",
          siprec_call_id: siprecCallId,
        },
      );

      setCallId(res.data.call_id);

      await pc.setRemoteDescription({
        type: res.data.type as RTCSdpType,
        sdp: res.data.sdp,
      });

      statsIntervalRef.current = setInterval(collectStats, 2000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Bridge failed");
      setCallState("idle");
      cleanup();
    }
  }, [cleanup, collectStats]);

  const answer = useCallback(async (incomingCallId: string) => {
    setError(null);
    setCallId(incomingCallId);
    await dial("answer", "console");
  }, [dial]);

  const hangup = useCallback(() => {
    if (callId) {
      apiClient.post(`${GW}/api/webrtc/hangup`, { call_id: callId }).catch(() => {});
    }
    setCallState("idle");
    setCallId("");
    cleanup();
  }, [callId, cleanup]);

  const mute = useCallback(() => {
    if (localStreamRef.current) {
      localStreamRef.current.getAudioTracks().forEach(t => { t.enabled = false; });
      setIsMuted(true);
    }
  }, []);

  const unmute = useCallback(() => {
    if (localStreamRef.current) {
      localStreamRef.current.getAudioTracks().forEach(t => { t.enabled = true; });
      setIsMuted(false);
    }
  }, []);

  const sendDTMF = useCallback((digit: string) => {
    if (dtmfSenderRef.current?.canInsertDTMF) {
      dtmfSenderRef.current.insertDTMF(digit, 100, 70);
    }
  }, []);

  useEffect(() => {
    return () => { cleanup(); };
  }, [cleanup]);

  return {
    callState, callId, dial, bridge, answer, hangup,
    mute, unmute, isMuted, sendDTMF,
    stats, error,
  };
}
