import apiClient from "./client";
import type { ApiResponse, Pipeline, PipelineStatus } from "./types";

export interface PipelineSummary {
  job_id: string;
  status: PipelineStatus;
  current_step: string;
  progress_percent: number;
  priority: string;
  created_at: string;
  updated_at: string;
}

export async function fetchPipeline(jobId: string): Promise<Pipeline> {
  const res = await apiClient.get<ApiResponse<Pipeline>>(
    `/pipelines/${jobId}`
  );
  return res.data.data;
}

export async function fetchPipelines(params: {
  page?: number;
  page_size?: number;
  status?: string;
}): Promise<ApiResponse<PipelineSummary[]>> {
  const qs = new URLSearchParams();
  if (params.page) qs.set("page", String(params.page));
  if (params.page_size) qs.set("page_size", String(params.page_size));
  if (params.status) qs.set("status", params.status);
  const res = await apiClient.get<ApiResponse<PipelineSummary[]>>(`/pipelines?${qs}`);
  return res.data;
}

export async function cancelPipeline(
  jobId: string
): Promise<{ job_id: string; status: string }> {
  const res = await apiClient.delete<
    ApiResponse<{ job_id: string; status: string }>
  >(`/pipelines/${jobId}`);
  return res.data.data;
}
