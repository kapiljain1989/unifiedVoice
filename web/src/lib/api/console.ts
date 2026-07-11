import apiClient from "./client";
import type { ApiResponse } from "./types";
import type {
  ActiveSession,
  AgentPerformance,
  CallRecord,
  DIDRoute,
  HealthStatus,
  QueueData,
  SIPTrunk,
  TeamMember,
  TrunkRegistration,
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

// ── Agent Performance Stats ──

export async function fetchAgentPerformance(): Promise<AgentPerformance[]> {
  const res = await apiClient.get<AgentPerformance[]>(`${GW}/api/stats/agents`);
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

export async function testTrunk(address: string, port: number, transport?: string): Promise<{ address: string; reachable: boolean; latency_ms: number; error?: string }> {
  const res = await apiClient.post(`${GW}/api/trunks/test`, { address, port, transport });
  return res.data;
}

// ── Trunk Registrations ──

export async function fetchTrunkRegistrations(): Promise<TrunkRegistration[]> {
  const res = await apiClient.get<TrunkRegistration[]>(`${GW}/api/trunks/registrations`);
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

// ── Campaign Runner ──

export interface CampaignStatus {
  agent_id: string;
  status: string;
  concurrency?: number;
  active_sessions?: number;
  started_at?: string;
  running_for?: string;
  total_tasks?: number;
  completed_tasks?: number;
  failed_tasks?: number;
}

export interface CampaignTaskEntry {
  index: number;
  worker_id: number;
  status: "in_progress" | "completed" | "failed";
  duration_ms: number;
  output_text?: string;
  has_audio?: boolean;
  variables?: Record<string, string>;
  started_at: string;
  ended_at?: string;
  error?: string;
  session_id?: string;
  turn_count?: number;
  end_reason?: string;
  prospect_name?: string;
  prospect_phone?: string;
  call_status?: string;
  phone_number?: string;
  call_id?: string;
}

export interface CampaignSummary {
  total: number;
  completed: number;
  failed: number;
  in_progress: number;
  avg_duration_ms: number;
  error_rate: number;
}

export interface CampaignStats {
  agent_id: string;
  status: string;
  started_at: string;
  running_for: string;
  concurrency: number;
  active_sessions: number;
  summary: CampaignSummary;
  task_log: CampaignTaskEntry[];
  error?: string;
}

export interface CampaignStartOptions {
  agent_id: string;
  concurrency: number;
}

export async function startCampaign(agentId: string, concurrency: number): Promise<{ status: string; agent_id: string }> {
  const res = await apiClient.post<ApiResponse<{ status: string; agent_id: string }>>("/campaigns/start", {
    agent_id: agentId,
    concurrency,
  });
  return res.data.data;
}

export async function stopCampaign(agentId: string): Promise<{ status: string }> {
  const res = await apiClient.post<ApiResponse<{ status: string }>>("/campaigns/stop", {
    agent_id: agentId,
  });
  return res.data.data;
}

export async function getCampaignStatus(agentId: string): Promise<CampaignStatus> {
  const res = await apiClient.get<ApiResponse<CampaignStatus>>(`/campaigns/${agentId}/status`);
  return res.data.data;
}

export async function resetCampaign(agentId: string): Promise<{ status: string }> {
  const res = await apiClient.post<ApiResponse<{ status: string }>>("/campaigns/reset", {
    agent_id: agentId,
  });
  return res.data.data;
}

export async function getCampaignStats(agentId: string): Promise<CampaignStats> {
  const res = await apiClient.get<ApiResponse<CampaignStats>>(`/campaigns/${agentId}/status`);
  return res.data.data;
}

// ── Agent Member Detail ──

export interface AgentMemberProfile {
  id: string;
  name: string;
  email: string;
  phone: string;
  status: string;
  department: string;
  extension: string;
  languages: string[];
  expertise: string[];
  max_calls: number;
  active_calls: number;
  priority: number;
}

export interface AgentCallRecord {
  id: string;
  callerNumber: string;
  calledNumber: string;
  status: string;
  duration: number;
  sentiment: string;
  summary: string;
  startTime: string;
  endTime?: string;
}

export interface AgentMemberDetail {
  agent: AgentMemberProfile;
  stats: AgentPerformance;
  calls: AgentCallRecord[];
}

export async function fetchAgentMemberDetail(agentId: string): Promise<AgentMemberDetail> {
  const res = await apiClient.get<AgentMemberDetail>(`${GW}/api/stats/agents/${agentId}`);
  return res.data;
}

// ── SSE Event Source ──

export function createSSEUrl(callId: string): string {
  return `/api/gateway/siprec/events?call_id=${callId}`;
}
