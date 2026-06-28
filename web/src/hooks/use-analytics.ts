"use client";

import { useQuery } from "@tanstack/react-query";
import {
  fetchAnalyticsOverview,
  fetchDailyPipelineStats,
  fetchStepPerformance,
  fetchTopErrors,
} from "@/lib/api/analytics";

export function useAnalyticsOverview(from?: string, to?: string) {
  return useQuery({
    queryKey: ["analytics", "overview", from, to],
    queryFn: () => fetchAnalyticsOverview(from, to),
    staleTime: 30_000,
  });
}

export function useDailyPipelineStats(from?: string, to?: string) {
  return useQuery({
    queryKey: ["analytics", "pipelines", "daily", from, to],
    queryFn: () => fetchDailyPipelineStats(from, to),
    staleTime: 60_000,
  });
}

export function useStepPerformance(from?: string, to?: string) {
  return useQuery({
    queryKey: ["analytics", "steps", from, to],
    queryFn: () => fetchStepPerformance(from, to),
    staleTime: 60_000,
  });
}

export function useTopErrors(from?: string, to?: string, limit?: number) {
  return useQuery({
    queryKey: ["analytics", "errors", from, to, limit],
    queryFn: () => fetchTopErrors(from, to, limit),
    staleTime: 60_000,
  });
}
