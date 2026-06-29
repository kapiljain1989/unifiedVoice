# UnifiedVoice — Post-MVP Roadmap

> Created: 2026-06-27 | Baseline: MVP complete (8 backend services + Next.js frontend, 100-job scale test at 0% failure)

## What We Have (MVP + Enrichment Services)

Batch STT pipeline end-to-end: upload audio → preprocess (FFmpeg) → detect language → transcribe (Whisper) → diarize speakers → translate → view/edit/export transcript. Auth with JWT + RBAC. Next.js frontend with dashboard, upload, jobs/pipeline viewer, transcript editor, settings (profile + webhooks), and live transcription. Webhook notifications with HMAC signing. Real-time streaming STT via WebSocket. Kind cluster deployment. 34 E2E tests + 9 scale tests passing.

**13 services:** Auth, Storage, Ingestion, Orchestrator, Preprocessing, STT Engine, Transcript, Language Detection, Diarization, Translation, Notification, Streaming STT, Web UI
**8 databases:** auth, ingestion, orchestrator, transcript, diarization, translation, notification, streaming
**18 Kafka topics active**

---

## Known Gaps & Tech Debt (Fix Before New Features)

These are issues discovered during MVP that should be addressed before building new features.

| # | Issue | Impact | Effort |
|---|-------|--------|--------|
| 1 | **Job status desync** — Ingestion `jobs` table never gets updated when orchestrator completes/fails a pipeline | Jobs always show "queued" in DB; frontend works around it by querying pipeline status separately | 1-2 days |
| 2 | **No job-pipeline lifecycle events** — Orchestrator doesn't publish events when pipeline completes/fails/cancels | Notification, analytics, billing services can't react to job completion | 1 day |
| 3 | **No API key auth** — Only JWT login works; no long-lived API keys for programmatic access | Blocks SDK and integration use cases | 2-3 days |
| 4 | **No rate limiting** — All endpoints are unthrottled | Risk of abuse, no fair-use enforcement | 2 days |
| 5 | **No request validation middleware** — Each handler does its own validation | Inconsistent error messages, easy to miss edge cases | 1-2 days |
| 6 | **Single replica per service** — No HPA, no pod disruption budgets | Single point of failure per service | 1 day |
| 7 | **No structured error codes** — Some endpoints return free-form error strings | Hard for clients to handle errors programmatically | 1 day |
| 8 | **No OpenTelemetry export** — Tracing is initialized but not exported to Jaeger/Tempo | No distributed trace visibility | 1 day |
| 9 | **Whisper CPU-only in Kind** — No GPU scheduling | Slow inference (~3s per short clip, ~80s for 100 jobs) | Depends on hardware |
| 10 | **Frontend .env.example only** — No CI/CD pipeline for web | Manual Docker build + deploy | 1-2 days |

---

## Enrichment Services (DONE)

All 5 enrichment services are deployed and passing E2E + scale tests. Frontend UI pages added.

### 2A — Speaker Diarization Service (DONE)
- **What:** Identify and label who spoke when in multi-speaker audio
- **How:** Stub provider (realistic dummy results), real pyannote.audio interface ready for GPU deployment
- **Kafka:** Consumes `dispatch.diarization`, publishes `diarization.completed/failed`
- **Orchestrator:** Consumer wired for diarization events
- **Database:** `unifiedvoice_diarization` — `diarization_results` table

### 2B — Language Detection Service (DONE)
- **What:** Auto-detect audio language before STT
- **How:** Uses existing faster-whisper for language identification
- **Kafka:** Consumes `dispatch.langdetect`, publishes `langdetect.completed/failed`

### 2C — Translation Service (DONE)
- **What:** Translate transcripts to other languages
- **How:** Stub provider (returns prefixed text), real NLLB-200 interface ready
- **Kafka:** Consumes `dispatch.translation`, publishes `translation.completed/failed`
- **Database:** `unifiedvoice_translation` — `translations` table

### 2D — Notification Service (DONE)
- **What:** Notify users when jobs complete/fail via webhooks
- **How:** REST API for webhook CRUD, HMAC-SHA256 signed delivery, retry (30s/5m/30m/2h/12h)
- **Frontend:** Settings → Webhooks page — create/list/delete webhooks, delivery log viewer
- **Database:** `unifiedvoice_notification` — `webhook_registrations`, `webhook_deliveries` tables

### 2E — Streaming STT Service (DONE)
- **What:** Real-time speech-to-text via WebSocket
- **How:** Stub provider (realistic mock transcription), real streaming interface ready
- **Frontend:** Live Transcription page — mic capture, language selector, real-time partial + final results
- **Database:** `unifiedvoice_streaming` — `streaming_sessions` table

---

## Phase 3: Platform Services (Weeks 9-16)

Build the services that make the platform production-grade for multi-tenant SaaS.

### 3A — API Gateway & Rate Limiting
- **What:** Centralized request routing, rate limiting, circuit breaking
- **How:** Istio ingress or Kong, token-bucket rate limiting per tenant, circuit breaker per upstream service
- **Frontend:** Rate limit headers displayed in API key management
- **Effort:** 2 weeks

### 3B — Billing & Usage Service (NEW)
- **What:** Track usage per tenant, enforce quotas, generate invoices
- **How:** Usage event aggregation from Kafka, plan tiers (Free/Pro/Enterprise), Stripe integration
- **Kafka:** Consumes `usage.stt`, `usage.streaming`, `usage.tts`, `usage.storage`
- **Frontend:** Usage dashboard with charts, quota bars, plan management
- **Effort:** 3-4 weeks

### 3C — Analytics & Reporting Service (NEW)
- **What:** System-wide analytics, per-tenant usage insights, WER tracking
- **How:** Event ingestion, hourly/daily rollups, materialized views, admin dashboards
- **Frontend:** Admin analytics page (usage trends, latency percentiles, model accuracy)
- **Effort:** 2-3 weeks

### 3D — Admin & Configuration Service (NEW)
- **What:** Tenant management, feature flags, global config, health aggregation
- **How:** Admin API with super-admin RBAC, feature flag store (Redis-backed), config broadcast via Kafka
- **Frontend:** Admin dashboard (tenant list, feature toggles, service health grid, model management)
- **Effort:** 3 weeks

### 3E — TTS Generation Service (NEW)
- **What:** Text-to-speech synthesis
- **How:** VITS/Piper models via KServe, SSML parser, streaming synthesis, voice catalog
- **Frontend:** TTS playground (voice browser, SSML editor, audio player)
- **Effort:** 2-3 weeks

---

## Phase 4: Agentic & ML Ops (Weeks 17-24)

### 4A — LLM Post-Processing Service (NEW)
- **What:** Transcript enrichment — summarization, entity extraction, action items, sentiment, PII detection/redaction
- **How:** Custom LLM via KServe, ReAct reasoning pattern, configurable enrichment pipeline
- **Kafka:** Consumes `dispatch.llm`, publishes `llm.completed/failed`
- **Frontend:** Enrichment results panel in transcript viewer (summary, entities, actions, sentiment)
- **Effort:** 3-4 weeks

### 4B — AI Agent Orchestrator (NEW)
- **What:** Intelligent pipeline routing, auto-recovery, quality optimization
- **How:** ReAct loop with Planning, Routing, Recovery, Quality, and Cost agents
- **Why:** Replace static pipeline config with dynamic agent decisions (e.g., auto-select model based on audio quality, retry with different provider on failure)
- **Effort:** 4-6 weeks (research-heavy)

### 4C — Kubeflow ML Pipeline Integration (NEW)
- **What:** Model training, experiment tracking, A/B testing, canary deployments
- **How:** Kubeflow Pipelines + KServe model registry, automated retraining triggers
- **Frontend:** Model management UI (catalog, deploy, metrics, GPU status)
- **Effort:** 3-4 weeks

---

## Frontend Roadmap (Parallel Track)

The web frontend has MVP pages built. These are the remaining modules:

| Priority | Module | What | Backend Dependency | Status |
|----------|--------|------|--------------------|--------|
| P1 | API Key Management | Create/revoke API keys, usage per key | Gap #3 | **Done** |
| P1 | Org Member Management | Invite, role assignment, remove members | Auth service (already has endpoints) | **Done** |
| P1 | Transcript Search | Full-text search with filters, highlighting | Transcript service (needs search endpoint) | Pending |
| P2 | Real-Time STT Page | WebSocket streaming, live transcript | Streaming STT | **Done** |
| P2 | Webhook Management | CRUD webhooks, delivery logs | Notification | **Done** |
| P2 | Notification Center | Bell icon, notification list, mark read | Notification | **Done** |
| P2 | Usage & Billing Page | Usage charts, quota bars, plan management | Billing service | **Done** |
| P3 | TTS Playground | Voice browser, SSML editor, audio player | TTS service | **Done** |
| P3 | Advanced Settings | STT config, pipeline config, custom vocabularies | Admin Config | Pending |
| P3 | Admin Dashboard | System health, tenant mgmt, feature flags, model mgmt, DLQ | Admin Config | **Done** |
| P4 | Enrichment Panel | Summary, entities, actions, sentiment in transcript viewer | LLM Enrichment | Pending |

---

## Infrastructure & DevOps Roadmap

| Priority | Item | Details |
|----------|------|---------|
| P1 | CI/CD pipeline | GitHub Actions: lint, test, build Docker images, deploy to Kind/staging |
| P1 | Helm charts | Replace Kustomize with Helm for parameterized deployments |
| P1 | HPA (Horizontal Pod Autoscaler) | Auto-scale services based on CPU/memory/custom metrics |
| P1 | Observability stack | Prometheus + Grafana + Tempo/Jaeger in-cluster |
| P2 | GPU node pool | GPU worker nodes for Whisper/TTS/LLM inference |
| P2 | Istio service mesh | mTLS, traffic management, circuit breaking |
| P2 | Staging environment | Separate namespace or cluster for pre-production testing |
| P3 | Production cluster | EKS/GKE/AKS with managed services (RDS, ElastiCache, MSK) |
| P3 | Disaster recovery | Multi-AZ, database backups, cross-region replication |

---

## Recommended Order of Execution

```
                    ┌─────────────────────────┐
                    │   Fix Tech Debt (#1-10)  │
                    │       1-2 weeks          │
                    └───────────┬──────────────┘
                                │
              ┌─────────────────┼─────────────────┐
              ▼                 ▼                  ▼
    ┌─────────────────┐ ┌──────────────┐ ┌────────────────┐
    │ Phase 2A-2C     │ │ CI/CD + Helm │ │ Frontend:      │
    │ Diarization,    │ │ Observability│ │ API Keys, Org  │
    │ LangDetect,     │ │ HPA          │ │ Members, Search│
    │ Translation     │ │              │ │                │
    │ (4-6 weeks)     │ │ (2-3 weeks)  │ │ (2-3 weeks)    │
    └────────┬────────┘ └──────┬───────┘ └───────┬────────┘
             │                 │                  │
             ▼                 ▼                  ▼
    ┌─────────────────┐ ┌──────────────┐ ┌────────────────┐
    │ Phase 2D-2E     │ │ Phase 3A-3B  │ │ Frontend:      │
    │ Notifications,  │ │ API Gateway, │ │ Notifications, │
    │ Streaming STT   │ │ Billing      │ │ Billing, RT    │
    │ (4-6 weeks)     │ │ (4-5 weeks)  │ │ (3-4 weeks)    │
    └────────┬────────┘ └──────┬───────┘ └───────┬────────┘
             │                 │                  │
             └─────────────────┼──────────────────┘
                               ▼
              ┌─────────────────────────────────┐
              │ Phase 3C-3E + Phase 4A-4C       │
              │ Analytics, Admin, TTS,          │
              │ LLM Enrichment, Agentic, MLOps  │
              │ (8-12 weeks)                    │
              └─────────────────────────────────┘
```

**Total estimated timeline:** ~24 weeks (6 months) for full platform, with 3 parallel workstreams.

---

## Decision Points

Before starting each phase, answer these:

1. **Phase 2 — GPU?** Do we have GPU hardware for local inference (diarization, TTS, LLM), or should we use cloud APIs first?
2. **Phase 2E — Streaming priority?** Is real-time STT a must-have for early customers, or can it wait?
3. **Phase 3 — SaaS or self-hosted?** If self-hosted only, billing/usage tracking is less urgent.
4. **Phase 3 — Managed services?** Move to RDS/ElastiCache/MSK, or stay on in-cluster Postgres/Redis/Kafka?
5. **Phase 4 — Agentic scope?** Full ReAct agent loop, or start with simpler rule-based routing and auto-retry?
