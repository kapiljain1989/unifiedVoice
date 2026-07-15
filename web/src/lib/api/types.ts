// API response envelope — mirrors pkg/httputil
export interface ApiResponse<T> {
  data: T;
  meta: {
    request_id: string;
    timestamp: string;
  };
  pagination?: PaginationMeta;
}

export interface ApiErrorResponse {
  error: {
    code: string;
    message: string;
    details?: unknown;
  };
  meta: {
    request_id: string;
    timestamp: string;
  };
}

export interface PaginationMeta {
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

// Auth domain types
export interface User {
  user_id: string;
  email: string;
  full_name: string;
  status?: string;
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  user: User;
}

export interface RegisterResponse {
  user_id: string;
  email: string;
  full_name: string;
  organization: {
    org_id: string;
    name: string;
    tenant_id: string;
  };
  role: string;
  created_at: string;
}

export interface RefreshResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
}

// Job domain types — mirrors services/ingestion/internal/domain
export interface PipelineConfig {
  steps: string[];
  diarization: boolean;
  expected_speakers: number;
  translation_targets: string[];
  llm_enrichments: string[];
}

export interface Job {
  job_id: string;
  tenant_id: string;
  user_id: string;
  status: JobStatus;
  file_name: string;
  file_path: string;
  file_size_bytes: number;
  duration_ms: number;
  codec: string;
  sample_rate: number;
  channels: number;
  language: string;
  pipeline: string;
  priority: string;
  provider: string;
  pipeline_config: PipelineConfig;
  callback_url: string;
  metadata: Record<string, unknown>;
  error_message: string;
  transcript_id: string;
  created_at: string;
  updated_at: string;
}

export type JobStatus =
  | "queued"
  | "processing"
  | "completed"
  | "failed"
  | "cancelled";

// Pipeline domain types — mirrors services/orchestrator/internal/domain
export interface Pipeline {
  job_id: string;
  tenant_id: string;
  status: PipelineStatus;
  current_step: string;
  steps: PipelineStep[];
  progress_percent: number;
  priority: string;
  retry_count: number;
  max_retries: number;
  created_at: string;
  updated_at: string;
  completed_at: string | null;
}

export type PipelineStatus =
  | "pending"
  | "processing"
  | "completed"
  | "failed"
  | "cancelled";

export interface PipelineStep {
  step: string;
  status: StepStatus;
  progress_percent: number;
  provider: string;
  model: string;
  duration_ms: number;
  error_message: string;
  started_at: string | null;
  completed_at: string | null;
}

export type StepStatus =
  | "pending"
  | "dispatched"
  | "in_progress"
  | "completed"
  | "failed"
  | "skipped";

// Transcript domain types — mirrors services/transcript/internal/domain
export interface WordTimestamp {
  word: string;
  start_ms: number;
  end_ms: number;
  confidence: number;
}

export interface Segment {
  index: number;
  text: string;
  start_ms: number;
  end_ms: number;
  confidence: number;
  speaker: string;
  language: string;
  words: WordTimestamp[];
}

export interface Transcript {
  id: string;
  job_id: string;
  tenant_id: string;
  language: string;
  full_text: string;
  segments: Segment[];
  provider: string;
  model: string;
  audio_duration_ms: number;
  word_count: number;
  confidence: number;
  status: "draft" | "finalized";
  created_at: string;
  updated_at: string;
}

// Query filter types
export interface JobFilters {
  page?: number;
  page_size?: number;
  status?: JobStatus;
  sort_by?: string;
  sort_order?: "asc" | "desc";
}

export interface TranscriptFilters {
  page?: number;
  page_size?: number;
  status?: string;
  language?: string;
  sort_by?: string;
  sort_order?: "asc" | "desc";
}

export interface TranscriptSearchFilters {
  q: string;
  language?: string;
  from?: string;
  to?: string;
  page?: number;
  page_size?: number;
}

export interface TranscriptSearchResult {
  transcript_id: string;
  snippet: string;
  score: number;
  language: string;
  created_at: string;
  word_count: number;
  audio_duration_ms: number;
  status: "draft" | "finalized";
}

// Webhook domain types — mirrors services/notification/internal/domain
export interface Webhook {
  webhook_id: string;
  tenant_id: string;
  url: string;
  events: string[];
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface WebhookDelivery {
  delivery_id: string;
  webhook_id: string;
  event_type: string;
  status: string;
  http_status: number;
  attempt: number;
  payload_size: number;
  response_time_ms: number;
  error: string;
  next_retry_at: string | null;
  delivered_at: string | null;
  created_at: string;
}

export interface CreateWebhookRequest {
  url: string;
  events: string[];
  secret: string;
}

// Billing types — mirrors services/billing/internal/service
export interface UsageSummaryResponse {
  tenant_id: string;
  period: string;
  usage: Record<string, number>;
  plan_id: string;
}

export interface PlanLimits {
  stt_minutes: number;
  storage_bytes: number;
  api_calls: number;
  streaming_minutes: number;
  tts_characters: number;
}

export interface PlanPricing {
  monthly_price_cents: number;
  stt_per_minute_cents?: number;
  storage_per_gb_month_cents?: number;
}

export interface PlanResponse {
  plan_id: string;
  name: string;
  limits: PlanLimits;
  pricing: PlanPricing;
  status: string;
}

export interface QuotaResource {
  resource: string;
  used: number;
  limit: number;
  remaining: number;
  percent: number;
}

export interface QuotaStatusResponse {
  tenant_id: string;
  plan_id: string;
  period: string;
  resources: QuotaResource[];
}

export interface DailyUsageSummary {
  tenant_id: string;
  resource: string;
  period: string;
  total: number;
  count: number;
  updated_at: string;
}

// Org member types — mirrors services/auth/internal/service
export interface OrgMember {
  user_id: string;
  email: string;
  full_name: string;
  role: string;
  joined_at: string;
}

// API Key types — mirrors services/auth/internal/domain
export interface ApiKey {
  key_id: string;
  name: string;
  key_prefix: string;
  scopes: string[];
  last_used_at: string | null;
  expires_at: string | null;
  revoked_at: string | null;
  created_at: string;
}

export interface CreateApiKeyResponse {
  key_id: string;
  name: string;
  key_prefix: string;
  key: string;
  created_at: string;
}

// Analytics types — mirrors services/analytics/internal/service
export interface AnalyticsOverview {
  total_jobs: number;
  completed_jobs: number;
  failed_jobs: number;
  cancelled_jobs: number;
  success_rate: number;
  avg_duration_ms: number;
}

export interface DailyPipelineStats {
  day: string;
  pipeline_type: string;
  total_jobs: number;
  completed_jobs: number;
  failed_jobs: number;
  cancelled_jobs: number;
  avg_duration_ms: number;
}

export interface StepPerformance {
  step_name: string;
  total_runs: number;
  avg_duration_ms: number;
  p50_duration_ms: number;
  p95_duration_ms: number;
  failure_rate: number;
}

export interface ErrorSummary {
  error_message: string;
  count: number;
  last_seen: string;
}

// Admin types — mirrors services/admin/internal/domain
export interface FeatureFlag {
  id: string;
  key: string;
  description: string;
  enabled: boolean;
  tenant_id?: string;
  metadata: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface ServiceHealth {
  name: string;
  url: string;
  status: "up" | "down";
  latency_ms: number;
  error?: string;
}

export interface TenantInfo {
  tenant_id: string;
  org_name: string;
  plan_id: string;
  plan_name: string;
  stt_minutes_used: number;
  stt_minutes_limit: number;
  tts_characters_used: number;
  tts_characters_limit: number;
  member_count: number;
}

export interface SystemConfig {
  key: string;
  value: string;
  description: string;
  updated_at: string;
  updated_by: string;
}

export interface CreateFlagRequest {
  key: string;
  description?: string;
  enabled?: boolean;
  tenant_id?: string;
  metadata?: Record<string, unknown>;
}

export interface UpdateFlagRequest {
  key?: string;
  description?: string;
  enabled?: boolean;
  tenant_id?: string;
  metadata?: Record<string, unknown>;
}

export interface UpdateConfigRequest {
  value: string;
  description?: string;
}

// In-app notification types
export interface AppNotification {
  notification_id: string;
  tenant_id: string;
  user_id: string;
  type: string;
  title: string;
  message: string;
  resource_id: string;
  read: boolean;
  read_at: string | null;
  created_at: string;
}

export interface UnreadCountResponse {
  unread_count: number;
}

// TTS domain types
export interface TTSRequest {
  id: string;
  tenant_id: string;
  user_id: string;
  job_id?: string;
  text: string;
  voice_id: string;
  language: string;
  format: string;
  provider: string;
  model: string;
  status: "queued" | "processing" | "completed" | "failed";
  duration_ms?: number;
  characters: number;
  file_path?: string;
  audio_url?: string;
  error_message?: string;
  created_at: string;
  updated_at: string;
}

export interface Voice {
  id: string;
  name: string;
  language: string;
  gender: string;
  provider: string;
  model: string;
  is_default: boolean;
  sample_url?: string;
  created_at: string;
}

export interface SynthesizeRequest {
  text: string;
  voice_id?: string;
  language?: string;
  format?: string;
  provider?: string;
}

// Agent domain types — mirrors services/agent-engine/internal/domain
export type AgentStatus = "draft" | "deployed" | "paused" | "archived";

export interface AgentSettings {
  max_session_duration_s: number;
  max_turns_per_session: number;
  max_concurrent_sessions: number;
  greeting_text: string;
  idle_timeout_s: number;
  audio_format: string;
  sample_rate: number;
}

export interface Agent {
  agent_id: string;
  tenant_id: string;
  created_by: string;
  name: string;
  description: string;
  status: AgentStatus;
  deployed_version?: number;
  endpoint_slug?: string;
  tags: string[];
  settings: AgentSettings;
  created_at: string;
  updated_at: string;
}

export interface GraphNode {
  id: string;
  type: NodeType;
  position: { x: number; y: number };
  data: {
    label: string;
    config: Record<string, unknown>;
    output_mapping?: Record<string, string>;
  };
}

export interface GraphEdge {
  id: string;
  source: string;
  target: string;
  sourceHandle?: string;
  targetHandle?: string;
  type: EdgeType;
}

export interface GraphDefinition {
  nodes: GraphNode[];
  edges: GraphEdge[];
  viewport: { x: number; y: number; zoom: number };
}

export type NodeType =
  | "voiceTrigger"
  | "stt"
  | "llmBrain"
  | "tts"
  | "ragflow"
  | "mcpTool"
  | "conditional"
  | "variable"
  | "conversationMemory"
  | "humanHandoff"
  | "function"
  | "database"
  | "wait"
  | "text"
  | "sipGateway"
  | "dtmf"
  | "callTransfer"
  | "callControl"
  | "outboundDial"
  | "conference"
  | "dtmfSurvey"
  | "textTemplate"
  | "outputText"
  | "outputVoice"
  | "outputEnd"
  | "startTrigger"
  | "translate";

export type EdgeType = "audio" | "text" | "tool";

export interface ValidationError {
  node_id: string;
  message: string;
}

export interface AgentVersion {
  version_id: string;
  agent_id: string;
  tenant_id: string;
  version: number;
  graph_data: GraphDefinition;
  node_count: number;
  edge_count: number;
  is_valid: boolean;
  validation_errors: ValidationError[];
  change_summary: string;
  created_by: string;
  created_at: string;
}

export type SessionStatus =
  | "connecting"
  | "active"
  | "ended"
  | "error"
  | "recovered";

export type EndReason =
  | "user_hangup"
  | "idle_timeout"
  | "max_duration"
  | "agent_hangup"
  | "error"
  | "pod_restart";

export interface AgentSession {
  session_id: string;
  agent_id: string;
  agent_version: number;
  tenant_id: string;
  user_id?: string;
  caller_identity?: string;
  status: SessionStatus;
  end_reason?: EndReason;
  turn_count: number;
  total_duration_ms: number;
  stt_duration_ms: number;
  llm_tokens_used: number;
  tts_characters: number;
  tool_calls_count: number;
  avg_turn_latency_ms?: number;
  client_info: {
    ip: string;
    user_agent: string;
    sdk_version: string;
  };
  error_message?: string;
  pod_id?: string;
  started_at: string;
  ended_at?: string;
  updated_at: string;
}

export interface TurnToolCall {
  tool_name: string;
  arguments: string;
  result: string;
  duration_ms: number;
  status: string;
}

export interface SessionTurn {
  turn_id: string;
  session_id: string;
  tenant_id: string;
  turn_number: number;
  user_text?: string;
  agent_text?: string;
  was_interrupted: boolean;
  interrupted_at_char?: number;
  tool_calls: TurnToolCall[];
  stt_latency_ms?: number;
  llm_latency_ms?: number;
  tts_latency_ms?: number;
  total_latency_ms?: number;
  llm_tokens_in?: number;
  llm_tokens_out?: number;
  tts_characters?: number;
  started_at: string;
  completed_at?: string;
}

export type CredentialType =
  | "mcp_server"
  | "ragflow"
  | "llm_provider"
  | "stt_provider"
  | "tts_provider"
  | "diarization_provider"
  | "database"
  | "telephony";

export type CredentialStatus = "active" | "revoked" | "expired";

export interface ConnectionConfig {
  transport?: string;
  command?: string;
  args?: string[];
  timeout_s?: number;
  max_retries?: number;
  health_check_url?: string;
}

export interface AgentCredential {
  credential_id: string;
  tenant_id: string;
  name: string;
  credential_type: CredentialType;
  provider: string;
  connection_config: ConnectionConfig;
  status: CredentialStatus;
  last_verified_at?: string;
  created_by: string;
  extra?: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export interface DecryptedCredential {
  api_key: string;
  base_url: string;
  extra?: Record<string, string>;
}

export interface AgentTemplate {
  template_id: string;
  name: string;
  description: string;
  category: string;
  graph_data: GraphDefinition;
  thumbnail_url?: string;
  is_active: boolean;
  sort_order: number;
  created_at: string;
}

export interface CreateAgentRequest {
  name: string;
  description?: string;
  tags?: string[];
  template_id?: string;
}

export interface UpdateAgentRequest {
  name?: string;
  description?: string;
  tags?: string[];
  settings?: Partial<AgentSettings>;
  endpoint_slug?: string;
}

export interface SaveVersionRequest {
  graph_data: GraphDefinition;
  change_summary?: string;
}

export interface CreateCredentialRequest {
  name: string;
  credential_type: CredentialType;
  provider: string;
  secret_data: DecryptedCredential;
  connection_config?: ConnectionConfig;
}

export interface UpdateCredentialRequest {
  name?: string;
  secret_data?: DecryptedCredential;
  connection_config?: ConnectionConfig;
  status?: CredentialStatus;
}

export interface ConnectionTestResult {
  success: boolean;
  latency_ms: number;
  message: string;
}

export interface GraphValidationResult {
  is_valid: boolean;
  errors: ValidationError[];
}

export interface AgentFilters {
  page?: number;
  page_size?: number;
  status?: AgentStatus;
  search?: string;
  sort_by?: string;
  sort_order?: "asc" | "desc";
}

export interface SessionFilters {
  page?: number;
  page_size?: number;
  status?: SessionStatus;
  sort_by?: string;
  sort_order?: "asc" | "desc";
}

export interface TalkMinutesAnalytics {
  total_minutes: number;
  avg_minutes: number;
}

export interface TransferDestination {
  target: string;
  count: number;
}

export interface TransferAnalytics {
  total_transfers: number;
  transfer_rate: number;
  blind_transfers: number;
  attended_transfers: number;
  transfer_to_human_rate: number;
  top_destinations: TransferDestination[];
}

export interface InterruptionAnalytics {
  total_interruptions: number;
  barge_in_rate: number;
  avg_interrupt_point: number;
}

export interface ToolUsageMetric {
  tool_name: string;
  call_count: number;
  success_rate: number;
  avg_latency_ms: number;
}

export interface CostEstimate {
  llm_cost_usd: number;
  tts_cost_usd: number;
  stt_cost_usd: number;
  total_cost_usd: number;
}

export interface CallOutcomeMetric {
  end_reason: string;
  count: number;
  percent: number;
}

export interface DayLatency {
  day: string;
  avg_latency_ms: number;
  avg_response_len: number;
}

export interface FeedbackSummary {
  total_ratings: number;
  avg_rating: number;
  rating_counts: number[];
  satisfaction_pct: number;
}

export interface AgentAnalytics {
  total_sessions: number;
  active_sessions: number;
  avg_duration_s: number;
  avg_latency_ms: number;
  error_rate: number;
  total_turns: number;
  avg_turns_per_session: number;
  sessions_by_day: { day: string; count: number }[];
  talk_minutes: TalkMinutesAnalytics;
  transfers: TransferAnalytics;
  interruptions: InterruptionAnalytics;
  tool_usage: ToolUsageMetric[];
  cost_estimate: CostEstimate;
  call_outcomes: CallOutcomeMetric[];
  latency_trend: DayLatency[];
  feedback_summary: FeedbackSummary;
}

// RAGFlow management types
export interface RAGFlowDataset {
  id: string;
  name: string;
  description: string;
  embedding_model: string;
  chunk_method: string;
  parser_config: Record<string, unknown>;
  document_count: number;
  chunk_count: number;
  create_time: string;
  update_time: string;
}

export interface RAGFlowDocument {
  id: string;
  name: string;
  size: number;
  chunk_count: number;
  run: string;
  progress: number;
  progress_msg?: string;
  create_time: string;
}

export interface RAGFlowChatAssistant {
  id: string;
  name: string;
  dataset_ids: string[];
  llm: Record<string, unknown>;
  prompt: Record<string, unknown>;
  create_time: string;
  update_time: string;
}

export interface RAGFlowChunk {
  id: string;
  content: string;
  docnm_kwd: string;
  available: boolean;
}

export interface RetrievedChunk {
  content: string;
  document_keyword: string;
  page: number;
  similarity: number;
}

export interface RetrievalResult {
  chunks: RetrievedChunk[];
}

export interface CreateRAGFlowDatasetRequest {
  name: string;
  description?: string;
  embedding_model?: string;
  chunk_method?: string;
  parser_config?: Record<string, unknown>;
}

export interface UpdateRAGFlowDatasetRequest {
  name?: string;
  description?: string;
  embedding_model?: string;
  chunk_method?: string;
  parser_config?: Record<string, unknown>;
}

export interface CreateRAGFlowChatRequest {
  name: string;
  dataset_ids: string[];
  llm?: Record<string, unknown>;
  prompt?: Record<string, unknown>;
}

export interface UpdateRAGFlowChatRequest {
  name?: string;
  dataset_ids?: string[];
  llm?: Record<string, unknown>;
  prompt?: Record<string, unknown>;
}

// Enrichment types
export interface EnrichmentEntity {
  text: string;
  type: string;
  count: number;
}

export interface EnrichmentResult {
  job_id: string;
  tenant_id: string;
  summary: string;
  entities: EnrichmentEntity[];
  action_items: string[];
  sentiment: string;
  provider: string;
  model: string;
  processing_ms: number;
  created_at: string;
}

// Database Knowledge types

export interface DatabaseSchema {
  tables: DatabaseTableSchema[];
}

export interface DatabaseTableSchema {
  name: string;
  columns: DatabaseColumnSchema[];
}

export interface DatabaseColumnSchema {
  name: string;
  type: string;
  nullable: boolean;
}

export interface SavedQuery {
  id: string;
  tenant_id: string;
  credential_id: string;
  name: string;
  description: string;
  sql_template: string;
  parameters: QueryParameter[];
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface QueryParameter {
  name: string;
  type: string;
  default_value?: string;
}

export interface QueryResult {
  columns: string[];
  rows: Record<string, unknown>[];
  row_count: number;
  execution_ms: number;
  history_id: string;
}

export interface TextToSQLResult {
  history_id: string;
  generated_sql: string;
  columns: string[];
  rows: Record<string, unknown>[];
  row_count: number;
  execution_ms: number;
}

export interface QueryHistoryEntry {
  id: string;
  tenant_id: string;
  credential_id: string;
  user_id: string;
  natural_query?: string;
  generated_sql: string;
  row_count: number;
  execution_ms: number;
  status: string;
  error_message?: string;
  source: string;
  saved_query_id?: string;
  feedback?: QueryFeedbackEntry;
  created_at: string;
}

export interface QueryFeedbackEntry {
  id: string;
  rating: string;
  comment?: string;
}

export interface FeedbackStats {
  total_queries: number;
  rated_queries: number;
  good_count: number;
  bad_count: number;
  accuracy_rate: number;
  text_to_sql_total: number;
  text_to_sql_good: number;
}

export interface TenantSetting {
  tenant_id: string;
  purpose: string;
  credential_id: string;
  model: string;
  config: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export interface ProviderInfo {
  name: string;
  label: string;
  base_url: string;
  requires_key: boolean;
  example_models: string[];
}
