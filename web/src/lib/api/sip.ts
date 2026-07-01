"use client";

import apiClient from "./client";
import type { ApiResponse } from "./types";

export interface SIPRoute {
  id: string;
  tenant_id: string;
  credential_id: string;
  agent_id: string;
  phone_number: string;
  description: string;
  active: boolean;
  max_concurrent: number;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface CreateSIPRouteRequest {
  credential_id: string;
  agent_id: string;
  phone_number: string;
  description?: string;
  max_concurrent?: number;
}

export interface UpdateSIPRouteRequest {
  credential_id?: string;
  agent_id?: string;
  phone_number?: string;
  description?: string;
  active?: boolean;
  max_concurrent?: number;
}

export async function fetchSIPRoutes(): Promise<SIPRoute[]> {
  const res = await apiClient.get<ApiResponse<SIPRoute[]>>("/sip/routes");
  return res.data.data;
}

export async function fetchSIPRoute(id: string): Promise<SIPRoute> {
  const res = await apiClient.get<ApiResponse<SIPRoute>>(`/sip/routes/${id}`);
  return res.data.data;
}

export async function createSIPRoute(req: CreateSIPRouteRequest): Promise<SIPRoute> {
  const res = await apiClient.post<ApiResponse<SIPRoute>>("/sip/routes", req);
  return res.data.data;
}

export async function updateSIPRoute(id: string, req: UpdateSIPRouteRequest): Promise<SIPRoute> {
  const res = await apiClient.put<ApiResponse<SIPRoute>>(`/sip/routes/${id}`, req);
  return res.data.data;
}

export async function deleteSIPRoute(id: string): Promise<void> {
  await apiClient.delete(`/sip/routes/${id}`);
}
