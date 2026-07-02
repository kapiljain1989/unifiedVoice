import apiClient from "./client";
import type {
  ActiveSession,
  CallRecord,
  DIDRoute,
  HealthStatus,
  QueueData,
  SIPTrunk,
  TeamMember,
} from "./console-types";

const GW = "/gateway";

// ── Call Origination ──

export async function originateCall(to: string, mode = "loopback") {
  const res = await apiClient.post<{ status: string; call_id: string }>(
    `${GW}/call`,
    { to, mode },
  );
  return res.data;
}

// ── Call Control ──

export async function holdCall(callId: string) {
  await apiClient.post(`${GW}/api/call/hold`, { call_id: callId });
}

export async function resumeCall(callId: string) {
  await apiClient.post(`${GW}/api/call/resume`, { call_id: callId });
}

export async function muteCall(callId: string) {
  await apiClient.post(`${GW}/api/call/mute`, { call_id: callId });
}

export async function unmuteCall(callId: string) {
  await apiClient.post(`${GW}/api/call/unmute`, { call_id: callId });
}

export async function transferCall(
  callId: string,
  target: string,
  mode: "blind" | "attended",
  department?: string,
) {
  await apiClient.post(`${GW}/api/call/transfer`, {
    call_id: callId,
    target,
    mode,
    department,
  });
}

export async function conferenceCall(
  callId: string,
  target: string,
  targetType = "agent",
) {
  await apiClient.post(`${GW}/api/call/conference`, {
    call_id: callId,
    target,
    target_type: targetType,
  });
}

export async function conferenceCallDrop(callId: string, who: "third" | "self") {
  await apiClient.post(`${GW}/api/call/conference/drop`, {
    call_id: callId,
    who,
  });
}

// ── Queue ──

export async function fetchQueues(): Promise<QueueData[]> {
  const res = await apiClient.get<QueueData[]>(`${GW}/api/queues`);
  return res.data;
}

export async function pickCallFromQueue(
  entryId: string,
  agentId: string,
): Promise<{ call_id: string }> {
  const res = await apiClient.post<{ call_id: string }>(`${GW}/api/queue/pick`, {
    queue_entry_id: entryId,
    agent_id: agentId,
  });
  return res.data;
}

// ── Agent Status ──

export async function updateAgentStatus(agentId: string, status: string) {
  await apiClient.post(`${GW}/api/agent/status`, {
    agent_id: agentId,
    status,
  });
}

export async function fetchAgentDirectory(): Promise<TeamMember[]> {
  const res = await apiClient.get<TeamMember[]>(`${GW}/api/agents/directory`);
  return res.data;
}

// ── Health ──

export async function fetchGatewayHealth(): Promise<HealthStatus> {
  const res = await apiClient.get<HealthStatus>(`${GW}/healthz`);
  return res.data;
}

// ── Active Sessions ──

export async function fetchActiveSessions(): Promise<ActiveSession[]> {
  const res = await apiClient.get<ActiveSession[]>(`${GW}/api/copilot/active`);
  return res.data;
}

// ── Calls ──

export async function fetchCalls(): Promise<CallRecord[]> {
  const res = await apiClient.get<CallRecord[]>(`${GW}/api/calls`);
  return res.data;
}

export async function fetchCall(callId: string): Promise<CallRecord> {
  const res = await apiClient.get<CallRecord>(`${GW}/api/calls/${callId}`);
  return res.data;
}

// ── SIP Trunks ──

export async function fetchTrunks(): Promise<SIPTrunk[]> {
  const res = await apiClient.get<SIPTrunk[]>(`${GW}/api/trunks`);
  return res.data;
}

export async function createTrunk(trunk: Partial<SIPTrunk>): Promise<SIPTrunk> {
  const res = await apiClient.post<SIPTrunk>(`${GW}/api/trunks`, trunk);
  return res.data;
}

export async function updateTrunk(id: string, trunk: Partial<SIPTrunk>): Promise<SIPTrunk> {
  const res = await apiClient.put<SIPTrunk>(`${GW}/api/trunks/${id}`, trunk);
  return res.data;
}

export async function deleteTrunk(id: string) {
  await apiClient.delete(`${GW}/api/trunks/${id}`);
}

export async function testTrunk(address: string, port: number): Promise<{ address: string; reachable: boolean; latency_ms: number; error?: string }> {
  const res = await apiClient.post(`${GW}/api/trunks/test`, { address, port });
  return res.data;
}

// ── DID Routes ──

export async function fetchDIDRoutes(): Promise<DIDRoute[]> {
  const res = await apiClient.get<DIDRoute[]>(`${GW}/api/routing/dids`);
  return res.data;
}

export async function createDIDRoute(route: Partial<DIDRoute>): Promise<DIDRoute> {
  const res = await apiClient.post<DIDRoute>(`${GW}/api/routing/dids`, route);
  return res.data;
}

export async function updateDIDRoute(id: string, route: Partial<DIDRoute>): Promise<DIDRoute> {
  const res = await apiClient.put<DIDRoute>(`${GW}/api/routing/dids/${id}`, route);
  return res.data;
}

export async function deleteDIDRoute(id: string) {
  await apiClient.delete(`${GW}/api/routing/dids/${id}`);
}

// ── Agent-Member Sync ──

export interface AgentByUser {
  agent_id: string;
  user_id: string;
  name: string;
  status: string;
  department: string;
}

export async function fetchAgentsByUsers(): Promise<AgentByUser[]> {
  const res = await apiClient.get<AgentByUser[]>(`${GW}/api/agents/by-users`);
  return res.data;
}

export async function syncMemberAgent(
  userId: string,
  email: string,
  fullName: string,
  enabled: boolean,
): Promise<{ agent_id?: string; enabled: boolean }> {
  const res = await apiClient.post(`${GW}/api/agents/sync-member`, {
    user_id: userId,
    email,
    full_name: fullName,
    enabled,
  });
  return res.data;
}

// ── WebRTC ──

export async function sendWebRTCOffer(sdp: string): Promise<{ sdp: string }> {
  const res = await apiClient.post<{ sdp: string }>(`${GW}/api/webrtc/offer`, { sdp });
  return res.data;
}

// ── SSE Event Source ──

export function createSSEUrl(callId: string): string {
  return `/api/gateway/siprec/events?call_id=${callId}`;
}
