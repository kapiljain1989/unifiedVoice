# PHASE 6: Low-Level Design (LLD) — Part 1: Core AI & Data Services

## UnifiedVoice — Enterprise STT/TTS Microservices Platform

**Status:** Draft — Awaiting Approval  
**Date:** 2026-06-26  
**Version:** 1.0  
**Primary Language:** Go (Golang)  
**Depends On:** [Phase 5 — High-Level Design](./PHASE-5-HIGH-LEVEL-DESIGN.md)

---

## Document Structure

- **Part 1 (this file):** Modules 1–11 (Core AI/Audio + Data/Transcript Services)
- **Part 2:** Modules 12–21 (Platform, Orchestration, Agentic, ML Pipeline)

---

# MODULE 1: Audio Ingestion Service

## 1.1 REST API Endpoints

### POST /v1/audio/upload

Upload a single audio/video file for transcription.

```
Method:  POST
Path:    /v1/audio/upload
Auth:    Bearer JWT or X-API-Key
Content: multipart/form-data
Limits:  Max 5GB file size
```

**Request (multipart/form-data):**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `file` | binary | Yes (or `url`) | Audio/video file |
| `url` | string | Yes (or `file`) | URL to fetch audio from |
| `language` | string | No | ISO 639-1 code or `"auto"` (default: `"auto"`) |
| `pipeline` | string | No | Pipeline preset: `"standard"`, `"quick"`, `"full"` (default: `"standard"`) |
| `priority` | string | No | `"critical"`, `"high"`, `"normal"`, `"low"` (default: `"normal"`) |
| `provider` | string | No | `"local"`, `"openai"`, `"google"`, `"azure"`, `"auto"` (default: tenant config) |
| `diarization` | boolean | No | Enable speaker diarization (default: tenant config) |
| `expected_speakers` | integer | No | Hint for diarization (1-20) |
| `translation_targets` | string[] | No | Target language codes for translation |
| `callback_url` | string | No | Webhook URL for completion notification |
| `metadata` | JSON | No | Custom key-value metadata attached to job |

**Response (202 Accepted):**

```json
{
  "data": {
    "job_id": "01J5KXYZ1234567890ABCDEF",
    "status": "queued",
    "file_name": "meeting-recording.mp3",
    "file_size_bytes": 52428800,
    "duration_ms": 3600000,
    "codec": "mp3",
    "sample_rate": 44100,
    "channels": 2,
    "pipeline": "standard",
    "priority": "normal",
    "provider": "auto",
    "estimated_wait_seconds": 120,
    "created_at": "2026-06-26T14:30:00Z"
  },
  "meta": {
    "request_id": "req_abc123"
  }
}
```

**Error Responses:**

| Status | Code | Condition |
|--------|------|-----------|
| 400 | `INVALID_INPUT` | Unsupported format, missing file/url |
| 401 | `UNAUTHORIZED` | Invalid/expired token |
| 413 | `PAYLOAD_TOO_LARGE` | File exceeds 5GB limit |
| 429 | `QUOTA_EXCEEDED` | Tenant quota exhausted |
| 429 | `RATE_LIMITED` | Too many requests |

### POST /v1/audio/upload-batch

```
Method:  POST
Path:    /v1/audio/upload-batch
Auth:    Bearer JWT or X-API-Key
Content: multipart/form-data
Limits:  Max 50 files, 10GB total
```

**Response (202 Accepted):**

```json
{
  "data": {
    "batch_id": "batch_01J5KXYZ",
    "jobs": [
      { "job_id": "01J5KX001", "file_name": "file1.mp3", "status": "queued" },
      { "job_id": "01J5KX002", "file_name": "file2.wav", "status": "queued" }
    ],
    "total_files": 2,
    "total_size_bytes": 104857600
  }
}
```

### GET /v1/jobs/{job_id}

```
Method:  GET
Path:    /v1/jobs/{job_id}
Auth:    Bearer JWT or X-API-Key
```

**Response (200 OK):**

```json
{
  "data": {
    "job_id": "01J5KXYZ1234567890ABCDEF",
    "status": "processing",
    "current_step": "stt_inference",
    "progress_percent": 65,
    "steps": [
      { "step": "ingestion", "status": "completed", "duration_ms": 1200 },
      { "step": "preprocessing", "status": "completed", "duration_ms": 45000 },
      { "step": "language_detection", "status": "completed", "duration_ms": 1800, "result": { "language": "en" } },
      { "step": "stt_inference", "status": "in_progress", "progress_percent": 65, "provider": "local", "model": "whisper-large-v3" },
      { "step": "diarization", "status": "pending" },
      { "step": "llm_enrichment", "status": "pending" },
      { "step": "notification", "status": "pending" }
    ],
    "file_name": "meeting-recording.mp3",
    "duration_ms": 3600000,
    "created_at": "2026-06-26T14:30:00Z",
    "updated_at": "2026-06-26T14:45:00Z"
  }
}
```

### DELETE /v1/jobs/{job_id}

Cancel a queued or in-progress job.

```
Method:  DELETE
Path:    /v1/jobs/{job_id}
Auth:    Bearer JWT (member+ role)
```

**Response (200 OK):**

```json
{
  "data": {
    "job_id": "01J5KXYZ1234567890ABCDEF",
    "status": "cancelled",
    "cancelled_at": "2026-06-26T14:46:00Z"
  }
}
```

## 1.2 Go Domain Types

```go
// services/ingestion/internal/domain/models.go

package domain

type JobStatus string

const (
    JobStatusQueued      JobStatus = "queued"
    JobStatusProcessing  JobStatus = "processing"
    JobStatusCompleted   JobStatus = "completed"
    JobStatusFailed      JobStatus = "failed"
    JobStatusCancelled   JobStatus = "cancelled"
)

type Priority string

const (
    PriorityCritical Priority = "critical"
    PriorityHigh     Priority = "high"
    PriorityNormal   Priority = "normal"
    PriorityLow      Priority = "low"
)

type PipelinePreset string

const (
    PipelineStandard PipelinePreset = "standard"  // preprocess → langdetect → stt → diarize → llm → notify
    PipelineQuick    PipelinePreset = "quick"      // preprocess → stt → notify (no diarize/llm)
    PipelineFull     PipelinePreset = "full"        // all steps including translation
)

type Job struct {
    ID                string            `json:"job_id" db:"id"`
    TenantID          string            `json:"tenant_id" db:"tenant_id"`
    UserID            string            `json:"user_id" db:"user_id"`
    Status            JobStatus         `json:"status" db:"status"`
    FileName          string            `json:"file_name" db:"file_name"`
    FilePath          string            `json:"-" db:"file_path"`
    FileSizeBytes     int64             `json:"file_size_bytes" db:"file_size_bytes"`
    DurationMs        int64             `json:"duration_ms" db:"duration_ms"`
    Codec             string            `json:"codec" db:"codec"`
    SampleRate        int               `json:"sample_rate" db:"sample_rate"`
    Channels          int               `json:"channels" db:"channels"`
    Language          string            `json:"language" db:"language"`
    Pipeline          PipelinePreset    `json:"pipeline" db:"pipeline"`
    Priority          Priority          `json:"priority" db:"priority"`
    Provider          string            `json:"provider" db:"provider"`
    PipelineConfig    PipelineConfig    `json:"pipeline_config" db:"pipeline_config"`
    CallbackURL       string            `json:"callback_url,omitempty" db:"callback_url"`
    CustomMetadata    map[string]string `json:"metadata,omitempty" db:"custom_metadata"`
    ErrorMessage      string            `json:"error_message,omitempty" db:"error_message"`
    TranscriptID      string            `json:"transcript_id,omitempty" db:"transcript_id"`
    CreatedAt         time.Time         `json:"created_at" db:"created_at"`
    UpdatedAt         time.Time         `json:"updated_at" db:"updated_at"`
}

type PipelineConfig struct {
    Steps              []string `json:"steps"`
    Diarization        bool     `json:"diarization"`
    ExpectedSpeakers   int      `json:"expected_speakers,omitempty"`
    TranslationTargets []string `json:"translation_targets,omitempty"`
    LLMEnrichments     []string `json:"llm_enrichments,omitempty"`
}

type AudioMetadata struct {
    DurationMs  int64  `json:"duration_ms"`
    Codec       string `json:"codec"`
    SampleRate  int    `json:"sample_rate"`
    Channels    int    `json:"channels"`
    BitDepth    int    `json:"bit_depth"`
    FileSizeBytes int64 `json:"file_size_bytes"`
}
```

## 1.3 Database DDL

```sql
-- migrations/ingestion/001_create_jobs.up.sql

CREATE TABLE IF NOT EXISTS jobs (
    id               VARCHAR(26) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    user_id          VARCHAR(26) NOT NULL,
    status           VARCHAR(20) NOT NULL DEFAULT 'queued',
    file_name        TEXT NOT NULL,
    file_path        TEXT NOT NULL,
    file_size_bytes  BIGINT NOT NULL,
    duration_ms      BIGINT,
    codec            VARCHAR(20),
    sample_rate      INTEGER,
    channels         SMALLINT,
    language         VARCHAR(10) DEFAULT 'auto',
    pipeline         VARCHAR(20) NOT NULL DEFAULT 'standard',
    priority         VARCHAR(20) NOT NULL DEFAULT 'normal',
    provider         VARCHAR(20) DEFAULT 'auto',
    pipeline_config  JSONB NOT NULL DEFAULT '{}',
    callback_url     TEXT,
    custom_metadata  JSONB DEFAULT '{}',
    error_message    TEXT,
    transcript_id    VARCHAR(26),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_jobs_tenant_id ON jobs(tenant_id);
CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_tenant_status ON jobs(tenant_id, status);
CREATE INDEX idx_jobs_created_at ON jobs(created_at DESC);
CREATE INDEX idx_jobs_priority_status ON jobs(priority, status) WHERE status = 'queued';

CREATE TRIGGER trg_jobs_updated_at
    BEFORE UPDATE ON jobs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- migrations/ingestion/001_create_jobs.down.sql
DROP TABLE IF EXISTS jobs;
```

## 1.4 Protobuf Definitions

```protobuf
// proto/ingestion/v1/ingestion.proto

syntax = "proto3";
package unifiedvoice.ingestion.v1;

option go_package = "github.com/unifiedvoice/proto/gen/ingestion/v1;ingestionv1";

import "google/protobuf/timestamp.proto";

message AudioMetadata {
  int64  duration_ms = 1;
  string codec = 2;
  int32  sample_rate = 3;
  int32  channels = 4;
  int32  bit_depth = 5;
  int64  file_size_bytes = 6;
}

message PipelineConfig {
  repeated string steps = 1;
  bool diarization = 2;
  int32 expected_speakers = 3;
  repeated string translation_targets = 4;
  repeated string llm_enrichments = 5;
}

// Published to Kafka topic: ingestion.jobs.created
message JobCreatedEvent {
  string job_id = 1;
  string tenant_id = 2;
  string user_id = 3;
  string file_path = 4;
  AudioMetadata metadata = 5;
  PipelineConfig pipeline_config = 6;
  string priority = 7;
  string provider = 8;
  string language = 9;
  string callback_url = 10;
  google.protobuf.Timestamp created_at = 11;
}
```

## 1.5 Service Interface

```go
// services/ingestion/internal/service/service.go

package service

type IngestionService interface {
    UploadFile(ctx context.Context, req UploadRequest) (*UploadResponse, error)
    UploadFromURL(ctx context.Context, req URLUploadRequest) (*UploadResponse, error)
    UploadBatch(ctx context.Context, req BatchUploadRequest) (*BatchUploadResponse, error)
    GetJobStatus(ctx context.Context, jobID string) (*JobStatus, error)
    CancelJob(ctx context.Context, jobID string) error
}

type UploadRequest struct {
    TenantID          string
    UserID            string
    File              io.Reader
    FileName          string
    FileSize          int64
    Language          string
    Pipeline          string
    Priority          string
    Provider          string
    Diarization       *bool
    ExpectedSpeakers  *int
    TranslationTargets []string
    CallbackURL       string
    Metadata          map[string]string
}

type UploadResponse struct {
    JobID              string
    Status             string
    FileName           string
    FileSizeBytes      int64
    DurationMs         int64
    Codec              string
    SampleRate         int
    Channels           int
    Pipeline           string
    Priority           string
    Provider           string
    EstimatedWaitSec   int
    CreatedAt          time.Time
}
```

## 1.6 Repository Interface

```go
// services/ingestion/internal/repository/repository.go

package repository

type JobRepository interface {
    Create(ctx context.Context, job *domain.Job) error
    GetByID(ctx context.Context, tenantID, jobID string) (*domain.Job, error)
    UpdateStatus(ctx context.Context, jobID string, status domain.JobStatus, errMsg string) error
    ListByTenant(ctx context.Context, tenantID string, filter JobFilter) ([]domain.Job, int, error)
}

type JobFilter struct {
    Status   *domain.JobStatus
    Priority *domain.Priority
    Page     int
    PageSize int
    SortBy   string
    SortOrder string
}
```

---

# MODULE 2: Audio Preprocessing Service

## 2.1 Kafka Consumer Specification

```
Consumer Group: preprocessing-workers
Input Topic:    ingestion.jobs.created
Output Topics:  preprocessing.completed, preprocessing.failed
Concurrency:    Configurable (default: 5 concurrent jobs per pod)
```

## 2.2 Go Domain Types

```go
// services/preprocessing/internal/domain/models.go

package domain

type PreprocessingResult struct {
    JobID              string         `json:"job_id" db:"job_id"`
    ChunkCount         int            `json:"chunk_count" db:"chunk_count"`
    TotalDurationMs    int64          `json:"total_duration_ms" db:"total_duration_ms"`
    NoiseReduction     bool           `json:"noise_reduction" db:"noise_reduction"`
    Normalized         bool           `json:"normalized" db:"normalized"`
    Status             string         `json:"status" db:"status"`
    ErrorMessage       string         `json:"error_message,omitempty" db:"error_message"`
    StartedAt          time.Time      `json:"started_at" db:"started_at"`
    CompletedAt        *time.Time     `json:"completed_at,omitempty" db:"completed_at"`
}

type AudioChunk struct {
    Index      int    `json:"index"`
    Path       string `json:"path"`
    DurationMs int64  `json:"duration_ms"`
    StartMs    int64  `json:"start_ms"`
    EndMs      int64  `json:"end_ms"`
}

type ChunkManifest struct {
    JobID          string       `json:"job_id"`
    TenantID       string       `json:"tenant_id"`
    Chunks         []AudioChunk `json:"chunks"`
    TotalDurationMs int64       `json:"total_duration_ms"`
    SampleRate     int          `json:"sample_rate"`
    Format         string       `json:"format"`
}
```

## 2.3 Service Interface

```go
// services/preprocessing/internal/service/service.go

package service

type PreprocessingService interface {
    ProcessJob(ctx context.Context, event *ingestionv1.JobCreatedEvent) error
}

type Transcoder interface {
    Transcode(ctx context.Context, inputPath string, opts TranscodeOptions) (string, error)
}

type TranscodeOptions struct {
    SampleRate   int    // target: 16000
    Channels     int    // target: 1 (mono)
    BitDepth     int    // target: 16
    Format       string // target: "wav"
}

type Chunker interface {
    Chunk(ctx context.Context, wavPath string, opts ChunkOptions) ([]AudioChunk, error)
}

type ChunkOptions struct {
    ChunkDurationMs  int64 // default: 30000 (30s)
    OverlapMs        int64 // default: 2000 (2s)
}

type NoiseReducer interface {
    Reduce(ctx context.Context, wavPath string) (string, error)
}
```

## 2.4 Database DDL

```sql
-- migrations/preprocessing/001_create_preprocessing_results.up.sql

CREATE TABLE IF NOT EXISTS preprocessing_results (
    job_id           VARCHAR(26) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    chunk_count      INTEGER NOT NULL DEFAULT 0,
    total_duration_ms BIGINT NOT NULL DEFAULT 0,
    noise_reduction  BOOLEAN NOT NULL DEFAULT false,
    normalized       BOOLEAN NOT NULL DEFAULT false,
    status           VARCHAR(20) NOT NULL DEFAULT 'processing',
    error_message    TEXT,
    started_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at     TIMESTAMPTZ
);

CREATE INDEX idx_preproc_tenant ON preprocessing_results(tenant_id);
```

## 2.5 Protobuf Definitions

```protobuf
// proto/events/v1/preprocessing.proto

message AudioChunk {
  int32  index = 1;
  string path = 2;
  int64  duration_ms = 3;
  int64  start_ms = 4;
  int64  end_ms = 5;
}

// Published to Kafka topic: preprocessing.completed
message PreprocessingCompletedEvent {
  string job_id = 1;
  string tenant_id = 2;
  repeated AudioChunk chunks = 3;
  int64  total_duration_ms = 4;
  int32  sample_rate = 5;
  string format = 6;
}

// Published to Kafka topic: preprocessing.failed
message PreprocessingFailedEvent {
  string job_id = 1;
  string tenant_id = 2;
  string error_code = 3;
  string error_message = 4;
}
```

---

# MODULE 3: STT Engine Service (Batch)

## 3.1 Go Domain Types — Provider Abstraction

```go
// services/stt-batch/internal/provider/provider.go

package provider

type STTProvider interface {
    Name() string
    Transcribe(ctx context.Context, req TranscribeRequest) (*TranscribeResult, error)
    SupportsStreaming() bool
    HealthCheck(ctx context.Context) error
}

type TranscribeRequest struct {
    AudioPath    string
    AudioBytes   []byte
    Language     string
    SampleRate   int
    Vocabulary   []HotWord
    ModelName    string
}

type HotWord struct {
    Word  string  `json:"word"`
    Boost float32 `json:"boost"`
}

type TranscribeResult struct {
    Segments   []TranscriptSegment `json:"segments"`
    Language   string              `json:"language"`
    Provider   string              `json:"provider"`
    Model      string              `json:"model"`
    DurationMs int64               `json:"duration_ms"`
}

type TranscriptSegment struct {
    Text       string  `json:"text"`
    StartMs    int64   `json:"start_ms"`
    EndMs      int64   `json:"end_ms"`
    Confidence float32 `json:"confidence"`
    Words      []Word  `json:"words,omitempty"`
}

type Word struct {
    Text       string  `json:"text"`
    StartMs    int64   `json:"start_ms"`
    EndMs      int64   `json:"end_ms"`
    Confidence float32 `json:"confidence"`
}
```

```go
// services/stt-batch/internal/provider/local_whisper.go

package provider

type LocalWhisperProvider struct {
    kserveClient *kserve.InferenceClient
    modelName    string
}

func NewLocalWhisperProvider(endpoint string, model string) (*LocalWhisperProvider, error) { ... }

func (p *LocalWhisperProvider) Name() string { return "local_whisper" }

func (p *LocalWhisperProvider) Transcribe(ctx context.Context, req TranscribeRequest) (*TranscribeResult, error) {
    // 1. Read audio bytes from MinIO (or use req.AudioBytes)
    // 2. Build KServe V2 InferRequest with audio tensor
    // 3. Send gRPC Infer to KServe whisper endpoint
    // 4. Parse response into TranscriptSegments
    // 5. Return result with provider="local_whisper", model=p.modelName
    ...
}
```

```go
// services/stt-batch/internal/provider/openai_api.go

package provider

type OpenAIAPIProvider struct {
    httpClient  *http.Client
    apiKey      string
    baseURL     string
    breaker     *gobreaker.CircuitBreaker
}

func NewOpenAIAPIProvider(apiKey string) *OpenAIAPIProvider { ... }

func (p *OpenAIAPIProvider) Name() string { return "openai_api" }

func (p *OpenAIAPIProvider) Transcribe(ctx context.Context, req TranscribeRequest) (*TranscribeResult, error) {
    // 1. Build multipart request to POST /v1/audio/transcriptions
    // 2. Set model="whisper-1", language, response_format="verbose_json"
    // 3. Send via circuit breaker
    // 4. Parse response into TranscriptSegments
    // 5. Track cost: file_duration_seconds * $0.006/min
    ...
}
```

## 3.2 Provider Strategy Engine

```go
// services/stt-batch/internal/provider/strategy.go

package provider

type StrategyType string

const (
    StrategyLocalOnly      StrategyType = "local_only"
    StrategyAPIOnly        StrategyType = "api_only"
    StrategyLocalPreferred StrategyType = "local_preferred"
    StrategyCostOptimized  StrategyType = "cost_optimized"
)

type ProviderStrategy interface {
    SelectProvider(ctx context.Context, job JobContext) (STTProvider, error)
}

type JobContext struct {
    JobID          string
    TenantID       string
    AudioDuration  int64
    Language       string
    TenantConfig   TenantSTTConfig
    SystemState    SystemState
}

type TenantSTTConfig struct {
    Strategy        StrategyType
    PreferredProvider string
    FallbackChain   []string  // e.g., ["local_whisper", "openai_api", "google_speech"]
    ModelPreference string
    MaxCostPerMinute float64
}

type SystemState struct {
    GPUAvailableSlots int
    QueueDepth        int
    ProviderHealth    map[string]bool
}

type LocalPreferredStrategy struct {
    providers   map[string]STTProvider
    agentClient agentv1.AgentOrchestratorClient
}

func (s *LocalPreferredStrategy) SelectProvider(ctx context.Context, job JobContext) (STTProvider, error) {
    // 1. Check if local GPU is available (via agent or direct check)
    // 2. If available → return local provider
    // 3. If saturated → return first healthy API provider from fallback chain
    // 4. If all unhealthy → return error
    ...
}
```

## 3.3 Chunk Merger

```go
// services/stt-batch/internal/service/merger.go

package service

type ChunkMerger struct {
    overlapMs int64  // 2000ms default
}

// MergeChunks stitches per-chunk transcripts into a unified timeline.
// Handles the 2-second overlap region by selecting the segment with higher confidence.
func (m *ChunkMerger) MergeChunks(chunks []ChunkResult) []provider.TranscriptSegment {
    // 1. Sort chunks by index
    // 2. For each adjacent pair, identify overlapping region
    // 3. In overlap: keep words from whichever chunk has higher avg confidence
    // 4. Adjust timestamps: chunk[i].start_ms += chunk[i].globalOffset
    // 5. Return unified segment list
    ...
}

type ChunkResult struct {
    Index      int
    GlobalOffsetMs int64  // chunk_index * (chunk_duration - overlap)
    Segments   []provider.TranscriptSegment
}
```

## 3.4 Database DDL

```sql
-- migrations/stt/001_create_stt_tables.up.sql

CREATE TABLE IF NOT EXISTS stt_results (
    job_id           VARCHAR(26) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    provider         VARCHAR(30) NOT NULL,
    model            VARCHAR(50) NOT NULL,
    language         VARCHAR(10) NOT NULL,
    segments         JSONB NOT NULL DEFAULT '[]',
    confidence_avg   REAL,
    word_count       INTEGER NOT NULL DEFAULT 0,
    duration_ms      BIGINT NOT NULL DEFAULT 0,
    cost_cents       INTEGER DEFAULT 0,
    started_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at     TIMESTAMPTZ
);

CREATE INDEX idx_stt_results_tenant ON stt_results(tenant_id);
CREATE INDEX idx_stt_results_provider ON stt_results(tenant_id, provider);

CREATE TABLE IF NOT EXISTS provider_usage (
    id               BIGSERIAL PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    provider         VARCHAR(30) NOT NULL,
    usage_date       DATE NOT NULL,
    minutes_used     REAL NOT NULL DEFAULT 0,
    cost_cents       INTEGER NOT NULL DEFAULT 0,
    request_count    INTEGER NOT NULL DEFAULT 0,
    UNIQUE(tenant_id, provider, usage_date)
);

CREATE INDEX idx_provider_usage_tenant_date ON provider_usage(tenant_id, usage_date);
```

## 3.5 Protobuf Definitions

```protobuf
// proto/stt/v1/stt.proto

syntax = "proto3";
package unifiedvoice.stt.v1;

option go_package = "github.com/unifiedvoice/proto/gen/stt/v1;sttv1";

message Word {
  string text = 1;
  int64  start_ms = 2;
  int64  end_ms = 3;
  float  confidence = 4;
}

message TranscriptSegment {
  string text = 1;
  int64  start_ms = 2;
  int64  end_ms = 3;
  float  confidence = 4;
  repeated Word words = 5;
  string speaker_label = 6;
}

// Published to Kafka topic: stt.completed
message STTCompletedEvent {
  string job_id = 1;
  string tenant_id = 2;
  string provider = 3;
  string model = 4;
  string language = 5;
  repeated TranscriptSegment segments = 6;
  int32  word_count = 7;
  float  confidence_avg = 8;
  int64  duration_ms = 9;
  int32  cost_cents = 10;
}

// Published to Kafka topic: stt.failed
message STTFailedEvent {
  string job_id = 1;
  string tenant_id = 2;
  string provider = 3;
  string error_code = 4;
  string error_message = 5;
  int32  retry_count = 6;
}

// Published to Kafka topic: usage.stt
message STTUsageEvent {
  string tenant_id = 1;
  string job_id = 2;
  string provider = 3;
  string model = 4;
  int64  audio_duration_ms = 5;
  int32  cost_cents = 6;
  int32  word_count = 7;
}
```

---

# MODULE 4: Real-Time STT Streaming Service

## 4.1 WebSocket Protocol Specification

### Connection

```
URL:    wss://{host}/v1/stream/stt?token={jwt}
        wss://{host}/v1/stream/stt  (token in first message)
```

### Message Types (Client → Server)

```json
// 1. Session Configuration (must be first message)
{
  "type": "session_config",
  "language": "en",
  "provider": "local",
  "vocabulary": ["UnifiedVoice", "KServe", "Kubeflow"],
  "sample_rate": 16000,
  "encoding": "pcm_s16le",
  "interim_results": true,
  "max_duration_seconds": 3600
}

// 2. Audio Frame (binary WebSocket message)
// Raw PCM bytes: 16kHz, 16-bit signed little-endian, mono
// Recommended: 100ms chunks (3200 bytes per frame)

// 3. End of Stream
{
  "type": "end_of_stream"
}
```

### Message Types (Server → Client)

```json
// 1. Session Started
{
  "type": "session_started",
  "session_id": "sess_01J5KX001",
  "language": "en",
  "provider": "local",
  "model": "faster-whisper-large-v3"
}

// 2. Partial Result (interim transcription)
{
  "type": "partial",
  "text": "Hello how are",
  "confidence": 0.82,
  "segment_index": 0
}

// 3. Final Result (finalized segment after endpoint)
{
  "type": "final",
  "text": "Hello, how are you?",
  "start_ms": 0,
  "end_ms": 2100,
  "confidence": 0.95,
  "words": [
    { "text": "Hello,", "start_ms": 0, "end_ms": 450, "confidence": 0.97 },
    { "text": "how", "start_ms": 500, "end_ms": 700, "confidence": 0.95 },
    { "text": "are", "start_ms": 750, "end_ms": 900, "confidence": 0.93 },
    { "text": "you?", "start_ms": 950, "end_ms": 2100, "confidence": 0.94 }
  ],
  "segment_index": 0
}

// 4. Session End
{
  "type": "session_end",
  "session_id": "sess_01J5KX001",
  "full_transcript": "Hello, how are you? I'm doing well...",
  "duration_ms": 45000,
  "word_count": 312,
  "segment_count": 15
}

// 5. Error
{
  "type": "error",
  "code": "GPU_UNAVAILABLE",
  "message": "No GPU resources available for streaming inference"
}
```

## 4.2 Go Domain Types

```go
// services/stt-streaming/internal/domain/models.go

package domain

type StreamSession struct {
    SessionID   string    `json:"session_id"`
    TenantID    string    `json:"tenant_id"`
    UserID      string    `json:"user_id"`
    Language    string    `json:"language"`
    Provider    string    `json:"provider"`
    Model       string    `json:"model"`
    Status      string    `json:"status"` // active, ended, error
    StartedAt   time.Time `json:"started_at"`
    EndedAt     *time.Time `json:"ended_at,omitempty"`
    DurationMs  int64     `json:"duration_ms"`
    WordCount   int       `json:"word_count"`
}

type SessionConfig struct {
    Language         string   `json:"language"`
    Provider         string   `json:"provider"`
    Vocabulary       []string `json:"vocabulary"`
    SampleRate       int      `json:"sample_rate"`
    Encoding         string   `json:"encoding"`
    InterimResults   bool     `json:"interim_results"`
    MaxDurationSec   int      `json:"max_duration_seconds"`
}
```

## 4.3 Service Architecture

```go
// services/stt-streaming/internal/handler/websocket_handler.go

package handler

type StreamHandler struct {
    sessionManager *session.Manager
    authValidator  auth.TokenValidator
    limiter        *tenant.ConcurrencyLimiter
    metrics        *StreamMetrics
}

func (h *StreamHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
    // 1. Upgrade to WebSocket
    // 2. Authenticate (JWT from query param or first message)
    // 3. Check tenant concurrent stream limit
    // 4. Create session
    // 5. Read config message
    // 6. Initialize inference pipeline (KServe connection + VAD)
    // 7. Enter read loop:
    //    a. Read binary frame (audio)
    //    b. Feed to VAD
    //    c. If speech: buffer and send to inference
    //    d. If partial result available: send to client
    //    e. If endpoint detected: send final result
    //    f. If EOS message: finalize and close
    // 8. On disconnect: cleanup, emit usage event
    ...
}
```

```go
// services/stt-streaming/internal/session/manager.go

package session

type Manager struct {
    sessions sync.Map
    redis    *cache.Cache
    kserve   *kserve.InferenceClient
    vad      *vad.SileroVAD
}

type ActiveSession struct {
    ID             string
    TenantID       string
    Config         domain.SessionConfig
    Conn           *websocket.Conn
    AudioBuffer    *ring.Buffer
    ContextWindow  []float32     // Rolling Whisper context
    Segments       []domain.TranscriptSegment
    LastFinalIndex int
    StartedAt      time.Time
    BytesReceived  int64
    mu             sync.Mutex
}
```

## 4.4 Database DDL

```sql
-- migrations/stt/002_create_streaming_sessions.up.sql

CREATE TABLE IF NOT EXISTS streaming_sessions (
    session_id    VARCHAR(26) PRIMARY KEY,
    tenant_id     VARCHAR(64) NOT NULL,
    user_id       VARCHAR(26) NOT NULL,
    language      VARCHAR(10) NOT NULL,
    provider      VARCHAR(30) NOT NULL,
    model         VARCHAR(50) NOT NULL,
    duration_ms   BIGINT NOT NULL DEFAULT 0,
    word_count    INTEGER NOT NULL DEFAULT 0,
    segment_count INTEGER NOT NULL DEFAULT 0,
    started_at    TIMESTAMPTZ NOT NULL,
    ended_at      TIMESTAMPTZ
);

CREATE INDEX idx_streaming_tenant ON streaming_sessions(tenant_id);
CREATE INDEX idx_streaming_started ON streaming_sessions(started_at DESC);
```

---

# MODULE 5: TTS Generation Service

## 5.1 REST API Endpoints

### POST /v1/tts/synthesize

```
Method:  POST
Path:    /v1/tts/synthesize
Auth:    Bearer JWT or X-API-Key
Content: application/json
```

**Request:**

```json
{
  "text": "Hello, welcome to UnifiedVoice. Your meeting transcript is ready.",
  "voice_id": "en-US-female-1",
  "language": "en",
  "format": "mp3",
  "sample_rate": 24000,
  "speed": 1.0,
  "pitch": 0.0,
  "provider": "local",
  "ssml": false
}
```

**Response (200 OK):**

```json
{
  "data": {
    "request_id": "tts_01J5KX001",
    "audio_url": "https://api.unifiedvoice.local/v1/storage/download/tts/01J5KX001.mp3",
    "duration_ms": 4200,
    "format": "mp3",
    "sample_rate": 24000,
    "file_size_bytes": 67200,
    "characters_consumed": 68,
    "cached": false,
    "provider": "local",
    "voice_id": "en-US-female-1"
  }
}
```

### GET /v1/tts/voices

```
Method:  GET
Path:    /v1/tts/voices
Auth:    Bearer JWT or X-API-Key
Query:   ?language=en&gender=female&provider=local
```

**Response (200 OK):**

```json
{
  "data": {
    "voices": [
      {
        "voice_id": "en-US-female-1",
        "name": "Sarah",
        "language": "en-US",
        "gender": "female",
        "provider": "local",
        "model": "vits",
        "preview_url": "https://api.unifiedvoice.local/v1/storage/download/voice-samples/en-US-female-1.mp3",
        "is_custom": false
      },
      {
        "voice_id": "en-US-male-1",
        "name": "James",
        "language": "en-US",
        "gender": "male",
        "provider": "local",
        "model": "vits",
        "preview_url": "...",
        "is_custom": false
      }
    ],
    "total": 12
  }
}
```

## 5.2 Go Domain Types

```go
// services/tts/internal/domain/models.go

package domain

type SynthesizeRequest struct {
    Text       string  `json:"text" validate:"required,max=10000"`
    VoiceID    string  `json:"voice_id" validate:"required"`
    Language   string  `json:"language" validate:"required"`
    Format     string  `json:"format" validate:"oneof=wav mp3 ogg"`
    SampleRate int     `json:"sample_rate" validate:"oneof=16000 24000 48000"`
    Speed      float32 `json:"speed" validate:"min=0.5,max=2.0"`
    Pitch      float32 `json:"pitch" validate:"min=-1.0,max=1.0"`
    Provider   string  `json:"provider"`
    SSML       bool    `json:"ssml"`
}

type SynthesizeResponse struct {
    RequestID          string `json:"request_id"`
    AudioURL           string `json:"audio_url"`
    DurationMs         int64  `json:"duration_ms"`
    Format             string `json:"format"`
    SampleRate         int    `json:"sample_rate"`
    FileSizeBytes      int64  `json:"file_size_bytes"`
    CharactersConsumed int    `json:"characters_consumed"`
    Cached             bool   `json:"cached"`
    Provider           string `json:"provider"`
    VoiceID            string `json:"voice_id"`
}

type Voice struct {
    VoiceID    string `json:"voice_id" db:"voice_id"`
    Name       string `json:"name" db:"name"`
    Language   string `json:"language" db:"language"`
    Gender     string `json:"gender" db:"gender"`
    Provider   string `json:"provider" db:"provider"`
    Model      string `json:"model" db:"model"`
    IsCustom   bool   `json:"is_custom" db:"is_custom"`
    TenantID   *string `json:"tenant_id,omitempty" db:"tenant_id"`
    PreviewURL string `json:"preview_url,omitempty"`
    EmbeddingPath string `json:"-" db:"embedding_path"`
}
```

## 5.3 Database DDL

```sql
-- migrations/tts/001_create_tts_tables.up.sql

CREATE TABLE IF NOT EXISTS voices (
    voice_id       VARCHAR(50) PRIMARY KEY,
    name           VARCHAR(100) NOT NULL,
    language       VARCHAR(10) NOT NULL,
    gender         VARCHAR(10) NOT NULL,
    provider       VARCHAR(30) NOT NULL,
    model          VARCHAR(50) NOT NULL,
    is_custom      BOOLEAN NOT NULL DEFAULT false,
    tenant_id      VARCHAR(64),
    embedding_path TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_voices_language ON voices(language);
CREATE INDEX idx_voices_tenant ON voices(tenant_id) WHERE tenant_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS tts_requests (
    request_id      VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    text_hash       VARCHAR(64) NOT NULL,
    voice_id        VARCHAR(50) NOT NULL,
    language        VARCHAR(10) NOT NULL,
    format          VARCHAR(10) NOT NULL,
    sample_rate     INTEGER NOT NULL,
    provider        VARCHAR(30) NOT NULL,
    duration_ms     BIGINT NOT NULL DEFAULT 0,
    characters      INTEGER NOT NULL,
    file_path       TEXT NOT NULL,
    cached          BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tts_requests_tenant ON tts_requests(tenant_id);
CREATE INDEX idx_tts_requests_hash ON tts_requests(text_hash, voice_id, format);
```

---

# MODULE 6: Speaker Diarization Service

## 6.1 Go Domain Types

```go
// services/diarization/internal/domain/models.go

package domain

type DiarizationResult struct {
    JobID          string          `json:"job_id" db:"job_id"`
    TenantID       string          `json:"tenant_id" db:"tenant_id"`
    SpeakerCount   int             `json:"speaker_count" db:"speaker_count"`
    Segments       []SpeakerSegment `json:"segments" db:"segments"`
    OverlapSegments []OverlapSegment `json:"overlap_segments,omitempty" db:"overlap_segments"`
    ProcessingMs   int64           `json:"processing_ms" db:"processing_ms"`
}

type SpeakerSegment struct {
    SpeakerID string `json:"speaker_id"`
    StartMs   int64  `json:"start_ms"`
    EndMs     int64  `json:"end_ms"`
}

type OverlapSegment struct {
    Speakers []string `json:"speakers"`
    StartMs  int64    `json:"start_ms"`
    EndMs    int64    `json:"end_ms"`
}

type SpeakerAttributedSegment struct {
    Text       string  `json:"text"`
    SpeakerID  string  `json:"speaker_id"`
    StartMs    int64   `json:"start_ms"`
    EndMs      int64   `json:"end_ms"`
    Confidence float32 `json:"confidence"`
}
```

## 6.2 Service Interface

```go
// services/diarization/internal/service/service.go

package service

type DiarizationService interface {
    Diarize(ctx context.Context, req DiarizeRequest) (*DiarizeResult, error)
    MergeWithTranscript(ctx context.Context, diarization *domain.DiarizationResult, segments []sttv1.TranscriptSegment) ([]domain.SpeakerAttributedSegment, error)
}

type DiarizeRequest struct {
    JobID            string
    TenantID         string
    AudioPath        string
    ExpectedSpeakers *int
}
```

## 6.3 Database DDL

```sql
-- migrations/diarization/001_create_diarization_results.up.sql

CREATE TABLE IF NOT EXISTS diarization_results (
    job_id           VARCHAR(26) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    speaker_count    INTEGER NOT NULL DEFAULT 0,
    segments         JSONB NOT NULL DEFAULT '[]',
    overlap_segments JSONB DEFAULT '[]',
    processing_ms    BIGINT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_diarization_tenant ON diarization_results(tenant_id);

CREATE TABLE IF NOT EXISTS speaker_profiles (
    profile_id      VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    name            VARCHAR(100) NOT NULL,
    embedding_path  TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_speaker_profiles_tenant ON speaker_profiles(tenant_id);
```

---

# MODULE 7: Language Detection Service

## 7.1 gRPC Service Definition

```protobuf
// proto/langdetect/v1/langdetect.proto

syntax = "proto3";
package unifiedvoice.langdetect.v1;

option go_package = "github.com/unifiedvoice/proto/gen/langdetect/v1;langdetectv1";

service LanguageDetectionService {
  rpc DetectFromAudio(DetectFromAudioRequest) returns (LanguageDetectionResponse);
  rpc DetectFromText(DetectFromTextRequest) returns (LanguageDetectionResponse);
}

message DetectFromAudioRequest {
  bytes  audio_sample = 1;       // First 30 seconds of 16kHz WAV
  string audio_path = 2;         // OR MinIO path (service fetches)
  int32  sample_rate = 3;
}

message DetectFromTextRequest {
  string text = 1;
}

message DetectedLanguage {
  string code = 1;               // ISO 639-1 (e.g., "en", "es")
  string name = 2;               // English name (e.g., "English")
  float  confidence = 3;         // 0.0 - 1.0
}

message LanguageDetectionResponse {
  repeated DetectedLanguage languages = 1;  // Ranked by confidence
  string primary_language = 2;              // Top-1 code
}
```

## 7.2 Go Service Implementation

```go
// services/langdetect/internal/service/service.go

package service

type LangDetectService struct {
    kserveClient *kserve.InferenceClient
    textDetector *fasttext.Detector
    cache        *cache.Cache
}

func (s *LangDetectService) DetectFromAudio(ctx context.Context, req *langdetectv1.DetectFromAudioRequest) (*langdetectv1.LanguageDetectionResponse, error) {
    // 1. If audio_path provided, fetch first 30s from MinIO
    // 2. Check Redis cache by audio fingerprint
    // 3. Send audio to KServe Whisper (language detection head only)
    // 4. Parse top-N languages with confidence scores
    // 5. Cache result
    // 6. Return ranked languages
    ...
}
```

---

# MODULE 8: Translation Service

## 8.1 gRPC Service Definition

```protobuf
// proto/translation/v1/translation.proto

syntax = "proto3";
package unifiedvoice.translation.v1;

option go_package = "github.com/unifiedvoice/proto/gen/translation/v1;translationv1";

service TranslationService {
  rpc TranslateSegments(TranslateSegmentsRequest) returns (TranslateSegmentsResponse);
}

message TranslateSegmentsRequest {
  string job_id = 1;
  string tenant_id = 2;
  string source_language = 3;
  repeated string target_languages = 4;
  repeated TranslationSegment segments = 5;
  string glossary_id = 6;            // Optional tenant glossary
}

message TranslationSegment {
  string text = 1;
  int64  start_ms = 2;
  int64  end_ms = 3;
}

message TranslatedOutput {
  string language = 1;
  repeated TranslationSegment segments = 2;
}

message TranslateSegmentsResponse {
  repeated TranslatedOutput translations = 1;
  string provider = 2;
}
```

## 8.2 Database DDL

```sql
-- migrations/translation/001_create_translations.up.sql

CREATE TABLE IF NOT EXISTS translations (
    translation_id VARCHAR(26) PRIMARY KEY,
    job_id         VARCHAR(26) NOT NULL,
    tenant_id      VARCHAR(64) NOT NULL,
    source_lang    VARCHAR(10) NOT NULL,
    target_lang    VARCHAR(10) NOT NULL,
    provider       VARCHAR(30) NOT NULL,
    segment_count  INTEGER NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_translations_job ON translations(job_id);
CREATE INDEX idx_translations_tenant ON translations(tenant_id);
```

---

# MODULE 9: Transcript Management Service

## 9.1 REST API Endpoints

### GET /v1/transcripts

```
Method:  GET
Path:    /v1/transcripts
Auth:    Bearer JWT or X-API-Key
Query:   ?page=1&page_size=20&sort_by=created_at&sort_order=desc
         &status=completed&language=en&tag=meeting&folder_id=folder_001
         &search=quarterly+review
```

**Response (200 OK):**

```json
{
  "data": {
    "transcripts": [
      {
        "transcript_id": "tr_01J5KX001",
        "job_id": "01J5KXYZ123",
        "title": "Q2 Quarterly Review Meeting",
        "language": "en",
        "duration_ms": 3600000,
        "word_count": 8420,
        "speaker_count": 4,
        "tags": ["meeting", "quarterly"],
        "folder_id": "folder_001",
        "has_summary": true,
        "has_entities": true,
        "has_action_items": true,
        "current_version": 3,
        "created_at": "2026-06-26T14:30:00Z",
        "updated_at": "2026-06-26T15:00:00Z"
      }
    ]
  },
  "pagination": {
    "total": 142,
    "page": 1,
    "page_size": 20,
    "total_pages": 8
  }
}
```

### GET /v1/transcripts/{id}

**Response (200 OK):**

```json
{
  "data": {
    "transcript_id": "tr_01J5KX001",
    "job_id": "01J5KXYZ123",
    "title": "Q2 Quarterly Review Meeting",
    "language": "en",
    "duration_ms": 3600000,
    "word_count": 8420,
    "speaker_count": 4,
    "speakers": [
      { "id": "SPEAKER_0", "label": "Speaker 1" },
      { "id": "SPEAKER_1", "label": "Speaker 2" },
      { "id": "SPEAKER_2", "label": "Speaker 3" },
      { "id": "SPEAKER_3", "label": "Speaker 4" }
    ],
    "segments": [
      {
        "index": 0,
        "text": "Good morning everyone. Let's start the quarterly review.",
        "start_ms": 0,
        "end_ms": 3200,
        "speaker_id": "SPEAKER_0",
        "confidence": 0.95,
        "words": [
          { "text": "Good", "start_ms": 0, "end_ms": 300, "confidence": 0.97 },
          { "text": "morning", "start_ms": 350, "end_ms": 800, "confidence": 0.96 }
        ]
      }
    ],
    "summary": {
      "brief": "Q2 quarterly review covering revenue targets, product roadmap, and hiring plans.",
      "detailed": "The team reviewed Q2 performance against targets..."
    },
    "action_items": [
      { "text": "Prepare Q3 budget proposal", "assignee": "Speaker 2", "deadline_mentioned": "next Friday" },
      { "text": "Schedule follow-up with engineering", "assignee": "Speaker 1" }
    ],
    "entities": [
      { "text": "Q2", "type": "DATE", "count": 12 },
      { "text": "Acme Corp", "type": "ORGANIZATION", "count": 3 }
    ],
    "topics": ["revenue", "product roadmap", "hiring", "Q3 planning"],
    "sentiment": { "overall": "positive", "score": 0.72 },
    "tags": ["meeting", "quarterly"],
    "folder_id": "folder_001",
    "current_version": 3,
    "created_at": "2026-06-26T14:30:00Z",
    "updated_at": "2026-06-26T15:00:00Z"
  }
}
```

### PATCH /v1/transcripts/{id}

Edit a transcript segment (creates new version).

**Request:**

```json
{
  "updates": [
    {
      "segment_index": 5,
      "text": "Corrected text for this segment."
    }
  ],
  "title": "Updated Meeting Title"
}
```

**Response (200 OK):**

```json
{
  "data": {
    "transcript_id": "tr_01J5KX001",
    "current_version": 4,
    "updated_at": "2026-06-26T16:00:00Z"
  }
}
```

### GET /v1/transcripts/{id}/export

```
Method:  GET
Path:    /v1/transcripts/{id}/export
Query:   ?format=srt  (srt|vtt|txt|docx|pdf|json|csv)
         &include_speakers=true
         &include_timestamps=true
```

**Response:** Binary file download with appropriate Content-Type.

### GET /v1/transcripts/search

```
Method:  GET
Path:    /v1/transcripts/search
Query:   ?q=quarterly+review&language=en&from=2026-01-01&to=2026-06-30
         &tags=meeting&page=1&page_size=20
```

**Response (200 OK):**

```json
{
  "data": {
    "results": [
      {
        "transcript_id": "tr_01J5KX001",
        "title": "Q2 Quarterly Review Meeting",
        "snippet": "...discussed the <em>quarterly review</em> targets for...",
        "score": 0.92,
        "language": "en",
        "created_at": "2026-06-26T14:30:00Z"
      }
    ]
  },
  "pagination": { "total": 5, "page": 1, "page_size": 20, "total_pages": 1 }
}
```

## 9.2 Database DDL

```sql
-- migrations/transcript/001_create_transcript_tables.up.sql

CREATE TABLE IF NOT EXISTS transcripts (
    transcript_id    VARCHAR(26) PRIMARY KEY,
    job_id           VARCHAR(26) NOT NULL,
    tenant_id        VARCHAR(64) NOT NULL,
    title            TEXT,
    language         VARCHAR(10) NOT NULL,
    duration_ms      BIGINT NOT NULL DEFAULT 0,
    word_count       INTEGER NOT NULL DEFAULT 0,
    speaker_count    INTEGER NOT NULL DEFAULT 0,
    speakers         JSONB DEFAULT '[]',
    current_version  INTEGER NOT NULL DEFAULT 1,
    tags             JSONB DEFAULT '[]',
    folder_id        VARCHAR(26),
    summary_brief    TEXT,
    summary_detailed TEXT,
    action_items     JSONB DEFAULT '[]',
    entities         JSONB DEFAULT '[]',
    topics           JSONB DEFAULT '[]',
    sentiment        JSONB,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX idx_transcripts_tenant ON transcripts(tenant_id);
CREATE INDEX idx_transcripts_job ON transcripts(job_id);
CREATE INDEX idx_transcripts_folder ON transcripts(tenant_id, folder_id);
CREATE INDEX idx_transcripts_created ON transcripts(tenant_id, created_at DESC);
CREATE INDEX idx_transcripts_deleted ON transcripts(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_transcripts_tags ON transcripts USING GIN(tags);

CREATE TRIGGER trg_transcripts_updated_at
    BEFORE UPDATE ON transcripts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE IF NOT EXISTS transcript_versions (
    version_id       VARCHAR(26) PRIMARY KEY,
    transcript_id    VARCHAR(26) NOT NULL REFERENCES transcripts(transcript_id),
    version_number   INTEGER NOT NULL,
    segments         JSONB NOT NULL,
    edited_by        VARCHAR(26),
    change_summary   TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(transcript_id, version_number)
);

CREATE INDEX idx_versions_transcript ON transcript_versions(transcript_id);

CREATE TABLE IF NOT EXISTS transcript_annotations (
    annotation_id    VARCHAR(26) PRIMARY KEY,
    transcript_id    VARCHAR(26) NOT NULL REFERENCES transcripts(transcript_id),
    segment_index    INTEGER NOT NULL,
    user_id          VARCHAR(26) NOT NULL,
    comment          TEXT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_annotations_transcript ON transcript_annotations(transcript_id);

CREATE TABLE IF NOT EXISTS folders (
    folder_id        VARCHAR(26) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    parent_folder_id VARCHAR(26),
    name             VARCHAR(255) NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_folders_tenant ON folders(tenant_id);
CREATE INDEX idx_folders_parent ON folders(tenant_id, parent_folder_id);
```

## 9.3 Elasticsearch Index Mapping

```json
{
  "mappings": {
    "properties": {
      "transcript_id": { "type": "keyword" },
      "tenant_id": { "type": "keyword" },
      "title": { "type": "text", "analyzer": "standard" },
      "text": { "type": "text", "analyzer": "standard" },
      "language": { "type": "keyword" },
      "speakers": { "type": "keyword" },
      "tags": { "type": "keyword" },
      "folder_id": { "type": "keyword" },
      "duration_ms": { "type": "long" },
      "word_count": { "type": "integer" },
      "created_at": { "type": "date" },
      "updated_at": { "type": "date" },
      "segments": {
        "type": "nested",
        "properties": {
          "text": { "type": "text", "analyzer": "standard" },
          "speaker_id": { "type": "keyword" },
          "start_ms": { "type": "long" },
          "end_ms": { "type": "long" }
        }
      }
    }
  },
  "settings": {
    "number_of_shards": 3,
    "number_of_replicas": 1,
    "index.lifecycle.name": "transcript-ilm-policy"
  }
}
```

---

# MODULE 10: Storage Service

## 10.1 gRPC Service Definition

```protobuf
// proto/storage/v1/storage.proto

syntax = "proto3";
package unifiedvoice.storage.v1;

option go_package = "github.com/unifiedvoice/proto/gen/storage/v1;storagev1";

service StorageService {
  rpc Upload(UploadRequest) returns (UploadResponse);
  rpc Download(DownloadRequest) returns (stream DownloadChunk);
  rpc GeneratePresignedURL(PresignedURLRequest) returns (PresignedURLResponse);
  rpc Delete(DeleteRequest) returns (DeleteResponse);
  rpc CheckQuota(QuotaCheckRequest) returns (QuotaCheckResponse);
  rpc GetUsage(UsageRequest) returns (UsageResponse);
}

message UploadRequest {
  string bucket = 1;
  string key = 2;
  bytes  data = 3;
  string content_type = 4;
  string tenant_id = 5;
}

message UploadResponse {
  string path = 1;
  int64  size_bytes = 2;
  string etag = 3;
}

message DownloadRequest {
  string bucket = 1;
  string key = 2;
}

message DownloadChunk {
  bytes data = 1;
}

message PresignedURLRequest {
  string bucket = 1;
  string key = 2;
  string operation = 3;  // "GET" or "PUT"
  int32  expiry_seconds = 4;  // default: 3600
}

message PresignedURLResponse {
  string url = 1;
  string expires_at = 2;
}

message DeleteRequest {
  string bucket = 1;
  string key = 2;
}

message DeleteResponse {
  bool deleted = 1;
}

message QuotaCheckRequest {
  string tenant_id = 1;
  int64  requested_bytes = 2;
}

message QuotaCheckResponse {
  bool  allowed = 1;
  int64 used_bytes = 2;
  int64 max_bytes = 3;
  int64 remaining_bytes = 4;
}

message UsageRequest {
  string tenant_id = 1;
}

message UsageResponse {
  int64 used_bytes = 1;
  int64 max_bytes = 2;
  int32 object_count = 3;
}
```

## 10.2 Database DDL

```sql
-- migrations/storage/001_create_storage_tables.up.sql

CREATE TABLE IF NOT EXISTS storage_quotas (
    tenant_id    VARCHAR(64) PRIMARY KEY,
    max_bytes    BIGINT NOT NULL DEFAULT 107374182400,  -- 100GB default
    used_bytes   BIGINT NOT NULL DEFAULT 0,
    object_count INTEGER NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lifecycle_policies (
    policy_id    VARCHAR(26) PRIMARY KEY,
    tenant_id    VARCHAR(64),
    bucket       VARCHAR(100) NOT NULL,
    prefix       TEXT NOT NULL,
    action       VARCHAR(20) NOT NULL,  -- 'delete', 'archive'
    age_days     INTEGER NOT NULL,
    enabled      BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_lifecycle_enabled ON lifecycle_policies(enabled, bucket);
```

---

# MODULE 11: Vocabulary & Model Config Service

## 11.1 REST API Endpoints

### POST /v1/vocabularies

```
Method:  POST
Path:    /v1/vocabularies
Auth:    Bearer JWT (config:write permission)
Content: application/json
```

**Request:**

```json
{
  "name": "Medical Terminology",
  "words": [
    { "word": "myocardial", "boost": 1.5 },
    { "word": "infarction", "boost": 1.5 },
    { "word": "electrocardiogram", "boost": 2.0 },
    { "word": "ECG", "boost": 1.8 }
  ]
}
```

**Response (201 Created):**

```json
{
  "data": {
    "vocab_id": "vocab_01J5KX001",
    "name": "Medical Terminology",
    "word_count": 4,
    "created_at": "2026-06-26T14:30:00Z"
  }
}
```

### GET /v1/config/stt

Get tenant's STT configuration.

**Response (200 OK):**

```json
{
  "data": {
    "default_provider": "local",
    "provider_strategy": "local_preferred",
    "fallback_chain": ["local_whisper", "openai_api"],
    "default_model": "whisper-large-v3",
    "language": "auto",
    "punctuation": true,
    "profanity_filter": false,
    "vocabulary_ids": ["vocab_01J5KX001"],
    "diarization_default": true
  }
}
```

### PUT /v1/config/pipeline

Update tenant's pipeline configuration.

**Request:**

```json
{
  "default_steps": ["preprocess", "lang_detect", "stt", "diarize", "llm_enrich"],
  "llm_enrichments": ["summarize", "entities", "action_items", "smart_punctuation"],
  "auto_translate": false,
  "default_translation_targets": []
}
```

## 11.2 gRPC Service Definition

```protobuf
// proto/config/v1/config.proto

syntax = "proto3";
package unifiedvoice.config.v1;

option go_package = "github.com/unifiedvoice/proto/gen/config/v1;configv1";

service VocabConfigService {
  rpc GetTenantSTTConfig(GetConfigRequest) returns (TenantSTTConfig);
  rpc GetTenantTTSConfig(GetConfigRequest) returns (TenantTTSConfig);
  rpc GetTenantPipelineConfig(GetConfigRequest) returns (TenantPipelineConfig);
  rpc GetVocabulary(GetVocabularyRequest) returns (VocabularyResponse);
  rpc GetGlossary(GetGlossaryRequest) returns (GlossaryResponse);
  rpc GetProviderChain(GetConfigRequest) returns (ProviderChainResponse);
  rpc GetPromptTemplate(GetPromptTemplateRequest) returns (PromptTemplateResponse);
}

message GetConfigRequest {
  string tenant_id = 1;
}

message TenantSTTConfig {
  string default_provider = 1;
  string provider_strategy = 2;
  repeated string fallback_chain = 3;
  string default_model = 4;
  string language = 5;
  bool   punctuation = 6;
  bool   profanity_filter = 7;
  repeated string vocabulary_ids = 8;
  bool   diarization_default = 9;
}

message TenantPipelineConfig {
  repeated string default_steps = 1;
  repeated string llm_enrichments = 2;
  bool   auto_translate = 3;
  repeated string default_translation_targets = 4;
}

message GetVocabularyRequest {
  string tenant_id = 1;
  string vocab_id = 2;
}

message VocabularyWord {
  string word = 1;
  float  boost = 2;
}

message VocabularyResponse {
  string vocab_id = 1;
  string name = 2;
  repeated VocabularyWord words = 3;
}

message GetGlossaryRequest {
  string tenant_id = 1;
  string glossary_id = 2;
}

message GlossaryTerm {
  string source = 1;
  string target = 2;
}

message GlossaryResponse {
  string glossary_id = 1;
  string name = 2;
  string source_lang = 3;
  string target_lang = 4;
  repeated GlossaryTerm terms = 5;
}

message ProviderChainResponse {
  string strategy = 1;
  repeated string chain = 2;
}

message GetPromptTemplateRequest {
  string tenant_id = 1;
  string enrichment_type = 2;
}

message PromptTemplateResponse {
  string template_id = 1;
  string enrichment_type = 2;
  string template_text = 3;
  repeated string variables = 4;
}
```

## 11.3 Database DDL

```sql
-- migrations/config/001_create_config_tables.up.sql

CREATE TABLE IF NOT EXISTS vocabularies (
    vocab_id     VARCHAR(26) PRIMARY KEY,
    tenant_id    VARCHAR(64) NOT NULL,
    name         VARCHAR(255) NOT NULL,
    words        JSONB NOT NULL DEFAULT '[]',
    word_count   INTEGER NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_vocabularies_tenant ON vocabularies(tenant_id);

CREATE TABLE IF NOT EXISTS glossaries (
    glossary_id  VARCHAR(26) PRIMARY KEY,
    tenant_id    VARCHAR(64) NOT NULL,
    name         VARCHAR(255) NOT NULL,
    source_lang  VARCHAR(10) NOT NULL,
    target_lang  VARCHAR(10) NOT NULL,
    terms        JSONB NOT NULL DEFAULT '[]',
    term_count   INTEGER NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_glossaries_tenant ON glossaries(tenant_id);
CREATE INDEX idx_glossaries_langs ON glossaries(tenant_id, source_lang, target_lang);

CREATE TABLE IF NOT EXISTS tenant_configs (
    tenant_id         VARCHAR(64) PRIMARY KEY,
    stt_config        JSONB NOT NULL DEFAULT '{}',
    tts_config        JSONB NOT NULL DEFAULT '{}',
    pipeline_config   JSONB NOT NULL DEFAULT '{}',
    provider_prefs    JSONB NOT NULL DEFAULT '{}',
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by        VARCHAR(26)
);

CREATE TABLE IF NOT EXISTS config_audit_log (
    audit_id     VARCHAR(26) PRIMARY KEY,
    tenant_id    VARCHAR(64) NOT NULL,
    config_type  VARCHAR(30) NOT NULL,
    old_value    JSONB,
    new_value    JSONB NOT NULL,
    changed_by   VARCHAR(26) NOT NULL,
    changed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_config_audit_tenant ON config_audit_log(tenant_id, changed_at DESC);

CREATE TABLE IF NOT EXISTS prompt_templates (
    template_id     VARCHAR(26) PRIMARY KEY,
    enrichment_type VARCHAR(30) NOT NULL,
    name            VARCHAR(255) NOT NULL,
    template_text   TEXT NOT NULL,
    variables       JSONB DEFAULT '[]',
    is_default      BOOLEAN NOT NULL DEFAULT false,
    tenant_id       VARCHAR(64),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_prompts_type ON prompt_templates(enrichment_type, tenant_id);
```

---

**End of Part 1.** Part 2 covers Modules 12-21 (Platform, Orchestration, Agent, and ML Pipeline services).
