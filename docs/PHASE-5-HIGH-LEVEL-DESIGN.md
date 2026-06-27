# PHASE 5: High-Level Design (HLD) Document

## UnifiedVoice — Enterprise STT/TTS Microservices Platform

**Status:** Draft — Awaiting Approval  
**Date:** 2026-06-26  
**Version:** 1.0  
**Primary Language:** Go (Golang)  
**Depends On:** [Phase 4 — Shared Architecture](./PHASE-4-SHARED-ARCHITECTURE.md)

---

## Table of Contents

1. [System Context Diagram](#1-system-context-diagram)
2. [End-to-End Request Flows](#2-end-to-end-request-flows)
   - 2.1 Batch STT Transcription Flow
   - 2.2 Real-Time STT Streaming Flow
   - 2.3 TTS Synthesis Flow
   - 2.4 AI Agent Decision Flow
3. [Service-to-Service Communication Map](#3-service-to-service-communication-map)
4. [Data Flow Architecture](#4-data-flow-architecture)
5. [Database Architecture](#5-database-architecture)
6. [Storage Architecture](#6-storage-architecture)
7. [Kafka Event Flow Architecture](#7-kafka-event-flow-architecture)
8. [AI/ML Inference Architecture](#8-aiml-inference-architecture)
9. [Agentic Orchestration Architecture](#9-agentic-orchestration-architecture)
10. [Deployment Topology](#10-deployment-topology)
11. [Scaling Strategy](#11-scaling-strategy)
12. [Security Architecture](#12-security-architecture)
13. [Disaster Recovery & Backup Strategy](#13-disaster-recovery--backup-strategy)
14. [API Versioning Strategy](#14-api-versioning-strategy)

---

# 1. System Context Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         EXTERNAL ACTORS                                      │
│                                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌───────────────┐  │
│  │  Web Client  │  │ Mobile App   │  │  SDK Client  │  │ Webhook       │  │
│  │  (Browser)   │  │  (iOS/Droid) │  │  (Go/Python) │  │ Consumer      │  │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └───────▲───────┘  │
│         │                  │                  │                  │          │
└─────────┼──────────────────┼──────────────────┼──────────────────┼──────────┘
          │ HTTPS/REST       │ HTTPS/REST       │ HTTPS/REST       │ HTTPS POST
          │ WSS              │ WSS              │ gRPC (optional)  │
          ▼                  ▼                  ▼                  │
┌─────────────────────────────────────────────────────────────────────────────┐
│                                                                              │
│                    ┌───────────────────────────┐                             │
│                    │    ISTIO INGRESS GATEWAY   │                             │
│                    │    (TLS Termination)       │                             │
│                    └─────────────┬─────────────┘                             │
│                                  │                                            │
│  ┌──────────────────────────────────────────────────────────────────────┐   │
│  │                        UNIFIEDVOICE PLATFORM                         │   │
│  │                                                                      │   │
│  │   ┌─────────┐  ┌──────────┐  ┌──────────┐  ┌────────────────────┐  │   │
│  │   │  Auth   │  │ API      │  │ Billing  │  │  21 Microservices  │  │   │
│  │   │ Service │  │ Routes   │  │ Quota    │  │  (Go, gRPC/Kafka)  │  │   │
│  │   └─────────┘  └──────────┘  └──────────┘  └────────────────────┘  │   │
│  │                                                                      │   │
│  │   ┌───────────────────────────────────────────────────────────────┐  │   │
│  │   │                   INFRASTRUCTURE LAYER                        │  │   │
│  │   │  PostgreSQL │ Redis │ Kafka │ MinIO │ Elasticsearch │ Vault  │  │   │
│  │   └───────────────────────────────────────────────────────────────┘  │   │
│  │                                                                      │   │
│  │   ┌───────────────────────────────────────────────────────────────┐  │   │
│  │   │                   ML INFERENCE LAYER                          │  │   │
│  │   │  Kubeflow │ KServe │ Whisper │ Custom LLM │ TTS │ Pyannote  │  │   │
│  │   │  (GPU Node Pool — NVIDIA A100)                                │  │   │
│  │   └───────────────────────────────────────────────────────────────┘  │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐   │
│  │                      EXTERNAL API PROVIDERS                          │   │
│  │   ┌──────────┐  ┌──────────────┐  ┌──────────────┐  ┌────────────┐ │   │
│  │   │ OpenAI   │  │ Google Cloud │  │ Azure Cog.   │  │ Stripe     │ │   │
│  │   │ Whisper  │  │ Speech API   │  │ Services     │  │ (Billing)  │ │   │
│  │   └──────────┘  └──────────────┘  └──────────────┘  └────────────┘ │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│                      ON-PREMISE KUBERNETES CLUSTER                           │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

# 2. End-to-End Request Flows

## 2.1 Batch STT Transcription — Full Pipeline

This is the primary use case. A user uploads an audio file and receives a fully enriched transcript.

```
 Client                Gateway          Ingestion        Orchestrator       AI Agent
   │                     │                 │                  │               │
   │── POST /v1/audio ──►│                 │                  │               │
   │   upload (file +    │── Auth check ──►│(Auth Svc)        │               │
   │    metadata)        │◄─ OK ──────────│                  │               │
   │                     │── Quota check ─►│(Billing Svc)     │               │
   │                     │◄─ allowed ─────│                  │               │
   │                     │── Forward ─────►│                  │               │
   │                     │                 │                  │               │
   │                     │                 │── Validate file  │               │
   │                     │                 │── Extract meta   │               │
   │                     │                 │── Store → MinIO  │               │
   │                     │                 │── Insert DB row  │               │
   │                     │                 │                  │               │
   │◄── 202 {job_id} ───│◄────────────────│                  │               │
   │                     │                 │                  │               │
   │                     │                 │── Kafka: ───────►│               │
   │                     │                 │  job.created     │               │
   │                     │                 │                  │               │
   │                     │                 │                  │── Kafka: ────►│
   │                     │                 │                  │  plan request │
   │                     │                 │                  │               │
   │                     │                 │                  │               │── ReAct Loop:
   │                     │                 │                  │               │  1. get_audio_meta
   │                     │                 │                  │               │  2. get_tenant_cfg
   │                     │                 │                  │               │  3. get_gpu_status
   │                     │                 │                  │               │  4. Decision:
   │                     │                 │                  │               │     provider=local
   │                     │                 │                  │               │     model=whisper-v3
   │                     │                 │                  │               │     pipeline=[prep,
   │                     │                 │                  │               │      lang,stt,diar,
   │                     │                 │                  │               │      llm,notify]
   │                     │                 │                  │◄── plan ─────│
   │                     │                 │                  │               │
   │                     │                 │                  │── Dispatch ──►│
   │                     │                 │                  │  preprocessing│
```

```
 Orchestrator     Preprocessing     Lang Detect      STT Batch        KServe/Whisper
   │                  │                 │                │                  │
   │── Kafka: ───────►│                 │                │                  │
   │  dispatch.prep   │                 │                │                  │
   │                  │── GET MinIO     │                │                  │
   │                  │── FFmpeg transcode               │                  │
   │                  │── Chunk (30s)   │                │                  │
   │                  │── PUT MinIO     │                │                  │
   │                  │                 │                │                  │
   │◄── Kafka: ──────│                 │                │                  │
   │  prep.completed  │                 │                │                  │
   │  {chunk_manifest}│                 │                │                  │
   │                  │                 │                │                  │
   │── Kafka: ───────────────────────►│                │                  │
   │  dispatch.langdetect              │                │                  │
   │                  │                 │── gRPC to ────────────────────────►│
   │                  │                 │   KServe      │                  │
   │                  │                 │   (Whisper    │                  │
   │                  │                 │    lang head) │                  │
   │                  │                 │◄── "en" 0.97 ─────────────────────│
   │◄── Kafka: ──────────────────────│                │                  │
   │  langdetect.done │                 │                │                  │
   │  {lang: "en"}    │                 │                │                  │
   │                  │                 │                │                  │
   │── Kafka: ──────────────────────────────────────►│                  │
   │  dispatch.stt    │                 │                │                  │
   │  {chunks, lang,  │                 │                │                  │
   │   provider:local}│                 │                │                  │
   │                  │                 │                │── gRPC to ──────►│
   │                  │                 │                │   KServe         │
   │                  │                 │                │   (Whisper       │
   │                  │                 │                │    large-v3)     │
   │                  │                 │                │                  │
   │                  │                 │                │   (per chunk,    │
   │                  │                 │                │    parallel on   │
   │                  │                 │                │    GPU workers)  │
   │                  │                 │                │                  │
   │                  │                 │                │◄── segments ────│
   │                  │                 │                │   per chunk      │
   │                  │                 │                │                  │
   │                  │                 │                │── Merge chunks   │
   │                  │                 │                │── Resolve overlap│
   │                  │                 │                │                  │
   │◄── Kafka: ──────────────────────────────────────│                  │
   │  stt.completed   │                 │                │                  │
   │  {segments,       │                 │                │                  │
   │   confidence}     │                 │                │                  │
```

```
 Orchestrator     Diarization      LLM PostProc     Transcript Mgmt   Notification
   │                  │                │                  │                │
   │── Kafka: ───────►│                │                  │                │
   │  dispatch.diar   │                │                  │                │
   │                  │── gRPC KServe  │                  │                │
   │                  │   (pyannote)   │                  │                │
   │                  │── Speaker map  │                  │                │
   │                  │── Merge with   │                  │                │
   │                  │   STT segments │                  │                │
   │◄── Kafka: ──────│                │                  │                │
   │  diar.completed  │                │                  │                │
   │  {speakers,       │                │                  │                │
   │   attributed_segs}│                │                  │                │
   │                  │                │                  │                │
   │── Kafka: ───────────────────────►│                  │                │
   │  dispatch.llm    │                │                  │                │
   │                  │                │── gRPC KServe   │                │
   │                  │                │   (Custom LLM)  │                │
   │                  │                │                  │                │
   │                  │                │── Summarize     │                │
   │                  │                │── Extract entities                │
   │                  │                │── Action items  │                │
   │                  │                │── Smart punct.  │                │
   │                  │                │── PII scan      │                │
   │                  │                │                  │                │
   │◄── Kafka: ──────────────────────│                  │                │
   │  llm.enrichment  │                │                  │                │
   │  .completed       │                │                  │                │
   │                  │                │                  │                │
   │── Kafka: ──────────────────────────────────────►│                │
   │  jobs.lifecycle   │                │                  │                │
   │  (status:completed)│               │                  │                │
   │                  │                │                  │── Assemble     │
   │                  │                │                  │   transcript   │
   │                  │                │                  │── Store in PG  │
   │                  │                │                  │── Index in ES  │
   │                  │                │                  │                │
   │── Kafka: ──────────────────────────────────────────────────────────►│
   │  jobs.lifecycle   │                │                  │                │
   │  (completed)      │                │                  │── Webhook POST│
   │                  │                │                  │── Email (if)  │
   │                  │                │                  │                │
```

**Complete Batch STT Timeline (1-hour audio file):**

```
Time ──────────────────────────────────────────────────────────────────►

0s          2s         60s        62s       ~18min    ~20min    ~22min    ~25min
│           │           │          │          │         │         │         │
▼           ▼           ▼          ▼          ▼         ▼         ▼         ▼
Upload  →  Validate → Preprocess → LangDet → STT   → Diarize → LLM   → Done
& Ingest   & Store    (transcode,  (2s)      (Whisper  (~5min)   Enrich   + Notify
(2s)       (1s)       chunk)                  large-v3           (~3min)
                      (~60s)                  GPU,
                                             parallel
                                             chunks)
                                             (~15min)

Total: ~25 minutes for 1-hour audio (with GPU)
```

---

## 2.2 Real-Time STT Streaming Flow

```
 Client                 Gateway          STT Streaming       KServe
   │                      │                   │               (faster-whisper)
   │                      │                   │                   │
   │── WSS Upgrade ──────►│                   │                   │
   │   /v1/stream/stt     │── JWT Validate ──►│                   │
   │   ?token=jwt_xxx     │◄── OK ────────────│                   │
   │                      │── WSS Forward ───►│                   │
   │                      │                   │                   │
   │◄── WSS Connected ───│◄──────────────────│                   │
   │                      │                   │                   │
   │── SessionConfig ────►│─────────────────►│                   │
   │   {lang: "en",       │                   │── Init session    │
   │    provider: "local"} │                   │── Load hot-words  │
   │                      │                   │── Connect KServe ──────────►│
   │                      │                   │                   │          │
   │── Audio Frame ──────►│─────────────────►│                   │          │
   │   (100ms PCM chunk)  │                   │── Buffer frames   │          │
   │                      │                   │── Silero VAD      │          │
   │── Audio Frame ──────►│─────────────────►│   (speech=true)   │          │
   │                      │                   │                   │          │
   │── Audio Frame ──────►│─────────────────►│── Send to ───────────────────►│
   │                      │                   │   faster-whisper  │          │
   │                      │                   │                   │          │
   │                      │                   │◄── Partial ────────────────────│
   │◄── Partial Result ──│◄──────────────────│   "Hello how"     │          │
   │   {type: "partial",  │                   │                   │          │
   │    text: "Hello how"}│                   │                   │          │
   │                      │                   │                   │          │
   │── Audio Frame ──────►│─────────────────►│── Send to ───────────────────►│
   │                      │                   │                   │          │
   │◄── Partial Result ──│◄──────────────────│◄── Partial ────────────────────│
   │   "Hello how are"    │                   │                   │          │
   │                      │                   │                   │          │
   │   (silence > 1s)     │                   │── Endpoint detect │          │
   │                      │                   │                   │          │
   │◄── Final Result ────│◄──────────────────│◄── Final ──────────────────────│
   │   {type: "final",    │                   │                   │
   │    text: "Hello,     │                   │                   │
   │     how are you?",   │                   │                   │
   │    start_ms: 0,      │                   │                   │
   │    end_ms: 2100,     │                   │                   │
   │    words: [...]}     │                   │                   │
   │                      │                   │                   │
   │   ... continues ...  │                   │                   │
   │                      │                   │                   │
   │── EndOfStream ──────►│─────────────────►│                   │
   │   {type: "eos"}      │                   │── Flush final     │
   │                      │                   │── Compute usage   │
   │                      │                   │── Kafka: usage    │
   │◄── SessionEnd ──────│◄──────────────────│                   │
   │   {type: "end",      │                   │                   │
   │    transcript: "...", │                   │                   │
   │    duration: 45000,  │                   │                   │
   │    word_count: 312}  │                   │                   │
   │                      │                   │                   │
   │◄── WSS Close ───────│◄──────────────────│                   │
```

**Latency Breakdown:**

```
Audio-in → VAD decision:       ~10ms
VAD → Whisper inference start: ~5ms
Whisper inference (partial):   ~100-200ms
Result → WebSocket write:      ~5ms
─────────────────────────────────────
Total partial result latency:  ~120-220ms  (target: < 300ms ✓)

Endpoint detection → final:    ~300-500ms  (target: < 500ms ✓)
```

---

## 2.3 TTS Synthesis Flow

```
 Client              Gateway          TTS Service         KServe (VITS)    MinIO
   │                    │                  │                   │              │
   │── POST /v1/tts ───►│                  │                   │              │
   │   /synthesize       │── Auth ─────────►│                   │              │
   │   {text: "Hello..", │── Quota ────────►│                   │              │
   │    voice: "en-f-1", │── Forward ──────►│                   │              │
   │    format: "mp3"}   │                  │                   │              │
   │                    │                  │── Check cache     │              │
   │                    │                  │   (Redis: miss)   │              │
   │                    │                  │                   │              │
   │                    │                  │── Chunk text      │              │
   │                    │                  │   (sentence split)│              │
   │                    │                  │                   │              │
   │                    │                  │── gRPC Infer ────►│              │
   │                    │                  │   (per chunk)     │              │
   │                    │                  │                   │── VITS       │
   │                    │                  │                   │   inference  │
   │                    │                  │◄── WAV audio ─────│              │
   │                    │                  │                   │              │
   │                    │                  │── Concatenate     │              │
   │                    │                  │── Convert → MP3   │              │
   │                    │                  │                   │              │
   │                    │                  │── Store → MinIO ─────────────────►│
   │                    │                  │── Cache hash      │              │
   │                    │                  │── Kafka: usage    │              │
   │                    │                  │                   │              │
   │◄── 200 ───────────│◄─────────────────│                   │              │
   │   {audio_url:       │                  │                   │              │
   │    "/dl/tts/abc.mp3",│                 │                   │              │
   │    duration_ms: 4200,│                 │                   │              │
   │    format: "mp3"}    │                 │                   │              │
```

**Streaming TTS Variant:**

```
 Client              Gateway          TTS Service         KServe (VITS)
   │                    │                  │                   │
   │── POST /v1/tts ───►│                  │                   │
   │   /synthesize-stream│                 │                   │
   │                    │                  │                   │
   │                    │                  │── Chunk text      │
   │                    │                  │── gRPC Infer ────►│
   │                    │                  │   (chunk 1)       │
   │                    │                  │◄── WAV chunk ─────│
   │◄── Audio chunk 1 ──│◄─────────────────│                   │
   │   (chunked transfer)│                 │                   │
   │                    │                  │── gRPC Infer ────►│
   │                    │                  │   (chunk 2)       │
   │                    │                  │◄── WAV chunk ─────│
   │◄── Audio chunk 2 ──│◄─────────────────│                   │
   │                    │                  │                   │
   │   ... continues ... │                 │                   │
   │                    │                  │                   │
   │◄── Final chunk ────│◄─────────────────│                   │
   │   (EOF)             │                 │                   │

First-byte latency: < 500ms (target ✓)
```

---

## 2.4 AI Agent Decision Flow (Provider Routing)

```
 Job Orchestrator         AI Agent Orchestrator              Tools (gRPC)
       │                           │                              │
       │── gRPC: RouteProvider ───►│                              │
       │   {job_id, audio_meta,    │                              │
       │    tenant_config}         │                              │
       │                           │                              │
       │                           │══════ ReAct Loop ════════════│
       │                           │                              │
       │                           │── Step 1: Observe ──────────►│
       │                           │   "New job, 45min audio,     │
       │                           │    tenant prefers local"     │
       │                           │                              │
       │                           │── Step 2: Think              │
       │                           │   "Need to check GPU avail  │
       │                           │    before committing local"  │
       │                           │                              │
       │                           │── Step 3: Act ──────────────►│
       │                           │   get_gpu_availability()     │
       │                           │◄── {node10: 2 free,  ───────│
       │                           │     node11: 0 free,          │
       │                           │     queue_depth: 8}          │
       │                           │                              │
       │                           │── Step 4: Think              │
       │                           │   "2 GPUs free, queue=8,     │
       │                           │    45min audio = ~15 chunks  │
       │                           │    = ~7min on 2 GPUs.        │
       │                           │    Local is feasible."       │
       │                           │                              │
       │                           │── Step 5: Act ──────────────►│
       │                           │   get_provider_costs(        │
       │                           │     "local", 45)             │
       │                           │◄── {cost: $0.12/gpu-hr ─────│
       │                           │     = ~$0.02}                │
       │                           │                              │
       │                           │── Step 6: Act ──────────────►│
       │                           │   get_provider_costs(        │
       │                           │     "openai", 45)            │
       │                           │◄── {cost: $0.006/min ────────│
       │                           │     = ~$0.27}                │
       │                           │                              │
       │                           │── Step 7: Think              │
       │                           │   "Local: $0.02, 7min wait   │
       │                           │    OpenAI: $0.27, ~2min      │
       │                           │    Tenant prefers local.     │
       │                           │    Local is cheaper + pref.  │
       │                           │    Decision: local whisper"  │
       │                           │                              │
       │                           │── Step 8: Finish             │
       │                           │                              │
       │                           │══════════════════════════════│
       │                           │                              │
       │                           │── Log DecisionTrace → ES    │
       │                           │                              │
       │◄── ProviderDecision ──────│                              │
       │   {provider: "local",     │                              │
       │    model: "whisper-v3",   │                              │
       │    confidence: 0.92,      │                              │
       │    reasoning: "..."}      │                              │
       │                           │                              │
       │── Dispatch to STT Batch   │                              │
       │   with provider=local     │                              │
```

**Agent Failure Recovery Flow:**

```
 Kafka: stt.failed        Recovery Agent                    Tools
       │                        │                              │
       │── {job_id,             │                              │
       │   error: OOM,          │                              │
       │   provider: local} ───►│                              │
       │                        │                              │
       │                        │── Step 1: Observe            │
       │                        │   "STT failed: GPU OOM       │
       │                        │    on local whisper-v3"       │
       │                        │                              │
       │                        │── Step 2: get_job_history ──►│
       │                        │◄── {attempts: 1,  ───────────│
       │                        │     chunk_size: 30s}         │
       │                        │                              │
       │                        │── Step 3: Think              │
       │                        │   "OOM on large-v3.          │
       │                        │    Options:                   │
       │                        │    a) Retry with medium model│
       │                        │    b) Reduce chunk size      │
       │                        │    c) Fallback to OpenAI API │
       │                        │    Try (a) first — cheaper"  │
       │                        │                              │
       │                        │── Step 4: retry_job ─────────►│
       │                        │   {model: "whisper-medium",  │
       │                        │    provider: "local"}        │
       │                        │◄── {new_attempt_id} ─────────│
       │                        │                              │
       │                        │── Log to ES                  │
       │                        │   confidence: 0.85           │
```

---

# 3. Service-to-Service Communication Map

## 3.1 Synchronous Communication (gRPC)

```
┌────────────────────────────────────────────────────────────────────────┐
│                    gRPC COMMUNICATION MAP                              │
├────────────────────────────────────────────────────────────────────────┤
│                                                                        │
│  Caller                        Callee              Method              │
│  ──────────────────────────── ─────────────────── ──────────────────── │
│  API Gateway                → Auth Service        ValidateToken        │
│  API Gateway                → Auth Service        ValidateAPIKey       │
│  API Gateway                → Billing Service     CheckQuota           │
│                                                                        │
│  Ingestion Service          → Storage Service     Upload               │
│  Ingestion Service          → Billing Service     CheckQuota           │
│                                                                        │
│  STT Batch Service          → KServe              Infer (Whisper)      │
│  STT Batch Service          → Lang Detect Svc     DetectLanguage       │
│  STT Batch Service          → Vocab Config Svc    GetTenantConfig      │
│  STT Batch Service          → Agent Orchestrator  RouteProvider        │
│                                                                        │
│  STT Streaming Service      → KServe              Infer (faster-whisp) │
│  STT Streaming Service      → Lang Detect Svc     DetectLanguage       │
│  STT Streaming Service      → Vocab Config Svc    GetVocabulary        │
│                                                                        │
│  TTS Service                → KServe              Infer (VITS/Piper)   │
│  TTS Service                → Storage Service     Upload               │
│  TTS Service                → Vocab Config Svc    GetTenantConfig      │
│                                                                        │
│  Diarization Service        → KServe              Infer (pyannote)     │
│  Diarization Service        → Storage Service     Download             │
│                                                                        │
│  Language Detect Service    → KServe              Infer (Whisper lang) │
│                                                                        │
│  Translation Service        → KServe              Infer (NLLB-200)     │
│  Translation Service        → Vocab Config Svc    GetGlossary          │
│                                                                        │
│  LLM PostProcessing        → KServe              Infer (Custom LLM)   │
│  LLM PostProcessing        → Vocab Config Svc    GetPromptTemplates   │
│                                                                        │
│  Job Orchestrator           → Agent Orchestrator  PlanPipeline         │
│  Job Orchestrator           → Agent Orchestrator  RouteProvider        │
│                                                                        │
│  Agent Orchestrator         → KServe              Infer (Custom LLM)   │
│  Agent Orchestrator         → All services        RegisteredTools      │
│                                                                        │
│  Admin Service              → All services        HealthCheck          │
│  Admin Service              → Kubeflow ML Svc     ModelOperations      │
│                                                                        │
└────────────────────────────────────────────────────────────────────────┘
```

## 3.2 Asynchronous Communication (Kafka)

```
┌────────────────────────────────────────────────────────────────────────┐
│                     KAFKA EVENT FLOW MAP                               │
├────────────────────────────────────────────────────────────────────────┤
│                                                                        │
│  Producer                  Topic                     Consumers          │
│  ──────────────────────── ────────────────────────── ────────────────── │
│  Ingestion Svc           → ingestion.jobs.created   → Orchestrator     │
│                                                                        │
│  Orchestrator            → dispatch.preprocessing   → Preprocessing    │
│  Orchestrator            → dispatch.stt             → STT Batch        │
│  Orchestrator            → dispatch.diarization     → Diarization      │
│  Orchestrator            → dispatch.llm             → LLM PostProc     │
│  Orchestrator            → dispatch.translation     → Translation      │
│                                                                        │
│  Preprocessing           → preprocessing.completed  → Orchestrator     │
│  Preprocessing           → preprocessing.failed     → Orchestrator,    │
│                                                       Recovery Agent   │
│                                                                        │
│  STT Batch               → stt.completed            → Orchestrator,    │
│                                                       Transcript Mgmt  │
│  STT Batch               → stt.failed               → Orchestrator,    │
│                                                       Recovery Agent   │
│                                                                        │
│  Diarization             → diarization.completed    → Orchestrator,    │
│                                                       Transcript Mgmt  │
│                                                                        │
│  LLM PostProc            → llm.enrichment.completed → Orchestrator,    │
│                                                       Transcript Mgmt  │
│                                                                        │
│  Translation             → translation.completed    → Orchestrator,    │
│                                                       Transcript Mgmt  │
│                                                                        │
│  Orchestrator            → jobs.lifecycle           → Notification,    │
│                                                       Analytics,       │
│                                                       Billing          │
│                                                                        │
│  STT Batch               → usage.stt               → Billing          │
│  STT Streaming           → usage.streaming          → Billing          │
│  TTS Service             → usage.tts               → Billing          │
│  Storage Service         → usage.storage            → Billing          │
│                                                                        │
│  Auth Service            → auth.events              → Analytics,       │
│                                                       Notification     │
│                                                                        │
│  Billing Service         → billing.alerts           → Notification     │
│                                                                        │
│  Admin / Config          → config.updated           → All services     │
│                                                       (cache invalidate)│
│                                                                        │
│  Agent Orchestrator      → agent.escalations        → Notification     │
│                                                                        │
│  Transcript Mgmt         → transcript.events        → Analytics        │
│                                                                        │
│  Kubeflow ML             → model.events             → Admin,           │
│                                                       Agent Orch       │
│                                                                        │
│  All failed topics       → dlq.{service}            → Admin (manual)   │
│                                                                        │
└────────────────────────────────────────────────────────────────────────┘
```

---

# 4. Data Flow Architecture

## 4.1 Audio Data Flow (Object Storage)

```
                           MinIO Object Storage
┌─────────────────────────────────────────────────────────────────────────┐
│                                                                         │
│  Bucket: unifiedvoice-audio                                             │
│                                                                         │
│  /{tenant_id}/                                                          │
│      ├── raw/                          ← Ingestion Service writes       │
│      │   └── {job_id}/                                                  │
│      │       └── original_audio.mp3    (retained 90 days, then archive) │
│      │                                                                  │
│      ├── preprocessed/                 ← Preprocessing Service writes   │
│      │   └── {job_id}/                                                  │
│      │       ├── chunk_000.wav         (deleted after 24 hours)         │
│      │       ├── chunk_001.wav                                          │
│      │       └── chunk_NNN.wav                                          │
│      │                                                                  │
│      ├── tts/                          ← TTS Service writes             │
│      │   └── {request_id}.mp3          (retained per policy)            │
│      │                                                                  │
│      └── exports/                      ← Transcript Mgmt writes        │
│          └── {transcript_id}/                                           │
│              ├── transcript.srt                                         │
│              ├── transcript.pdf                                         │
│              └── transcript.docx                                        │
│                                                                         │
│  Bucket: unifiedvoice-models                                            │
│      ├── whisper/large-v3/v1.0/        ← KServe reads                  │
│      ├── whisper/medium/v1.0/                                           │
│      ├── custom-llm/v1.0/                                               │
│      ├── vits-tts/v1.0/                                                 │
│      ├── pyannote/v3.1/                                                 │
│      └── nllb-200/v1.0/                                                 │
│                                                                         │
│  Bucket: unifiedvoice-backups                                           │
│      ├── postgres/daily/                                                │
│      └── elasticsearch/snapshots/                                       │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

## 4.2 Metadata Flow (PostgreSQL)

```
                        PostgreSQL Cluster
┌──────────────────────────────────────────────────────────────────┐
│                                                                  │
│  unifiedvoice_auth                                               │
│  ├── users ──────────────────── User identity + credentials      │
│  ├── organizations ──────────── Tenant/org hierarchy             │
│  ├── org_members ────────────── User-org membership + roles      │
│  ├── api_keys ───────────────── Hashed API keys                  │
│  ├── login_attempts ─────────── Brute force tracking             │
│  └── auth_audit_log ─────────── Auth event history               │
│                                                                  │
│  unifiedvoice_ingestion                                          │
│  └── jobs ───────────────────── Job metadata + status            │
│                                                                  │
│  unifiedvoice_stt                                                │
│  ├── stt_results ────────────── Per-job transcription results    │
│  ├── provider_usage ─────────── Per-tenant provider metrics      │
│  └── streaming_sessions ─────── Streaming session records        │
│                                                                  │
│  unifiedvoice_transcript                                         │
│  ├── transcripts ────────────── Transcript metadata              │
│  ├── transcript_versions ─────── Version history (JSONB segs)    │
│  ├── transcript_annotations ──── User comments                   │
│  └── folders ────────────────── Folder hierarchy                 │
│                                                                  │
│  unifiedvoice_config                                             │
│  ├── vocabularies ───────────── Custom word lists                │
│  ├── glossaries ─────────────── Translation term pairs           │
│  ├── tenant_configs ─────────── Per-tenant settings (JSONB)      │
│  └── config_audit_log ────────── Config change history           │
│                                                                  │
│  unifiedvoice_orchestrator                                       │
│  ├── job_steps ──────────────── Per-step execution records       │
│  └── dead_letter_jobs ────────── Failed jobs for review          │
│                                                                  │
│  unifiedvoice_billing                                            │
│  ├── usage_events ───────────── Raw usage (partitioned monthly)  │
│  ├── usage_summaries ─────────── Rolled-up metrics               │
│  ├── plans ──────────────────── Plan definitions                 │
│  ├── tenant_subscriptions ────── Active subscriptions            │
│  └── licenses ───────────────── On-prem license keys             │
│                                                                  │
│  unifiedvoice_notification                                       │
│  ├── webhook_registrations ───── Tenant webhook URLs             │
│  ├── webhook_deliveries ──────── Delivery attempt log            │
│  └── in_app_notifications ────── User notification inbox         │
│                                                                  │
│  unifiedvoice_analytics                                          │
│  ├── analytics_events ────────── Raw events (partitioned daily)  │
│  └── analytics_rollups ───────── Pre-aggregated metrics          │
│                                                                  │
│  unifiedvoice_admin                                              │
│  ├── feature_flags ──────────── Global feature flags             │
│  ├── tenant_feature_overrides ── Per-tenant flag overrides       │
│  ├── global_config ──────────── System-wide settings             │
│  └── admin_audit_log ─────────── Admin action history            │
│                                                                  │
│  unifiedvoice_agent                                              │
│  ├── agent_decisions ─────────── Decision audit trail            │
│  ├── tool_registry ──────────── Registered agent tools           │
│  └── agent_feedback ─────────── Outcome data for learning        │
│                                                                  │
│  unifiedvoice_llm                                                │
│  ├── enrichment_results ──────── LLM enrichment outputs          │
│  └── prompt_templates ────────── Configurable prompts            │
│                                                                  │
│  unifiedvoice_ml                                                 │
│  ├── model_catalog ──────────── Model registry                   │
│  ├── model_versions ─────────── Version history + artifacts      │
│  ├── training_runs ──────────── Experiment tracking              │
│  └── gpu_allocations ─────────── GPU resource tracking           │
│                                                                  │
└──────────────────────────────────────────────────────────────────┘

Total tables: ~45
Read replicas: Analytics and Transcript search queries route to replica
```

---

# 5. Database Architecture

## 5.1 PostgreSQL Topology

```
┌──────────────────────────────────────────────────────┐
│                PostgreSQL HA Cluster                   │
│                                                        │
│  ┌────────────────┐     WAL Streaming    ┌──────────┐ │
│  │   PRIMARY      │ ──────────────────►  │ REPLICA  │ │
│  │   (Read/Write) │                      │ (Read)   │ │
│  │                │                      │          │ │
│  │ All write      │                      │ Heavy    │ │
│  │ operations     │                      │ read     │ │
│  │                │                      │ queries: │ │
│  │                │                      │ -Search  │ │
│  │                │                      │ -Analyt. │ │
│  │                │                      │ -Reports │ │
│  └───────┬────────┘                      └────┬─────┘ │
│          │                                    │       │
│          ▼                                    ▼       │
│  ┌────────────────────────────────────────────────┐  │
│  │              PgBouncer (Connection Pool)        │  │
│  │              pool_mode = transaction            │  │
│  │              max_client_conn = 500              │  │
│  │              default_pool_size = 20             │  │
│  └────────────────────────────────────────────────┘  │
│          │                                    │       │
│     Write Pool                          Read Pool     │
│     (Services)                          (Analytics,   │
│                                          Search)      │
└──────────────────────────────────────────────────────┘
```

## 5.2 Partitioning Strategy

```sql
-- usage_events: partitioned by month for efficient querying and retention
CREATE TABLE usage_events (
    event_id    VARCHAR(26),
    tenant_id   VARCHAR(64) NOT NULL,
    resource    VARCHAR(32) NOT NULL,
    quantity    BIGINT NOT NULL,
    timestamp   TIMESTAMPTZ NOT NULL
) PARTITION BY RANGE (timestamp);

CREATE TABLE usage_events_2026_06 PARTITION OF usage_events
    FOR VALUES FROM ('2026-06-01') TO ('2026-07-01');
CREATE TABLE usage_events_2026_07 PARTITION OF usage_events
    FOR VALUES FROM ('2026-07-01') TO ('2026-08-01');
-- Auto-created by cron job 30 days ahead

-- analytics_events: partitioned by day
CREATE TABLE analytics_events (
    event_id    VARCHAR(26),
    tenant_id   VARCHAR(64) NOT NULL,
    event_type  VARCHAR(64) NOT NULL,
    dimensions  JSONB,
    value       DOUBLE PRECISION,
    timestamp   TIMESTAMPTZ NOT NULL
) PARTITION BY RANGE (timestamp);
-- Daily partitions, auto-dropped after 90 days
```

---

# 6. Storage Architecture

## 6.1 MinIO Cluster Topology

```
┌──────────────────────────────────────────────────────────────┐
│                    MinIO Distributed Cluster                   │
│                                                                │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐    │
│  │ Node 1   │  │ Node 2   │  │ Node 3   │  │ Node 4   │    │
│  │ 25TB HDD │  │ 25TB HDD │  │ 25TB HDD │  │ 25TB HDD │    │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘    │
│                                                                │
│  Erasure Coding: EC:4 (4 data + 4 parity shards)             │
│  Usable Capacity: ~50TB (100TB raw / 2x EC overhead)          │
│  Durability: 99.999999999% (11 nines)                         │
│  Availability: Tolerates loss of 4 drives or 2 nodes          │
│                                                                │
│  Encryption: SSE-S3 (AES-256, keys from Vault)                │
│  Versioning: Enabled on models bucket                          │
│  Lifecycle: Configured per bucket (see Data Flow section)      │
│                                                                │
│  Access: S3-compatible API (MinIO Go SDK)                      │
│  Internal endpoint: minio.unifiedvoice-infra:9000              │
│  Console: minio-console.unifiedvoice-infra:9001                │
└──────────────────────────────────────────────────────────────┘
```

---

# 7. Kafka Event Flow Architecture

## 7.1 Kafka Cluster Topology

```
┌──────────────────────────────────────────────────────┐
│                  Kafka Cluster (KRaft)                 │
│                                                        │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐     │
│  │ Broker 1   │  │ Broker 2   │  │ Broker 3   │     │
│  │ (combined  │  │ (combined  │  │ (combined  │     │
│  │  controller │  │  controller │  │  controller │     │
│  │  + broker)  │  │  + broker)  │  │  + broker)  │     │
│  └────────────┘  └────────────┘  └────────────┘     │
│                                                        │
│  Mode: KRaft (no ZooKeeper)                            │
│  Replication Factor: 3                                  │
│  Min In-Sync Replicas: 2                                │
│  Default Partitions: 12                                  │
│  Log Retention: 7 days (default), 3 days (high volume) │
│  Compression: Snappy                                     │
│  Message Format: Protobuf (via proto/ definitions)      │
└──────────────────────────────────────────────────────┘
```

## 7.2 Job Pipeline Event Flow

```
ingestion.jobs.created
        │
        ▼
  ┌─────────────┐
  │ Orchestrator │──── Plan request ──► Agent Orchestrator
  └──────┬──────┘◄─── Pipeline plan ──┘
         │
         │ dispatch.preprocessing
         ▼
  ┌─────────────┐
  │Preprocessing│
  └──────┬──────┘
         │ preprocessing.completed
         ▼
  ┌─────────────┐     dispatch.langdetect
  │ Orchestrator │────────────────────────► ┌─────────────┐
  └──────┬──────┘◄────────────────────────  │ Lang Detect │
         │ dispatch.stt                     └─────────────┘
         │ (with language + provider decision from Agent)
         ▼
  ┌─────────────┐
  │  STT Batch  │
  └──────┬──────┘
         │ stt.completed
         ▼
  ┌─────────────┐     dispatch.diarization
  │ Orchestrator │────────────────────────► ┌─────────────┐
  └──────┬──────┘◄────────────────────────  │ Diarization │
         │ dispatch.llm                     └─────────────┘
         ▼
  ┌─────────────┐
  │ LLM PostProc│
  └──────┬──────┘
         │ llm.enrichment.completed
         ▼
  ┌─────────────┐     (optional) dispatch.translation
  │ Orchestrator │────────────────────────► ┌─────────────┐
  └──────┬──────┘◄────────────────────────  │ Translation │
         │                                  └─────────────┘
         │ jobs.lifecycle (completed)
         ├────────────────────────────────► Transcript Mgmt (assemble + store)
         ├────────────────────────────────► Notification (webhook + email)
         ├────────────────────────────────► Billing (record usage)
         └────────────────────────────────► Analytics (record metrics)
```

---

# 8. AI/ML Inference Architecture

## 8.1 KServe Model Serving Topology

```
┌──────────────────────────────────────────────────────────────────────┐
│                    GPU Node Pool (unifiedvoice-ml namespace)          │
│                                                                      │
│  ┌─────────────── Node 10 (4x A100 80GB) ──────────────────────┐   │
│  │                                                               │   │
│  │  GPU 0: Whisper large-v3 (replica 1)    ~10GB VRAM           │   │
│  │  GPU 1: Whisper large-v3 (replica 2)    ~10GB VRAM           │   │
│  │  GPU 2: Custom LLM (7B-13B)             ~24-48GB VRAM        │   │
│  │  GPU 3: Custom LLM (continued / TTS)    ~24GB / ~4GB         │   │
│  │                                                               │   │
│  └───────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌─────────────── Node 11 (4x A100 80GB) ──────────────────────┐   │
│  │                                                               │   │
│  │  GPU 0: Whisper large-v3 (replica 3)    ~10GB VRAM           │   │
│  │  GPU 1: faster-whisper (streaming)       ~6GB VRAM           │   │
│  │  GPU 2: VITS TTS                         ~4GB VRAM           │   │
│  │         + pyannote diarization           ~4GB VRAM           │   │
│  │  GPU 3: NLLB-200 translation             ~8GB VRAM           │   │
│  │         + Language detection (shared)     ~0GB (shares Whisp) │   │
│  │                                                               │   │
│  └───────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌─────────────── Node 12 (4x A100 80GB) — Overflow ───────────┐   │
│  │  Auto-scaled replicas based on queue depth                    │   │
│  │  GPU 0-3: Additional Whisper / LLM replicas as needed        │   │
│  └───────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌─────────────── Node 13 (4x A100 80GB) — Training ───────────┐   │
│  │  Reserved for Kubeflow training pipelines (Whisper fine-tune) │   │
│  │  Preemptible by inference during peak load                    │   │
│  └───────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  KServe Autoscaling:                                                  │
│  ┌────────────────────────────────────────────────────────────────┐  │
│  │ Model              │ Min │ Max │ Scale Metric      │ Target   │  │
│  │ whisper-large-v3   │  1  │  8  │ concurrency       │    5     │  │
│  │ faster-whisper     │  1  │  4  │ concurrency       │   10     │  │
│  │ custom-llm         │  1  │  4  │ concurrency       │    3     │  │
│  │ vits-tts           │  1  │  4  │ concurrency       │   10     │  │
│  │ pyannote           │  0  │  4  │ concurrency       │    5     │  │
│  │ nllb-200           │  0  │  2  │ concurrency       │    5     │  │
│  └────────────────────────────────────────────────────────────────┘  │
│  (pyannote & nllb: scale-to-zero when idle, cold start < 60s)       │
│                                                                      │
└──────────────────────────────────────────────────────────────────────┘
```

## 8.2 Inference Request Routing

```
┌──────────────┐                    ┌──────────────────────────────┐
│ Go Service   │── gRPC ──────────► │ KServe Inference Gateway     │
│ (STT Batch)  │                    │ (Istio VirtualService)       │
└──────────────┘                    └──────────┬───────────────────┘
                                               │
                                    ┌──────────▼───────────────────┐
                                    │    Istio Traffic Splitting    │
                                    │                               │
                                    │  A/B Testing Mode:            │
                                    │    90% → whisper-v3-prod      │
                                    │    10% → whisper-v3-candidate │
                                    │                               │
                                    │  Canary Mode:                 │
                                    │    95% → v1.0 (stable)        │
                                    │     5% → v1.1 (canary)        │
                                    └──────────────────────────────┘
```

---

# 9. Agentic Orchestration Architecture

## 9.1 Agent System Overview

```
┌──────────────────────────────────────────────────────────────────────┐
│                   AI AGENT ORCHESTRATOR SERVICE                       │
│                                                                      │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                    AGENT RUNTIME (Go)                        │    │
│  │                                                              │    │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │    │
│  │  │  Planning     │  │  Routing     │  │  Recovery    │     │    │
│  │  │  Agent        │  │  Agent       │  │  Agent       │     │    │
│  │  │              │  │              │  │              │     │    │
│  │  │  Decides     │  │  Picks       │  │  Diagnoses   │     │    │
│  │  │  pipeline    │  │  provider    │  │  failures,   │     │    │
│  │  │  steps for   │  │  (local vs   │  │  retries w/  │     │    │
│  │  │  each job    │  │  API) per    │  │  alternative │     │    │
│  │  │              │  │  job         │  │  strategy    │     │    │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘     │    │
│  │         │                  │                  │              │    │
│  │  ┌──────▼──────────────────▼──────────────────▼───────┐     │    │
│  │  │                 TOOL REGISTRY                       │     │    │
│  │  │                                                     │     │    │
│  │  │  ┌─────────────┐  ┌─────────────┐  ┌────────────┐ │     │    │
│  │  │  │get_gpu_avail│  │get_queue    │  │retry_job   │ │     │    │
│  │  │  │get_tenant_  │  │ _depth      │  │skip_step   │ │     │    │
│  │  │  │ config      │  │get_provider │  │escalate    │ │     │    │
│  │  │  │get_audio_   │  │ _health     │  │get_job_    │ │     │    │
│  │  │  │ metadata    │  │get_provider │  │ history    │ │     │    │
│  │  │  │get_model_   │  │ _costs      │  │compare_    │ │     │    │
│  │  │  │ catalog     │  │get_tenant_  │  │ transcripts│ │     │    │
│  │  │  │             │  │ _budget     │  │            │ │     │    │
│  │  │  └─────────────┘  └─────────────┘  └────────────┘ │     │    │
│  │  └────────────────────────┬───────────────────────────┘     │    │
│  │                           │ gRPC calls to registered        │    │
│  │                           │ service endpoints               │    │
│  │  ┌────────────────────────▼───────────────────────────┐     │    │
│  │  │             CUSTOM LLM (via KServe)                 │     │    │
│  │  │             Reasoning Engine for all agents         │     │    │
│  │  │             ReAct prompt → Think → Act → Observe    │     │    │
│  │  └─────────────────────────────────────────────────────┘     │    │
│  └──────────────────────────────────────────────────────────────┘    │
│                                                                      │
│  ┌──────────────────────────────────────────────────────────────┐    │
│  │                    DECISION STORE                             │    │
│  │                                                               │    │
│  │  PostgreSQL: agent_decisions (structured metadata)            │    │
│  │  Elasticsearch: full reasoning traces (searchable)            │    │
│  │                                                               │    │
│  └──────────────────────────────────────────────────────────────┘    │
│                                                                      │
│  ┌──────────────┐  ┌──────────────┐                                  │
│  │ Quality Agent │  │ Cost Optim.  │  (P1 — future)                  │
│  │ (monitors    │  │ Agent        │                                  │
│  │  confidence) │  │ (budget      │                                  │
│  │              │  │  tracking)   │                                  │
│  └──────────────┘  └──────────────┘                                  │
│                                                                      │
└──────────────────────────────────────────────────────────────────────┘
```

## 9.2 Agent-Job Orchestrator Interaction

```
┌──────────────────────────────────────────────────────────────────────┐
│                 JOB LIFECYCLE WITH AGENT COORDINATION                 │
│                                                                      │
│  New Job Arrives                                                      │
│       │                                                               │
│       ▼                                                               │
│  ┌─────────────┐     gRPC: PlanPipeline()     ┌───────────────────┐ │
│  │    Job       │────────────────────────────►│ Planning Agent    │ │
│  │ Orchestrator │◄────────────────────────────│ → pipeline config │ │
│  └──────┬──────┘     {steps, providers}       └───────────────────┘ │
│         │                                                            │
│         │  For each step requiring provider selection:                │
│         │                                                            │
│         │         gRPC: RouteProvider()        ┌───────────────────┐ │
│         │────────────────────────────────────►│ Routing Agent     │ │
│         │◄────────────────────────────────────│ → provider choice │ │
│         │         {provider, model}            └───────────────────┘ │
│         │                                                            │
│         ▼                                                            │
│  Dispatch step with chosen provider                                   │
│         │                                                            │
│         │  On failure:                                                │
│         │                                                            │
│         │                                     ┌───────────────────┐ │
│  Kafka: *.failed ────────────────────────────►│ Recovery Agent    │ │
│         │◄────────────────────────────────────│ → retry/skip/     │ │
│         │         {recovery_action}            │   escalate       │ │
│         │                                     └───────────────────┘ │
│         ▼                                                            │
│  Execute recovery action                                             │
│                                                                      │
└──────────────────────────────────────────────────────────────────────┘
```

---

# 10. Deployment Topology

## 10.1 Kubernetes Namespace Layout

```
┌──────────────────────────────────────────────────────────────────┐
│                    KUBERNETES CLUSTER                              │
│                                                                    │
│  ┌─────────────── Namespace: unifiedvoice ──────────────────┐    │
│  │                                                            │    │
│  │  Deployments (Stateless Go Services):                      │    │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐        │    │
│  │  │ingestion│ │preproc  │ │stt-batch│ │stt-     │        │    │
│  │  │ 2 pods  │ │ 3 pods  │ │ 4 pods  │ │streaming│        │    │
│  │  │         │ │         │ │(GPU req)│ │ 3 pods  │        │    │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘        │    │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐        │    │
│  │  │tts      │ │diarize  │ │langdet  │ │translat │        │    │
│  │  │ 2 pods  │ │ 2 pods  │ │ 2 pods  │ │ 2 pods  │        │    │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘        │    │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐        │    │
│  │  │transcr. │ │storage  │ │vocab-cfg│ │orchestr.│        │    │
│  │  │ 3 pods  │ │ 2 pods  │ │ 2 pods  │ │ 3 pods  │        │    │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘        │    │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐        │    │
│  │  │auth     │ │billing  │ │notific. │ │analytics│        │    │
│  │  │ 3 pods  │ │ 2 pods  │ │ 2 pods  │ │ 2 pods  │        │    │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘        │    │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐                    │    │
│  │  │admin    │ │agent-   │ │llm-post │                    │    │
│  │  │ 2 pods  │ │orch     │ │proc     │                    │    │
│  │  │         │ │ 3 pods  │ │ 2 pods  │                    │    │
│  │  └─────────┘ └─────────┘ └─────────┘                    │    │
│  │                                                            │    │
│  │  Total: ~48 pods (21 services x avg 2.3 replicas)         │    │
│  └────────────────────────────────────────────────────────────┘    │
│                                                                    │
│  ┌─────────────── Namespace: unifiedvoice-infra ────────────┐    │
│  │                                                            │    │
│  │  StatefulSets:                                             │    │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────────┐     │    │
│  │  │ PostgreSQL  │ │ Redis       │ │ Kafka (KRaft)   │     │    │
│  │  │ Primary +   │ │ Sentinel    │ │ 3 brokers       │     │    │
│  │  │ Replica     │ │ (3 nodes)   │ │                 │     │    │
│  │  └─────────────┘ └─────────────┘ └─────────────────┘     │    │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────────┐     │    │
│  │  │ MinIO       │ │ Elasticsrch │ │ Vault           │     │    │
│  │  │ (4 nodes)   │ │ (3 nodes)   │ │ (3 nodes HA)   │     │    │
│  │  └─────────────┘ └─────────────┘ └─────────────────┘     │    │
│  └────────────────────────────────────────────────────────────┘    │
│                                                                    │
│  ┌─────────────── Namespace: unifiedvoice-ml ───────────────┐    │
│  │                                                            │    │
│  │  KServe InferenceServices (GPU pods):                      │    │
│  │  ┌─────────────┐ ┌─────────────┐ ┌──────────────┐        │    │
│  │  │ Whisper     │ │ faster-     │ │ Custom LLM   │        │    │
│  │  │ large-v3    │ │ whisper     │ │ (multi-GPU)  │        │    │
│  │  │ (1-8 pods)  │ │ (1-4 pods)  │ │ (1-4 pods)   │        │    │
│  │  └─────────────┘ └─────────────┘ └──────────────┘        │    │
│  │  ┌─────────────┐ ┌─────────────┐ ┌──────────────┐        │    │
│  │  │ VITS TTS    │ │ pyannote    │ │ NLLB-200     │        │    │
│  │  │ (1-4 pods)  │ │ (0-4 pods)  │ │ (0-2 pods)   │        │    │
│  │  └─────────────┘ └─────────────┘ └──────────────┘        │    │
│  │                                                            │    │
│  │  Kubeflow Components:                                      │    │
│  │  ┌─────────────┐ ┌─────────────┐                          │    │
│  │  │ Pipelines   │ │ Model       │                          │    │
│  │  │ Controller  │ │ Registry    │                          │    │
│  │  └─────────────┘ └─────────────┘                          │    │
│  └────────────────────────────────────────────────────────────┘    │
│                                                                    │
│  ┌─────────────── Namespace: unifiedvoice-monitor ──────────┐    │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐    │    │
│  │  │Prometheus│ │ Grafana  │ │ Jaeger   │ │ Kibana   │    │    │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘    │    │
│  │  ┌──────────┐ ┌───────────────┐                          │    │
│  │  │Fluentd   │ │ Alertmanager │                          │    │
│  │  │(DaemonSet)│ └───────────────┘                          │    │
│  │  └──────────┘                                             │    │
│  └────────────────────────────────────────────────────────────┘    │
│                                                                    │
│  ┌─────────────── Namespace: istio-system ──────────────────┐    │
│  │  Istio control plane + Ingress Gateway                     │    │
│  └────────────────────────────────────────────────────────────┘    │
│                                                                    │
└──────────────────────────────────────────────────────────────────┘
```

---

# 11. Scaling Strategy

## 11.1 Horizontal Pod Autoscaling

```
┌──────────────────────────────────────────────────────────────────┐
│                    SCALING STRATEGY BY SERVICE                    │
├──────────────────────────────────────────────────────────────────┤
│                                                                   │
│  Service              │ Min │ Max │ Scale Metric        │ Target │
│  ─────────────────────│─────│─────│─────────────────────│────────│
│  ingestion            │  2  │  10 │ CPU utilization      │  70%  │
│  preprocessing        │  2  │  20 │ Kafka consumer lag   │ <100  │
│  stt-batch            │  2  │  20 │ Kafka consumer lag   │ <50   │
│  stt-streaming        │  2  │  10 │ Active connections   │  80   │
│  tts                  │  2  │  10 │ CPU utilization      │  70%  │
│  diarization          │  1  │  10 │ Kafka consumer lag   │ <100  │
│  langdetect           │  2  │   5 │ CPU utilization      │  70%  │
│  translation          │  1  │  10 │ Kafka consumer lag   │ <100  │
│  transcript           │  2  │   8 │ Request rate         │ 200/s │
│  storage-svc          │  2  │   5 │ CPU utilization      │  70%  │
│  vocab-config         │  2  │   5 │ CPU utilization      │  70%  │
│  orchestrator         │  2  │   8 │ Active jobs          │ 1000  │
│  auth                 │  3  │  10 │ Request rate         │ 500/s │
│  billing              │  2  │   5 │ Kafka consumer lag   │ <200  │
│  notification         │  2  │   5 │ Kafka consumer lag   │ <500  │
│  analytics            │  2  │   5 │ Kafka consumer lag   │ <500  │
│  admin                │  2  │   3 │ CPU utilization      │  70%  │
│  agent-orchestrator   │  2  │   8 │ Active agent sessions│  100  │
│  llm-postprocessing   │  1  │  10 │ Kafka consumer lag   │ <50   │
│  kubeflow-ml          │  1  │   2 │ Manual                │  —   │
│                                                                   │
│  KServe Models (GPU autoscaling):                                 │
│  whisper-large-v3     │  1  │   8 │ Concurrency          │   5   │
│  faster-whisper       │  1  │   4 │ Concurrency          │  10   │
│  custom-llm           │  1  │   4 │ Concurrency          │   3   │
│  vits-tts             │  1  │   4 │ Concurrency          │  10   │
│  pyannote             │  0  │   4 │ Concurrency          │   5   │
│  nllb-200             │  0  │   2 │ Concurrency          │   5   │
│                                                                   │
└──────────────────────────────────────────────────────────────────┘
```

## 11.2 Scaling Decision Tree

```
                         Load Increase Detected
                                │
                    ┌───────────┴───────────┐
                    │                       │
              API Traffic              Processing Queue
              Increase                 Depth Increase
                    │                       │
              ┌─────┴─────┐          ┌─────┴──────┐
              │           │          │            │
         REST/gRPC    WebSocket   GPU-bound   CPU-bound
         Services     Streaming   Services    Services
              │           │          │            │
         HPA: CPU     HPA: conn   KServe      HPA: Kafka
         target 70%   target 80   autoscaler   lag < N
              │           │          │            │
         Scale pods   Scale pods  Scale GPU    Scale pods
         (stateless)  (sticky     pods         (stateless)
                      sessions    (request
                      via Redis)  GPU quota)
                                     │
                              ┌──────┴──────┐
                              │             │
                         GPUs          No GPUs
                         Available     Available
                              │             │
                         Scale up      Agent routes
                         KServe        to external
                         replicas      API providers
                                      (cost_optimized
                                       strategy)
```

---

# 12. Security Architecture

## 12.1 Security Layers

```
┌──────────────────────────────────────────────────────────────────┐
│                    SECURITY ARCHITECTURE                          │
│                                                                    │
│  Layer 1: Network Security                                         │
│  ┌──────────────────────────────────────────────────────────────┐ │
│  │  • Istio mTLS (all inter-service traffic encrypted)          │ │
│  │  • Network Policies (per-service egress/ingress rules)       │ │
│  │  • TLS termination at Ingress Gateway                        │ │
│  │  • No public IP for internal services                        │ │
│  └──────────────────────────────────────────────────────────────┘ │
│                                                                    │
│  Layer 2: Authentication                                           │
│  ┌──────────────────────────────────────────────────────────────┐ │
│  │  • JWT (RS256, 15min access token, 7d refresh)               │ │
│  │  • API Keys (SHA-256 hashed, never stored plain)             │ │
│  │  • OAuth2/OIDC (Google, Microsoft, SAML SSO)                 │ │
│  │  • MFA (TOTP via authenticator app)                          │ │
│  │  • Brute force protection (5 attempts → 15min lockout)       │ │
│  └──────────────────────────────────────────────────────────────┘ │
│                                                                    │
│  Layer 3: Authorization                                            │
│  ┌──────────────────────────────────────────────────────────────┐ │
│  │  • RBAC (Owner, Admin, Member, Viewer)                       │ │
│  │  • Permission-based access control (per endpoint)            │ │
│  │  • Tenant isolation (application-layer, every query scoped)  │ │
│  │  • API Gateway pre-flight quota check                        │ │
│  └──────────────────────────────────────────────────────────────┘ │
│                                                                    │
│  Layer 4: Data Security                                            │
│  ┌──────────────────────────────────────────────────────────────┐ │
│  │  • Encryption at rest (AES-256, MinIO SSE-S3)                │ │
│  │  • Encryption in transit (mTLS everywhere)                   │ │
│  │  • PII detection & redaction (LLM Post-Processing)           │ │
│  │  • Secrets in Vault (never in config files/env vars)         │ │
│  │  • Audit logs for all data access                            │ │
│  └──────────────────────────────────────────────────────────────┘ │
│                                                                    │
│  Layer 5: Operational Security                                     │
│  ┌──────────────────────────────────────────────────────────────┐ │
│  │  • Container image scanning (Trivy in CI)                    │ │
│  │  • Minimal base images (Alpine / distroless)                 │ │
│  │  • Non-root containers (securityContext.runAsNonRoot: true)   │ │
│  │  • Read-only root filesystem where possible                  │ │
│  │  • Pod Security Standards (restricted)                       │ │
│  │  • GDPR compliance (data export, right to erasure)           │ │
│  └──────────────────────────────────────────────────────────────┘ │
│                                                                    │
└──────────────────────────────────────────────────────────────────┘
```

## 12.2 Data Flow Security

```
Client ──── TLS 1.3 ──── Ingress Gateway ──── mTLS (Istio) ──── Services
                                                                     │
                                                               mTLS  │
                                                                     ▼
                                                              PostgreSQL
                                                              (SSL required)
                                                                     │
                                                         Encrypted   │
                                                         at rest     ▼
                                                              MinIO
                                                              (SSE-S3,
                                                               AES-256)

Secrets Flow:
  Vault ──── Kubernetes Auth ──── Service Pod
  (sealed)   (service account)   (memory-only,
                                  never on disk)
```

---

# 13. Disaster Recovery & Backup Strategy

## 13.1 Backup Schedule

```
┌──────────────────────────────────────────────────────────────────┐
│                    BACKUP STRATEGY                                │
│                                                                    │
│  Component        │ Method              │ Frequency  │ Retention  │
│  ─────────────────│─────────────────────│────────────│────────────│
│  PostgreSQL       │ WAL streaming       │ Continuous │ 7 days     │
│                   │ + pg_dump (full)    │ Daily      │ 30 days    │
│                   │                     │            │            │
│  Redis            │ RDB snapshots       │ Hourly     │ 48 hours   │
│                   │ AOF persistence     │ Continuous │ 24 hours   │
│                   │                     │            │            │
│  MinIO            │ Erasure coding      │ Built-in   │ —          │
│                   │ + Cross-site repl.  │ Continuous │ —          │
│                   │ (if 2nd site avail) │            │            │
│                   │                     │            │            │
│  Elasticsearch    │ Snapshot to MinIO   │ Daily      │ 30 days    │
│                   │                     │            │            │
│  Kafka            │ Topic replication   │ Built-in   │ —          │
│                   │ (RF=3)             │            │            │
│                   │                     │            │            │
│  Vault            │ Raft snapshots      │ Hourly     │ 7 days     │
│                   │                     │            │            │
│  Kubernetes       │ etcd snapshot       │ Hourly     │ 7 days     │
│                   │                     │            │            │
│  Model artifacts  │ MinIO versioning    │ Per deploy │ All vers.  │
│                   │                     │            │            │
└──────────────────────────────────────────────────────────────────┘
```

## 13.2 Recovery Time Objectives

```
Component        │ RTO            │ RPO
─────────────────│────────────────│────────────────
PostgreSQL       │ 5 minutes      │ 0 (WAL streaming)
Redis            │ 2 minutes      │ 1 second (AOF)
MinIO            │ 0 (EC handles) │ 0
Kafka            │ 0 (RF=3)       │ 0
Elasticsearch    │ 30 minutes     │ 24 hours
KServe models    │ 2 minutes      │ 0 (MinIO source)
Application pods │ 30 seconds     │ N/A (stateless)
```

---

# 14. API Versioning Strategy

```
Strategy: URL path-based versioning

Current: /v1/
Future:  /v2/ (when breaking changes required)

Rules:
  1. Additive changes (new fields, new endpoints) → same version
  2. Breaking changes (removed fields, changed semantics) → new version
  3. Old versions supported for 12 months after deprecation
  4. Deprecation communicated via:
     - Sunset header in responses
     - Dashboard notification
     - Email to tenant admins
  5. v1 and v2 can coexist — different VirtualService routes

Example:
  GET /v1/transcripts/{id}  → Transcript Service v1 handler
  GET /v2/transcripts/{id}  → Transcript Service v2 handler
  (Both served by same Go binary, different handler functions)
```

---

**This completes Phase 5 (High-Level Design).** The document provides:

- Complete end-to-end request flow diagrams for all 4 major use cases
- Full service-to-service communication maps (gRPC + Kafka)
- Database, storage, and event flow architectures
- AI/ML inference topology with GPU allocation
- Agentic orchestration system design
- Kubernetes deployment topology with pod counts
- Scaling strategy with metrics and targets
- Security architecture (5 layers)
- Disaster recovery and backup strategy

Awaiting your review before proceeding to **Phase 6 (Low-Level Design)**.
