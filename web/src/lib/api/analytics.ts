import apiClient from "./client";
import type {
  ApiResponse,
  AnalyticsOverview,
  DailyPipelineStats,
  StepPerformance,
  ErrorSummary,
} from "./types";

export async function fetchAnalyticsOverview(
  from?: string,
  to?: string
): Promise<AnalyticsOverview> {
  const res = await apiClient.get<ApiResponse<AnalyticsOverview>>(
    "/analytics/overview",
    { params: { from, to } }
  );
  return res.data.data;
}

export async function fetchDailyPipelineStats(
  from?: string,
  to?: string
): Promise<DailyPipelineStats[]> {
  const res = await apiClient.get<ApiResponse<DailyPipelineStats[]>>(
    "/analytics/pipelines/daily",
    { params: { from, to } }
  );
  return res.data.data;
}

export async function fetchStepPerformance(
  from?: string,
  to?: string
): Promise<StepPerformance[]> {
  const res = await apiClient.get<ApiResponse<StepPerformance[]>>(
    "/analytics/steps",
    { params: { from, to } }
  );
  return res.data.data;
}

export async function fetchTopErrors(
  from?: string,
  to?: string,
  limit?: number
): Promise<ErrorSummary[]> {
  const res = await apiClient.get<ApiResponse<ErrorSummary[]>>(
    "/analytics/errors",
    { params: { from, to, limit } }
  );
  return res.data.data;
}
