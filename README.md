# UnifiedVoice

Enterprise Speech-to-Text & Text-to-Speech platform built as event-driven microservices. Upload audio, transcribe with Whisper, identify speakers, detect languages, translate, and export — or stream real-time transcription over WebSocket. Includes a full Next.js dashboard, webhook notifications, billing, analytics, and admin controls.

## Key Features

- **Batch STT Pipeline** — Upload audio (WAV, MP3, FLAC, OGG, M4A, WebM, MP4, WMA) and get transcripts with speaker labels, language detection, and optional translation
- **Real-Time Streaming STT** — Live speech-to-text via WebSocket with partial and final results
- **Text-to-Speech** — Synthesize speech from text with multiple voice providers (OpenAI, Piper, stub)
- **Speaker Diarization** — Identify and label who spoke when in multi-speaker audio
- **Language Detection** — Auto-detect audio language before transcription
- **Translation** — Translate transcripts to other languages
- **Multi-Format Export** — SRT, VTT, TXT, JSON
- **In-App Notifications** — Bell icon with unread badge, auto-created from pipeline events
- **Webhook Notifications** — HMAC-SHA256 signed HTTP callbacks with retry (30s/5m/30m/2h/12h)
- **Billing & Usage** — Per-tenant usage tracking, quota enforcement, plan management
- **Analytics** — Pipeline metrics, step performance, error tracking
- **Admin Dashboard** — Feature flags, system health, tenant management, configuration
- **Auth** — JWT RS256 + API keys, RBAC with 5 roles, organization management

## Architecture

```
                                    ┌─────────────────────────────────────────┐
                                    │              Next.js Frontend           │
                                    │         (Dashboard, Upload, Live        │
                                    │       Transcription, TTS, Admin)        │
                                    └──────────────────┬──────────────────────┘
                                                       │
                                              ┌────────▼────────┐
                                              │  NGINX Ingress  │
                                              │  (Rate Limiting,│
                                              │   CORS, WSS)    │
                                              └────────┬────────┘
                                                       │
                  ┌────────────────────────────────────┬┼┬────────────────────────────────────┐
                  │                    │               │ │ │               │                    │
           ┌──────▼──────┐    ┌───────▼──────┐  ┌─────▼─▼─▼────┐ ┌──────▼──────┐     ┌───────▼──────┐
           │    Auth     │    │  Ingestion   │  │ Orchestrator │ │ Transcript  │     │ Notification │
           │   :8081     │    │    :8082     │  │    :8083     │ │   :8086     │     │    :8090     │
           │ JWT + RBAC  │    │ Upload + Jobs│  │  Pipeline    │ │ CRUD+Export │     │  Webhooks +  │
           │ API Keys    │    │             │  │ State Machine│ │ SRT/VTT/TXT │     │  In-App Bell │
           └─────────────┘    └──────┬───────┘  └──────┬───────┘ └─────────────┘     └──────────────┘
                                     │                 │
                  ┌──────────────────┼─────────────────┼──────────────────────┐
                  │                  │      Apache Kafka (Event Bus)          │
                  │  ingestion.jobs.created ──► dispatch.* ──► *.completed    │
                  │                         jobs.lifecycle                    │
                  └──┬──────────┬──────────┬──────────┬──────────┬───────────┘
                     │          │          │          │          │
              ┌──────▼───┐ ┌───▼──────┐ ┌─▼────────┐│   ┌──────▼──────┐
              │Preprocess│ │STT Engine│ │ Language  ││   │ Diarization │
              │  :8084   │ │  :8085   │ │ Detection ││   │   :8088     │
              │  FFmpeg  │ │ Whisper  │ │  :8087    ││   │  Speaker ID │
              └──────────┘ └──────────┘ └──────────┘│   └─────────────┘
                                                    │
                                      ┌─────────────┤
                                      │             │
                               ┌──────▼──────┐ ┌───▼──────────┐
                               │ Translation │ │  Streaming   │
                               │   :8089     │ │  STT :8091   │
                               │  NLLB-200   │ │  WebSocket   │
                               └─────────────┘ └──────────────┘

           ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐
           │Billing   │  │Analytics │  │  Admin   │  │   TTS    │  │ Storage  │
           │ :8092    │  │  :8093   │  │  :8094   │  │  :8095   │  │  :9050   │
           │Usage/Plan│  │ Metrics  │  │ Flags/   │  │ OpenAI/  │  │  MinIO   │
           │ Quotas   │  │ Reports  │  │ Config   │  │  Piper   │  │  gRPC    │
           └──────────┘  └──────────┘  └──────────┘  └──────────┘  └──────────┘
```

## Services

| Service | Port | Protocol | Purpose |
|---------|------|----------|---------|
| Auth | 8081 | REST | JWT RS256 authentication, API keys, user/org management, RBAC |
| Ingestion | 8082 | REST | Audio upload, job creation, Kafka event publishing |
| Orchestrator | 8083 | REST + Kafka | Pipeline state machine, step dispatch, retry logic |
| Preprocessing | 8084 | Kafka | FFmpeg transcoding (16 kHz mono WAV), chunking (30m segments) |
| STT Engine | 8085 | Kafka | Speech-to-text via faster-whisper (OpenAI-compatible API) |
| Transcript | 8086 | REST + Kafka | Transcript CRUD, text editing, multi-format export |
| Language Detection | 8087 | Kafka | Auto-detect audio language via Whisper |
| Diarization | 8088 | Kafka | Speaker identification and segmentation |
| Translation | 8089 | Kafka | Transcript translation (NLLB-200 interface) |
| Notification | 8090 | REST + Kafka | Webhook delivery (HMAC-SHA256), in-app notification center |
| Streaming STT | 8091 | WebSocket | Real-time speech-to-text with partial results |
| Billing | 8092 | REST + Kafka | Usage tracking, quota enforcement, plan tiers |
| Analytics | 8093 | REST + Kafka | Pipeline metrics, step latency, error tracking |
| Admin | 8094 | REST | Feature flags, system config, tenant overview, health aggregation |
| TTS | 8095 | REST + Kafka | Text-to-speech synthesis (OpenAI, Piper, stub providers) |
| Storage | 9050 | gRPC | MinIO wrapper for S3-compatible object storage |

## Tech Stack

| Layer | Technologies |
|-------|-------------|
| **Backend** | Go 1.23, Gin, pgxpool (pgx v5), golang-migrate, Zap, OpenTelemetry |
| **Frontend** | Next.js 16, React 19, TypeScript, Tailwind CSS 4, shadcn/ui, Base UI, TanStack Query 5, Zustand, Recharts |
| **Infrastructure** | PostgreSQL 16, Redis 7, Apache Kafka 3.9 (KRaft), MinIO, NGINX Ingress |
| **ML/AI** | faster-whisper (STT), Piper (TTS), pyannote.audio (diarization), NLLB-200 (translation) |
| **Deployment** | Docker, Kind (Kubernetes), Kustomize, HPA, PDB |
| **CI/CD** | GitHub Actions (lint, test, Docker build) |

## Pipeline Presets

Three pipeline configurations control which processing steps run:

```
Quick:     Upload ──► Preprocessing ──► STT ──► Done

Standard:  Upload ──► Preprocessing ──► Language Detection ──► STT ──► Diarization ──► LLM Enrichment ──► Done

Full:      Upload ──► Preprocessing ──► Language Detection ──► STT ──► Diarization ──► Translation ──► LLM Enrichment ──► Done
```

## Event-Driven Architecture

The orchestrator dispatches work to services via Kafka topics and listens for completion events:

| Topic | Direction | Purpose |
|-------|-----------|---------|
| `ingestion.jobs.created` | Ingestion → Orchestrator | New job submitted |
| `dispatch.preprocessing` | Orchestrator → Preprocessing | Trigger audio transcoding |
| `dispatch.stt` | Orchestrator → STT Engine | Trigger transcription |
| `dispatch.langdetect` | Orchestrator → Language Detection | Trigger language identification |
| `dispatch.diarization` | Orchestrator → Diarization | Trigger speaker segmentation |
| `dispatch.translation` | Orchestrator → Translation | Trigger translation |
| `dispatch.tts` | Orchestrator → TTS | Trigger speech synthesis |
| `*.completed` / `*.failed` | Workers → Orchestrator | Step result (advances pipeline) |
| `jobs.lifecycle` | Orchestrator → Billing, Notification, Analytics | Job completed/failed/cancelled |

## Quick Start

### Prerequisites

| Tool | Version | Install |
|------|---------|---------|
| Go | 1.23+ | `brew install go` |
| Docker | 24+ | [docker.com](https://docs.docker.com/get-docker/) |
| Kind | 0.20+ | `brew install kind` |
| kubectl | 1.28+ | `brew install kubectl` |
| FFmpeg | 6+ | `brew install ffmpeg` |
| Node.js | 20+ | `brew install node` (frontend only) |

### Option A: Local Development (Docker Compose)

```bash
make setup                  # Generate JWT keys, start Postgres/Redis/Kafka/MinIO, run migrations
make run-auth               # Start auth service (port 8081) — repeat for each service
cd web && npm install && npm run dev   # Frontend on http://localhost:3000
make e2e-test               # Run E2E tests
```

### Option B: Kind Cluster (Kubernetes)

```bash
make kind-up                # Create 3-node Kind cluster (1 control-plane + 2 workers)
make kind-deploy            # Build all Docker images, load into Kind, deploy everything
make kind-status            # Verify all pods are Running
```

Open **http://localhost:30080** for the dashboard. Run `make e2e-test-kind` for E2E tests.

See [QUICK-START.md](QUICK-START.md) for detailed step-by-step instructions, manual curl walkthrough, and troubleshooting.

## Frontend

The Next.js dashboard provides a complete UI for all platform features:

| Route | Page |
|-------|------|
| `/dashboard` | Overview with recent jobs and stats |
| `/upload` | Audio file upload with pipeline selection |
| `/jobs` | Job list with status tracking |
| `/jobs/[id]` | Pipeline step-level progress viewer |
| `/transcripts` | Transcript list with search |
| `/transcripts/[id]` | Transcript editor with speaker labels |
| `/live` | Real-time streaming STT (microphone capture) |
| `/tts` | Text-to-speech playground (voice browser, audio player) |
| `/analytics` | Pipeline metrics, latency charts, error tracking |
| `/admin` | Feature flags, system health, tenant management |
| `/settings/profile` | User profile management |
| `/settings/api-keys` | API key creation and revocation |
| `/settings/members` | Organization member management (invite, roles) |
| `/settings/billing` | Usage charts, quota bars, plan management |
| `/settings/webhooks` | Webhook CRUD, delivery log viewer |

Notification bell in the topbar shows unread count badge with dropdown for recent notifications.

## API

Full OpenAPI 3.0.3 spec: [`docs/api/openapi.yaml`](docs/api/openapi.yaml)

### Example Walkthrough

```bash
# Set base URLs (Kind ports shown; use 8081/8082/8083/8086 for local dev)
AUTH=http://localhost:30081
INGEST=http://localhost:30082
ORCH=http://localhost:30083
TRANS=http://localhost:30086

# 1. Register
curl -s -X POST $AUTH/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Test1234!","full_name":"Test User","organization_name":"TestOrg"}'

# 2. Login — grab the access_token
TOKEN=$(curl -s -X POST $AUTH/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Test1234!"}' | \
  grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)

# 3. Create a test WAV (macOS)
say -o /tmp/test.aiff "Hello, this is a test of the speech to text pipeline."
ffmpeg -y -i /tmp/test.aiff -ar 16000 -ac 1 /tmp/test.wav 2>/dev/null

# 4. Upload audio
JOB=$(curl -s -X POST $INGEST/v1/audio/upload \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/tmp/test.wav" -F "language=en" -F "pipeline=quick")
JOB_ID=$(echo $JOB | grep -o '"job_id":"[^"]*"' | cut -d'"' -f4)

# 5. Poll pipeline status
curl -s $ORCH/v1/pipelines/$JOB_ID -H "Authorization: Bearer $TOKEN"

# 6. Get transcript
curl -s $TRANS/v1/transcripts/job/$JOB_ID -H "Authorization: Bearer $TOKEN"

# 7. Export as SRT (replace TRANSCRIPT_ID)
curl -s "$TRANS/v1/transcripts/TRANSCRIPT_ID/export?format=srt" \
  -H "Authorization: Bearer $TOKEN"
```

## Testing

```bash
# Unit tests (all packages and services)
make test

# E2E tests — local dev (ports 8081-8095)
make e2e-test

# E2E tests — Kind cluster (ports 30081-30095)
make e2e-test-kind

# Scale/load tests (100 parallel jobs, latency percentiles)
make e2e-scale
```

**Test coverage:** 80+ E2E tests covering auth flow, full pipeline execution, all enrichment services, webhook CRUD and delivery, streaming STT sessions, notification center, billing usage tracking, analytics reporting, admin operations, TTS synthesis, ingress routing, CORS, and scale tests up to 100 concurrent jobs.

## Project Structure

```
unifiedVoice/
├── web/                        # Next.js 16 frontend
├── pkg/                        # Shared Go libraries (config, database, kafka, auth, cache, health, observability)
├── proto/                      # Protobuf definitions + generated Go code
├── services/
│   ├── auth/                   # JWT auth, API keys, RBAC (port 8081)
│   ├── storage-svc/            # MinIO gRPC wrapper (port 9050)
│   ├── ingestion/              # Audio upload, job creation (port 8082)
│   ├── orchestrator/           # Pipeline state machine (port 8083)
│   ├── preprocessing/          # FFmpeg transcoding + chunking (port 8084)
│   ├── stt-engine/             # Whisper STT inference (port 8085)
│   ├── transcript/             # Transcript CRUD + export (port 8086)
│   ├── langdetect/             # Language detection (port 8087)
│   ├── diarization/            # Speaker diarization (port 8088)
│   ├── translation/            # Transcript translation (port 8089)
│   ├── notification/           # Webhooks + in-app notifications (port 8090)
│   ├── streaming-stt/          # Real-time WebSocket STT (port 8091)
│   ├── billing/                # Usage tracking + quotas (port 8092)
│   ├── analytics/              # Pipeline metrics + reporting (port 8093)
│   ├── admin/                  # Feature flags + system config (port 8094)
│   └── tts/                    # Text-to-speech synthesis (port 8095)
├── migrations/                 # Per-service SQL migrations (12 databases)
├── deployments/
│   ├── kind/                   # Kind cluster config (3 nodes)
│   └── k8s/                    # Kubernetes manifests (Kustomize)
│       ├── base/               # Deployments, Services, ConfigMaps, HPA, PDB
│       ├── infra/              # PostgreSQL, Redis, Kafka, MinIO, Whisper, OTEL Collector
│       └── ingress/            # NGINX Ingress rules per service
├── tests/e2e/                  # 80+ E2E and scale tests
├── scripts/                    # setup-dev.sh, kind-deploy.sh, seed.sh
├── docs/
│   ├── api/openapi.yaml        # OpenAPI 3.0.3 spec
│   ├── FEATURE-STATUS.md       # Feature completion tracking
│   └── POST-MVP-ROADMAP.md     # Roadmap and tech debt
├── .github/workflows/ci.yaml  # GitHub Actions CI pipeline
├── docker-compose.yaml         # Local dev infrastructure
├── Makefile                    # All build/run/deploy/test targets
└── QUICK-START.md              # Detailed setup guide
```

## CI/CD

GitHub Actions pipeline (`.github/workflows/ci.yaml`):

1. **go-lint-test** — `go vet` + `go test -race` across all packages and services
2. **web-build** — `npm ci` + `npm run lint` + `npm run build`
3. **docker-build** — Matrix build of all 16 service Docker images (depends on steps 1 & 2)

## Database Architecture

Each service owns its database — no shared tables, no cross-service joins:

| Database | Service | Key Tables |
|----------|---------|------------|
| unifiedvoice_auth | Auth | users, organizations, api_keys |
| unifiedvoice_ingestion | Ingestion | jobs |
| unifiedvoice_orchestrator | Orchestrator | pipelines, pipeline_steps |
| unifiedvoice_transcript | Transcript | transcripts |
| unifiedvoice_notification | Notification | webhook_registrations, webhook_deliveries, notifications |
| unifiedvoice_diarization | Diarization | diarization_results |
| unifiedvoice_translation | Translation | translations |
| unifiedvoice_streaming | Streaming STT | streaming_sessions |
| unifiedvoice_billing | Billing | usage_records, plans, quotas |
| unifiedvoice_analytics | Analytics | pipeline_stats, step_stats |
| unifiedvoice_admin | Admin | feature_flags, system_configs |
| unifiedvoice_tts | TTS | tts_requests |

Migrations managed with [golang-migrate](https://github.com/golang-migrate/migrate). Run `make migrate` to apply all pending migrations.

## Makefile Reference

| Target | Description |
|--------|-------------|
| `make setup` | Generate JWT keys, start Docker Compose, run migrations |
| `make dev` / `make dev-down` | Start / stop Docker Compose infrastructure |
| `make run-<service>` | Run a service locally (auth, ingestion, orchestrator, etc.) |
| `make build` | Build all service binaries to `bin/` |
| `make test` | Run unit tests for all packages and services |
| `make e2e-test` | E2E tests against local services |
| `make e2e-test-kind` | E2E tests against Kind cluster |
| `make e2e-scale` | Scale/load tests (600s timeout) |
| `make lint` | Run golangci-lint |
| `make proto` | Regenerate protobuf Go code |
| `make docker-build-all` | Build Docker images for all services + web |
| `make kind-up` / `make kind-down` | Create / delete Kind cluster |
| `make kind-deploy` | Build + load + deploy everything to Kind |
| `make kind-status` | Show pod and service status |
| `make kind-logs SVC=<name>` | Tail logs for a service in Kind |
| `make seed` | Create demo user and upload sample audio |
| `make migrate` | Run database migrations |
| `make clean` | Remove build artifacts |

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on how to get started.

## License

Licensed under the [Apache License, Version 2.0](LICENSE). See the [LICENSE](LICENSE) file for details.
