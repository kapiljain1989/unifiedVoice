import apiClient from "./client";
import type { ApiResponse, ApiKey, CreateApiKeyResponse } from "./types";

export async function fetchApiKeys(): Promise<ApiKey[]> {
  const res = await apiClient.get<ApiResponse<{ api_keys: ApiKey[] | null }>>(
    "/api-keys"
  );
  return res.data.data.api_keys ?? [];
}

export async function createApiKey(
  name: string
): Promise<CreateApiKeyResponse> {
  const res = await apiClient.post<ApiResponse<CreateApiKeyResponse>>(
    "/api-keys",
    { name }
  );
  return res.data.data;
}

export async function revokeApiKey(keyId: string): Promise<void> {
  await apiClient.delete(`/api-keys/${keyId}`);
}
