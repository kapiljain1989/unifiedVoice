# UnifiedVoice — Feature Status

> Last updated: 2026-06-29 | API version: 1.9.0

## MVP Batch STT Pipeline

End-to-end audio transcription pipeline: upload audio → preprocess → STT → view/edit/export transcript.

### Services

| Service | Port | Status | Sprint |
|---------|------|--------|--------|
| Auth | 8081 | Done | 1 |
| Storage (gRPC) | 9050 | Done | 2 |
| Audio Ingestion | 8082 | Done | 2 |
| Orchestrator | 8083 | Done | 3 |
| Preprocessing | 8084 | Done | 3 |
| STT Engine | 8085 | Done | 4 |
| Transcript Management | 8086 | Done | 4 |
| Language Detection | 8087 | Done | 6 |
| Speaker Diarization | 8088 | Done | 6 |
| Translation | 8089 | Done | 6 |
| Notification | 8090 | Done | 6 |
| Streaming STT | 8091 | Done | 6 |
| Billing & Usage | 8092 | Done | 7 |
| Analytics & Reporting | 8093 | Done | 8 |
| Admin & Configuration | 8094 | Done | 9 |
| TTS (Text-to-Speech) | 8095 | Done | 10 |
| LLM Enrichment | 8096 | Done | 11 |

### Sprint 1 — Foundation

| Feature | Status | Details |
|---------|--------|---------|
| Go monorepo scaffold | Done | `go.work` workspace, shared `pkg/`, per-service `go.mod` |
| Shared config loader | Done | `pkg/config` — Viper-based, env vars + YAML, generics |
| Shared database pool | Done | `pkg/database` — pgxpool, migration runner (golang-migrate) |
| Shared Kafka client | Done | `pkg/kafka` — producer with tracing, consumer with group support |
| Shared auth middleware | Done | `pkg/auth` — RS256 JWT validation, Gin middleware, RBAC roles |
| Shared HTTP utilities | Done | `pkg/httputil` — response envelope, pagination, error mapping |
| Shared observability | Done | `pkg/observability` — zap logger, OpenTelemetry tracing |
| Shared health checks | Done | `pkg/health` — /healthz + /readyz with dependency checks |
| Auth service | Done | Register, login, refresh, logout, profile CRUD, API keys, org members |
| JWT RS256 tokens | Done | 15-min access tokens, 7-day refresh with rotation |
| RBAC roles | Done | Owner, Admin, Member, Viewer (15 permissions) |
| Docker Compose infra | Done | PostgreSQL 16, Redis 7, Kafka KRaft, MinIO |
| Makefile tooling | Done | dev, migrate, build, test, lint, proto, run-* targets |

### Sprint 2 — Storage & Ingestion

| Feature | Status | Details |
|---------|--------|---------|
| Storage gRPC service | Done | MinIO wrapper — upload, download, presigned URL, delete |
| Bucket auto-creation | Done | audio-raw, audio-processed, transcripts buckets |
| Protobuf definitions | Done | common/v1, storage/v1, ingestion/v1 |
| Audio upload endpoint | Done | `POST /v1/audio/upload` — multipart, file validation |
| Supported formats | Done | WAV, MP3, FLAC, OGG, M4A, WebM, MP4, WMA |
| Pipeline presets | Done | quick (2 steps), standard (5 steps), full (6 steps) |
| Job management | Done | `GET /v1/jobs`, `GET /v1/jobs/:id`, `DELETE /v1/jobs/:id` |
| Kafka event publishing | Done | `ingestion.jobs.created` with PipelineConfig |

### Sprint 3 — Orchestrator & Preprocessing

| Feature | Status | Details |
|---------|--------|---------|
| Pipeline state machine | Done | pending → processing → completed/failed/cancelled |
| Step-level tracking | Done | pending → dispatched → in_progress → completed/failed/skipped |
| Step dispatch via Kafka | Done | Per-step topics: dispatch.preprocessing, dispatch.stt, etc. |
| Retry logic | Done | Max 3 retries with exponential backoff |
| Pipeline cancel | Done | `DELETE /v1/pipelines/:job_id` — skips remaining steps |
| Pipeline list/detail | Done | `GET /v1/pipelines`, `GET /v1/pipelines/:job_id` |
| FFmpeg transcoding | Done | Convert any input → WAV 16 kHz mono PCM |
| Audio chunking | Done | Split audio >30 min into overlapping 30-min segments (30s overlap) |
| Completion events | Done | preprocessing.completed, preprocessing.failed |

### Sprint 4 — STT Engine & Transcript Management

| Feature | Status | Details |
|---------|--------|---------|
| STT provider interface | Done | Strategy pattern — pluggable providers |
| Local Whisper provider | Done | faster-whisper via OpenAI-compatible API (port 8000) |
| OpenAI Whisper support | Done | Configurable via `base_url` + `api_key` |
| Word-level timestamps | Done | Per-word start/end ms from Whisper verbose_json |
| Segment-level timestamps | Done | Per-segment start/end ms with confidence scores |
| STT completion events | Done | stt.completed, stt.failed → Orchestrator + Transcript |
| Transcript auto-creation | Done | Kafka consumer creates transcript from STT output |
| Transcript CRUD | Done | List, Get by ID, Get by Job ID, Update |
| Text editing | Done | `PUT /v1/transcripts/:id` — edit full_text or segments |
| Status workflow | Done | draft → finalized via status field |
| Export SRT | Done | SubRip format with HH:MM:SS,mmm timestamps |
| Export VTT | Done | WebVTT format with HH:MM:SS.mmm timestamps |
| Export TXT | Done | Plain text (full_text) |
| Export JSON | Done | Full transcript object as indented JSON |
| Transcript search | Done | PostgreSQL FTS with tsvector/tsquery, GIN index, `GET /v1/transcripts/search` with highlighted snippets and relevance scoring |
| Orchestrator STT events | Done | Consumes stt.completed/stt.failed to advance pipeline |

### Sprint 5 — Integration & Deployment

| Feature | Status | Details |
|---------|--------|---------|
| End-to-end integration tests | Done | 67 tests: auth, pipeline, transcript, billing, analytics, API keys, members, ingress, scale |
| Multi-stage Dockerfiles | Done | 7 services — golang:1.23-alpine builder → distroless runtime |
| Kind cluster deployment | Done | 3-node cluster (1 control + 2 workers), Kustomize manifests |
| K8s init containers | Done | wait-postgres, wait-kafka, wait-minio for startup ordering |
| K8s ConfigMaps | Done | Per-service configs with K8s DNS names |
| K8s Secrets | Done | jwt-keys Secret from .keys/ PEM files |
| K8s Whisper deployment | Done | faster-whisper-server in-cluster at whisper:8000 |
| NodePort access | Done | Auth:30081, Ingestion:30082, Orchestrator:30083, Transcript:30086 |
| Deploy script | Done | `scripts/kind-deploy.sh` — up/down/build/deploy/status/logs |
| Seed data script | Done | `scripts/seed.sh` — demo user + sample audio upload |
| Makefile targets | Done | kind-up, kind-down, kind-deploy, kind-status, seed |

## Phase 2 — Core AI Services

Expandable pipeline with language detection, speaker diarization, translation, notifications, and streaming STT.

| Service | Port | Status | Details |
|---------|------|--------|---------|
| Language Detection | 8087 | Done | Kafka worker, no DB |
| Speaker Diarization | 8088 | Done | Kafka worker, PostgreSQL |
| Translation | 8089 | Done | Kafka worker, PostgreSQL |
| Notification | 8090 | Done | Kafka consumer + REST API, PostgreSQL, NodePort 30090 |
| Streaming STT | 8091 | Done | WebSocket server, PostgreSQL, NodePort 30091 |

### Phase 2 Features

| Feature | Status | Details |
|---------|--------|---------|
| Language detection worker | Done | Kafka dispatch → langdetect.completed/langdetect.failed |
| Speaker diarization worker | Done | Kafka dispatch → diarization.completed/diarization.failed |
| Translation worker | Done | Kafka dispatch → translation.completed/translation.failed |
| Notification service | Done | Kafka lifecycle consumer + REST notifications API |
| Streaming STT service | Done | WebSocket server for real-time speech transcription |
| Orchestrator integration | Done | Routes to new dispatch topics based on pipeline config |
| Database setup | Done | 4 new DBs: diarization, translation, notification, streaming |
| K8s deployment | Done | All services in K8s with HPAs, PDBs, ConfigMaps |
| CI/CD pipeline | Done | Docker build matrix includes all 5 new services |

## Platform Services

Billing, usage tracking, and quota enforcement for multi-tenant resource management.

| Service | Port | Status | Details |
|---------|------|--------|---------|
| Billing & Usage | 8092 | Done | Usage tracking, quota enforcement, plan management |
| Analytics & Reporting | 8093 | Done | Pipeline metrics, step performance, error tracking |
| Admin & Configuration | 8094 | Done | Feature flags, system health, tenant overview, global config |

### Platform Features

| Feature | Status | Details |
|---------|--------|---------|
| Usage recording | Done | Kafka consumer records STT minutes using actual audio duration (not wall-clock pipeline time) |
| Plan tiers | Done | Free (60 min), Pro (6K min), Enterprise (100K min) seeded |
| Auto-provisioning | Done | New tenants get free plan automatically |
| Quota enforcement | Done | Ingestion checks quota before upload (fail-open) |
| Threshold alerts | Done | Publishes to billing.alerts at 80/90/100% usage |
| Usage APIs | Done | GET /v1/billing/usage, /usage/daily, /plan, /quota |
| Internal quota check | Done | POST /internal/v1/billing/check-quota (no auth) |
| Database migrations | Done | 4 tables: usage_events, usage_summaries, plans, tenant_subscriptions |
| K8s deployment | Done | Deployment, Service, HPA, PDB, Ingress |
| E2E tests | Done | 6 tests including full pipeline usage tracking |
| NGINX Ingress | Done | /v1/billing routes with CORS and rate limiting |

## API Key Management

Programmatic access via API keys — create, list, revoke keys with support for `X-API-Key` header and `Authorization: ApiKey <key>` formats.

### API Key Features

| Feature | Status | Details |
|---------|--------|---------|
| Create API key | Done | POST /v1/api-keys — generates `uv_k_` prefixed key, SHA-256 hashed storage |
| List API keys | Done | GET /v1/api-keys — returns metadata only (no raw key) |
| Revoke API key | Done | DELETE /v1/api-keys/:key_id — soft-revoke with revoked_at timestamp |
| API key authentication | Done | X-API-Key header and Authorization: ApiKey header support |
| Revoked key rejection | Done | Revoked keys return 401 Unauthorized |
| RBAC permissions | Done | Create/revoke require `api_key:manage` permission |
| E2E tests | Done | 7 tests: CRUD, auth via both headers, revoked rejection, no-auth |
| NGINX Ingress | Done | /v1/api-keys routes with CORS and rate limiting |
| Settings UI | Done | Create form, key table, revoke button, secret-reveal dialog with copy |

## Org Member Management

Organization member management — invite users by email, list members, update roles, remove members with last-owner protection.

### Org Member Features

| Feature | Status | Details |
|---------|--------|---------|
| Invite member | Done | POST /v1/members — add existing user by email with role |
| List members | Done | GET /v1/members — returns user_id, email, full_name, role, joined_at |
| Update member role | Done | PUT /v1/members/:user_id/role — change role with last-owner guard |
| Remove member | Done | DELETE /v1/members/:user_id — remove with last-owner guard |
| RBAC permissions | Done | Invite requires `org:invite`, update/remove require `org:manage` |
| Valid roles | Done | owner, admin, member, viewer — invite limited to admin/member/viewer |
| Last-owner protection | Done | Cannot change role of or remove the sole owner |
| E2E tests | Done | 6 tests: list, invite, update role, remove, no-auth, last-owner guard |
| NGINX Ingress | Done | /v1/members routes with CORS and rate limiting |
| Settings UI | Done | Invite form, member table, inline role dropdown, remove with confirmation |

## Analytics & Reporting

Pipeline performance metrics, per-tenant usage insights, step-level analytics, and error tracking.

| Service | Port | Status | Details |
|---------|------|--------|---------|
| Analytics | 8093 | Done | Kafka lifecycle consumer + REST analytics API |

### Analytics Features

| Feature | Status | Details |
|---------|--------|---------|
| Pipeline event recording | Done | Kafka consumer for completed/failed/cancelled lifecycle events |
| Daily pipeline stats | Done | Upsert daily aggregation: total, completed, failed, cancelled |
| Step-level stats | Done | Per-step tracking: runs, duration min/max/avg, failure rate |
| Overview API | Done | GET /v1/analytics/overview — period summary with success rate |
| Daily stats API | Done | GET /v1/analytics/pipelines/daily — daily breakdown array |
| Step performance API | Done | GET /v1/analytics/steps — per-step metrics with P50/P95 |
| Top errors API | Done | GET /v1/analytics/errors — error frequency with last-seen |
| Proto enrichment | Done | StepResult message, pipeline_type, audio_duration_ms in lifecycle events |
| Database migrations | Done | 3 tables: pipeline_events, daily_pipeline_stats, daily_step_stats |
| K8s deployment | Done | Deployment, Service, HPA, PDB, Ingress |
| E2E tests | Done | 10 tests: health, empty overview, daily, steps, errors, after-completion, no-auth, success rate, date filter, errors no-auth |
| NGINX Ingress | Done | /v1/analytics routes with CORS and rate limiting |
| Analytics UI | Done | Overview cards, daily trend chart, step table, error summary |

## Admin & Configuration

Feature flags, system health aggregation, tenant overview, and global configuration management for super admins.

| Service | Port | Status | Details |
|---------|------|--------|---------|
| Admin | 8094 | Done | REST API — feature flags, health grid, tenant list, system config |
| TTS | 8095 | Done | Text-to-speech synthesis — OpenAI, Piper, stub providers |

### Admin Features

| Feature | Status | Details |
|---------|--------|---------|
| Feature flag CRUD | Done | Create, read, update, delete with global/per-tenant scope |
| System health aggregation | Done | Concurrent /healthz ping to all services with latency tracking |
| Tenant overview | Done | Read-only view merging auth (org info) + billing (usage) data |
| System configuration | Done | Key-value store with upsert and audit trail |
| Super admin RBAC | Done | All endpoints gated with RequireRole("super_admin") |
| Internal tenant APIs | Done | GET /internal/v1/auth/tenants, GET /internal/v1/billing/tenants/usage |
| Database migrations | Done | 2 tables: feature_flags, system_configs |
| K8s deployment | Done | Deployment, Service, HPA, PDB, Ingress |
| E2E tests | Done | 7 tests: health, aggregation, flags CRUD, no-auth, super_admin, tenants, config |
| NGINX Ingress | Done | /v1/admin routes with CORS and rate limiting |
| Admin UI | Done | Tabbed page: health grid, flags table with toggles, tenant table, config editor |

## LLM Enrichment & AI Agents

Transcript enrichment via LLM providers and intelligent pipeline orchestration with AI agents.

| Service | Port | Status | Details |
|---------|------|--------|---------|
| LLM Enrichment | 8096 | Done | Kafka consumer + REST API, PostgreSQL |

### Enrichment Features

| Feature | Status | Details |
|---------|--------|---------|
| LLM enrichment service | Done | Summarization, entity extraction, action items, sentiment analysis |
| OpenAI provider | Done | GPT-based enrichment via OpenAI API |
| Vertex AI provider | Done | Google Vertex AI enrichment |
| Stub provider | Done | Deterministic output for testing |
| Kafka pipeline | Done | Consumes `dispatch.llm`, publishes `llm.completed/llm.failed` |
| Enrichment REST API | Done | `GET /v1/enrichments/job/:job_id` — returns enrichment results |
| Database migrations | Done | 1 table: `enrichment_results` |
| AI routing agent | Done | Selects optimal provider/model based on audio characteristics |
| AI quality agent | Done | Confidence scoring and retry decisions |
| AI recovery agent | Done | Automatic provider fallback and parameter adjustment on failure |
| STT provider fallback | Done | Graceful degradation when requested provider not found |
| Enrichment panel UI | Done | Summary, entities, action items, sentiment in transcript viewer |
| Advanced settings UI | Done | Pipeline defaults, provider preferences, enrichment toggles |

### Observability

| Feature | Status | Details |
|---------|--------|---------|
| Prometheus metrics middleware | Done | Request count, duration, error counters for all 17 services |
| Grafana dashboards | Done | In-cluster at `/grafana/` via nginx ingress, pinned to v11.4.0 |
| Prometheus server | Done | In-cluster at `/prometheus/` via nginx ingress |
| Standard metrics | Done | `{service}_requests_total`, `{service}_request_duration_seconds`, `{service}_errors_total` |

## In-App Notification Center

Real-time in-app notifications for pipeline lifecycle events with bell icon, unread badge, and mark-read functionality.

### Notification Center Features

| Feature | Status | Details |
|---------|--------|---------|
| In-app notifications | Done | Auto-created from Kafka lifecycle events (completed/failed/cancelled) |
| Notification list API | Done | GET /v1/notifications — paginated, unread-only filter |
| Unread count API | Done | GET /v1/notifications/unread-count — for badge display |
| Mark read | Done | PUT /v1/notifications/:id/read — single notification |
| Mark all read | Done | PUT /v1/notifications/read-all — bulk mark |
| Database migration | Done | notifications table with tenant-scoped index |
| Bell icon in topbar | Done | Unread count badge, dropdown with notification list |
| Click-to-navigate | Done | Click notification to mark read and navigate to job |
| Auto-polling | Done | Unread count refreshes every 30 seconds |
| NGINX Ingress | Done | /v1/notifications routes alongside /v1/webhooks |
| E2E tests | Done | 8 tests: health, no-auth, empty list, after pipeline, mark read, mark all read |

## Text-to-Speech

Speech synthesis service with dual providers (OpenAI TTS, local Piper) and direct REST API.

| Service | Port | Status | Details |
|---------|------|--------|---------|
| TTS | 8095 | Done | REST API + Kafka consumer, PostgreSQL, dual providers |

### TTS Features

| Feature | Status | Details |
|---------|--------|---------|
| OpenAI TTS provider | Done | tts-1/tts-1-hd models, 6 voices: alloy, echo, fable, onyx, nova, shimmer |
| Piper provider | Done | Local Piper HTTP API, offline synthesis, default voice en_US-lessac-medium |
| Stub provider | Done | Generates silent WAV for testing, duration = text length × 50ms |
| Synthesize endpoint | Done | POST /v1/tts/synthesize — text, voice, language, format selection |
| Voice listing | Done | GET /v1/tts/voices — filter by provider, language, gender |
| Request history | Done | GET /v1/tts/requests — paginated list of user's TTS requests |
| Request detail | Done | GET /v1/tts/requests/:id — single request with audio URL |
| MinIO audio storage | Done | Synthesized audio uploaded via gRPC storage service |
| Presigned audio URLs | Done | Generated for completed requests |
| Kafka pipeline | Done | Consumes dispatch.tts, publishes tts.completed/tts.failed |
| Orchestrator integration | Done | StepTTS in pipeline, 5-min timeout, optional step |
| Output formats | Done | MP3, WAV, Opus, AAC, FLAC |
| Database migrations | Done | 2 tables: tts_requests, voices (7 seed voices) |
| K8s deployment | Done | Deployment, Service, HPA, PDB, Ingress |
| E2E tests | Done | 6 tests: health, auth, voices, synthesize, request list, request detail |
| TTS Playground UI | Done | Text input, voice/format/language selectors, audio player, request history |

---

## Kafka Topics

| Topic | Producer | Consumer(s) | Protobuf |
|-------|----------|-------------|----------|
| `ingestion.jobs.created` | Ingestion | Orchestrator | `JobCreatedEvent` |
| `dispatch.preprocessing` | Orchestrator | Preprocessing | `DispatchEvent` |
| `dispatch.stt` | Orchestrator | STT Engine | `DispatchEvent` |
| `dispatch.langdetect` | Orchestrator | Language Detection | `DispatchEvent` |
| `dispatch.diarization` | Orchestrator | Diarization | `DispatchEvent` |
| `dispatch.llm` | Orchestrator | LLM Enrichment | `DispatchEvent` |
| `dispatch.translation` | Orchestrator | Translation | `DispatchEvent` |
| `dispatch.notification` | Orchestrator | — (future) | `DispatchEvent` |
| `preprocessing.completed` | Preprocessing | Orchestrator | `PreprocessingCompletedEvent` |
| `preprocessing.failed` | Preprocessing | Orchestrator | `PreprocessingFailedEvent` |
| `stt.completed` | STT Engine | Orchestrator, Transcript | `STTCompletedEvent` |
| `stt.failed` | STT Engine | Orchestrator | `STTFailedEvent` |
| `langdetect.completed` | Language Detection | Orchestrator | `LangDetectCompletedEvent` |
| `langdetect.failed` | Language Detection | Orchestrator | `LangDetectFailedEvent` |
| `diarization.completed` | Diarization | Orchestrator | `DiarizationCompletedEvent` |
| `diarization.failed` | Diarization | Orchestrator | `DiarizationFailedEvent` |
| `translation.completed` | Translation | Orchestrator | `TranslationCompletedEvent` |
| `translation.failed` | Translation | Orchestrator | `TranslationFailedEvent` |
| `jobs.lifecycle` | Orchestrator | Billing, Notification, Ingestion, Analytics | `JobLifecycleEvent` |
| `dispatch.tts` | Orchestrator | TTS | `DispatchEvent` |
| `tts.completed` | TTS | Orchestrator | `TTSCompletedEvent` |
| `tts.failed` | TTS | Orchestrator | `TTSFailedEvent` |
| `llm.completed` | LLM Enrichment | Orchestrator | `LLMCompletedEvent` |
| `llm.failed` | LLM Enrichment | Orchestrator | `LLMFailedEvent` |
| `billing.alerts` | Billing | — (future) | `QuotaAlert` (JSON) |

## REST API Summary

| Method | Endpoint | Service | Description |
|--------|----------|---------|-------------|
| POST | `/v1/auth/register` | Auth | Register user + org |
| POST | `/v1/auth/login` | Auth | Login, get JWT tokens |
| POST | `/v1/auth/refresh` | Auth | Refresh access token |
| POST | `/v1/auth/logout` | Auth | Revoke all tokens |
| GET | `/v1/users/me` | Auth | Get profile |
| PUT | `/v1/users/me` | Auth | Update profile |
| POST | `/v1/api-keys` | Auth | Create API key |
| GET | `/v1/api-keys` | Auth | List API keys |
| DELETE | `/v1/api-keys/:key_id` | Auth | Revoke API key |
| POST | `/v1/members` | Auth | Invite member by email |
| GET | `/v1/members` | Auth | List org members |
| PUT | `/v1/members/:user_id/role` | Auth | Update member role |
| DELETE | `/v1/members/:user_id` | Auth | Remove member |
| POST | `/v1/audio/upload` | Ingestion | Upload audio file |
| GET | `/v1/jobs` | Ingestion | List jobs |
| GET | `/v1/jobs/:id` | Ingestion | Get job detail |
| DELETE | `/v1/jobs/:id` | Ingestion | Cancel job |
| GET | `/v1/pipelines` | Orchestrator | List pipelines |
| GET | `/v1/pipelines/:job_id` | Orchestrator | Get pipeline detail |
| DELETE | `/v1/pipelines/:job_id` | Orchestrator | Cancel pipeline |
| GET | `/v1/transcripts` | Transcript | List transcripts |
| GET | `/v1/transcripts/:id` | Transcript | Get transcript |
| GET | `/v1/transcripts/job/:job_id` | Transcript | Get by job ID |
| PUT | `/v1/transcripts/:id` | Transcript | Update transcript |
| GET | `/v1/transcripts/search` | Transcript | Full-text search with filters |
| GET | `/v1/transcripts/:id/export` | Transcript | Export (txt/srt/vtt/json) |
| POST | `/v1/webhooks` | Notification | Register webhook |
| GET | `/v1/webhooks` | Notification | List webhooks |
| DELETE | `/v1/webhooks/:id` | Notification | Delete webhook |
| GET | `/v1/webhooks/:id/deliveries` | Notification | Get delivery log |
| GET | `/v1/notifications` | Notification | List in-app notifications |
| GET | `/v1/notifications/unread-count` | Notification | Get unread notification count |
| PUT | `/v1/notifications/:id/read` | Notification | Mark notification as read |
| PUT | `/v1/notifications/read-all` | Notification | Mark all notifications as read |
| WS | `/v1/stream/stt?token=JWT` | Streaming STT | Real-time speech-to-text WebSocket |
| GET | `/v1/billing/usage` | Billing | Usage summary by period |
| GET | `/v1/billing/usage/daily` | Billing | Daily usage breakdown |
| GET | `/v1/billing/plan` | Billing | Current plan and limits |
| GET | `/v1/billing/quota` | Billing | Per-resource quota status |
| POST | `/internal/v1/billing/check-quota` | Billing | Internal quota check (no auth) |
| GET | `/v1/analytics/overview` | Analytics | Period summary with success rate |
| GET | `/v1/analytics/pipelines/daily` | Analytics | Daily pipeline stats breakdown |
| GET | `/v1/analytics/steps` | Analytics | Step performance metrics |
| GET | `/v1/analytics/errors` | Analytics | Top errors with counts |
| GET | `/v1/admin/health` | Admin | Aggregated service health (super_admin) |
| GET | `/v1/admin/tenants` | Admin | Tenant list with plan and usage (super_admin) |
| GET | `/v1/admin/flags` | Admin | List feature flags (super_admin) |
| POST | `/v1/admin/flags` | Admin | Create feature flag (super_admin) |
| PUT | `/v1/admin/flags/:id` | Admin | Update feature flag (super_admin) |
| DELETE | `/v1/admin/flags/:id` | Admin | Delete feature flag (super_admin) |
| GET | `/v1/admin/config` | Admin | List system configs (super_admin) |
| PUT | `/v1/admin/config/:key` | Admin | Update system config (super_admin) |
| GET | `/internal/v1/auth/tenants` | Auth | Internal tenant listing (no auth) |
| GET | `/internal/v1/billing/tenants/usage` | Billing | Internal tenant usage (no auth) |
| POST | `/v1/tts/synthesize` | TTS | Submit text for speech synthesis |
| GET | `/v1/tts/voices` | TTS | List available voices |
| GET | `/v1/tts/requests` | TTS | List user's TTS requests (paginated) |
| GET | `/v1/tts/requests/:id` | TTS | Get specific TTS request |
| GET | `/v1/enrichments/job/:job_id` | LLM Enrichment | Get enrichment results for a job |

## STT Providers

| Provider | Model | Deployment | Notes |
|----------|-------|------------|-------|
| faster-whisper | Systran/faster-whisper-base | Local (port 8000) | Default for MVP |
| faster-whisper | Systran/faster-whisper-small | Local (port 8000) | Higher accuracy |
| faster-whisper | Systran/faster-whisper-large-v3 | Local (port 8000) | Best accuracy |
| OpenAI | whisper-1 | Cloud API | Requires OPENAI_API_KEY |

## TTS Providers

| Provider | Model | Deployment | Notes |
|----------|-------|------------|-------|
| OpenAI | tts-1 | Cloud API | Fast synthesis, 6 voices |
| OpenAI | tts-1-hd | Cloud API | Higher quality synthesis |
| Piper | en_US-lessac-medium | Local HTTP API | Offline synthesis |
| Stub | stub | In-process | Silent WAV for testing |

## Infrastructure

### Docker Compose (local dev)

| Component | Port | Image |
|-----------|------|-------|
| PostgreSQL 16 | 5433 | postgres:16-alpine |
| Redis 7 | 6380 | redis:7-alpine |
| Kafka (KRaft) | 9094 | apache/kafka:latest |
| MinIO | 9000/9001 | minio/minio |
| faster-whisper | 8000 | (voiceagent-whisper) |

### Kind Cluster (Kubernetes)

| Component | Type | Image |
|-----------|------|-------|
| PostgreSQL 16 | StatefulSet | postgres:16-alpine |
| Redis 7 | Deployment | redis:7-alpine |
| Kafka (KRaft) | StatefulSet | apache/kafka:latest |
| MinIO | Deployment | minio/minio |
| faster-whisper | Deployment | fedirz/faster-whisper-server:latest-cpu |
| Prometheus | Deployment | prom/prometheus:latest |
| Grafana | Deployment | grafana/grafana:11.4.0 |

## Databases

| Database | Service | Key Tables |
|----------|---------|------------|
| unifiedvoice_auth | Auth | users, organizations, org_members, refresh_tokens, login_attempts, api_keys, auth_audit_log |
| unifiedvoice_ingestion | Ingestion | jobs |
| unifiedvoice_orchestrator | Orchestrator | job_pipelines, job_step_log |
| unifiedvoice_transcript | Transcript | transcripts |
| unifiedvoice_diarization | Diarization | diarization_results |
| unifiedvoice_translation | Translation | translations |
| unifiedvoice_notification | Notification | webhook_registrations, webhook_deliveries, notifications |
| unifiedvoice_billing | Billing | usage_events, usage_summaries, plans, tenant_subscriptions |
| unifiedvoice_streaming | Streaming STT | streaming_sessions |
| unifiedvoice_analytics | Analytics | pipeline_events, daily_pipeline_stats, daily_step_stats |
| unifiedvoice_admin | Admin | feature_flags, system_configs |
| unifiedvoice_tts | TTS | tts_requests, voices |
| unifiedvoice_enrichment | LLM Enrichment | enrichment_results |

## Frontend UI

Next.js 16 App Router with React 19, shadcn/ui, Tailwind CSS 4, Zustand 5, TanStack React Query v5.

| Page | Route | Status | Details |
|------|-------|--------|---------|
| Login | `/login` | Done | Email/password, JWT token storage |
| Register | `/register` | Done | User + org creation |
| Dashboard | `/dashboard` | Done | KPI stat cards, recent jobs table |
| Upload | `/upload` | Done | Drag-and-drop, pipeline/language/priority config |
| Jobs | `/jobs` | Done | Paginated job list, status filters, cancel |
| Job Detail | `/jobs/[id]` | Done | Pipeline step viewer, step-level progress |
| Transcripts | `/transcripts` | Done | Paginated transcript list |
| Transcript Detail | `/transcripts/[id]` | Done | Text editor, segment viewer, SRT/VTT/TXT/JSON export |
| Settings — Profile | `/settings/profile` | Done | User profile CRUD |
| Settings — Members | `/settings/members` | Done | Invite members, role management, remove with confirmation |
| Settings — Webhooks | `/settings/webhooks` | Done | Create/list/delete webhooks, delivery log viewer |
| Settings — Billing | `/settings/billing` | Done | Plan info, quota usage bars, usage summary |
| Settings — API Keys | `/settings/api-keys` | Done | Create/list/revoke keys, secret-reveal dialog with copy |
| Live Transcription | `/live` | Done | Mic capture, WebSocket streaming, real-time transcript display |
| Analytics | `/analytics` | Done | Overview cards, daily trend chart, step performance table, error summary |
| TTS Playground | `/tts` | Done | Text input, voice/format/language selectors, audio player, request history |
| Admin | `/admin` | Done | System health grid, feature flags, tenant overview, config editor (super_admin) |
| Settings — Advanced | `/settings/advanced` | Done | Pipeline defaults, provider preferences, enrichment toggles |

### Frontend Features

| Feature | Status | Details |
|---------|--------|---------|
| JWT auth with refresh | Done | Axios interceptor, automatic token rotation |
| API proxy rewrites | Done | Next.js rewrites to backend services (auth, ingestion, orchestrator, transcript, notification, billing, analytics, api-keys, members, tts) |
| Pipeline step viewer | Done | Visual step-by-step progress with labels for all enrichment steps |
| Webhook management UI | Done | CRUD + event selection (job.created, job.completed, job.failed, pipeline.completed) |
| Webhook delivery log | Done | Per-webhook delivery history with status, HTTP code, latency |
| Live mic transcription | Done | Browser MediaRecorder → WebSocket → real-time partial + final results |
| Billing settings UI | Done | Current plan card, quota usage progress bars, usage period summary |
| API key management UI | Done | Create form, key table with status badges, revoke, secret-reveal dialog |
| Member management UI | Done | Invite by email, inline role dropdown, remove with confirmation dialog |
| STT quota dashboard card | Done | 5th stat card on dashboard showing STT quota usage |
| Analytics dashboard UI | Done | Recharts bar chart, overview cards, step table, error list |
| Notification bell | Done | Bell icon in topbar with unread count badge, dropdown list, mark read/all read |
| Responsive sidebar | Done | Collapsible desktop sidebar + mobile sheet, 8 nav items |
