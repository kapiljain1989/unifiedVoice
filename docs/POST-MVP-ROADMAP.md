# UnifiedVoice — Post-MVP Roadmap

> Created: 2026-06-27 | Baseline: MVP complete (8 backend services + Next.js frontend, 100-job scale test at 0% failure)

## What We Have (MVP)

Batch STT pipeline end-to-end: upload audio → preprocess (FFmpeg) → transcribe (Whisper) → view/edit/export transcript. Auth with JWT + RBAC. Next.js frontend with dashboard, upload, jobs/pipeline viewer, transcript editor, and settings. Kind cluster deployment. 25 E2E tests, 100-job scale test passing.

**8 services:** Auth, Storage, Ingestion, Orchestrator, Preprocessing, STT Engine, Transcript, Web UI
**4 databases:** auth, ingestion, orchestrator, transcript
**6 Kafka topics active**, 6 more defined but not yet consumed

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

## Phase 2: Core AI Services (Weeks 1-8)

Build the remaining audio/AI services that plug into the existing orchestrator pipeline.

### 2A — Speaker Diarization Service (NEW)
- **What:** Identify and label who spoke when in multi-speaker audio
- **How:** pyannote.audio model via KServe, overlap detection, speaker-transcript merger
- **Kafka:** Consumes `dispatch.diarization`, publishes `diarization.completed/failed`
- **Orchestrator:** Add consumer for diarization events (same pattern as STT)
- **Frontend:** Show speaker badges on segments (colors already wired, data model has `speaker` field)
- **Effort:** 2-3 weeks

### 2B — Language Detection Service (NEW)
- **What:** Auto-detect audio language before STT
- **How:** Whisper language ID head + fastText text fallback
- **Kafka:** Consumes `dispatch.langdetect`, publishes `langdetect.completed/failed`
- **Effort:** 1 week

### 2C — Translation Service (NEW)
- **What:** Translate transcripts to other languages
- **How:** NLLB-200 (local via KServe) + Google/DeepL API fallback, segment-level translation, glossary support
- **Kafka:** Consumes `dispatch.translation`, publishes `translation.completed/failed`
- **Frontend:** Language selector in export, translated transcript view
- **Effort:** 2-3 weeks

### 2D — Notification Service (NEW)
- **What:** Notify users when jobs complete/fail
- **How:** Webhook dispatcher (HMAC-SHA256 signed), email via SendGrid/SES, in-app notifications
- **Kafka:** Consumes `jobs.lifecycle` events (requires gap #2 fix)
- **Frontend:** Notification bell in topbar, notification center page
- **Effort:** 2 weeks

### 2E — Streaming STT Service (NEW)
- **What:** Real-time speech-to-text via WebSocket
- **How:** WebSocket endpoint, Silero VAD, chunked inference, partial/final results, sub-300ms latency
- **Frontend:** New "Live Transcription" page with start/stop controls, live transcript display
- **Effort:** 3-4 weeks (most complex new service)
- **Dependency:** Requires dedicated WebSocket routing in API gateway or Next.js proxy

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

| Priority | Module | What | Backend Dependency |
|----------|--------|------|--------------------|
| P1 | API Key Management | Create/revoke API keys, usage per key | Gap #3 |
| P1 | Org Member Management | Invite, role assignment, remove members | Auth service (already has endpoints) |
| P1 | Transcript Search | Full-text search with filters, highlighting | Transcript service (needs search endpoint) |
| P2 | Real-Time STT Page | WebSocket streaming, live transcript | Phase 2E |
| P2 | Notification Center | Bell icon, notification list, mark read | Phase 2D |
| P2 | Webhook Management | CRUD webhooks, delivery logs | Phase 2D |
| P2 | Usage & Billing Page | Usage charts, quota bars, plan management | Phase 3B |
| P3 | TTS Playground | Voice browser, SSML editor, audio player | Phase 3E |
| P3 | Advanced Settings | STT config, pipeline config, custom vocabularies | Phase 3D |
| P3 | Admin Dashboard | System health, tenant mgmt, feature flags, model mgmt, DLQ | Phase 3D |
| P4 | Enrichment Panel | Summary, entities, actions, sentiment in transcript viewer | Phase 4A |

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
