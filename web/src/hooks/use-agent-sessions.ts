"use client";

import { useQuery } from "@tanstack/react-query";
import {
  fetchAgentSessions,
  fetchSession,
  fetchSessionTurns,
} from "@/lib/api/agents";
import type { SessionFilters } from "@/lib/api/types";

export function useAgentSessions(agentId: string, filters?: SessionFilters) {
  return useQuery({
    queryKey: ["agents", agentId, "sessions", filters],
    queryFn: () => fetchAgentSessions(agentId, filters),
    enabled: !!agentId,
    staleTime: 10_000,
  });
}

export function useSession(sessionId: string) {
  return useQuery({
    queryKey: ["sessions", sessionId],
    queryFn: () => fetchSession(sessionId),
    enabled: !!sessionId,
    staleTime: 5_000,
  });
}

export function useSessionTurns(sessionId: string) {
  return useQuery({
    queryKey: ["sessions", sessionId, "turns"],
    queryFn: () => fetchSessionTurns(sessionId),
    enabled: !!sessionId,
    staleTime: 5_000,
  });
}
