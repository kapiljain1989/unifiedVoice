# PHASE 3: Task Decomposition (Sub-Tasks)

## UnifiedVoice — Enterprise STT/TTS Microservices Platform

**Status:** Draft — Awaiting Approval  
**Date:** 2026-06-26  
**Version:** 1.0  
**Depends On:** [Phase 2 — Requirements Gathering](./PHASE-2-REQUIREMENTS-GATHERING.md)

---

## Legend

Each sub-task is categorized:

| Category | Tag | Description |
|----------|-----|-------------|
| Core Logic / AI Inference | `[CORE]` | Business logic, AI model integration, data transformation, algorithms |
| Database / Caching | `[DATA]` | Schema design, migrations, queries, Redis caching, indexing |
| API / Inter-service Communication | `[API]` | REST/gRPC endpoints, Kafka producers/consumers, WebSocket handlers, protobuf definitions |

Priority: `P0` = MVP, `P1` = Post-MVP, `P2` = Future enhancement

Estimated effort: `S` = < 1 day, `M` = 1-3 days, `L` = 3-5 days, `XL` = 5-10 days

---

# MODULE 1: Audio Ingestion Service

## 1A — Core Logic / AI Inference `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 1A.1 | Implement file format validator — check magic bytes and header for WAV, MP3, FLAC, OGG, M4A, MP4, MOV, WEBM, AAC, WMA | P0 | M | — |
| 1A.2 | Implement audio metadata extractor using FFprobe — extract duration, sample rate, bit depth, channels, codec, file size | P0 | M | — |
| 1A.3 | Implement UUIDv7 job ID generator with tenant and user association | P0 | S | — |
| 1A.4 | Implement file size validation against tenant quota (query Billing Service) | P0 | S | 15 (Billing) |
| 1A.5 | Implement corrupt/truncated file detection — attempt header parse + first 1MB decode | P1 | M | 1A.1 |
| 1A.6 | Implement batch upload handler — accept up to 50 files, generate job_id per file | P1 | M | 1A.3 |
| 1A.7 | Implement resumable upload handler via tus protocol for files > 500MB | P1 | L | — |
| 1A.8 | Integrate ClamAV virus scanning — scan uploaded binary before persisting to MinIO | P1 | M | — |
| 1A.9 | Implement URL-based ingestion — HTTP GET from user-provided URL, validate content-type, download to temp, then process | P0 | M | 1A.1 |

## 1B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 1B.1 | Design `jobs` table schema in PostgreSQL: `job_id (PK), tenant_id, user_id, status, file_path, original_filename, file_size, duration_ms, codec, sample_rate, channels, priority, pipeline_config (JSONB), callback_url, created_at, updated_at` | P0 | M | — |
| 1B.2 | Create database migration scripts (Alembic/Flyway) for `jobs` table | P0 | S | 1B.1 |
| 1B.3 | Implement Redis cache for active job status hot-reads: key `job:{job_id}` with 1-hour TTL | P0 | S | — |
| 1B.4 | Create indexes: `idx_jobs_tenant_id`, `idx_jobs_status`, `idx_jobs_created_at` | P0 | S | 1B.1 |
| 1B.5 | Implement batch insert for multi-file uploads | P1 | S | 1B.1 |

## 1C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 1C.1 | Define REST endpoint `POST /v1/audio/upload` — multipart/form-data with JSON metadata field | P0 | M | — |
| 1C.2 | Define REST endpoint `POST /v1/audio/upload-url` — JSON body with URL and metadata | P0 | S | — |
| 1C.3 | Define REST endpoint `POST /v1/audio/upload-batch` — multiple files in single request | P1 | M | 1C.1 |
| 1C.4 | Define REST endpoint `GET /v1/jobs/{job_id}` — return job status and metadata | P0 | S | — |
| 1C.5 | Implement Kafka producer for `ingestion.jobs` topic — publish `JobCreated` protobuf event | P0 | M | — |
| 1C.6 | Define `JobCreated` protobuf schema: `{job_id, tenant_id, user_id, file_path, metadata, pipeline_config, priority, callback_url, created_at}` | P0 | S | — |
| 1C.7 | Implement gRPC client to Billing Service for quota check before accepting upload | P0 | M | 15 |
| 1C.8 | Implement gRPC client to Storage Service for MinIO presigned URL generation | P0 | S | 10 |
| 1C.9 | Implement Prometheus metrics: `uploads_total`, `upload_bytes_total`, `upload_errors_total`, `upload_duration_seconds` | P0 | S | — |
| 1C.10 | Implement structured JSON access logging per request | P0 | S | — |
| 1C.11 | Implement OpenTelemetry trace context propagation on all outbound calls | P0 | S | — |

---

# MODULE 2: Audio Preprocessing Service

## 2A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 2A.1 | Implement FFmpeg-based transcoder: any input format → 16kHz, 16-bit, mono PCM WAV | P0 | L | — |
| 2A.2 | Implement video-to-audio extractor for MP4, MOV, WEBM containers | P0 | M | 2A.1 |
| 2A.3 | Implement audio chunker: split WAV into 30-second segments with 2-second overlap, output chunk manifest | P0 | M | 2A.1 |
| 2A.4 | Implement silence detection and trimming (configurable threshold, default -40dB) using sox/FFmpeg | P1 | M | 2A.1 |
| 2A.5 | Integrate RNNoise / DeepFilterNet for noise reduction (configurable on/off per job) | P1 | L | 2A.1 |
| 2A.6 | Implement peak audio normalization to -1dBFS | P1 | S | 2A.1 |
| 2A.7 | Implement Chromaprint audio fingerprinting for duplicate detection | P2 | M | 2A.1 |
| 2A.8 | Implement progress tracking — calculate percent complete based on processed duration vs total, write to Redis | P1 | S | 2A.3 |
| 2A.9 | Implement error handling: detect unreadable/corrupt audio frames, skip or fail gracefully | P0 | M | 2A.1 |

## 2B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 2B.1 | Design `preprocessing_results` table: `job_id (FK), chunk_count, total_duration_ms, noise_reduction_applied, normalized, status, error_message, started_at, completed_at` | P0 | S | — |
| 2B.2 | Create migration script for `preprocessing_results` | P0 | S | 2B.1 |
| 2B.3 | Implement Redis progress key: `preprocessing:progress:{job_id}` → `{percent, current_chunk, total_chunks}` with 2-hour TTL | P1 | S | — |
| 2B.4 | Implement audio fingerprint cache in Redis: `fingerprint:{hash}` → `{job_id, transcript_id}` for duplicate lookup | P2 | S | — |

## 2C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 2C.1 | Implement Kafka consumer for `ingestion.jobs` topic with consumer group `preprocessing-workers` | P0 | M | — |
| 2C.2 | Implement MinIO client: GET raw file, PUT preprocessed chunks | P0 | M | — |
| 2C.3 | Define `PreprocessingCompleted` protobuf: `{job_id, chunks: [{path, duration_ms, index}], total_duration_ms, preprocessing_config}` | P0 | S | — |
| 2C.4 | Implement Kafka producer for `preprocessing.completed` topic | P0 | S | 2C.3 |
| 2C.5 | Implement Kafka producer for `preprocessing.failed` topic with error details | P0 | S | — |
| 2C.6 | Implement Prometheus metrics: `chunks_processed_total`, `preprocessing_duration_seconds`, `preprocessing_errors_total` | P0 | S | — |
| 2C.7 | Implement OpenTelemetry span for full preprocessing pipeline per job | P0 | S | — |

---

# MODULE 3: STT Engine Service (Batch)

## 3A — Core Logic / AI Inference `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 3A.1 | Implement STT provider abstraction interface: `ISTTProvider.transcribe(audio_chunk, config) → TranscriptSegments` | P0 | M | — |
| 3A.2 | Implement `LocalWhisperProvider` — load Whisper model via KServe gRPC endpoint, send audio, receive timestamped segments | P0 | XL | 21 (Kubeflow) |
| 3A.3 | Implement `OpenAIAPIProvider` — forward audio to OpenAI Whisper API `/v1/audio/transcriptions`, handle API key rotation, rate limits, retries | P0 | L | — |
| 3A.4 | Implement `GoogleSpeechProvider` — integrate Google Cloud Speech-to-Text v2 with long-running recognition | P1 | L | — |
| 3A.5 | Implement `AzureSpeechProvider` — integrate Azure Cognitive Services batch transcription API | P1 | L | — |
| 3A.6 | Implement provider selection strategy engine: evaluate `local_only`, `api_only`, `local_preferred`, `cost_optimized` strategies based on tenant config and system state | P0 | L | 3A.1 |
| 3A.7 | Implement provider failover logic — detect failure (timeout, OOM, API error), switch to next provider in chain within 5 seconds | P0 | M | 3A.6 |
| 3A.8 | Implement chunk result merger — stitch per-chunk transcript segments into unified timeline, resolve 2-second overlap regions using confidence-weighted merge | P0 | L | — |
| 3A.9 | Implement custom vocabulary injection — apply hot-word boost weights to Whisper decoding (for self-hosted) and API params (for external) | P1 | M | 11 (Vocab) |
| 3A.10 | Implement language routing — if language=auto, call Language Detection Service first, then select appropriate model/provider | P0 | M | 7 (LangDetect) |
| 3A.11 | Implement GPU worker pool manager — track available GPU slots, queue jobs when saturated, report utilization | P0 | L | — |
| 3A.12 | Implement transcript caching by audio fingerprint — check Redis before inference, return cached if exists | P2 | M | 2A.7 |
| 3A.13 | Implement model A/B routing — split traffic percentage between production and candidate models | P2 | M | 21 (Kubeflow) |
| 3A.14 | Implement per-provider cost calculator — track minutes/tokens consumed, compute cost per job | P0 | M | — |

## 3B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 3B.1 | Design `stt_results` table: `job_id (FK), provider, model, language, segments (JSONB), confidence_avg, duration_ms, cost, word_count, started_at, completed_at` | P0 | M | — |
| 3B.2 | Create migration for `stt_results` | P0 | S | 3B.1 |
| 3B.3 | Design `provider_usage` table: `tenant_id, provider, date, minutes_used, cost, request_count` | P0 | S | — |
| 3B.4 | Implement Redis cache for transcript results: `stt:result:{job_id}` with 24-hour TTL | P0 | S | — |
| 3B.5 | Implement Redis cache for GPU worker status: `gpu:workers:{node}` → `{available_slots, queue_depth}` | P0 | S | — |
| 3B.6 | Create index: `idx_stt_results_tenant_provider` for usage queries | P0 | S | 3B.1 |

## 3C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 3C.1 | Implement Kafka consumer for `preprocessing.completed` topic with consumer group `stt-workers` | P0 | M | — |
| 3C.2 | Implement gRPC client to KServe Whisper inference endpoint | P0 | M | 21 |
| 3C.3 | Implement HTTP client for OpenAI API with retry, circuit breaker, and API key manager | P0 | M | — |
| 3C.4 | Implement HTTP clients for Google Speech and Azure Speech APIs | P1 | L | — |
| 3C.5 | Implement gRPC client to Language Detection Service | P0 | S | 7 |
| 3C.6 | Implement gRPC client to Vocabulary & Model Config Service | P0 | S | 11 |
| 3C.7 | Define `STTCompleted` protobuf: `{job_id, provider, model, language, segments: [{text, start_ms, end_ms, confidence, words}], word_count}` | P0 | S | — |
| 3C.8 | Implement Kafka producer for `stt.completed` topic | P0 | S | 3C.7 |
| 3C.9 | Implement Kafka producer for `stt.failed` topic | P0 | S | — |
| 3C.10 | Implement Kafka producer for `stt.usage` topic (billing events) | P0 | S | — |
| 3C.11 | Implement Prometheus metrics: `stt_inference_duration_seconds` (by provider, model), `stt_words_total`, `stt_errors_total`, `gpu_utilization_percent` | P0 | M | — |
| 3C.12 | Implement gRPC communication with AI Agent Orchestrator for routing decisions | P0 | M | 19 |

---

# MODULE 4: Real-Time STT Streaming Service

## 4A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 4A.1 | Implement WebSocket connection handler with authentication (JWT from query param or first message) | P0 | L | — |
| 4A.2 | Implement audio frame buffer — accumulate 100ms PCM chunks, manage ring buffer for context window | P0 | L | — |
| 4A.3 | Integrate Silero VAD — detect speech vs silence segments, only forward speech to inference | P0 | M | — |
| 4A.4 | Implement streaming Whisper inference using faster-whisper with incremental decoding (self-hosted mode) | P0 | XL | 21 |
| 4A.5 | Implement external streaming API integration (OpenAI Realtime API, Google streaming recognition) | P1 | L | — |
| 4A.6 | Implement partial result generation — emit interim text as Whisper decodes | P0 | L | 4A.4 |
| 4A.7 | Implement endpoint detection — finalize segment after speech pause > 1 second | P0 | M | 4A.3 |
| 4A.8 | Implement session context management — maintain rolling Whisper context window across segments | P0 | L | 4A.4 |
| 4A.9 | Implement client reconnection — allow reconnect within 30 seconds, resume from last final result | P1 | M | — |
| 4A.10 | Implement max session duration enforcement (4 hours) with graceful warning | P0 | S | — |
| 4A.11 | Implement concurrent stream limiter per tenant | P0 | S | — |

## 4B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 4B.1 | Implement Redis session state: `stream:session:{session_id}` → `{tenant_id, user_id, language, started_at, last_final_text, provider}` with TTL = max session duration + 30s reconnect buffer | P0 | M | — |
| 4B.2 | Design `streaming_sessions` table: `session_id, tenant_id, user_id, language, provider, duration_ms, word_count, started_at, ended_at` | P0 | S | — |
| 4B.3 | Create migration for `streaming_sessions` | P0 | S | 4B.2 |
| 4B.4 | Implement Redis counter for concurrent streams per tenant: `stream:count:{tenant_id}` with atomic increment/decrement | P0 | S | — |

## 4C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 4C.1 | Implement WebSocket server endpoint `wss://{host}/v1/stream/stt` with upgrade handling | P0 | L | — |
| 4C.2 | Define WebSocket message protocol: `SessionConfig` (first message), `AudioFrame` (binary), `EndOfStream` (control), `PartialResult`, `FinalResult`, `SessionEnd`, `Error` | P0 | M | — |
| 4C.3 | Implement gRPC client to KServe for faster-whisper inference | P0 | M | 21 |
| 4C.4 | Implement gRPC client to Language Detection Service (first 3 seconds of audio) | P0 | S | 7 |
| 4C.5 | Implement gRPC client to Vocabulary Service for session-level hot-words | P1 | S | 11 |
| 4C.6 | Implement Kafka producer for `streaming.usage` topic (session end events for billing) | P0 | S | — |
| 4C.7 | Implement Prometheus metrics: `active_streams_gauge`, `stream_latency_partial_ms`, `stream_latency_final_ms`, `stream_duration_seconds`, `stream_errors_total` | P0 | M | — |
| 4C.8 | Implement health check accounting for GPU availability and active stream count | P0 | S | — |

---

# MODULE 5: TTS Generation Service

## 5A — Core Logic / AI Inference `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 5A.1 | Implement TTS provider abstraction interface: `ITTSProvider.synthesize(text, voice, config) → AudioStream` | P0 | M | — |
| 5A.2 | Implement `LocalVITSProvider` — VITS/Piper model inference via KServe, support multiple voices | P0 | XL | 21 |
| 5A.3 | Implement `GoogleTTSProvider` — Google Cloud Text-to-Speech API integration | P1 | L | — |
| 5A.4 | Implement `AzureTTSProvider` — Azure Cognitive Services TTS integration | P1 | L | — |
| 5A.5 | Implement `ElevenLabsProvider` — ElevenLabs API integration | P2 | M | — |
| 5A.6 | Implement SSML parser and validator — extract prosody, emphasis, pause, phoneme directives | P1 | L | — |
| 5A.7 | Implement text chunker for long inputs — split at sentence boundaries, max 500 chars per chunk | P0 | M | — |
| 5A.8 | Implement audio format converter: raw synthesis output → WAV/MP3/OGG at requested sample rate | P0 | M | — |
| 5A.9 | Implement streaming TTS — begin returning audio chunks via chunked transfer as synthesis progresses | P1 | L | 5A.2 |
| 5A.10 | Implement audio caching by `sha256(text + voice_id + format + sample_rate)` — check cache before synthesis | P1 | M | — |
| 5A.11 | Implement voice cloning enrollment — accept reference audio, extract speaker embedding, register custom voice | P2 | XL | 21 |

## 5B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 5B.1 | Design `tts_requests` table: `request_id, tenant_id, text_hash, voice_id, language, format, sample_rate, provider, duration_ms, characters, file_path, cached, created_at` | P0 | S | — |
| 5B.2 | Create migration for `tts_requests` | P0 | S | 5B.1 |
| 5B.3 | Design `voices` table: `voice_id, name, language, gender, provider, model, is_custom, speaker_embedding_path, tenant_id (null for system voices)` | P0 | M | — |
| 5B.4 | Implement Redis TTS cache: `tts:cache:{hash}` → `{file_path, duration_ms}` with 7-day TTL | P1 | S | — |

## 5C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 5C.1 | Define REST endpoint `POST /v1/tts/synthesize` — JSON body, return audio binary or MinIO URL | P0 | M | — |
| 5C.2 | Define REST endpoint `GET /v1/tts/voices` — list available voices with filtering by language, gender | P0 | S | — |
| 5C.3 | Define REST endpoint `POST /v1/tts/synthesize-stream` — chunked transfer encoding for streaming response | P1 | M | — |
| 5C.4 | Implement gRPC server for internal service-to-service TTS requests | P0 | M | — |
| 5C.5 | Implement gRPC client to KServe for VITS/Piper inference | P0 | M | 21 |
| 5C.6 | Implement MinIO client for storing generated audio | P0 | S | 10 |
| 5C.7 | Implement Kafka producer for `tts.usage` topic | P0 | S | — |
| 5C.8 | Implement Prometheus metrics: `tts_synthesis_duration_seconds`, `tts_characters_total`, `tts_cache_hits_total` | P0 | S | — |

---

# MODULE 6: Speaker Diarization Service

## 6A — Core Logic / AI Inference `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 6A.1 | Implement pyannote.audio diarization pipeline via KServe inference endpoint | P0 | XL | 21 |
| 6A.2 | Implement speaker count estimation (when no hint provided) | P0 | M | 6A.1 |
| 6A.3 | Implement constrained diarization when expected speaker count is provided | P1 | M | 6A.1 |
| 6A.4 | Implement overlap detection — identify segments where multiple speakers talk simultaneously | P1 | L | 6A.1 |
| 6A.5 | Implement speaker-transcript merger — align diarization segments with STT word-level timestamps to produce speaker-attributed transcript | P0 | L | — |
| 6A.6 | Implement speaker embedding extraction for known-speaker enrollment | P2 | L | 6A.1 |
| 6A.7 | Implement enrolled speaker matching — compare extracted embeddings against enrolled profiles using cosine similarity | P2 | M | 6A.6 |

## 6B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 6B.1 | Design `diarization_results` table: `job_id (FK), speaker_count, segments (JSONB), overlap_segments (JSONB), processing_time_ms` | P0 | S | — |
| 6B.2 | Create migration for `diarization_results` | P0 | S | 6B.1 |
| 6B.3 | Design `speaker_profiles` table: `profile_id, tenant_id, name, embedding_path, created_at` | P2 | S | — |
| 6B.4 | Create index: `idx_speaker_profiles_tenant` | P2 | S | 6B.3 |

## 6C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 6C.1 | Implement Kafka consumer for diarization step dispatch from Job Orchestrator | P0 | M | — |
| 6C.2 | Implement gRPC client to KServe for pyannote inference | P0 | M | 21 |
| 6C.3 | Implement MinIO client for reading audio files | P0 | S | 10 |
| 6C.4 | Define `DiarizationCompleted` protobuf | P0 | S | — |
| 6C.5 | Implement Kafka producer for `diarization.completed` topic | P0 | S | 6C.4 |
| 6C.6 | Implement Prometheus metrics: `diarization_duration_seconds`, `speakers_detected`, `diarization_errors_total` | P0 | S | — |

---

# MODULE 7: Language Detection Service

## 7A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 7A.1 | Implement audio-based language detection using Whisper's language identification head via KServe | P0 | L | 21 |
| 7A.2 | Implement text-based language detection using fastText/langdetect for TTS/translation inputs | P1 | M | — |
| 7A.3 | Implement confidence thresholding — return "unknown" if top confidence < 0.5 | P0 | S | 7A.1 |
| 7A.4 | Implement result caching by audio fingerprint | P1 | S | — |

## 7B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 7B.1 | Implement Redis cache: `langdetect:{audio_fingerprint}` → `{languages: [...]}` with 24-hour TTL | P1 | S | — |

## 7C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 7C.1 | Implement gRPC server: `DetectLanguage(audio_sample) → LanguageRankings` | P0 | M | — |
| 7C.2 | Implement gRPC server: `DetectTextLanguage(text) → LanguageRankings` | P1 | S | — |
| 7C.3 | Implement gRPC client to KServe Whisper endpoint | P0 | S | 21 |
| 7C.4 | Implement Prometheus metrics: `langdetect_requests_total`, `langdetect_duration_seconds` | P0 | S | — |

---

# MODULE 8: Translation Service

## 8A — Core Logic / AI Inference `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 8A.1 | Implement translation provider abstraction: `ITranslationProvider.translate(text, source_lang, target_lang) → translated_text` | P0 | M | — |
| 8A.2 | Implement `LocalNLLBProvider` — NLLB-200 model inference via KServe | P0 | XL | 21 |
| 8A.3 | Implement `GoogleTranslateProvider` — Google Cloud Translation API v3 | P1 | M | — |
| 8A.4 | Implement `DeepLProvider` — DeepL API integration | P1 | M | — |
| 8A.5 | Implement segment-level translation — translate each transcript segment independently, preserve timestamps | P0 | M | — |
| 8A.6 | Implement glossary override — pre/post-process text to enforce tenant glossary terms | P1 | M | 11 |
| 8A.7 | Implement multi-target translation — fan out single source to N target languages in parallel | P1 | M | 8A.1 |

## 8B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 8B.1 | Design `translations` table: `translation_id, job_id, source_lang, target_lang, provider, segment_count, created_at` | P0 | S | — |
| 8B.2 | Create migration for `translations` | P0 | S | 8B.1 |
| 8B.3 | Implement translation cache in Redis: `translate:{hash(text+src+tgt)}` → result with 7-day TTL | P1 | S | — |

## 8C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 8C.1 | Implement Kafka consumer for translation dispatch from Job Orchestrator | P0 | M | — |
| 8C.2 | Implement gRPC server: `TranslateText(segments, source, targets) → TranslatedSegments` | P0 | M | — |
| 8C.3 | Implement gRPC client to KServe for NLLB-200 inference | P0 | M | 21 |
| 8C.4 | Implement gRPC client to Vocabulary Service for glossary retrieval | P1 | S | 11 |
| 8C.5 | Implement Kafka producer for `translation.completed` topic | P0 | S | — |
| 8C.6 | Implement Prometheus metrics: `translation_segments_total`, `translation_duration_seconds` (by provider, lang pair) | P0 | S | — |

---

# MODULE 9: Transcript Management Service

## 9A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 9A.1 | Implement transcript assembly — merge STT output, diarization, LLM enrichments, and translations into unified transcript document | P0 | L | — |
| 9A.2 | Implement transcript versioning — every edit creates immutable version snapshot, current pointer updated | P0 | M | — |
| 9A.3 | Implement segment-level editing — update text of specific segment, create new version | P0 | M | 9A.2 |
| 9A.4 | Implement SRT export generator | P0 | M | — |
| 9A.5 | Implement VTT export generator | P0 | S | 9A.4 |
| 9A.6 | Implement TXT export generator (plain text, optional speaker labels) | P0 | S | — |
| 9A.7 | Implement DOCX export generator (formatted with speaker labels, timestamps) | P1 | M | — |
| 9A.8 | Implement PDF export generator | P1 | M | — |
| 9A.9 | Implement JSON export (full structured data) | P0 | S | — |
| 9A.10 | Implement CSV export (segment-per-row) | P1 | S | — |
| 9A.11 | Implement full-text search indexing — sync transcript text to Elasticsearch | P0 | L | — |
| 9A.12 | Implement transcript search — query Elasticsearch, return ranked snippets with highlights | P0 | M | 9A.11 |
| 9A.13 | Implement collaborative annotations — add/edit/delete comments on specific segments | P1 | M | — |
| 9A.14 | Implement tagging system — user-defined tags per transcript | P1 | S | — |
| 9A.15 | Implement folder/project hierarchy for organizing transcripts | P1 | M | — |
| 9A.16 | Implement soft delete with configurable retention period | P0 | S | — |
| 9A.17 | Implement shareable link generation with time-limited access tokens | P2 | M | — |

## 9B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 9B.1 | Design `transcripts` table: `transcript_id, job_id, tenant_id, title, language, speaker_count, word_count, duration_ms, current_version, tags (JSONB), folder_id, created_at, updated_at, deleted_at` | P0 | M | — |
| 9B.2 | Design `transcript_versions` table: `version_id, transcript_id, version_number, segments (JSONB), summary, entities (JSONB), edited_by, created_at` | P0 | M | — |
| 9B.3 | Design `transcript_annotations` table: `annotation_id, transcript_id, segment_index, user_id, comment, created_at` | P1 | S | — |
| 9B.4 | Design `folders` table: `folder_id, tenant_id, parent_folder_id, name, created_at` | P1 | S | — |
| 9B.5 | Create migrations for all transcript tables | P0 | M | 9B.1-9B.4 |
| 9B.6 | Create indexes: `idx_transcripts_tenant`, `idx_transcripts_folder`, `idx_transcripts_deleted_at`, `idx_versions_transcript` | P0 | S | 9B.5 |
| 9B.7 | Configure Elasticsearch index mapping for transcript full-text search: `transcript_id`, `tenant_id`, `text`, `speaker`, `language`, `tags`, `created_at` | P0 | M | — |
| 9B.8 | Implement Redis cache for recently accessed transcripts: `transcript:{id}` with 1-hour TTL | P0 | S | — |

## 9C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 9C.1 | Implement Kafka consumer for `stt.completed`, `diarization.completed`, `llm.enrichment.completed`, `translation.completed` — assemble final transcript | P0 | L | — |
| 9C.2 | Define REST endpoints: `POST /v1/transcripts`, `GET /v1/transcripts/{id}`, `PATCH /v1/transcripts/{id}`, `DELETE /v1/transcripts/{id}`, `GET /v1/transcripts` (list) | P0 | L | — |
| 9C.3 | Define REST endpoint `GET /v1/transcripts/{id}/export?format={srt|vtt|txt|docx|pdf|json|csv}` | P0 | M | — |
| 9C.4 | Define REST endpoint `GET /v1/transcripts/search?q={query}&filters=...` | P0 | M | — |
| 9C.5 | Define REST endpoints for annotations CRUD | P1 | M | — |
| 9C.6 | Define REST endpoints for folders CRUD | P1 | M | — |
| 9C.7 | Implement Kafka producer for `transcript.created`, `transcript.updated` events | P0 | S | — |
| 9C.8 | Implement Prometheus metrics: `transcripts_total`, `exports_total` (by format), `search_latency_seconds` | P0 | S | — |

---

# MODULE 10: Storage Service

## 10A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 10A.1 | Implement MinIO client wrapper with connection pooling and health checking | P0 | M | — |
| 10A.2 | Implement presigned URL generator (upload and download) with configurable expiry | P0 | M | — |
| 10A.3 | Implement multipart upload handler for files > 100MB | P0 | M | — |
| 10A.4 | Implement tenant quota enforcement — track bytes used, reject writes exceeding quota | P0 | M | — |
| 10A.5 | Implement lifecycle policy engine: auto-delete preprocessed chunks after 24h, archive raw after 90 days | P0 | L | — |
| 10A.6 | Implement AES-256 encryption-at-rest configuration for MinIO buckets | P0 | M | — |
| 10A.7 | Implement storage usage calculator — aggregate bytes per tenant, per bucket | P0 | M | — |
| 10A.8 | Implement optional S3/GCS backend for hybrid deployments | P1 | L | — |

## 10B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 10B.1 | Design `storage_quotas` table: `tenant_id, max_bytes, used_bytes, updated_at` | P0 | S | — |
| 10B.2 | Create migration for `storage_quotas` | P0 | S | 10B.1 |
| 10B.3 | Implement Redis cache for quota hot-reads: `storage:quota:{tenant_id}` → `{max, used}` with 5-min TTL | P0 | S | — |
| 10B.4 | Design `lifecycle_policies` table: `policy_id, tenant_id, bucket, prefix_pattern, action, age_days, enabled` | P0 | S | — |

## 10C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 10C.1 | Implement gRPC server: `GeneratePresignedUrl`, `PutObject`, `GetObject`, `DeleteObject`, `CheckQuota` | P0 | L | — |
| 10C.2 | Implement Kafka producer for `storage.usage` events | P0 | S | — |
| 10C.3 | Implement lifecycle policy cron job — scan MinIO and apply retention rules daily | P0 | M | — |
| 10C.4 | Implement Prometheus metrics: `storage_bytes_used` (by tenant), `storage_operations_total` (by operation), `presigned_urls_generated_total` | P0 | S | — |
| 10C.5 | Implement MinIO health check endpoint | P0 | S | — |

---

# MODULE 11: Vocabulary & Model Config Service

## 11A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 11A.1 | Implement vocabulary CRUD logic — validate word lists, compute boost weights, enforce max size (50K words) | P0 | M | — |
| 11A.2 | Implement glossary CRUD logic — validate term pairs, enforce max size (10K pairs) | P0 | M | — |
| 11A.3 | Implement per-tenant STT config resolver — merge tenant config with system defaults | P0 | M | — |
| 11A.4 | Implement provider preference chain builder — `[primary, fallback1, fallback2]` per tenant | P0 | M | — |
| 11A.5 | Implement pipeline config builder — assemble step list based on tenant preferences | P0 | M | — |
| 11A.6 | Implement config versioning — audit trail of all config changes with `changed_by`, `changed_at` | P1 | M | — |

## 11B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 11B.1 | Design `vocabularies` table: `vocab_id, tenant_id, name, words (JSONB), word_count, created_at, updated_at` | P0 | S | — |
| 11B.2 | Design `glossaries` table: `glossary_id, tenant_id, name, source_lang, target_lang, terms (JSONB), term_count, created_at, updated_at` | P0 | S | — |
| 11B.3 | Design `tenant_configs` table: `tenant_id, stt_config (JSONB), tts_config (JSONB), pipeline_config (JSONB), provider_preferences (JSONB), updated_at, updated_by` | P0 | M | — |
| 11B.4 | Design `config_audit_log` table: `audit_id, tenant_id, config_type, old_value (JSONB), new_value (JSONB), changed_by, changed_at` | P1 | S | — |
| 11B.5 | Create migrations for all config tables | P0 | M | 11B.1-11B.4 |
| 11B.6 | Implement Redis cache for config hot-reads: `config:{tenant_id}:{type}` with 5-min TTL, invalidate on update | P0 | M | — |

## 11C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 11C.1 | Define REST endpoints for vocabulary CRUD: `POST/GET/PUT/DELETE /v1/vocabularies/{id}` | P0 | M | — |
| 11C.2 | Define REST endpoints for glossary CRUD: `POST/GET/PUT/DELETE /v1/glossaries/{id}` | P0 | M | — |
| 11C.3 | Define REST endpoints for tenant config: `GET/PUT /v1/config/stt`, `/v1/config/tts`, `/v1/config/pipeline` | P0 | M | — |
| 11C.4 | Implement gRPC server: `GetTenantConfig`, `GetVocabulary`, `GetGlossary`, `GetProviderChain` — called by STT/TTS/Translation services per-job | P0 | L | — |
| 11C.5 | Implement Kafka producer for `config.updated` events (triggers cache invalidation across services) | P0 | S | — |
| 11C.6 | Implement Prometheus metrics: `config_reads_total`, `config_cache_hit_rate`, `config_updates_total` | P0 | S | — |

---

# MODULE 12: Job Orchestrator Service

## 12A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 12A.1 | Implement job state machine: `queued → preprocessing → lang_detection → stt_inference → diarization → llm_enrichment → translation → postprocessing → completed | failed` | P0 | L | — |
| 12A.2 | Implement DAG pipeline parser — read pipeline_config JSONB, build execution DAG with dependencies | P0 | L | — |
| 12A.3 | Implement priority queue manager — 4 priority levels, weighted fair scheduling across tenants | P0 | L | — |
| 12A.4 | Implement retry policy engine — configurable max retries, exponential backoff, dead-letter after exhaustion | P0 | M | — |
| 12A.5 | Implement timeout enforcement — per-step configurable timeouts, kill and mark failed on expiry | P0 | M | — |
| 12A.6 | Implement job cancellation — emit cancel signals to active workers, release resources | P0 | M | — |
| 12A.7 | Implement estimated time calculator — based on queue depth, historical processing times, file duration | P1 | M | — |
| 12A.8 | Implement job dependency resolver — job B waits for job A completion | P1 | M | — |
| 12A.9 | Implement coordination with AI Agent Orchestrator — request routing/planning decisions before dispatching to STT | P0 | L | 19 |

## 12B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 12B.1 | Design `job_steps` table: `step_id, job_id, step_type, status, provider, started_at, completed_at, error_message, retry_count, output_ref` | P0 | M | — |
| 12B.2 | Design `dead_letter_jobs` table: `job_id, step_type, failure_reason, original_payload (JSONB), created_at` | P0 | S | — |
| 12B.3 | Create migrations for orchestrator tables | P0 | M | 12B.1-12B.2 |
| 12B.4 | Implement Redis hot-cache for active job state: `job:state:{job_id}` → `{current_step, progress, priority}` | P0 | M | — |
| 12B.5 | Implement Redis sorted set for priority queue: `job:queue:{priority}` with score = timestamp | P0 | M | — |
| 12B.6 | Create indexes: `idx_job_steps_job_id`, `idx_job_steps_status`, `idx_jobs_priority_status` | P0 | S | — |

## 12C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 12C.1 | Implement Kafka consumer for `ingestion.jobs` (new job intake) | P0 | M | — |
| 12C.2 | Implement Kafka consumers for all step completion/failure topics: `preprocessing.*`, `stt.*`, `diarization.*`, `llm.enrichment.*`, `translation.*` | P0 | L | — |
| 12C.3 | Implement Kafka producers for per-service dispatch topics: `dispatch.preprocessing`, `dispatch.stt`, `dispatch.diarization`, `dispatch.llm`, `dispatch.translation` | P0 | M | — |
| 12C.4 | Implement Kafka producer for `jobs.lifecycle` events | P0 | S | — |
| 12C.5 | Implement gRPC server: `GetJobStatus`, `CancelJob`, `ListJobs`, `GetQueueDepth` | P0 | L | — |
| 12C.6 | Implement gRPC client to AI Agent Orchestrator for routing decisions | P0 | M | 19 |
| 12C.7 | Implement Prometheus metrics: `jobs_active_gauge`, `jobs_completed_total`, `jobs_failed_total`, `queue_depth_gauge` (by priority), `step_duration_seconds` (by step type) | P0 | M | — |

---

# MODULE 13: API Gateway

## 13A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 13A.1 | Configure Envoy/Kong as API gateway — routing rules, upstream service definitions | P0 | L | — |
| 13A.2 | Implement JWT validation middleware — verify signature, expiry, extract tenant_id and roles | P0 | M | 14 |
| 13A.3 | Implement API key authentication middleware — hash and lookup in Auth Service | P0 | M | 14 |
| 13A.4 | Implement rate limiter — token bucket per tenant per endpoint, configurable limits | P0 | L | — |
| 13A.5 | Implement request size enforcer — reject payloads exceeding limits (5GB upload, 1MB JSON) | P0 | S | — |
| 13A.6 | Implement circuit breaker per upstream service — track failure rates, open circuit at threshold | P0 | M | — |
| 13A.7 | Implement request ID injection — generate `X-Request-Id` (UUIDv4) if not present, propagate to upstream | P0 | S | — |
| 13A.8 | Implement API versioning router — `/v1/`, `/v2/` path-based routing | P0 | S | — |
| 13A.9 | Implement CORS configuration — per-tenant allowed origins | P1 | S | — |
| 13A.10 | Implement WebSocket upgrade passthrough for `/v1/stream/*` paths | P0 | M | — |

## 13B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 13B.1 | Implement Redis rate limiter storage: `ratelimit:{tenant_id}:{endpoint}` → token bucket state | P0 | M | — |
| 13B.2 | Implement Redis circuit breaker state: `circuit:{service}` → `{state, failure_count, last_failure}` | P0 | S | — |
| 13B.3 | Configure Elasticsearch access log index: structured JSON logs with `request_id`, `tenant_id`, `path`, `status`, `latency_ms` | P0 | M | — |

## 13C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 13C.1 | Configure TLS termination with mTLS for on-prem | P0 | M | — |
| 13C.2 | Configure upstream routes to all 20 backend services | P0 | L | — |
| 13C.3 | Implement gRPC call to Auth Service for token/key validation on each request | P0 | M | 14 |
| 13C.4 | Implement gRPC call to Billing Service for pre-flight quota check | P0 | S | 15 |
| 13C.5 | Configure Fluentd log shipper for access logs → Elasticsearch | P0 | M | — |
| 13C.6 | Implement Prometheus metrics: `gateway_requests_total`, `gateway_latency_seconds`, `gateway_errors_total` (by route, status), `rate_limit_rejections_total` | P0 | M | — |
| 13C.7 | Implement health endpoint `GET /healthz` (no auth required) | P0 | S | — |

---

# MODULE 14: Auth & User Service

## 14A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 14A.1 | Implement user registration — validate email, hash password (bcrypt cost 12), store user | P0 | M | — |
| 14A.2 | Implement email verification — generate token, send verification email, verify on click | P0 | M | — |
| 14A.3 | Implement login — validate credentials, generate JWT access token (15min) + refresh token (7 days) | P0 | M | — |
| 14A.4 | Implement JWT token generation with claims: `{user_id, tenant_id, org_id, roles, permissions}` | P0 | M | — |
| 14A.5 | Implement refresh token rotation — issue new pair on refresh, invalidate old refresh token | P0 | M | — |
| 14A.6 | Implement API key generation — random 32-byte key, store SHA-256 hash, associate with user/tenant | P0 | M | — |
| 14A.7 | Implement API key validation — hash incoming key, lookup in DB/cache | P0 | S | 14A.6 |
| 14A.8 | Implement RBAC permission system — define permissions matrix for `owner`, `admin`, `member`, `viewer` roles | P0 | L | — |
| 14A.9 | Implement organization/workspace management — create org, assign users, manage membership | P0 | L | — |
| 14A.10 | Implement user invitation — generate invite link, send email, accept/reject flow | P1 | M | — |
| 14A.11 | Implement password reset — generate reset token, email link, validate and update password | P0 | M | — |
| 14A.12 | Implement brute force protection — track failed attempts per email, lockout after 5 failures for 15 minutes | P0 | M | — |
| 14A.13 | Implement OAuth2/OIDC integration — Google and Microsoft providers, SAML for enterprise SSO | P1 | XL | — |
| 14A.14 | Implement TOTP-based MFA — enrollment (QR code), verification on login | P1 | L | — |
| 14A.15 | Implement session management — list active sessions (by JWT jti), force logout (add jti to blacklist) | P1 | M | — |
| 14A.16 | Implement account deletion with GDPR data erasure cascade | P1 | L | — |

## 14B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 14B.1 | Design `users` table: `user_id, email, password_hash, name, status (active/locked/deactivated), mfa_enabled, mfa_secret, email_verified, created_at, updated_at` | P0 | M | — |
| 14B.2 | Design `organizations` table: `org_id, name, slug, plan_tier, created_at` | P0 | S | — |
| 14B.3 | Design `org_members` table: `org_id, user_id, role, invited_by, joined_at` | P0 | S | — |
| 14B.4 | Design `api_keys` table: `key_id, key_hash, user_id, tenant_id, name, last_used_at, created_at, revoked_at` | P0 | S | — |
| 14B.5 | Design `login_attempts` table: `email, attempt_at, ip_address, success` | P0 | S | — |
| 14B.6 | Design `auth_audit_log` table: `event_id, user_id, event_type, ip_address, user_agent, metadata (JSONB), created_at` | P0 | S | — |
| 14B.7 | Create migrations for all auth tables | P0 | M | 14B.1-14B.6 |
| 14B.8 | Create indexes: `idx_users_email (unique)`, `idx_api_keys_hash`, `idx_org_members_user`, `idx_login_attempts_email_time` | P0 | S | 14B.7 |
| 14B.9 | Implement Redis session cache: `session:{jti}` → `{user_id, tenant_id}` for fast JWT validation | P0 | S | — |
| 14B.10 | Implement Redis token blacklist: `blacklist:{jti}` with TTL = token remaining lifetime | P0 | S | — |
| 14B.11 | Implement Redis brute force counter: `login_attempts:{email}` with 15-min TTL | P0 | S | — |

## 14C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 14C.1 | Define REST endpoints: `POST /v1/auth/register`, `POST /v1/auth/login`, `POST /v1/auth/refresh`, `POST /v1/auth/logout` | P0 | L | — |
| 14C.2 | Define REST endpoints: `POST /v1/auth/forgot-password`, `POST /v1/auth/reset-password`, `POST /v1/auth/verify-email` | P0 | M | — |
| 14C.3 | Define REST endpoints for API key management: `POST/GET/DELETE /v1/api-keys` | P0 | M | — |
| 14C.4 | Define REST endpoints for org management: `POST/GET/PUT /v1/organizations`, `POST/DELETE /v1/organizations/{id}/members` | P0 | L | — |
| 14C.5 | Define REST endpoints for user profile: `GET/PUT /v1/users/me`, `PUT /v1/users/me/password` | P0 | M | — |
| 14C.6 | Implement gRPC server: `ValidateToken(jwt) → UserContext`, `ValidateApiKey(key) → UserContext` — called by API Gateway on every request | P0 | M | — |
| 14C.7 | Implement Kafka producer for `auth.events` topic | P0 | S | — |
| 14C.8 | Implement Prometheus metrics: `auth_logins_total`, `auth_failures_total`, `auth_registrations_total`, `api_keys_active_gauge` | P0 | S | — |
| 14C.9 | Integrate with SMTP service for email sending (verification, password reset, invitations) | P0 | M | — |

---

# MODULE 15: Billing & Usage Service

## 15A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 15A.1 | Implement usage event aggregator — consume events from all `*.usage` topics, increment per-tenant counters | P0 | L | — |
| 15A.2 | Implement quota checker — compare current usage against plan limits, return allow/deny decision | P0 | M | — |
| 15A.3 | Implement plan tier definitions — Free (60 min/month), Pro (600 min/month), Enterprise (unlimited), Custom | P0 | M | — |
| 15A.4 | Implement hourly/daily/monthly usage rollup — aggregate raw events into period summaries | P0 | L | — |
| 15A.5 | Implement quota threshold alerting — trigger notifications at 80%, 90%, 100% usage | P0 | M | 16 |
| 15A.6 | Implement Stripe subscription integration — create customers, manage subscriptions, handle webhooks | P1 | XL | — |
| 15A.7 | Implement metered billing reporter — report usage to Stripe for metered plans | P1 | L | 15A.6 |
| 15A.8 | Implement invoice PDF generator with line-item breakdown | P1 | L | — |
| 15A.9 | Implement prepaid credit pool — deduct credits per operation, alert on low balance | P1 | M | — |
| 15A.10 | Implement on-prem license key validator — validate annual license, enforce node/user limits | P0 | L | — |
| 15A.11 | Implement cost calculator per provider — apply per-minute/per-character rates per external API | P0 | M | — |

## 15B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 15B.1 | Design `usage_events` table (partitioned by month): `event_id, tenant_id, resource_type, quantity, provider, unit_cost, job_id, timestamp` | P0 | M | — |
| 15B.2 | Design `usage_summaries` table: `tenant_id, period (hourly/daily/monthly), resource_type, total_quantity, total_cost, period_start, period_end` | P0 | M | — |
| 15B.3 | Design `plans` table: `plan_id, name, tier, limits (JSONB: {stt_minutes, tts_characters, storage_gb, api_calls}), price_monthly, stripe_price_id` | P0 | S | — |
| 15B.4 | Design `tenant_subscriptions` table: `tenant_id, plan_id, status, stripe_subscription_id, current_period_start, current_period_end` | P0 | S | — |
| 15B.5 | Design `licenses` table: `license_key_hash, tenant_id, type, max_nodes, max_users, valid_from, valid_until, features (JSONB)` | P0 | S | — |
| 15B.6 | Create migrations for all billing tables | P0 | M | 15B.1-15B.5 |
| 15B.7 | Implement Redis quota counters: `quota:{tenant_id}:{resource}:{period}` → atomic counter with period-end TTL | P0 | M | — |
| 15B.8 | Implement Redis plan cache: `plan:{tenant_id}` → `{limits, tier}` with 1-hour TTL | P0 | S | — |
| 15B.9 | Create indexes: `idx_usage_events_tenant_time`, `idx_usage_summaries_tenant_period` | P0 | S | — |

## 15C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 15C.1 | Implement Kafka consumers for all `*.usage` topics: `stt.usage`, `tts.usage`, `streaming.usage`, `storage.usage` | P0 | L | — |
| 15C.2 | Implement gRPC server: `CheckQuota(tenant_id, resource, amount) → {allowed, remaining, limit}` — called by Gateway pre-flight | P0 | M | — |
| 15C.3 | Define REST endpoints: `GET /v1/billing/usage?period=...`, `GET /v1/billing/usage/current`, `GET /v1/billing/plan` | P0 | M | — |
| 15C.4 | Define REST endpoints for plan management (admin): `POST/PUT /v1/admin/plans`, `PUT /v1/admin/tenants/{id}/plan` | P0 | M | — |
| 15C.5 | Implement Stripe webhook handler: `POST /v1/billing/webhooks/stripe` | P1 | L | — |
| 15C.6 | Implement Kafka producer for `billing.alerts` topic | P0 | S | — |
| 15C.7 | Implement Prometheus metrics: `usage_events_processed_total`, `quota_checks_total`, `quota_rejections_total`, `revenue_total` (gauge) | P0 | S | — |

---

# MODULE 16: Notification Service

## 16A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 16A.1 | Implement webhook dispatcher — HTTP POST JSON payload to registered URL with HMAC-SHA256 signature | P0 | L | — |
| 16A.2 | Implement webhook retry engine — exponential backoff (1s, 10s, 60s), max 3 retries, DLQ after exhaustion | P0 | M | — |
| 16A.3 | Implement email notification sender — SMTP integration, HTML/text templates | P0 | M | — |
| 16A.4 | Implement email templates: job_completed, job_failed, quota_warning, welcome, invitation, password_reset | P0 | L | — |
| 16A.5 | Implement in-app notification store — persist notifications, mark as read, list unread | P1 | M | — |
| 16A.6 | Implement event filter engine — match incoming events against webhook event subscriptions | P0 | M | — |
| 16A.7 | Implement HMAC-SHA256 payload signing with per-tenant webhook secret | P0 | S | — |
| 16A.8 | Implement Slack incoming webhook integration | P2 | M | — |

## 16B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 16B.1 | Design `webhook_registrations` table: `webhook_id, tenant_id, url, secret_hash, events (JSONB), enabled, created_at` | P0 | S | — |
| 16B.2 | Design `webhook_deliveries` table: `delivery_id, webhook_id, event_type, payload_hash, status_code, response_body (truncated), attempt_number, delivered_at` | P0 | M | — |
| 16B.3 | Design `in_app_notifications` table: `notification_id, tenant_id, user_id, type, title, body, read, created_at` | P1 | S | — |
| 16B.4 | Create migrations for notification tables | P0 | M | 16B.1-16B.3 |
| 16B.5 | Create indexes: `idx_webhook_reg_tenant`, `idx_deliveries_webhook_time`, `idx_notifications_user_read` | P0 | S | — |
| 16B.6 | Implement 30-day delivery log retention policy — auto-purge old delivery records | P1 | S | — |

## 16C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 16C.1 | Implement Kafka consumers for: `jobs.lifecycle`, `billing.alerts`, `auth.events`, `agent.escalations` | P0 | L | — |
| 16C.2 | Define REST endpoints for webhook management: `POST/GET/PUT/DELETE /v1/webhooks` | P0 | M | — |
| 16C.3 | Define REST endpoint: `GET /v1/webhooks/{id}/deliveries` — delivery log with filtering | P0 | M | — |
| 16C.4 | Define REST endpoint: `POST /v1/webhooks/{id}/test` — send test payload | P1 | S | — |
| 16C.5 | Define REST endpoints for in-app notifications: `GET /v1/notifications`, `PUT /v1/notifications/{id}/read` | P1 | M | — |
| 16C.6 | Implement Prometheus metrics: `webhook_deliveries_total` (by status), `webhook_retry_total`, `emails_sent_total` | P0 | S | — |

---

# MODULE 17: Analytics & Reporting Service

## 17A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 17A.1 | Implement event ingestion pipeline — consume all lifecycle/usage events, transform and store in time-series format | P0 | L | — |
| 17A.2 | Implement pre-aggregation engine — compute hourly/daily/weekly/monthly rollups for common queries | P0 | L | — |
| 17A.3 | Implement tenant analytics calculator: usage trends, per-provider breakdown, cost trends, top-used languages | P0 | M | — |
| 17A.4 | Implement admin analytics calculator: system throughput, GPU utilization, queue latency, error rate trends | P0 | M | — |
| 17A.5 | Implement report generator — CSV and PDF export of analytics data | P1 | M | — |
| 17A.6 | Implement WER tracking — compare corrected transcripts against original to compute accuracy metrics | P2 | L | — |
| 17A.7 | Implement real-time dashboard data aggregator — maintain running counters for live monitoring | P2 | L | — |

## 17B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 17B.1 | Design `analytics_events` table (partitioned by day): `event_id, tenant_id, event_type, dimensions (JSONB), value, timestamp` | P0 | M | — |
| 17B.2 | Design `analytics_rollups` table: `tenant_id, metric, period, dimensions (JSONB), value, period_start` | P0 | M | — |
| 17B.3 | Create migrations and partitioning scripts | P0 | M | 17B.1-17B.2 |
| 17B.4 | Implement 90-day raw event retention, 3-year rollup retention | P0 | S | — |
| 17B.5 | Implement Redis cache for dashboard queries: `analytics:{tenant_id}:{metric}:{period}` with 5-min TTL | P0 | S | — |
| 17B.6 | Configure Elasticsearch index for analytics log search | P0 | M | — |

## 17C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 17C.1 | Implement Kafka consumers for all relevant event topics | P0 | L | — |
| 17C.2 | Define REST endpoints: `GET /v1/analytics/usage`, `GET /v1/analytics/costs`, `GET /v1/analytics/performance` — tenant-scoped | P0 | L | — |
| 17C.3 | Define REST endpoints: `GET /v1/admin/analytics/system`, `GET /v1/admin/analytics/tenants` — admin-only | P0 | M | — |
| 17C.4 | Define REST endpoint: `GET /v1/analytics/export?format={csv|pdf}&metric=...&range=...` | P1 | M | — |
| 17C.5 | Implement WebSocket endpoint for real-time dashboard updates (admin) | P2 | L | — |
| 17C.6 | Implement Prometheus metrics exposition for Grafana dashboards | P0 | M | — |

---

# MODULE 18: Admin & Configuration Service

## 18A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 18A.1 | Implement tenant lifecycle management — create tenant (provision DB rows, quotas, defaults), suspend, reactivate, delete | P0 | L | — |
| 18A.2 | Implement feature flag engine — boolean flags per tenant or global, with override hierarchy (global < tenant) | P0 | M | — |
| 18A.3 | Implement system health aggregator — poll all services health endpoints, compute overall status | P0 | M | — |
| 18A.4 | Implement model deployment trigger — call Kubeflow API to promote/rollback/A-B-split models | P0 | L | 21 |
| 18A.5 | Implement global config manager — rate limits, default quotas, system parameters with validation | P0 | M | — |
| 18A.6 | Implement admin audit log — record all admin actions with user, action, target, timestamp | P0 | M | — |
| 18A.7 | Implement user impersonation — admin generates scoped token as another user (with audit trail) | P2 | M | — |
| 18A.8 | Implement system alert configuration — define threshold-based alerts on CPU, memory, GPU, queue metrics | P1 | M | — |

## 18B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 18B.1 | Design `feature_flags` table: `flag_name, default_value (bool), description, created_at, updated_at` | P0 | S | — |
| 18B.2 | Design `tenant_feature_overrides` table: `tenant_id, flag_name, value (bool), set_by, set_at` | P0 | S | — |
| 18B.3 | Design `global_config` table: `config_key, config_value (JSONB), description, updated_by, updated_at` | P0 | S | — |
| 18B.4 | Design `admin_audit_log` table: `audit_id, admin_user_id, action, target_type, target_id, details (JSONB), ip_address, created_at` | P0 | S | — |
| 18B.5 | Create migrations for admin tables | P0 | M | 18B.1-18B.4 |
| 18B.6 | Implement Redis cache for feature flags: `flags:{tenant_id}` → `{flag: value, ...}` with 5-min TTL | P0 | S | — |

## 18C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 18C.1 | Define REST endpoints for tenant management: `POST/GET/PUT/DELETE /v1/admin/tenants` | P0 | L | — |
| 18C.2 | Define REST endpoints for feature flags: `GET/PUT /v1/admin/features`, `PUT /v1/admin/tenants/{id}/features` | P0 | M | — |
| 18C.3 | Define REST endpoint: `GET /v1/admin/health` — aggregated system health | P0 | M | — |
| 18C.4 | Define REST endpoints for model management: `GET /v1/admin/models`, `POST /v1/admin/models/{id}/promote`, `POST /v1/admin/models/{id}/rollback` | P0 | M | — |
| 18C.5 | Define REST endpoint: `GET /v1/admin/audit-log?filters=...` | P0 | M | — |
| 18C.6 | Implement gRPC health check client for all services | P0 | L | — |
| 18C.7 | Implement Kafka producer for `config.updated` events (feature flag changes, global config changes) | P0 | S | — |
| 18C.8 | Implement gRPC client to Kubeflow API for model operations | P0 | M | 21 |

---

# MODULE 19: AI Agent Orchestrator Service

## 19A — Core Logic / AI Inference `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 19A.1 | Implement Agent framework — ReAct loop (Observe → Think → Act → Observe) with custom LLM as reasoning engine via KServe | P0 | XL | 21 |
| 19A.2 | Implement Tool Registry — each microservice registers callable tools: `{tool_name, description, input_schema, service_endpoint}` | P0 | L | — |
| 19A.3 | Implement **Planning Agent** — analyze audio metadata + tenant config + system state → produce optimal pipeline configuration | P0 | XL | 19A.1 |
| 19A.4 | Implement **Routing Agent** — evaluate GPU availability, queue depth, provider costs, latency SLAs → select STT/TTS provider per job | P0 | XL | 19A.1 |
| 19A.5 | Implement **Recovery Agent** — consume failure events, diagnose root cause (model OOM? API quota? corrupt audio?), select recovery strategy (retry, alternate provider, reduce chunk size, skip step) | P0 | XL | 19A.1 |
| 19A.6 | Implement **Quality Agent** — monitor per-job confidence scores, trigger re-processing when below threshold (< 0.6 confidence) | P1 | L | 19A.1 |
| 19A.7 | Implement **Cost Optimization Agent** — track running cost per tenant per period, switch to cheaper providers when budget threshold approached | P1 | L | 19A.1 |
| 19A.8 | Implement agent decision tracer — log full reasoning chain, tool calls, observations, and final decision to Elasticsearch | P0 | L | — |
| 19A.9 | Implement agent confidence scorer — agents report confidence in each decision, escalate to human when below threshold | P1 | M | — |
| 19A.10 | Implement agent feedback loop — store job outcomes (actual latency, cost, quality), use as context for future decisions | P2 | XL | — |
| 19A.11 | Implement system state collector — aggregate GPU utilization, queue depths, provider health, active job counts as agent input context | P0 | L | — |

## 19B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 19B.1 | Design `agent_decisions` table: `decision_id, agent_type, job_id, tenant_id, input_context (JSONB), reasoning_trace (JSONB), decision (JSONB), confidence, execution_time_ms, created_at` | P0 | M | — |
| 19B.2 | Design `tool_registry` table: `tool_name, service, description, input_schema (JSONB), endpoint, enabled, created_at` | P0 | S | — |
| 19B.3 | Design `agent_feedback` table: `feedback_id, decision_id, job_id, actual_latency_ms, actual_cost, quality_score, created_at` | P2 | S | — |
| 19B.4 | Create migrations for agent tables | P0 | M | 19B.1-19B.3 |
| 19B.5 | Implement Redis cache for system state snapshot: `agent:system_state` → `{gpu_util, queue_depths, provider_health}` with 10-second TTL (high refresh rate) | P0 | M | — |
| 19B.6 | Configure Elasticsearch index for decision traces (searchable by agent_type, job_id, confidence range) | P0 | M | — |

## 19C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 19C.1 | Implement gRPC server: `PlanPipeline(job_context) → PipelinePlan`, `RouteProvider(job_context) → ProviderDecision`, `HandleFailure(failure_context) → RecoveryAction` | P0 | XL | — |
| 19C.2 | Implement gRPC client to KServe for custom LLM inference (agent reasoning engine) | P0 | L | 21 |
| 19C.3 | Implement gRPC clients to all registered tool services (dynamic dispatch based on tool registry) | P0 | L | — |
| 19C.4 | Implement Kafka consumer for `jobs.outcomes` (feedback data for agent learning) | P2 | M | — |
| 19C.5 | Implement Kafka consumer for `*.failed` topics (trigger Recovery Agent) | P0 | L | — |
| 19C.6 | Implement Kafka producer for `agent.escalations` topic (human-in-the-loop alerts) | P1 | S | — |
| 19C.7 | Implement Prometheus metrics: `agent_decisions_total` (by agent_type, outcome), `agent_decision_latency_seconds`, `agent_escalations_total`, `agent_confidence_histogram` | P0 | M | — |
| 19C.8 | Implement Prometheus metrics collector — scrape GPU/queue/provider metrics for system state context | P0 | M | — |

---

# MODULE 20: LLM Post-Processing Service

## 20A — Core Logic / AI Inference `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 20A.1 | Implement enrichment pipeline framework — configurable chain of enrichment steps per tenant | P0 | L | — |
| 20A.2 | Implement **Summarization** enrichment — prompt template + LLM inference → summary (brief/detailed) | P0 | L | 21 |
| 20A.3 | Implement **Action Item Extraction** enrichment — prompt template + LLM → structured action items list | P0 | L | 21 |
| 20A.4 | Implement **Named Entity Recognition** enrichment — LLM-based NER for people, orgs, dates, locations | P0 | L | 21 |
| 20A.5 | Implement **Smart Punctuation & Formatting** enrichment — LLM-based capitalization, punctuation, paragraph breaks | P0 | M | 21 |
| 20A.6 | Implement **Sentiment Analysis** enrichment — per-segment sentiment scoring | P1 | M | 21 |
| 20A.7 | Implement **Topic Detection** enrichment — identify key themes/topics | P1 | M | 21 |
| 20A.8 | Implement **Intent Classification** enrichment — classify segments by intent type | P1 | M | 21 |
| 20A.9 | Implement **PII Detection & Redaction** — regex-based pre-filter + LLM confirmation for SSN, credit cards, phone numbers, emails | P1 | L | 21 |
| 20A.10 | Implement prompt template engine — Jinja2 templates with variables `{transcript, language, domain, instructions}`, admin-configurable per enrichment type | P0 | M | — |
| 20A.11 | Implement transcript chunking for LLM context window — split long transcripts into overlapping windows for sequential processing, merge results | P0 | L | — |
| 20A.12 | Implement batch enrichment — process multiple transcripts in queue with configurable concurrency | P1 | M | — |

## 20B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 20B.1 | Design `enrichment_results` table: `enrichment_id, job_id, tenant_id, enrichments_applied (JSONB), summary, action_items (JSONB), entities (JSONB), sentiment (JSONB), topics (JSONB), pii_report (JSONB), processing_time_ms, tokens_used, created_at` | P0 | M | — |
| 20B.2 | Design `prompt_templates` table: `template_id, enrichment_type, name, template_text, variables (JSONB), is_default, tenant_id (null for system), created_at, updated_at` | P0 | M | — |
| 20B.3 | Create migrations for LLM tables | P0 | M | 20B.1-20B.2 |
| 20B.4 | Implement Redis cache for prompt templates: `prompt:{enrichment_type}:{tenant_id}` with 5-min TTL | P0 | S | — |

## 20C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 20C.1 | Implement Kafka consumer for LLM enrichment dispatch from Job Orchestrator | P0 | M | — |
| 20C.2 | Implement gRPC client to KServe for custom LLM inference | P0 | L | 21 |
| 20C.3 | Implement gRPC client to Vocabulary & Config Service for tenant enrichment config and prompt templates | P0 | S | 11 |
| 20C.4 | Define `EnrichmentCompleted` protobuf | P0 | S | — |
| 20C.5 | Implement Kafka producer for `llm.enrichment.completed` topic | P0 | S | 20C.4 |
| 20C.6 | Implement Kafka producer for `llm.usage` topic (tokens consumed for billing) | P0 | S | — |
| 20C.7 | Define REST endpoints for prompt template management: `GET/PUT /v1/prompts/{enrichment_type}` | P0 | M | — |
| 20C.8 | Implement Prometheus metrics: `llm_tokens_in_total`, `llm_tokens_out_total`, `llm_enrichment_duration_seconds` (by enrichment_type), `llm_errors_total` | P0 | M | — |

---

# MODULE 21: Kubeflow ML Pipeline Service

## 21A — Core Logic `[CORE]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 21A.1 | Deploy and configure Kubeflow on K8s cluster with GPU node pool integration | P0 | XL | — |
| 21A.2 | Configure KServe InferenceService for Whisper (large-v3) — define resource requests, autoscaling policy (1-N replicas based on queue depth) | P0 | XL | 21A.1 |
| 21A.3 | Configure KServe InferenceService for TTS model (VITS/Piper) | P0 | L | 21A.1 |
| 21A.4 | Configure KServe InferenceService for user's custom LLM — multi-GPU support, model parallelism for 7B-70B models | P0 | XL | 21A.1 |
| 21A.5 | Configure KServe InferenceService for pyannote.audio (diarization) | P0 | L | 21A.1 |
| 21A.6 | Configure KServe InferenceService for NLLB-200 (translation) | P0 | L | 21A.1 |
| 21A.7 | Configure KServe InferenceService for faster-whisper (streaming STT) | P0 | L | 21A.1 |
| 21A.8 | Implement model registry API wrapper — list models, versions, status, resource utilization | P0 | L | 21A.1 |
| 21A.9 | Implement model promotion workflow: upload candidate → validate on test set → deploy to staging → promote to production | P1 | XL | 21A.8 |
| 21A.10 | Implement Whisper fine-tuning pipeline — Kubeflow Pipeline with data prep, training, evaluation, registration steps | P1 | XL | 21A.1 |
| 21A.11 | Implement A/B traffic splitting — Istio VirtualService rules to split inference traffic between model versions | P1 | L | 21A.2 |
| 21A.12 | Implement canary deployment with automated rollback — monitor latency/error-rate, rollback if regression detected | P1 | L | 21A.11 |
| 21A.13 | Implement GPU resource quota manager — allocate GPU shares per model type, prevent starvation | P0 | L | — |
| 21A.14 | Implement model health monitor — detect serving errors, latency spikes, OOM events, trigger alerts | P1 | M | — |
| 21A.15 | Implement scale-to-zero for non-critical models (language detection, translation) with cold-start budget | P1 | M | 21A.1 |

## 21B — Database / Caching `[DATA]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 21B.1 | Design `model_catalog` table: `model_id, name, type (stt/tts/llm/diarization/translation/langdetect), framework, current_version, status, gpu_memory_mb, created_at` | P0 | M | — |
| 21B.2 | Design `model_versions` table: `version_id, model_id, version_tag, artifact_path (MinIO), metrics (JSONB), status (candidate/staging/production/retired), deployed_at, created_at` | P0 | M | — |
| 21B.3 | Design `training_runs` table: `run_id, model_id, pipeline_run_id, hyperparams (JSONB), metrics (JSONB), dataset_version, status, started_at, completed_at` | P1 | M | — |
| 21B.4 | Design `gpu_allocations` table: `node_id, gpu_index, model_id, allocated_memory_mb, utilization_percent, updated_at` | P0 | S | — |
| 21B.5 | Create migrations for ML tables | P0 | M | 21B.1-21B.4 |
| 21B.6 | Implement Redis cache for model endpoints: `model:endpoint:{model_type}:{version}` → `{url, status, replicas}` with 30-second TTL | P0 | S | — |

## 21C — API / Inter-service Communication `[API]`

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| 21C.1 | Implement gRPC/REST gateway to KServe predict endpoints — unified inference interface for all consuming services | P0 | XL | — |
| 21C.2 | Define REST endpoints for model catalog: `GET /v1/admin/models`, `GET /v1/admin/models/{id}/versions` | P0 | M | — |
| 21C.3 | Define REST endpoint: `POST /v1/admin/models/{id}/deploy` — trigger KServe deployment | P0 | M | — |
| 21C.4 | Define REST endpoint: `POST /v1/admin/models/{id}/promote` — promote version candidate → production | P1 | M | — |
| 21C.5 | Define REST endpoint: `POST /v1/admin/models/{id}/rollback` — revert to previous production version | P1 | M | — |
| 21C.6 | Define REST endpoint: `POST /v1/admin/training/run` — trigger Kubeflow training pipeline | P1 | L | — |
| 21C.7 | Define REST endpoint: `GET /v1/admin/gpu/status` — GPU utilization across cluster | P0 | M | — |
| 21C.8 | Implement Prometheus metrics: `model_inference_latency_seconds` (by model, version), `model_replicas_gauge`, `gpu_utilization_percent`, `model_errors_total` | P0 | M | — |
| 21C.9 | Implement Kafka producer for `model.deployed`, `model.health_alert` events | P0 | S | — |

---

# CROSS-CUTTING INFRASTRUCTURE TASKS

## Shared Foundation Tasks

| Task ID | Sub-Task | Category | Priority | Effort |
|---------|----------|----------|----------|--------|
| INFRA.1 | Set up Kubernetes cluster with GPU node pools (NVIDIA device plugin, GPU feature discovery) | `[CORE]` | P0 | XL |
| INFRA.2 | Deploy and configure Kubeflow (Pipelines, KServe, Katib, Model Registry) on K8s | `[CORE]` | P0 | XL |
| INFRA.3 | Deploy MinIO cluster with erasure coding for on-prem object storage | `[DATA]` | P0 | L |
| INFRA.4 | Deploy PostgreSQL HA cluster (primary + replica, PgBouncer connection pooling) | `[DATA]` | P0 | L |
| INFRA.5 | Deploy Redis Sentinel cluster (3 nodes, HA) | `[DATA]` | P0 | L |
| INFRA.6 | Deploy Kafka cluster (3 brokers, ZooKeeper or KRaft) with topic auto-creation | `[API]` | P0 | L |
| INFRA.7 | Deploy Elasticsearch cluster (3 nodes) for search and log aggregation | `[DATA]` | P0 | L |
| INFRA.8 | Configure Istio service mesh for mTLS, traffic management, circuit breaking | `[API]` | P0 | XL |
| INFRA.9 | Deploy Prometheus + Grafana stack for metrics and dashboards | `[API]` | P0 | L |
| INFRA.10 | Deploy Jaeger for distributed tracing (OpenTelemetry collector) | `[API]` | P0 | M |
| INFRA.11 | Deploy Fluentd + Kibana for centralized logging | `[API]` | P0 | M |
| INFRA.12 | Deploy HashiCorp Vault for secrets management | `[CORE]` | P0 | L |
| INFRA.13 | Set up Docker registry (Harbor) for on-prem container image storage | `[CORE]` | P0 | M |
| INFRA.14 | Create Helm charts for each microservice deployment | `[API]` | P0 | XL |
| INFRA.15 | Configure CI/CD pipeline (GitLab CI / Jenkins) for build, test, deploy | `[CORE]` | P0 | XL |
| INFRA.16 | Set up Trivy container image vulnerability scanning in CI pipeline | `[CORE]` | P0 | M |
| INFRA.17 | Create shared protobuf definitions repository with CI-based code generation | `[API]` | P0 | L |
| INFRA.18 | Create shared library: OpenTelemetry instrumentation, logging, error handling, health check boilerplate | `[CORE]` | P0 | L |
| INFRA.19 | Create shared library: Kafka producer/consumer wrapper with exactly-once semantics | `[API]` | P0 | L |
| INFRA.20 | Create shared library: gRPC interceptors for auth, tracing, logging, error handling | `[API]` | P0 | L |
| INFRA.21 | Create shared library: Redis client wrapper with connection pooling, serialization, TTL management | `[DATA]` | P0 | M |
| INFRA.22 | Set up database migration framework (Alembic or Flyway) with CI integration | `[DATA]` | P0 | M |
| INFRA.23 | Configure Alertmanager rules for P0 incidents (service down, GPU OOM, queue depth > threshold, error rate spike) | `[API]` | P0 | L |

---

# SUMMARY STATISTICS

| Category | P0 Tasks | P1 Tasks | P2 Tasks | Total |
|----------|----------|----------|----------|-------|
| `[CORE]` Core Logic / AI | 87 | 42 | 16 | 145 |
| `[DATA]` Database / Caching | 62 | 14 | 5 | 81 |
| `[API]` API / Inter-service | 78 | 26 | 4 | 108 |
| **Infrastructure** | 23 | 0 | 0 | 23 |
| **TOTAL** | **250** | **82** | **25** | **357** |

| Effort | Count |
|--------|-------|
| S (< 1 day) | ~120 |
| M (1-3 days) | ~140 |
| L (3-5 days) | ~65 |
| XL (5-10 days) | ~32 |
| **Estimated Total (P0 only)** | **~180-220 engineer-days** |
