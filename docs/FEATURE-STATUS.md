# UnifiedVoice — Feature Status

> Last updated: 2026-06-27 | API version: 1.3.0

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
| Auth service | Done | Register, login, refresh, logout, profile CRUD |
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
| Orchestrator STT events | Done | Consumes stt.completed/stt.failed to advance pipeline |

### Sprint 5 — Integration & Deployment

| Feature | Status | Details |
|---------|--------|---------|
| End-to-end integration tests | Done | 25 tests: auth flow, pipeline E2E, transcript CRUD, exports |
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

---

## Kafka Topics

| Topic | Producer | Consumer(s) | Protobuf |
|-------|----------|-------------|----------|
| `ingestion.jobs.created` | Ingestion | Orchestrator | `JobCreatedEvent` |
| `dispatch.preprocessing` | Orchestrator | Preprocessing | `DispatchEvent` |
| `dispatch.stt` | Orchestrator | STT Engine | `DispatchEvent` |
| `dispatch.langdetect` | Orchestrator | Language Detection | `DispatchEvent` |
| `dispatch.diarization` | Orchestrator | Diarization | `DispatchEvent` |
| `dispatch.llm` | Orchestrator | — (future) | `DispatchEvent` |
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

## REST API Summary

| Method | Endpoint | Service | Description |
|--------|----------|---------|-------------|
| POST | `/v1/auth/register` | Auth | Register user + org |
| POST | `/v1/auth/login` | Auth | Login, get JWT tokens |
| POST | `/v1/auth/refresh` | Auth | Refresh access token |
| POST | `/v1/auth/logout` | Auth | Revoke all tokens |
| GET | `/v1/users/me` | Auth | Get profile |
| PUT | `/v1/users/me` | Auth | Update profile |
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
| GET | `/v1/transcripts/:id/export` | Transcript | Export (txt/srt/vtt/json) |
| POST | `/v1/webhooks` | Notification | Register webhook |
| GET | `/v1/webhooks` | Notification | List webhooks |
| DELETE | `/v1/webhooks/:id` | Notification | Delete webhook |
| GET | `/v1/webhooks/:id/deliveries` | Notification | Get delivery log |
| WS | `/v1/stream/stt?token=JWT` | Streaming STT | Real-time speech-to-text WebSocket |

## STT Providers

| Provider | Model | Deployment | Notes |
|----------|-------|------------|-------|
| faster-whisper | Systran/faster-whisper-base | Local (port 8000) | Default for MVP |
| faster-whisper | Systran/faster-whisper-small | Local (port 8000) | Higher accuracy |
| faster-whisper | Systran/faster-whisper-large-v3 | Local (port 8000) | Best accuracy |
| OpenAI | whisper-1 | Cloud API | Requires OPENAI_API_KEY |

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

## Databases

| Database | Service | Key Tables |
|----------|---------|------------|
| unifiedvoice_auth | Auth | users, organizations, org_members, refresh_tokens |
| unifiedvoice_ingestion | Ingestion | jobs |
| unifiedvoice_orchestrator | Orchestrator | pipelines |
| unifiedvoice_transcript | Transcript | transcripts |
| unifiedvoice_diarization | Diarization | diarization_results |
| unifiedvoice_translation | Translation | translations |
| unifiedvoice_notification | Notification | webhook_registrations, webhook_deliveries |
| unifiedvoice_streaming | Streaming STT | streaming_sessions |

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
| Settings — Webhooks | `/settings/webhooks` | Done | Create/list/delete webhooks, delivery log viewer |
| Live Transcription | `/live` | Done | Mic capture, WebSocket streaming, real-time transcript display |

### Frontend Features

| Feature | Status | Details |
|---------|--------|---------|
| JWT auth with refresh | Done | Axios interceptor, automatic token rotation |
| API proxy rewrites | Done | Next.js rewrites to backend services (auth, ingestion, orchestrator, transcript, notification) |
| Pipeline step viewer | Done | Visual step-by-step progress with labels for all enrichment steps |
| Webhook management UI | Done | CRUD + event selection (job.created, job.completed, job.failed, pipeline.completed) |
| Webhook delivery log | Done | Per-webhook delivery history with status, HTTP code, latency |
| Live mic transcription | Done | Browser MediaRecorder → WebSocket → real-time partial + final results |
| Responsive sidebar | Done | Collapsible desktop sidebar + mobile sheet, 6 nav items |
