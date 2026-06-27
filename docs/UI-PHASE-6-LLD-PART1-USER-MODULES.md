# UnifiedVoice — UI Phase 6 LLD Part 1: User Modules (U1-U13)

| Field | Value |
|-------|-------|
| **Status** | Draft — Awaiting Approval |
| **Date** | 2026-06-27 |
| **Version** | 1.0 |
| **Depends On** | `UI-PHASE-5-HIGH-LEVEL-DESIGN.md` |

---

## Table of Contents

1. [Module U1: Auth](#1-module-u1-auth)
2. [Module U2: Dashboard](#2-module-u2-dashboard)
3. [Module U3: Audio Upload](#3-module-u3-audio-upload)
4. [Module U4: Real-Time STT](#4-module-u4-real-time-stt)
5. [Module U5: Job Management](#5-module-u5-job-management)
6. [Module U6: Transcript Viewer](#6-module-u6-transcript-viewer)
7. [Module U7: Transcript Search](#7-module-u7-transcript-search)
8. [Module U8: Export](#8-module-u8-export)
9. [Module U9: TTS Playground](#9-module-u9-tts-playground)
10. [Module U10: Billing & Usage](#10-module-u10-billing--usage)
11. [Module U11: Webhook Management](#11-module-u11-webhook-management)
12. [Module U12: Notification Center](#12-module-u12-notification-center)
13. [Module U13: Settings](#13-module-u13-settings)

---

# 1. Module U1: Auth

## 1.1 TypeScript Types

```typescript
// src/types/auth.ts

export type Role = "owner" | "admin" | "member" | "viewer";

export type Permission =
  | "stt:transcribe" | "stt:stream"
  | "tts:synthesize"
  | "transcript:read" | "transcript:write" | "transcript:export"
  | "config:read" | "config:write"
  | "billing:read"
  | "org:read" | "org:write"
  | "api_key:read" | "api_key:write"
  | "webhook:read" | "webhook:write"
  | "admin:*";

export interface User {
  user_id: string;
  email: string;
  full_name: string;
  tenant_id: string;
  org_id: string;
  roles: Role[];
  permissions: Permission[];
  created_at: string;
}

export interface Organization {
  org_id: string;
  name: string;
  tenant_id: string;
  member_count: number;
}

export interface OrgMember {
  user_id: string;
  email: string;
  full_name: string;
  role: Role;
  joined_at: string;
}

export interface ApiKey {
  key_id: string;
  name: string;
  prefix: string;
  permissions: Permission[];
  created_at: string;
  last_used_at: string | null;
  expires_at: string | null;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface LoginResponse {
  user: User;
  access_token: string;
  refresh_token: string;
  expires_in: number;
}

export interface RegisterRequest {
  full_name: string;
  email: string;
  password: string;
  organization_name: string;
}

export interface RegisterResponse {
  user: User;
  access_token: string;
  refresh_token: string;
}

export interface CreateApiKeyRequest {
  name: string;
  permissions: Permission[];
  expires_in_days?: number;
}

export interface CreateApiKeyResponse {
  key_id: string;
  api_key: string;  // shown once
  name: string;
  prefix: string;
}

export interface InviteMemberRequest {
  email: string;
  role: Role;
}
```

## 1.2 API Client Functions

```typescript
// src/lib/api/auth.ts

import { apiClient } from "./client";
import type {
  LoginRequest, LoginResponse, RegisterRequest, RegisterResponse,
  User, ApiKey, CreateApiKeyRequest, CreateApiKeyResponse,
  OrgMember, InviteMemberRequest,
} from "@/types/auth";
import type { ApiResponse } from "@/types/api";

export const authApi = {
  login: (data: LoginRequest) =>
    apiClient.post<ApiResponse<LoginResponse>>("/v1/auth/login", data).then((r) => r.data.data),

  register: (data: RegisterRequest) =>
    apiClient.post<ApiResponse<RegisterResponse>>("/v1/auth/register", data).then((r) => r.data.data),

  refresh: () =>
    apiClient.post("/v1/auth/refresh").then((r) => r.data),

  logout: () =>
    apiClient.post("/v1/auth/logout"),

  getCurrentUser: () =>
    apiClient.get<ApiResponse<User>>("/v1/users/me").then((r) => r.data.data),

  updateProfile: (data: { full_name?: string; password?: string }) =>
    apiClient.put<ApiResponse<User>>("/v1/users/me", data).then((r) => r.data.data),

  listApiKeys: () =>
    apiClient.get<ApiResponse<ApiKey[]>>("/v1/api-keys").then((r) => r.data.data),

  createApiKey: (data: CreateApiKeyRequest) =>
    apiClient.post<ApiResponse<CreateApiKeyResponse>>("/v1/api-keys", data).then((r) => r.data.data),

  revokeApiKey: (keyId: string) =>
    apiClient.delete(`/v1/api-keys/${keyId}`),

  listOrgMembers: (orgId: string) =>
    apiClient.get<ApiResponse<OrgMember[]>>(`/v1/organizations/${orgId}/members`).then((r) => r.data.data),

  inviteMember: (orgId: string, data: InviteMemberRequest) =>
    apiClient.post(`/v1/organizations/${orgId}/members`, data),

  updateMemberRole: (orgId: string, userId: string, role: Role) =>
    apiClient.put(`/v1/organizations/${orgId}/members/${userId}/role`, { role }),

  removeMember: (orgId: string, userId: string) =>
    apiClient.delete(`/v1/organizations/${orgId}/members/${userId}`),
};
```

## 1.3 React Query Hooks

```typescript
// src/hooks/use-auth.ts

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { queryKeys } from "@/lib/api/query-keys";
import { authApi } from "@/lib/api/auth";
import { useAuthStore } from "@/stores/auth-store";
import type { LoginRequest, RegisterRequest, CreateApiKeyRequest, InviteMemberRequest, Role } from "@/types/auth";

export function useCurrentUser() {
  const setUser = useAuthStore((s) => s.setUser);
  return useQuery({
    queryKey: queryKeys.auth.currentUser,
    queryFn: async () => {
      const user = await authApi.getCurrentUser();
      setUser(user);
      return user;
    },
    staleTime: 5 * 60_000,
  });
}

export function useLogin() {
  const setUser = useAuthStore((s) => s.setUser);
  return useMutation({
    mutationFn: (data: LoginRequest) => authApi.login(data),
    onSuccess: (response) => setUser(response.user),
  });
}

export function useRegister() {
  const setUser = useAuthStore((s) => s.setUser);
  return useMutation({
    mutationFn: (data: RegisterRequest) => authApi.register(data),
    onSuccess: (response) => setUser(response.user),
  });
}

export function useLogout() {
  const clearAuth = useAuthStore((s) => s.clearAuth);
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => authApi.logout(),
    onSuccess: () => {
      clearAuth();
      queryClient.clear();
    },
  });
}

export function useApiKeys() {
  return useQuery({ queryKey: queryKeys.auth.apiKeys, queryFn: authApi.listApiKeys });
}

export function useCreateApiKey() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateApiKeyRequest) => authApi.createApiKey(data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.auth.apiKeys }),
  });
}

export function useRevokeApiKey() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (keyId: string) => authApi.revokeApiKey(keyId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.auth.apiKeys }),
  });
}

export function useOrgMembers(orgId: string) {
  return useQuery({
    queryKey: queryKeys.auth.orgMembers(orgId),
    queryFn: () => authApi.listOrgMembers(orgId),
    enabled: !!orgId,
  });
}

export function useInviteMember(orgId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: InviteMemberRequest) => authApi.inviteMember(orgId, data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.auth.orgMembers(orgId) }),
  });
}

export function useUpdateMemberRole(orgId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ userId, role }: { userId: string; role: Role }) =>
      authApi.updateMemberRole(orgId, userId, role),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.auth.orgMembers(orgId) }),
  });
}
```

## 1.4 Component Props

```typescript
// components/features/auth/

interface LoginFormProps {
  onSuccess?: () => void;
  redirectTo?: string;
}

interface RegisterFormProps {
  onSuccess?: () => void;
}

interface UserMenuProps {
  user: User;
  onLogout: () => void;
}

interface ApiKeyTableProps {
  keys: ApiKey[];
  onRevoke: (keyId: string) => void;
  isRevoking: boolean;
}

interface ApiKeyCreateDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCreated: (result: CreateApiKeyResponse) => void;
}

interface MemberTableProps {
  members: OrgMember[];
  currentUserId: string;
  onRoleChange: (userId: string, role: Role) => void;
  onRemove: (userId: string) => void;
}

interface InviteMemberDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onInvite: (data: InviteMemberRequest) => void;
}
```

---

# 2. Module U2: Dashboard

## 2.1 TypeScript Types

```typescript
// src/types/analytics.ts (shared with U19)

export interface AnalyticsOverview {
  total_jobs: number;
  total_jobs_failed: number;
  total_audio_hours: number;
  total_words: number;
  average_accuracy: number;
  unique_users: number;
  active_streams: number;
  trends: DailyTrend[];
  provider_breakdown: ProviderBreakdown;
}

export interface DailyTrend {
  date: string;
  jobs: number;
  audio_hours: number;
  words: number;
}

export interface ProviderBreakdown {
  local_minutes: number;
  api_minutes: number;
  local_cost: number;
  api_cost: number;
}
```

## 2.2 API Client Functions

```typescript
// src/lib/api/analytics.ts

import { apiClient } from "./client";
import type { AnalyticsOverview, LatencyPercentiles, AgentDecisionStats } from "@/types/analytics";
import type { ApiResponse } from "@/types/api";

export const analyticsApi = {
  getOverview: (period: string) =>
    apiClient.get<ApiResponse<AnalyticsOverview>>("/v1/analytics/overview", { params: { period } })
      .then((r) => r.data.data),

  getLatency: (period: string, step?: string) =>
    apiClient.get<ApiResponse<LatencyPercentiles>>("/v1/analytics/latency", { params: { period, step } })
      .then((r) => r.data.data),

  getAgentDecisions: (period: string) =>
    apiClient.get<ApiResponse<AgentDecisionStats>>("/v1/analytics/agent-decisions", { params: { period } })
      .then((r) => r.data.data),
};
```

## 2.3 React Query Hooks

```typescript
// src/hooks/use-dashboard.ts

export function useAnalyticsOverview(period: string = "30d") {
  return useQuery({
    queryKey: queryKeys.analytics.overview(period),
    queryFn: () => analyticsApi.getOverview(period),
    staleTime: 5 * 60_000,
  });
}

export function useRecentJobs() {
  return useQuery({
    queryKey: queryKeys.jobs.list({ page: 1, page_size: 10, sort_by: "created_at", sort_order: "desc" }),
    queryFn: () => jobsApi.list({ page: 1, page_size: 10, sort_by: "created_at", sort_order: "desc" }),
    staleTime: 30_000,
  });
}
```

## 2.4 Component Props

```typescript
interface StatCardProps {
  label: string;
  value: string | number;
  trend?: { value: number; direction: "up" | "down" | "flat" };
  icon?: React.ReactNode;
  loading?: boolean;
}

interface QuotaBarProps {
  label: string;
  used: number;
  limit: number;
  unit?: string;
  warningThreshold?: number;  // default 0.8
}

interface RecentJobsTableProps {
  jobs: Job[];
  onRowClick: (jobId: string) => void;
}
```

---

# 3. Module U3: Audio Upload

## 3.1 TypeScript Types

```typescript
// src/types/jobs.ts

export type JobStatus = "queued" | "processing" | "completed" | "failed" | "cancelled";
export type StepStatus = "pending" | "dispatched" | "in_progress" | "completed" | "failed" | "skipped";
export type Priority = "critical" | "high" | "normal" | "low";
export type Provider = "local" | "openai" | "google" | "azure" | "auto";
export type StepName =
  | "ingestion" | "preprocessing" | "language_detection" | "stt_inference"
  | "diarization" | "llm_enrichment" | "translation" | "notification";

export interface Job {
  job_id: string;
  tenant_id: string;
  file_name: string;
  file_size_bytes: number;
  duration_seconds: number;
  status: JobStatus;
  current_step: StepName;
  progress_percent: number;
  created_at: string;
  updated_at: string;
  completed_at: string | null;
  transcript_id: string | null;
}

export interface JobDetail extends Job {
  pipeline_steps: PipelineStep[];
  agent_decision: AgentDecision | null;
  error: string | null;
}

export interface PipelineStep {
  step_name: StepName;
  status: StepStatus;
  progress_percent: number;
  provider: string | null;
  model: string | null;
  duration_ms: number | null;
  started_at: string | null;
  completed_at: string | null;
  result: Record<string, unknown> | null;
  error: string | null;
}

export interface AgentDecision {
  agent_type: string;
  provider_selected: string;
  model_selected: string;
  confidence: number;
  reasoning: string;
}

export interface UploadRequest {
  file: File;
  language: string;
  provider: Provider;
  diarization: boolean;
  expected_speakers: number;
  priority: Priority;
  metadata?: Record<string, string>;
}

export interface UploadResponse {
  job_id: string;
  status: "queued";
  estimated_wait_seconds: number;
}

export interface JobFilters {
  status?: JobStatus;
  sort_by?: "created_at" | "updated_at" | "status";
  sort_order?: "asc" | "desc";
  page?: number;
  page_size?: number;
}
```

## 3.2 API Client Functions

```typescript
// src/lib/api/jobs.ts

import { apiClient } from "./client";
import { uploadFile } from "@/lib/upload/upload-manager";
import type { Job, JobDetail, JobFilters, UploadResponse } from "@/types/jobs";
import type { ApiResponse } from "@/types/api";

export const jobsApi = {
  list: (filters: JobFilters) =>
    apiClient.get<ApiResponse<Job[]>>("/v1/jobs", { params: filters }).then((r) => r.data),

  get: (id: string) =>
    apiClient.get<ApiResponse<JobDetail>>(`/v1/jobs/${id}`).then((r) => r.data.data),

  cancel: (id: string) =>
    apiClient.delete(`/v1/jobs/${id}`),
};
```

## 3.3 Component Props

```typescript
interface FileDropzoneProps {
  onFilesSelected: (files: File[]) => void;
  maxFileSize: number;
  acceptedFormats: string[];
  multiple?: boolean;
  disabled?: boolean;
}

interface UploadFileListProps {
  files: UploadFile[];
  onRemove: (id: string) => void;
}

interface PipelineConfigFormProps {
  config: PipelineConfig;
  onChange: (config: Partial<PipelineConfig>) => void;
}

interface UploadProgressProps {
  progress: number;
  speed?: string;
  eta?: string;
}

interface UploadSuccessProps {
  jobId: string;
  estimatedWait: number;
}
```

---

# 4. Module U4: Real-Time STT

## 4.1 TypeScript Types

```typescript
// src/types/streaming.ts

export type ConnectionStatus = "disconnected" | "connecting" | "connected" | "reconnecting";

export interface SessionConfig {
  language: string;
  provider: Provider;
  vocabulary?: string[];
  sample_rate: number;
  encoding: "pcm_s16le";
  interim_results: boolean;
  max_duration_seconds: number;
}

export interface StreamSegment {
  type: "partial" | "final";
  text: string;
  start_ms?: number;
  end_ms?: number;
  confidence?: number;
  segment_index: number;
  speaker?: string;
  words?: WordTiming[];
}

export interface WordTiming {
  text: string;
  start_ms: number;
  end_ms: number;
  confidence: number;
}

export interface SessionSummary {
  session_id: string;
  full_transcript: string;
  duration_ms: number;
  word_count: number;
  segment_count: number;
}
```

## 4.2 React Query Hooks

```typescript
// src/hooks/use-streaming-stt.ts

import { useCallback, useRef } from "react";
import { WebSocketManager } from "@/lib/websocket/manager";
import { AudioCaptureManager } from "@/lib/websocket/audio-capture";
import { useStreamingStore } from "@/stores/streaming-store";
import type { SessionConfig } from "@/types/streaming";

export function useStreamingSTT() {
  const wsRef = useRef<WebSocketManager | null>(null);
  const audioRef = useRef<AudioCaptureManager | null>(null);
  const store = useStreamingStore();

  const start = useCallback(async (deviceId: string, config: SessionConfig) => {
    const wsUrl = process.env.NEXT_PUBLIC_WS_URL!;
    const token = document.cookie.match(/uv_access_token=([^;]+)/)?.[1] ?? "";

    wsRef.current = new WebSocketManager({
      url: `${wsUrl}/v1/stream/stt`,
      token,
      onStatusChange: store.setConnectionStatus,
      onMessage: (msg) => {
        switch (msg.type) {
          case "session_started":
            store.setSession(msg.session_id);
            break;
          case "partial":
            store.setPartial(msg.text);
            break;
          case "final":
            store.addSegment({
              type: "final", text: msg.text,
              startMs: msg.start_ms, endMs: msg.end_ms,
              confidence: msg.confidence, segmentIndex: msg.segment_index,
              words: msg.words,
            });
            break;
          case "session_end":
            store.updateStats(msg.duration_ms, msg.word_count, msg.segment_count);
            break;
          case "error":
            console.error("STT error:", msg.code, msg.message);
            break;
        }
      },
    });

    wsRef.current.connect();
    wsRef.current.sendConfig({ ...config, type: "session_config" } as any);

    audioRef.current = new AudioCaptureManager();
    await audioRef.current.start(deviceId, (frame) => {
      wsRef.current?.sendAudioFrame(frame);
    });
  }, [store]);

  const stop = useCallback(() => {
    wsRef.current?.endStream();
    audioRef.current?.stop();
    wsRef.current?.disconnect();
    wsRef.current = null;
    audioRef.current = null;
  }, []);

  return {
    start,
    stop,
    sessionId: store.sessionId,
    connectionStatus: store.connectionStatus,
    segments: store.segments,
    currentPartial: store.currentPartial,
    durationMs: store.durationMs,
    wordCount: store.wordCount,
    segmentCount: store.segmentCount,
    reset: store.reset,
  };
}
```

## 4.3 Component Props

```typescript
interface SessionConfigPanelProps {
  config: SessionConfig;
  onChange: (config: Partial<SessionConfig>) => void;
  disabled?: boolean;
}

interface MicrophoneSelectorProps {
  selectedDeviceId: string | null;
  onSelect: (deviceId: string) => void;
}

interface RecordControlsProps {
  isRecording: boolean;
  onStart: () => void;
  onStop: () => void;
}

interface ConnectionIndicatorProps {
  status: ConnectionStatus;
}

interface StreamingTranscriptProps {
  segments: StreamSegment[];
  currentPartial: string | null;
  autoScroll: boolean;
  onAutoScrollToggle: () => void;
}

interface SessionStatsProps {
  durationMs: number;
  wordCount: number;
  segmentCount: number;
}

interface AudioLevelMeterProps {
  level: number;  // 0-1
}

interface SessionSummaryProps {
  summary: SessionSummary;
  onSave: () => void;
  onDiscard: () => void;
}
```

---

# 5. Module U5: Job Management

## 5.1 API Client Functions

```typescript
// (Already defined in src/lib/api/jobs.ts — Section 3.2)
// jobsApi.list(), jobsApi.get(), jobsApi.cancel()
```

## 5.2 React Query Hooks

```typescript
// src/hooks/use-jobs.ts
// (Defined in Phase 4, Section 5.4)
// useJobs(filters), useJob(id), useCancelJob()
```

## 5.3 Component Props

```typescript
interface JobListPageProps {
  // Page component — no external props, uses hooks internally
}

interface PipelineViewerProps {
  steps: PipelineStep[];
  currentStep: StepName;
}

interface PipelineStepProps {
  step: PipelineStep;
  isActive: boolean;
  isFinal: boolean;
}

interface StepDetailProps {
  step: PipelineStep;
}

interface AgentDecisionBlockProps {
  decision: AgentDecision;
}

interface JobActionsProps {
  job: JobDetail;
  onCancel: () => void;
  isCancelling: boolean;
}
```

---

# 6. Module U6: Transcript Viewer

## 6.1 TypeScript Types

```typescript
// src/types/transcripts.ts

export interface Transcript {
  transcript_id: string;
  job_id: string;
  tenant_id: string;
  title: string;
  status: "processing" | "completed";
  language: string;
  duration_seconds: number;
  word_count: number;
  created_at: string;
  updated_at: string;
  version: number;

  full_text: string;
  segments: TranscriptSegment[];
  speakers: Speaker[];
  enrichments: Enrichments;
  tags: string[];
  folder_id: string | null;
}

export interface TranscriptSegment {
  segment_index: number;
  text: string;
  start_ms: number;
  end_ms: number;
  speaker_id: string;
  confidence: number;
  words?: WordTiming[];
}

export interface Speaker {
  speaker_id: string;
  label: string;
  speaking_time_ms: number;
  segment_count: number;
}

export interface Enrichments {
  summary: Summary | null;
  entities: Entity[];
  action_items: ActionItem[];
  topics: string[];
  sentiment: Sentiment | null;
  pii_entities: PIIEntity[];
}

export interface Summary {
  brief: string;
  detailed: string;
}

export interface Entity {
  text: string;
  type: "PERSON" | "ORG" | "DATE" | "LOCATION" | "PRODUCT" | "EVENT";
  count: number;
}

export interface ActionItem {
  text: string;
  assignee: string | null;
  due_date: string | null;
  completed: boolean;
}

export interface Sentiment {
  overall: "positive" | "negative" | "neutral" | "mixed";
  score: number;
}

export interface PIIEntity {
  text: string;
  type: "EMAIL" | "PHONE" | "SSN" | "CREDIT_CARD" | "ADDRESS" | "NAME";
  start_offset: number;
  end_offset: number;
  redacted: boolean;
}

export interface TranscriptVersion {
  version: number;
  created_at: string;
  created_by: string;
  changes_count: number;
}

export interface TranscriptEditRequest {
  updates: Array<{ segment_index: number; text: string }>;
  title?: string;
}

export interface TranscriptListItem {
  transcript_id: string;
  title: string;
  language: string;
  duration_seconds: number;
  word_count: number;
  status: string;
  created_at: string;
  tags: string[];
}

export interface TranscriptSearchResult {
  transcript_id: string;
  title: string;
  language: string;
  created_at: string;
  snippet: string;
  match_count: number;
}

export type ExportFormat = "srt" | "vtt" | "txt" | "docx" | "pdf" | "json" | "csv";
```

## 6.2 API Client Functions

```typescript
// src/lib/api/transcripts.ts

import { apiClient } from "./client";
import type {
  Transcript, TranscriptListItem, TranscriptSearchResult,
  TranscriptEditRequest, TranscriptVersion, ExportFormat,
} from "@/types/transcripts";
import type { ApiResponse, PaginationParams } from "@/types/api";

export const transcriptsApi = {
  list: (params: PaginationParams & { search?: string; language?: string; tag?: string; folder_id?: string }) =>
    apiClient.get<ApiResponse<TranscriptListItem[]>>("/v1/transcripts", { params }).then((r) => r.data),

  get: (id: string) =>
    apiClient.get<ApiResponse<Transcript>>(`/v1/transcripts/${id}`).then((r) => r.data.data),

  edit: (id: string, data: TranscriptEditRequest) =>
    apiClient.patch<ApiResponse<Transcript>>(`/v1/transcripts/${id}`, data).then((r) => r.data.data),

  export: (id: string, format: ExportFormat, options: { include_speakers?: boolean; include_timestamps?: boolean }) =>
    apiClient.get(`/v1/transcripts/${id}/export`, {
      params: { format, ...options },
      responseType: "blob",
    }).then((r) => r.data as Blob),

  search: (query: string, params?: PaginationParams) =>
    apiClient.get<ApiResponse<TranscriptSearchResult[]>>("/v1/transcripts/search", {
      params: { q: query, ...params },
    }).then((r) => r.data),

  getVersions: (id: string) =>
    apiClient.get<ApiResponse<TranscriptVersion[]>>(`/v1/transcripts/${id}/versions`).then((r) => r.data.data),
};
```

## 6.3 React Query Hooks

```typescript
// src/hooks/use-transcripts.ts

export function useTranscript(id: string) {
  return useQuery({
    queryKey: queryKeys.transcripts.detail(id),
    queryFn: () => transcriptsApi.get(id),
    staleTime: 2 * 60_000,
  });
}

export function useEditTranscript(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: TranscriptEditRequest) => transcriptsApi.edit(id, data),
    onMutate: async (editData) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.transcripts.detail(id) });
      const previous = queryClient.getQueryData<Transcript>(queryKeys.transcripts.detail(id));

      if (previous) {
        const updated = { ...previous };
        editData.updates.forEach(({ segment_index, text }) => {
          if (updated.segments[segment_index]) {
            updated.segments[segment_index] = { ...updated.segments[segment_index], text };
          }
        });
        queryClient.setQueryData(queryKeys.transcripts.detail(id), updated);
      }

      return { previous };
    },
    onError: (_err, _data, context) => {
      if (context?.previous) {
        queryClient.setQueryData(queryKeys.transcripts.detail(id), context.previous);
      }
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.transcripts.detail(id) });
      queryClient.invalidateQueries({ queryKey: queryKeys.transcripts.versions(id) });
    },
  });
}

export function useTranscriptVersions(id: string) {
  return useQuery({
    queryKey: queryKeys.transcripts.versions(id),
    queryFn: () => transcriptsApi.getVersions(id),
  });
}

export function useExportTranscript() {
  return useMutation({
    mutationFn: ({ id, format, options }: {
      id: string; format: ExportFormat; options: { include_speakers?: boolean; include_timestamps?: boolean };
    }) => transcriptsApi.export(id, format, options),
    onSuccess: (blob, { format }) => {
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `transcript.${format}`;
      a.click();
      URL.revokeObjectURL(url);
    },
  });
}
```

## 6.4 Component Props

```typescript
interface TranscriptViewerProps {
  segments: TranscriptSegment[];
  speakers: Speaker[];
  activeSegmentIndex?: number;
  onSegmentClick?: (index: number) => void;
  onSegmentEdit?: (index: number, text: string) => void;
  editingIndex: number | null;
  onEditStart: (index: number) => void;
  onEditCancel: () => void;
}

interface SegmentRowProps {
  segment: TranscriptSegment;
  speaker: Speaker;
  speakerColor: string;
  isActive: boolean;
  isEditing: boolean;
  onEdit: () => void;
  onSave: (text: string) => void;
  onCancel: () => void;
}

interface EnrichmentPanelProps {
  enrichments: Enrichments;
}

interface VersionHistoryDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  versions: TranscriptVersion[];
  currentVersion: number;
}

interface SpeakerPanelProps {
  speakers: Speaker[];
  onRename: (speakerId: string, label: string) => void;
}

interface AudioSyncPlayerProps {
  audioUrl: string;
  segments: TranscriptSegment[];
  onTimeUpdate: (currentTimeMs: number) => void;
}
```

---

# 7. Module U7: Transcript Search

## 7.1 React Query Hooks

```typescript
// src/hooks/use-transcript-search.ts

export function useTranscripts(filters: TranscriptFilters) {
  return useInfiniteQuery({
    queryKey: queryKeys.transcripts.list(filters),
    queryFn: ({ pageParam = 1 }) => transcriptsApi.list({ ...filters, page: pageParam }),
    getNextPageParam: (lastPage) =>
      lastPage.meta && lastPage.meta.page < lastPage.meta.total_pages
        ? lastPage.meta.page + 1
        : undefined,
    staleTime: 2 * 60_000,
  });
}

export function useTranscriptSearch(query: string) {
  const debouncedQuery = useDebounce(query, 300);
  return useQuery({
    queryKey: queryKeys.transcripts.search(debouncedQuery),
    queryFn: () => transcriptsApi.search(debouncedQuery),
    enabled: debouncedQuery.length >= 2,
    staleTime: 60_000,
  });
}
```

## 7.2 Component Props

```typescript
interface TranscriptSearchBarProps {
  value: string;
  onChange: (value: string) => void;
  onClear: () => void;
}

interface SearchFiltersProps {
  filters: TranscriptFilters;
  onChange: (filters: Partial<TranscriptFilters>) => void;
}

interface TranscriptFilters {
  search?: string;
  language?: string;
  tag?: string;
  folder_id?: string;
  sort_by?: "created_at" | "updated_at" | "title";
  sort_order?: "asc" | "desc";
}

interface SearchResultCardProps {
  result: TranscriptSearchResult;
  onClick: () => void;
}
```

---

# 8. Module U8: Export

## 8.1 Component Props

```typescript
interface ExportDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  transcriptId: string;
  transcriptTitle: string;
}

interface FormatSelectorProps {
  selected: ExportFormat;
  onChange: (format: ExportFormat) => void;
}

interface ExportOptionsProps {
  includeSpeakers: boolean;
  includeTimestamps: boolean;
  onChangeIncludeSpeakers: (value: boolean) => void;
  onChangeIncludeTimestamps: (value: boolean) => void;
}

interface FormatPreviewProps {
  format: ExportFormat;
  sampleSegments: TranscriptSegment[];
  includeSpeakers: boolean;
  includeTimestamps: boolean;
}
```

---

# 9. Module U9: TTS Playground

## 9.1 TypeScript Types

```typescript
// src/types/tts.ts

export interface Voice {
  voice_id: string;
  name: string;
  language: string;
  gender: "male" | "female";
  provider: "local" | string;
  preview_url: string | null;
}

export interface SynthesizeRequest {
  text: string;
  voice_id: string;
  language: string;
  format: "mp3" | "wav";
  sample_rate: number;
  speed: number;
  pitch: number;
  ssml: boolean;
}

export interface SynthesizeResponse {
  request_id: string;
  audio_url: string;
  duration_ms: number;
  format: string;
  sample_rate: number;
  file_size_bytes: number;
  characters_consumed: number;
  cached: boolean;
  provider: string;
  voice_id: string;
}
```

## 9.2 API Client Functions

```typescript
// src/lib/api/tts.ts

import { apiClient } from "./client";
import type { Voice, SynthesizeRequest, SynthesizeResponse } from "@/types/tts";
import type { ApiResponse } from "@/types/api";

export const ttsApi = {
  listVoices: (params?: { language?: string; gender?: string }) =>
    apiClient.get<ApiResponse<Voice[]>>("/v1/tts/voices", { params }).then((r) => r.data.data),

  synthesize: (data: SynthesizeRequest) =>
    apiClient.post<ApiResponse<SynthesizeResponse>>("/v1/tts/synthesize", data).then((r) => r.data.data),
};
```

## 9.3 React Query Hooks

```typescript
// src/hooks/use-tts.ts

export function useVoices(filters?: { language?: string; gender?: string }) {
  return useQuery({
    queryKey: queryKeys.tts.voices(filters),
    queryFn: () => ttsApi.listVoices(filters),
    staleTime: 30 * 60_000,
  });
}

export function useSynthesize() {
  return useMutation({
    mutationFn: (data: SynthesizeRequest) => ttsApi.synthesize(data),
  });
}
```

## 9.4 Component Props

```typescript
interface TTSTextInputProps {
  value: string;
  onChange: (value: string) => void;
  maxLength: number;
  isSSML: boolean;
  onSSMLToggle: () => void;
}

interface VoiceBrowserProps {
  voices: Voice[];
  selectedVoiceId: string | null;
  onSelect: (voiceId: string) => void;
  onPreview: (voiceId: string) => void;
  languageFilter: string;
  genderFilter: string;
  onLanguageChange: (lang: string) => void;
  onGenderChange: (gender: string) => void;
}

interface TTSControlsProps {
  speed: number;
  pitch: number;
  format: "mp3" | "wav";
  onSpeedChange: (speed: number) => void;
  onPitchChange: (pitch: number) => void;
  onFormatChange: (format: "mp3" | "wav") => void;
}

interface TTSAudioPlayerProps {
  audioUrl: string | null;
  duration: number;
  fileSize: number;
  charactersConsumed: number;
  onDownload: () => void;
}
```

---

# 10. Module U10: Billing & Usage

## 10.1 TypeScript Types

```typescript
// src/types/billing.ts

export interface UsageSummary {
  tenant_id: string;
  period: string;
  usage: UsageMetrics;
  costs: CostBreakdown;
  quotas: QuotaStatus;
}

export interface UsageMetrics {
  stt_minutes: number;
  stt_minutes_local: number;
  stt_minutes_api: number;
  streaming_minutes: number;
  tts_characters: number;
  storage_gb: number;
  api_calls: number;
  translation_characters: number;
}

export interface CostBreakdown {
  stt_local: number;
  stt_api: number;
  streaming: number;
  tts: number;
  storage: number;
  translation: number;
  total: number;
  currency: string;
}

export interface QuotaStatus {
  stt_minutes_limit: number;
  stt_minutes_used: number;
  stt_minutes_remaining: number;
  storage_gb_limit: number;
  storage_gb_used: number;
  concurrent_streams_limit: number;
}

export interface DailyUsage {
  date: string;
  stt_minutes: number;
  streaming_minutes: number;
  tts_characters: number;
  api_calls: number;
}

export interface Plan {
  plan_id: string;
  name: string;
  limits: Record<string, number>;
  pricing: Record<string, number>;
}
```

## 10.2 API Client Functions

```typescript
// src/lib/api/billing.ts

import { apiClient } from "./client";
import type { UsageSummary, DailyUsage, Plan } from "@/types/billing";
import type { ApiResponse } from "@/types/api";

export const billingApi = {
  getUsage: (period: string = "current") =>
    apiClient.get<ApiResponse<UsageSummary>>("/v1/billing/usage", { params: { period } })
      .then((r) => r.data.data),

  getDailyUsage: (from: string, to: string) =>
    apiClient.get<ApiResponse<DailyUsage[]>>("/v1/billing/usage/daily", { params: { from, to } })
      .then((r) => r.data.data),

  getPlan: () =>
    apiClient.get<ApiResponse<Plan>>("/v1/billing/plan").then((r) => r.data.data),
};
```

## 10.3 React Query Hooks

```typescript
// src/hooks/use-billing.ts

export function useUsage(period: string = "current") {
  return useQuery({
    queryKey: queryKeys.billing.usage(period),
    queryFn: () => billingApi.getUsage(period),
    staleTime: 5 * 60_000,
  });
}

export function useDailyUsage(from: string, to: string) {
  return useQuery({
    queryKey: queryKeys.billing.daily(from, to),
    queryFn: () => billingApi.getDailyUsage(from, to),
    staleTime: 5 * 60_000,
  });
}

export function usePlan() {
  return useQuery({
    queryKey: queryKeys.billing.plan,
    queryFn: billingApi.getPlan,
    staleTime: 30 * 60_000,
  });
}
```

## 10.4 Component Props

```typescript
interface UsageOverviewProps {
  usage: UsageMetrics;
  loading?: boolean;
}

interface QuotaSectionProps {
  quotas: QuotaStatus;
}

interface DailyUsageChartProps {
  data: DailyUsage[];
  dateRange: { from: string; to: string };
  onDateRangeChange: (from: string, to: string) => void;
}

interface CostBreakdownTableProps {
  costs: CostBreakdown;
  usage: UsageMetrics;
}

interface PlanCardProps {
  plan: Plan;
}
```

---

# 11. Module U11: Webhook Management

## 11.1 TypeScript Types

```typescript
// src/types/webhooks.ts

export type WebhookEvent = "job.completed" | "job.failed" | "quota.warning" | "agent.escalation";

export interface Webhook {
  webhook_id: string;
  url: string;
  events: WebhookEvent[];
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface WebhookDelivery {
  delivery_id: string;
  webhook_id: string;
  event_type: WebhookEvent;
  status_code: number | null;
  response_time_ms: number | null;
  attempt: number;
  max_attempts: number;
  delivered_at: string;
  next_retry_at: string | null;
  request_body: string;
  response_body: string | null;
  error: string | null;
}

export interface CreateWebhookRequest {
  url: string;
  events: WebhookEvent[];
  secret: string;
  enabled: boolean;
}

export interface UpdateWebhookRequest {
  url?: string;
  events?: WebhookEvent[];
  enabled?: boolean;
}
```

## 11.2 API Client Functions

```typescript
// src/lib/api/webhooks.ts

import { apiClient } from "./client";
import type { Webhook, WebhookDelivery, CreateWebhookRequest, UpdateWebhookRequest } from "@/types/webhooks";
import type { ApiResponse } from "@/types/api";

export const webhooksApi = {
  list: () =>
    apiClient.get<ApiResponse<Webhook[]>>("/v1/webhooks").then((r) => r.data.data),

  create: (data: CreateWebhookRequest) =>
    apiClient.post<ApiResponse<Webhook>>("/v1/webhooks", data).then((r) => r.data.data),

  update: (id: string, data: UpdateWebhookRequest) =>
    apiClient.put<ApiResponse<Webhook>>(`/v1/webhooks/${id}`, data).then((r) => r.data.data),

  delete: (id: string) =>
    apiClient.delete(`/v1/webhooks/${id}`),

  listDeliveries: (webhookId: string) =>
    apiClient.get<ApiResponse<WebhookDelivery[]>>(`/v1/webhooks/${webhookId}/deliveries`)
      .then((r) => r.data.data),
};
```

## 11.3 React Query Hooks

```typescript
// src/hooks/use-webhooks.ts

export function useWebhooks() {
  return useQuery({ queryKey: queryKeys.webhooks.all, queryFn: webhooksApi.list });
}

export function useCreateWebhook() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateWebhookRequest) => webhooksApi.create(data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.webhooks.all }),
  });
}

export function useUpdateWebhook() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateWebhookRequest }) => webhooksApi.update(id, data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.webhooks.all }),
  });
}

export function useDeleteWebhook() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => webhooksApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.webhooks.all }),
  });
}

export function useWebhookDeliveries(webhookId: string) {
  return useQuery({
    queryKey: queryKeys.webhooks.deliveries(webhookId),
    queryFn: () => webhooksApi.listDeliveries(webhookId),
    enabled: !!webhookId,
  });
}
```

## 11.4 Component Props

```typescript
interface WebhookTableProps {
  webhooks: Webhook[];
  onEdit: (webhook: Webhook) => void;
  onDelete: (webhookId: string) => void;
  onToggle: (webhookId: string, enabled: boolean) => void;
  onViewDeliveries: (webhookId: string) => void;
}

interface WebhookFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  webhook?: Webhook;
  onSubmit: (data: CreateWebhookRequest | UpdateWebhookRequest) => void;
  isSubmitting: boolean;
}

interface DeliveryLogProps {
  deliveries: WebhookDelivery[];
  webhookId: string;
}
```

---

# 12. Module U12: Notification Center

## 12.1 TypeScript Types

```typescript
// src/types/notifications.ts

export type NotificationType = "job.completed" | "job.failed" | "quota.warning" | "agent.escalation";

export interface InAppNotification {
  notification_id: string;
  user_id: string;
  type: NotificationType;
  title: string;
  message: string;
  data: Record<string, string>;
  read: boolean;
  created_at: string;
}
```

## 12.2 API Client Functions

```typescript
// src/lib/api/notifications.ts

import { apiClient } from "./client";
import type { InAppNotification } from "@/types/notifications";
import type { ApiResponse } from "@/types/api";

export const notificationsApi = {
  list: (params?: { read?: boolean; page_size?: number }) =>
    apiClient.get<ApiResponse<InAppNotification[]>>("/v1/notifications", { params })
      .then((r) => r.data.data),

  markRead: (id: string) =>
    apiClient.put(`/v1/notifications/${id}/read`),
};
```

## 12.3 React Query Hooks

```typescript
// src/hooks/use-notifications.ts

export function useNotifications(params?: { read?: boolean; page_size?: number }) {
  return useQuery({
    queryKey: queryKeys.notifications.all,
    queryFn: () => notificationsApi.list(params),
    refetchInterval: 30_000,
  });
}

export function useUnreadCount() {
  return useQuery({
    queryKey: queryKeys.notifications.unreadCount,
    queryFn: async () => {
      const notifications = await notificationsApi.list({ read: false, page_size: 100 });
      return notifications.length;
    },
    refetchInterval: 30_000,
  });
}

export function useMarkNotificationRead() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => notificationsApi.markRead(id),
    onMutate: async (id) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.notifications.all });
      const previous = queryClient.getQueryData<InAppNotification[]>(queryKeys.notifications.all);
      if (previous) {
        queryClient.setQueryData(
          queryKeys.notifications.all,
          previous.map((n) => (n.notification_id === id ? { ...n, read: true } : n))
        );
      }
      return { previous };
    },
    onError: (_err, _id, context) => {
      if (context?.previous) queryClient.setQueryData(queryKeys.notifications.all, context.previous);
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.notifications.all });
      queryClient.invalidateQueries({ queryKey: queryKeys.notifications.unreadCount });
    },
  });
}
```

## 12.4 Component Props

```typescript
interface NotificationBellProps {
  unreadCount: number;
  onClick: () => void;
}

interface NotificationDropdownProps {
  notifications: InAppNotification[];
  onNotificationClick: (notification: InAppNotification) => void;
  onMarkRead: (id: string) => void;
  onMarkAllRead: () => void;
}

interface NotificationItemProps {
  notification: InAppNotification;
  onClick: () => void;
  onMarkRead: () => void;
}
```

---

# 13. Module U13: Settings

## 13.1 TypeScript Types

```typescript
// src/types/config.ts

export interface STTConfig {
  default_provider: string;
  provider_strategy: "local_only" | "api_only" | "local_preferred" | "cost_optimized";
  fallback_chain: string[];
  default_model: string;
  language: string;
  punctuation: boolean;
  profanity_filter: boolean;
  vocabulary_ids: string[];
  diarization_default: boolean;
}

export interface PipelineConfig {
  enrichments: {
    summary: boolean;
    entities: boolean;
    action_items: boolean;
    topics: boolean;
    sentiment: boolean;
    pii_detection: boolean;
    translation: boolean;
  };
  translation_targets: string[];
}

export interface Vocabulary {
  vocabulary_id: string;
  name: string;
  words: VocabularyWord[];
  created_at: string;
}

export interface VocabularyWord {
  word: string;
  boost: number;
}

export interface CreateVocabularyRequest {
  name: string;
  words: VocabularyWord[];
}
```

## 13.2 API Client Functions

```typescript
// src/lib/api/config.ts

import { apiClient } from "./client";
import type { STTConfig, PipelineConfig, Vocabulary, CreateVocabularyRequest } from "@/types/config";
import type { ApiResponse } from "@/types/api";

export const configApi = {
  getSTTConfig: () =>
    apiClient.get<ApiResponse<STTConfig>>("/v1/config/stt").then((r) => r.data.data),

  updatePipeline: (data: Partial<PipelineConfig>) =>
    apiClient.put<ApiResponse<PipelineConfig>>("/v1/config/pipeline", data).then((r) => r.data.data),

  listVocabularies: () =>
    apiClient.get<ApiResponse<Vocabulary[]>>("/v1/vocabularies").then((r) => r.data.data),

  createVocabulary: (data: CreateVocabularyRequest) =>
    apiClient.post<ApiResponse<Vocabulary>>("/v1/vocabularies", data).then((r) => r.data.data),
};
```

## 13.3 React Query Hooks

```typescript
// src/hooks/use-config.ts

export function useSTTConfig() {
  return useQuery({
    queryKey: queryKeys.config.stt,
    queryFn: configApi.getSTTConfig,
    staleTime: 5 * 60_000,
  });
}

export function useUpdatePipeline() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: Partial<PipelineConfig>) => configApi.updatePipeline(data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.config.stt }),
  });
}

export function useVocabularies() {
  return useQuery({
    queryKey: queryKeys.config.vocabularies,
    queryFn: configApi.listVocabularies,
  });
}

export function useCreateVocabulary() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateVocabularyRequest) => configApi.createVocabulary(data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.config.vocabularies }),
  });
}
```

## 13.4 Component Props

```typescript
interface STTConfigFormProps {
  config: STTConfig;
  onSave: (config: Partial<STTConfig>) => void;
  isSaving: boolean;
}

interface PipelineConfigFormProps {
  config: PipelineConfig;
  onSave: (config: Partial<PipelineConfig>) => void;
  isSaving: boolean;
}

interface VocabularyEditorProps {
  vocabularies: Vocabulary[];
  onCreateNew: (data: CreateVocabularyRequest) => void;
  onDelete: (id: string) => void;
}

interface VocabularyFormProps {
  vocabulary?: Vocabulary;
  onSubmit: (data: CreateVocabularyRequest) => void;
  isSubmitting: boolean;
}
```

---

**End of Part 1.** Part 2 covers Admin Modules U14-U19.
