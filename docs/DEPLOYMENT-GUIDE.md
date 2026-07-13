# UnifiedVoice Deployment Guide

This guide covers all deployment modes for UnifiedVoice: local development, Kubernetes (Kind and self-hosted), and cloud environments. The platform defaults to **streaming-only mode** with optional **batch pipeline** support.

## Prerequisites

### System Requirements

| Mode | CPU | RAM | Storage | Notes |
|------|-----|-----|---------|-------|
| Docker Compose (streaming) | 2+ cores | 4GB | 20GB | Single machine, no batch |
| Docker Compose (full) | 4+ cores | 8GB | 50GB | With Kafka for batch pipeline |
| Kind K8s | 4+ cores | 8GB | 50GB | Local K8s cluster, dev/testing |
| Production K8s | 8+ cores | 16GB | 100GB+ | Self-hosted or cloud |

### Required Tools

- **Docker** 20.10+ and **Docker Compose** 2.0+
- **kubectl** 1.24+ (for Kubernetes deployments)
- **helm** 3.10+ (for production deployments)
- **kind** 0.20+ (for local K8s development)
- **migrate** (for database migrations): `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`
- **Go** 1.23+ (for running services locally during development)

### Network & DNS

- For Kind/K8s: cluster with outbound internet access for pulling images
- For production: firewall rules allowing service-to-service communication
- JWT keys must be generated and stored securely (never committed)

---

## Deployment Modes

### Mode 1: Docker Compose (Local Development)

Docker Compose is the fastest way to get started on a single machine. It runs all infrastructure services (Postgres, Redis, MinIO) and optionally Kafka for batch processing.

#### Streaming Only (Default)

```bash
# Initialize environment (first time only)
make setup

# Start infrastructure
make dev

# In another terminal, run individual services
make run-auth
make run-ingestion
make run-orchestrator
# ... etc

# Start frontend
cd web && npm install && npm run dev

# Access UI at http://localhost:3000
```

**What runs**:
- PostgreSQL 16 (localhost:5433)
- Redis 7 (localhost:6380)
- MinIO (localhost:9000, console at 9001)
- Elasticsearch (localhost:9200)

**Services** (run via `make run-<service>`):
- Core: auth, ingestion, transcript, notification, billing, analytics, admin, storage
- Streaming: streaming-stt, tts, agent-engine, voice-gateway
- Optional: llm-enrichment

#### Full Pipeline (with Batch)

```bash
# Start infrastructure with Kafka
make dev-full

# Run orchestrator and workers
make run-orchestrator
make run-preprocessing
make run-stt-engine
make run-langdetect
make run-diarization
make run-translation

# Plus core and streaming services as above
```

**Additional services**:
- Kafka 3.9 KRaft (localhost:9094)

**Database migration**:
```bash
make migrate      # Apply pending migrations
make migrate-down # Rollback 1 step per service
```

#### Stopping Services

```bash
make dev-down     # Stops all infrastructure (with or without batch)
```

---

### Mode 2: Kind (Local Kubernetes Development)

Kind provides a local Kubernetes cluster for testing deployments before production.

#### Create Cluster

```bash
# Create 3-node cluster
make kind-up

# Check cluster status
make kind-status
kubectl get pods -n unifiedvoice

# View logs for a service
make kind-logs SVC=auth
```

#### Deploy Streaming Only

```bash
make kind-deploy-streaming
```

This builds all Docker images, loads them into the cluster, and deploys the streaming pipeline.

#### Deploy Full Pipeline

```bash
make kind-deploy
```

Includes batch services and Kafka topic setup.

#### Run E2E Tests

```bash
# Tests against Kind cluster (sets up port-forwards automatically)
make kind-test

# Scale tests (100 concurrent jobs)
make kind-test-scale
```

Port-forwards are set up for all services, allowing local testing at `http://localhost:<port>`.

#### Cleanup

```bash
make kind-down    # Deletes the Kind cluster
```

---

### Mode 3: Production Kubernetes (Self-Hosted)

For self-hosted Kubernetes clusters (on-premises or cloud VMs).

#### Streaming Only (Default)

```bash
# Prerequisites: kubectl configured, cluster ready
kubectl get nodes  # Verify cluster access

# Deploy streaming pipeline
make k8s-deploy

# Check deployment
kubectl get pods -n unifiedvoice
kubectl logs -n unifiedvoice -l app=auth
```

#### Full Pipeline (with Batch)

```bash
make k8s-deploy-full

# Verify Kafka is running
kubectl get pods -n unifiedvoice | grep kafka
```

#### Overlay Selection

Deployments use Kustomize overlays in `deployments/k8s/overlays/`:

| Overlay | Purpose | Infra | Batch | Notes |
|---------|---------|-------|-------|-------|
| `streaming` | Default production | Postgres, Redis, MinIO | Disabled | Lean, no Kafka |
| `full` | Full batch pipeline | Postgres, Redis, MinIO, Kafka | Enabled | For upload → transcribe workflows |
| `cloud` | SaaS / managed infra | External services | Optional | Assumes external Postgres/Redis |
| `dev` | Development in K8s | All included | Disabled | For testing, not production |
| `gpu` | GPU-enabled STT/TTS | All included | Optional | For GPU acceleration |

#### Indic Language Models (Optional)

Deploy AI4Bharat's Indic Conformer STT and Indic TTS as local inference servers. These become the default STT/TTS providers when enabled — no external API keys needed for Indian language support.

```bash
# Docker Compose (local dev)
make dev-indic

# Kubernetes (Helm values)
helm install unifiedvoice deployments/helm/unifiedvoice \
  --set infra.indicSTT.enabled=true \
  --set infra.indicTTS.enabled=true

# With GPU acceleration
helm install unifiedvoice deployments/helm/unifiedvoice \
  --set infra.indicSTT.enabled=true \
  --set infra.indicSTT.gpu=true \
  --set infra.indicSTT.device=cuda \
  --set infra.indicTTS.enabled=true \
  --set infra.indicTTS.gpu=true \
  --set infra.indicTTS.device=cuda
```

| Service | Port | Model | Languages | Resources (CPU) | Resources (GPU) |
|---------|------|-------|-----------|-----------------|-----------------|
| `indic-stt` | 8200 | indic-conformer-600m-multilingual | 22 Indian languages | 2-6Gi RAM, 1-4 CPU | + 1 NVIDIA GPU (~2Gi VRAM) |
| `indic-tts` | 8201 | FastPitch + HiFi-GAN | hi, bn, ta, te, kn, ml, mr, gu, pa | 1-4Gi RAM, 0.5-2 CPU | + 1 NVIDIA GPU |

Both servers support ONNX Runtime acceleration (`USE_ONNX=true` by default) and auto-detect the best compute backend (CUDA → MPS → CPU). Prometheus metrics available at `/metrics`.

#### Helm Deployment (Alternative to Kustomize)

```bash
# Validate Helm chart
helm lint deployments/helm/unifiedvoice

# Template to see generated manifests
helm template unifiedvoice deployments/helm/unifiedvoice

# Install streaming
helm install unifiedvoice deployments/helm/unifiedvoice \
  --namespace unifiedvoice \
  --create-namespace \
  -f deployments/helm/unifiedvoice/values.yaml

# Install full pipeline
helm install unifiedvoice deployments/helm/unifiedvoice \
  --namespace unifiedvoice \
  --create-namespace \
  -f deployments/helm/unifiedvoice/values-full.yaml

# Upgrade after changes
helm upgrade unifiedvoice deployments/helm/unifiedvoice \
  --namespace unifiedvoice
```

---

### Mode 4: Cloud / Managed Infrastructure

For cloud environments with managed databases and services.

```bash
# Deploy with cloud overlay (external Postgres/Redis)
kubectl apply -k deployments/k8s/overlays/cloud

# Or via Helm
helm install unifiedvoice deployments/helm/unifiedvoice \
  --namespace unifiedvoice \
  --create-namespace \
  -f deployments/helm/unifiedvoice/values-cloud.yaml \
  --set infra.postgres.external.host=your-rds-endpoint \
  --set infra.postgres.external.user=your-user \
  --set infra.postgres.external.password=your-password
```

---

## Batch Pipeline Control

The batch pipeline can be enabled/disabled at three levels, giving operators flexibility:

### Level 1: Infrastructure (Helm/Kustomize)

**Most radical**: Don't deploy Kafka infrastructure at all.

**Helm** (`values.yaml`):
```yaml
infra:
  kafka:
    enabled: false  # Kafka never runs
```

**Kustomize** (streaming overlay): Kafka not included in templates.

**Cost**: No Kafka container → lower resource usage.

### Level 2: Deployment (Service Config)

**Intermediate**: Deploy services but skip Kafka connection.

In each service's config, set:
```yaml
kafka:
  disabled: true   # Service deployed, Kafka connection skipped
```

Services run normally for streaming, but won't produce/consume Kafka events.

**Cost**: Service runs, Kafka unused.

### Level 3: Runtime (Feature Flags)

**Least radical**: Use admin API to toggle batch features on/off without redeployment.

```bash
# Enable batch STT
curl -X POST http://admin:8094/internal/v1/admin/flags \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <admin-token>' \
  -d '{
    "key": "batch_stt_enabled",
    "enabled": true
  }'

# Disable batch diarization
curl -X POST http://admin:8094/internal/v1/admin/flags \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <admin-token>' \
  -d '{
    "key": "batch_diarization_enabled",
    "enabled": false
  }'

# List all flags
curl http://admin:8094/internal/v1/admin/flags
```

**Cost**: Kafka running, individual pipelines toggled.

**Recommendation**: Use Level 1 for cost-conscious deployments, Level 3 for flexibility during testing.

---

## Service Port Reference

| Service | Port | Function |
|---------|------|----------|
| auth | 8081 | Authentication & JWT |
| ingestion | 8082 | Batch job upload |
| orchestrator | 8083 | Batch pipeline orchestration |
| preprocessing | 8084 | Audio normalization (batch) |
| stt-engine | 8085 | Transcription (batch) |
| transcript | 8086 | Transcript storage & retrieval |
| langdetect | 8087 | Language detection |
| diarization | 8088 | Speaker diarization (batch) |
| translation | 8089 | Text translation |
| notification | 8090 | Webhook notifications |
| streaming-stt | 8091 | Real-time transcription (WebSocket) |
| billing | 8092 | Usage tracking & billing |
| analytics | 8093 | Event analytics |
| admin | 8094 | Admin API & feature flags |
| tts | 8095 | Text-to-speech (streaming & batch) |
| llm-enrichment | 8096 | LLM-based enrichment |
| agent-engine | 8097 | Voice agent orchestration |
| voice-gateway | 8080 | SIP/voice protocol gateway |
| storage | 9050 | S3-compatible storage API |
| web | 3000 | React frontend |

---

## Helm Chart Configuration

### Values Hierarchy

Values are loaded in this order (later overrides earlier):

1. `deployments/helm/unifiedvoice/values.yaml` (base defaults)
2. Overlay values: `values-streaming.yaml`, `values-full.yaml`, `values-cloud.yaml`
3. Command-line overrides: `--set key=value`
4. Environment variables (service-specific at runtime)

### Key Values

#### Global

```yaml
global:
  namespace: unifiedvoice        # K8s namespace
  imageRegistry: unifiedvoice    # Docker registry prefix
  imagePullPolicy: IfNotPresent  # Image pull policy

featureFlags:
  batchSttEnabled: false         # Runtime toggle for batch STT
  batchDiarizationEnabled: false # Runtime toggle for diarization
```

#### Infrastructure

```yaml
infra:
  postgres:
    enabled: true
    replicas: 1
    storage: 100Gi
    user: unifiedvoice
    password: <random>   # Generated by setup script
  redis:
    enabled: true
    replicas: 1
  kafka:
    enabled: false       # Set to true for full pipeline
    replicas: 1
    storage: 50Gi
  elasticsearch:
    enabled: true
  minio:
    enabled: true
    storage: 200Gi
  ragflow:
    enabled: true        # Voice agent RAG backend
  whisper:
    enabled: true        # OpenAI Whisper for STT
  piper:
    enabled: true        # Piper TTS engine
  mysql:
    enabled: true        # RAGFlow database
  indicSTT:
    enabled: false       # AI4Bharat Indic Conformer STT (22 Indian languages)
    device: auto         # auto | cuda | cpu | mps
    useOnnx: "true"      # ONNX Runtime acceleration
    gpu: false           # Request nvidia.com/gpu in K8s
  indicTTS:
    enabled: false       # AI4Bharat Indic TTS (9 Indian languages)
    device: auto
    useOnnx: "true"
    gpu: false
```

#### Service Replicas

```yaml
core:
  auth:
    replicas: 2          # HA setup: 2+
  admin:
    replicas: 1
  ingestion:
    replicas: 2
  # ... all services configurable

streaming:
  stt:
    replicas: 2          # Adjust for expected load
  agentEngine:
    replicas: 2

batch:
  enabled: false         # Set to true for full pipeline
  orchestrator:
    replicas: 1
  sttEngine:
    replicas: 2          # Scale for throughput
  preprocessing:
    replicas: 2
```

### Override Examples

Streaming with 2 auth replicas:
```bash
helm install unifiedvoice deployments/helm/unifiedvoice \
  --set core.auth.replicas=2
```

Full pipeline with Kafka:
```bash
helm install unifiedvoice deployments/helm/unifiedvoice \
  -f deployments/helm/unifiedvoice/values-full.yaml \
  --set infra.kafka.enabled=true \
  --set batch.enabled=true
```

External database:
```bash
helm install unifiedvoice deployments/helm/unifiedvoice \
  --set infra.postgres.enabled=false \
  --set infra.postgres.external.host=rds.aws.com \
  --set infra.postgres.external.port=5432 \
  --set infra.postgres.external.database=unifiedvoice_auth \
  --set infra.postgres.external.user=dbuser \
  --set infra.postgres.external.password=dbpass
```

---

## Database Setup

### First-Time Setup

```bash
# Docker Compose: creates databases and runs migrations
make setup

# Kubernetes: manually run migrations
kubectl exec -it <postgres-pod> -n unifiedvoice -- \
  psql -U unifiedvoice -d unifiedvoice_auth \
  -f /docker-entrypoint-initdb.d/01-init.sql
```

### Migration Scripts

Migrations are in `migrations/<service>/` using golang-migrate format:

```
migrations/
  auth/
    001_create_users.up.sql
    001_create_users.down.sql
  ingestion/
    001_create_jobs.up.sql
    001_create_jobs.down.sql
  # ... one per service
```

### Running Migrations

```bash
# All services
make migrate

# Specific service
migrate -path migrations/auth \
  -database "postgres://unifiedvoice:dev_password@localhost:5433/unifiedvoice_auth?sslmode=disable" \
  up

# Rollback
make migrate-down    # 1 step per service
```

### Database Initialization

`scripts/init-databases.sql` creates all service databases on first run:
- `unifiedvoice_auth`
- `unifiedvoice_ingestion`
- `unifiedvoice_orchestrator`
- `unifiedvoice_transcript`
- `unifiedvoice_notification`
- `unifiedvoice_billing`
- `unifiedvoice_analytics`
- `unifiedvoice_admin`
- ... (one per service)

Each database is isolated and managed only by its service.

---

## JWT Key Management

JWT keys are used for service-to-service and user authentication. **Never commit them to Git.**

### Generation

```bash
# Generated by setup script (creates .keys/ directory)
make setup

# Manual generation
mkdir -p .keys
openssl genrsa -out .keys/jwt-private.pem 4096
openssl rsa -in .keys/jwt-private.pem -pubout -out .keys/jwt-public.pem
```

### .gitignore Entry

```
.keys/
.env
.env.local
```

### Production Deployment

Store keys in your secret management system:

**Kubernetes**:
```bash
kubectl create secret generic jwt-keys \
  -n unifiedvoice \
  --from-file=private=.keys/jwt-private.pem \
  --from-file=public=.keys/jwt-public.pem
```

**Helm**:
```yaml
# values-prod.yaml
jwtKeys:
  privateKeyPath: /etc/jwt/jwt-private.pem
  publicKeyPath: /etc/jwt/jwt-public.pem
```

Pods mount the secret at `/etc/jwt/`.

---

## Monitoring & Health Checks

### Health Endpoints

Each service exposes `/healthz` for liveness/readiness:

```bash
curl http://localhost:8081/healthz   # auth
curl http://localhost:8082/healthz   # ingestion
# ... all services
```

Response format:
```json
{
  "status": "healthy",
  "checks": {
    "postgres": "ok",
    "redis": "ok",
    "kafka": "ok"  // if enabled
  }
}
```

### Metrics Endpoints

Prometheus metrics at `/metrics`:

```bash
curl http://localhost:8081/metrics | grep -E '^# HELP'
```

### Kubernetes Probes

Services include liveness and readiness probes:

```yaml
livenessProbe:
  httpGet:
    path: /healthz
    port: 8081
  initialDelaySeconds: 10
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /healthz
    port: 8081
  initialDelaySeconds: 5
  periodSeconds: 5
```

### Logging

View logs across all services:

```bash
# Docker Compose
docker compose logs -f auth

# Kubernetes
kubectl logs -f -n unifiedvoice -l app=auth
kubectl logs -f -n unifiedvoice -l app=ingestion
```

### Optional: OpenTelemetry & Grafana

Enable in Helm values:

```yaml
infra:
  otelCollector:
    enabled: true
  grafana:
    enabled: true
  prometheus:
    enabled: true
```

Then access Grafana at `http://localhost:3000` (in Kind) or via K8s port-forward:

```bash
kubectl port-forward svc/grafana 3000:80 -n unifiedvoice
```

---

## Scaling Guidance

### Streaming Services

For real-time STT/TTS, scale based on **concurrent connections**:

```
Replicas = (Concurrent Connections / 100) + 1
```

**Examples**:
- 100 concurrent streams → 2 replicas
- 500 concurrent streams → 6 replicas
- 1000+ concurrent streams → 10+ replicas with load balancing

### Batch Services

For upload-based STT, scale based on **desired throughput**:

```
Replicas = (Jobs Per Hour / 50) + 1
```

**Examples**:
- 100 jobs/hour → 3 replicas
- 500 jobs/hour → 10 replicas
- 2000+ jobs/hour → 40+ replicas with job queue management

### Database

Single PostgreSQL instance handles ~1000 concurrent connections. For higher:

1. **Read replicas**: PostgreSQL streaming replication
2. **Sharding**: By tenant_id (application-level)
3. **Cloud**: AWS RDS with Multi-AZ failover

### Redis

Single Redis instance handles ~10,000 ops/sec. For higher:

1. **Cluster mode**: Redis Cluster (6+ nodes)
2. **Cloud**: AWS ElastiCache with Cluster Mode

### Kafka

Single broker handles ~10,000 msg/sec per topic. For higher:

1. **Multi-broker cluster**: 3+ brokers
2. **Replication factor**: 3 for production HA
3. **Partitions**: Match expected throughput

---

## Troubleshooting

### Services Won't Start

**Check logs**:
```bash
docker compose logs auth
# or
kubectl logs -n unifiedvoice -l app=auth
```

**Common causes**:
- Database not ready: Check Postgres health (`docker compose ps`)
- Redis not ready: Check Redis (`docker compose ps`)
- Missing migrations: Run `make migrate`
- JWT keys missing: Run `make setup`

### Kafka Connection Failures

```
failed to connect to kafka: connection refused
```

**Solution**:
1. Verify Kafka is running: `docker compose ps kafka` (with `--profile batch`)
2. If using Kustomize, verify `infra.kafka.enabled: true` in values
3. Check service config: `kafka.disabled: false`

### Database Connection Errors

```
error connecting to postgres: host not found
```

**Solutions**:
- Local: Verify `docker compose ps postgres` shows "Up"
- K8s: Check `kubectl get pods -n unifiedvoice -l app=postgres`
- External DB: Verify hostname, network connectivity, credentials

### Port Conflicts

```
port 5433 is already allocated
```

**Solution**:
```bash
# Find what's using the port
lsof -i :5433

# Change Docker Compose port
# Edit docker-compose.yaml: 9433:5432 (use 9433 instead)
```

### JWT Key Errors

```
failed to load JWT key: file not found
```

**Solution**:
```bash
make setup  # Regenerates .keys/
```

### Pods Pending in K8s

```bash
kubectl describe pod <pod-name> -n unifiedvoice
```

**Common causes**:
- Image not found: `kubectl get events -n unifiedvoice`
- PVC not bound: `kubectl get pvc -n unifiedvoice`
- Resource quota exceeded: `kubectl describe resourcequota -n unifiedvoice`

### Streaming STT Not Working

Test WebSocket connection:

```bash
wscat -c "ws://localhost:8091/stream?token=<jwt-token>"
# Send audio frames, expect transcription back
```

### Batch Job Stuck

Check orchestrator logs:

```bash
kubectl logs -n unifiedvoice -l app=orchestrator -f
```

Check job status in database:

```bash
kubectl exec -it <postgres-pod> -n unifiedvoice -- \
  psql -U unifiedvoice -d unifiedvoice_orchestrator \
  -c "SELECT id, status, created_at FROM jobs ORDER BY created_at DESC LIMIT 10;"
```

---

## Common Deployments

### Development (Single Machine)

```bash
make setup
make dev
make run-auth
make run-ingestion
make run-orchestrator
# ... other services
cd web && npm run dev
```

**When to use**: Local development, feature testing.

### Staging (Full K8s)

```bash
make kind-up
make kind-deploy
make kind-test
```

**When to use**: Before production, testing batch & streaming together.

### Production Streaming (K8s)

```bash
make k8s-deploy
# Monitor
kubectl logs -n unifiedvoice -f -l app=streaming-stt
```

**When to use**: Real-time transcription, no batch upload pipeline.

### Production Full (K8s + Batch)

```bash
make k8s-deploy-full
# Monitor
kubectl logs -n unifiedvoice -f -l app=orchestrator
```

**When to use**: Upload → transcribe → enrich workflows, batch processing.

### Cloud SaaS (Managed Infra)

```bash
helm install unifiedvoice deployments/helm/unifiedvoice \
  -f values-cloud.yaml \
  --set infra.postgres.external.host=prod-rds.aws.com
```

**When to use**: AWS/GCP/Azure with managed Postgres/Redis.

---

## Next Steps

- **Backend development**: See `services/auth/README.md` for service structure
- **Frontend development**: See `web/README.md`
- **API reference**: See `docs/api/`
- **Architecture**: See `docs/TECHNICAL-ARCHITECTURE.md`
- **Batch pipeline details**: See `docs/ARCHITECTURE-DEPLOYMENT.md`
