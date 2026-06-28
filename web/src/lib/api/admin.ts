import apiClient from "./client";
import type {
  ApiResponse,
  FeatureFlag,
  ServiceHealth,
  TenantInfo,
  SystemConfig,
  CreateFlagRequest,
  UpdateFlagRequest,
  UpdateConfigRequest,
} from "./types";

export async function fetchServiceHealth(): Promise<ServiceHealth[]> {
  const res = await apiClient.get<ApiResponse<{ services: ServiceHealth[] }>>(
    "/admin/health"
  );
  return res.data.data.services;
}

export async function fetchTenants(): Promise<TenantInfo[]> {
  const res = await apiClient.get<ApiResponse<{ tenants: TenantInfo[] }>>(
    "/admin/tenants"
  );
  return res.data.data.tenants;
}

export async function fetchFlags(): Promise<FeatureFlag[]> {
  const res = await apiClient.get<ApiResponse<{ flags: FeatureFlag[] }>>(
    "/admin/flags"
  );
  return res.data.data.flags;
}

export async function createFlag(
  req: CreateFlagRequest
): Promise<FeatureFlag> {
  const res = await apiClient.post<ApiResponse<FeatureFlag>>(
    "/admin/flags",
    req
  );
  return res.data.data;
}

export async function updateFlag(
  id: string,
  req: UpdateFlagRequest
): Promise<FeatureFlag> {
  const res = await apiClient.put<ApiResponse<FeatureFlag>>(
    `/admin/flags/${id}`,
    req
  );
  return res.data.data;
}

export async function deleteFlag(id: string): Promise<void> {
  await apiClient.delete(`/admin/flags/${id}`);
}

export async function fetchConfigs(): Promise<SystemConfig[]> {
  const res = await apiClient.get<ApiResponse<{ configs: SystemConfig[] }>>(
    "/admin/config"
  );
  return res.data.data.configs;
}

export async function updateConfig(
  key: string,
  req: UpdateConfigRequest
): Promise<SystemConfig> {
  const res = await apiClient.put<ApiResponse<SystemConfig>>(
    `/admin/config/${key}`,
    req
  );
  return res.data.data;
}
