import apiClient from "./client";
import type {
  ApiResponse,
  UsageSummaryResponse,
  DailyUsageSummary,
  PlanResponse,
  QuotaStatusResponse,
} from "./types";

export async function fetchUsageSummary(
  period: string = "current"
): Promise<UsageSummaryResponse> {
  const res = await apiClient.get<ApiResponse<UsageSummaryResponse>>(
    "/billing/usage",
    { params: { period } }
  );
  return res.data.data;
}

export async function fetchDailyUsage(
  resource: string,
  from: string,
  to: string
): Promise<DailyUsageSummary[]> {
  const res = await apiClient.get<ApiResponse<DailyUsageSummary[]>>(
    "/billing/usage/daily",
    { params: { resource, from, to } }
  );
  return res.data.data;
}

export async function fetchPlan(): Promise<PlanResponse> {
  const res = await apiClient.get<ApiResponse<PlanResponse>>("/billing/plan");
  return res.data.data;
}

export async function fetchQuotaStatus(): Promise<QuotaStatusResponse> {
  const res = await apiClient.get<ApiResponse<QuotaStatusResponse>>(
    "/billing/quota"
  );
  return res.data.data;
}
