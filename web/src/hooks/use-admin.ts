"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import {
  fetchServiceHealth,
  fetchTenants,
  fetchFlags,
  createFlag,
  updateFlag,
  deleteFlag,
  fetchConfigs,
  updateConfig,
} from "@/lib/api/admin";
import type {
  CreateFlagRequest,
  UpdateFlagRequest,
  UpdateConfigRequest,
} from "@/lib/api/types";

export function useServiceHealth() {
  return useQuery({
    queryKey: ["admin", "health"],
    queryFn: fetchServiceHealth,
    staleTime: 10_000,
    refetchInterval: 30_000,
  });
}

export function useTenants() {
  return useQuery({
    queryKey: ["admin", "tenants"],
    queryFn: fetchTenants,
    staleTime: 30_000,
  });
}

export function useFlags() {
  return useQuery({
    queryKey: ["admin", "flags"],
    queryFn: fetchFlags,
    staleTime: 30_000,
  });
}

export function useCreateFlag() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (req: CreateFlagRequest) => createFlag(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["admin", "flags"] });
      toast.success("Feature flag created");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to create flag");
    },
  });
}

export function useUpdateFlag() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, req }: { id: string; req: UpdateFlagRequest }) =>
      updateFlag(id, req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["admin", "flags"] });
      toast.success("Feature flag updated");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to update flag");
    },
  });
}

export function useDeleteFlag() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteFlag(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["admin", "flags"] });
      toast.success("Feature flag deleted");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to delete flag");
    },
  });
}

export function useConfigs() {
  return useQuery({
    queryKey: ["admin", "config"],
    queryFn: fetchConfigs,
    staleTime: 30_000,
  });
}

export function useUpdateConfig() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ key, req }: { key: string; req: UpdateConfigRequest }) =>
      updateConfig(key, req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["admin", "config"] });
      toast.success("Configuration updated");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to update config");
    },
  });
}
