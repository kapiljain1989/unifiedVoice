"use client";

import { useState, useRef, useEffect, useCallback } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  fetchQueues,
  fetchAgentDirectory,
  fetchGatewayHealth,
  fetchActiveSessions,
  fetchCalls,
  fetchAgentPerformance,
  fetchAgentMemberDetail,
  fetchTrunks,
  fetchDIDRoutes,
  fetchTrunkRegistrations,
  updateAgentStatus,
  holdCall,
  resumeCall,
  muteCall,
  unmuteCall,
  transferCall,
  conferenceCall,
  conferenceCallDrop,
  pickCallFromQueue,
  originateCall,
  createTrunk,
  updateTrunk,
  deleteTrunk,
  createDIDRoute,
  updateDIDRoute,
  deleteDIDRoute,
  createSSEUrl,
} from "@/lib/api/console";
import type {
  TranscriptEntry,
  CopilotSuggestion,
  PostCallSummaryData,
  VoiceSentimentData,
  ConferenceState,
} from "@/lib/api/console-types";
import { getAccessToken } from "@/lib/api/client";

// ── Query Hooks ──

export function useQueues(enabled = true) {
  return useQuery({
    queryKey: ["console", "queues"],
    queryFn: fetchQueues,
    refetchInterval: 5000,
    enabled,
  });
}

export function useAgentDirectory(enabled = true) {
  return useQuery({
    queryKey: ["console", "agents"],
    queryFn: fetchAgentDirectory,
    refetchInterval: 10000,
    enabled,
  });
}

export function useGatewayHealth(enabled = true) {
  return useQuery({
    queryKey: ["console", "health"],
    queryFn: fetchGatewayHealth,
    refetchInterval: 15000,
    enabled,
  });
}

export function useActiveSessions(enabled = true) {
  return useQuery({
    queryKey: ["console", "sessions"],
    queryFn: fetchActiveSessions,
    refetchInterval: 3000,
    enabled,
  });
}

export function useCallHistory() {
  return useQuery({
    queryKey: ["console", "calls"],
    queryFn: fetchCalls,
  });
}

export function useAgentPerformance() {
  return useQuery({
    queryKey: ["console", "agent-performance"],
    queryFn: fetchAgentPerformance,
    staleTime: 30_000,
  });
}

export function useTrunks() {
  return useQuery({
    queryKey: ["console", "trunks"],
    queryFn: fetchTrunks,
  });
}

export function useDIDRoutes() {
  return useQuery({
    queryKey: ["console", "did-routes"],
    queryFn: fetchDIDRoutes,
  });
}

export function useAgentMemberDetail(agentId: string) {
  return useQuery({
    queryKey: ["console", "agent-detail", agentId],
    queryFn: () => fetchAgentMemberDetail(agentId),
    enabled: !!agentId,
    staleTime: 30_000,
  });
}

export function useTrunkRegistrations() {
  return useQuery({
    queryKey: ["console", "trunk-registrations"],
    queryFn: fetchTrunkRegistrations,
    refetchInterval: 10000,
  });
}

// ── Mutation Hooks ──

export function useOriginateCall() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ to, mode }: { to: string; mode?: string }) =>
      originateCall(to, mode),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["console", "calls"] }),
  });
}

export function useCallControl() {
  return {
    hold: useMutation({ mutationFn: holdCall }),
    resume: useMutation({ mutationFn: resumeCall }),
    mute: useMutation({ mutationFn: muteCall }),
    unmute: useMutation({ mutationFn: unmuteCall }),
  };
}

export function useTransferCall() {
  return useMutation({
    mutationFn: ({
      callId,
      target,
      mode,
      department,
    }: {
      callId: string;
      target: string;
      mode: "blind" | "attended";
      department?: string;
    }) => transferCall(callId, target, mode, department),
  });
}

export function useConference() {
  return {
    start: useMutation({
      mutationFn: ({
        callId,
        target,
        targetType,
      }: {
        callId: string;
        target: string;
        targetType?: string;
      }) => conferenceCall(callId, target, targetType),
    }),
    drop: useMutation({
      mutationFn: ({ callId, who }: { callId: string; who: "third" | "self" }) =>
        conferenceCallDrop(callId, who),
    }),
  };
}

export function usePickCall() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ entryId, agentId }: { entryId: string; agentId: string }) =>
      pickCallFromQueue(entryId, agentId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["console", "queues"] });
      qc.invalidateQueries({ queryKey: ["console", "calls"] });
    },
  });
}

export function useUpdateAgentStatus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ agentId, status }: { agentId: string; status: string }) =>
      updateAgentStatus(agentId, status),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["console", "agents"] }),
  });
}

// ── Trunk Mutations ──

export function useTrunkMutations() {
  const qc = useQueryClient();
  const opts = { onSuccess: () => qc.invalidateQueries({ queryKey: ["console", "trunks"] }) };

  return {
    create: useMutation({ mutationFn: createTrunk, ...opts }),
    update: useMutation({
      mutationFn: ({ id, data }: { id: string; data: Parameters<typeof updateTrunk>[1] }) =>
        updateTrunk(id, data),
      ...opts,
    }),
    remove: useMutation({ mutationFn: deleteTrunk, ...opts }),
  };
}

// ── DID Route Mutations ──

export function useDIDRouteMutations() {
  const qc = useQueryClient();
  const opts = { onSuccess: () => qc.invalidateQueries({ queryKey: ["console", "did-routes"] }) };

  return {
    create: useMutation({ mutationFn: createDIDRoute, ...opts }),
    update: useMutation({
      mutationFn: ({ id, data }: { id: string; data: Parameters<typeof updateDIDRoute>[1] }) =>
        updateDIDRoute(id, data),
      ...opts,
    }),
    remove: useMutation({ mutationFn: deleteDIDRoute, ...opts }),
  };
}

// ── SSE Stream Hook ──

export function useSSEStream(callId: string | null) {
  const [transcripts, setTranscripts] = useState<TranscriptEntry[]>([]);
  const [suggestions, setSuggestions] = useState<CopilotSuggestion[]>([]);
  const [summary, setSummary] = useState<PostCallSummaryData | null>(null);
  const [callStateFromSSE, setCallStateFromSSE] = useState<string | null>(null);
  const [voiceSentiment, setVoiceSentiment] = useState<VoiceSentimentData | null>(null);
  const [conferenceState, setConferenceState] = useState<ConferenceState | null>(null);
  const esRef = useRef<EventSource | null>(null);

  const reset = useCallback(() => {
    setTranscripts([]);
    setSuggestions([]);
    setSummary(null);
    setCallStateFromSSE(null);
    setConferenceState(null);
    setVoiceSentiment(null);
  }, []);

  useEffect(() => {
    if (!callId) {
      if (esRef.current) {
        esRef.current.close();
        esRef.current = null;
      }
      return;
    }

    // Reset state from previous call before connecting to new one
    reset();

    const token = getAccessToken();
    const url = `${createSSEUrl(callId)}${token ? `&token=${token}` : ""}`;
    const es = new EventSource(url);
    esRef.current = es;

    es.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        const now = new Date().toLocaleTimeString("en-US", {
          hour12: false,
          hour: "2-digit",
          minute: "2-digit",
          second: "2-digit",
        });

        if (data.type === "transcript") {
          setTranscripts((prev) => [
            ...prev,
            { speaker: data.speaker, text: data.text, time: now },
          ]);
        } else if (data.type === "suggestion") {
          setSuggestions((prev) => [
            ...prev,
            {
              text: data.suggestion,
              category: data.category || "answer",
              confidence: data.confidence || 0.8,
              time: now,
            },
          ]);
        } else if (data.type === "summary") {
          setSummary({
            summary: data.summary || "",
            action_items: data.action_items || [],
            sentiment: data.sentiment || "neutral",
            duration: data.duration || 0,
            voice_sentiment: data.voice_sentiment,
          });
        } else if (data.type === "voice_sentiment") {
          setVoiceSentiment({
            agitation: data.agitation ?? 0,
            frustration: data.frustration ?? 0,
            engagement: data.engagement ?? 0,
            avg_pitch_hz: data.avg_pitch_hz ?? 0,
            speaking_rate_wpm: data.speaking_rate_wpm ?? 0,
            avg_energy: data.avg_energy ?? 0,
            energy_trend: data.energy_trend ?? "stable",
            pitch_variance: data.pitch_variance ?? 0,
            silence_ratio: data.silence_ratio ?? 0,
            sentiment: data.sentiment ?? "neutral",
            confidence: data.confidence ?? 0,
          });
        } else if (data.type === "conference_started") {
          setConferenceState({ active: true, thirdParty: data.third_party, thirdType: data.third_type });
        } else if (data.type === "conference_ended" || data.type === "conference_failed") {
          setConferenceState(null);
        } else if (data.type === "call_state") {
          setCallStateFromSSE(data.state);
        }
      } catch {
        // ignore parse errors from SSE
      }
    };

    es.onerror = () => {
      setTimeout(() => {
        if (esRef.current === es && callId) {
          es.close();
        }
      }, 2000);
    };

    return () => {
      es.close();
      esRef.current = null;
    };
  }, [callId, reset]);

  return { transcripts, suggestions, summary, callStateFromSSE, voiceSentiment, conferenceState, reset };
}
