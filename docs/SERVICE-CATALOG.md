# UnifiedVoice Service Catalog

Complete reference for all microservices, infrastructure components, and deployment details in the UnifiedVoice platform.

**Last Updated:** 2026-07-12 | **Revision:** 1.0

---

## Table of Contents

1. [Quick Reference](#quick-reference)
2. [Service Categories](#service-categories)
   - [Streaming Services](#streaming-services)
   - [Batch Pipeline Services](#batch-pipeline-services)
   - [Core Services](#core-services)
   - [Infrastructure](#infrastructure)
   - [Frontend](#frontend)
3. [Service Details](#service-details)
4. [Batch Pipeline Flow](#batch-pipeline-flow)
5. [Configuration Guide](#configuration-guide)
6. [Deployment Checklist](#deployment-checklist)

---

## Quick Reference

| Service | Category | Port | Dependencies | Status |
|---------|----------|------|--------------|--------|
| **auth** | Core | 8081 | PostgreSQL, Redis, JWT Keys | Always On |
| **admin** | Core | 8094 | PostgreSQL | Always On |
| **transcript** | Core | 8086 | PostgreSQL, Redis, Kafka | Always On |
| **notification** | Core | 8090 | PostgreSQL, Kafka | Always On |
| **billing** | Core | 8092 | PostgreSQL, Kafka | Always On |
| **analytics** | Core | 8093 | PostgreSQL, Kafka | Always On |
| **storage-svc** | Core | 9050 (gRPC) | MinIO | Always On |
| **streaming-stt** | Streaming | 8091 | PostgreSQL, Whisper API | Always On |
| **tts** | Streaming | 8095 | PostgreSQL, Kafka, Storage, Piper/OpenAI | Always On |
| **agent-engine** | Streaming | 8097 | PostgreSQL, Redis, Kafka, RAGFlow, MySQL | Always On |
| **llm-gateway** | Streaming | 8098 | PostgreSQL, Redis | Always On |
| **voice-gateway** | Streaming | 5060-5090 (SIP) | FreeSWITCH, Kafka | Always On |
| **ingestion** | Batch | 8082 | PostgreSQL, Redis, Kafka, Storage | Conditional* |
| **orchestrator** | Batch | 8083 | PostgreSQL, Redis, Kafka | Conditional* |
| **preprocessing** | Batch | 8084 | Storage, Kafka | Conditional* |
| **stt-engine** | Batch | 8085 | Storage, Kafka, Whisper API | Conditional* |
| **langdetect** | Batch | 8087 | Whisper API, Storage, Kafka | Conditional* |
| **diarization** | Batch | 8088 | PostgreSQL, Kafka, Storage, Pyannote | Conditional* |
| **translation** | Batch | 8089 | Kafka | Conditional* |
| **llm-enrichment** | Batch | 8096 | PostgreSQL, Kafka, Storage, LLM | Conditional* |
| **indic-stt** | Infra (Indic) | 8200 | — | Optional** |
| **indic-tts** | Infra (Indic) | 8201 | — | Optional** |

*Batch services are disabled by default. Enable in feature flags (admin service).
**Indic model servers are disabled by default. Enable with `infra.indicSTT.enabled` / `infra.indicTTS.enabled` in Helm values or `docker compose --profile indic`.

---

## Service Categories

### Streaming Services

Always-on services handling real-time interactions.

---

## Streaming Services (Always On)

### streaming-stt

**Purpose:** Real-time speech-to-text transcription via WebSocket streams.

**Category:** Streaming

**Port:** 8091 (HTTP), 5002 (gRPC)

**Dependencies:**
- Whisper API (http://localhost:8000 or external)
- PostgreSQL (unifiedvoice_streaming)
- JWT validation keys

**Kafka Topics:** None

**Key API Endpoints:**
- `GET /health` — service health check
- WebSocket `/v1/transcribe` — real-time STT stream

**Configuration:** `services/streaming-stt/config.yaml`

```yaml
server:
  port: 8091
database:
  host: localhost
  port: 5433
  database: unifiedvoice_streaming
provider:
  type: whisper
  base_url: http://localhost:8000
  model: Systran/faster-whisper-base
max_concurrent_streams: 10
max_session_duration_seconds: 3600
```

**Environment Variables:**
- `STREAMING_STT_SERVER_PORT` — override HTTP port
- `STREAMING_STT_PROVIDER_BASE_URL` — Whisper API endpoint
- `STREAMING_STT_MAX_CONCURRENT_STREAMS` — concurrency limit

**Notes:**
- Stores session metadata in PostgreSQL for audit/analytics
- Supports gRPC interface for internal consumption
- Auto-detects language via Whisper model
- Enforces max session duration (default 1 hour)

---

### tts

**Purpose:** Text-to-speech synthesis via batch processing on Kafka dispatch queue.

**Category:** Streaming

**Port:** 8095

**Dependencies:**
- PostgreSQL (unifiedvoice_tts)
- Kafka (dispatch/completion/error topics)
- Storage service (gRPC)
- Piper TTS (http://localhost:5000) OR OpenAI API

**Kafka Topics:**
- Consumes: `dispatch.tts`
- Produces: `tts.completed`, `tts.failed`

**Key API Endpoints:**
- `GET /health` — service health check
- `POST /v1/jobs` — submit TTS job (internal)

**Configuration:** `services/tts/config.yaml`

```yaml
server:
  port: 8095
database:
  database: unifiedvoice_tts
kafka:
  brokers:
    - localhost:9094
  dispatch_topic: dispatch.tts
  completed_topic: tts.completed
piper:
  base_url: http://localhost:5000
  model: en_US-lessac-medium
provider:
  type: piper
```

**Environment Variables:**
- `TTS_PIPER_BASE_URL` — Piper server endpoint
- `TTS_PIPER_MODEL` — voice model selection
- `TTS_PROVIDER_TYPE` — `piper` or `openai`
- `TTS_OPENAI_API_KEY` — if using OpenAI provider

**Notes:**
- Consumed by orchestrator for batch synthesis jobs
- Stores output audio in MinIO via storage service
- Supports multiple Piper voice models
- Fallback to OpenAI TTS if configured

---

### agent-engine

**Purpose:** Visual voice agent builder and runtime execution engine.

**Category:** Streaming

**Port:** 8097

**Dependencies:**
- PostgreSQL (unifiedvoice_agent_engine)
- Redis (session state)
- Kafka (agent lifecycle events)
- RAGFlow (http://localhost:9380)
- MySQL (RAGFlow backend @ localhost:3306)
- LLM (Vertex AI Claude or equivalent)

**Kafka Topics:**
- Produces: `agent.sessions.lifecycle`

**Key API Endpoints:**
- `POST /v1/agents` — create agent definition
- `GET /v1/agents/:id` — retrieve agent
- `PUT /v1/agents/:id` — update agent
- `POST /v1/agents/:id/sessions` — start agent session
- `WebSocket /v1/sessions/:id` — real-time agent interaction

**Configuration:** `services/agent-engine/config.yaml`

```yaml
server:
  port: 8097
database:
  database: unifiedvoice_agent_engine
redis:
  addrs:
    - localhost:6380
session:
  max_concurrent: 50
  max_duration_s: 7200
  idle_timeout_s: 300
ragflow_base_url: "http://localhost:9380"
llm:
  provider: vertex-claude
  project_id: "YOUR_PROJECT_ID"
```

**Environment Variables:**
- `AGENT_ENGINE_SESSION_MAX_CONCURRENT` — concurrency limit
- `AGENT_ENGINE_RAGFLOW_BASE_URL` — RAGFlow API endpoint
- `AGENT_ENGINE_LLM_PROVIDER` — `vertex-claude` or `openai`
- `AGENT_ENGINE_LLM_PROJECT_ID` — Vertex AI project (if Vertex)

**Notes:**
- Manages agent state in Redis for fast session lookup
- Integrates with RAGFlow for document/knowledge base retrieval
- Provisioned automatically on user registration (if auth.agent_engine.url set)
- Supports multi-turn conversations with context preservation

---

### llm-gateway

**Purpose:** LLM API proxy with caching and rate limiting.

**Category:** Streaming

**Port:** 8098

**Dependencies:**
- PostgreSQL (unifiedvoice_agent_engine)
- Redis (caching)
- LLM provider (Vertex AI, OpenAI, etc.)

**Kafka Topics:** None

**Key API Endpoints:**
- `POST /v1/completions` — LLM inference request
- `POST /v1/embeddings` — text embedding (if provider supports)

**Configuration:** `services/llm-gateway/config.yaml`

```yaml
server:
  port: 8098
database:
  database: unifiedvoice_agent_engine
redis:
  addr: localhost:6380
jwt:
  public_key_path: ../../.keys/jwt-public.pem
encryption:
  key_path: ../../.keys/agent-encryption.key
```

**Environment Variables:**
- `LLM_GATEWAY_DATABASE_HOST` — PostgreSQL host
- `LLM_GATEWAY_REDIS_ADDR` — Redis endpoint

**Notes:**
- Caches inference results to reduce latency
- Enforces rate limits per tenant
- Integrates with agent-engine for context-aware responses
- Stateless design enables horizontal scaling

---

### voice-gateway

**Purpose:** SIP/VoIP gateway for inbound/outbound calls with AI agent routing.

**Category:** Streaming

**Port:** 5060-5090 (SIP), 5070 (RTP)

**Dependencies:**
- FreeSWITCH (telephony engine)
- Kafka (call events)
- Agent-Engine (for IVR/AI routing)
- LLM-Gateway (for voice commands)

**Kafka Topics:**
- Produces: `gateway.usage`, `gateway.call.events`

**Key API Endpoints:**
- `POST /api/v1/calls` — initiate outbound call
- `GET /api/v1/calls/:call_id` — call status
- `POST /api/v1/calls/:call_id/hang-up` — terminate call

**Configuration:** (FreeSWITCH conf.d structure, not traditional config.yaml)

**Notes:**
- Built on FreeSWITCH for enterprise-grade VoIP
- Handles SIP registration, call routing, media transcoding
- Integrates with agent-engine for IVR flows
- Reports usage metrics to billing service via Kafka
- Supports recording with automatic upload to storage

---

## Batch Pipeline Services (Disabled by Default)

Stateless workers processing jobs via Kafka event sourcing. Enable via feature flags in admin service.

---

### ingestion

**Purpose:** File upload, job creation, quota checking, and data retention.

**Category:** Batch

**Port:** 8082

**Dependencies:**
- PostgreSQL (unifiedvoice_ingestion)
- Redis (rate limiting)
- Kafka (job creation topic)
- Storage service (gRPC @ localhost:9050)
- Billing service (quota checks @ localhost:8092)

**Kafka Topics:**
- Produces: `ingestion.jobs.created`
- Consumes: `jobs.lifecycle` (for job status sync)

**Key API Endpoints:**
- `POST /v1/audio/upload` — upload audio file (multipart/form-data)
- `GET /v1/jobs` — list jobs (paginated)
- `GET /v1/jobs/:job_id` — get job details
- `DELETE /v1/jobs/:job_id` — cancel job

**Configuration:** `services/ingestion/config.yaml`

```yaml
server:
  port: 8082
database:
  database: unifiedvoice_ingestion
storage:
  grpc_addr: localhost:9050
kafka:
  brokers:
    - localhost:9094
  topic: ingestion.jobs.created
kafka_consumer:
  lifecycle_topic: jobs.lifecycle
  group_id: ingestion-lifecycle
bucket: audio-raw
retention:
  job_data_ttl_days: 90
  cleanup_interval: 24h
billing:
  url: http://localhost:8092
```

**Environment Variables:**
- `INGESTION_BUCKET` — MinIO bucket for raw audio
- `INGESTION_RETENTION_JOB_DATA_TTL_DAYS` — data retention policy (SOC 2)
- `INGESTION_BILLING_URL` — billing service endpoint

**Notes:**
- Enforces quota limits per tenant (via billing service)
- Stores job metadata in database, audio in MinIO
- Runs retention cleanup on configurable schedule (default 24h)
- Supports resumable uploads via chunks
- Lifecycle consumer syncs batch pipeline status back to jobs table

---

### orchestrator

**Purpose:** Stateless event router coordinating batch pipeline steps.

**Category:** Batch

**Port:** 8083

**Dependencies:**
- PostgreSQL (unifiedvoice_orchestrator)
- Redis (state coordination)
- Kafka (command/event routing)

**Kafka Topics:**
- Consumes: `ingestion.jobs.created`, `preprocessing.completed`, `preprocessing.failed`, `stt.completed`, `stt.failed`, `langdetect.completed`, `langdetect.failed`, `diarization.completed`, `diarization.failed`, `translation.completed`, `translation.failed`, `tts.completed`, `tts.failed`, `llm.completed`, `llm.failed`
- Produces: `dispatch.preprocessing`, `dispatch.stt`, `dispatch.langdetect`, `dispatch.diarization`, `dispatch.translation`, `dispatch.llm`, `jobs.lifecycle` (publish to billing/analytics/notification)

**Key API Endpoints:**
- `GET /health` — service health check
- `GET /v1/pipelines` — list active pipelines (internal)

**Configuration:** `services/orchestrator/config.yaml`

```yaml
server:
  port: 8083
database:
  database: unifiedvoice_orchestrator
redis:
  addrs:
    - localhost:6380
kafka:
  brokers:
    - localhost:9094
  job_created_topic: ingestion.jobs.created
  preprocess_done_topic: preprocessing.completed
  stt_completed_topic: stt.completed
  # ... (all other topic mappings)
```

**Environment Variables:**
- `ORCHESTRATOR_KAFKA_BROKERS` — Kafka bootstrap servers

**Notes:**
- **Stateless design:** Reads job state from database, not local memory
- Implements sequential pipeline: preprocess → STT → langdetect → optional(diarization) → optional(translation) → optional(LLM)
- Publishes `jobs.lifecycle` events on each step for billing/analytics tracking
- Idempotent event handlers (safe to replay)
- Redis used only for cross-service locks, not state

---

### preprocessing

**Purpose:** Audio normalization, resampling, and format conversion.

**Category:** Batch

**Port:** 8084

**Dependencies:**
- Storage service (gRPC @ localhost:9050)
- Kafka (dispatch/completion topics)
- FFmpeg (system binary)

**Kafka Topics:**
- Consumes: `dispatch.preprocessing`
- Produces: `preprocessing.completed`, `preprocessing.failed`

**Key API Endpoints:** None (Kafka consumer only)

**Configuration:** `services/preprocessing/config.yaml`

```yaml
server:
  port: 8084
storage:
  grpc_addr: localhost:9050
kafka:
  brokers:
    - localhost:9094
  dispatch_topic: dispatch.preprocessing
  completed_topic: preprocessing.completed
  group_id: preprocessing
```

**Environment Variables:**
- `PREPROCESSING_STORAGE_GRPC_ADDR` — storage service endpoint

**Notes:**
- Reads raw audio from MinIO (`audio-raw` bucket)
- Writes normalized audio to MinIO (`audio-processed` bucket)
- Normalizes to PCM 16kHz mono WAV (Whisper requirement)
- Stateless worker: can scale horizontally
- Timeout: 5 minutes per job

---

### stt-engine

**Purpose:** Batch speech-to-text transcription using Whisper.

**Category:** Batch

**Port:** 8085

**Dependencies:**
- Storage service (gRPC @ localhost:9050)
- Kafka (dispatch/completion topics)
- Whisper API (http://localhost:8000)

**Kafka Topics:**
- Consumes: `dispatch.stt`
- Produces: `stt.completed`, `stt.failed`

**Key API Endpoints:** None (Kafka consumer only)

**Configuration:** `services/stt-engine/config.yaml`

```yaml
server:
  port: 8085
storage:
  grpc_addr: localhost:9050
kafka:
  brokers:
    - localhost:9094
  dispatch_topic: dispatch.stt
  completed_topic: stt.completed
  group_id: stt-engine
openai:
  base_url: http://localhost:8000/v1
  model: Systran/faster-whisper-base
feature_flag:
  admin_url: http://localhost:8094
  flag_key: batch_stt_enabled
  poll_interval: 30s
```

**Environment Variables:**
- `STT_ENGINE_OPENAI_BASE_URL` — Whisper-compatible API endpoint
- `STT_ENGINE_OPENAI_API_KEY` — if using remote Whisper (ignored for local)

**Notes:**
- Uses OpenAI SDK with local Whisper endpoint (OpenAI-compatible API)
- Feature flag `batch_stt_enabled` in admin service controls processing
- Timeout: 30 minutes per job (handles long audio)
- Output: JSON transcript with word-level timings

---

### langdetect

**Purpose:** Detect audio language and validate against job requirements.

**Category:** Batch

**Port:** 8087

**Dependencies:**
- Storage service (gRPC @ localhost:9050)
- Kafka (dispatch/completion topics)
- Whisper API (http://localhost:8000, language detection feature)

**Kafka Topics:**
- Consumes: `dispatch.langdetect`
- Produces: `langdetect.completed`, `langdetect.failed`

**Key API Endpoints:** None (Kafka consumer only)

**Configuration:** `services/langdetect/config.yaml`

```yaml
server:
  port: 8087
storage:
  grpc_addr: localhost:9050
kafka:
  brokers:
    - localhost:9094
  dispatch_topic: dispatch.langdetect
  completed_topic: langdetect.completed
  group_id: langdetect
whisper:
  base_url: http://localhost:8000
```

**Environment Variables:**
- `LANGDETECT_WHISPER_BASE_URL` — Whisper API endpoint

**Notes:**
- Reads transcript from previous STT step
- Detects language code using Whisper's language detection
- Validates against job constraints (if specified)
- Output: language code (e.g., `en`, `es`, `fr`)
- Lightweight, minimal computational cost

---

### diarization

**Purpose:** Speaker diarization (identify who spoke when).

**Category:** Batch

**Port:** 8088

**Dependencies:**
- PostgreSQL (unifiedvoice_diarization)
- Storage service (gRPC @ localhost:9050)
- Kafka (dispatch/completion topics)
- Pyannote worker (http://localhost:8089)

**Kafka Topics:**
- Consumes: `dispatch.diarization`
- Produces: `diarization.completed`, `diarization.failed`

**Key API Endpoints:** None (Kafka consumer only)

**Configuration:** `services/diarization/config.yaml`

```yaml
server:
  port: 8088
database:
  database: unifiedvoice_diarization
kafka:
  brokers:
    - localhost:9094
  dispatch_topic: dispatch.diarization
  completed_topic: diarization.completed
  group_id: diarization
storage:
  grpc_addr: localhost:9050
provider:
  type: pyannote
  base_url: http://localhost:8089
feature_flag:
  admin_url: http://localhost:8094
  flag_key: batch_diarization_enabled
  poll_interval: 30s
```

**Environment Variables:**
- `DIARIZATION_PROVIDER_BASE_URL` — Pyannote worker endpoint

**Notes:**
- Requires audio file (from preprocessing step)
- Feature flag `batch_diarization_enabled` controls processing
- Supports speaker count constraint (expected_speakers param from ingestion)
- Output: speaker segments with confidence scores
- Timeout: 15 minutes per job
- High CPU/memory usage (not recommended for <2GB RAM)

---

### translation

**Purpose:** Transcript translation to target languages.

**Category:** Batch

**Port:** 8089

**Dependencies:**
- Kafka (dispatch/completion topics)
- Translation provider (Google Translate API or stub)

**Kafka Topics:**
- Consumes: `dispatch.translation`
- Produces: `translation.completed`, `translation.failed`

**Key API Endpoints:** None (Kafka consumer only)

**Configuration:** `services/translation/config.yaml`

```yaml
server:
  port: 8089
kafka:
  brokers:
    - localhost:9094
  dispatch_topic: dispatch.translation
  completed_topic: translation.completed
  group_id: translation
provider:
  type: stub
```

**Environment Variables:**
- `TRANSLATION_PROVIDER_TYPE` — `stub` (default), `google`, or `azure`
- `TRANSLATION_PROVIDER_API_KEY` — provider credentials

**Notes:**
- Currently stub implementation (no-op)
- Designed for future integration with translation APIs
- Stateless worker, can scale horizontally
- Timeout: 2 minutes per job

---

### llm-enrichment

**Purpose:** LLM-based transcript analysis and summarization.

**Category:** Batch

**Port:** 8096

**Dependencies:**
- PostgreSQL (unifiedvoice_enrichment)
- Kafka (dispatch/completion topics)
- Storage service (gRPC @ localhost:9050)
- LLM provider (Vertex AI Claude or OpenAI)

**Kafka Topics:**
- Consumes: `dispatch.llm`
- Produces: `llm.completed`, `llm.failed`

**Key API Endpoints:** None (Kafka consumer only)

**Configuration:** `services/llm-enrichment/config.yaml`

```yaml
server:
  port: 8096
database:
  database: unifiedvoice_enrichment
kafka:
  brokers:
    - localhost:9094
  dispatch_topic: dispatch.llm
  completed_topic: llm.completed
  group_id: llm-enrichment
transcript:
  base_url: http://localhost:8086
provider:
  type: stub
vertex:
  project_id: "YOUR_PROJECT_ID"
  location: us-central1
  model: gemini-2.0-flash
openai:
  api_key: "${OPENAI_API_KEY}"
  model: gpt-4o-mini
```

**Environment Variables:**
- `LLM_ENRICHMENT_PROVIDER_TYPE` — `stub`, `vertex`, or `openai`
- `LLM_ENRICHMENT_VERTEX_PROJECT_ID` — GCP project (if Vertex)
- `LLM_ENRICHMENT_OPENAI_API_KEY` — OpenAI credentials

**Notes:**
- Currently stub (no-op)
- Designed for summary generation, key topic extraction, sentiment analysis
- Calls transcript service to retrieve full transcript
- Timeout: 10 minutes per job
- Cost-sensitive (LLM API calls charged per token)

---

## Core Services (Always On)

Essential services for authentication, storage, webhooks, and billing.

---

### auth

**Purpose:** JWT authentication, RBAC, API key management, MFA.

**Category:** Core

**Port:** 8081

**Dependencies:**
- PostgreSQL (unifiedvoice_auth)
- Redis (session caching, brute-force prevention)
- RSA key pair (.keys/jwt-private.pem, .keys/jwt-public.pem)
- Kafka (optional, for audit logging)

**Kafka Topics:**
- Produces: `audit.events` (if configured)

**Key API Endpoints:**
- `POST /v1/auth/register` — user registration
- `POST /v1/auth/login` — login with email/password
- `POST /v1/auth/refresh` — refresh access token
- `POST /v1/auth/logout` — logout
- `GET /v1/users/me` — get current user profile
- `PUT /v1/users/me` — update profile
- `POST /v1/api-keys` — create API key
- `GET /v1/api-keys` — list API keys
- `DELETE /v1/api-keys/:key_id` — revoke API key
- `POST /v1/mfa/setup`, `/verify`, `/disable` — multi-factor authentication

**Configuration:** `services/auth/config.yaml`

```yaml
server:
  port: 8081
  mode: debug
database:
  host: localhost
  port: 5433
  database: unifiedvoice_auth
redis:
  addrs:
    - localhost:6380
jwt:
  private_key_path: .keys/jwt-private.pem
  public_key_path: .keys/jwt-public.pem
  issuer: unifiedvoice
  audience: unifiedvoice-api
agent_engine:
  url: "http://localhost:8097"
```

**Environment Variables:**
- `AUTH_SERVER_PORT` — override port
- `AUTH_DATABASE_HOST`, `AUTH_DATABASE_PASSWORD` — database credentials
- `AUTH_JWT_ISSUER`, `AUTH_JWT_AUDIENCE` — token claims
- `AUTH_AGENT_ENGINE_URL` — for auto-provisioning RAGFlow on registration

**Notes:**
- RS256 JWT tokens (asymmetric) for security
- Login rate limiting: 10 attempts/minute per IP
- Register rate limiting: 5 attempts/minute per IP
- API keys stored as bcrypt hashes, never plain-text
- Optional auto-provisioning of RAGFlow workspace on registration

---

### admin

**Purpose:** Admin dashboard, service health monitoring, feature flag management.

**Category:** Core

**Port:** 8094

**Dependencies:**
- PostgreSQL (unifiedvoice_admin)
- Service endpoints (for health checks)

**Kafka Topics:** None

**Key API Endpoints:**
- `GET /v1/features` — list feature flags
- `PUT /v1/features/:flag_key` — update feature flag state
- `GET /v1/services` — service health status
- `GET /v1/metrics` — system metrics (if Prometheus enabled)

**Configuration:** `services/admin/config.yaml`

```yaml
server:
  port: 8094
database:
  host: localhost
  port: 5433
  database: unifiedvoice_admin
auth:
  jwt_public_key_path: .keys/jwt-public.pem
auth_service_url: http://localhost:8081
services:
  - name: auth
    url: http://localhost:8081
  - name: ingestion
    url: http://localhost:8082
  # ... (full list of all services)
```

**Environment Variables:**
- `ADMIN_SERVER_PORT` — override port
- `ADMIN_DATABASE_HOST` — database host

**Notes:**
- Feature flags control batch service processing (STT, diarization, etc.)
- Services are polled for health status (default 30s interval)
- Protected by same JWT validator as other services
- Admin role required for all write operations

---

### transcript

**Purpose:** Transcript storage, retrieval, search, and export.

**Category:** Core

**Port:** 8086

**Dependencies:**
- PostgreSQL (unifiedvoice_transcript)
- Redis (caching)
- Kafka (consume STT/diarization completion events)

**Kafka Topics:**
- Consumes: `stt.completed`, `diarization.completed`

**Key API Endpoints:**
- `GET /v1/transcripts` — list transcripts (paginated)
- `GET /v1/transcripts/search` — full-text search
- `GET /v1/transcripts/:id` — get transcript details
- `GET /v1/transcripts/job/:job_id` — get transcript by job ID
- `PUT /v1/transcripts/:id` — update transcript metadata
- `GET /v1/transcripts/:id/export` — export as JSON/SRT/VTT

**Configuration:** `services/transcript/config.yaml`

```yaml
server:
  port: 8086
database:
  host: localhost
  port: 5433
  database: unifiedvoice_transcript
redis:
  addrs:
    - localhost:6380
kafka:
  brokers:
    - localhost:9094
  completed_topic: stt.completed
  diarization_completed_topic: diarization.completed
  group_id: transcript
```

**Environment Variables:**
- `TRANSCRIPT_SERVER_PORT` — override port
- `TRANSCRIPT_DATABASE_HOST` — database host

**Notes:**
- Stores complete transcript with word-level timing metadata
- Merges diarization data (if available) to tag speakers
- Full-text search via PostgreSQL TSEARCH
- Caches frequently accessed transcripts in Redis
- Supports export to multiple formats (JSON, SRT, VTT)

---

### notification

**Purpose:** Webhook delivery for job completion and agent events.

**Category:** Core

**Port:** 8090

**Dependencies:**
- PostgreSQL (unifiedvoice_notification)
- Kafka (consume job and agent lifecycle events)

**Kafka Topics:**
- Consumes: `jobs.lifecycle`, `agent.sessions.lifecycle`

**Key API Endpoints:**
- `POST /v1/webhooks` — register webhook
- `GET /v1/webhooks` — list webhooks
- `PUT /v1/webhooks/:id` — update webhook
- `DELETE /v1/webhooks/:id` — delete webhook

**Configuration:** `services/notification/config.yaml`

```yaml
server:
  port: 8090
database:
  host: localhost
  port: 5433
  database: unifiedvoice_notification
kafka:
  brokers:
    - localhost:9094
  lifecycle_topic: jobs.lifecycle
  group_id: notification
agent_kafka:
  agent_lifecycle_topic: agent.sessions.lifecycle
  group_id: notification-agent
```

**Environment Variables:**
- `NOTIFICATION_SERVER_PORT` — override port

**Notes:**
- Retries failed webhooks (exponential backoff, max 5 retries)
- Signature: HMAC-SHA256 of request body
- Timeout per webhook: 10 seconds
- Filters events by webhook type (job, agent)
- Dead-letter queue for permanently failed webhooks

---

### billing

**Purpose:** Usage tracking, quota enforcement, and billing alerts.

**Category:** Core

**Port:** 8092

**Dependencies:**
- PostgreSQL (unifiedvoice_billing)
- Kafka (consume usage events)

**Kafka Topics:**
- Consumes: `jobs.lifecycle`, `tts.completed`, `agent.sessions.lifecycle`, `gateway.usage`
- Produces: `billing.alerts`

**Key API Endpoints:**
- `GET /v1/usage` — current usage metrics
- `GET /v1/quotas` — tenant quotas
- `PUT /v1/quotas/:tenant_id` — update quotas (admin only)

**Configuration:** `services/billing/config.yaml`

```yaml
server:
  port: 8092
database:
  host: localhost
  port: 5433
  database: unifiedvoice_billing
kafka_consumer:
  brokers:
    - localhost:9094
  lifecycle_topic: jobs.lifecycle
  agent_lifecycle_topic: agent.sessions.lifecycle
  group_id: billing-lifecycle
kafka_producer:
  brokers:
    - localhost:9094
  topic: billing.alerts
```

**Environment Variables:**
- `BILLING_SERVER_PORT` — override port

**Notes:**
- Tracks usage per tenant: STT minutes, TTS characters, agent sessions
- Quotas configurable per plan (default: unlimited)
- Alerts on quota exhaustion (published to `billing.alerts` Kafka topic)
- Used by ingestion service for quota validation
- Integrates with admin service for quota management

---

### analytics

**Purpose:** Usage analytics, reporting, and trend analysis.

**Category:** Core

**Port:** 8093

**Dependencies:**
- PostgreSQL (unifiedvoice_analytics)
- Kafka (consume usage events)

**Kafka Topics:**
- Consumes: `jobs.lifecycle`, `tts.completed`

**Key API Endpoints:**
- `GET /v1/analytics` — usage trends (time-series)
- `GET /v1/analytics/summary` — daily/monthly summary

**Configuration:** `services/analytics/config.yaml`

```yaml
server:
  port: 8093
database:
  host: localhost
  port: 5433
  database: unifiedvoice_analytics
kafka_consumer:
  brokers:
    - localhost:9094
  lifecycle_topic: jobs.lifecycle
  group_id: analytics-lifecycle
```

**Environment Variables:**
- `ANALYTICS_SERVER_PORT` — override port

**Notes:**
- Aggregates usage metrics for dashboards
- Time-series data stored in PostgreSQL (TimescaleDB extension supported)
- Used for internal reporting and customer usage insights
- Separate from billing (non-critical, can tolerate lag)

---

### storage-svc

**Purpose:** MinIO object storage abstraction layer (gRPC).

**Category:** Core

**Port:** 9050 (gRPC, internal only)

**Dependencies:**
- MinIO (http://localhost:9000)

**Kafka Topics:** None

**Key API Endpoints:** (gRPC only, not HTTP)
- `GetObject(bucket, key)` — retrieve object
- `PutObject(bucket, key, data)` — store object
- `DeleteObject(bucket, key)` — delete object

**Configuration:** `services/storage-svc/config.yaml`

```yaml
server:
  grpc_port: 9050
minio:
  endpoint: localhost:9000
  access_key: minioadmin
  secret_key: minioadmin
  use_ssl: false
buckets:
  - audio-raw
  - audio-processed
  - transcripts
```

**Environment Variables:**
- `STORAGE_SVC_GRPC_PORT` — gRPC port
- `STORAGE_SVC_MINIO_ENDPOINT` — MinIO address
- `STORAGE_SVC_MINIO_ACCESS_KEY` — credentials

**Notes:**
- Only internal service (not exposed to users)
- Abstraction allows switching storage backend without client code changes
- Auto-creates configured buckets on startup
- Supports multipart upload for large files

---

## Infrastructure

Supporting components required for operation.

---

### PostgreSQL

**Purpose:** Relational database backend for all services.

**Port:** 5433 (mapped from 5432)

**Image:** `postgres:16-alpine`

**Initialization:** `scripts/init-databases.sql` (creates per-service databases)

**Databases:**
- `unifiedvoice_auth` — users, tokens, API keys
- `unifiedvoice_ingestion` — job metadata
- `unifiedvoice_orchestrator` — pipeline state
- `unifiedvoice_streaming` — streaming session logs
- `unifiedvoice_transcript` — transcripts with metadata
- `unifiedvoice_admin` — feature flags, service config
- `unifiedvoice_notification` — webhooks
- `unifiedvoice_billing` — usage metrics, quotas
- `unifiedvoice_analytics` — usage trends
- `unifiedvoice_diarization` — speaker segments
- `unifiedvoice_translation` — translation cache
- `unifiedvoice_enrichment` — LLM results
- `unifiedvoice_tts` — synthesis jobs
- `unifiedvoice_agent_engine` — agent definitions, session logs

**Credentials:** `unifiedvoice` / `dev_password`

**Volume:** `postgres_data:/var/lib/postgresql/data`

**Health Check:** `pg_isready -U unifiedvoice`

**Notes:**
- ACID compliance for all services
- One database per service (no cross-service queries)
- Migrations via golang-migrate in `migrations/<service>/`
- Timezone: UTC (all timestamps TIMESTAMPTZ)
- ULID primary keys, JSONB for complex types

---

### Redis

**Purpose:** Caching, session store, rate limiting.

**Port:** 6380 (mapped from 6379)

**Image:** `redis:7-alpine`

**Volume:** `redis_data:/data`

**Health Check:** `redis-cli ping`

**Usage per Service:**
- Auth: session tokens, brute-force rate limits
- Ingestion: request rate limiting
- Orchestrator: cross-service locks
- Transcript: transcript caching
- Agent-Engine: session state
- LLM-Gateway: prompt/response caching

**Notes:**
- No persistence required (data loss acceptable)
- Suitable for distributed lock coordination
- TTL-based expiration for all keys
- Single instance for dev (cluster mode not required)

---

### Kafka

**Purpose:** Event bus for asynchronous batch pipeline communication.

**Port:** 9094 (external), 9093 (controller)

**Image:** `apache/kafka:3.9.0`

**Profile:** `batch` (optional, enable with `docker compose --profile batch up`)

**Topics:**
- `ingestion.jobs.created` — job submission
- `dispatch.preprocessing`, `dispatch.stt`, `dispatch.langdetect`, `dispatch.diarization`, `dispatch.translation`, `dispatch.llm` — orchestrator → workers
- `preprocessing.completed`, `stt.completed`, `langdetect.completed`, `diarization.completed`, `translation.completed`, `tts.completed`, `llm.completed` — worker → orchestrator
- `preprocessing.failed`, `stt.failed`, `langdetect.failed`, `diarization.failed`, `translation.failed`, `tts.failed`, `llm.failed` — error handling
- `jobs.lifecycle` — aggregated events to billing/analytics/notification
- `agent.sessions.lifecycle` — agent session events
- `gateway.usage` — voice gateway metrics
- `audit.events` — optional auth audit log
- `billing.alerts` — quota exhaustion notifications

**Cluster ID:** `UnifiedVoiceDevCluster001`

**Notes:**
- KRaft mode (no Zookeeper)
- Replication factor: 1 (dev only)
- Partition assignment: auto
- Retention: default 7 days (override per topic)

---

### MinIO

**Purpose:** S3-compatible object storage for audio files and transcripts.

**Port:** 9000 (API), 9001 (console)

**Image:** `minio/minio:latest`

**Credentials:** `minioadmin` / `minioadmin`

**Buckets:**
- `audio-raw` — raw uploaded audio
- `audio-processed` — normalized audio (preprocessing output)
- `transcripts` — transcript exports

**Console:** http://localhost:9001

**Volume:** `minio_data:/data`

**Notes:**
- S3-compatible API (used via storage-svc gRPC wrapper)
- Sufficient for development/testing
- Production requires S3 or equivalent

---

### Whisper (STT)

**Purpose:** Speech-to-text inference server (OpenAI-compatible API).

**Port:** 8000

**Implementation:** faster-whisper + OpenAI-compatible wrapper

**Model:** `Systran/faster-whisper-base` (default, ~142MB)

**Docker Compose Entry:**
```yaml
whisper:
  image: ghcr.io/unifiedvoice/faster-whisper:base
  ports:
    - "8000:8000"
  volumes:
    - whisper_models:/root/.cache/huggingface/hub
  environment:
    TRANSFORMERS_CACHE: /root/.cache/huggingface/hub
```

**GPU Support:** See `deployments/k8s/overlays/gpu/whisper-gpu-patch.yaml` for NVIDIA GPU acceleration

**Endpoints:**
- `POST /v1/audio/transcriptions` — OpenAI-compatible
- `GET /v1/models` — available models

**Notes:**
- Faster than official Whisper (10-20x speedup)
- Supports multiple models (tiny, base, small, medium, large)
- Stateless, can scale horizontally
- Typical latency: 2-5s for real-time (base model on CPU)

---

### Piper (TTS)

**Purpose:** Text-to-speech synthesis server.

**Port:** 5000

**Implementation:** Piper TTS + FastAPI wrapper

**Models:** Multiple voices (default: `en_US-lessac-medium`)

**Docker Compose Entry:**
```yaml
piper:
  image: ghcr.io/unifiedvoice/piper:latest
  ports:
    - "5000:5000"
  volumes:
    - piper_models:/root/.local/share/piper_phonemizer
```

**Endpoints:**
- `POST /synthesize` — synthesize audio from text

**Notes:**
- Fast, high-quality TTS (~0.5s per 100 chars on CPU)
- Multiple voice models available
- Outputs WAV format
- Can be replaced with OpenAI TTS (configured in tts service)

---

### Diarization Worker (Pyannote)

**Purpose:** Speaker diarization inference server.

**Port:** 8089

**Implementation:** Pyannote-audio (speaker separation model)

**Docker Compose Entry:**
```yaml
diarization:
  image: ghcr.io/unifiedvoice/pyannote-worker:latest
  ports:
    - "8089:8089"
  volumes:
    - pyannote_models:/root/.cache/huggingface/hub
  environment:
    TRANSFORMERS_CACHE: /root/.cache/huggingface/hub
```

**Endpoints:**
- `POST /diarize` — speaker diarization
- `GET /health` — health check

**Notes:**
- High CPU/memory usage (not suitable for limited resources)
- GPU recommended for production
- Output: speaker segments with confidence
- Supports speaker count constraint

---

### RAGFlow

**Purpose:** Document retrieval and RAG pipeline for agent knowledge bases.

**Port:** 9380 (API), 3306 (MySQL), 9200 (Elasticsearch)

**Components:**
- RAGFlow backend (FastAPI)
- MySQL (knowledge base storage)
- Elasticsearch (document indexing)

**Docker Compose Entries:**
```yaml
elasticsearch:
  image: elasticsearch:8.14.3
  ports:
    - "9200:9200"
  environment:
    discovery.type: single-node
    xpack.security.enabled: false

mysql:
  image: mysql:8.0
  ports:
    - "3306:3306"
  environment:
    MYSQL_ROOT_PASSWORD: ragflow_root
    MYSQL_DATABASE: rag_flow

ragflow:
  image: ghcr.io/unifiedvoice/ragflow:latest
  ports:
    - "9380:9380"
  depends_on:
    - mysql
    - elasticsearch
```

**Notes:**
- Integrated with agent-engine for context retrieval
- Supports multiple document formats (PDF, TXT, images)
- Full-text search via Elasticsearch

---

### Embedding Model (TEI)

**Purpose:** Text embedding for semantic search and RAG.

**Port:** 8080

**Image:** `ghcr.io/huggingface/text-embeddings-inference:latest`

**Model:** `BAAI/bge-base-en-v1.5` (default)

**Docker Compose Entry:**
```yaml
tei-embedding:
  image: ghcr.io/huggingface/text-embeddings-inference:cpu-latest
  ports:
    - "8080:80"
  environment:
    MODEL_ID: BAAI/bge-base-en-v1.5
  volumes:
    - tei_models:/data
```

**Notes:**
- Used by RAGFlow for document embedding
- CPU or GPU acceleration supported
- Stateless, horizontally scalable

---

### Reranker Model (TEI)

**Purpose:** Rerank search results for better relevance.

**Port:** 8081

**Image:** `ghcr.io/huggingface/text-embeddings-inference:latest`

**Model:** `BAAI/bge-reranker-base` (default, optional)

**Notes:**
- Optional component (improves RAG quality)
- Only used if configured in agent-engine

---

### Indic STT (AI4Bharat Conformer)

**Purpose:** Self-hosted Indian language speech-to-text using AI4Bharat's indic-conformer-600m-multilingual model (600M parameters, 22 languages).

**Port:** 8200

**Directory:** `infra/indic-stt/`

**Image:** Built from `infra/indic-stt/Dockerfile` (CPU) or `Dockerfile.gpu` (NVIDIA GPU)

**API Endpoints:**
| Endpoint | Method | Description |
|----------|--------|-------------|
| `/transcribe` | POST | Multipart: WAV file + language → JSON transcription |
| `/health` | GET | Status, device (cuda/mps/cpu), runtime (onnx/pytorch) |
| `/metrics` | GET | Prometheus metrics |

**Supported Languages:** hi, bn, ta, te, kn, ml, mr, gu, pa, or, as, ur, ne, si, sa, sd, ks, doi, mni, kok, mai, bo

**Environment Variables:**
| Variable | Default | Description |
|----------|---------|-------------|
| `DEVICE` | `auto` | `auto` / `cuda` / `cpu` / `mps` |
| `USE_ONNX` | `true` | Use ONNX Runtime (faster), falls back to PyTorch |
| `PORT` | `8200` | Server listen port |

**Prometheus Metrics:** `indic_stt_requests_total`, `indic_stt_request_duration_seconds`, `indic_stt_inference_duration_seconds`, `indic_stt_audio_duration_seconds`, `indic_stt_realtime_factor`, `indic_stt_model_load_seconds`, `indic_stt_active_requests`

**Notes:**
- Optional — disabled by default (`infra.indicSTT.enabled: false`)
- When enabled, becomes the default STT provider for `streaming-stt` and `stt-engine` (batch)
- Auto-detects hardware: CUDA → MPS → CPU
- ONNX Runtime used by default for faster inference, PyTorch fallback
- GPU variant adds `nvidia.com/gpu: 1` resource request
- Resource defaults: requests 2Gi/1CPU, limits 6Gi/4CPU

---

### Indic TTS (AI4Bharat FastPitch + HiFi-GAN)

**Purpose:** Self-hosted Indian language text-to-speech using AI4Bharat's FastPitch acoustic model and HiFi-GAN vocoder.

**Port:** 8201

**Directory:** `infra/indic-tts/`

**Image:** Built from `infra/indic-tts/Dockerfile` (CPU) or `Dockerfile.gpu` (NVIDIA GPU)

**API Endpoints:**
| Endpoint | Method | Description |
|----------|--------|-------------|
| `/synthesize` | POST | JSON: text + language + speaker → WAV audio |
| `/voices` | GET | Available voices per language |
| `/health` | GET | Status, device, runtime |
| `/metrics` | GET | Prometheus metrics |

**Supported Languages:** hi, bn, ta, te, kn, ml, mr, gu, pa

**Environment Variables:**
| Variable | Default | Description |
|----------|---------|-------------|
| `DEVICE` | `auto` | `auto` / `cuda` / `cpu` / `mps` |
| `USE_ONNX` | `true` | Use ONNX Runtime for FastPitch + HiFi-GAN |
| `LANGUAGES` | `hi` | Comma-separated languages to load at startup |
| `PORT` | `8201` | Server listen port |

**Prometheus Metrics:** `indic_tts_requests_total`, `indic_tts_request_duration_seconds`, `indic_tts_inference_duration_seconds`, `indic_tts_characters_total`, `indic_tts_audio_duration_seconds`, `indic_tts_model_load_seconds`, `indic_tts_active_requests`

**Notes:**
- Optional — disabled by default (`infra.indicTTS.enabled: false`)
- When enabled, becomes the default TTS provider for the `tts` service
- Downloads language checkpoints at build time from AI4Bharat GitHub releases
- Resource defaults: requests 1Gi/500m, limits 4Gi/2CPU

---

### Observability Stack (Optional)

**Purpose:** Centralized logging, tracing, and metrics.

**Components:**
- OpenTelemetry Collector
- Prometheus (metrics)
- Grafana (dashboards)
- Loki (log aggregation)

**Notes:**
- Not required for basic operation
- Enabled by `obs.enabled: true` in service configs
- OTEL exporter configured per service

---

## Frontend

### web

**Purpose:** Next.js admin dashboard and user portal.

**Port:** 3000

**Directory:** `web/`

**Build:** `npm run build`

**Dev:** `npm run dev`

**Key Routes:**
- `/(auth)/login` — user login page
- `/(portal)/dashboard` — main dashboard
- `/(portal)/transcripts` — transcript management
- `/(portal)/jobs` — batch job status
- `/(portal)/agents` — agent builder
- `/(portal)/webhooks` — webhook management
- `/(portal)/analytics` — usage analytics

**Technologies:**
- Next.js 16 (React 19)
- Zustand + TanStack Query 5 (state management)
- Tailwind CSS 4 + shadcn/ui (styling)
- Axios (API client with JWT interceptor)

**Authentication:** JWT tokens from auth service (stored in secure httpOnly cookies)

**Notes:**
- Protected routes require authentication
- Requires running backend services (auth, transcript, etc.) on localhost
- CORS configured in backend services

---

## Batch Pipeline Flow

### Event-Driven Architecture

```
User Upload
    ↓
    └─→ POST /v1/audio/upload (ingestion)
        ↓
        ├─→ Store to MinIO (audio-raw bucket)
        ├─→ Create job metadata
        └─→ Publish ingestion.jobs.created
            ↓
            Orchestrator Consumes ingestion.jobs.created
            ↓
            ├─→ Step 1: Dispatch preprocessing job
            │   └─→ preprocessing.completed | preprocessing.failed
            │       ↓
            ├─→ Step 2: Dispatch STT job
            │   └─→ stt.completed | stt.failed
            │       ├─→ Store in transcript service
            │       └─→ Auto-publish to transcripts
            │           ↓
            ├─→ Step 3: Dispatch langdetect job
            │   └─→ langdetect.completed | langdetect.failed
            │
            ├─→ Step 4: [Optional] Dispatch diarization
            │   └─→ diarization.completed | diarization.failed
            │       └─→ Merge with transcript
            │
            ├─→ Step 5: [Optional] Dispatch translation
            │   └─→ translation.completed | translation.failed
            │
            └─→ Step 6: [Optional] Dispatch LLM enrichment
                └─→ llm.completed | llm.failed
                    ↓
                    Publish jobs.lifecycle
                    ├─→ notification → webhooks
                    ├─→ billing → usage tracking
                    └─→ analytics → trends
```

### Pipeline State Diagram

```
┌─────────────────┐
│   Job Created   │
│  (ingestion)    │
└────────┬────────┘
         │
         ↓
┌─────────────────┐      ┌──────────────┐
│  Preprocessing  │──X→  │ Failed → Dead│
│   (normalizing) │      │   Letter Q   │
└────────┬────────┘      └──────────────┘
         │
         ↓
┌─────────────────┐
│   STT Engine    │──X→  [same error path]
│  (transcribing) │
└────────┬────────┘
         │
         ↓
┌─────────────────┐
│  Lang Detect    │
│  (auto-detect)  │
└────────┬────────┘
         │
    ┌────┴─────────┐
    │              │
    ↓              ↓
Optional         Optional
Diarization      Translation
(speakers)       (multi-lang)
    │              │
    └────┬─────────┘
         │
         ↓
    Optional
    LLM Enrichment
    (summarize/analyze)
         │
         ↓
    jobs.lifecycle published
    (completion event)
         │
    ┌────┼────┐
    │    │    │
    ↓    ↓    ↓
   webhook  billing  analytics
```

### Idempotency & Replay Safety

- All Kafka handlers process idempotently (safe to replay)
- Job state stored in database, not local memory
- Orchestrator reads database state on each event
- Deduplication via Kafka consumer group offsets

---

## Configuration Guide

### Environment Variables

All services use the pattern: `<SERVICE_NAME>_<FIELD>` (uppercase, underscores).

**Examples:**
```bash
# Auth service
AUTH_SERVER_PORT=9000
AUTH_DATABASE_HOST=pg.example.com
AUTH_JWT_ISSUER=my-issuer

# Ingestion service
INGESTION_BUCKET=my-audio-bucket
INGESTION_RETENTION_JOB_DATA_TTL_DAYS=30

# TTS service
TTS_PIPER_BASE_URL=http://piper-server:5000
TTS_PIPER_MODEL=en_US-amy-medium
```

### Config File Override

Set path via `<SERVICE_NAME>_CONFIG_PATH`:
```bash
AUTH_CONFIG_PATH=/etc/unifiedvoice/auth-prod.yaml
```

### Feature Flags

Managed via admin service at `GET /v1/features`:

- `batch_stt_enabled` — enable STT engine processing (default: true)
- `batch_diarization_enabled` — enable diarization (default: true)

**Clients:**
- STT-Engine, Diarization poll admin service every 30s
- Feature flag changes apply within 30s

### Networking

**Dev (docker-compose):** Services on `localhost:<port>`

**Kubernetes:** Service DNS `<service-name>.<namespace>.svc.cluster.local`

**Example:**
```yaml
# In Kubernetes
- name: ORCHESTRATOR_KAFKA_BROKERS
  value: "kafka.default.svc.cluster.local:9092"
```

---

## Deployment Checklist

### Pre-Deployment

- [ ] Generate JWT keys: `make setup`
- [ ] Verify all service config.yaml present in `services/<name>/`
- [ ] Test database migrations: `make migrate`
- [ ] Verify Kafka topic creation: `make kafka-create-topics`
- [ ] Check MinIO bucket initialization: `make s3-init`

### Docker Compose Deployment

```bash
# Start core services
make dev

# Start batch pipeline (optional)
docker compose --profile batch up -d

# Verify all services
make dev-status
```

### Kubernetes Deployment

```bash
# Create Kind cluster
make kind-up

# Build and deploy
make kind-deploy

# Verify
make kind-status
kubectl logs -f deployment/auth -n unifiedvoice
```

### Verification

- [ ] Auth service: `curl -X POST http://localhost:8081/v1/auth/register`
- [ ] Ingestion: `curl -F "file=@test.wav" http://localhost:8082/v1/audio/upload` (with JWT)
- [ ] Streaming STT: WebSocket connection to `ws://localhost:8091/v1/transcribe`
- [ ] Admin dashboard: http://localhost:3000
- [ ] Health checks: `curl http://localhost:<port>/health`

### Scaling

**Stateless services (scale horizontally):**
- preprocessing, stt-engine, langdetect, translation, llm-enrichment
- Increase replicas, load balancer distributes Kafka consumer group

**Stateful services (single instance or with care):**
- auth, ingestion, orchestrator, transcript, admin, billing, analytics
- Use database for coordination

**Real-time services (scale with care):**
- streaming-stt, tts, agent-engine
- Redis session affinity may be required

---

## Troubleshooting

### Common Issues

**"Connection refused" to database:**
- Verify PostgreSQL running: `docker ps | grep postgres`
- Check credentials in config.yaml
- Ensure migrations applied: `make migrate`

**Kafka consumer lag:**
- Check topic partitions: `kafka-topics.sh --describe --topic <topic>`
- Monitor consumer group: `kafka-consumer-groups.sh --describe --group <group>`
- Scale workers if lag > 10s

**Memory issues with diarization:**
- Diarization requires 2-4GB RAM
- Reduce concurrent jobs or add GPU
- Monitor memory: `docker stats diarization`

**Stale feature flags:**
- Check admin service is running: `curl http://localhost:8094/v1/features`
- Force refresh in client (30s default poll)

**Missing transcripts:**
- Verify STT engine logs: `docker logs stt-engine`
- Check transcript service database: `psql unifiedvoice_transcript`
- Verify Kafka topic consumption: `docker logs orchestrator`

---

## API Standards

### Request Format

All endpoints require:
- `Authorization: Bearer <jwt_token>` (or API key)
- `Content-Type: application/json` (except file uploads)

### Response Format

```json
{
  "ok": true,
  "data": {...},
  "error": null
}
```

### Error Format

```json
{
  "ok": false,
  "data": null,
  "error": {
    "code": "NOT_FOUND",
    "message": "Resource not found"
  }
}
```

### Status Codes

- 200 OK
- 201 Created
- 204 No Content
- 400 Bad Request (validation)
- 401 Unauthorized (auth required)
- 403 Forbidden (insufficient permissions)
- 404 Not Found
- 429 Too Many Requests (rate limited)
- 500 Internal Server Error

---

## References

- CLAUDE.md — Project guidelines and architecture
- `deployments/k8s/` — Kubernetes manifests
- `docker-compose.yaml` — Development environment
- `migrations/` — Database migration scripts
- `proto/` — Protocol buffer service definitions
