"use client";

import { useQuery } from "@tanstack/react-query";
import {
  fetchUsageSummary,
  fetchDailyUsage,
  fetchPlan,
  fetchQuotaStatus,
} from "@/lib/api/billing";

export function useUsageSummary(period: string = "current") {
  return useQuery({
    queryKey: ["billing", "usage", period],
    queryFn: () => fetchUsageSummary(period),
    staleTime: 30_000,
  });
}

export function useDailyUsage(resource: string, from: string, to: string) {
  return useQuery({
    queryKey: ["billing", "usage", "daily", resource, from, to],
    queryFn: () => fetchDailyUsage(resource, from, to),
    enabled: !!from && !!to,
    staleTime: 60_000,
  });
}

export function usePlan() {
  return useQuery({
    queryKey: ["billing", "plan"],
    queryFn: fetchPlan,
    staleTime: 60_000,
  });
}

export function useQuotaStatus() {
  return useQuery({
    queryKey: ["billing", "quota"],
    queryFn: fetchQuotaStatus,
    staleTime: 30_000,
  });
}
