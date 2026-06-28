"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  fetchVoices,
  fetchTTSRequests,
  fetchTTSRequest,
  synthesize,
} from "@/lib/api/tts";
import type { SynthesizeRequest } from "@/lib/api/types";

export function useVoices(params?: {
  provider?: string;
  language?: string;
  gender?: string;
}) {
  return useQuery({
    queryKey: ["tts", "voices", params],
    queryFn: () => fetchVoices(params),
    staleTime: 60_000,
  });
}

export function useTTSRequests(limit: number = 20, offset: number = 0) {
  return useQuery({
    queryKey: ["tts", "requests", limit, offset],
    queryFn: () => fetchTTSRequests(limit, offset),
    staleTime: 10_000,
  });
}

export function useTTSRequest(id: string) {
  return useQuery({
    queryKey: ["tts", "requests", id],
    queryFn: () => fetchTTSRequest(id),
    enabled: !!id,
    staleTime: 5_000,
  });
}

export function useSynthesize() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (req: SynthesizeRequest) => synthesize(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["tts", "requests"] });
    },
  });
}
