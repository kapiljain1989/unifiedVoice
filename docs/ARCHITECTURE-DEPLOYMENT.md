# Architecture & Deployment Architecture

Detailed reference for deployment topology, service relationships, event flows, and infrastructure decisions.

---

## Deployment Topology

### Streaming-Only (Default)

```
┌─────────────────────────────────────────────────────────┐
│                      Clients                             │
│  Web UI | Mobile App | SIP Gateway | API Clients        │
└──────────────┬────────────────────────────────┬─────────┘
               │                                │
        HTTP/REST                        WebSocket
               │                                │
┌──────────────▼──────────────────────────────▼─────────┐
│                                                         │
│              API Gateway / Load Balancer               │
│  voice-gateway (SIP) | ingestion (HTTP) | LB           │
│                                                         │
└──────────────┬───────────────────────────┬─────────────┘
               │                           │
        Voice Protocol              HTTP API
               │                           │
    ┌──────────┴──────────┐      ┌────────┴─────────────┐
    │                     │      │                      │
┌───▼──────────┐   ┌──────▼──┐  │  ┌──────────┐        │
│ streaming-stt│   │   tts   │  │  │streaming │        │
│  (WebSocket) │   │(WebSocket)  │  │endpoints │        │
└──────────────┘   └─────────┘  │  └──────────┘        │
                                │                       │
              ┌─────────────────┴──────────────────┐   │
              │        Core Services              │   │
              │ ┌──────────────────────────────┐  │   │
              │ │ auth | ingestion | storage   │  │   │
              │ │ transcript | notification    │  │   │
              │ │ billing | analytics | admin  │  │   │
              │ └──────────────────────────────┘  │   │
              └───────────────────────────────────┘   │
                                                      │
              ┌───────────────────────────────────┐   │
              │    Infrastructure (No Kafka)      │   │
              │                                   │   │
              │ ┌─────────────┐  ┌─────────────┐ │   │
              │ │ PostgreSQL  │  │   Redis     │ │   │
              │ │             │  │             │ │   │
              │ └─────────────┘  └─────────────┘ │   │
              │                                   │   │
              │ ┌─────────────┐  ┌─────────────┐ │   │
              │ │   MinIO     │  │Elasticsearch│ │   │
              │ │             │  │             │ │   │
              │ └─────────────┘  └─────────────┘ │   │
              │                                   │   │
              └───────────────────────────────────┘   │
              │ Whisper | Piper | RAGFlow             │
              └───────────────────────────────────────┘

Key: Streaming-only has NO Kafka, NO batch workers.
     Real-time path only.
```

### Full Pipeline (Batch + Streaming)

```
┌──────────────────────────────────────────────────────────┐
│                      Clients                              │
│  Web UI | API Clients | SIP Gateway                      │
└──────────┬────────────────────────────────────┬──────────┘
           │                                    │
      Job Upload                        Real-time Stream
           │                                    │
┌──────────▼───────────────────────────────────▼────────┐
│                     API Gateway                        │
│          ingestion | voice-gateway | LB               │
└──────────┬──────────────────────────────────┬─────────┘
           │                                  │
           │                                  │
      ┌────▼─────────────────────────────────▼────┐
      │                                            │
      │         Core Services (Always On)         │
      │  ┌────────────────────────────────────┐   │
      │  │ auth | ingestion | storage         │   │
      │  │ transcript | notification          │   │
      │  │ billing | analytics | admin        │   │
      │  └────────────────────────────────────┘   │
      │                                            │
      └────┬────────────────────────────────┬─────┘
           │                                │
      Job Created                   Real-time Streams
           │                                │
   ┌───────▼──────────────────────┐  ┌─────▼───────────────┐
   │                              │  │   streaming         │
   │  ┌──────────────────────┐    │  │  services           │
   │  │  ingestion.jobs.     │    │  │ ┌─────────────────┐ │
   │  │  created event       │    │  │ │ streaming-stt   │ │
   │  └──────┬───────────────┘    │  │ │ (WebSocket)     │ │
   │         │                    │  │ ├─────────────────┤ │
   │    ┌────▼──────────────────┐ │  │ │ tts (WebSocket) │ │
   │    │       Kafka           │ │  │ │                 │ │
   │    │  (Topic-based Event   │ │  │ │ agent-engine    │ │
   │    │   Streaming)          │ │  │ └─────────────────┘ │
   │    └────┬──────────────────┘ │  └─────────────────────┘
   │         │                    │
   │  ┌──────┴──────────────────┐ │
   │  │  Batch Workers          │ │
   │  │ ┌──────────────────────┐ │ │
   │  │ │ orchestrator (main)   │ │ │
   │  │ ├──────────────────────┤ │ │
   │  │ │ preprocessing        │ │ │
   │  │ │ stt-engine           │ │ │
   │  │ │ langdetect           │ │ │
   │  │ │ diarization          │ │ │
   │  │ │ translation (opt)    │ │ │
   │  │ └──────────────────────┘ │ │
   │  └──────────────────────────┘ │
   └──────────────────────────────┘
           │
       Job Complete Event
           │
   ┌───────▼───────────────────┐
   │ notification (webhook)    │
   │ analytics (event log)     │
   └───────────────────────────┘

Key: Full pipeline has Kafka, orchestrator controls batch flow.
     Streaming path independent of batch path.
```

---

## Service Categories

### Core Services (Always On)

These services run in all deployment modes and handle authentication, APIs, and infrastructure:

| Service | Port | Role | Stateless | Scalable |
|---------|------|------|-----------|----------|
| **auth** | 8081 | JWT validation, user management, RBAC | Yes | Yes (2+) |
| **ingestion** | 8082 | Job submission, file upload | Yes | Yes (2+) |
| **storage-svc** | 9050 | S3-compatible file API | Yes | No (1 only) |
| **transcript** | 8086 | Transcript storage & retrieval | Yes | Yes (2+) |
| **notification** | 8090 | Webhook delivery, notifications | Yes | Yes (2+) |
| **billing** | 8092 | Usage tracking, quotas, metering | Yes | Yes (2+) |
| **analytics** | 8093 | Event aggregation, dashboards | Yes | Yes (2+) |
| **admin** | 8094 | Feature flags, config, diagnostics | Yes | No (1 only) |

### Streaming Services (Always On if Streaming Enabled)

Real-time transcription and synthesis:

| Service | Port | Role | Stateless | Scalable |
|---------|------|------|-----------|----------|
| **voice-gateway** | 8080 | SIP/WebRTC termination, routing | Yes | Yes (2+) |
| **streaming-stt** | 8091 | Real-time transcription (WebSocket) | Yes | Yes (2+) |
| **tts** | 8095 | Text-to-speech synthesis (WebSocket) | Yes | Yes (2+) |
| **agent-engine** | 8097 | Voice bot orchestration, RAGFlow bridge | Yes | Yes (2+) |

### Batch Services (Optional, Kafka-Dependent)

Upload-based processing pipeline:

| Service | Port | Role | Stateless | Scalable | Depends On |
|---------|------|------|-----------|----------|-----------|
| **orchestrator** | 8083 | Pipeline control state machine | No | No (1 only) | Kafka |
| **preprocessing** | 8084 | Audio normalization, format conversion | Yes | Yes (2+) | Kafka |
| **stt-engine** | 8085 | Batch transcription worker | Yes | Yes (4+) | Kafka |
| **langdetect** | 8087 | Language identification | Yes | Yes (2+) | Kafka |
| **diarization** | 8088 | Speaker identification | Yes | Yes (2+) | Kafka |
| **translation** | 8089 | Multilingual translation | Yes | Yes (2+) | Kafka |

### Indic Language Model Servers (Optional)

Self-hosted AI4Bharat models for Indian language STT and TTS. When enabled, these become the default providers for streaming-stt, stt-engine, and tts services.

| Service | Port | Model | Languages | GPU | ONNX |
|---------|------|-------|-----------|-----|------|
| **indic-stt** | 8200 | indic-conformer-600m-multilingual (600M params) | 22 Indian languages | Optional (~2Gi VRAM) | Yes |
| **indic-tts** | 8201 | FastPitch + HiFi-GAN | hi, bn, ta, te, kn, ml, mr, gu, pa | Optional | Yes |

**Provider routing when enabled:**
- `streaming-stt` → `indic-conformer` provider (replaces `whispercpp`)
- `stt-engine` (batch) → `indic-conformer` provider (replaces `openai`)
- `tts` → `indic-tts` provider (replaces `piper`)

Both servers auto-detect hardware: CUDA → MPS → CPU. ONNX Runtime used by default for faster inference. Prometheus metrics at `/metrics`.

### Support Services

Optional services for advanced features:

| Service | Port | Role | Notes |
|---------|------|------|-------|
| **llm-enrichment** | 8096 | LLM-based enrichment | Optional, add via config |
| **web** | 3000 | React UI | Optional, can use API only |

---

## Kafka Topic Map

Topics are named with pattern: `<source>.<type>` or `<destination>.<event>`.

### Command Topics (Request/Response Pattern)

Services publish **commands** to request work:

| Topic | Producer | Consumer | Schema | Purpose |
|-------|----------|----------|--------|---------|
| `dispatch.preprocessing` | orchestrator | preprocessing | PreprocessingTask | Normalize audio |
| `dispatch.stt` | orchestrator | stt-engine | STTTask | Transcribe batch job |
| `dispatch.langdetect` | orchestrator | langdetect | LangdetectTask | Detect language |
| `dispatch.diarization` | orchestrator | diarization | DiarizationTask | Speaker diarization |
| `dispatch.translation` | orchestrator | translation | TranslationTask | Translate text |
| `dispatch.tts` | orchestrator | tts | TTSTask | Synthesize speech (batch) |
| `dispatch.llm` | orchestrator | llm-enrichment | EnrichmentTask | LLM enrichment |

### Event Topics (Completion Pattern)

Services publish **events** when work completes:

| Topic | Producer | Consumer | Schema | Purpose |
|-------|----------|----------|--------|---------|
| `preprocessing.completed` | preprocessing | orchestrator | PreprocessingResult | Preprocessing done |
| `preprocessing.failed` | preprocessing | orchestrator | FailureEvent | Preprocessing error |
| `stt.completed` | stt-engine | orchestrator | STTResult | Transcription done |
| `stt.failed` | stt-engine | orchestrator | FailureEvent | Transcription error |
| `langdetect.completed` | langdetect | orchestrator | LangdetectResult | Language detected |
| `langdetect.failed` | langdetect | orchestrator | FailureEvent | Language detection error |
| `diarization.completed` | diarization | orchestrator | DiarizationResult | Diarization done |
| `diarization.failed` | diarization | orchestrator | FailureEvent | Diarization error |
| `translation.completed` | translation | orchestrator | TranslationResult | Translation done |
| `translation.failed` | translation | orchestrator | FailureEvent | Translation error |
| `tts.completed` | tts | orchestrator | TTSResult | TTS synthesis done |
| `tts.failed` | tts | orchestrator | FailureEvent | TTS error |
| `llm.completed` | llm-enrichment | orchestrator | EnrichmentResult | Enrichment done |
| `llm.failed` | llm-enrichment | orchestrator | FailureEvent | Enrichment error |

### Lifecycle Topics

Cross-service lifecycle events:

| Topic | Producer | Consumer | Schema | Purpose |
|-------|----------|----------|--------|---------|
| `ingestion.jobs.created` | ingestion | orchestrator | JobCreatedEvent | New job submitted |
| `jobs.lifecycle` | orchestrator | notification, analytics, billing | JobLifecycleEvent | Job status changes |
| `agent.sessions.lifecycle` | agent-engine | notification, analytics | SessionEvent | Voice agent session |

### Topic Configuration in Helm

```yaml
# deployments/helm/unifiedvoice/values-full.yaml
kafka:
  enabled: true
  topics:
    - name: dispatch.preprocessing
      partitions: 3
      replicationFactor: 1
    - name: preprocessing.completed
      partitions: 1
      replicationFactor: 1
    - name: preprocessing.failed
      partitions: 1
      replicationFactor: 1
    # ... all topics defined
```

For production (3+ brokers):
```yaml
kafka:
  replicationFactor: 3  # High availability
  minInSyncReplicas: 2
```

---

## Database Ownership & Isolation

Each service owns its PostgreSQL database. No cross-service queries.

```
┌─────────────────────────────────────────────────────────────┐
│                   PostgreSQL Instance                        │
│                   (localhost:5433)                           │
├──────────────────────┬────────────────────────────────────┬─┘
│                      │                                    │
│ unifiedvoice_auth    │ unifiedvoice_ingestion             │
│ ┌──────────────────┐ │ ┌──────────────────────────────┐   │
│ │ users            │ │ │ jobs                         │   │
│ │ organizations    │ │ │ job_files                    │   │
│ │ api_keys         │ │ │ job_pipelines                │   │
│ │ audit_logs       │ │ │ job_settings                 │   │
│ └──────────────────┘ │ └──────────────────────────────┘   │
│                      │                                    │
├──────────────────────┼────────────────────────────────────┤
│ unifiedvoice_transcript │ unifiedvoice_orchestrator        │
│ ┌──────────────────┐   │ ┌──────────────────────────────┐ │
│ │ transcripts      │   │ │ job_states                   │ │
│ │ segments         │   │ │ step_history                 │ │
│ │ words            │   │ │ step_errors                  │ │
│ │ metadata         │   │ │ task_queue (internal)        │ │
│ └──────────────────┘   │ └──────────────────────────────┘ │
│                        │                                    │
├────────────────────────┼────────────────────────────────────┤
│ unifiedvoice_billing    │ unifiedvoice_analytics           │
│ ┌──────────────────┐   │ ┌──────────────────────────────┐  │
│ │ usage_meters     │   │ │ events                       │  │
│ │ quotas           │   │ │ event_aggregations           │  │
│ │ billing_events   │   │ │ dashboards                   │  │
│ │ invoices         │   │ │ reports                      │  │
│ └──────────────────┘   │ └──────────────────────────────┘  │
│                        │                                    │
└────────────────────────┴────────────────────────────────────┘

Key: Each service writes only to its own database.
     All cross-service communication via events (Kafka) or HTTP APIs.
     No foreign keys across databases.
```

### Database Schema Conventions

Each service's database follows these conventions:

**Tables**:
```sql
CREATE TABLE <resource> (
  id VARCHAR(26) PRIMARY KEY,          -- ULID, never UUID
  tenant_id VARCHAR(64) NOT NULL,      -- Multi-tenancy
  created_at TIMESTAMPTZ NOT NULL,     -- UTC timestamp
  updated_at TIMESTAMPTZ NOT NULL,     -- Auto-updated by trigger
  created_by VARCHAR(64),               -- User who created
  deleted_at TIMESTAMPTZ,               -- Soft delete marker
  data JSONB,                          -- Unstructured fields
  status VARCHAR(50),                  -- Enum as string (type-safe)
  CONSTRAINT fk_tenant_isolation
    CHECK (tenant_id IS NOT NULL)
);
```

**Triggers**:
```sql
CREATE TRIGGER update_updated_at
  BEFORE UPDATE ON <resource>
  FOR EACH ROW
  EXECUTE FUNCTION update_updated_at();
```

**Indexes**:
```sql
CREATE INDEX idx_<resource>_tenant_created
  ON <resource> (tenant_id, created_at DESC);

CREATE INDEX idx_<resource>_status_tenant
  ON <resource> (status, tenant_id);
```

---

## Three Levels of Batch Control

Operators can control batch functionality at different levels:

### Level 1: Infrastructure (Kustomize/Helm)

**Strictest**: Kafka infrastructure not deployed.

**Kustomize**:
```yaml
# deployments/k8s/overlays/streaming/kustomization.yaml
# No kafka or batch services listed

# deployments/k8s/overlays/full/kustomization.yaml
# Includes kafka, orchestrator, workers
```

**Helm**:
```yaml
# values.yaml (default/streaming)
infra:
  kafka:
    enabled: false

batch:
  enabled: false

# values-full.yaml
infra:
  kafka:
    enabled: true

batch:
  enabled: true
```

**Cost**: Kubernetes: 0 Kafka pods, ~200 Pod units saved.
Docker: 0 Kafka container, ~1-2GB RAM saved.

**When to use**: Cost-sensitive deployments, streaming-only products.

### Level 2: Deployment (Service Configuration)

**Intermediate**: Services deployed but Kafka disabled in config.

In Helm values:
```yaml
services:
  orchestrator:
    config:
      kafka:
        disabled: true    # Service ignores Kafka messages

  ingestion:
    config:
      kafka:
        disabled: true    # Never publishes job.created
```

Effect: Services run, but don't listen to or publish Kafka events. Batch jobs never process.

**Cost**: Service replicas still run, Kafka unused. ~100-200 Pod units per service.

**When to use**: Testing, pre-staging environments.

### Level 3: Runtime (Feature Flags API)

**Most flexible**: All services run, toggles enable/disable per pipeline.

```bash
# Enable batch STT for all jobs
curl -X POST http://admin:8094/internal/v1/admin/flags \
  -H 'Content-Type: application/json' \
  -d '{
    "key": "batch_stt_enabled",
    "enabled": true,
    "scope": "global"
  }'

# Disable diarization for cost control
curl -X POST http://admin:8094/internal/v1/admin/flags \
  -d '{
    "key": "batch_diarization_enabled",
    "enabled": false
  }'

# List all flags
curl http://admin:8094/internal/v1/admin/flags

# Get specific flag
curl http://admin:8094/internal/v1/admin/flags/batch_stt_enabled
```

Flags are checked at job submission:

```go
// In ingestion service
if !featureFlags.IsBatchSTTEnabled(job.TenantID) {
  // Fall back to streaming-stt
  return errors.New("batch STT disabled")
}
```

**Cost**: All services running, but pipelines can be disabled.

**When to use**: A/B testing, gradual rollout, cost experiments.

### Comparison Table

| Level | Deploy Kafka | Kafka Listening | Feature Flags | Redeployment | Use Case |
|-------|---|---|---|---|---|
| **Level 1 (Infra)** | NO | N/A | Global (default) | YES | Production streaming, cost-first |
| **Level 2 (Config)** | YES | NO | Global (default) | YES | Staging, testing batch infra |
| **Level 3 (Runtime)** | YES | YES | Per-pipeline toggles | NO | Testing, gradual rollout |

**Recommendation**: Most deployments use **Level 1** (streaming only by default). Enable Level 3 (feature flags) for A/B testing without redeployment.

---

## Helm Chart Values Hierarchy

Values are merged in this order:

```
1. deployments/helm/unifiedvoice/values.yaml
   └─ Base defaults (streaming-only, minimal resources)

2. Overlay values (optional, selected by user)
   └─ values-full.yaml (Kafka enabled, batch services, Indic models)
   └─ values-cloud.yaml (external Postgres/Redis)
   └─ values-gpu.yaml (GPU acceleration)
   └─ --set infra.indicSTT.enabled=true (Indic STT model server)
   └─ --set infra.indicTTS.enabled=true (Indic TTS model server)

3. Command-line --set / --values (highest priority)
   └─ helm install ... --set core.auth.replicas=3 --values prod-values.yaml
```

**Example merge**:

```yaml
# Step 1: Load base values.yaml
global:
  namespace: unifiedvoice
infra:
  kafka:
    enabled: false     # Base default

# Step 2: Merge values-full.yaml
infra:
  kafka:
    enabled: true      # Overrides base

# Step 3: Apply --set
# helm install ... --set infra.kafka.replicas=3
infra:
  kafka:
    replicas: 3        # Overrides values-full
```

Final result:
```yaml
global:
  namespace: unifiedvoice
infra:
  kafka:
    enabled: true      # From values-full
    replicas: 3        # From --set
```

### Using Overlay Values

```bash
# Streaming only (base defaults)
helm install unifiedvoice deployments/helm/unifiedvoice

# Full pipeline
helm install unifiedvoice deployments/helm/unifiedvoice \
  --values deployments/helm/unifiedvoice/values-full.yaml

# Cloud with managed Postgres
helm install unifiedvoice deployments/helm/unifiedvoice \
  --values deployments/helm/unifiedvoice/values-cloud.yaml \
  --set infra.postgres.external.host=prod-rds.aws.com

# GPU acceleration
helm install unifiedvoice deployments/helm/unifiedvoice \
  --values deployments/helm/unifiedvoice/values-gpu.yaml
```

---

## Kustomize Overlay Structure

Overlays provide a simpler alternative to Helm for Kubernetes deployments.

```
deployments/k8s/
  base/
    kustomization.yaml          # Core services, shared config
    deployment.yaml             # K8s deployment templates
    service.yaml                # K8s service templates
    configmap.yaml              # Configuration
    secret.yaml                 # Secrets (JWT keys, etc.)

  overlays/
    streaming/
      kustomization.yaml        # streaming + core only, no Kafka
      values.yaml               # Replicas, resource limits

    full/
      kustomization.yaml        # streaming + core + batch + Kafka
      values.yaml               # Replicas, Kafka config

    cloud/
      kustomization.yaml        # No Postgres/Redis, external only
      values.yaml               # External endpoint config

    dev/
      kustomization.yaml        # Development K8s (Kind)
      values.yaml               # Small replicas, nodePort services

    gpu/
      kustomization.yaml        # GPU resources, GPU node selectors
      values.yaml               # GPU memory limits
```

### Applying Overlays

```bash
# Streaming (default)
kubectl apply -k deployments/k8s/overlays/streaming

# Full (with Kafka)
kubectl apply -k deployments/k8s/overlays/full

# Cloud (external infra)
kubectl apply -k deployments/k8s/overlays/cloud

# Development (Kind cluster)
kubectl apply -k deployments/k8s/overlays/dev
```

### Customizing Overlays

Each overlay extends the base. To customize:

```yaml
# deployments/k8s/overlays/streaming/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

namespace: unifiedvoice

# Reference base
bases:
  - ../../base

# Component selectors (include/exclude services)
components:
  - ../../components/core-services
  - ../../components/streaming-services
  # NOT batch services

# Replica count overrides
replicas:
  - name: auth
    count: 2
  - name: streaming-stt
    count: 3

# Common labels
commonLabels:
  environment: production
  app.kubernetes.io/managed-by: kustomize
```

---

## Network Flow Diagram

### Streaming Request (Real-Time)

```
Client
  │
  ├─ WebSocket connection: voice-gateway:8080 (SIP/WebRTC)
  │
  voice-gateway (SIP termination, auth via JWT)
  │
  ├─ Auth check: HTTP to auth:8081/v1/verify-token
  │  └─ Response: User context, tenant_id
  │
  ├─ Route to streaming-stt:8091 (round-robin if multi-replica)
  │  │
  │  streaming-stt (receive audio frames)
  │  │
  │  ├─ HTTP call: GET http://whisper:8000/v1/transcribe (local Whisper model)
  │  │  └─ Response: transcription segments
  │  │
  │  └─ WebSocket response: send transcript back to client
  │
  └─ Optional: agent-engine:8097 for responses
     │
     ├─ Call RAGFlow API (RAG retrieval)
     ├─ Call tts:8095 (synthesize response)
     └─ Send audio back via WebSocket
```

Latency: Auth (10ms) + Transcription (100-500ms) + RAG (50ms) + TTS (100-200ms) = 260-810ms total.

### Batch Request (Asynchronous)

```
Client
  │
  ├─ HTTP POST: http://ingestion:8082/v1/jobs
  │  Headers: Authorization: Bearer <api-key>
  │  Body: file upload + job config
  │
  ingestion service
  │
  ├─ Validate auth: HTTP to auth:8081
  │
  ├─ Save file: PUT to storage-svc:9050 (MinIO S3)
  │
  ├─ Create job record: INSERT into unifiedvoice_ingestion.jobs
  │
  ├─ Publish event: Kafka topic `ingestion.jobs.created`
  │  └─ Message: { job_id, tenant_id, file_path, config }
  │
  └─ Return: { job_id, status: "submitted" }
  
Client polls or webhook-waits for completion
  │
  orchestrator (subscribes to ingestion.jobs.created)
  │
  ├─ Fetch job config and file
  │
  ├─ Create pipeline: preprocessing → stt → langdetect → diarization → translation
  │
  ├─ Publish: Kafka `dispatch.preprocessing` for preprocessing worker
  │
  preprocessing worker (subscribes to dispatch.preprocessing)
  │
  ├─ Normalize audio: normalize_audio(file)
  │
  ├─ Save result: PUT to storage-svc
  │
  ├─ Publish: Kafka `preprocessing.completed` with normalized_file_path
  │
  └─ orchestrator receives event, advances to next step
     │
     ├─ Publish: Kafka `dispatch.stt`
     │
     stt-engine (subscribes to dispatch.stt)
     │
     ├─ Call Whisper: POST http://whisper:8000/v1/transcribe
     │
     ├─ Save transcript: INSERT into unifiedvoice_transcript.transcripts
     │
     ├─ Publish: Kafka `stt.completed`
     │
     └─ orchestrator continues pipeline...
        (langdetect → diarization → translation)

Final completion
  │
  ├─ orchestrator publishes: Kafka `jobs.lifecycle` with { job_id, status: "completed" }
  │
  ├─ notification service
  │  └─ POST webhook to client.webhook_url with job summary
  │
  ├─ analytics service
  │  └─ INSERT event: { event_type: "job_completed", ... }
  │
  └─ billing service
     └─ INSERT usage_meter: minutes_transcribed, features_used, etc.
```

Latency: Job submission (50ms) + Audio processing (10s-5min depending on size) + Final callbacks.

---

## Event-Driven Pipeline State Machine

The orchestrator drives batch jobs through a state machine:

```
SUBMITTED
  │
  ├─ Validate config
  │
  ├─ Check feature flags (batch_stt_enabled, etc.)
  │
  ├─ Create pipeline based on job.config
  │
PREPROCESSING [EXECUTING]
  │
  ├─ Dispatch: Kafka dispatch.preprocessing
  │
  ├─ Wait for: preprocessing.completed or preprocessing.failed
  │
  ├─ On preprocessing.failed → FAILED
  │
TRANSCRIPTION [EXECUTING]
  │
  ├─ Dispatch: Kafka dispatch.stt
  │
  ├─ Wait for: stt.completed or stt.failed
  │
  ├─ On stt.failed → FAILED
  │
LANGUAGE_DETECTION [EXECUTING] (if enabled)
  │
  ├─ Dispatch: Kafka dispatch.langdetect
  │
  ├─ Wait for: langdetect.completed or langdetect.failed
  │
DIARIZATION [EXECUTING] (if enabled + batch_diarization_enabled)
  │
  ├─ Dispatch: Kafka dispatch.diarization
  │
  ├─ Wait for: diarization.completed or diarization.failed
  │
TRANSLATION [EXECUTING] (if enabled + target_language set)
  │
  ├─ Dispatch: Kafka dispatch.translation
  │
  ├─ Wait for: translation.completed or translation.failed
  │
COMPLETED or FAILED
  │
  ├─ Publish: Kafka jobs.lifecycle
  │
  ├─ → notification.webhook_deliver()
  │
  ├─ → analytics.log_event()
  │
  └─ → billing.meter_usage()
```

### Feature Flag Checks

Features can be disabled per-tenant or globally:

```go
// In orchestrator
func (o *Orchestrator) shouldIncludeDiarization(job *Job) bool {
  // Feature flag can override job config
  if !o.flags.IsEnabled("batch_diarization_enabled", job.TenantID) {
    return false  // Skip diarization step
  }
  return job.Config.IncludeDiarization  // Also check job config
}
```

If feature disabled at runtime, job is still completed successfully (step is just skipped). No error or retry.

---

## Scaling Patterns

### Horizontal Scaling (Replicas)

**Stateless services** (most) scale by replica count:

```yaml
# Helm values
streaming:
  stt:
    replicas: 5      # Run 5 pods of streaming-stt

batch:
  sttEngine:
    replicas: 10     # Run 10 pods of stt-engine (heavy CPU)
  preprocessing:
    replicas: 3      # Run 3 pods of preprocessing
```

Load balancer (Kubernetes service) distributes requests.

**Stateful services** (single instance only):

```yaml
orchestrator:
  replicas: 1        # NEVER > 1 (stateful job queue)

admin:
  replicas: 1        # NEVER > 1 (feature flag store)

storage:
  replicas: 1        # NEVER > 1 (S3 state)
```

### Load Balancing

Kubernetes services automatically load-balance:

```bash
# Each pod gets requests proportional to their ready status
kubectl get endpoints streaming-stt
# Shows all 5 pod IPs, traffic distributed

# For batch workers, Kafka partition assigns messages to consumers
# More partitions = more parallelism
```

### Autoscaling (Kubernetes)

Enable autoscaling for variable load:

```yaml
# Helm values
autoscaling:
  streaming:
    stt:
      enabled: true
      minReplicas: 2
      maxReplicas: 10
      targetCPUUtilization: 70
    agentEngine:
      enabled: true
      minReplicas: 2
      maxReplicas: 15
      targetCPUUtilization: 60

  batch:
    sttEngine:
      enabled: true
      minReplicas: 2
      maxReplicas: 50
      targetCPUUtilization: 80
```

Kubernetes HPA (Horizontal Pod Autoscaler) monitors metrics and scales.

### Database Scaling

PostgreSQL doesn't scale horizontally easily. Options:

1. **Read replicas**: PostgreSQL streaming replication (read-only)
2. **Vertical scaling**: Larger RDS instance (AWS)
3. **Sharding**: Application-level by tenant_id (complex)
4. **Cloud managed**: RDS Aurora, Cloud SQL (auto-scaling)

### Message Queue Backpressure

If batch workers can't keep up with incoming jobs:

1. **Kafka buffering**: Messages queue in topics (by partition)
2. **Scale workers**: Increase stt-engine replicas
3. **Monitor lag**: `kafka-consumer-groups --describe --group stt-workers`
4. **Backpressure API**: ingestion can reject submissions if queue too large

---

## Security Isolation

### Tenant Isolation

All multi-tenant tables have `tenant_id` column:

```sql
-- Jobs table
SELECT * FROM jobs WHERE tenant_id = 'tenant-456';

-- Ingestion prevents cross-tenant access
SELECT * FROM jobs WHERE id = ? AND tenant_id = ?;  -- Verified by auth

-- Events include tenant_id for routing
{
  "job_id": "j-123",
  "tenant_id": "tenant-456",
  "status": "completed"
}
```

### JWT Authentication

All service-to-service and client APIs use JWT RS256:

```
Client sends: Authorization: Bearer <jwt-token>
  │
  auth service verifies: RS256 signature with public key
  │
  ├─ Extracts: { user_id, tenant_id, roles, exp }
  │
  └─ Returns: { is_valid, user_id, tenant_id, roles }

Service can trust user context without calling auth again (signature verified).
```

### Network Policies

Kubernetes NetworkPolicy restricts traffic:

```yaml
# Only allow traffic from specific sources
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: orchestrator-ingress
spec:
  podSelector:
    matchLabels:
      app: orchestrator
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: kafka  # Only Kafka can call orchestrator
      ports:
        - port: 8083
```

---

## Deployment Checklist

Before deploying to production:

- [ ] JWT keys generated and stored in secret manager
- [ ] Database backups configured (daily pg_dump or RDS backup)
- [ ] Monitoring enabled (Prometheus/Grafana)
- [ ] Logging configured (centralized ELK/Datadog)
- [ ] Health checks verified (`/healthz` endpoints)
- [ ] Resource limits set (CPU, memory per pod)
- [ ] Network policies enabled (K8s firewall rules)
- [ ] TLS configured for external traffic
- [ ] Admin API protected (behind VPN or OIDC)
- [ ] Batch feature flags documented for ops team
- [ ] Scaling limits tested (autoscaling policies)
- [ ] Disaster recovery plan (RTO/RPO defined)
- [ ] Load tested (concurrent streams, batch throughput)

---

## See Also

- **DEPLOYMENT-GUIDE.md**: Step-by-step deployment instructions
- **SELF-HOSTED-QUICKSTART.md**: 15-minute quick start
- **TECHNICAL-ARCHITECTURE.md**: Service internals and APIs
