"use client";

import { useQuery } from "@tanstack/react-query";
import { fetchEnrichment } from "@/lib/api/enrichments";

export function useEnrichment(jobId: string) {
  return useQuery({
    queryKey: ["enrichment", jobId],
    queryFn: () => fetchEnrichment(jobId),
    enabled: !!jobId,
    staleTime: 60_000,
  });
}
