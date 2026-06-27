"use client";

import { useQuery, useQueries } from "@tanstack/react-query";
import { fetchPipeline, fetchPipelines } from "@/lib/api/pipelines";
import type { PipelineStatus } from "@/lib/api/types";

export function usePipeline(jobId: string) {
  return useQuery({
    queryKey: ["pipeline", jobId],
    queryFn: () => fetchPipeline(jobId),
    enabled: !!jobId,
    refetchInterval: (query) => {
      const status = query.state.data?.status;
      if (
        status === "completed" ||
        status === "failed" ||
        status === "cancelled"
      )
        return false;
      return 3000;
    },
  });
}

export function usePipelineStatusMap(jobIds: string[]) {
  const results = useQueries({
    queries: jobIds.map((id) => ({
      queryKey: ["pipeline", id],
      queryFn: () => fetchPipeline(id),
      staleTime: 10_000,
    })),
  });

  const statusMap: Record<string, PipelineStatus> = {};
  results.forEach((result, i) => {
    if (result.data) {
      statusMap[jobIds[i]] = result.data.status;
    }
  });

  return statusMap;
}

export function usePipelineCount(status?: PipelineStatus) {
  return useQuery({
    queryKey: ["pipelines", "count", status ?? "all"],
    queryFn: () => fetchPipelines({ page: 1, page_size: 1, status }),
    staleTime: 30_000,
    select: (data) => data.pagination?.total ?? 0,
  });
}
