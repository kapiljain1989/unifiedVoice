# UnifiedVoice — Post-MVP Roadmap

> Created: 2026-06-27 | Updated: 2026-06-29 | Baseline: MVP + all platform services + enrichment + AI agents + Advanced Agent Node complete

## What We Have (Current State)

Batch STT pipeline end-to-end: upload audio → preprocess (FFmpeg) → detect language → transcribe (Whisper) → diarize speakers → LLM enrichment (summary, entities, action items, sentiment) → translate → view/edit/export/search transcript. AI agent orchestrator with routing, quality, and recovery agents for intelligent pipeline decisions. Real-time streaming STT via WebSocket. Text-to-speech synthesis. **Advanced Agent Node: visual drag-and-drop voice agent builder with React Flow canvas, real-time graph execution engine, 11 node types (VoiceTrigger, STT, LLMBrain, TTS, RAGFlow, MCPTool, Conditional, Variable, ConversationMemory, HumanHandoff, Function), RAGFlow RAG integration, MCP tool protocol (stdio/SSE/HTTP transports), AES-256-GCM credential encryption, WebSocket bidirectional audio sessions, execution trace overlay, version history with rollback, agent analytics, mobile-responsive read-only canvas, agent webhooks via Kafka lifecycle events, and MCP prompt templates.** Auth with JWT RS256 + API keys + RBAC. In-app notification center with bell icon + webhook notifications with HMAC signing. Billing with usage tracking and quota enforcement. Analytics with pipeline metrics. Admin dashboard with feature flags, tenant management, and health aggregation. Observability with Prometheus metrics and Grafana dashboards. Full-text transcript search with highlighted snippets. Next.js frontend with 22+ pages. NGINX Ingress with rate limiting and CORS. CI/CD via GitHub Actions. Kind cluster deployment with HPA and PDB. 147 E2E tests + scale tests passing.

**18 services:** Auth, Storage, Ingestion, Orchestrator, Preprocessing, STT Engine, Transcript, Language Detection, Diarization, Translation, Notification, Streaming STT, Billing, Analytics, Admin, TTS, LLM Enrichment, Agent Engine
**14 databases:** auth, ingestion, orchestrator, transcript, diarization, translation, notification, streaming, billing, analytics, admin, tts, enrichment, agent_engine
**20+ Kafka topics active** (including `agent.sessions.lifecycle`)

---

## Completed Work

### Tech Debt (DONE — 8 of 10)

| # | Issue | Status |
|---|-------|--------|
| 1 | Job status desync | **Open** — ingestion `jobs` table still not updated on pipeline completion |
| 2 | No job-pipeline lifecycle events | **Fixed** — orchestrator publishes to `jobs.lifecycle` topic |
| 3 | No API key auth | **Done** — API keys with create/revoke/auth, X-API-Key header support |
| 4 | No rate limiting | **Done** — NGINX Ingress rate limiting per IP |
| 5 | No request validation middleware | **Done** — structured validation across services |
| 6 | Single replica per service | **Done** — HPA + PDB configured for all services |
| 7 | No structured error codes | **Done** — consistent error envelope across all endpoints |
| 8 | No OpenTelemetry export | **Done** — OTEL Collector deployed in-cluster |
| 9 | Whisper CPU-only in Kind | **Open** — depends on GPU hardware availability |
| 10 | Frontend CI/CD | **Done** — GitHub Actions: lint, test, Docker build |

### Enrichment Services (DONE)

All 5 enrichment services deployed and passing E2E + scale tests.

- **2A — Speaker Diarization** (DONE) — Stub provider + pyannote.audio interface, Kafka wired, DB: `unifiedvoice_diarization`
- **2B — Language Detection** (DONE) — faster-whisper based, Kafka: `dispatch.langdetect` → `langdetect.completed/failed`
- **2C — Translation** (DONE) — Stub provider + NLLB-200 interface, DB: `unifiedvoice_translation`
- **2D — Notification** (DONE) — Webhook CRUD + HMAC-SHA256 delivery + retry + in-app notification center with bell icon
- **2E — Streaming STT** (DONE) — WebSocket real-time transcription, stub + real providers, DB: `unifiedvoice_streaming`

### Platform Services (DONE)

All 4 platform services deployed and passing E2E tests.

- **3A — NGINX Ingress + Rate Limiting** (DONE) — Per-service ingress rules, rate limiting, CORS, WebSocket support
- **3B — Billing & Usage** (DONE) — Usage tracking from Kafka `jobs.lifecycle`, quota enforcement, plan tiers, DB: `unifiedvoice_billing`
- **3C — Analytics & Reporting** (DONE) — Pipeline stats, step performance, error tracking from Kafka, DB: `unifiedvoice_analytics`
- **3D — Admin & Configuration** (DONE) — Feature flags (Redis-backed), system config, tenant overview, health aggregation, DB: `unifiedvoice_admin`
- **3E — TTS Generation** (DONE) — OpenAI + Piper + stub providers, voice catalog, Kafka wired, DB: `unifiedvoice_tts`

### Agentic & ML (DONE — 3 of 4)

- **4A — LLM Post-Processing Service** (DONE) — Transcript enrichment: summarization, entity extraction, action items, sentiment analysis. OpenAI + Vertex AI + stub providers. Kafka: consumes `dispatch.llm`, publishes `llm.completed/failed`. DB: `unifiedvoice_enrichment`
- **4B — AI Agent Orchestrator** (DONE) — Intelligent pipeline routing (provider/model selection based on audio characteristics), quality assessment (confidence scoring, retry decisions), and automatic failure recovery (provider fallback, parameter adjustment). Integrated into orchestrator service.
- **4C — Advanced Agent Node** (DONE) — Visual drag-and-drop voice agent builder. React Flow canvas with 11 node types, real-time graph execution engine, streaming STT/LLM/TTS providers (OpenAI), RAGFlow RAG integration, MCP tool protocol (stdio/SSE/HTTP), AES-256-GCM credential encryption, WebSocket bidirectional audio, execution trace overlay, version history with rollback, agent analytics dashboard, mobile-responsive read-only view, agent webhooks, MCP prompt templates. New `agent-engine` service (port 8097), DB: `unifiedvoice_agent_engine`, Kafka: `agent.sessions.lifecycle`. 12 E2E tests. See [AGENT-NODE-REQUIREMENTS.md](./AGENT-NODE-REQUIREMENTS.md), [AGENT-NODE-HLD.md](./AGENT-NODE-HLD.md), [AGENT-NODE-LLD.md](./AGENT-NODE-LLD.md)
- **4D — Kubeflow ML Pipeline Integration** — **Not started** — model training, experiment tracking, A/B testing

### Frontend (DONE — 18 of 18 modules)

| Module | Status |
|--------|--------|
| API Key Management | **Done** |
| Org Member Management | **Done** |
| Real-Time STT Page | **Done** |
| Webhook Management | **Done** |
| Notification Center | **Done** |
| Usage & Billing Page | **Done** |
| TTS Playground | **Done** |
| Admin Dashboard | **Done** |
| Dashboard | **Done** |
| Upload + Jobs + Pipeline Viewer | **Done** |
| Transcript Editor | **Done** |
| Transcript Search | **Done** — full-text search with debounce, highlighted snippets, relevance scoring |
| Advanced Settings | **Done** — pipeline defaults, provider preferences, enrichment toggles |
| Enrichment Panel | **Done** — summary, entities, action items, sentiment in transcript viewer |
| Agent List + Create Dialog | **Done** — grid/table view, template picker, status badges, deploy/pause actions |
| Agent Canvas Editor | **Done** — React Flow canvas, 11 custom nodes, 3 edge types, node palette, drag-and-drop, Zustand store with undo/redo, version history panel, trace log panel |
| Agent Node Config Panels | **Done** — 11 config panels (VoiceTrigger, STT, LLMBrain, TTS, RAGFlow, MCPTool, Conditional, Variable, ConversationMemory, HumanHandoff, Function), credential picker |
| Agent Session History + Analytics | **Done** — session list, turn detail view, analytics dashboard with Recharts (sessions by day, avg latency, error rate), date range picker |

### Infrastructure (DONE — 6 of 9)

| Item | Status |
|------|--------|
| CI/CD pipeline (GitHub Actions) | **Done** |
| HPA (Horizontal Pod Autoscaler) | **Done** |
| PDB (Pod Disruption Budgets) | **Done** |
| OTEL Collector | **Done** |
| Prometheus metrics middleware | **Done** — request count, duration, error counters for all services |
| Grafana + Prometheus stack | **Done** — deployed in-cluster, accessible via nginx ingress at /grafana/ and /prometheus/ |

---

## Remaining Work

### Tech Debt (2 open items)

| # | Issue | Impact | Effort |
|---|-------|--------|--------|
| 1 | **Job status desync** — Ingestion `jobs` table never gets updated when orchestrator completes/fails a pipeline | Jobs always show "queued" in DB; frontend works around it by querying pipeline status separately | 1-2 days |
| 9 | **Whisper CPU-only in Kind** — No GPU scheduling | Slow inference (~3s per short clip, ~80s for 100 jobs) | Depends on hardware |

### Agentic & ML (1 pending item)

| Priority | Item | Details |
|----------|------|---------|
| P2 | **4D — Kubeflow ML Pipeline Integration** | Model training, experiment tracking, A/B testing, canary deployments, KServe model registry |

### Infrastructure (5 pending items)

| Priority | Item | Details |
|----------|------|---------|
| P1 | Helm charts | Replace Kustomize with Helm for parameterized deployments |
| P2 | GPU node pool | GPU worker nodes for Whisper/TTS/LLM inference |
| P2 | Istio service mesh | mTLS, traffic management, circuit breaking |
| P2 | Staging environment | Separate namespace or cluster for pre-production testing |
| P3 | Production cluster | EKS/GKE/AKS with managed services (RDS, ElastiCache, MSK) |
| P3 | Disaster recovery | Multi-AZ, database backups, cross-region replication |

---

## Recommended Next Steps

```
    ┌──────────────────────────────────────────────────────┐
    │         Immediate (1-2 weeks)                        │
    │                                                      │
    │  1. Fix job status desync (tech debt #1)             │
    │  2. Helm charts (replace Kustomize)                  │
    │  3. Build demo agents (customer support, IT helpdesk │
    │     healthcare scheduler) to showcase Agent Node     │
    └──────────────────────┬───────────────────────────────┘
                           │
              ┌────────────┼────────────┐
              ▼                         ▼
    ┌─────────────────────┐   ┌─────────────────────┐
    │  4D: Kubeflow ML    │   │  Infrastructure     │
    │  Pipelines          │   │                     │
    │  Model training,    │   │  GPU node pool,     │
    │  experiment         │   │  Istio mesh,        │
    │  tracking, A/B      │   │  staging env        │
    │  testing            │   │                     │
    │  (3-4 weeks)        │   │  (2-3 weeks)        │
    └─────────┬───────────┘   └─────────┬───────────┘
              │                         │
              └────────────┬────────────┘
                           ▼
              ┌─────────────────────────┐
              │  Production Readiness   │
              │  EKS/GKE/AKS,          │
              │  managed services,      │
              │  disaster recovery      │
              │  (3-4 weeks)            │
              └─────────────────────────┘
```

**Estimated remaining timeline:** ~8-10 weeks for full platform completion.

---

## Decision Points

Before starting next steps, answer these:

1. **GPU availability?** Do we have GPU hardware for local LLM/Whisper/TTS inference, or should we use cloud APIs (OpenAI, etc.)?
2. **Production target?** Self-hosted Kubernetes, or managed cloud (EKS/GKE/AKS)?
3. **Managed services?** Move to RDS/ElastiCache/MSK, or stay on in-cluster Postgres/Redis/Kafka?
4. **ML Ops scope?** Full Kubeflow integration, or lighter-weight model management?
