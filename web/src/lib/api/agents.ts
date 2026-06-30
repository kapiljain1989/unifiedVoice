"use client";

import apiClient from "./client";
import type {
  ApiResponse,
  Agent,
  AgentVersion,
  AgentSession,
  SessionTurn,
  AgentCredential,
  AgentTemplate,
  AgentAnalytics,
  CreateAgentRequest,
  UpdateAgentRequest,
  SaveVersionRequest,
  CreateCredentialRequest,
  UpdateCredentialRequest,
  ConnectionTestResult,
  GraphDefinition,
  GraphValidationResult,
  AgentFilters,
  SessionFilters,
  PaginationMeta,
} from "./types";

// --- Agents ---

export async function createAgent(req: CreateAgentRequest): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>("/agents", req);
  return res.data.data;
}

export async function fetchAgents(
  filters?: AgentFilters
): Promise<{ agents: Agent[]; total: number; pagination?: PaginationMeta }> {
  const res = await apiClient.get<ApiResponse<Agent[]>>("/agents", {
    params: filters,
  });
  return {
    agents: res.data.data,
    total: res.data.pagination?.total ?? 0,
    pagination: res.data.pagination,
  };
}

export async function fetchAgent(agentId: string): Promise<Agent> {
  const res = await apiClient.get<ApiResponse<Agent>>(`/agents/${agentId}`);
  return res.data.data;
}

export async function updateAgent(
  agentId: string,
  req: UpdateAgentRequest
): Promise<Agent> {
  const res = await apiClient.put<ApiResponse<Agent>>(
    `/agents/${agentId}`,
    req
  );
  return res.data.data;
}

export async function deleteAgent(agentId: string): Promise<void> {
  await apiClient.delete(`/agents/${agentId}`);
}

// --- Lifecycle ---

export async function deployAgent(
  agentId: string,
  version: number
): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>(
    `/agents/${agentId}/deploy`,
    { version }
  );
  return res.data.data;
}

export async function pauseAgent(agentId: string): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>(
    `/agents/${agentId}/pause`
  );
  return res.data.data;
}

export async function cloneAgent(agentId: string): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>(
    `/agents/${agentId}/clone`
  );
  return res.data.data;
}

export async function validateGraph(
  agentId: string,
  graphData: GraphDefinition
): Promise<GraphValidationResult> {
  const res = await apiClient.post<ApiResponse<GraphValidationResult>>(
    `/agents/${agentId}/validate`,
    { graph_data: graphData }
  );
  return res.data.data;
}

// --- Versions ---

export async function saveVersion(
  agentId: string,
  req: SaveVersionRequest
): Promise<AgentVersion> {
  const res = await apiClient.post<ApiResponse<AgentVersion>>(
    `/agents/${agentId}/versions`,
    req
  );
  return res.data.data;
}

export async function fetchVersions(
  agentId: string
): Promise<AgentVersion[]> {
  const res = await apiClient.get<ApiResponse<AgentVersion[]>>(
    `/agents/${agentId}/versions`
  );
  return res.data.data;
}

export async function rollbackVersion(
  agentId: string,
  version: number
): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>(
    `/agents/${agentId}/rollback`,
    { version }
  );
  return res.data.data;
}

// --- Sessions ---

export async function fetchAgentSessions(
  agentId: string,
  filters?: SessionFilters
): Promise<{
  sessions: AgentSession[];
  total: number;
  pagination?: PaginationMeta;
}> {
  const res = await apiClient.get<ApiResponse<AgentSession[]>>(
    `/agents/${agentId}/sessions`,
    { params: filters }
  );
  return {
    sessions: res.data.data,
    total: res.data.pagination?.total ?? 0,
    pagination: res.data.pagination,
  };
}

export async function fetchSession(
  sessionId: string
): Promise<AgentSession> {
  const res = await apiClient.get<ApiResponse<AgentSession>>(
    `/sessions/${sessionId}`
  );
  return res.data.data;
}

export async function fetchSessionTurns(
  sessionId: string
): Promise<SessionTurn[]> {
  const res = await apiClient.get<ApiResponse<SessionTurn[]>>(
    `/sessions/${sessionId}/turns`
  );
  return res.data.data;
}

// --- Credentials ---

export async function createCredential(
  req: CreateCredentialRequest
): Promise<AgentCredential> {
  const res = await apiClient.post<ApiResponse<AgentCredential>>(
    "/credentials",
    req
  );
  return res.data.data;
}

export async function fetchCredentials(): Promise<AgentCredential[]> {
  const res = await apiClient.get<ApiResponse<AgentCredential[]>>(
    "/credentials"
  );
  return res.data.data;
}

export async function fetchCredential(
  credentialId: string
): Promise<AgentCredential> {
  const res = await apiClient.get<ApiResponse<AgentCredential>>(
    `/credentials/${credentialId}`
  );
  return res.data.data;
}

export async function updateCredential(
  credentialId: string,
  req: UpdateCredentialRequest
): Promise<AgentCredential> {
  const res = await apiClient.put<ApiResponse<AgentCredential>>(
    `/credentials/${credentialId}`,
    req
  );
  return res.data.data;
}

export async function deleteCredential(
  credentialId: string
): Promise<void> {
  await apiClient.delete(`/credentials/${credentialId}`);
}

export async function testCredentialConnection(
  credentialId: string
): Promise<ConnectionTestResult> {
  const res = await apiClient.post<ApiResponse<ConnectionTestResult>>(
    `/credentials/${credentialId}/test`
  );
  return res.data.data;
}

// --- Analytics ---

export async function fetchAgentAnalytics(
  agentId: string,
  from?: string,
  to?: string
): Promise<AgentAnalytics> {
  const res = await apiClient.get<ApiResponse<AgentAnalytics>>(
    `/agents/${agentId}/analytics`,
    { params: { from, to } }
  );
  return res.data.data;
}

// --- Templates ---

export async function fetchTemplates(): Promise<AgentTemplate[]> {
  const res = await apiClient.get<ApiResponse<AgentTemplate[]>>("/templates");
  return res.data.data;
}
