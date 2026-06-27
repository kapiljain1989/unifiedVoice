# UnifiedVoice — Quick Start Guide

Batch STT pipeline: upload audio → preprocess → detect language → transcribe (Whisper) → diarize speakers → translate → view/edit/export transcript. Plus webhook notifications and real-time streaming transcription.

## Prerequisites

| Tool | Version | Install |
|------|---------|---------|
| Go | 1.23+ | `brew install go` |
| Docker | 24+ | [docker.com](https://docs.docker.com/get-docker/) |
| Kind | 0.20+ | `brew install kind` |
| kubectl | 1.28+ | `brew install kubectl` |
| FFmpeg | 6+ | `brew install ffmpeg` |
| protoc | 3+ | `brew install protobuf` (only if regenerating protos) |

## Repository Structure

```
unifiedVoice/
├── web/                    # Next.js frontend (port 3000 / NodePort 30080)
├── pkg/                    # Shared Go libraries (config, database, kafka, auth, etc.)
├── proto/                  # Protobuf definitions + generated Go code
├── services/
│   ├── auth/               # JWT auth, user registration, RBAC (port 8081)
│   ├── storage-svc/        # MinIO gRPC wrapper (port 9050)
│   ├── ingestion/          # Audio upload, job creation (port 8082)
│   ├── orchestrator/       # Pipeline state machine (port 8083)
│   ├── preprocessing/      # FFmpeg transcoding + chunking (port 8084)
│   ├── stt-engine/         # Whisper STT provider (port 8085)
│   ├── transcript/         # Transcript CRUD + export (port 8086)
│   ├── langdetect/         # Language detection via Whisper (port 8087)
│   ├── diarization/        # Speaker diarization (port 8088)
│   ├── translation/        # Transcript translation (port 8089)
│   ├── notification/       # Webhook notifications (port 8090)
│   └── streaming-stt/      # Real-time WebSocket STT (port 8091)
├── migrations/             # Per-service SQL migrations
├── deployments/
│   ├── kind/               # Kind cluster config
│   └── k8s/                # Kubernetes manifests (Kustomize)
├── tests/e2e/              # End-to-end integration tests
├── scripts/                # Setup, deploy, and seed scripts
├── docker-compose.yaml     # Local dev infrastructure
└── Makefile                # All build/run/deploy targets
```

## Option A: Local Development (Docker Compose)

Runs infrastructure in Docker, services natively on macOS.

### 1. Initial Setup

```bash
make setup
```

This generates JWT keys (`.keys/`), starts Docker Compose (PostgreSQL, Redis, Kafka, MinIO), and runs database migrations.

### 2. Start Services

Open terminal tabs/panes and run one service each:

```bash
# Core services (required)
make run-auth           # Terminal 1  — port 8081
make run-storage        # Terminal 2  — port 9050
make run-ingestion      # Terminal 3  — port 8082
make run-orchestrator   # Terminal 4  — port 8083
make run-preprocessing  # Terminal 5  — port 8084
make run-stt-engine     # Terminal 6  — port 8085
make run-transcript     # Terminal 7  — port 8086

# Enrichment services (optional, needed for standard/full pipelines)
make run-langdetect     # Terminal 8  — port 8087
make run-diarization    # Terminal 9  — port 8088
make run-translation    # Terminal 10 — port 8089
make run-notification   # Terminal 11 — port 8090
make run-streaming-stt  # Terminal 12 — port 8091
```

**Note:** STT Engine requires a running Whisper server. If you have faster-whisper locally:
```bash
# Whisper should be accessible at localhost:8000
# The stt-engine config points to http://localhost:8000/v1
```

### 3. Verify

```bash
curl http://localhost:8081/healthz   # Auth         — {"status":"UP"}
curl http://localhost:8082/healthz   # Ingestion    — {"status":"UP"}
curl http://localhost:8083/healthz   # Orchestrator — {"status":"UP"}
curl http://localhost:8086/healthz   # Transcript   — {"status":"UP"}
curl http://localhost:8087/healthz   # LangDetect   — {"status":"UP"}
curl http://localhost:8088/healthz   # Diarization  — {"status":"UP"}
curl http://localhost:8089/healthz   # Translation  — {"status":"UP"}
curl http://localhost:8090/healthz   # Notification — {"status":"UP"}
curl http://localhost:8091/healthz   # Streaming    — {"status":"UP"}
```

### 4. Start Frontend (Optional)

```bash
cd web && npm install && npm run dev    # http://localhost:3000
```

### 5. Run E2E Tests (Local)

```bash
make e2e-test
```

### 6. Stop

```bash
make dev-down   # Stops Docker Compose infrastructure
```

## Option B: Kind Cluster (Kubernetes)

Runs everything in a local Kubernetes cluster — all 7 services + infrastructure + Whisper.

### 1. Create Cluster and Deploy

```bash
make kind-up        # Creates 3-node Kind cluster
make kind-deploy    # Builds Docker images, loads into Kind, deploys all manifests
```

This single command:
- Builds all 12 service Docker images
- Loads images into the Kind cluster
- Creates namespace, ConfigMaps, Secrets (JWT keys)
- Deploys PostgreSQL, Redis, Kafka, MinIO, Whisper
- Deploys all 12 application services with init containers for startup ordering

### 2. Verify

```bash
make kind-status
```

Expected: 18 pods all `Running` with `1/1` ready (12 application + 5 infra + 1 web).

```bash
curl http://localhost:30080/api/health # Web UI
curl http://localhost:30081/healthz    # Auth
curl http://localhost:30082/healthz    # Ingestion
curl http://localhost:30083/healthz    # Orchestrator
curl http://localhost:30086/healthz    # Transcript
curl http://localhost:30090/healthz    # Notification
curl http://localhost:30091/healthz    # Streaming STT
```

Open **http://localhost:30080** in a browser to access the UI.

### 3. Run E2E Tests (Kind)

```bash
make e2e-test-kind
```

### 4. Seed Demo Data

```bash
AUTH_URL=http://localhost:30081 INGESTION_URL=http://localhost:30082 make seed
```

Creates a demo user (`demo@unifiedvoice.dev` / `Demo1234!`) and uploads a sample audio file.

### 5. Tear Down

```bash
make kind-down
```

## Manual E2E Walkthrough

Test the full pipeline with curl (works for both local and Kind — adjust ports accordingly).

```bash
# Kind cluster ports: 30081/30082/30083/30086
# Local dev ports:    8081/8082/8083/8086
AUTH=http://localhost:30081
INGEST=http://localhost:30082
ORCH=http://localhost:30083
TRANS=http://localhost:30086

# 1. Register
curl -s -X POST $AUTH/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Test1234!","full_name":"Test User","organization_name":"TestOrg"}'

# 2. Login
TOKEN=$(curl -s -X POST $AUTH/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Test1234!"}' | \
  grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)

# 3. Create a test WAV file (macOS)
say -o /tmp/test.aiff "Hello world, this is a test of the speech to text pipeline."
ffmpeg -y -i /tmp/test.aiff -ar 16000 -ac 1 /tmp/test.wav 2>/dev/null

# 4. Upload audio
curl -s -X POST $INGEST/v1/audio/upload \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/tmp/test.wav" \
  -F "language=en" \
  -F "pipeline=quick"
# Note the job_id from the response

# 5. Poll pipeline status (replace JOB_ID)
curl -s $ORCH/v1/pipelines/JOB_ID -H "Authorization: Bearer $TOKEN"
# Wait until status: "completed", progress_percent: 100

# 6. Get transcript
curl -s $TRANS/v1/transcripts/job/JOB_ID -H "Authorization: Bearer $TOKEN"

# 7. Export as SRT (replace TRANSCRIPT_ID from step 6)
curl -s "$TRANS/v1/transcripts/TRANSCRIPT_ID/export?format=srt" \
  -H "Authorization: Bearer $TOKEN"
```

## Makefile Reference

| Target | Description |
|--------|-------------|
| `make setup` | Generate JWT keys, start Docker Compose, run migrations |
| `make dev` | Start Docker Compose infrastructure only |
| `make dev-down` | Stop Docker Compose |
| `make run-<service>` | Run a service locally (auth, storage, ingestion, orchestrator, preprocessing, stt-engine, transcript, langdetect, diarization, translation, notification, streaming-stt) |
| `make build` | Build all service binaries to `bin/` |
| `make test` | Run unit tests for all packages and services |
| `make e2e-test` | Run E2E tests against local services (ports 8081-8086) |
| `make e2e-test-kind` | Run E2E tests against Kind cluster (ports 30081-30086) |
| `make lint` | Run golangci-lint |
| `make proto` | Regenerate protobuf Go code |
| `make docker-build-all` | Build Docker images for all 12 services |
| `make kind-up` | Create Kind cluster |
| `make kind-down` | Delete Kind cluster |
| `make kind-deploy` | Build images + load + deploy to Kind |
| `make kind-status` | Show pod/service status in Kind |
| `make kind-logs SVC=<name>` | Tail logs for a service in Kind |
| `make seed` | Seed demo user and sample audio |
| `make migrate` | Run database migrations (local dev) |
| `make clean` | Remove build artifacts |

## Service Ports

| Service | Local Dev | Kind NodePort |
|---------|-----------|---------------|
| Auth | 8081 | 30081 |
| Ingestion | 8082 | 30082 |
| Orchestrator | 8083 | 30083 |
| Transcript | 8086 | 30086 |
| Notification | 8090 | 30090 |
| Streaming STT | 8091 | 30091 |
| Storage (gRPC) | 9050 | ClusterIP only |
| Preprocessing | 8084 | ClusterIP only |
| STT Engine | 8085 | ClusterIP only |
| Language Detection | 8087 | ClusterIP only |
| Diarization | 8088 | ClusterIP only |
| Translation | 8089 | ClusterIP only |
| Web UI | 3000 | 30080 |

## Troubleshooting

**Pods in CrashLoopBackOff**: Check logs with `make kind-logs SVC=auth`. Usually means infrastructure (Postgres/Kafka) wasn't ready — the init containers should prevent this, but if it happens, restart the affected deployment:
```bash
kubectl -n unifiedvoice rollout restart deployment/<service-name>
```

**Pipeline stuck at a step**: Check the consumer service logs. If a consumer lost its Kafka connection during startup, restart it:
```bash
kubectl -n unifiedvoice rollout restart deployment/preprocessing
kubectl -n unifiedvoice rollout restart deployment/stt-engine
```

**Database migration errors**: If you see "dirty" migration state, clear it:
```bash
kubectl -n unifiedvoice exec postgres-0 -- psql -U unifiedvoice -d unifiedvoice_<service> \
  -c "DELETE FROM schema_migrations;"
kubectl -n unifiedvoice rollout restart deployment/<service>
```

**Port already in use (local dev)**: Kill the process using the port:
```bash
lsof -i :8081 -t | xargs kill
```
