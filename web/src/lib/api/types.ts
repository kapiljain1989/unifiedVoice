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
