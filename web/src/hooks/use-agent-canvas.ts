"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  saveVersion,
  fetchVersions,
  rollbackVersion,
  validateGraph,
} from "@/lib/api/agents";
import type { SaveVersionRequest, GraphDefinition } from "@/lib/api/types";

export function useAgentVersions(agentId: string) {
  return useQuery({
    queryKey: ["agents", agentId, "versions"],
    queryFn: () => fetchVersions(agentId),
    enabled: !!agentId,
    staleTime: 10_000,
  });
}

export function useSaveVersion(agentId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (req: SaveVersionRequest) => saveVersion(agentId, req),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ["agents", agentId, "versions"],
      });
      queryClient.invalidateQueries({ queryKey: ["agents", agentId] });
    },
  });
}

export function useRollbackVersion(agentId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (version: number) => rollbackVersion(agentId, version),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agents"] });
    },
  });
}

export function useValidateGraph(agentId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (graphData: GraphDefinition) =>
      validateGraph(agentId, graphData),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ["agents", agentId, "versions"],
      });
    },
  });
}
