# UnifiedVoice — Post-MVP Roadmap

> Created: 2026-06-27 | Updated: 2026-06-28 | Baseline: MVP + all platform services complete

## What We Have (Current State)

Batch STT pipeline end-to-end: upload audio → preprocess (FFmpeg) → detect language → transcribe (Whisper) → diarize speakers → translate → view/edit/export transcript. Real-time streaming STT via WebSocket. Text-to-speech synthesis. Auth with JWT RS256 + API keys + RBAC. In-app notification center with bell icon + webhook notifications with HMAC signing. Billing with usage tracking and quota enforcement. Analytics with pipeline metrics. Admin dashboard with feature flags, tenant management, and health aggregation. Next.js frontend with 15+ pages. NGINX Ingress with rate limiting and CORS. CI/CD via GitHub Actions. Kind cluster deployment with HPA and PDB. 80+ E2E tests + scale tests passing.

**16 services:** Auth, Storage, Ingestion, Orchestrator, Preprocessing, STT Engine, Transcript, Language Detection, Diarization, Translation, Notification, Streaming STT, Billing, Analytics, Admin, TTS
**12 databases:** auth, ingestion, orchestrator, transcript, diarization, translation, notification, streaming, billing, analytics, admin, tts
**18+ Kafka topics active**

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

### Frontend (DONE — 11 of 14 modules)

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

### Infrastructure (DONE — 4 of 9)

| Item | Status |
|------|--------|
| CI/CD pipeline (GitHub Actions) | **Done** |
| HPA (Horizontal Pod Autoscaler) | **Done** |
| PDB (Pod Disruption Budgets) | **Done** |
| OTEL Collector | **Done** |

---

## Remaining Work

### Tech Debt (2 open items)

| # | Issue | Impact | Effort |
|---|-------|--------|--------|
| 1 | **Job status desync** — Ingestion `jobs` table never gets updated when orchestrator completes/fails a pipeline | Jobs always show "queued" in DB; frontend works around it by querying pipeline status separately | 1-2 days |
| 9 | **Whisper CPU-only in Kind** — No GPU scheduling | Slow inference (~3s per short clip, ~80s for 100 jobs) | Depends on hardware |

### Frontend (3 pending modules)

| Priority | Module | What | Backend Dependency |
|----------|--------|------|--------------------|
| P1 | Transcript Search | Full-text search with filters, highlighting | Transcript service (needs search endpoint) |
| P3 | Advanced Settings | STT config, pipeline config, custom vocabularies | Admin Config |
| P4 | Enrichment Panel | Summary, entities, actions, sentiment in transcript viewer | LLM Enrichment service (not yet built) |

### Infrastructure (5 pending items)

| Priority | Item | Details |
|----------|------|---------|
| P1 | Helm charts | Replace Kustomize with Helm for parameterized deployments |
| P1 | Observability stack | Prometheus + Grafana + Tempo/Jaeger dashboards in-cluster |
| P2 | GPU node pool | GPU worker nodes for Whisper/TTS/LLM inference |
| P2 | Istio service mesh | mTLS, traffic management, circuit breaking |
| P2 | Staging environment | Separate namespace or cluster for pre-production testing |
| P3 | Production cluster | EKS/GKE/AKS with managed services (RDS, ElastiCache, MSK) |
| P3 | Disaster recovery | Multi-AZ, database backups, cross-region replication |

### Phase 4: Agentic & ML Ops (NEW — Weeks 1-12)

This is the next major development phase.

#### 4A — LLM Post-Processing Service
- **What:** Transcript enrichment — summarization, entity extraction, action items, sentiment, PII detection/redaction
- **How:** Custom LLM via KServe, ReAct reasoning pattern, configurable enrichment pipeline
- **Kafka:** Consumes `dispatch.llm`, publishes `llm.completed/failed`
- **Frontend:** Enrichment results panel in transcript viewer (summary, entities, actions, sentiment)
- **Effort:** 3-4 weeks

#### 4B — AI Agent Orchestrator
- **What:** Intelligent pipeline routing, auto-recovery, quality optimization
- **How:** ReAct loop with Planning, Routing, Recovery, Quality, and Cost agents
- **Why:** Replace static pipeline config with dynamic agent decisions (e.g., auto-select model based on audio quality, retry with different provider on failure)
- **Effort:** 4-6 weeks (research-heavy)

#### 4C — Kubeflow ML Pipeline Integration
- **What:** Model training, experiment tracking, A/B testing, canary deployments
- **How:** Kubeflow Pipelines + KServe model registry, automated retraining triggers
- **Frontend:** Model management UI (catalog, deploy, metrics, GPU status)
- **Effort:** 3-4 weeks

---

## Recommended Next Steps

```
    ┌──────────────────────────────────────────────────────┐
    │         Immediate (1-2 weeks)                        │
    │                                                      │
    │  1. Fix job status desync (tech debt #1)             │
    │  2. Transcript search (frontend + backend endpoint)  │
    │  3. Helm charts (replace Kustomize)                  │
    │  4. Observability (Prometheus + Grafana dashboards)   │
    └──────────────────────┬───────────────────────────────┘
                           │
              ┌────────────┼────────────┐
              ▼                         ▼
    ┌─────────────────────┐   ┌─────────────────────┐
    │  4A: LLM Post-      │   │  Infrastructure     │
    │  Processing Service │   │                     │
    │  Summarization,     │   │  GPU node pool,     │
    │  entity extraction, │   │  Istio mesh,        │
    │  PII redaction,     │   │  staging env        │
    │  sentiment          │   │                     │
    │  (3-4 weeks)        │   │  (2-3 weeks)        │
    └─────────┬───────────┘   └─────────┬───────────┘
              │                         │
              └────────────┬────────────┘
                           ▼
              ┌─────────────────────────┐
              │  4B-4C: Agentic +       │
              │  ML Ops                 │
              │  AI Agent Orchestrator, │
              │  Kubeflow pipelines,    │
              │  model management       │
              │  (7-10 weeks)           │
              └─────────────────────────┘
```

**Estimated remaining timeline:** ~14-16 weeks for full platform completion.

---

## Decision Points

Before starting Phase 4, answer these:

1. **GPU availability?** Do we have GPU hardware for local LLM/Whisper/TTS inference, or should we use cloud APIs (OpenAI, etc.)?
2. **LLM provider?** Self-hosted (Llama, Mistral via KServe) or cloud API (OpenAI, Anthropic)?
3. **Agentic scope?** Full ReAct agent loop, or start with simpler rule-based routing and auto-retry?
4. **Production target?** Self-hosted Kubernetes, or managed cloud (EKS/GKE/AKS)?
5. **Managed services?** Move to RDS/ElastiCache/MSK, or stay on in-cluster Postgres/Redis/Kafka?
