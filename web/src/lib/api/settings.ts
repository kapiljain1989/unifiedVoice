"use client";

import apiClient from "./client";
import type { ApiResponse, TenantSetting, ProviderInfo } from "./types";

export async function fetchSettings(
  category: string
): Promise<TenantSetting[]> {
  const res = await apiClient.get<ApiResponse<TenantSetting[]>>(
    `/settings/${category}`
  );
  return res.data.data;
}

export async function upsertSetting(
  category: string,
  purpose: string,
  body: { credential_id: string; model?: string; config?: Record<string, string> }
): Promise<TenantSetting> {
  const res = await apiClient.put<ApiResponse<TenantSetting>>(
    `/settings/${category}/${purpose}`,
    body
  );
  return res.data.data;
}

export async function deleteSetting(
  category: string,
  purpose: string
): Promise<void> {
  await apiClient.delete(`/settings/${category}/${purpose}`);
}

export async function fetchProviders(
  category: string
): Promise<ProviderInfo[]> {
  const res = await apiClient.get<ApiResponse<ProviderInfo[]>>(
    `/${category}/providers`
  );
  return res.data.data;
}
