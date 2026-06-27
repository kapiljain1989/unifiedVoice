# UnifiedVoice — UI Phase 6 LLD Part 2: Admin Modules (U14-U19)

| Field | Value |
|-------|-------|
| **Status** | Draft — Awaiting Approval |
| **Date** | 2026-06-27 |
| **Version** | 1.0 |
| **Depends On** | `UI-PHASE-6-LLD-PART1-USER-MODULES.md` |

---

## Table of Contents

1. [Module U14: Admin System Health](#1-module-u14-admin-system-health)
2. [Module U15: Admin Tenant Management](#2-module-u15-admin-tenant-management)
3. [Module U16: Admin Feature Flags](#3-module-u16-admin-feature-flags)
4. [Module U17: Admin Model Management](#4-module-u17-admin-model-management)
5. [Module U18: Admin Dead Letter Queue](#5-module-u18-admin-dead-letter-queue)
6. [Module U19: Admin Analytics](#6-module-u19-admin-analytics)
7. [Cross-Module Summary](#7-cross-module-summary)

---

# 1. Module U14: Admin System Health

## 1.1 TypeScript Types

```typescript
// src/types/admin.ts

export type ServiceStatus = "UP" | "DOWN" | "DEGRADED";

export interface SystemHealth {
  services: ServiceHealth[];
  infrastructure: InfraHealth;
  gpu: GPUHealth[];
  timestamp: string;
}

export interface ServiceHealth {
  name: string;
  status: ServiceStatus;
  last_check: string;
  latency_ms?: number;
  error_rate?: number;
}

export interface InfraHealth {
  postgresql: InfraComponent;
  redis: InfraComponent;
  kafka: InfraComponent;
  minio: InfraComponent;
  elasticsearch: InfraComponent;
}

export interface InfraComponent {
  status: ServiceStatus;
  details: Record<string, string | number>;
}

export interface GPUHealth {
  gpu_id: string;
  node: string;
  model_name: string;
  gpu_type: string;
  memory_used_gb: number;
  memory_total_gb: number;
  utilization_percent: number;
  temperature_celsius: number;
  loaded_model: string | null;
}
```

## 1.2 API Client Functions

```typescript
// src/lib/api/admin.ts

import { apiClient } from "./client";
import type {
  SystemHealth, Tenant, FeatureFlag, DeadLetterEntry,
  ModelInfo, ModelVersion, ModelMetrics, TrainingRun,
  GPUAllocation, TriggerTrainingRequest, DeployVersionRequest,
  ResolveAction,
} from "@/types/admin";
import type { ApiResponse } from "@/types/api";

export const adminApi = {
  // System Health
  getSystemHealth: () =>
    apiClient.get<ApiResponse<SystemHealth>>("/v1/admin/system/health").then((r) => r.data.data),

  // Tenants
  listTenants: (params?: { search?: string; page?: number }) =>
    apiClient.get<ApiResponse<Tenant[]>>("/v1/admin/tenants", { params }).then((r) => r.data),

  // Feature Flags
  listFeatureFlags: () =>
    apiClient.get<ApiResponse<FeatureFlag[]>>("/v1/admin/feature-flags").then((r) => r.data.data),

  updateFeatureFlag: (flagId: string, data: { enabled?: boolean; tenant_overrides?: Record<string, boolean> }) =>
    apiClient.put<ApiResponse<FeatureFlag>>(`/v1/admin/feature-flags/${flagId}`, data).then((r) => r.data.data),

  // Dead Letter Queue
  listDLQ: () =>
    apiClient.get<ApiResponse<DeadLetterEntry[]>>("/v1/admin/dead-letter-queue").then((r) => r.data.data),

  resolveDLQ: (id: string, action: ResolveAction) =>
    apiClient.post(`/v1/admin/dead-letter-queue/${id}/resolve`, action),

  // Models
  listModels: () =>
    apiClient.get<ApiResponse<ModelInfo[]>>("/v1/admin/models").then((r) => r.data.data),

  deployVersion: (modelId: string, data: DeployVersionRequest) =>
    apiClient.post<ApiResponse<ModelVersion>>(`/v1/admin/models/${modelId}/versions`, data)
      .then((r) => r.data.data),

  getModelMetrics: (modelId: string) =>
    apiClient.get<ApiResponse<ModelMetrics>>(`/v1/admin/models/${modelId}/metrics`).then((r) => r.data.data),

  // Training
  triggerTraining: (data: TriggerTrainingRequest) =>
    apiClient.post<ApiResponse<TrainingRun>>("/v1/admin/training/runs", data).then((r) => r.data.data),

  listTrainingRuns: () =>
    apiClient.get<ApiResponse<TrainingRun[]>>("/v1/admin/training/runs").then((r) => r.data.data),

  getTrainingRun: (runId: string) =>
    apiClient.get<ApiResponse<TrainingRun>>(`/v1/admin/training/runs/${runId}`).then((r) => r.data.data),

  // GPU
  getGPUStatus: () =>
    apiClient.get<ApiResponse<GPUAllocation[]>>("/v1/admin/gpu/status").then((r) => r.data.data),

  // Config
  updateGlobalConfig: (data: Record<string, unknown>) =>
    apiClient.post("/v1/admin/config", data),
};
```

## 1.3 React Query Hooks

```typescript
// src/hooks/use-admin-health.ts

import { useQuery } from "@tanstack/react-query";
import { queryKeys } from "@/lib/api/query-keys";
import { adminApi } from "@/lib/api/admin";

export function useSystemHealth() {
  return useQuery({
    queryKey: queryKeys.admin.health,
    queryFn: adminApi.getSystemHealth,
    refetchInterval: 30_000,
    staleTime: 0,
  });
}
```

## 1.4 Component Props

```typescript
interface ServiceHealthGridProps {
  services: ServiceHealth[];
}

interface ServiceCardProps {
  service: ServiceHealth;
  onClick?: () => void;
}

interface InfraStatusPanelProps {
  infrastructure: InfraHealth;
}

interface InfraRowProps {
  name: string;
  component: InfraComponent;
}

interface GPUUtilizationCardsProps {
  gpus: GPUHealth[];
}

interface GPUCardProps {
  gpu: GPUHealth;
}

interface SystemStatusBannerProps {
  services: ServiceHealth[];
}
```

---

# 2. Module U15: Admin Tenant Management

## 2.1 TypeScript Types

```typescript
// src/types/admin.ts (continued)

export interface Tenant {
  tenant_id: string;
  name: string;
  plan: string;
  member_count: number;
  created_at: string;
  status: "active" | "suspended";
  usage_summary: {
    stt_minutes: number;
    storage_gb: number;
    total_cost: number;
  };
  feature_overrides: Record<string, boolean>;
}
```

## 2.2 React Query Hooks

```typescript
// src/hooks/use-admin-tenants.ts

export function useTenants(filters?: { search?: string; page?: number }) {
  return useQuery({
    queryKey: queryKeys.admin.tenants(filters),
    queryFn: () => adminApi.listTenants(filters),
    staleTime: 60_000,
  });
}
```

## 2.3 Component Props

```typescript
interface TenantTableProps {
  tenants: Tenant[];
  onRowClick: (tenantId: string) => void;
}

interface TenantDetailDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  tenant: Tenant | null;
}

interface TenantFeatureOverridesProps {
  tenant: Tenant;
  flags: FeatureFlag[];
  onToggle: (flagId: string, enabled: boolean) => void;
}
```

---

# 3. Module U16: Admin Feature Flags

## 3.1 TypeScript Types

```typescript
// src/types/admin.ts (continued)

export interface FeatureFlag {
  flag_id: string;
  name: string;
  description: string;
  enabled: boolean;
  tenant_overrides: Record<string, boolean>;
  created_at: string;
  updated_at: string;
}
```

## 3.2 React Query Hooks

```typescript
// src/hooks/use-admin-feature-flags.ts

export function useFeatureFlags() {
  return useQuery({
    queryKey: queryKeys.admin.featureFlags,
    queryFn: adminApi.listFeatureFlags,
    staleTime: 60_000,
  });
}

export function useToggleFeatureFlag() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ flagId, data }: { flagId: string; data: { enabled?: boolean; tenant_overrides?: Record<string, boolean> } }) =>
      adminApi.updateFeatureFlag(flagId, data),
    onMutate: async ({ flagId, data }) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.admin.featureFlags });
      const previous = queryClient.getQueryData<FeatureFlag[]>(queryKeys.admin.featureFlags);
      if (previous && data.enabled !== undefined) {
        queryClient.setQueryData(
          queryKeys.admin.featureFlags,
          previous.map((f) => (f.flag_id === flagId ? { ...f, enabled: data.enabled! } : f))
        );
      }
      return { previous };
    },
    onError: (_err, _vars, context) => {
      if (context?.previous) queryClient.setQueryData(queryKeys.admin.featureFlags, context.previous);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: queryKeys.admin.featureFlags }),
  });
}
```

## 3.3 Component Props

```typescript
interface FeatureFlagTableProps {
  flags: FeatureFlag[];
  onToggle: (flagId: string, enabled: boolean) => void;
  onManageOverrides: (flag: FeatureFlag) => void;
  isToggling: boolean;
}

interface FlagOverrideDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  flag: FeatureFlag;
  tenants: Tenant[];
  onSave: (overrides: Record<string, boolean>) => void;
}
```

---

# 4. Module U17: Admin Model Management

## 4.1 TypeScript Types

```typescript
// src/types/admin.ts (continued)

export type ModelType = "stt" | "tts" | "llm" | "diarization" | "translation";
export type ModelStatus = "active" | "deploying" | "failed" | "inactive";
export type DeployStrategy = "canary" | "blue_green";
export type TrainingStatus = "pending" | "running" | "completed" | "failed" | "cancelled";

export interface ModelInfo {
  model_id: string;
  name: string;
  type: ModelType;
  current_version: string;
  status: ModelStatus;
  replicas: number;
  gpu_count: number;
  last_deployed_at: string;
}

export interface ModelVersion {
  version: string;
  status: ModelStatus;
  strategy: DeployStrategy;
  canary_percent: number;
  deployed_at: string;
  metrics: VersionMetrics | null;
}

export interface VersionMetrics {
  accuracy: number;
  latency_p50_ms: number;
  latency_p99_ms: number;
  throughput_rps: number;
  error_rate: number;
}

export interface ModelMetrics {
  model_id: string;
  period: string;
  accuracy_trend: Array<{ date: string; accuracy: number }>;
  latency_trend: Array<{ date: string; p50: number; p90: number; p99: number }>;
  throughput_trend: Array<{ date: string; rps: number }>;
  error_rate_trend: Array<{ date: string; rate: number }>;
}

export interface TrainingRun {
  run_id: string;
  model_id: string;
  model_name: string;
  status: TrainingStatus;
  progress_percent: number;
  gpu_count: number;
  started_at: string;
  completed_at: string | null;
  duration_seconds: number | null;
  config: TrainingConfig;
  metrics: TrainingMetrics | null;
}

export interface TrainingConfig {
  learning_rate: number;
  epochs: number;
  batch_size: number;
  warmup_steps: number;
  dataset_path: string;
}

export interface TrainingMetrics {
  current_epoch: number;
  loss: number;
  validation_accuracy: number;
}

export interface GPUAllocation {
  node: string;
  gpu_id: string;
  gpu_type: string;
  memory_total_gb: number;
  memory_used_gb: number;
  allocated_model: string | null;
  utilization_percent: number;
}

export interface DeployVersionRequest {
  version: string;
  strategy: DeployStrategy;
  canary_percent?: number;
}

export interface TriggerTrainingRequest {
  model_id: string;
  config: TrainingConfig;
  gpu_count: number;
}
```

## 4.2 React Query Hooks

```typescript
// src/hooks/use-admin-models.ts

export function useModels() {
  return useQuery({
    queryKey: queryKeys.admin.models,
    queryFn: adminApi.listModels,
    staleTime: 60_000,
  });
}

export function useModelMetrics(modelId: string) {
  return useQuery({
    queryKey: queryKeys.admin.modelMetrics(modelId),
    queryFn: () => adminApi.getModelMetrics(modelId),
    staleTime: 5 * 60_000,
    enabled: !!modelId,
  });
}

export function useDeployVersion(modelId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: DeployVersionRequest) => adminApi.deployVersion(modelId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.admin.models });
      queryClient.invalidateQueries({ queryKey: queryKeys.admin.modelDetail(modelId) });
    },
  });
}

export function useTrainingRuns() {
  return useQuery({
    queryKey: queryKeys.admin.trainingRuns,
    queryFn: adminApi.listTrainingRuns,
    refetchInterval: (query) => {
      const runs = query.state.data;
      if (runs?.some((r) => r.status === "running" || r.status === "pending")) {
        return 10_000;
      }
      return false;
    },
  });
}

export function useTriggerTraining() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: TriggerTrainingRequest) => adminApi.triggerTraining(data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.admin.trainingRuns }),
  });
}

export function useGPUStatus() {
  return useQuery({
    queryKey: queryKeys.admin.gpuStatus,
    queryFn: adminApi.getGPUStatus,
    refetchInterval: 30_000,
    staleTime: 0,
  });
}
```

## 4.3 Component Props

```typescript
interface ModelCatalogProps {
  models: ModelInfo[];
  onModelClick: (modelId: string) => void;
  onDeploy: (modelId: string) => void;
}

interface ModelCardProps {
  model: ModelInfo;
  onClick: () => void;
  onDeploy: () => void;
}

interface DeployVersionDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  modelId: string;
  modelName: string;
  currentVersion: string;
  onDeploy: (data: DeployVersionRequest) => void;
  isDeploying: boolean;
}

interface ModelMetricsPageProps {
  modelId: string;
  metrics: ModelMetrics;
}

interface MetricsChartProps {
  data: Array<{ date: string; [key: string]: number | string }>;
  lines: Array<{ dataKey: string; color: string; label: string }>;
  yAxisLabel?: string;
}

interface TrainingRunTableProps {
  runs: TrainingRun[];
  onViewDetail: (runId: string) => void;
}

interface TriggerTrainingDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  models: ModelInfo[];
  onTrigger: (data: TriggerTrainingRequest) => void;
  isTriggering: boolean;
}

interface CanaryProgressProps {
  currentPercent: number;
  onPromote: () => void;
  onRollback: () => void;
}

interface GPUStatusPageProps {
  allocations: GPUAllocation[];
}

interface GPUNodeCardProps {
  node: string;
  gpus: GPUAllocation[];
}
```

---

# 5. Module U18: Admin Dead Letter Queue

## 5.1 TypeScript Types

```typescript
// src/types/admin.ts (continued)

export interface DeadLetterEntry {
  id: string;
  job_id: string;
  tenant_id: string;
  failed_step: string;
  failure_reason: string;
  failure_count: number;
  last_attempt_at: string;
  created_at: string;
  job_detail: {
    file_name: string;
    pipeline_steps: PipelineStep[];
    error_trace: string;
  };
}

export type ResolveAction =
  | { action: "retry"; params?: Record<string, unknown> }
  | { action: "skip" }
  | { action: "escalate"; note: string };
```

## 5.2 React Query Hooks

```typescript
// src/hooks/use-admin-dlq.ts

export function useDLQEntries() {
  return useQuery({
    queryKey: queryKeys.admin.dlq,
    queryFn: adminApi.listDLQ,
    staleTime: 30_000,
  });
}

export function useResolveDLQ() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, action }: { id: string; action: ResolveAction }) =>
      adminApi.resolveDLQ(id, action),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.admin.dlq }),
  });
}
```

## 5.3 Component Props

```typescript
interface DLQTableProps {
  entries: DeadLetterEntry[];
  onInspect: (entry: DeadLetterEntry) => void;
  selectedIds: string[];
  onSelectionChange: (ids: string[]) => void;
}

interface DLQInspectDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  entry: DeadLetterEntry | null;
  onResolve: (id: string, action: ResolveAction) => void;
  isResolving: boolean;
}

interface ResolveActionsProps {
  entryId: string;
  onRetry: (params?: Record<string, unknown>) => void;
  onSkip: () => void;
  onEscalate: (note: string) => void;
  isResolving: boolean;
}

interface BatchResolveDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  selectedCount: number;
  onBatchResolve: (action: ResolveAction) => void;
}
```

---

# 6. Module U19: Admin Analytics

## 6.1 TypeScript Types

```typescript
// src/types/analytics.ts (continued from U2)

export interface LatencyPercentiles {
  period: string;
  steps: Array<{
    step_name: string;
    p50_ms: number;
    p90_ms: number;
    p95_ms: number;
    p99_ms: number;
  }>;
  by_provider: Array<{
    provider: string;
    p50_ms: number;
    p90_ms: number;
    p99_ms: number;
  }>;
}

export interface AgentDecisionStats {
  period: string;
  total_decisions: number;
  by_agent_type: Array<{
    agent_type: string;
    decision_count: number;
    avg_confidence: number;
    escalation_rate: number;
  }>;
  provider_selections: Array<{
    provider: string;
    count: number;
    percentage: number;
  }>;
}
```

## 6.2 React Query Hooks

```typescript
// src/hooks/use-admin-analytics.ts

export function useLatencyPercentiles(period: string, step?: string) {
  return useQuery({
    queryKey: queryKeys.analytics.latency(period, step),
    queryFn: () => analyticsApi.getLatency(period, step),
    staleTime: 5 * 60_000,
  });
}

export function useAgentDecisionStats(period: string) {
  return useQuery({
    queryKey: queryKeys.analytics.agentDecisions(period),
    queryFn: () => analyticsApi.getAgentDecisions(period),
    staleTime: 5 * 60_000,
  });
}
```

## 6.3 Component Props

```typescript
interface AnalyticsDateRangeProps {
  period: string;
  onPeriodChange: (period: string) => void;
  customRange?: { from: string; to: string };
  onCustomRangeChange?: (from: string, to: string) => void;
}

interface UsageTrendChartProps {
  data: DailyTrend[];
  metrics: ("jobs" | "audio_hours" | "words")[];
}

interface LatencyPercentileChartProps {
  data: LatencyPercentiles;
  selectedStep?: string;
  onStepChange: (step: string) => void;
}

interface ProviderBreakdownChartProps {
  data: ProviderBreakdown;
}

interface AgentDecisionStatsProps {
  stats: AgentDecisionStats;
}

interface LanguageDistributionProps {
  data: Array<{ language: string; count: number; percentage: number }>;
}
```

---

# 7. Cross-Module Summary

## 7.1 API Client Functions Summary

| Module | File | Functions |
|--------|------|-----------|
| U1 Auth | `lib/api/auth.ts` | login, register, refresh, logout, getCurrentUser, updateProfile, listApiKeys, createApiKey, revokeApiKey, listOrgMembers, inviteMember, updateMemberRole, removeMember |
| U2 Dashboard | `lib/api/analytics.ts` | getOverview |
| U3 Upload | `lib/api/jobs.ts` | (upload via upload-manager) |
| U4 Streaming | `lib/websocket/manager.ts` | connect, sendConfig, sendAudioFrame, endStream, disconnect |
| U5 Jobs | `lib/api/jobs.ts` | list, get, cancel |
| U6 Transcript | `lib/api/transcripts.ts` | list, get, edit, export, search, getVersions |
| U9 TTS | `lib/api/tts.ts` | listVoices, synthesize |
| U10 Billing | `lib/api/billing.ts` | getUsage, getDailyUsage, getPlan |
| U11 Webhooks | `lib/api/webhooks.ts` | list, create, update, delete, listDeliveries |
| U12 Notifications | `lib/api/notifications.ts` | list, markRead |
| U13 Settings | `lib/api/config.ts` | getSTTConfig, updatePipeline, listVocabularies, createVocabulary |
| U14-U19 Admin | `lib/api/admin.ts` | getSystemHealth, listTenants, listFeatureFlags, updateFeatureFlag, listDLQ, resolveDLQ, listModels, deployVersion, getModelMetrics, triggerTraining, listTrainingRuns, getGPUStatus |

## 7.2 Zustand Stores Summary

| Store | File | Persisted | Key State |
|-------|------|-----------|-----------|
| `authStore` | `stores/auth-store.ts` | Yes | user, isAuthenticated, hasRole(), hasPermission() |
| `uploadStore` | `stores/upload-store.ts` | Partial (config) | files[], config, progress tracking |
| `streamingStore` | `stores/streaming-store.ts` | No | sessionId, connectionStatus, segments[], currentPartial |
| `notificationStore` | `stores/notification-store.ts` | No | unreadCount |
| `uiStore` | `stores/ui-store.ts` | Yes | sidebarCollapsed, theme |

## 7.3 React Query Hooks Summary

| Category | Hooks Count | Real-time (refetchInterval) |
|----------|------------|----------------------------|
| Auth | 10 | — |
| Jobs | 3 | useJob (5s when in-progress) |
| Transcripts | 6 | — |
| TTS | 2 | — |
| Billing | 3 | — |
| Webhooks | 5 | — |
| Notifications | 3 | useNotifications (30s), useUnreadCount (30s) |
| Config | 4 | — |
| Analytics | 3 | — |
| Admin Health | 1 | useSystemHealth (30s) |
| Admin Tenants | 1 | — |
| Admin Flags | 2 | — |
| Admin Models | 5 | useTrainingRuns (10s when active) |
| Admin GPU | 1 | useGPUStatus (30s) |
| Admin DLQ | 2 | — |
| **Total** | **51** | **6 with real-time polling** |

## 7.4 TypeScript Type Files Summary

| File | Key Types |
|------|-----------|
| `types/api.ts` | ApiResponse, PaginationParams, ApiError |
| `types/auth.ts` | User, Role, Permission, Organization, OrgMember, ApiKey |
| `types/jobs.ts` | Job, JobDetail, PipelineStep, AgentDecision, JobStatus, StepName |
| `types/streaming.ts` | SessionConfig, StreamSegment, WordTiming, ConnectionStatus |
| `types/transcripts.ts` | Transcript, TranscriptSegment, Speaker, Enrichments, Summary, Entity, ActionItem, Sentiment, PIIEntity, ExportFormat |
| `types/tts.ts` | Voice, SynthesizeRequest, SynthesizeResponse |
| `types/billing.ts` | UsageSummary, UsageMetrics, CostBreakdown, QuotaStatus, DailyUsage, Plan |
| `types/webhooks.ts` | Webhook, WebhookDelivery, WebhookEvent |
| `types/notifications.ts` | InAppNotification, NotificationType |
| `types/config.ts` | STTConfig, PipelineConfig, Vocabulary |
| `types/analytics.ts` | AnalyticsOverview, DailyTrend, ProviderBreakdown, LatencyPercentiles, AgentDecisionStats |
| `types/admin.ts` | SystemHealth, ServiceHealth, InfraHealth, GPUHealth, Tenant, FeatureFlag, ModelInfo, ModelVersion, TrainingRun, DeadLetterEntry, GPUAllocation |

---

**End of UI Phase 6.** All 6 UI architecture phases are now complete.

### Complete UI Document Set

| Phase | File | Scope |
|-------|------|-------|
| 1 | `UI-PHASE-1-MODULAR-BLUEPRINT.md` | 19 UI modules, routing map, backend mapping |
| 2 | `UI-PHASE-2-REQUIREMENTS-GATHERING.md` | FRs/NFRs per module, accessibility, performance budgets |
| 3 | `UI-PHASE-3-TASK-DECOMPOSITION.md` | 215 tasks across 19 modules |
| 4 | `UI-PHASE-4-SHARED-ARCHITECTURE.md` | Next.js project structure, auth, API client, state, WebSocket, theming, testing, deployment |
| 5 | `UI-PHASE-5-HIGH-LEVEL-DESIGN.md` | Wireframes, user flows, component hierarchies, data flow |
| 6 Part 1 | `UI-PHASE-6-LLD-PART1-USER-MODULES.md` | TypeScript types, API clients, hooks, component props for U1-U13 |
| 6 Part 2 | `UI-PHASE-6-LLD-PART2-ADMIN-MODULES.md` | TypeScript types, API clients, hooks, component props for U14-U19 |
