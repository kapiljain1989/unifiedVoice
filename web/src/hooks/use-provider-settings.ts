"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import {
  fetchSettings,
  upsertSetting,
  deleteSetting,
  fetchProviders,
} from "@/lib/api/settings";

export function useProviderSettings(category: string) {
  return useQuery({
    queryKey: ["settings", category],
    queryFn: () => fetchSettings(category),
    staleTime: 30_000,
  });
}

export function useUpsertSetting(category: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      purpose,
      credential_id,
      model,
      config,
    }: {
      purpose: string;
      credential_id: string;
      model?: string;
      config?: Record<string, string>;
    }) => upsertSetting(category, purpose, { credential_id, model, config }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["settings", category] });
      toast.success("Setting saved");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to save setting");
    },
  });
}

export function useDeleteSetting(category: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (purpose: string) => deleteSetting(category, purpose),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["settings", category] });
      toast.success("Setting removed");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to remove setting");
    },
  });
}

export function useWellKnownProviders(category: string) {
  return useQuery({
    queryKey: ["providers", category],
    queryFn: () => fetchProviders(category),
    staleTime: 5 * 60_000,
  });
}
