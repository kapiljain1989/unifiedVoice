export type CallState = "idle" | "dialing" | "connected" | "hold" | "muted" | "disconnected";
export type AgentStatus = "Available" | "Busy" | "On Break" | "Wrap-up" | "On Call";

export interface QueueCaller {
  id: string;
  call_id: string;
  number: string;
  waitSec: number;
  reason: string;
  priority: "low" | "normal" | "high";
}

export interface QueueData {
  name: string;
  avgHandle: string;
  sla: number;
  callers: QueueCaller[];
}

export interface TeamMember {
  id: string;
  name: string;
  ext: string;
  status: string;
  department: string;
  activeCalls: number;
}

export interface VoiceSentimentData {
  avg_energy: number;
  energy_trend: "rising" | "falling" | "stable";
  avg_pitch_hz: number;
  pitch_variance: number;
  speaking_rate_wpm: number;
  silence_ratio: number;
  agitation: number;
  engagement: number;
  frustration: number;
  sentiment: string;
  confidence: number;
}

export interface CopilotSuggestion {
  text: string;
  category: "answer" | "empathy" | "compliance" | "upsell";
  confidence: number;
  time?: string;
}

export interface TranscriptEntry {
  speaker: "customer" | "agent";
  text: string;
  time: string;
}

export interface AIInsight {
  type: "summary" | "action" | "sentiment" | "compliance";
  text: string;
}

export interface PostCallSummaryData {
  summary: string;
  action_items: string[];
  sentiment: string;
  resolution?: string;
  duration: number;
  csat_prediction?: number;
  topics?: string[];
  voice_sentiment?: VoiceSentimentData;
}

export interface ActiveSession {
  call_id: string;
  duration: number;
  caller?: string;
  agent?: string;
  voice_sentiment?: VoiceSentimentData;
}

export interface HealthStatus {
  status: string;
  sessions: number;
  mode: string;
}

export interface SIPTrunk {
  id: string;
  name: string;
  provider: string;
  address: string;
  port: number;
  transport: string;
  register: boolean;
  username: string;
  caller_id: string;
  codecs: string;
  trunk_type: string;
  tls_enabled: boolean;
  srtp_enabled: boolean;
  security_policy: string;
  auth_realm: string;
  auth_user: string;
  password?: string;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface DIDRoute {
  id: string;
  did_number: string;
  did_pattern: string;
  match_type: string;
  trunk_id: string;
  destination_type: "queue" | "agent" | "ai_agent";
  destination_value: string;
  priority: number;
  enabled: boolean;
  status: string;
}

export interface TrunkRegistration {
  trunk_id: string;
  name: string;
  username: string;
  address: string;
  port: number;
  status: "registered" | "inactive";
}

export interface CallRecord {
  id: string;
  call_id: string;
  caller_number: string;
  dialed_number: string;
  direction: string;
  status: string;
  mode: string;
  duration: number;
  started_at: string;
  ended_at?: string;
  recording_path?: string;
  transcript?: string;
  agent_id?: string;
  agent_name?: string;
  sentiment?: string;
  summary?: string;
  voice_sentiment?: VoiceSentimentData;
}

export interface AgentPerformance {
  agentId: string;
  agentName: string;
  department: string;
  totalCalls: number;
  completedCalls: number;
  failedCalls: number;
  avgDurationSec: number;
  totalTalkMin: number;
  sentimentPositive: number;
  sentimentNeutral: number;
  sentimentNegative: number;
  avgSatisfaction?: number;
  lastCallAt?: string;
}

export interface ConferenceState {
  active: boolean;
  thirdParty?: string;
  thirdType?: string;
}

export const STATUS_COLORS: Record<string, string> = {
  Available: "emerald",
  Busy: "rose",
  "On Break": "amber",
  "Wrap-up": "violet",
  "On Call": "cyan",
};

export const DEPARTMENTS = ["Support", "Sales", "Billing", "Escalation"];
