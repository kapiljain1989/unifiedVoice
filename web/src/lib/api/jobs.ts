import apiClient from "./client";
import type { ApiResponse, Job, JobFilters } from "./types";

export async function fetchJobs(
  filters: JobFilters = {}
): Promise<ApiResponse<Job[]>> {
  const params = new URLSearchParams();
  if (filters.page) params.set("page", String(filters.page));
  if (filters.page_size) params.set("page_size", String(filters.page_size));
  if (filters.status) params.set("status", filters.status);
  if (filters.sort_by) params.set("sort_by", filters.sort_by);
  if (filters.sort_order) params.set("sort_order", filters.sort_order);

  const res = await apiClient.get<ApiResponse<Job[]>>(`/jobs?${params}`);
  return res.data;
}

export async function fetchJob(id: string): Promise<Job> {
  const res = await apiClient.get<ApiResponse<Job>>(`/jobs/${id}`);
  return res.data.data;
}

export async function cancelJob(
  id: string
): Promise<{ job_id: string; status: string }> {
  const res = await apiClient.delete<
    ApiResponse<{ job_id: string; status: string }>
  >(`/jobs/${id}`);
  return res.data.data;
}

export async function uploadAudio(
  file: File,
  config: {
    language: string;
    pipeline: string;
    priority: string;
    provider: string;
    diarization?: boolean;
    expected_speakers?: number;
  },
  onProgress?: (percent: number) => void
): Promise<Job> {
  const formData = new FormData();
  formData.append("file", file);
  formData.append("language", config.language);
  formData.append("pipeline", config.pipeline);
  formData.append("priority", config.priority);
  formData.append("provider", config.provider);
  if (config.diarization) formData.append("diarization", "true");
  if (config.expected_speakers)
    formData.append("expected_speakers", String(config.expected_speakers));

  const res = await apiClient.post<ApiResponse<Job>>("/audio/upload", formData, {
    headers: { "Content-Type": "multipart/form-data" },
    onUploadProgress: (e) => {
      if (onProgress && e.total) {
        onProgress(Math.round((e.loaded * 100) / e.total));
      }
    },
  });
  return res.data.data;
}
