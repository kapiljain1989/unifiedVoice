import apiClient from "./client";
import type { ApiResponse, Transcript, TranscriptFilters, TranscriptSearchFilters, TranscriptSearchResult } from "./types";

export async function fetchTranscripts(
  filters: TranscriptFilters = {}
): Promise<ApiResponse<Transcript[]>> {
  const params = new URLSearchParams();
  if (filters.page) params.set("page", String(filters.page));
  if (filters.page_size) params.set("page_size", String(filters.page_size));
  if (filters.status) params.set("status", filters.status);
  if (filters.language) params.set("language", filters.language);
  if (filters.sort_by) params.set("sort_by", filters.sort_by);
  if (filters.sort_order) params.set("sort_order", filters.sort_order);

  const res = await apiClient.get<ApiResponse<Transcript[]>>(
    `/transcripts?${params}`
  );
  return res.data;
}

export async function fetchTranscript(id: string): Promise<Transcript> {
  const res = await apiClient.get<ApiResponse<Transcript>>(
    `/transcripts/${id}`
  );
  return res.data.data;
}

export async function fetchTranscriptByJobId(
  jobId: string
): Promise<Transcript> {
  const res = await apiClient.get<ApiResponse<Transcript>>(
    `/transcripts/job/${jobId}`
  );
  return res.data.data;
}

export async function updateTranscript(
  id: string,
  data: { full_text?: string; segments?: Transcript["segments"]; status?: string }
): Promise<Transcript> {
  const res = await apiClient.put<ApiResponse<Transcript>>(
    `/transcripts/${id}`,
    data
  );
  return res.data.data;
}

export async function searchTranscripts(
  filters: TranscriptSearchFilters
): Promise<ApiResponse<TranscriptSearchResult[]>> {
  const params = new URLSearchParams();
  params.set("q", filters.q);
  if (filters.language) params.set("language", filters.language);
  if (filters.from) params.set("from", filters.from);
  if (filters.to) params.set("to", filters.to);
  if (filters.page) params.set("page", String(filters.page));
  if (filters.page_size) params.set("page_size", String(filters.page_size));

  const res = await apiClient.get<ApiResponse<TranscriptSearchResult[]>>(
    `/transcripts/search?${params}`
  );
  return res.data;
}

export async function exportTranscript(
  id: string,
  format: "txt" | "srt" | "vtt" | "json"
): Promise<Blob> {
  const res = await apiClient.get(`/transcripts/${id}/export`, {
    params: { format },
    responseType: "blob",
  });
  return res.data;
}
