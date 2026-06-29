"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import {
  fetchTranscripts,
  fetchTranscript,
  fetchTranscriptByJobId,
  updateTranscript,
  exportTranscript,
  searchTranscripts,
} from "@/lib/api/transcripts";
import type { Transcript, TranscriptFilters, TranscriptSearchFilters } from "@/lib/api/types";

export function useTranscripts(filters: TranscriptFilters = {}) {
  return useQuery({
    queryKey: ["transcripts", filters],
    queryFn: () => fetchTranscripts(filters),
    staleTime: 30_000,
  });
}

export function useTranscript(id: string) {
  return useQuery({
    queryKey: ["transcripts", id],
    queryFn: () => fetchTranscript(id),
    enabled: !!id,
  });
}

export function useTranscriptByJobId(jobId: string) {
  return useQuery({
    queryKey: ["transcripts", "job", jobId],
    queryFn: () => fetchTranscriptByJobId(jobId),
    enabled: !!jobId,
  });
}

export function useUpdateTranscript(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: {
      full_text?: string;
      segments?: Transcript["segments"];
      status?: string;
    }) => updateTranscript(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["transcripts", id] });
      toast.success("Transcript updated");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to update transcript");
    },
  });
}

export function useTranscriptSearch(filters: TranscriptSearchFilters) {
  return useQuery({
    queryKey: ["transcripts", "search", filters],
    queryFn: () => searchTranscripts(filters),
    enabled: filters.q.length >= 2,
    staleTime: 30_000,
  });
}

export function useExportTranscript() {
  return useMutation({
    mutationFn: ({
      id,
      format,
    }: {
      id: string;
      format: "txt" | "srt" | "vtt" | "json";
    }) => exportTranscript(id, format),
    onSuccess: (blob, { id, format }) => {
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `transcript-${id}.${format}`;
      link.click();
      window.URL.revokeObjectURL(url);
      toast.success(`Exported as ${format.toUpperCase()}`);
    },
    onError: (err: Error) => {
      toast.error(err.message || "Export failed");
    },
  });
}
