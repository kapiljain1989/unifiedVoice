"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { fetchJobs, fetchJob, cancelJob } from "@/lib/api/jobs";
import { cancelPipeline } from "@/lib/api/pipelines";
import type { JobFilters } from "@/lib/api/types";

export function useJobs(filters: JobFilters = {}) {
  return useQuery({
    queryKey: ["jobs", filters],
    queryFn: () => fetchJobs(filters),
    staleTime: 30_000,
  });
}

export function useJob(id: string) {
  return useQuery({
    queryKey: ["jobs", id],
    queryFn: () => fetchJob(id),
    enabled: !!id,
    staleTime: 10_000,
  });
}

export function useCancelJob() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (id: string) => {
      const [jobResult] = await Promise.allSettled([
        cancelJob(id),
        cancelPipeline(id),
      ]);
      if (jobResult.status === "rejected") throw jobResult.reason;
      return jobResult.value;
    },
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ["jobs"] });
      queryClient.invalidateQueries({ queryKey: ["pipeline", id] });
      toast.success("Job cancelled");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to cancel job");
    },
  });
}
