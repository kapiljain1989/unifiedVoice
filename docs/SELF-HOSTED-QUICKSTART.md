# Self-Hosted Quick Start

Get UnifiedVoice running in 15 minutes on your own infrastructure. Choose your preferred deployment method below.

---

## Prerequisites

- **Docker & Docker Compose** (for single-server option)
- **OR Kubernetes cluster + kubectl + helm** (for K8s option)
- **4+ CPU cores, 8GB+ RAM** (minimal setup)
- **Internet access** (for pulling base images)

---

## Quick Start: Single Server (Docker Compose)

Fastest path to a working system on one machine.

### Step 1: Clone and Initialize

```bash
git clone https://github.com/unifiedvoice/unifiedvoice.git
cd unifiedvoice

# Generate JWT keys, start infrastructure, run migrations
make setup
```

This creates:
- `.keys/jwt-private.pem` and `.jwt-public.pem` (authentication)
- PostgreSQL database with all schemas
- Redis cache
- MinIO S3-compatible storage

### Step 2: Start Infrastructure

```bash
# Streaming only (default)
make dev

# OR with batch pipeline support
make dev-full
```

Check everything is running:
```bash
docker compose ps
```

You should see: postgres (healthy), redis (healthy), minio (healthy), optionally kafka.

### Step 3: Start Backend Services

In separate terminal windows:

```bash
make run-auth          # Required
make run-ingestion     # Required for job submission
make run-orchestrator  # Required if using batch
make run-streaming-stt # For real-time transcription
make run-tts           # For text-to-speech
make run-agent-engine  # For voice agents
```

Minimal setup: `auth`, `ingestion`, `streaming-stt`, `agent-engine`.

### Step 4: Start Frontend

```bash
cd web
npm install
npm run dev
```

Access at **http://localhost:3000**

### Step 5: Create Account and Test

1. Register a new account (sign-up page)
2. Create an API key (Settings → API Keys)
3. Upload audio via web UI or API:

```bash
curl -X POST http://localhost:8082/v1/jobs \
  -H "Authorization: Bearer <your-api-key>" \
  -H "Content-Type: multipart/form-data" \
  -F "file=@audio.wav"
```

### Enable Batch Processing (Optional)

If you started with `make dev`, enable batch pipeline:

```bash
# Stop current infrastructure
make dev-down

# Start with batch support
make dev-full

# Start batch workers
make run-orchestrator
make run-preprocessing
make run-stt-engine
make run-langdetect
make run-diarization
make run-translation
```

Now you can upload large audio files for asynchronous processing via the ingestion API.

### Enable Indic Language Support (Optional)

Deploy AI4Bharat's open-source Indian language models for STT and TTS. No API keys needed — runs entirely on your hardware.

**Supported:** Hindi, Bengali, Tamil, Telugu, Kannada, Malayalam, Marathi, Gujarati, Punjabi + 13 more (STT).

```bash
# Docker Compose
make dev-indic

# Kubernetes
kubectl apply -k deployments/k8s/overlays/dev
# Or with Helm:
helm upgrade unifiedvoice deployments/helm/unifiedvoice \
  --set infra.indicSTT.enabled=true \
  --set infra.indicTTS.enabled=true
```

When enabled, streaming-stt and tts services automatically switch to use the Indic models as default provider.

**GPU acceleration** (recommended for production):

```bash
# Build GPU images
make docker-build-indic-stt-gpu
make docker-build-indic-tts-gpu

# Enable GPU in Helm
helm upgrade unifiedvoice deployments/helm/unifiedvoice \
  --set infra.indicSTT.enabled=true \
  --set infra.indicSTT.gpu=true \
  --set infra.indicTTS.enabled=true \
  --set infra.indicTTS.gpu=true
```

**Verify:** `curl http://localhost:8200/health` should return `{"status":"ok","device":"cuda","runtime":"onnx"}`.

### Stopping

```bash
make dev-down    # Stops all infrastructure
# Services running via 'make run-*' stop when you Ctrl+C them
```

---

## Quick Start: Kubernetes

For self-hosted Kubernetes clusters.

### Step 1: Connect to Your Cluster

```bash
# Verify cluster access
kubectl cluster-info
kubectl get nodes
```

### Step 2: Deploy Streaming Only (Default)

```bash
# Clone and navigate
git clone https://github.com/unifiedvoice/unifiedvoice.git
cd unifiedvoice

# Deploy
kubectl apply -k deployments/k8s/overlays/streaming

# Wait for pods to be ready
kubectl get pods -n unifiedvoice
# Should see: auth, ingestion, streaming-stt, tts, agent-engine all Running

# Check logs
kubectl logs -n unifiedvoice -l app=auth
```

### Step 3: Deploy Full Pipeline (with Batch)

If you need batch job processing:

```bash
kubectl apply -k deployments/k8s/overlays/full

# Wait for all pods including orchestrator, preprocessing, stt-engine
kubectl get pods -n unifiedvoice
```

### Step 4: Access Services

Port-forward to access:

```bash
# API endpoints
kubectl port-forward svc/auth 8081:8081 -n unifiedvoice &
kubectl port-forward svc/ingestion 8082:8082 -n unifiedvoice &
kubectl port-forward svc/streaming-stt 8091:8091 -n unifiedvoice &

# Web UI (if enabled)
kubectl port-forward svc/web 3000:3000 -n unifiedvoice &

# Access
# API: http://localhost:8081, http://localhost:8082, etc.
# Web: http://localhost:3000
```

### Step 5: Create Account and Test

Same as Docker Compose (Step 5 above).

### Enable/Disable Batch at Runtime

No redeployment needed:

```bash
# Enable batch STT
kubectl exec -it deploy/admin -n unifiedvoice -- curl -X POST \
  http://admin:8094/internal/v1/admin/flags \
  -H 'Content-Type: application/json' \
  -d '{"key":"batch_stt_enabled","enabled":true}'

# Disable batch diarization
kubectl exec -it deploy/admin -n unifiedvoice -- curl -X POST \
  http://admin:8094/internal/v1/admin/flags \
  -H 'Content-Type: application/json' \
  -d '{"key":"batch_diarization_enabled","enabled":false}'
```

Or use Helm:

```bash
helm upgrade unifiedvoice deployments/helm/unifiedvoice \
  --namespace unifiedvoice \
  --set featureFlags.batchSttEnabled=true
```

---

## Architecture Overview

### Streaming (Always On)

Real-time transcription and speech synthesis via WebSocket:

```
Client → voice-gateway (SIP/WebRTC)
       → streaming-stt (live transcription)
       → agent-engine (voice bot responses)
       → tts (speech synthesis)
       → Client
```

No job queue, millisecond latency.

### Batch (Optional)

Upload-based transcription and enrichment:

```
Client → ingestion (upload)
      → orchestrator (pipeline control)
      → preprocessing (audio normalization)
      → stt-engine (transcription)
      → langdetect (language detection)
      → diarization (speaker identification)
      → translation (optional)
      → transcript (results storage)
      → Client (webhook notification)
```

Via Kafka message queue, designed for throughput.

### Always-On Services

Regardless of batch mode:

| Service | Purpose |
|---------|---------|
| **auth** | User authentication, JWT tokens, RBAC |
| **ingestion** | Job submission and file upload |
| **storage** | S3-compatible file storage (MinIO locally) |
| **transcript** | Transcript storage and retrieval |
| **notification** | Webhook callbacks on job completion |
| **billing** | Usage tracking, quotas |
| **analytics** | Event logging and dashboards |
| **admin** | Configuration, feature flags, diagnostics |

---

## Configuration

All services read configuration from environment variables and YAML files.

### Environment Variable Overrides

Service name prefix in UPPERCASE_WITH_UNDERSCORES:

```bash
# For auth service
AUTH_SERVER_PORT=9000 make run-auth

# For streaming-stt service
STREAMING_STT_KAFKA_DISABLED=true make run-streaming-stt

# For Kubernetes (set in values.yaml or helm --set)
helm install unifiedvoice deployments/helm/unifiedvoice \
  --set core.auth.replicas=2 \
  --set infra.postgres.storage=100Gi
```

### Scaling

Adjust replicas based on load:

**Helm**:
```bash
helm upgrade unifiedvoice deployments/helm/unifiedvoice \
  --set streaming.stt.replicas=5  # 5 concurrent stream workers
```

**Kustomize**:
```bash
# Edit deployments/k8s/overlays/streaming/kustomization.yaml
# Change replicas for each service
```

---

## Database Management

### View Data

Connect to PostgreSQL:

```bash
# Docker Compose
docker compose exec postgres psql -U unifiedvoice -d unifiedvoice_auth

# Kubernetes
kubectl exec -it postgres-0 -n unifiedvoice -- \
  psql -U unifiedvoice -d unifiedvoice_auth
```

### Backup

```bash
# Docker Compose
docker compose exec postgres pg_dump -U unifiedvoice unifiedvoice_auth > backup.sql

# Kubernetes
kubectl exec -it postgres-0 -n unifiedvoice -- \
  pg_dump -U unifiedvoice unifiedvoice_auth > backup.sql
```

### Restore

```bash
# Docker Compose
cat backup.sql | docker compose exec -T postgres psql -U unifiedvoice unifiedvoice_auth

# Kubernetes
cat backup.sql | kubectl exec -i postgres-0 -n unifiedvoice -- \
  psql -U unifiedvoice unifiedvoice_auth
```

---

## Monitoring

### Health Checks

All services expose `/healthz`:

```bash
curl http://localhost:8081/healthz   # auth
curl http://localhost:8082/healthz   # ingestion
curl http://localhost:8091/healthz   # streaming-stt
```

Response indicates database, cache, and Kafka health.

### Logs

```bash
# Docker Compose
docker compose logs -f auth
docker compose logs -f ingestion

# Kubernetes
kubectl logs -f -n unifiedvoice -l app=auth
kubectl logs -f -n unifiedvoice -l app=orchestrator
```

### Metrics

Prometheus metrics at `/metrics`:

```bash
curl http://localhost:8081/metrics | grep request_duration
```

---

## Common Issues

### "Connection refused" to Postgres

**Docker Compose**: Run `docker compose ps` to verify postgres is healthy.

**Kubernetes**: Run `kubectl get pods -n unifiedvoice` and check postgres pod status.

### "Kafka connection failed"

Only if you enabled batch with `make dev-full` or full overlay. Verify Kafka is running:

```bash
docker compose ps kafka       # Docker
kubectl get pods -n unifiedvoice | grep kafka  # K8s
```

### "JWT key not found"

Run `make setup` to generate keys in `.keys/` directory.

### Services hang on startup

Check database readiness:

```bash
# Docker Compose
docker compose logs postgres

# Kubernetes
kubectl logs -n unifiedvoice postgres-0
```

All services wait for database before starting.

### High memory usage

Reduce replicas or increase container memory:

```bash
# Kubernetes: edit values or use helm --set
helm upgrade unifiedvoice deployments/helm/unifiedvoice \
  --set streaming.stt.replicas=1  # Reduce from default
```

---

## Next Steps

### Administration

- **Feature flags**: POST to `admin:8094/internal/v1/admin/flags`
- **Billing & quotas**: Access via `billing:8092` or web UI
- **User management**: Web UI → Settings or `auth` API
- **Webhooks**: Configure in Settings for job completion callbacks

### Customization

- **TTS voice**: Change in `tts` service config (supports Piper + custom)
- **STT model**: Change in `stt-engine` service config (supports Whisper variants)
- **Agent responses**: Edit RAGFlow knowledge base (if using agent-engine)

### Production Hardening

1. **Generate new JWT keys** (don't use `make setup` keys)
2. **Set strong database passwords** (don't use `dev_password`)
3. **Enable TLS** for all service-to-service communication
4. **Set resource limits** (CPU, memory) in Kubernetes
5. **Configure persistent backups** (PostgreSQL pg_dump)
6. **Enable authentication** on Redis and MinIO
7. **Set up monitoring** (Prometheus + Grafana)
8. **Enable audit logging** in admin service

### Documentation

- **Full Deployment Guide**: See `docs/DEPLOYMENT-GUIDE.md`
- **Architecture**: See `docs/TECHNICAL-ARCHITECTURE.md`
- **API Reference**: See `docs/api/`
- **Service Development**: See `services/<name>/README.md`

---

## Support

For issues or questions:

1. Check logs: `docker compose logs <service>` or `kubectl logs`
2. Verify health: `curl http://localhost:<port>/healthz`
3. Review configuration: Check environment variables and YAML configs
4. See full guide: `docs/DEPLOYMENT-GUIDE.md` for detailed troubleshooting

---

**You're ready to go!** Start with Step 1 in your chosen deployment method (Docker Compose or Kubernetes). Most users are streaming-ready in under 15 minutes.
