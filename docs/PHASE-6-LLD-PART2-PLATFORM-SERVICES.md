# PHASE 6: Low-Level Design (LLD) — Part 2: Platform, Orchestration, Agentic & ML Pipeline Services

## UnifiedVoice — Enterprise STT/TTS Microservices Platform

**Status:** Draft — Awaiting Approval  
**Date:** 2026-06-26  
**Version:** 1.0  
**Primary Language:** Go (Golang)  
**Depends On:** [Phase 6 Part 1 — Core Services](./PHASE-6-LLD-PART1-CORE-SERVICES.md)

---

## Document Structure

- **Part 1:** Modules 1–11 (Core AI/Audio + Data/Transcript Services)
- **Part 2 (this file):** Modules 12–21 (Platform, Orchestration, Agentic, ML Pipeline)

---

# MODULE 12: Job Orchestrator Service

## 12.1 Kafka Consumer/Producer Specification

```
Consumer Group: orchestrator-workers
Input Topics:
  - ingestion.jobs.created
  - preprocessing.completed
  - preprocessing.failed
  - stt.completed
  - stt.failed
  - diarization.completed
  - diarization.failed
  - llm.enrichment.completed
  - llm.enrichment.failed
  - translation.completed
  - translation.failed

Output Topics:
  - dispatch.preprocessing
  - dispatch.stt
  - dispatch.diarization
  - dispatch.llm
  - dispatch.translation
  - jobs.lifecycle

Concurrency: 10 concurrent pipelines per pod
```

## 12.2 REST API Endpoints

### GET /v1/jobs/{job_id}

```
Method:  GET
Path:    /v1/jobs/{job_id}
Auth:    Bearer JWT or X-API-Key
```

**Response (200 OK):**

```json
{
  "data": {
    "job_id": "01J5KXYZ1234567890ABCDEF",
    "status": "processing",
    "current_step": "stt_inference",
    "progress_percent": 65,
    "steps": [
      { "step": "ingestion", "status": "completed", "duration_ms": 1200, "started_at": "2026-06-26T14:30:00Z", "completed_at": "2026-06-26T14:30:01Z" },
      { "step": "preprocessing", "status": "completed", "duration_ms": 45000, "started_at": "2026-06-26T14:30:01Z", "completed_at": "2026-06-26T14:30:46Z" },
      { "step": "language_detection", "status": "completed", "duration_ms": 1800, "result": { "language": "en", "confidence": 0.97 } },
      { "step": "stt_inference", "status": "in_progress", "progress_percent": 65, "provider": "local", "model": "whisper-large-v3" },
      { "step": "diarization", "status": "pending" },
      { "step": "llm_enrichment", "status": "pending" },
      { "step": "notification", "status": "pending" }
    ],
    "pipeline": "standard",
    "priority": "normal",
    "file_name": "meeting-recording.mp3",
    "duration_ms": 3600000,
    "agent_decision": {
      "provider": "local",
      "model": "whisper-large-v3",
      "confidence": 0.92,
      "reasoning": "GPU available, local preferred by tenant, cost: $0.02 vs $0.27 OpenAI"
    },
    "created_at": "2026-06-26T14:30:00Z",
    "updated_at": "2026-06-26T14:45:00Z"
  }
}
```

### GET /v1/jobs

List jobs for the tenant.

```
Method:  GET
Path:    /v1/jobs
Auth:    Bearer JWT or X-API-Key
Query:   ?page=1&page_size=20&status=processing&priority=high&sort_by=created_at&sort_order=desc
```

**Response (200 OK):**

```json
{
  "data": {
    "jobs": [
      {
        "job_id": "01J5KXYZ123",
        "status": "processing",
        "current_step": "stt_inference",
        "progress_percent": 65,
        "file_name": "meeting.mp3",
        "priority": "high",
        "created_at": "2026-06-26T14:30:00Z"
      }
    ]
  },
  "pagination": {
    "total": 42,
    "page": 1,
    "page_size": 20,
    "total_pages": 3
  }
}
```

## 12.3 Go Domain Types

```go
// services/orchestrator/internal/domain/models.go

package domain

type StepName string

const (
    StepIngestion       StepName = "ingestion"
    StepPreprocessing   StepName = "preprocessing"
    StepLangDetect      StepName = "language_detection"
    StepSTT             StepName = "stt_inference"
    StepDiarization     StepName = "diarization"
    StepLLMEnrichment   StepName = "llm_enrichment"
    StepTranslation     StepName = "translation"
    StepNotification    StepName = "notification"
)

type StepStatus string

const (
    StepPending    StepStatus = "pending"
    StepDispatched StepStatus = "dispatched"
    StepInProgress StepStatus = "in_progress"
    StepCompleted  StepStatus = "completed"
    StepFailed     StepStatus = "failed"
    StepSkipped    StepStatus = "skipped"
)

type JobPipeline struct {
    JobID          string         `json:"job_id" db:"job_id"`
    TenantID       string         `json:"tenant_id" db:"tenant_id"`
    Status         string         `json:"status" db:"status"`
    Steps          []PipelineStep `json:"steps" db:"steps"`
    CurrentStep    StepName       `json:"current_step" db:"current_step"`
    Priority       string         `json:"priority" db:"priority"`
    RetryCount     int            `json:"retry_count" db:"retry_count"`
    MaxRetries     int            `json:"max_retries" db:"max_retries"`
    AgentDecision  *AgentDecision `json:"agent_decision,omitempty" db:"agent_decision"`
    CreatedAt      time.Time      `json:"created_at" db:"created_at"`
    UpdatedAt      time.Time      `json:"updated_at" db:"updated_at"`
    CompletedAt    *time.Time     `json:"completed_at,omitempty" db:"completed_at"`
}

type PipelineStep struct {
    Step            StepName      `json:"step"`
    Status          StepStatus    `json:"status"`
    ProgressPercent int           `json:"progress_percent,omitempty"`
    Provider        string        `json:"provider,omitempty"`
    Model           string        `json:"model,omitempty"`
    DurationMs      int64         `json:"duration_ms,omitempty"`
    Result          any           `json:"result,omitempty"`
    ErrorMessage    string        `json:"error_message,omitempty"`
    StartedAt       *time.Time    `json:"started_at,omitempty"`
    CompletedAt     *time.Time    `json:"completed_at,omitempty"`
}

type AgentDecision struct {
    Provider   string  `json:"provider"`
    Model      string  `json:"model"`
    Confidence float32 `json:"confidence"`
    Reasoning  string  `json:"reasoning"`
}
```

## 12.4 Service Interface

```go
// services/orchestrator/internal/service/service.go

package service

type OrchestratorService interface {
    HandleJobCreated(ctx context.Context, event *ingestionv1.JobCreatedEvent) error
    HandleStepCompleted(ctx context.Context, jobID string, step domain.StepName, result any) error
    HandleStepFailed(ctx context.Context, jobID string, step domain.StepName, err error) error
    GetJobPipeline(ctx context.Context, tenantID, jobID string) (*domain.JobPipeline, error)
    ListJobs(ctx context.Context, tenantID string, filter JobFilter) ([]domain.JobPipeline, int, error)
    CancelJob(ctx context.Context, tenantID, jobID string) error
}

type PipelinePlanner interface {
    PlanPipeline(ctx context.Context, job *domain.JobPipeline, config *configv1.TenantPipelineConfig) ([]domain.PipelineStep, error)
}

type StepDispatcher interface {
    Dispatch(ctx context.Context, jobID string, step domain.StepName, payload any) error
}
```

## 12.5 gRPC Service Definition

```protobuf
// proto/orchestrator/v1/orchestrator.proto

syntax = "proto3";
package unifiedvoice.orchestrator.v1;

option go_package = "github.com/unifiedvoice/proto/gen/orchestrator/v1;orchestratorv1";

import "google/protobuf/timestamp.proto";

service OrchestratorService {
  rpc GetJobPipeline(GetJobPipelineRequest) returns (JobPipelineResponse);
  rpc ListJobs(ListJobsRequest) returns (ListJobsResponse);
  rpc CancelJob(CancelJobRequest) returns (CancelJobResponse);
  rpc RetryJob(RetryJobRequest) returns (RetryJobResponse);
}

message GetJobPipelineRequest {
  string job_id = 1;
  string tenant_id = 2;
}

message PipelineStep {
  string step = 1;
  string status = 2;
  int32  progress_percent = 3;
  string provider = 4;
  string model = 5;
  int64  duration_ms = 6;
  string error_message = 7;
  google.protobuf.Timestamp started_at = 8;
  google.protobuf.Timestamp completed_at = 9;
}

message JobPipelineResponse {
  string job_id = 1;
  string tenant_id = 2;
  string status = 3;
  string current_step = 4;
  int32  progress_percent = 5;
  repeated PipelineStep steps = 6;
  string priority = 7;
  google.protobuf.Timestamp created_at = 8;
  google.protobuf.Timestamp updated_at = 9;
}

message ListJobsRequest {
  string tenant_id = 1;
  string status = 2;
  string priority = 3;
  int32  page = 4;
  int32  page_size = 5;
  string sort_by = 6;
  string sort_order = 7;
}

message ListJobsResponse {
  repeated JobPipelineResponse jobs = 1;
  int32 total = 2;
  int32 page = 3;
  int32 total_pages = 4;
}

message CancelJobRequest {
  string job_id = 1;
  string tenant_id = 2;
}

message CancelJobResponse {
  bool cancelled = 1;
}

message RetryJobRequest {
  string job_id = 1;
  string tenant_id = 2;
  string from_step = 3;
  string override_provider = 4;
  string override_model = 5;
}

message RetryJobResponse {
  string job_id = 1;
  string new_attempt_id = 2;
}
```

## 12.6 Database DDL

```sql
-- migrations/orchestrator/001_create_orchestrator_tables.up.sql

CREATE TABLE IF NOT EXISTS job_pipelines (
    job_id           VARCHAR(26) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    status           VARCHAR(20) NOT NULL DEFAULT 'pending',
    steps            JSONB NOT NULL DEFAULT '[]',
    current_step     VARCHAR(30),
    priority         VARCHAR(20) NOT NULL DEFAULT 'normal',
    retry_count      INTEGER NOT NULL DEFAULT 0,
    max_retries      INTEGER NOT NULL DEFAULT 3,
    agent_decision   JSONB,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at     TIMESTAMPTZ
);

CREATE INDEX idx_pipelines_tenant ON job_pipelines(tenant_id);
CREATE INDEX idx_pipelines_status ON job_pipelines(status);
CREATE INDEX idx_pipelines_tenant_status ON job_pipelines(tenant_id, status);
CREATE INDEX idx_pipelines_priority ON job_pipelines(priority, status) WHERE status IN ('pending', 'processing');
CREATE INDEX idx_pipelines_created ON job_pipelines(created_at DESC);

CREATE TRIGGER trg_pipelines_updated_at
    BEFORE UPDATE ON job_pipelines
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE IF NOT EXISTS job_step_log (
    id               BIGSERIAL PRIMARY KEY,
    job_id           VARCHAR(26) NOT NULL,
    step             VARCHAR(30) NOT NULL,
    status           VARCHAR(20) NOT NULL,
    attempt          INTEGER NOT NULL DEFAULT 1,
    provider         VARCHAR(30),
    model            VARCHAR(50),
    input_payload    JSONB,
    output_payload   JSONB,
    error_message    TEXT,
    duration_ms      BIGINT,
    started_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at     TIMESTAMPTZ
);

CREATE INDEX idx_step_log_job ON job_step_log(job_id);
CREATE INDEX idx_step_log_step ON job_step_log(job_id, step, attempt);

CREATE TABLE IF NOT EXISTS dead_letter_jobs (
    id               BIGSERIAL PRIMARY KEY,
    job_id           VARCHAR(26) NOT NULL,
    tenant_id        VARCHAR(64) NOT NULL,
    step             VARCHAR(30) NOT NULL,
    error_code       VARCHAR(50),
    error_message    TEXT,
    payload          JSONB NOT NULL,
    retry_count      INTEGER NOT NULL DEFAULT 0,
    resolved         BOOLEAN NOT NULL DEFAULT false,
    resolved_by      VARCHAR(26),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at      TIMESTAMPTZ
);

CREATE INDEX idx_dlj_unresolved ON dead_letter_jobs(resolved, created_at) WHERE resolved = false;
CREATE INDEX idx_dlj_tenant ON dead_letter_jobs(tenant_id);
```

## 12.7 Protobuf Events

```protobuf
// Published to Kafka topic: jobs.lifecycle
message JobLifecycleEvent {
  string job_id = 1;
  string tenant_id = 2;
  string status = 3;
  string current_step = 4;
  int32  progress_percent = 5;
  string transcript_id = 6;
  string error_message = 7;
  int64  total_duration_ms = 8;
  google.protobuf.Timestamp timestamp = 9;
}

// Published to dispatch.* topics
message DispatchEvent {
  string job_id = 1;
  string tenant_id = 2;
  string step = 3;
  string provider = 4;
  string model = 5;
  string language = 6;
  map<string, string> params = 7;
  google.protobuf.Timestamp dispatched_at = 8;
}
```

---

# MODULE 13: API Gateway

## 13.1 Architecture

The API Gateway is implemented via **Istio Ingress Gateway + Envoy Proxy**, not a custom Go service. Configuration is declarative (Kubernetes manifests). See Phase 4 Section 9 for full Istio VirtualService routes.

## 13.2 Gateway Responsibilities

| Responsibility | Implementation |
|----------------|----------------|
| TLS termination | Istio Gateway resource, credentialName: `unifiedvoice-tls-cert` |
| Request routing | VirtualService rules per URL prefix |
| WebSocket upgrade | VirtualService for `stream.unifiedvoice.local` |
| Rate limiting | Envoy RateLimit filter backed by Redis |
| Request tracing | Istio auto-injects `x-request-id` and `traceparent` |
| CORS | Istio CorsPolicy on VirtualService |
| Request size limits | Envoy `max_request_bytes` per route |

## 13.3 Rate Limit Configuration

```go
// services/gateway/internal/ratelimit/config.go

package ratelimit

type RateLimitRule struct {
    Endpoint       string `json:"endpoint"`
    TenantDefault  int    `json:"tenant_default"`
    Window         string `json:"window"`
    BurstMultiplier float64 `json:"burst_multiplier"`
}

var DefaultRules = []RateLimitRule{
    {Endpoint: "/v1/audio/upload", TenantDefault: 60, Window: "1m", BurstMultiplier: 1.5},
    {Endpoint: "/v1/tts/synthesize", TenantDefault: 120, Window: "1m", BurstMultiplier: 1.5},
    {Endpoint: "/v1/transcripts", TenantDefault: 300, Window: "1m", BurstMultiplier: 2.0},
    {Endpoint: "/v1/stream/stt", TenantDefault: 10, Window: "concurrent", BurstMultiplier: 1.0},
    {Endpoint: "/v1/auth/login", TenantDefault: 10, Window: "1m", BurstMultiplier: 1.0},
    {Endpoint: "default", TenantDefault: 600, Window: "1m", BurstMultiplier: 1.5},
}
```

## 13.4 Redis-Backed Rate Limiter

```go
// pkg/httputil/ratelimiter.go

package httputil

type RateLimiter struct {
    cache   *cache.Cache
    rules   map[string]ratelimit.RateLimitRule
}

func (rl *RateLimiter) Allow(ctx context.Context, tenantID, endpoint string) (bool, RateLimitInfo, error) {
    // 1. Build key: ratelimit:{tenant_id}:{endpoint}:{window}
    // 2. Increment counter via Redis INCR
    // 3. Set TTL on first increment (window duration)
    // 4. Compare count against tenant limit (from config cache) or default
    // 5. Return allow/deny + remaining/reset headers
    ...
}

type RateLimitInfo struct {
    Limit     int   `json:"limit"`
    Remaining int   `json:"remaining"`
    ResetAt   int64 `json:"reset_at"`
}
```

## 13.5 CORS Configuration

```yaml
apiVersion: networking.istio.io/v1beta1
kind: VirtualService
metadata:
  name: unifiedvoice-api
spec:
  http:
    - corsPolicy:
        allowOrigins:
          - regex: "https://.*\\.unifiedvoice\\.local"
          - exact: "https://app.unifiedvoice.local"
        allowMethods: ["GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"]
        allowHeaders: ["Authorization", "Content-Type", "X-API-Key", "X-Request-Id"]
        exposeHeaders: ["X-Request-Id", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"]
        maxAge: "86400s"
        allowCredentials: true
```

---

# MODULE 14: Auth & User Service

## 14.1 REST API Endpoints

### POST /v1/auth/register

```
Method:  POST
Path:    /v1/auth/register
Auth:    None
Content: application/json
```

**Request:**

```json
{
  "email": "user@acme.com",
  "password": "SecureP@ss123!",
  "full_name": "Jane Doe",
  "organization_name": "Acme Corp"
}
```

**Response (201 Created):**

```json
{
  "data": {
    "user_id": "user_01J5KX001",
    "email": "user@acme.com",
    "full_name": "Jane Doe",
    "organization": {
      "org_id": "org_01J5KX001",
      "name": "Acme Corp",
      "tenant_id": "tenant_acme_01J5KX001"
    },
    "role": "owner",
    "created_at": "2026-06-26T14:30:00Z"
  }
}
```

### POST /v1/auth/login

```
Method:  POST
Path:    /v1/auth/login
Auth:    None
Content: application/json
```

**Request:**

```json
{
  "email": "user@acme.com",
  "password": "SecureP@ss123!"
}
```

**Response (200 OK):**

```json
{
  "data": {
    "access_token": "eyJhbGciOiJSUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJSUzI1NiIs...",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": {
      "user_id": "user_01J5KX001",
      "email": "user@acme.com",
      "full_name": "Jane Doe",
      "tenant_id": "tenant_acme_01J5KX001",
      "org_id": "org_01J5KX001",
      "roles": ["owner"],
      "permissions": ["stt:transcribe", "stt:stream", "tts:synthesize", "transcript:read", "transcript:write", "transcript:delete", "transcript:export", "config:read", "config:write", "billing:read", "billing:manage", "org:manage", "org:invite", "api_key:manage", "webhook:manage"]
    }
  }
}
```

**Error Responses:**

| Status | Code | Condition |
|--------|------|-----------|
| 401 | `INVALID_CREDENTIALS` | Wrong email or password |
| 403 | `ACCOUNT_LOCKED` | Too many failed attempts (5 → 15min lockout) |
| 403 | `MFA_REQUIRED` | MFA enabled, code not provided |

### POST /v1/auth/refresh

```
Method:  POST
Path:    /v1/auth/refresh
Auth:    None
Content: application/json
```

**Request:**

```json
{
  "refresh_token": "eyJhbGciOiJSUzI1NiIs..."
}
```

**Response (200 OK):**

```json
{
  "data": {
    "access_token": "eyJhbGciOiJSUzI1NiIs...",
    "expires_in": 900
  }
}
```

### POST /v1/auth/logout

Revoke the current access and refresh tokens.

```
Method:  POST
Path:    /v1/auth/logout
Auth:    Bearer JWT
```

**Response (200 OK):**

```json
{
  "data": {
    "revoked": true
  }
}
```

### POST /v1/api-keys

```
Method:  POST
Path:    /v1/api-keys
Auth:    Bearer JWT (api_key:manage permission)
Content: application/json
```

**Request:**

```json
{
  "name": "Production API Key",
  "permissions": ["stt:transcribe", "transcript:read"],
  "expires_at": "2027-06-26T00:00:00Z"
}
```

**Response (201 Created):**

```json
{
  "data": {
    "key_id": "key_01J5KX001",
    "name": "Production API Key",
    "key": "uv_live_sk_abc123def456ghi789jkl0",
    "key_prefix": "uv_live_sk_abc1...jkl0",
    "permissions": ["stt:transcribe", "transcript:read"],
    "created_at": "2026-06-26T14:30:00Z",
    "expires_at": "2027-06-26T00:00:00Z"
  },
  "meta": {
    "warning": "Store this key securely. It will not be shown again."
  }
}
```

### GET /v1/api-keys

```
Method:  GET
Path:    /v1/api-keys
Auth:    Bearer JWT (api_key:manage permission)
```

**Response (200 OK):**

```json
{
  "data": {
    "keys": [
      {
        "key_id": "key_01J5KX001",
        "name": "Production API Key",
        "key_prefix": "uv_live_sk_abc1...jkl0",
        "permissions": ["stt:transcribe", "transcript:read"],
        "last_used_at": "2026-06-26T14:30:00Z",
        "created_at": "2026-06-26T14:30:00Z",
        "expires_at": "2027-06-26T00:00:00Z"
      }
    ]
  }
}
```

### DELETE /v1/api-keys/{key_id}

Revoke an API key.

### GET /v1/users/me

Get the current user's profile.

### PUT /v1/users/me

Update the current user's profile (full_name, password).

### POST /v1/organizations/{org_id}/members

Invite a member to the organization.

**Request:**

```json
{
  "email": "newuser@acme.com",
  "role": "member"
}
```

### GET /v1/organizations/{org_id}/members

List organization members.

### PUT /v1/organizations/{org_id}/members/{user_id}/role

Update a member's role.

## 14.2 gRPC Service Definition

```protobuf
// proto/auth/v1/auth.proto

syntax = "proto3";
package unifiedvoice.auth.v1;

option go_package = "github.com/unifiedvoice/proto/gen/auth/v1;authv1";

service AuthService {
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc ValidateAPIKey(ValidateAPIKeyRequest) returns (ValidateAPIKeyResponse);
  rpc GetUserContext(GetUserContextRequest) returns (UserContextResponse);
}

message ValidateTokenRequest {
  string token = 1;
}

message ValidateTokenResponse {
  bool   valid = 1;
  string user_id = 2;
  string tenant_id = 3;
  string org_id = 4;
  repeated string roles = 5;
  repeated string permissions = 6;
  int64  expires_at = 7;
}

message ValidateAPIKeyRequest {
  string key_hash = 1;
}

message ValidateAPIKeyResponse {
  bool   valid = 1;
  string key_id = 2;
  string user_id = 3;
  string tenant_id = 4;
  string org_id = 5;
  repeated string permissions = 6;
}

message GetUserContextRequest {
  string user_id = 1;
}

message UserContextResponse {
  string user_id = 1;
  string tenant_id = 2;
  string org_id = 3;
  string email = 4;
  string full_name = 5;
  repeated string roles = 6;
  repeated string permissions = 7;
}
```

## 14.3 Go Domain Types

```go
// services/auth/internal/domain/models.go

package domain

type User struct {
    UserID       string    `json:"user_id" db:"user_id"`
    Email        string    `json:"email" db:"email"`
    PasswordHash string    `json:"-" db:"password_hash"`
    FullName     string    `json:"full_name" db:"full_name"`
    Status       string    `json:"status" db:"status"`
    MFAEnabled   bool      `json:"mfa_enabled" db:"mfa_enabled"`
    MFASecret    string    `json:"-" db:"mfa_secret"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Organization struct {
    OrgID     string    `json:"org_id" db:"org_id"`
    TenantID  string    `json:"tenant_id" db:"tenant_id"`
    Name      string    `json:"name" db:"name"`
    Plan      string    `json:"plan" db:"plan"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type OrgMember struct {
    UserID   string    `json:"user_id" db:"user_id"`
    OrgID    string    `json:"org_id" db:"org_id"`
    Role     string    `json:"role" db:"role"`
    JoinedAt time.Time `json:"joined_at" db:"joined_at"`
}

type Role string

const (
    RoleOwner  Role = "owner"
    RoleAdmin  Role = "admin"
    RoleMember Role = "member"
    RoleViewer Role = "viewer"
)

type APIKey struct {
    KeyID       string     `json:"key_id" db:"key_id"`
    UserID      string     `json:"user_id" db:"user_id"`
    TenantID    string     `json:"tenant_id" db:"tenant_id"`
    OrgID       string     `json:"org_id" db:"org_id"`
    Name        string     `json:"name" db:"name"`
    KeyHash     string     `json:"-" db:"key_hash"`
    KeyPrefix   string     `json:"key_prefix" db:"key_prefix"`
    Permissions []string   `json:"permissions" db:"permissions"`
    LastUsedAt  *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
    ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
    CreatedAt   time.Time  `json:"created_at" db:"created_at"`
    RevokedAt   *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
}

type TokenPair struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int    `json:"expires_in"`
}
```

## 14.4 Service Interface

```go
// services/auth/internal/service/service.go

package service

type AuthService interface {
    Register(ctx context.Context, req RegisterRequest) (*RegisterResponse, error)
    Login(ctx context.Context, req LoginRequest) (*domain.TokenPair, *domain.User, error)
    RefreshToken(ctx context.Context, refreshToken string) (string, int, error)
    Logout(ctx context.Context, accessToken string) error
    ValidateToken(ctx context.Context, token string) (*auth.UserContext, error)
    ValidateAPIKey(ctx context.Context, keyHash string) (*auth.UserContext, error)
}

type UserService interface {
    GetProfile(ctx context.Context, userID string) (*domain.User, error)
    UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) error
    ChangePassword(ctx context.Context, userID string, oldPass, newPass string) error
    EnableMFA(ctx context.Context, userID string) (string, error)
    VerifyMFA(ctx context.Context, userID string, code string) (bool, error)
}

type OrgService interface {
    InviteMember(ctx context.Context, orgID, email string, role domain.Role) error
    ListMembers(ctx context.Context, orgID string) ([]domain.OrgMember, error)
    UpdateMemberRole(ctx context.Context, orgID, userID string, role domain.Role) error
    RemoveMember(ctx context.Context, orgID, userID string) error
}

type APIKeyService interface {
    Create(ctx context.Context, req CreateAPIKeyRequest) (*domain.APIKey, string, error)
    List(ctx context.Context, tenantID string) ([]domain.APIKey, error)
    Revoke(ctx context.Context, keyID, tenantID string) error
}
```

## 14.5 Database DDL

```sql
-- migrations/auth/001_create_auth_tables.up.sql

CREATE TABLE IF NOT EXISTS users (
    user_id       VARCHAR(26) PRIMARY KEY,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name     VARCHAR(255) NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'active',
    mfa_enabled   BOOLEAN NOT NULL DEFAULT false,
    mfa_secret    VARCHAR(255),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_users_email ON users(email);

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE IF NOT EXISTS organizations (
    org_id        VARCHAR(26) PRIMARY KEY,
    tenant_id     VARCHAR(64) NOT NULL UNIQUE,
    name          VARCHAR(255) NOT NULL,
    plan          VARCHAR(30) NOT NULL DEFAULT 'free',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_orgs_tenant ON organizations(tenant_id);

CREATE TABLE IF NOT EXISTS org_members (
    user_id    VARCHAR(26) NOT NULL REFERENCES users(user_id),
    org_id     VARCHAR(26) NOT NULL REFERENCES organizations(org_id),
    role       VARCHAR(20) NOT NULL DEFAULT 'member',
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, org_id)
);

CREATE INDEX idx_org_members_org ON org_members(org_id);

CREATE TABLE IF NOT EXISTS api_keys (
    key_id       VARCHAR(26) PRIMARY KEY,
    user_id      VARCHAR(26) NOT NULL REFERENCES users(user_id),
    tenant_id    VARCHAR(64) NOT NULL,
    org_id       VARCHAR(26) NOT NULL,
    name         VARCHAR(255) NOT NULL,
    key_hash     VARCHAR(128) NOT NULL UNIQUE,
    key_prefix   VARCHAR(30) NOT NULL,
    permissions  JSONB NOT NULL DEFAULT '[]',
    last_used_at TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at   TIMESTAMPTZ
);

CREATE INDEX idx_api_keys_hash ON api_keys(key_hash) WHERE revoked_at IS NULL;
CREATE INDEX idx_api_keys_tenant ON api_keys(tenant_id);

CREATE TABLE IF NOT EXISTS login_attempts (
    id           BIGSERIAL PRIMARY KEY,
    email        VARCHAR(255) NOT NULL,
    ip_address   INET NOT NULL,
    success      BOOLEAN NOT NULL,
    user_agent   TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_login_attempts_email ON login_attempts(email, created_at DESC);
CREATE INDEX idx_login_attempts_ip ON login_attempts(ip_address, created_at DESC);

CREATE TABLE IF NOT EXISTS auth_audit_log (
    audit_id     VARCHAR(26) PRIMARY KEY,
    user_id      VARCHAR(26),
    tenant_id    VARCHAR(64),
    action       VARCHAR(50) NOT NULL,
    resource     VARCHAR(100),
    ip_address   INET,
    user_agent   TEXT,
    details      JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_auth_audit_user ON auth_audit_log(user_id, created_at DESC);
CREATE INDEX idx_auth_audit_tenant ON auth_audit_log(tenant_id, created_at DESC);
```

---

# MODULE 15: Billing & Usage Service

## 15.1 REST API Endpoints

### GET /v1/billing/usage

```
Method:  GET
Path:    /v1/billing/usage
Auth:    Bearer JWT (billing:read permission)
Query:   ?period=current  (current|previous|2026-06)
```

**Response (200 OK):**

```json
{
  "data": {
    "tenant_id": "tenant_acme_01J5KX001",
    "period": "2026-06",
    "usage": {
      "stt_minutes": 1842.5,
      "stt_minutes_local": 1500.0,
      "stt_minutes_api": 342.5,
      "streaming_minutes": 420.0,
      "tts_characters": 285000,
      "storage_gb": 45.2,
      "api_calls": 12500,
      "translation_characters": 150000
    },
    "costs": {
      "stt_local": 12.00,
      "stt_api": 34.25,
      "streaming": 8.40,
      "tts": 4.28,
      "storage": 2.26,
      "translation": 3.00,
      "total": 64.19,
      "currency": "USD"
    },
    "quotas": {
      "stt_minutes_limit": 5000,
      "stt_minutes_used": 1842.5,
      "stt_minutes_remaining": 3157.5,
      "storage_gb_limit": 100,
      "storage_gb_used": 45.2,
      "concurrent_streams_limit": 10
    }
  }
}
```

### GET /v1/billing/usage/daily

```
Method:  GET
Path:    /v1/billing/usage/daily
Auth:    Bearer JWT (billing:read permission)
Query:   ?from=2026-06-01&to=2026-06-26&resource=stt_minutes
```

**Response (200 OK):**

```json
{
  "data": {
    "resource": "stt_minutes",
    "daily": [
      { "date": "2026-06-01", "value": 45.2 },
      { "date": "2026-06-02", "value": 72.8 }
    ]
  }
}
```

### GET /v1/billing/plan

```
Method:  GET
Path:    /v1/billing/plan
Auth:    Bearer JWT (billing:read permission)
```

**Response (200 OK):**

```json
{
  "data": {
    "plan_id": "enterprise",
    "name": "Enterprise",
    "limits": {
      "stt_minutes_per_month": 5000,
      "streaming_minutes_per_month": 1000,
      "tts_characters_per_month": 500000,
      "storage_gb": 100,
      "concurrent_streams": 10,
      "api_rate_limit_per_minute": 600,
      "max_file_size_gb": 5,
      "max_users": 50
    },
    "pricing": {
      "stt_local_per_minute": 0.008,
      "stt_api_per_minute": 0.10,
      "tts_per_1000_chars": 0.015,
      "storage_per_gb_month": 0.05,
      "translation_per_1000_chars": 0.02
    },
    "started_at": "2026-01-01T00:00:00Z"
  }
}
```

## 15.2 gRPC Service Definition

```protobuf
// proto/billing/v1/billing.proto

syntax = "proto3";
package unifiedvoice.billing.v1;

option go_package = "github.com/unifiedvoice/proto/gen/billing/v1;billingv1";

service BillingService {
  rpc CheckQuota(CheckQuotaRequest) returns (CheckQuotaResponse);
  rpc RecordUsage(RecordUsageRequest) returns (RecordUsageResponse);
  rpc GetUsageSummary(GetUsageSummaryRequest) returns (UsageSummaryResponse);
}

message CheckQuotaRequest {
  string tenant_id = 1;
  string resource = 2;
  double requested_amount = 3;
}

message CheckQuotaResponse {
  bool   allowed = 1;
  double used = 2;
  double limit = 3;
  double remaining = 4;
}

message RecordUsageRequest {
  string tenant_id = 1;
  string resource = 2;
  double quantity = 3;
  string job_id = 4;
  string provider = 5;
  map<string, string> dimensions = 6;
}

message RecordUsageResponse {
  bool   recorded = 1;
  double new_total = 2;
}

message GetUsageSummaryRequest {
  string tenant_id = 1;
  string period = 2;
}

message UsageSummaryResponse {
  string tenant_id = 1;
  string period = 2;
  map<string, double> usage = 3;
  map<string, double> costs = 4;
  map<string, double> limits = 5;
}
```

## 15.3 Go Domain Types

```go
// services/billing/internal/domain/models.go

package domain

type UsageResource string

const (
    ResourceSTTMinutes          UsageResource = "stt_minutes"
    ResourceSTTMinutesLocal     UsageResource = "stt_minutes_local"
    ResourceSTTMinutesAPI       UsageResource = "stt_minutes_api"
    ResourceStreamingMinutes    UsageResource = "streaming_minutes"
    ResourceTTSCharacters       UsageResource = "tts_characters"
    ResourceStorageBytes        UsageResource = "storage_bytes"
    ResourceAPICalls            UsageResource = "api_calls"
    ResourceTranslationChars    UsageResource = "translation_characters"
)

type UsageEvent struct {
    EventID    string        `json:"event_id" db:"event_id"`
    TenantID   string        `json:"tenant_id" db:"tenant_id"`
    Resource   UsageResource `json:"resource" db:"resource"`
    Quantity   float64       `json:"quantity" db:"quantity"`
    JobID      string        `json:"job_id,omitempty" db:"job_id"`
    Provider   string        `json:"provider,omitempty" db:"provider"`
    Dimensions map[string]string `json:"dimensions,omitempty" db:"dimensions"`
    Timestamp  time.Time     `json:"timestamp" db:"timestamp"`
}

type UsageSummary struct {
    TenantID string    `json:"tenant_id" db:"tenant_id"`
    Resource string    `json:"resource" db:"resource"`
    Period   string    `json:"period" db:"period"`
    Total    float64   `json:"total" db:"total"`
    Count    int64     `json:"count" db:"count"`
}

type Plan struct {
    PlanID  string           `json:"plan_id" db:"plan_id"`
    Name    string           `json:"name" db:"name"`
    Limits  map[string]float64 `json:"limits" db:"limits"`
    Pricing map[string]float64 `json:"pricing" db:"pricing"`
}

type TenantSubscription struct {
    TenantID  string     `json:"tenant_id" db:"tenant_id"`
    PlanID    string     `json:"plan_id" db:"plan_id"`
    Status    string     `json:"status" db:"status"`
    StartedAt time.Time  `json:"started_at" db:"started_at"`
    ExpiresAt *time.Time `json:"expires_at,omitempty" db:"expires_at"`
}
```

## 15.4 Kafka Consumer Specification

```
Consumer Group: billing-usage-aggregator
Input Topics:
  - usage.stt
  - usage.streaming
  - usage.tts
  - usage.storage
  - jobs.lifecycle

Output Topics:
  - billing.alerts   (when tenant approaches quota threshold: 80%, 90%, 100%)
```

## 15.5 Database DDL

```sql
-- migrations/billing/001_create_billing_tables.up.sql

CREATE TABLE IF NOT EXISTS usage_events (
    event_id     VARCHAR(26) NOT NULL,
    tenant_id    VARCHAR(64) NOT NULL,
    resource     VARCHAR(50) NOT NULL,
    quantity     DOUBLE PRECISION NOT NULL,
    job_id       VARCHAR(26),
    provider     VARCHAR(30),
    dimensions   JSONB DEFAULT '{}',
    timestamp    TIMESTAMPTZ NOT NULL
) PARTITION BY RANGE (timestamp);

CREATE INDEX idx_usage_events_tenant ON usage_events(tenant_id, timestamp);
CREATE INDEX idx_usage_events_resource ON usage_events(tenant_id, resource, timestamp);

CREATE TABLE IF NOT EXISTS usage_summaries (
    tenant_id    VARCHAR(64) NOT NULL,
    resource     VARCHAR(50) NOT NULL,
    period       VARCHAR(10) NOT NULL,
    total        DOUBLE PRECISION NOT NULL DEFAULT 0,
    count        BIGINT NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, resource, period)
);

CREATE TABLE IF NOT EXISTS plans (
    plan_id      VARCHAR(30) PRIMARY KEY,
    name         VARCHAR(100) NOT NULL,
    limits       JSONB NOT NULL DEFAULT '{}',
    pricing      JSONB NOT NULL DEFAULT '{}',
    is_active    BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tenant_subscriptions (
    tenant_id    VARCHAR(64) PRIMARY KEY,
    plan_id      VARCHAR(30) NOT NULL REFERENCES plans(plan_id),
    status       VARCHAR(20) NOT NULL DEFAULT 'active',
    started_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at   TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS licenses (
    license_id   VARCHAR(26) PRIMARY KEY,
    tenant_id    VARCHAR(64) NOT NULL,
    license_key  VARCHAR(255) NOT NULL UNIQUE,
    type         VARCHAR(30) NOT NULL,
    features     JSONB NOT NULL DEFAULT '{}',
    issued_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at   TIMESTAMPTZ NOT NULL,
    revoked_at   TIMESTAMPTZ
);

CREATE INDEX idx_licenses_tenant ON licenses(tenant_id);
```

---

# MODULE 16: Notification Service

## 16.1 REST API Endpoints

### POST /v1/webhooks

```
Method:  POST
Path:    /v1/webhooks
Auth:    Bearer JWT (webhook:manage permission)
Content: application/json
```

**Request:**

```json
{
  "url": "https://api.acme.com/webhooks/unifiedvoice",
  "events": ["job.completed", "job.failed", "quota.warning"],
  "secret": "whsec_abc123def456",
  "enabled": true
}
```

**Response (201 Created):**

```json
{
  "data": {
    "webhook_id": "wh_01J5KX001",
    "url": "https://api.acme.com/webhooks/unifiedvoice",
    "events": ["job.completed", "job.failed", "quota.warning"],
    "enabled": true,
    "created_at": "2026-06-26T14:30:00Z"
  }
}
```

### GET /v1/webhooks

List registered webhooks.

### PUT /v1/webhooks/{webhook_id}

Update a webhook.

### DELETE /v1/webhooks/{webhook_id}

Delete a webhook.

### GET /v1/webhooks/{webhook_id}/deliveries

List delivery attempts.

**Response (200 OK):**

```json
{
  "data": {
    "deliveries": [
      {
        "delivery_id": "del_01J5KX001",
        "event_type": "job.completed",
        "status": "delivered",
        "http_status": 200,
        "attempt": 1,
        "payload_size_bytes": 1024,
        "response_time_ms": 120,
        "delivered_at": "2026-06-26T14:35:00Z"
      },
      {
        "delivery_id": "del_01J5KX002",
        "event_type": "job.completed",
        "status": "failed",
        "http_status": 500,
        "attempt": 3,
        "error": "timeout after 10s",
        "next_retry_at": "2026-06-26T15:05:00Z"
      }
    ]
  }
}
```

### GET /v1/notifications

List in-app notifications for the current user.

**Response (200 OK):**

```json
{
  "data": {
    "notifications": [
      {
        "notification_id": "ntf_01J5KX001",
        "type": "job_completed",
        "title": "Transcription Complete",
        "message": "Your file 'meeting.mp3' has been transcribed.",
        "data": { "job_id": "01J5KX001", "transcript_id": "tr_01J5KX001" },
        "read": false,
        "created_at": "2026-06-26T14:35:00Z"
      }
    ],
    "unread_count": 3
  }
}
```

### PUT /v1/notifications/{notification_id}/read

Mark notification as read.

## 16.2 Kafka Consumer Specification

```
Consumer Group: notification-dispatcher
Input Topics:
  - jobs.lifecycle        (job completed/failed → webhook + in-app)
  - billing.alerts        (quota warning → email + in-app)
  - auth.events           (new login from unknown device → email)
  - agent.escalations     (agent cannot resolve failure → admin notification)
```

## 16.3 Go Domain Types

```go
// services/notification/internal/domain/models.go

package domain

type WebhookRegistration struct {
    WebhookID string    `json:"webhook_id" db:"webhook_id"`
    TenantID  string    `json:"tenant_id" db:"tenant_id"`
    URL       string    `json:"url" db:"url"`
    Events    []string  `json:"events" db:"events"`
    Secret    string    `json:"-" db:"secret_hash"`
    Enabled   bool      `json:"enabled" db:"enabled"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type WebhookDelivery struct {
    DeliveryID    string     `json:"delivery_id" db:"delivery_id"`
    WebhookID     string     `json:"webhook_id" db:"webhook_id"`
    EventType     string     `json:"event_type" db:"event_type"`
    Status        string     `json:"status" db:"status"`
    HTTPStatus    int        `json:"http_status,omitempty" db:"http_status"`
    Attempt       int        `json:"attempt" db:"attempt"`
    PayloadSize   int        `json:"payload_size_bytes" db:"payload_size"`
    ResponseTimeMs int64     `json:"response_time_ms,omitempty" db:"response_time_ms"`
    Error         string     `json:"error,omitempty" db:"error"`
    NextRetryAt   *time.Time `json:"next_retry_at,omitempty" db:"next_retry_at"`
    DeliveredAt   *time.Time `json:"delivered_at,omitempty" db:"delivered_at"`
    CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

type InAppNotification struct {
    NotificationID string    `json:"notification_id" db:"notification_id"`
    TenantID       string    `json:"tenant_id" db:"tenant_id"`
    UserID         string    `json:"user_id" db:"user_id"`
    Type           string    `json:"type" db:"type"`
    Title          string    `json:"title" db:"title"`
    Message        string    `json:"message" db:"message"`
    Data           any       `json:"data,omitempty" db:"data"`
    Read           bool      `json:"read" db:"read"`
    CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

type WebhookPayload struct {
    EventType string `json:"event_type"`
    EventID   string `json:"event_id"`
    TenantID  string `json:"tenant_id"`
    Timestamp string `json:"timestamp"`
    Data      any    `json:"data"`
}
```

## 16.4 Webhook Delivery Logic

```go
// services/notification/internal/service/webhook_sender.go

package service

type WebhookSender struct {
    httpClient *http.Client
    repo       repository.WebhookRepository
    breaker    *gobreaker.CircuitBreaker
}

func (s *WebhookSender) Send(ctx context.Context, webhook *domain.WebhookRegistration, payload *domain.WebhookPayload) error {
    // 1. Marshal payload to JSON
    // 2. Compute HMAC-SHA256 signature using webhook secret
    // 3. POST to webhook URL with headers:
    //    - X-UnifiedVoice-Signature: sha256={hmac}
    //    - X-UnifiedVoice-Event: {event_type}
    //    - X-UnifiedVoice-Delivery: {delivery_id}
    //    - Content-Type: application/json
    // 4. Record delivery attempt
    // 5. On failure: schedule retry with exponential backoff
    //    Retry schedule: 30s, 5m, 30m, 2h, 12h (5 retries max)
    ...
}
```

## 16.5 Database DDL

```sql
-- migrations/notification/001_create_notification_tables.up.sql

CREATE TABLE IF NOT EXISTS webhook_registrations (
    webhook_id    VARCHAR(26) PRIMARY KEY,
    tenant_id     VARCHAR(64) NOT NULL,
    url           TEXT NOT NULL,
    events        JSONB NOT NULL DEFAULT '[]',
    secret_hash   VARCHAR(128) NOT NULL,
    enabled       BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhooks_tenant ON webhook_registrations(tenant_id);
CREATE INDEX idx_webhooks_enabled ON webhook_registrations(tenant_id, enabled) WHERE enabled = true;

CREATE TABLE IF NOT EXISTS webhook_deliveries (
    delivery_id     VARCHAR(26) PRIMARY KEY,
    webhook_id      VARCHAR(26) NOT NULL REFERENCES webhook_registrations(webhook_id),
    event_type      VARCHAR(50) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    http_status     SMALLINT,
    attempt         SMALLINT NOT NULL DEFAULT 1,
    payload_size    INTEGER NOT NULL DEFAULT 0,
    response_time_ms BIGINT,
    error           TEXT,
    next_retry_at   TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_deliveries_webhook ON webhook_deliveries(webhook_id);
CREATE INDEX idx_deliveries_retry ON webhook_deliveries(next_retry_at) WHERE status = 'pending' AND next_retry_at IS NOT NULL;

CREATE TABLE IF NOT EXISTS in_app_notifications (
    notification_id VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    user_id         VARCHAR(26) NOT NULL,
    type            VARCHAR(50) NOT NULL,
    title           VARCHAR(255) NOT NULL,
    message         TEXT NOT NULL,
    data            JSONB,
    read            BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notifications_user ON in_app_notifications(user_id, read, created_at DESC);
CREATE INDEX idx_notifications_tenant ON in_app_notifications(tenant_id);
```

---

# MODULE 17: Analytics & Reporting Service

## 17.1 REST API Endpoints

### GET /v1/analytics/overview

```
Method:  GET
Path:    /v1/analytics/overview
Auth:    Bearer JWT (billing:read permission)
Query:   ?period=30d  (7d|30d|90d|custom)&from=2026-06-01&to=2026-06-26
```

**Response (200 OK):**

```json
{
  "data": {
    "period": { "from": "2026-05-27", "to": "2026-06-26" },
    "totals": {
      "jobs_completed": 1842,
      "jobs_failed": 23,
      "total_audio_hours": 1245.5,
      "total_words_transcribed": 8420000,
      "avg_accuracy": 0.94,
      "avg_processing_time_ms": 180000,
      "unique_users": 35
    },
    "trends": {
      "jobs_per_day": [
        { "date": "2026-06-25", "count": 82 },
        { "date": "2026-06-26", "count": 95 }
      ],
      "accuracy_trend": [
        { "date": "2026-06-25", "avg": 0.943 },
        { "date": "2026-06-26", "avg": 0.945 }
      ]
    },
    "breakdown": {
      "by_provider": {
        "local_whisper": { "jobs": 1500, "minutes": 980.0, "avg_accuracy": 0.95 },
        "openai_api": { "jobs": 342, "minutes": 265.5, "avg_accuracy": 0.93 }
      },
      "by_language": {
        "en": { "jobs": 1500, "minutes": 1000.0 },
        "es": { "jobs": 200, "minutes": 150.0 },
        "fr": { "jobs": 142, "minutes": 95.5 }
      }
    }
  }
}
```

### GET /v1/analytics/latency

```
Method:  GET
Path:    /v1/analytics/latency
Auth:    Bearer JWT (billing:read permission)
Query:   ?period=7d&step=stt_inference
```

**Response (200 OK):**

```json
{
  "data": {
    "step": "stt_inference",
    "period": "7d",
    "percentiles": {
      "p50": 120000,
      "p90": 280000,
      "p95": 450000,
      "p99": 720000
    },
    "by_provider": {
      "local_whisper": { "p50": 95000, "p90": 210000 },
      "openai_api": { "p50": 180000, "p90": 350000 }
    }
  }
}
```

### GET /v1/analytics/agent-decisions

```
Method:  GET
Path:    /v1/analytics/agent-decisions
Auth:    Bearer JWT (billing:read permission)
Query:   ?period=7d
```

**Response (200 OK):**

```json
{
  "data": {
    "total_decisions": 1842,
    "by_type": {
      "routing": { "count": 1842, "avg_confidence": 0.91 },
      "recovery": { "count": 23, "avg_confidence": 0.85 },
      "planning": { "count": 1842, "avg_confidence": 0.93 }
    },
    "provider_selection": {
      "local_whisper": { "selected": 1500, "overridden": 12 },
      "openai_api": { "selected": 342, "fallback": 45 }
    },
    "recovery_outcomes": {
      "retry_succeeded": 18,
      "fallback_succeeded": 3,
      "escalated": 2
    }
  }
}
```

## 17.2 Kafka Consumer Specification

```
Consumer Group: analytics-event-ingester
Input Topics:
  - jobs.lifecycle
  - usage.stt
  - usage.streaming
  - usage.tts
  - transcript.events
  - auth.events
  - agent.escalations
```

## 17.3 Go Domain Types

```go
// services/analytics/internal/domain/models.go

package domain

type AnalyticsEvent struct {
    EventID    string            `json:"event_id" db:"event_id"`
    TenantID   string            `json:"tenant_id" db:"tenant_id"`
    EventType  string            `json:"event_type" db:"event_type"`
    Dimensions map[string]string `json:"dimensions" db:"dimensions"`
    Value      float64           `json:"value" db:"value"`
    Timestamp  time.Time         `json:"timestamp" db:"timestamp"`
}

type AnalyticsRollup struct {
    TenantID   string    `json:"tenant_id" db:"tenant_id"`
    Metric     string    `json:"metric" db:"metric"`
    Period     string    `json:"period" db:"period"`
    Dimensions string    `json:"dimensions" db:"dimensions"`
    Sum        float64   `json:"sum" db:"sum"`
    Count      int64     `json:"count" db:"count"`
    Min        float64   `json:"min" db:"min_val"`
    Max        float64   `json:"max" db:"max_val"`
    Avg        float64   `json:"avg" db:"avg_val"`
    UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}
```

## 17.4 Database DDL

```sql
-- migrations/analytics/001_create_analytics_tables.up.sql

CREATE TABLE IF NOT EXISTS analytics_events (
    event_id     VARCHAR(26) NOT NULL,
    tenant_id    VARCHAR(64) NOT NULL,
    event_type   VARCHAR(64) NOT NULL,
    dimensions   JSONB DEFAULT '{}',
    value        DOUBLE PRECISION NOT NULL DEFAULT 0,
    timestamp    TIMESTAMPTZ NOT NULL
) PARTITION BY RANGE (timestamp);

CREATE INDEX idx_analytics_tenant_type ON analytics_events(tenant_id, event_type, timestamp);

CREATE TABLE IF NOT EXISTS analytics_rollups (
    tenant_id    VARCHAR(64) NOT NULL,
    metric       VARCHAR(64) NOT NULL,
    period       VARCHAR(10) NOT NULL,
    dimensions   VARCHAR(255) NOT NULL DEFAULT '',
    sum          DOUBLE PRECISION NOT NULL DEFAULT 0,
    count        BIGINT NOT NULL DEFAULT 0,
    min_val      DOUBLE PRECISION NOT NULL DEFAULT 0,
    max_val      DOUBLE PRECISION NOT NULL DEFAULT 0,
    avg_val      DOUBLE PRECISION NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, metric, period, dimensions)
);
```

---

# MODULE 18: Admin & Configuration Service

## 18.1 REST API Endpoints

### GET /v1/admin/system/health

```
Method:  GET
Path:    /v1/admin/system/health
Auth:    Bearer JWT (admin:* permission — super_admin only)
```

**Response (200 OK):**

```json
{
  "data": {
    "status": "healthy",
    "services": [
      { "name": "ingestion", "status": "UP", "pods": 2, "version": "1.2.0" },
      { "name": "stt-batch", "status": "UP", "pods": 4, "version": "1.2.0" },
      { "name": "stt-streaming", "status": "UP", "pods": 3, "version": "1.2.0" },
      { "name": "tts", "status": "UP", "pods": 2, "version": "1.2.0" },
      { "name": "orchestrator", "status": "UP", "pods": 3, "version": "1.2.0" },
      { "name": "agent-orchestrator", "status": "UP", "pods": 3, "version": "1.2.0" }
    ],
    "infrastructure": {
      "postgresql": { "status": "UP", "primary": true, "replica_lag_ms": 12 },
      "redis": { "status": "UP", "sentinel_nodes": 3, "memory_used_mb": 1024 },
      "kafka": { "status": "UP", "brokers": 3, "under_replicated": 0 },
      "minio": { "status": "UP", "nodes": 4, "used_tb": 18.5, "capacity_tb": 50 },
      "elasticsearch": { "status": "UP", "nodes": 3, "indices": 12 }
    },
    "gpu": {
      "total_gpus": 16,
      "available_gpus": 6,
      "models_loaded": [
        { "model": "whisper-large-v3", "replicas": 3, "gpu_memory_gb": 30 },
        { "model": "custom-llm", "replicas": 1, "gpu_memory_gb": 48 },
        { "model": "faster-whisper", "replicas": 1, "gpu_memory_gb": 6 },
        { "model": "vits-tts", "replicas": 1, "gpu_memory_gb": 4 }
      ]
    },
    "checked_at": "2026-06-26T14:30:00Z"
  }
}
```

### GET /v1/admin/tenants

List all tenants (admin only).

**Response (200 OK):**

```json
{
  "data": {
    "tenants": [
      {
        "tenant_id": "tenant_acme_01J5KX001",
        "org_name": "Acme Corp",
        "plan": "enterprise",
        "status": "active",
        "users_count": 15,
        "stt_minutes_used": 1842.5,
        "storage_used_gb": 45.2,
        "created_at": "2026-01-15T10:00:00Z"
      }
    ]
  }
}
```

### GET /v1/admin/feature-flags

```
Method:  GET
Path:    /v1/admin/feature-flags
Auth:    Bearer JWT (admin:* permission)
```

**Response (200 OK):**

```json
{
  "data": {
    "flags": [
      {
        "flag_id": "streaming_v2",
        "name": "Streaming STT V2 Engine",
        "enabled": false,
        "description": "Use the new streaming inference pipeline",
        "overrides": [
          { "tenant_id": "tenant_beta_01", "enabled": true }
        ]
      },
      {
        "flag_id": "agent_cost_optimizer",
        "name": "Cost Optimization Agent",
        "enabled": true,
        "description": "Enable AI agent cost optimization decisions"
      }
    ]
  }
}
```

### PUT /v1/admin/feature-flags/{flag_id}

Toggle a feature flag globally or per-tenant.

**Request:**

```json
{
  "enabled": true,
  "tenant_overrides": {
    "tenant_beta_01": true,
    "tenant_acme_01": false
  }
}
```

### POST /v1/admin/config

Update global system configuration.

### GET /v1/admin/dead-letter-queue

List unresolved dead letter jobs.

### POST /v1/admin/dead-letter-queue/{id}/resolve

Manually resolve a dead letter job (retry or discard).

## 18.2 Go Domain Types

```go
// services/admin/internal/domain/models.go

package domain

type FeatureFlag struct {
    FlagID      string           `json:"flag_id" db:"flag_id"`
    Name        string           `json:"name" db:"name"`
    Description string           `json:"description" db:"description"`
    Enabled     bool             `json:"enabled" db:"enabled"`
    Overrides   []TenantOverride `json:"overrides,omitempty"`
    CreatedAt   time.Time        `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time        `json:"updated_at" db:"updated_at"`
}

type TenantOverride struct {
    TenantID string `json:"tenant_id" db:"tenant_id"`
    Enabled  bool   `json:"enabled" db:"enabled"`
}

type GlobalConfig struct {
    Key       string    `json:"key" db:"key"`
    Value     any       `json:"value" db:"value"`
    Category  string    `json:"category" db:"category"`
    UpdatedBy string    `json:"updated_by" db:"updated_by"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type AdminAuditEntry struct {
    AuditID   string    `json:"audit_id" db:"audit_id"`
    AdminID   string    `json:"admin_id" db:"admin_id"`
    Action    string    `json:"action" db:"action"`
    Resource  string    `json:"resource" db:"resource"`
    OldValue  any       `json:"old_value,omitempty" db:"old_value"`
    NewValue  any       `json:"new_value" db:"new_value"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}
```

## 18.3 Service Interface

```go
// services/admin/internal/service/service.go

package service

type AdminService interface {
    GetSystemHealth(ctx context.Context) (*SystemHealthReport, error)
    ListTenants(ctx context.Context, filter TenantFilter) ([]TenantSummary, int, error)
}

type FeatureFlagService interface {
    List(ctx context.Context) ([]domain.FeatureFlag, error)
    Get(ctx context.Context, flagID string) (*domain.FeatureFlag, error)
    Update(ctx context.Context, flagID string, req UpdateFlagRequest) error
    IsEnabled(ctx context.Context, flagID, tenantID string) (bool, error)
}

type ConfigService interface {
    GetAll(ctx context.Context) ([]domain.GlobalConfig, error)
    Set(ctx context.Context, key string, value any, adminID string) error
}
```

## 18.4 Database DDL

```sql
-- migrations/admin/001_create_admin_tables.up.sql

CREATE TABLE IF NOT EXISTS feature_flags (
    flag_id      VARCHAR(50) PRIMARY KEY,
    name         VARCHAR(255) NOT NULL,
    description  TEXT,
    enabled      BOOLEAN NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tenant_feature_overrides (
    flag_id      VARCHAR(50) NOT NULL REFERENCES feature_flags(flag_id),
    tenant_id    VARCHAR(64) NOT NULL,
    enabled      BOOLEAN NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (flag_id, tenant_id)
);

CREATE TABLE IF NOT EXISTS global_config (
    key          VARCHAR(100) PRIMARY KEY,
    value        JSONB NOT NULL,
    category     VARCHAR(50) NOT NULL,
    updated_by   VARCHAR(26) NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS admin_audit_log (
    audit_id     VARCHAR(26) PRIMARY KEY,
    admin_id     VARCHAR(26) NOT NULL,
    action       VARCHAR(50) NOT NULL,
    resource     VARCHAR(100) NOT NULL,
    old_value    JSONB,
    new_value    JSONB NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_admin_audit_admin ON admin_audit_log(admin_id, created_at DESC);
CREATE INDEX idx_admin_audit_resource ON admin_audit_log(resource, created_at DESC);
```

---

# MODULE 19: AI Agent Orchestrator Service

## 19.1 gRPC Service Definition

```protobuf
// proto/agent/v1/agent.proto

syntax = "proto3";
package unifiedvoice.agent.v1;

option go_package = "github.com/unifiedvoice/proto/gen/agent/v1;agentv1";

import "google/protobuf/timestamp.proto";

service AgentOrchestratorService {
  rpc PlanPipeline(PlanPipelineRequest) returns (PlanPipelineResponse);
  rpc RouteProvider(RouteProviderRequest) returns (RouteProviderResponse);
  rpc HandleFailure(HandleFailureRequest) returns (RecoveryAction);
  rpc GetDecisionLog(GetDecisionLogRequest) returns (DecisionLogResponse);
}

message PlanPipelineRequest {
  string job_id = 1;
  string tenant_id = 2;
  AudioMetadata audio_metadata = 3;
  TenantConfig tenant_config = 4;
}

message AudioMetadata {
  int64  duration_ms = 1;
  string codec = 2;
  int32  sample_rate = 3;
  int32  channels = 4;
  string language_hint = 5;
}

message TenantConfig {
  string pipeline_preset = 1;
  string provider_strategy = 2;
  repeated string fallback_chain = 3;
  bool   diarization_enabled = 4;
  repeated string llm_enrichments = 5;
  repeated string translation_targets = 6;
}

message PlanPipelineResponse {
  repeated PipelineStep steps = 1;
  string  recommended_provider = 2;
  string  recommended_model = 3;
  float   confidence = 4;
  string  reasoning = 5;
  string  trace_id = 6;
}

message PipelineStep {
  string step_name = 1;
  int32  order = 2;
  bool   required = 3;
  map<string, string> params = 4;
}

message RouteProviderRequest {
  string job_id = 1;
  string tenant_id = 2;
  int64  audio_duration_ms = 3;
  string language = 4;
  string tenant_strategy = 5;
  repeated string fallback_chain = 6;
}

message RouteProviderResponse {
  string provider = 1;
  string model = 2;
  float  confidence = 3;
  string reasoning = 4;
  double estimated_cost_cents = 5;
  int32  estimated_wait_seconds = 6;
  string trace_id = 7;
}

message HandleFailureRequest {
  string job_id = 1;
  string tenant_id = 2;
  string failed_step = 3;
  string failed_provider = 4;
  string error_code = 5;
  string error_message = 6;
  int32  attempt_number = 7;
}

message RecoveryAction {
  string action = 1;
  string provider = 2;
  string model = 3;
  map<string, string> params = 4;
  float  confidence = 5;
  string reasoning = 6;
  string trace_id = 7;
}

message GetDecisionLogRequest {
  string job_id = 1;
  string tenant_id = 2;
}

message DecisionLogResponse {
  repeated DecisionEntry entries = 1;
}

message DecisionEntry {
  string decision_id = 1;
  string agent_type = 2;
  string action = 3;
  float  confidence = 4;
  string reasoning = 5;
  repeated ToolCall tool_calls = 6;
  google.protobuf.Timestamp created_at = 7;
}

message ToolCall {
  string tool_name = 1;
  string input = 2;
  string output = 3;
  int64  duration_ms = 4;
}
```

## 19.2 Go Domain Types

```go
// services/agent-orchestrator/internal/domain/models.go

package domain

type AgentType string

const (
    AgentPlanning     AgentType = "planning"
    AgentRouting      AgentType = "routing"
    AgentRecovery     AgentType = "recovery"
    AgentQuality      AgentType = "quality"
    AgentCostOptimizer AgentType = "cost_optimizer"
)

type ReActStep struct {
    StepNumber  int       `json:"step_number"`
    Phase       string    `json:"phase"`
    Content     string    `json:"content"`
    ToolCall    *ToolCall `json:"tool_call,omitempty"`
    ToolResult  string    `json:"tool_result,omitempty"`
    Timestamp   time.Time `json:"timestamp"`
}

type ToolCall struct {
    ToolName  string `json:"tool_name"`
    Input     any    `json:"input"`
    Output    any    `json:"output"`
    DurationMs int64 `json:"duration_ms"`
}

type DecisionTrace struct {
    DecisionID string      `json:"decision_id" db:"decision_id"`
    JobID      string      `json:"job_id" db:"job_id"`
    TenantID   string      `json:"tenant_id" db:"tenant_id"`
    AgentType  AgentType   `json:"agent_type" db:"agent_type"`
    Action     string      `json:"action" db:"action"`
    Confidence float32     `json:"confidence" db:"confidence"`
    Reasoning  string      `json:"reasoning" db:"reasoning"`
    Steps      []ReActStep `json:"steps" db:"steps"`
    DurationMs int64       `json:"duration_ms" db:"duration_ms"`
    CreatedAt  time.Time   `json:"created_at" db:"created_at"`
}

type RegisteredTool struct {
    ToolID      string   `json:"tool_id" db:"tool_id"`
    Name        string   `json:"name" db:"name"`
    Description string   `json:"description" db:"description"`
    AgentTypes  []string `json:"agent_types" db:"agent_types"`
    Endpoint    string   `json:"endpoint" db:"endpoint"`
    InputSchema string   `json:"input_schema" db:"input_schema"`
    Enabled     bool     `json:"enabled" db:"enabled"`
}

type AgentFeedback struct {
    FeedbackID string    `json:"feedback_id" db:"feedback_id"`
    DecisionID string    `json:"decision_id" db:"decision_id"`
    JobID      string    `json:"job_id" db:"job_id"`
    Outcome    string    `json:"outcome" db:"outcome"`
    WasCorrect bool      `json:"was_correct" db:"was_correct"`
    CreatedAt  time.Time `json:"created_at" db:"created_at"`
}
```

## 19.3 Agent Runtime Architecture

```go
// services/agent-orchestrator/internal/agent/runtime.go

package agent

type AgentRuntime struct {
    llmClient    *kserve.InferenceClient
    toolRegistry *ToolRegistry
    decisionRepo repository.DecisionRepository
    cache        *cache.Cache
    maxSteps     int
}

func (r *AgentRuntime) Execute(ctx context.Context, agentType domain.AgentType, prompt string) (*domain.DecisionTrace, error) {
    // 1. Load agent system prompt for agentType
    // 2. Load available tools from registry for this agent type
    // 3. Enter ReAct loop (max r.maxSteps iterations):
    //    a. Send prompt + conversation history to Custom LLM via KServe
    //    b. Parse response: Thought / Action / Action Input
    //    c. If Action == "finish": extract final answer, break
    //    d. If Action == tool_name: execute tool via gRPC, append Observation
    //    e. Append step to DecisionTrace
    // 4. Record DecisionTrace to PostgreSQL
    // 5. Index full trace to Elasticsearch (searchable)
    // 6. Return decision
    ...
}

type ToolRegistry struct {
    tools map[string]Tool
}

type Tool interface {
    Name() string
    Description() string
    Execute(ctx context.Context, input any) (any, error)
}
```

## 19.4 Registered Tools

```go
// services/agent-orchestrator/internal/tools/

// Planning Agent Tools:
// - get_audio_metadata: fetches audio file metadata from Ingestion service
// - get_tenant_config: fetches tenant pipeline/provider config from Config service
// - get_model_catalog: lists available models and their capabilities

// Routing Agent Tools:
// - get_gpu_availability: queries KServe/K8s for free GPU slots
// - get_queue_depth: checks Kafka consumer lag for STT workers
// - get_provider_health: checks circuit breaker state for each provider
// - get_provider_costs: calculates cost estimate for a given provider + duration
// - get_tenant_budget: checks remaining budget from Billing service

// Recovery Agent Tools:
// - get_job_history: retrieves previous attempts and their outcomes
// - retry_job: re-dispatches a failed job with new parameters
// - skip_step: marks a step as skipped and advances pipeline
// - escalate: creates an admin notification for manual intervention
// - compare_transcripts: compares two transcription results for quality

type GPUAvailabilityTool struct {
    kserveClient *kserve.InferenceClient
}

func (t *GPUAvailabilityTool) Name() string { return "get_gpu_availability" }

func (t *GPUAvailabilityTool) Execute(ctx context.Context, input any) (any, error) {
    // Query KServe endpoints for GPU utilization
    // Return: { nodes: [{ node: "node10", free_gpus: 2 }], queue_depth: 8 }
    ...
}

type ProviderCostTool struct {
    billingClient billingv1.BillingServiceClient
}

func (t *ProviderCostTool) Name() string { return "get_provider_costs" }

func (t *ProviderCostTool) Execute(ctx context.Context, input any) (any, error) {
    // Calculate cost based on provider pricing and audio duration
    // Local: GPU-hour cost (prorated)
    // API: per-minute pricing from provider
    // Return: { provider: "local", cost_cents: 2, currency: "USD" }
    ...
}
```

## 19.5 Database DDL

```sql
-- migrations/agent/001_create_agent_tables.up.sql

CREATE TABLE IF NOT EXISTS agent_decisions (
    decision_id  VARCHAR(26) PRIMARY KEY,
    job_id       VARCHAR(26) NOT NULL,
    tenant_id    VARCHAR(64) NOT NULL,
    agent_type   VARCHAR(30) NOT NULL,
    action       VARCHAR(50) NOT NULL,
    confidence   REAL NOT NULL,
    reasoning    TEXT NOT NULL,
    steps        JSONB NOT NULL DEFAULT '[]',
    duration_ms  BIGINT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agent_decisions_job ON agent_decisions(job_id);
CREATE INDEX idx_agent_decisions_tenant ON agent_decisions(tenant_id, created_at DESC);
CREATE INDEX idx_agent_decisions_type ON agent_decisions(agent_type, created_at DESC);

CREATE TABLE IF NOT EXISTS tool_registry (
    tool_id       VARCHAR(50) PRIMARY KEY,
    name          VARCHAR(100) NOT NULL,
    description   TEXT NOT NULL,
    agent_types   JSONB NOT NULL DEFAULT '[]',
    endpoint      TEXT NOT NULL,
    input_schema  JSONB NOT NULL DEFAULT '{}',
    enabled       BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS agent_feedback (
    feedback_id  VARCHAR(26) PRIMARY KEY,
    decision_id  VARCHAR(26) NOT NULL REFERENCES agent_decisions(decision_id),
    job_id       VARCHAR(26) NOT NULL,
    outcome      VARCHAR(30) NOT NULL,
    was_correct  BOOLEAN NOT NULL,
    details      JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agent_feedback_decision ON agent_feedback(decision_id);
CREATE INDEX idx_agent_feedback_outcome ON agent_feedback(outcome, created_at DESC);
```

## 19.6 Elasticsearch Index for Decision Traces

```json
{
  "index": "agent-decisions",
  "mappings": {
    "properties": {
      "decision_id": { "type": "keyword" },
      "job_id": { "type": "keyword" },
      "tenant_id": { "type": "keyword" },
      "agent_type": { "type": "keyword" },
      "action": { "type": "keyword" },
      "confidence": { "type": "float" },
      "reasoning": { "type": "text", "analyzer": "standard" },
      "steps": {
        "type": "nested",
        "properties": {
          "phase": { "type": "keyword" },
          "content": { "type": "text" },
          "tool_name": { "type": "keyword" },
          "duration_ms": { "type": "long" }
        }
      },
      "duration_ms": { "type": "long" },
      "created_at": { "type": "date" }
    }
  },
  "settings": {
    "number_of_shards": 2,
    "number_of_replicas": 1
  }
}
```

## 19.7 Kafka Producer Specification

```
Output Topics:
  - agent.escalations     (when Recovery Agent cannot resolve and escalates)

Published Event:
message AgentEscalationEvent {
  string job_id = 1;
  string tenant_id = 2;
  string agent_type = 3;
  string failed_step = 4;
  string error_code = 5;
  string reasoning = 6;
  int32  attempts = 7;
  google.protobuf.Timestamp created_at = 8;
}
```

---

# MODULE 20: LLM Post-Processing Service

## 20.1 Kafka Consumer Specification

```
Consumer Group: llm-postprocessing-workers
Input Topic:    dispatch.llm
Output Topics:  llm.enrichment.completed, llm.enrichment.failed
Concurrency:    3 concurrent enrichments per pod
```

## 20.2 Go Domain Types

```go
// services/llm-postprocessing/internal/domain/models.go

package domain

type EnrichmentType string

const (
    EnrichSummarize       EnrichmentType = "summarize"
    EnrichEntities        EnrichmentType = "entities"
    EnrichActionItems     EnrichmentType = "action_items"
    EnrichSmartPunctuation EnrichmentType = "smart_punctuation"
    EnrichSentiment       EnrichmentType = "sentiment"
    EnrichTopics          EnrichmentType = "topics"
    EnrichPIIDetection    EnrichmentType = "pii_detection"
)

type EnrichmentRequest struct {
    JobID          string           `json:"job_id"`
    TenantID       string           `json:"tenant_id"`
    TranscriptText string           `json:"transcript_text"`
    Segments       []TranscriptSegment `json:"segments"`
    Enrichments    []EnrichmentType `json:"enrichments"`
    Language       string           `json:"language"`
}

type TranscriptSegment struct {
    Text      string `json:"text"`
    SpeakerID string `json:"speaker_id,omitempty"`
    StartMs   int64  `json:"start_ms"`
    EndMs     int64  `json:"end_ms"`
}

type EnrichmentResult struct {
    JobID       string    `json:"job_id" db:"job_id"`
    TenantID    string    `json:"tenant_id" db:"tenant_id"`
    Summary     *Summary  `json:"summary,omitempty" db:"summary"`
    Entities    []Entity  `json:"entities,omitempty" db:"entities"`
    ActionItems []ActionItem `json:"action_items,omitempty" db:"action_items"`
    Topics      []string  `json:"topics,omitempty" db:"topics"`
    Sentiment   *Sentiment `json:"sentiment,omitempty" db:"sentiment"`
    PIIEntities []PIIEntity `json:"pii_entities,omitempty" db:"pii_entities"`
    ProcessingMs int64    `json:"processing_ms" db:"processing_ms"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Summary struct {
    Brief    string `json:"brief"`
    Detailed string `json:"detailed"`
}

type Entity struct {
    Text  string `json:"text"`
    Type  string `json:"type"`
    Count int    `json:"count"`
}

type ActionItem struct {
    Text             string `json:"text"`
    Assignee         string `json:"assignee,omitempty"`
    DeadlineMentioned string `json:"deadline_mentioned,omitempty"`
}

type Sentiment struct {
    Overall string  `json:"overall"`
    Score   float32 `json:"score"`
}

type PIIEntity struct {
    Text     string `json:"text"`
    Type     string `json:"type"`
    StartPos int    `json:"start_pos"`
    EndPos   int    `json:"end_pos"`
    Redacted string `json:"redacted"`
}
```

## 20.3 Service Interface

```go
// services/llm-postprocessing/internal/service/service.go

package service

type LLMPostProcessingService interface {
    ProcessEnrichment(ctx context.Context, req *domain.EnrichmentRequest) (*domain.EnrichmentResult, error)
}

type PromptBuilder interface {
    BuildPrompt(ctx context.Context, enrichmentType domain.EnrichmentType, transcript string, tenantID string) (string, error)
}

type LLMInferenceClient interface {
    Infer(ctx context.Context, prompt string, maxTokens int) (string, error)
}
```

## 20.4 Enrichment Pipeline

```go
// services/llm-postprocessing/internal/service/pipeline.go

package service

type EnrichmentPipeline struct {
    llmClient     LLMInferenceClient
    promptBuilder PromptBuilder
    configClient  configv1.VocabConfigServiceClient
}

func (p *EnrichmentPipeline) ProcessEnrichment(ctx context.Context, req *domain.EnrichmentRequest) (*domain.EnrichmentResult, error) {
    result := &domain.EnrichmentResult{
        JobID:    req.JobID,
        TenantID: req.TenantID,
    }

    // Execute enrichments in order (some depend on others)
    for _, enrichment := range req.Enrichments {
        switch enrichment {
        case domain.EnrichSmartPunctuation:
            // 1. Fetch prompt template from Config service
            // 2. Build prompt with transcript segments
            // 3. Infer via KServe Custom LLM
            // 4. Parse structured JSON output
            // 5. Apply punctuation corrections to segments
        case domain.EnrichSummarize:
            // Generate brief (1-3 sentences) and detailed (1-3 paragraphs) summaries
        case domain.EnrichEntities:
            // Extract named entities: PERSON, ORG, DATE, LOCATION, PRODUCT
        case domain.EnrichActionItems:
            // Extract action items with assignee and deadline
        case domain.EnrichTopics:
            // Extract 5-10 key topics
        case domain.EnrichSentiment:
            // Overall sentiment: positive/negative/neutral with score
        case domain.EnrichPIIDetection:
            // Detect PII: emails, phone numbers, SSN, credit cards
            // Return positions for optional redaction
        }
    }

    return result, nil
}
```

## 20.5 Database DDL

```sql
-- migrations/llm/001_create_llm_tables.up.sql

CREATE TABLE IF NOT EXISTS enrichment_results (
    job_id        VARCHAR(26) PRIMARY KEY,
    tenant_id     VARCHAR(64) NOT NULL,
    summary       JSONB,
    entities      JSONB DEFAULT '[]',
    action_items  JSONB DEFAULT '[]',
    topics        JSONB DEFAULT '[]',
    sentiment     JSONB,
    pii_entities  JSONB DEFAULT '[]',
    processing_ms BIGINT NOT NULL DEFAULT 0,
    model         VARCHAR(50) NOT NULL,
    model_version VARCHAR(20),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_enrichment_tenant ON enrichment_results(tenant_id);

CREATE TABLE IF NOT EXISTS prompt_templates (
    template_id      VARCHAR(26) PRIMARY KEY,
    enrichment_type  VARCHAR(30) NOT NULL,
    name             VARCHAR(255) NOT NULL,
    system_prompt    TEXT NOT NULL,
    user_template    TEXT NOT NULL,
    output_schema    JSONB NOT NULL DEFAULT '{}',
    variables        JSONB DEFAULT '[]',
    is_default       BOOLEAN NOT NULL DEFAULT false,
    tenant_id        VARCHAR(64),
    version          INTEGER NOT NULL DEFAULT 1,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_prompts_type ON prompt_templates(enrichment_type, tenant_id);
CREATE INDEX idx_prompts_default ON prompt_templates(enrichment_type, is_default) WHERE is_default = true;
```

## 20.6 Protobuf Events

```protobuf
// Published to Kafka topic: llm.enrichment.completed
message LLMEnrichmentCompletedEvent {
  string job_id = 1;
  string tenant_id = 2;
  Summary summary = 3;
  repeated Entity entities = 4;
  repeated ActionItem action_items = 5;
  repeated string topics = 6;
  Sentiment sentiment = 7;
  repeated PIIEntity pii_entities = 8;
  int64  processing_ms = 9;
  string model = 10;
}

message Summary {
  string brief = 1;
  string detailed = 2;
}

message Entity {
  string text = 1;
  string type = 2;
  int32  count = 3;
}

message ActionItem {
  string text = 1;
  string assignee = 2;
  string deadline_mentioned = 3;
}

message Sentiment {
  string overall = 1;
  float  score = 2;
}

message PIIEntity {
  string text = 1;
  string type = 2;
  int32  start_pos = 3;
  int32  end_pos = 4;
  string redacted = 5;
}

// Published to Kafka topic: llm.enrichment.failed
message LLMEnrichmentFailedEvent {
  string job_id = 1;
  string tenant_id = 2;
  string error_code = 3;
  string error_message = 4;
  int32  retry_count = 5;
}
```

---

# MODULE 21: Kubeflow ML Pipeline Service

## 21.1 REST API Endpoints (Admin Only)

### GET /v1/admin/models

```
Method:  GET
Path:    /v1/admin/models
Auth:    Bearer JWT (admin:* permission)
```

**Response (200 OK):**

```json
{
  "data": {
    "models": [
      {
        "model_id": "whisper-large-v3",
        "name": "Whisper Large V3",
        "framework": "pytorch",
        "type": "stt",
        "current_version": "1.0.0",
        "versions": [
          {
            "version": "1.0.0",
            "status": "serving",
            "storage_uri": "s3://models/whisper/large-v3/v1.0",
            "gpu_memory_gb": 10,
            "replicas": 3,
            "created_at": "2026-06-01T00:00:00Z"
          }
        ],
        "serving_status": "ready",
        "gpu_allocated": 3,
        "kserve_endpoint": "whisper-large-v3.unifiedvoice-ml.svc.cluster.local"
      },
      {
        "model_id": "custom-llm",
        "name": "Custom LLM (7B)",
        "framework": "pytorch",
        "type": "llm",
        "current_version": "1.0.0",
        "serving_status": "ready",
        "gpu_allocated": 2,
        "kserve_endpoint": "custom-llm.unifiedvoice-ml.svc.cluster.local"
      }
    ]
  }
}
```

### POST /v1/admin/models/{model_id}/versions

Deploy a new model version.

**Request:**

```json
{
  "version": "1.1.0",
  "storage_uri": "s3://models/whisper/large-v3/v1.1",
  "canary_percent": 10,
  "rollout_strategy": "canary"
}
```

**Response (202 Accepted):**

```json
{
  "data": {
    "model_id": "whisper-large-v3",
    "version": "1.1.0",
    "deployment_id": "deploy_01J5KX001",
    "status": "deploying",
    "canary_percent": 10,
    "rollout_strategy": "canary"
  }
}
```

### GET /v1/admin/models/{model_id}/metrics

Model performance metrics.

**Response (200 OK):**

```json
{
  "data": {
    "model_id": "whisper-large-v3",
    "period": "24h",
    "metrics": {
      "requests_total": 4200,
      "avg_latency_ms": 1200,
      "p99_latency_ms": 3500,
      "error_rate": 0.002,
      "gpu_utilization_avg": 0.72,
      "gpu_memory_used_gb": 9.2,
      "throughput_per_second": 1.8
    }
  }
}
```

### POST /v1/admin/training/runs

Trigger a training pipeline.

**Request:**

```json
{
  "model_type": "whisper",
  "base_model": "whisper-large-v3",
  "dataset_path": "s3://models/training-data/medical-audio/",
  "hyperparameters": {
    "learning_rate": 0.0001,
    "epochs": 5,
    "batch_size": 16,
    "warmup_steps": 500
  },
  "gpu_count": 4,
  "experiment_name": "whisper-medical-finetune-v2"
}
```

**Response (202 Accepted):**

```json
{
  "data": {
    "run_id": "run_01J5KX001",
    "experiment_name": "whisper-medical-finetune-v2",
    "status": "queued",
    "estimated_duration_hours": 8,
    "created_at": "2026-06-26T14:30:00Z"
  }
}
```

### GET /v1/admin/training/runs

List training runs.

### GET /v1/admin/training/runs/{run_id}

Get training run details with live metrics (loss, accuracy).

### GET /v1/admin/gpu/status

```
Method:  GET
Path:    /v1/admin/gpu/status
Auth:    Bearer JWT (admin:* permission)
```

**Response (200 OK):**

```json
{
  "data": {
    "nodes": [
      {
        "node": "node10",
        "gpus": [
          { "index": 0, "model": "A100-80GB", "allocated_to": "whisper-large-v3", "memory_used_gb": 10, "utilization_pct": 68 },
          { "index": 1, "model": "A100-80GB", "allocated_to": "whisper-large-v3", "memory_used_gb": 10, "utilization_pct": 72 },
          { "index": 2, "model": "A100-80GB", "allocated_to": "custom-llm", "memory_used_gb": 48, "utilization_pct": 55 },
          { "index": 3, "model": "A100-80GB", "allocated_to": "custom-llm", "memory_used_gb": 24, "utilization_pct": 50 }
        ]
      },
      {
        "node": "node11",
        "gpus": [
          { "index": 0, "model": "A100-80GB", "allocated_to": "whisper-large-v3", "memory_used_gb": 10, "utilization_pct": 65 },
          { "index": 1, "model": "A100-80GB", "allocated_to": "faster-whisper", "memory_used_gb": 6, "utilization_pct": 40 },
          { "index": 2, "model": "A100-80GB", "allocated_to": "vits-tts/pyannote", "memory_used_gb": 8, "utilization_pct": 30 },
          { "index": 3, "model": "A100-80GB", "allocated_to": "nllb-200", "memory_used_gb": 8, "utilization_pct": 15 }
        ]
      }
    ],
    "summary": {
      "total_gpus": 16,
      "allocated_gpus": 10,
      "free_gpus": 6,
      "avg_utilization_pct": 49.4
    }
  }
}
```

## 21.2 gRPC Service Definition

```protobuf
// proto/ml/v1/ml.proto

syntax = "proto3";
package unifiedvoice.ml.v1;

option go_package = "github.com/unifiedvoice/proto/gen/ml/v1;mlv1";

import "google/protobuf/timestamp.proto";

service MLPipelineService {
  rpc ListModels(ListModelsRequest) returns (ListModelsResponse);
  rpc GetModelStatus(GetModelStatusRequest) returns (ModelStatusResponse);
  rpc DeployVersion(DeployVersionRequest) returns (DeployVersionResponse);
  rpc RollbackVersion(RollbackVersionRequest) returns (RollbackVersionResponse);
  rpc GetGPUStatus(GetGPUStatusRequest) returns (GPUStatusResponse);
  rpc TriggerTraining(TriggerTrainingRequest) returns (TriggerTrainingResponse);
  rpc GetTrainingRun(GetTrainingRunRequest) returns (TrainingRunResponse);
}

message ListModelsRequest {}

message ModelInfo {
  string model_id = 1;
  string name = 2;
  string framework = 3;
  string type = 4;
  string current_version = 5;
  string serving_status = 6;
  int32  gpu_allocated = 7;
  string kserve_endpoint = 8;
}

message ListModelsResponse {
  repeated ModelInfo models = 1;
}

message GetModelStatusRequest {
  string model_id = 1;
}

message ModelStatusResponse {
  string model_id = 1;
  string status = 2;
  int32  replicas_ready = 3;
  int32  replicas_desired = 4;
  ModelMetrics metrics = 5;
}

message ModelMetrics {
  int64  requests_total = 1;
  double avg_latency_ms = 2;
  double p99_latency_ms = 3;
  double error_rate = 4;
  double gpu_utilization = 5;
  double gpu_memory_used_gb = 6;
}

message DeployVersionRequest {
  string model_id = 1;
  string version = 2;
  string storage_uri = 3;
  int32  canary_percent = 4;
  string rollout_strategy = 5;
}

message DeployVersionResponse {
  string deployment_id = 1;
  string status = 2;
}

message RollbackVersionRequest {
  string model_id = 1;
  string target_version = 2;
}

message RollbackVersionResponse {
  string status = 1;
}

message GetGPUStatusRequest {}

message GPUInfo {
  string node = 1;
  int32  index = 2;
  string model_name = 3;
  string allocated_to = 4;
  double memory_used_gb = 5;
  double utilization_pct = 6;
}

message GPUStatusResponse {
  repeated GPUInfo gpus = 1;
  int32 total = 2;
  int32 allocated = 3;
  int32 free = 4;
}

message TriggerTrainingRequest {
  string model_type = 1;
  string base_model = 2;
  string dataset_path = 3;
  map<string, string> hyperparameters = 4;
  int32  gpu_count = 5;
  string experiment_name = 6;
}

message TriggerTrainingResponse {
  string run_id = 1;
  string status = 2;
}

message GetTrainingRunRequest {
  string run_id = 1;
}

message TrainingRunResponse {
  string run_id = 1;
  string experiment_name = 2;
  string status = 3;
  string model_type = 4;
  double current_loss = 5;
  int32  current_epoch = 6;
  int32  total_epochs = 7;
  double elapsed_hours = 8;
  double estimated_remaining_hours = 9;
  google.protobuf.Timestamp started_at = 10;
}
```

## 21.3 Go Domain Types

```go
// services/kubeflow-ml/internal/domain/models.go

package domain

type ModelInfo struct {
    ModelID        string         `json:"model_id" db:"model_id"`
    Name           string         `json:"name" db:"name"`
    Framework      string         `json:"framework" db:"framework"`
    Type           string         `json:"type" db:"type"`
    CurrentVersion string         `json:"current_version" db:"current_version"`
    ServingStatus  string         `json:"serving_status" db:"serving_status"`
    KServeEndpoint string         `json:"kserve_endpoint" db:"kserve_endpoint"`
    Versions       []ModelVersion `json:"versions,omitempty"`
    CreatedAt      time.Time      `json:"created_at" db:"created_at"`
    UpdatedAt      time.Time      `json:"updated_at" db:"updated_at"`
}

type ModelVersion struct {
    VersionID    string    `json:"version_id" db:"version_id"`
    ModelID      string    `json:"model_id" db:"model_id"`
    Version      string    `json:"version" db:"version"`
    Status       string    `json:"status" db:"status"`
    StorageURI   string    `json:"storage_uri" db:"storage_uri"`
    GPUMemoryGB  float64   `json:"gpu_memory_gb" db:"gpu_memory_gb"`
    Replicas     int       `json:"replicas" db:"replicas"`
    Metrics      any       `json:"metrics,omitempty" db:"metrics"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type TrainingRun struct {
    RunID             string            `json:"run_id" db:"run_id"`
    ExperimentName    string            `json:"experiment_name" db:"experiment_name"`
    ModelType         string            `json:"model_type" db:"model_type"`
    BaseModel         string            `json:"base_model" db:"base_model"`
    DatasetPath       string            `json:"dataset_path" db:"dataset_path"`
    Hyperparameters   map[string]string `json:"hyperparameters" db:"hyperparameters"`
    GPUCount          int               `json:"gpu_count" db:"gpu_count"`
    Status            string            `json:"status" db:"status"`
    CurrentEpoch      int               `json:"current_epoch" db:"current_epoch"`
    TotalEpochs       int               `json:"total_epochs" db:"total_epochs"`
    CurrentLoss       float64           `json:"current_loss" db:"current_loss"`
    BestLoss          float64           `json:"best_loss" db:"best_loss"`
    OutputModelURI    string            `json:"output_model_uri,omitempty" db:"output_model_uri"`
    KubeflowRunID     string            `json:"kubeflow_run_id" db:"kubeflow_run_id"`
    StartedAt         *time.Time        `json:"started_at,omitempty" db:"started_at"`
    CompletedAt       *time.Time        `json:"completed_at,omitempty" db:"completed_at"`
    CreatedAt         time.Time         `json:"created_at" db:"created_at"`
}

type GPUAllocation struct {
    Node           string  `json:"node" db:"node"`
    GPUIndex       int     `json:"gpu_index" db:"gpu_index"`
    GPUModel       string  `json:"gpu_model" db:"gpu_model"`
    AllocatedTo    string  `json:"allocated_to" db:"allocated_to"`
    MemoryUsedGB   float64 `json:"memory_used_gb" db:"memory_used_gb"`
    UtilizationPct float64 `json:"utilization_pct" db:"utilization_pct"`
    UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}
```

## 21.4 Service Interface

```go
// services/kubeflow-ml/internal/service/service.go

package service

type MLPipelineService interface {
    ListModels(ctx context.Context) ([]domain.ModelInfo, error)
    GetModelStatus(ctx context.Context, modelID string) (*domain.ModelInfo, error)
    DeployVersion(ctx context.Context, req DeployVersionRequest) (*DeploymentStatus, error)
    RollbackVersion(ctx context.Context, modelID, targetVersion string) error
    GetGPUStatus(ctx context.Context) ([]domain.GPUAllocation, error)
}

type TrainingService interface {
    TriggerTraining(ctx context.Context, req TriggerTrainingRequest) (*domain.TrainingRun, error)
    ListTrainingRuns(ctx context.Context, filter TrainingFilter) ([]domain.TrainingRun, error)
    GetTrainingRun(ctx context.Context, runID string) (*domain.TrainingRun, error)
    CancelTraining(ctx context.Context, runID string) error
}

type KServeClient interface {
    GetInferenceServiceStatus(ctx context.Context, name string) (*InferenceServiceStatus, error)
    UpdateInferenceService(ctx context.Context, name string, spec InferenceServiceSpec) error
    SetTrafficSplit(ctx context.Context, name string, canaryPercent int) error
}

type KubeflowClient interface {
    TriggerPipeline(ctx context.Context, pipelineName string, params map[string]string) (string, error)
    GetPipelineRun(ctx context.Context, runID string) (*PipelineRunStatus, error)
    CancelPipelineRun(ctx context.Context, runID string) error
}
```

## 21.5 Database DDL

```sql
-- migrations/ml/001_create_ml_tables.up.sql

CREATE TABLE IF NOT EXISTS model_catalog (
    model_id         VARCHAR(50) PRIMARY KEY,
    name             VARCHAR(255) NOT NULL,
    framework        VARCHAR(30) NOT NULL,
    type             VARCHAR(30) NOT NULL,
    current_version  VARCHAR(20) NOT NULL,
    serving_status   VARCHAR(20) NOT NULL DEFAULT 'not_deployed',
    kserve_endpoint  TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS model_versions (
    version_id     VARCHAR(26) PRIMARY KEY,
    model_id       VARCHAR(50) NOT NULL REFERENCES model_catalog(model_id),
    version        VARCHAR(20) NOT NULL,
    status         VARCHAR(20) NOT NULL DEFAULT 'uploading',
    storage_uri    TEXT NOT NULL,
    gpu_memory_gb  REAL NOT NULL,
    replicas       INTEGER NOT NULL DEFAULT 1,
    metrics        JSONB DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(model_id, version)
);

CREATE INDEX idx_model_versions_model ON model_versions(model_id);

CREATE TABLE IF NOT EXISTS training_runs (
    run_id            VARCHAR(26) PRIMARY KEY,
    experiment_name   VARCHAR(255) NOT NULL,
    model_type        VARCHAR(30) NOT NULL,
    base_model        VARCHAR(50) NOT NULL,
    dataset_path      TEXT NOT NULL,
    hyperparameters   JSONB NOT NULL DEFAULT '{}',
    gpu_count         INTEGER NOT NULL,
    status            VARCHAR(20) NOT NULL DEFAULT 'queued',
    current_epoch     INTEGER NOT NULL DEFAULT 0,
    total_epochs      INTEGER NOT NULL,
    current_loss      DOUBLE PRECISION,
    best_loss         DOUBLE PRECISION,
    output_model_uri  TEXT,
    kubeflow_run_id   VARCHAR(100),
    started_at        TIMESTAMPTZ,
    completed_at      TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_training_runs_status ON training_runs(status);
CREATE INDEX idx_training_runs_experiment ON training_runs(experiment_name);

CREATE TABLE IF NOT EXISTS gpu_allocations (
    node             VARCHAR(50) NOT NULL,
    gpu_index        INTEGER NOT NULL,
    gpu_model        VARCHAR(50) NOT NULL,
    allocated_to     VARCHAR(50),
    memory_used_gb   REAL NOT NULL DEFAULT 0,
    utilization_pct  REAL NOT NULL DEFAULT 0,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (node, gpu_index)
);
```

## 21.6 Kafka Producer Specification

```
Output Topics:
  - model.events     (model deployed, training completed, rollback)

Published Event:
message ModelEvent {
  string event_type = 1;
  string model_id = 2;
  string version = 3;
  string status = 4;
  string details = 5;
  google.protobuf.Timestamp timestamp = 6;
}
```

---

# Cross-Module Summary

## Database Summary (Part 2 — Modules 12-21)

| Module | Database | Tables | Key Indexes |
|--------|----------|--------|-------------|
| 12 — Orchestrator | unifiedvoice_orchestrator | job_pipelines, job_step_log, dead_letter_jobs | tenant, status, priority |
| 14 — Auth | unifiedvoice_auth | users, organizations, org_members, api_keys, login_attempts, auth_audit_log | email (unique), key_hash, tenant |
| 15 — Billing | unifiedvoice_billing | usage_events (partitioned), usage_summaries, plans, tenant_subscriptions, licenses | tenant+resource+timestamp |
| 16 — Notification | unifiedvoice_notification | webhook_registrations, webhook_deliveries, in_app_notifications | tenant, user+read, retry |
| 17 — Analytics | unifiedvoice_analytics | analytics_events (partitioned), analytics_rollups | tenant+type+timestamp |
| 18 — Admin | unifiedvoice_admin | feature_flags, tenant_feature_overrides, global_config, admin_audit_log | flag+tenant, resource |
| 19 — Agent | unifiedvoice_agent | agent_decisions, tool_registry, agent_feedback | job, tenant, type |
| 20 — LLM PostProc | unifiedvoice_llm | enrichment_results, prompt_templates | tenant, type |
| 21 — Kubeflow ML | unifiedvoice_ml | model_catalog, model_versions, training_runs, gpu_allocations | model, status, experiment |

## Kafka Topic Summary (Part 2 — Modules 12-21)

| Topic | Producer | Consumers |
|-------|----------|-----------|
| dispatch.preprocessing | Orchestrator | Preprocessing |
| dispatch.stt | Orchestrator | STT Batch |
| dispatch.diarization | Orchestrator | Diarization |
| dispatch.llm | Orchestrator | LLM PostProcessing |
| dispatch.translation | Orchestrator | Translation |
| jobs.lifecycle | Orchestrator | Notification, Analytics, Billing, Transcript Mgmt |
| billing.alerts | Billing | Notification |
| auth.events | Auth | Analytics, Notification |
| agent.escalations | Agent Orchestrator | Notification, Admin |
| config.updated | Admin | All services (cache invalidation) |
| model.events | Kubeflow ML | Admin, Agent Orchestrator |

## gRPC Communication Summary (Part 2 — Modules 12-21)

| Caller | Callee | Method |
|--------|--------|--------|
| API Gateway | Auth Service | ValidateToken, ValidateAPIKey |
| API Gateway | Billing Service | CheckQuota |
| Job Orchestrator | Agent Orchestrator | PlanPipeline, RouteProvider |
| Agent Orchestrator | KServe | Infer (Custom LLM for reasoning) |
| Agent Orchestrator | All services | RegisteredTools (gRPC to various endpoints) |
| Admin Service | All services | HealthCheck |
| Admin Service | Kubeflow ML | ModelOperations |
| LLM PostProcessing | KServe | Infer (Custom LLM for enrichment) |
| LLM PostProcessing | Vocab Config | GetPromptTemplate |

---

**End of Part 2.** This completes the Phase 6 Low-Level Design covering all 21 modules of the UnifiedVoice platform.
