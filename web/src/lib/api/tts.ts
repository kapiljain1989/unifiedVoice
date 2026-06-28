"use client";

import apiClient from "./client";
import type {
  ApiResponse,
  TTSRequest,
  Voice,
  SynthesizeRequest,
} from "./types";

export async function synthesize(
  req: SynthesizeRequest
): Promise<TTSRequest> {
  const res = await apiClient.post<ApiResponse<TTSRequest>>(
    "/tts/synthesize",
    req
  );
  return res.data.data;
}

export async function fetchVoices(params?: {
  provider?: string;
  language?: string;
  gender?: string;
}): Promise<Voice[]> {
  const res = await apiClient.get<ApiResponse<Voice[]>>("/tts/voices", {
    params,
  });
  return res.data.data;
}

export async function fetchTTSRequests(
  limit: number = 20,
  offset: number = 0
): Promise<{ requests: TTSRequest[]; total: number }> {
  const res = await apiClient.get<ApiResponse<TTSRequest[]>>("/tts/requests", {
    params: { limit, offset },
  });
  return {
    requests: res.data.data,
    total: res.data.pagination?.total ?? 0,
  };
}

export async function fetchTTSRequest(id: string): Promise<TTSRequest> {
  const res = await apiClient.get<ApiResponse<TTSRequest>>(
    `/tts/requests/${id}`
  );
  return res.data.data;
}

export async function fetchAudioBlob(id: string): Promise<string> {
  const res = await apiClient.get(`/tts/requests/${id}/audio`, {
    responseType: "blob",
  });
  return URL.createObjectURL(res.data);
}
