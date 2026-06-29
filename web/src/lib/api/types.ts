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
