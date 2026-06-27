# PHASE 1: Modular Blueprint & Planning

## UnifiedVoice — Enterprise STT/TTS Microservices Platform

**Status:** Approved  
**Date:** 2026-06-26  
**Version:** 1.1 (Updated with architectural constraints)

---

## Architectural Constraints (Confirmed)

| Constraint | Decision |
|---|---|
| **Deployment** | On-premise required. Must also support hybrid mode (on-prem + cloud API fallback). |
| **STT Model** | **Dual-mode:** (1) Self-hosted OpenAI Whisper on local GPU, (2) External STT APIs (OpenAI Whisper API, Google Speech, Azure Speech) as configurable providers. Provider selection via strategy pattern — tenant-configurable. |
| **LLM Integration** | User's custom-trained LLM for post-processing (summarization, entity extraction, intent classification, smart formatting). |
| **ML Orchestration** | Kubeflow for model training pipelines, model versioning, serving (KServe), and experiment tracking. |
| **AI Agentic Architecture** | Services leverage an agentic pattern — autonomous AI agents coordinate pipeline steps, make routing decisions, handle error recovery, and self-optimize based on feedback loops. |
| **Object Storage** | MinIO (S3-compatible, on-prem). No cloud-vendor dependency. |
| **Container Orchestration** | Kubernetes (on-prem clusters) with Kubeflow overlay for ML workloads. |
| **Primary Language** | **Go (Golang)** for all microservices. Python used only for ML model serving scripts within KServe containers. |

---

## System Overview

An on-premise, multi-tenant platform that provides batch and real-time Speech-to-Text transcription (Whisper), LLM-powered post-processing, Text-to-Speech generation, speaker diarization, translation, and transcript management — exposed via REST APIs, WebSocket streams, and SDKs. Uses AI agentic patterns for intelligent pipeline orchestration and self-healing workflows.

---

## Proposed Microservice Modules

### Tier 1 — Core AI/Audio Services

| # | Service | Responsibility |
|---|---------|---------------|
| 1 | **Audio Ingestion Service** | Accepts audio/video uploads (file, URL, S3 presigned URL). Validates format, extracts metadata (duration, codec, sample rate), stores raw files in object storage, and emits a `job.created` event. |
| 2 | **Audio Preprocessing Service** | Normalizes audio to a canonical format (16kHz mono WAV). Handles transcoding, noise reduction, silence trimming, and chunking long files into segments for parallel processing. |
| 3 | **STT Engine Service (Batch)** | Runs inference on preprocessed audio chunks using Whisper-class models. Returns timestamped transcript segments with confidence scores. Manages GPU worker pools and model versioning. |
| 4 | **Real-Time STT Streaming Service** | Accepts live audio via WebSocket. Streams incremental (partial) transcription results back with sub-300ms latency. Handles VAD (Voice Activity Detection) and endpoint detection. |
| 5 | **TTS Generation Service** | Converts text input into natural speech audio. Supports multiple voices, languages, SSML markup, and prosody control. Uses VITS/Coqui-class models with GPU inference. |
| 6 | **Speaker Diarization Service** | Identifies and labels distinct speakers within an audio file ("Speaker 1", "Speaker 2"). Produces speaker-attributed transcript segments. |
| 7 | **Language Detection Service** | Auto-detects the spoken language from an audio sample. Returns ranked language probabilities. Used upstream by STT to select the correct model. |
| 8 | **Translation Service** | Translates transcribed text between languages. Supports both post-transcription translation and speech-to-translated-text pipelines. |

### Tier 2 — Data & Transcript Management

| # | Service | Responsibility |
|---|---------|---------------|
| 9 | **Transcript Management Service** | CRUD for transcripts, including versioning, editing, search (full-text), export (SRT, VTT, TXT, DOCX, JSON), and collaborative annotations. |
| 10 | **Storage Service** | Abstraction layer over object storage (S3/GCS/MinIO). Manages presigned URLs, lifecycle policies, retention, and encryption-at-rest. |
| 11 | **Vocabulary & Model Config Service** | Manages custom vocabularies, domain-specific glossaries, punctuation rules, and per-tenant model configuration (boosted words, profanity filters). |

### Tier 3 — Platform & Orchestration

| # | Service | Responsibility |
|---|---------|---------------|
| 12 | **Job Orchestrator Service** | Manages the lifecycle of async processing jobs (queued → preprocessing → inference → postprocessing → complete/failed). Handles retries, priority queues, and DAG-based pipeline composition. |
| 13 | **API Gateway** | Single entry point for all external traffic. Handles routing, rate limiting, request validation, API versioning, and SSL termination. (Kong / custom Envoy config) |
| 14 | **Auth & User Service** | User registration, login, API key management, OAuth2/OIDC, RBAC (roles: admin, member, viewer), and organization/workspace multi-tenancy. |
| 15 | **Billing & Usage Service** | Tracks per-tenant usage (minutes transcribed, characters synthesized, API calls). Enforces plan quotas, integrates with Stripe for metering/invoicing. |

### Tier 4 — Observability & Integration

| # | Service | Responsibility |
|---|---------|---------------|
| 16 | **Notification Service** | Sends event-driven notifications: job completion webhooks, email alerts, in-app notifications. Manages webhook registrations and retry policies. |
| 17 | **Analytics & Reporting Service** | Aggregates usage metrics, accuracy analytics, latency percentiles, and generates tenant-facing dashboards and admin reports. |
| 18 | **Admin & Configuration Service** | Internal admin panel backend. Feature flags, tenant management, system health, model deployment controls, and global configuration. |

---

## Service Interaction Map (Logical Grouping)

```
                         ┌─────────────────────┐
                         │     API Gateway      │
                         │  (Rate Limit, Auth,  │
                         │   Routing, TLS)      │
                         └──────────┬───────────┘
                                    │
              ┌─────────────────────┼─────────────────────┐
              │                     │                     │
     ┌────────▼────────┐  ┌────────▼────────┐  ┌────────▼────────┐
     │  Auth & User    │  │  REST/gRPC APIs  │  │  WebSocket      │
     │  Service        │  │  (Batch STT/TTS) │  │  (Live STT)     │
     └────────┬────────┘  └────────┬────────┘  └────────┬────────┘
              │                    │                     │
              │           ┌────────▼────────┐  ┌────────▼────────┐
              │           │ Audio Ingestion  │  │ Real-Time STT   │
              │           │ Service          │  │ Streaming Svc   │
              │           └────────┬────────┘  └─────────────────┘
              │                    │
              │           ┌────────▼────────┐
              │           │ Job Orchestrator │◄──── Priority Queues
              │           └────────┬────────┘       (Kafka/RabbitMQ)
              │                    │
              │     ┌──────────────┼──────────────┐
              │     │              │              │
     ┌────────▼─────▼──┐ ┌────────▼────────┐ ┌──▼─────────────────┐
     │ Audio Preprocess │ │ Language Detect  │ │ Speaker Diarization│
     │ Service          │ │ Service          │ │ Service            │
     └────────┬─────────┘ └────────┬────────┘ └──┬────────────────-┘
              │                    │              │
              │           ┌────────▼────────┐     │
              └──────────►│ STT Engine Svc  │◄────┘
                          │ (Batch/GPU)     │
                          └────────┬────────┘
                                   │
                    ┌──────────────┼──────────────┐
                    │              │              │
           ┌───────▼───────┐ ┌────▼──────┐ ┌────▼──────────┐
           │ Translation   │ │ Transcript│ │ Notification  │
           │ Service       │ │ Mgmt Svc  │ │ Service       │
           └───────────────┘ └───────────┘ └───────────────┘

    ┌──────────────────┐  ┌──────────────┐  ┌──────────────────┐
    │ TTS Generation   │  │ Billing &    │  │ Analytics &      │
    │ Service (GPU)    │  │ Usage Svc    │  │ Reporting Svc    │
    └──────────────────┘  └──────────────┘  └──────────────────┘
```

---

## Communication Protocol Summary

| Communication Path | Protocol | Rationale |
|---|---|---|
| Client → API Gateway | HTTPS / REST | Standard external API |
| Client → Live STT | WebSocket (WSS) | Bidirectional audio streaming |
| Gateway → Internal Services | gRPC | Low-latency, typed contracts |
| Orchestrator → Workers | Message Broker (Kafka) | Async job distribution, backpressure |
| Service → Service (events) | Kafka topics | Decoupled event-driven flows |
| Service → Cache | Redis protocol | Session state, hot data |

---

## Data Store Strategy (High-Level)

| Store | Purpose |
|---|---|
| **PostgreSQL** | Users, orgs, API keys, transcripts metadata, billing records, job state |
| **Redis** | Session/token cache, rate limiter counters, real-time streaming state, job status hot-read |
| **S3 / MinIO** | Raw audio files, preprocessed chunks, generated TTS audio, exported transcripts |
| **Elasticsearch** | Full-text transcript search, analytics log aggregation |
| **Kafka** | Event bus, job queues, inter-service async communication |

---

## Key Design Decisions

1. **GPU Scheduling** — STT and TTS services require GPU. Proposed approach: dedicated GPU node pools in K8s with NVIDIA device plugin, autoscaling based on queue depth rather than CPU.

2. **Multi-tenancy** — Logical tenant isolation at the application layer (tenant_id on every row/message), not separate databases per tenant. Keeps ops simple at scale.

3. **Streaming Architecture** — Live STT uses a dedicated stateful service (not routed through the batch pipeline) to meet the sub-300ms partial-result latency target.

4. **Pipeline Composition** — The Job Orchestrator supports DAG-based pipelines so tenants can configure flows like: `ingest → preprocess → language-detect → STT → diarize → translate → notify`.

---

## Additional Modules (Added Post-Constraints)

| # | Service | Responsibility |
|---|---------|---------------|
| 19 | **AI Agent Orchestrator Service** | Central agentic brain — autonomous agents that plan, route, and coordinate multi-step pipelines. Agents decide which services to invoke, handle fallback/retry logic intelligently, and learn from pipeline outcomes. Built on a ReAct/tool-use pattern. |
| 20 | **LLM Post-Processing Service** | Runs the user's custom-trained LLM for transcript enrichment: summarization, action-item extraction, entity recognition, sentiment analysis, smart punctuation, and domain-specific formatting. |
| 21 | **Kubeflow ML Pipeline Service** | Manages model training runs, A/B experiments, model registry (versioning), and KServe inference endpoints for Whisper, TTS, and custom LLM models. |

---

## Resolved Questions

| Question | Resolution |
|---|---|
| Cloud provider? | **On-premise only.** No cloud vendor dependency. MinIO for storage, self-hosted Kafka, self-hosted PostgreSQL. |
| STT model? | **Dual-mode:** Self-hosted Whisper (large-v3 / fine-tuned) on GPU nodes AND external STT APIs (OpenAI, Google, Azure) via provider abstraction layer. Tenant chooses provider per job. |
| LLM? | **User's custom-trained LLM**, served via KServe/Kubeflow. |
| ML orchestration? | **Kubeflow** for pipelines, experiments, model registry, and serving. |
| Architecture pattern? | **AI Agentic** — autonomous agents coordinate pipeline steps with tool-use patterns. |
