# UnifiedVoice — Technical Architecture Document

## 1. Executive Summary

UnifiedVoice is an enterprise-grade, event-driven voice AI platform. It processes speech at scale through batch pipelines and real-time streaming, with integrated AI enrichment, speaker diarization, and intelligent conversational agents powered by a graph-based execution engine.

**Platform at a glance:**
- 19 Go microservices + Next.js 16 frontend
- Event-driven pipeline via Apache Kafka (KRaft, no ZooKeeper)
- Database-per-service (14 PostgreSQL databases)
- Graph-based voice agent engine with RAG, tool calling, and SIP telephony
- Kubernetes-native deployment (Kind for dev, production-ready manifests)
- Multi-tenant architecture with JWT RS256 auth, RBAC, and AES-256 credential encryption

---

## 2. High-Level Architecture

```
                                    ┌─────────────────────────────────────────────┐
                                    │              CLIENTS                        │
                                    │  Browser (Next.js)  │  API Keys  │  SIP     │
                                    └──────────┬──────────┴─────┬──────┴────┬─────┘
                                               │                │           │
                                    ┌──────────▼────────────────▼───────────▼─────┐
                                    │           GATEWAY / INGRESS LAYER           │
                                    │  Envoy Gateway  │  Nginx  │  FreeSWITCH    │
                                    └──────────┬──────┴─────────┴────────┬────────┘
                                               │                        │
                  ┌────────────────────────────▼────────────────────┐   │
                  │              APPLICATION SERVICES               │   │
                  │                                                 │   │
                  │  ┌──────┐ ┌───────────┐ ┌──────────────┐       │   │
                  │  │ Auth │ │ Ingestion │ │ Orchestrator │       │   │
                  │  │ 8081 │ │   8082    │ │    8083      │       │   │
                  │  └──────┘ └─────┬─────┘ └──────┬───────┘       │   │
                  │                 │               │               │   │
                  │         ┌───────▼───────────────▼────────┐      │   │
                  │         │      KAFKA EVENT BUS           │      │   │
                  │         │  (Protobuf serialization)      │      │   │
                  │         └───┬───┬───┬───┬───┬───┬───┬────┘      │   │
                  │             │   │   │   │   │   │   │           │   │
                  │  ┌──────┐ ┌▼─┐┌▼─┐┌▼─┐┌▼──┐┌▼─┐┌▼──┐┌▼────┐  │   │
                  │  │Prepro│ │ST││La││Di││Tra││TT││LLM││Trans│  │   │
                  │  │cess  │ │T ││ng││ar││nsl││S ││Enr││crip│  │   │
                  │  │ 8084 │ │85││87││88││ 89││95││ 96││t 86│  │   │
                  │  └──────┘ └──┘└──┘└──┘└───┘└──┘└───┘└────┘  │   │
                  │                                              │   │
                  │  ┌────────────┐  ┌───────────┐  ┌─────────┐ │   │
                  │  │Notification│  │ Analytics  │  │ Billing │ │   │
                  │  │    8090    │  │   8093     │  │  8092   │ │   │
                  │  └────────────┘  └───────────┘  └─────────┘ │   │
                  │                                              │   │
                  │  ┌───────────┐  ┌──────────────┐            │   │
                  │  │   Admin   │  │Streaming STT │            │   │
                  │  │   8094    │  │    8091 (WS)  │            │   │
                  │  └───────────┘  └──────────────┘            │   │
                  └─────────────────────────────────────────────┘   │
                                                                    │
                  ┌─────────────────────────────────────────────────▼──┐
                  │            VOICE AGENT SUBSYSTEM                   │
                  │                                                    │
                  │  ┌───────────────┐      ┌───────────────────┐     │
                  │  │ Agent Engine  │◄────►│  Voice Gateway    │     │
                  │  │  8097 (HTTP,  │      │  8080 (HTTP)      │     │
                  │  │   WS, gRPC)  │      │  5060 (SIP/ESL)   │     │
                  │  └───────┬───────┘      └───────────────────┘     │
                  │          │                                         │
                  │  ┌───────▼───────────────────────────────────┐    │
                  │  │         AI/ML INFERENCE LAYER             │    │
                  │  │                                           │    │
                  │  │  ┌─────────┐ ┌─────────┐ ┌────────────┐ │    │
                  │  │  │ Whisper │ │  Piper  │ │ LLM (Cloud)│ │    │
                  │  │  │STT:8000│ │TTS:5000 │ │Claude/GPT  │ │    │
                  │  │  └─────────┘ └─────────┘ └────────────┘ │    │
                  │  │                                           │    │
                  │  │  ┌──────────┐ ┌───────────┐ ┌─────────┐ │    │
                  │  │  │ RAGFlow  │ │TEI Embedd.│ │TEI Rerank│ │    │
                  │  │  │   9380   │ │   8080    │ │   8080   │ │    │
                  │  │  └──────────┘ └───────────┘ └─────────┘ │    │
                  │  └───────────────────────────────────────────┘    │
                  └──────────────────────────────────────────────────┘

                  ┌──────────────────────────────────────────────────┐
                  │              DATA LAYER                          │
                  │                                                  │
                  │  ┌──────────┐ ┌───────┐ ┌───────┐ ┌──────────┐ │
                  │  │PostgreSQL│ │ Redis │ │ Kafka │ │  MinIO   │ │
                  │  │  5432    │ │ 6379  │ │ 9092  │ │9000/9001 │ │
                  │  │(14 DBs) │ │       │ │(KRaft)│ │  (S3)    │ │
                  │  └──────────┘ └───────┘ └───────┘ └──────────┘ │
                  │                                                  │
                  │  ┌──────────┐ ┌───────────────┐                 │
                  │  │  MySQL   │ │ Elasticsearch │                 │
                  │  │  3306    │ │     9200      │                 │
                  │  │(RAGFlow) │ │   (RAGFlow)   │                 │
                  │  └──────────┘ └───────────────┘                 │
                  └──────────────────────────────────────────────────┘

                  ┌──────────────────────────────────────────────────┐
                  │            OBSERVABILITY                         │
                  │  OpenTelemetry Collector → Prometheus → Grafana  │
                  │  Structured Logging (Zap) │ Distributed Tracing │
                  └──────────────────────────────────────────────────┘
```

---

## 3. Service Inventory

### 3.1 All 19 Services

| # | Service | Port | Protocol | Database | Kafka Role | Purpose |
|---|---------|------|----------|----------|------------|---------|
| 1 | auth | 8081 | HTTP | unifiedvoice_auth | Produce: audit.events | JWT auth, RBAC, API keys, user management |
| 2 | ingestion | 8082 | HTTP | unifiedvoice_ingestion | Produce: ingestion.jobs.created | Audio upload, job creation, quota checks |
| 3 | orchestrator | 8083 | HTTP | unifiedvoice_orchestrator | Consume all, Produce dispatch.*, jobs.lifecycle | Central pipeline event router |
| 4 | preprocessing | 8084 | HTTP | — | dispatch.preprocessing ↔ preprocessing.* | Audio normalization, chunking (FFmpeg) |
| 5 | stt-engine | 8085 | HTTP | — | dispatch.stt ↔ stt.* | Batch speech-to-text (Whisper) |
| 6 | transcript | 8086 | HTTP | unifiedvoice_transcript | Consume: stt.completed, diarization.completed | Transcript storage and retrieval |
| 7 | langdetect | 8087 | HTTP | unifiedvoice_langdetect | dispatch.langdetect ↔ langdetect.* | Language identification |
| 8 | diarization | 8088 | HTTP | unifiedvoice_diarization | dispatch.diarization ↔ diarization.* | Speaker segmentation (pyannote) |
| 9 | translation | 8089 | HTTP | unifiedvoice_translation | dispatch.translation ↔ translation.* | Multi-language translation |
| 10 | notification | 8090 | HTTP | unifiedvoice_notification | Consume: jobs.lifecycle, agent.sessions.lifecycle | Webhook delivery with retry |
| 11 | streaming-stt | 8091 | HTTP+WS | unifiedvoice_streaming | — | Real-time streaming STT via WebSocket |
| 12 | billing | 8092 | HTTP | unifiedvoice_billing | Consume: jobs.lifecycle | Usage tracking, quotas, subscriptions |
| 13 | analytics | 8093 | HTTP | unifiedvoice_analytics | Consume: jobs.lifecycle, agent.sessions.lifecycle | Event aggregation, dashboards |
| 14 | admin | 8094 | HTTP | unifiedvoice_admin | — | Feature flags, system config |
| 15 | tts | 8095 | HTTP | unifiedvoice_tts | dispatch.tts ↔ tts.* | Text-to-speech (OpenAI, Piper) |
| 16 | llm-enrichment | 8096 | HTTP | unifiedvoice_enrichment | dispatch.llm ↔ llm.* | Summary, entities, sentiment, action items |
| 17 | agent-engine | 8097 | HTTP+WS | unifiedvoice_agent_engine | Produce: agent.sessions.lifecycle | Voice agent graph engine, RAG, campaigns |
| 18 | storage-svc | 9050 | gRPC | — | — | MinIO file operations (upload, download, presign) |
| 19 | voice-gateway | 8080+5060 | HTTP+SIP | unifiedvoice_voice_gateway | — | SIP B2BUA, FreeSWITCH ESL, VAD, audio routing |

**Optional Indic Model Servers** (not counted in the 19 Go services — these are Python FastAPI inference servers):

| Service | Port | Model | Languages | Enabled By |
|---------|------|-------|-----------|-----------|
| indic-stt | 8200 | AI4Bharat indic-conformer-600m-multilingual | 22 Indian languages | `infra.indicSTT.enabled` |
| indic-tts | 8201 | AI4Bharat FastPitch + HiFi-GAN | hi, bn, ta, te, kn, ml, mr, gu, pa | `infra.indicTTS.enabled` |

When enabled, these become the default providers for streaming-stt, stt-engine, and tts services. Both support ONNX Runtime acceleration and GPU (CUDA) with auto-detection.

### 3.2 Internal Service Structure

Every Go service follows this layout:
```
services/<name>/
  cmd/server/main.go           # Config → DB → Redis → Kafka → Gin routes → graceful shutdown
  internal/
    domain/models.go           # Structs, enums (json/db tags)
    handler/http_handler.go    # Gin routes, middleware, request binding
    service/<name>_service.go  # Business logic, injected dependencies
    repository/postgres_*.go   # pgxpool queries, JSONB marshal
    consumer/consumer.go       # Kafka consumer (event-driven services)
  config.yaml                  # Local dev config
  Dockerfile                   # Multi-stage: golang:1.23-alpine → distroless (<50MB)
  go.mod                       # Module: github.com/unifiedvoice/services/<name>
```

---

## 4. Event-Driven Pipeline (Batch STT)

### 4.1 Pipeline Flow

```
User uploads audio
       │
       ▼
  [Ingestion] ──── ingestion.jobs.created ────► [Orchestrator]
                                                      │
                                          dispatch.preprocessing
                                                      │
                                                      ▼
                                              [Preprocessing]
                                                      │
                                          preprocessing.completed
                                                      │
                                                      ▼
                                              [Orchestrator]
                                                      │
                                              dispatch.stt
                                                      │
                                                      ▼
                                              [STT Engine]
                                                      │
                                              stt.completed ──────► [Transcript]
                                                      │
                                                      ▼
                                              [Orchestrator]
                                                      │
                              ┌────────────────┬──────┴──────┬────────────────┐
                    dispatch.langdetect   dispatch.diarization  dispatch.translation
                              │                    │                    │
                              ▼                    ▼                    ▼
                        [Langdetect]        [Diarization]        [Translation]
                              │                    │                    │
                    langdetect.completed   diarization.completed  translation.completed
                              └────────────────┬───┴────────────────────┘
                                               ▼
                                         [Orchestrator]
                                               │
                                         dispatch.llm (optional)
                                               │
                                               ▼
                                        [LLM Enrichment]
                                               │
                                        llm.completed
                                               │
                                               ▼
                                         [Orchestrator]
                                               │
                                        jobs.lifecycle (completed)
                                               │
                              ┌────────────────┼────────────────┐
                              ▼                ▼                ▼
                         [Billing]       [Analytics]     [Notification]
                                                         (webhooks)
```

### 4.2 Kafka Topic Naming

| Category | Pattern | Example |
|----------|---------|---------|
| Commands | dispatch.<service> | dispatch.preprocessing, dispatch.stt |
| Success | <service>.completed | stt.completed, diarization.completed |
| Failure | <service>.failed | preprocessing.failed, tts.failed |
| Lifecycle | jobs.lifecycle | Job status updates to billing/analytics/notification |
| Agent events | agent.sessions.lifecycle | Session start/end/metrics |
| Audit | audit.events | Auth actions (login, signup, etc.) |

### 4.3 Serialization

All Kafka messages use **Protocol Buffers** (binary). Proto files at `proto/`:
- `proto/ingestion/v1/ingestion.proto` — JobCreatedEvent, PipelineConfig
- `proto/orchestrator/v1/orchestrator.proto` — JobLifecycleEvent, DispatchEvent
- `proto/stt/v1/stt.proto` — TranscriptSegment (word-level timestamps), STTCompletedEvent
- `proto/tts/v1/tts.proto` — TTSCompletedEvent (audio_url, duration, characters)
- `proto/diarization/v1/diarization.proto` — SpeakerSegment, OverlapSegment
- `proto/langdetect/v1/langdetect.proto` — DetectedLanguage (code, confidence)
- `proto/translation/v1/translation.proto` — TranslatedOutput with per-language segments
- `proto/enrichment/v1/enrichment.proto` — Summary, entities, action items, sentiment
- `proto/agent/v1/agent.proto` — AgentSessionLifecycleEvent, AgentSessionTurnEvent

---

## 5. Voice Agent Subsystem

### 5.1 Agent Engine — Graph Execution

The agent-engine is the most complex service (~400 lines main.go, 1199-line graph engine, 2300+ lines domain models). It compiles visual agent graphs into executable conversation flows.

**Graph Node Types (14):**

| Node Type | Purpose |
|-----------|---------|
| VoiceTrigger | Entry point — incoming microphone audio |
| STT | Speech-to-text config (Whisper provider, language, model) |
| LLM | Language model brain (system prompt, temperature, model, max tokens) |
| TTS | Text-to-speech output (voice, speed, provider) |
| Tool | MCP-protocol tool invocation |
| Database | SQL query execution against connected databases |
| RAG | Knowledge base retrieval (RAGFlow dataset + reranking) |
| Template | Text template rendering with variables |
| Conditional | If/else branching based on LLM output or variables |
| Variable | State assignment within conversation |
| Wait | Timed delay nodes |
| Text | Static text output |
| SIPGateway | Inbound call configuration |
| OutboundDial | Outbound calling setup |

**Turn Execution Flow:**
```
1. Audio chunk → STT provider (streaming Whisper)
   ├── Partial transcript → UI update
   └── Final transcript → proceed

2. Pre-processing (parallel):
   ├── RAG nodes → RAGFlow retrieve → TEI rerank → top-K chunks
   ├── Database queries → SQL execution → result injection
   └── Template rendering → variable substitution

3. LLM invocation:
   ├── System prompt + conversation history + tool definitions + RAG context
   ├── If tool selected → invoke tool → feed result back → re-invoke LLM
   └── Final text response

4. TTS synthesis → audio stream to caller

5. Record turn metrics (STT/LLM/TTS latency, tokens, interruptions)
```

**LLM Providers (pluggable):**
- Google Vertex AI (Claude via Anthropic partnership)
- Anthropic API (direct)
- OpenAI (GPT-4o)

**STT Providers:** Whisper (local faster-whisper or OpenAI API), AI4Bharat Indic Conformer (optional, 22 Indian languages)
**TTS Providers:** Piper (local, open-source), OpenAI, or AI4Bharat Indic TTS (optional, 9 Indian languages)

### 5.2 RAG Pipeline

```
User question
      │
      ▼
[RAGFlow API] ── retrieve chunks (no rerank_id) ──► raw chunks
      │
      ▼
[TEI Reranker] ── direct HTTP call (bypasses RAGFlow) ──► scored chunks
      │                    (text truncated to 1500 chars)
      ▼
Top-K chunks injected into LLM context
```

- **Embedding model:** BAAI/bge-small-en-v1.5 (384 dims, 512 tokens) — builtin
- **Reranker model:** BAAI/bge-reranker-v2-m3 (ONNX, FP32)
- **Rerank latency:** ~1.1s (was 40-80s through RAGFlow)
- **Storage:** MySQL (RAGFlow metadata) + Elasticsearch (document index)

### 5.3 Voice Gateway (B2BUA)

```
Caller (SIP phone)
       │
       ▼
  [FreeSWITCH]
       │ ESL (Event Socket Layer)
       ▼
  [Voice Gateway]
       │
       ├── PCM frames (20ms, 16kHz, 16-bit mono)
       │
       ├── VAD (Voice Activity Detection)
       │   ├── RMS threshold: 85
       │   ├── Silence timeout: 600ms
       │   └── Max buffer: 8s
       │
       ├──► [Whisper STT] ── text ──► [Agent Engine WS]
       │                                      │
       │                                      ▼
       │                               [LLM] → [TTS]
       │                                      │
       └──◄ PCM audio playback ◄──────────────┘
```

### 5.4 Campaign System

Batch outbound calling with graph-based automation:
- Campaign defines: agent graph, contact list, schedule, variables
- CampaignRun tracks: records processed, success/fail counts, duration
- CampaignRecord: per-contact execution with outcome tracking
- Supports both HTTP-triggered and SIP-triggered campaigns

---

## 6. Database Architecture

### 6.1 Database-per-Service

| Service | Database | Key Tables |
|---------|----------|-----------|
| auth | unifiedvoice_auth | users, organizations, org_members, refresh_tokens, login_attempts, api_keys, auth_audit_log |
| ingestion | unifiedvoice_ingestion | jobs, job_events |
| orchestrator | unifiedvoice_orchestrator | pipelines, pipeline_steps, step_status |
| transcript | unifiedvoice_transcript | transcripts, segments |
| streaming | unifiedvoice_streaming | stt_sessions, stt_session_messages |
| notification | unifiedvoice_notification | webhooks, webhook_deliveries, notifications |
| billing | unifiedvoice_billing | plans, subscriptions, usage_records, quota_alerts |
| analytics | unifiedvoice_analytics | events, pipeline_stats, step_stats |
| admin | unifiedvoice_admin | feature_flags, system_config |
| tts | unifiedvoice_tts | tts_requests, voices |
| agent_engine | unifiedvoice_agent_engine | agents, agent_versions, agent_sessions, agent_session_turns, agent_credentials, sip_routes, database_knowledge, flow_templates, ivr_templates, campaign_templates |
| voice_gateway | unifiedvoice_voice_gateway | call_logs, recordings |
| diarization | unifiedvoice_diarization | diarization_results |
| translation | unifiedvoice_translation | translation_results |

### 6.2 Schema Conventions

- **Primary keys:** ULID format, `VARCHAR(26)`
- **Timestamps:** `TIMESTAMPTZ` with auto-update triggers
- **Tenant isolation:** `tenant_id VARCHAR(64)` on all tenant-scoped tables with indexes
- **Complex data:** JSONB columns (graph definitions, settings, metadata)
- **Credentials:** BYTEA for AES-256-GCM encrypted data
- **Migrations:** golang-migrate format (`NNN_description.up.sql` / `.down.sql`)

### 6.3 Agent Engine Schema (most complex)

```sql
agents              -- agent_id, tenant_id, name, status, deployed_version, endpoint_slug, settings (JSONB)
agent_versions      -- version_id, agent_id, graph_data (JSONB), node_count, edge_count, is_valid
agent_sessions      -- session_id, agent_id, tenant_id, status, turn_count, duration, tokens, tts_chars
agent_session_turns -- turn_id, session_id, turn_number, user_text, agent_text, stt/llm/tts latency
agent_credentials   -- credential_id, tenant_id, credential_type, encrypted_data (BYTEA), provider
sip_routes          -- route_id, tenant_id, phone_number → agent_id mapping
database_knowledge  -- SQL query definitions for graph database nodes
flow_templates      -- pre-built conversation flow definitions
campaign_templates  -- batch calling template definitions
```

---

## 7. Shared Packages (`pkg/`)

| Package | Key Exports | Used By |
|---------|-------------|---------|
| `pkg/config` | `MustLoad[T](envPrefix, yamlPath)` | All services |
| `pkg/database` | `NewPool()` → pgxpool, `Migrate()` | All services with DB |
| `pkg/auth` | `GinMiddleware()`, `FromGinContext()`, `TokenValidator` | All HTTP services |
| `pkg/errors` | `AppError`, `NotFound()`, `Wrap()`, `FromDBError()` | All services |
| `pkg/httputil` | `OK()`, `Created()`, `Error()`, `RateLimitMiddleware()` | All HTTP services |
| `pkg/kafka` | `Producer`, `Consumer` (protobuf serialization) | Pipeline services |
| `pkg/cache` | Redis wrapper (`Get`, `Set`, `Delete`) | auth, orchestrator, streaming, agent-engine |
| `pkg/observability` | Zap logger + OpenTelemetry tracing | All services |
| `pkg/health` | `PostgresChecker`, `RedisChecker`, `KafkaChecker` | All services |
| `pkg/grpcutil` | `DialService()`, recovery/logging interceptors | storage-svc clients |

---

## 8. Frontend Architecture

### 8.1 Tech Stack
- **Framework:** Next.js 16 (App Router, standalone output)
- **State:** Zustand (client stores) + TanStack Query 5 (server state)
- **UI:** shadcn/ui + Base UI components, Tailwind CSS 4
- **Charts:** Recharts
- **Icons:** Lucide
- **HTTP:** Axios with JWT interceptor + auto-refresh

### 8.2 Route Structure
```
src/app/
  (auth)/           # Unauthenticated
    login/
    register/
  (portal)/         # AuthGuard + Sidebar + Topbar
    dashboard/      # Overview stats, recent jobs
    agents/         # Agent builder (React Flow canvas)
    agents/[id]/    # Agent detail + analytics
    knowledge/      # RAGFlow datasets + database connections
    speech-studio/  # Batch STT, Live STT, TTS, RAG test tabs
    call-center/    # Supervisor dashboard, active calls
    transcripts/    # Transcript viewer
    upload/         # Audio file upload
    settings/       # Profile, API keys, webhooks, telephony, billing
    administration/ # System admin
```

### 8.3 API Proxy (Next.js Rewrites)

All frontend API calls go through `/api/*` which Next.js rewrites to backend services:
```
/api/auth/*        → auth:8081/v1/auth/*
/api/agents/*      → agent-engine:8097/v1/agents/*
/api/ragflow/*     → agent-engine:8097/v1/ragflow/*
/api/campaigns/*   → agent-engine:8097/v1/campaigns/*
/api/jobs/*        → ingestion:8082/v1/jobs/*
/api/transcripts/* → transcript:8086/v1/transcripts/*
/api/billing/*     → billing:8092/v1/billing/*
/api/analytics/*   → analytics:8093/v1/analytics/*
/api/tts/*         → tts:8095/v1/tts/*
/api/gateway/*     → voice-gateway:8080/v1/gateway/*
... (30+ rewrite rules)
```

### 8.4 Security Headers
- X-Content-Type-Options: nosniff
- X-Frame-Options: DENY
- Strict-Transport-Security: max-age=31536000
- Referrer-Policy: strict-origin-when-cross-origin
- Permissions-Policy: camera=(), microphone=(self)

---

## 9. Kubernetes Deployment

### 9.1 Cluster Layout

```
deployments/k8s/
  namespace.yaml              # unifiedvoice namespace
  kustomization.yaml          # Root overlay
  base/
    configmaps.yaml           # Per-service YAML configs
    services.yaml             # All 19 service Deployments + Services
    web.yaml                  # Next.js frontend
    freeswitch.yaml           # FreeSWITCH PBX
    hpa.yaml                  # HorizontalPodAutoscaler (CPU 70%, Memory 80%)
    pdb.yaml                  # PodDisruptionBudgets
    secrets/                  # JWT keys, DB credentials, encryption keys
  infra/
    postgres.yaml             # StatefulSet, init-databases.sql (14 DBs)
    kafka.yaml                # StatefulSet, KRaft mode
    redis.yaml                # StatefulSet
    minio.yaml                # MinIO S3 storage
    mysql.yaml                # StatefulSet + PVC (RAGFlow)
    elasticsearch.yaml        # StatefulSet + PVC (RAGFlow)
    ragflow.yaml              # RAGFlow knowledge engine
    tei-embedding.yaml        # TEI embedding server
    tei-reranker.yaml         # TEI reranker (ONNX BAAI/bge-reranker-v2-m3)
    diarization-worker.yaml   # Pyannote speaker diarization
    whisper.yaml              # faster-whisper STT
    piper.yaml                # Piper TTS
    indic-stt.yaml            # AI4Bharat Indic Conformer STT (optional)
    indic-tts.yaml            # AI4Bharat Indic TTS (optional)
    otel-collector.yaml       # OpenTelemetry collector
    prometheus.yaml           # Metrics
    grafana.yaml              # Dashboards
  gateway/                    # Envoy Gateway routes
  ingress/                    # Nginx Ingress rules
  network-policies/           # Network segmentation
  overlays/                   # Environment-specific (dev, staging, prod)
```

### 9.2 Service Deployment Pattern

Each service follows:
1. **ConfigMap** — service config (YAML)
2. **Deployment** — with init-container waiting for Postgres
3. **Service** — ClusterIP
4. **Volume mounts** — config, JWT keys, encryption keys
5. **Security context** — runAsNonRoot, readOnlyRootFilesystem, drop ALL capabilities
6. **Probes** — readiness (/healthz), liveness
7. **Resources** — requests: 128Mi/100m, limits: 512Mi/500m

### 9.3 Infrastructure Resources

| Component | Type | Storage | Resources |
|-----------|------|---------|-----------|
| PostgreSQL 16 | StatefulSet | PVC | 256Mi-1Gi, 250m-1 CPU |
| Kafka 3.9 (KRaft) | StatefulSet | PVC | 512Mi-1Gi, 250m-1 CPU |
| Redis 7 | StatefulSet | PVC | 128Mi-256Mi |
| MinIO | Deployment | PVC | 256Mi-512Mi |
| MySQL 8.0 | StatefulSet | 1Gi PVC | 256Mi-512Mi |
| Elasticsearch 8.14 | StatefulSet | 2Gi PVC | 1Gi-1.5Gi, 500m-1 CPU |
| RAGFlow | Deployment | — | 512Mi-1Gi |
| TEI Reranker | Deployment | — | 2Gi-4Gi, 1-4 CPU |

---

## 10. Security Architecture

### 10.1 Authentication
- **JWT RS256** — issued by auth service, validated locally by all services
- **Claims:** user_id, tenant_id, org_id, roles, permissions
- **Refresh tokens** — stored in PostgreSQL with rotation
- **API Keys** — hashed in database, validated by auth middleware
- **WebSocket auth** — JWT passed as query parameter `?token=...`

### 10.2 Authorization (RBAC)
- **Roles:** owner, admin, editor, viewer
- **Permissions:** create, read, update, delete (per resource type)
- **Tenant isolation:** every query includes `WHERE tenant_id = $1`

### 10.3 Encryption
- **Credentials at rest:** AES-256-GCM (key at `encryption.key_path`)
- **In transit:** TLS for HTTPS, optional mTLS for gRPC
- **Secrets:** Kubernetes Secrets for JWT keys, DB passwords, encryption keys

### 10.4 Audit
- Auth actions → Kafka `audit.events` → PostgreSQL `auth_audit_log`
- Tracks: user_id, action, resource, IP, user agent, timestamp

---

## 11. Observability

| Layer | Technology | Details |
|-------|-----------|---------|
| Logging | Zap (structured JSON) | Per-service log level, structured fields |
| Metrics | Prometheus | `/metrics` endpoint, HTTP duration/count histograms |
| Tracing | OpenTelemetry → OTLP Collector | Distributed traces across Kafka messages |
| Dashboards | Grafana | Service health, pipeline throughput, agent session metrics |

---

## 12. CI/CD Pipeline

**File:** `.github/workflows/ci.yaml`
**Triggers:** Push to main, PRs to main

| Job | Steps |
|-----|-------|
| go-lint-test | `go vet` + `go test -race` (all packages + services) |
| web-build | `npm ci` + `npm run lint` + `npm run build` |
| security-scan | `gosec` + `govulncheck` + `gitleaks` |
| docker-build | Matrix build for all 14 services + web (multi-stage, distroless) |

---

## 13. Performance Characteristics

| Metric | Target |
|--------|--------|
| Batch pipeline (upload → transcript) | 10-60s depending on audio length |
| Agent turn latency (audio → response) | 2-8s (STT ~500ms + LLM 1-5s + TTS 1-3s) |
| RAG retrieval + reranking | ~1.1s (direct TEI bypass) |
| Concurrent agent sessions | 50 per pod (configurable) |
| Max session duration | 2 hours |
| Idle timeout | 5 minutes |
| E2E scale test | 100 concurrent jobs, 600s timeout |

---

## 14. Key Design Decisions

1. **Database-per-service** — No cross-service queries; services communicate via Kafka events
2. **Protobuf over Kafka** — Binary serialization for performance and schema evolution
3. **Stateless orchestrator** — Pure event router; no business logic, just dispatch sequencing
4. **Graph-based agents** — Visual builder (React Flow) compiles to executable graphs
5. **Direct reranker bypass** — Agent-engine calls TEI reranker directly instead of through RAGFlow (40x latency improvement)
6. **gRPC for storage** — High-throughput file operations (50MB max message)
7. **Multi-tenant by default** — tenant_id in every table, every query, every JWT claim
8. **Credential encryption** — AES-256-GCM at rest, never stored in graph JSON (reference by credential_id)
9. **Kind for dev** — 3-node Kind cluster mirrors production topology
10. **Distroless images** — <50MB production images, minimal attack surface
