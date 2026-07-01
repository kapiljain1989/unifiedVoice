package domain

import "time"

type JobStatus string

const (
	JobStatusQueued     JobStatus = "queued"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
	JobStatusCancelled  JobStatus = "cancelled"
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
	PipelineStandard PipelinePreset = "standard"
	PipelineQuick    PipelinePreset = "quick"
	PipelineFull     PipelinePreset = "full"
)

type Job struct {
	ID             string            `json:"job_id" db:"id"`
	TenantID       string            `json:"tenant_id" db:"tenant_id"`
	UserID         string            `json:"user_id" db:"user_id"`
	Status         JobStatus         `json:"status" db:"status"`
	FileName       string            `json:"file_name" db:"file_name"`
	FilePath       string            `json:"-" db:"file_path"`
	FileSizeBytes  int64             `json:"file_size_bytes" db:"file_size_bytes"`
	DurationMs     int64             `json:"duration_ms" db:"duration_ms"`
	Codec          string            `json:"codec" db:"codec"`
	SampleRate     int               `json:"sample_rate" db:"sample_rate"`
	Channels       int               `json:"channels" db:"channels"`
	Language       string            `json:"language" db:"language"`
	Pipeline       PipelinePreset    `json:"pipeline" db:"pipeline"`
	Priority       Priority          `json:"priority" db:"priority"`
	Provider       string            `json:"provider" db:"provider"`
	PipelineConfig PipelineConfig    `json:"pipeline_config" db:"pipeline_config"`
	CallbackURL    string            `json:"callback_url,omitempty" db:"callback_url"`
	CustomMetadata map[string]string `json:"metadata,omitempty" db:"custom_metadata"`
	ErrorMessage   string            `json:"error_message,omitempty" db:"error_message"`
	TranscriptID   string            `json:"transcript_id,omitempty" db:"transcript_id"`
	RetentionDays  int               `json:"retention_days" db:"retention_days"`
	ExpiresAt      *time.Time        `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt      time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at" db:"updated_at"`
}

type PipelineConfig struct {
	Steps              []string `json:"steps"`
	Diarization        bool     `json:"diarization"`
	ExpectedSpeakers   int      `json:"expected_speakers,omitempty"`
	TranslationTargets []string `json:"translation_targets,omitempty"`
	LLMEnrichments     []string `json:"llm_enrichments,omitempty"`
}

type AudioMetadata struct {
	DurationMs    int64  `json:"duration_ms"`
	Codec         string `json:"codec"`
	SampleRate    int    `json:"sample_rate"`
	Channels      int    `json:"channels"`
	BitDepth      int    `json:"bit_depth"`
	FileSizeBytes int64  `json:"file_size_bytes"`
}

var AllowedContentTypes = map[string]bool{
	"audio/wav":           true,
	"audio/x-wav":         true,
	"audio/mpeg":          true,
	"audio/mp3":           true,
	"audio/flac":          true,
	"audio/ogg":           true,
	"audio/x-flac":        true,
	"audio/mp4":           true,
	"audio/m4a":           true,
	"audio/x-m4a":         true,
	"audio/webm":          true,
	"video/webm":          true,
	"application/ogg":     true,
	"application/octet-stream": true,
}

var AllowedExtensions = map[string]bool{
	".wav":  true,
	".mp3":  true,
	".flac": true,
	".ogg":  true,
	".m4a":  true,
	".webm": true,
	".mp4":  true,
	".wma":  true,
}
