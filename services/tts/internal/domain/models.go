package domain

import "time"

type TTSStatus string

const (
	StatusQueued     TTSStatus = "queued"
	StatusProcessing TTSStatus = "processing"
	StatusCompleted  TTSStatus = "completed"
	StatusFailed     TTSStatus = "failed"
)

type TTSRequest struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	UserID       string    `json:"user_id"`
	JobID        *string   `json:"job_id,omitempty"`
	Text         string    `json:"text"`
	VoiceID      string    `json:"voice_id"`
	Language     string    `json:"language"`
	Format       string    `json:"format"`
	Provider     string    `json:"provider"`
	Model        string    `json:"model"`
	Status       TTSStatus `json:"status"`
	DurationMs   *int64    `json:"duration_ms,omitempty"`
	Characters   int       `json:"characters"`
	FilePath     *string   `json:"file_path,omitempty"`
	AudioURL     *string   `json:"audio_url,omitempty"`
	ErrorMessage *string   `json:"error_message,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Voice struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Language  string    `json:"language"`
	Gender    string    `json:"gender"`
	Provider  string    `json:"provider"`
	Model     string    `json:"model"`
	IsDefault bool      `json:"is_default"`
	SampleURL *string   `json:"sample_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type SynthesisResult struct {
	AudioData  []byte `json:"-"`
	Format     string `json:"format"`
	DurationMs int64  `json:"duration_ms"`
	Provider   string `json:"provider"`
	Model      string `json:"model"`
}
