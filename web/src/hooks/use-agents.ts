"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  fetchAgents,
  fetchAgent,
  createAgent,
  updateAgent,
  deleteAgent,
  deployAgent,
  pauseAgent,
  cloneAgent,
  fetchTemplates,
  fetchAgentAnalytics,
} from "@/lib/api/agents";
import type {
  CreateAgentRequest,
  UpdateAgentRequest,
  AgentFilters,
} from "@/lib/api/types";

export function useAgents(filters?: AgentFilters) {
  return useQuery({
    queryKey: ["agents", filters],
    queryFn: () => fetchAgents(filters),
    staleTime: 10_000,
  });
}

export function useAgent(agentId: string) {
  return useQuery({
    queryKey: ["agents", agentId],
    queryFn: () => fetchAgent(agentId),
    enabled: !!agentId,
    staleTime: 5_000,
  });
}

export function useCreateAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (req: CreateAgentRequest) => createAgent(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agents"] });
    },
  });
}

export function useUpdateAgent(agentId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (req: UpdateAgentRequest) => updateAgent(agentId, req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agents"] });
    },
  });
}

export function useDeleteAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (agentId: string) => deleteAgent(agentId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agents"] });
    },
  });
}

export function useDeployAgent(agentId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (version: number) => deployAgent(agentId, version),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agents"] });
    },
  });
}

export function usePauseAgent(agentId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => pauseAgent(agentId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agents"] });
    },
  });
}

export function useCloneAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (agentId: string) => cloneAgent(agentId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agents"] });
    },
  });
}

export function useTemplates() {
  return useQuery({
    queryKey: ["agents", "templates"],
    queryFn: () => fetchTemplates(),
    staleTime: 60_000,
  });
}

export function useAgentAnalytics(
  agentId: string,
  from?: string,
  to?: string
) {
  return useQuery({
    queryKey: ["agents", agentId, "analytics", from, to],
    queryFn: () => fetchAgentAnalytics(agentId, from, to),
    enabled: !!agentId,
    staleTime: 30_000,
  });
}
