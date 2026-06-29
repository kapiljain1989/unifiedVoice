package domain

import "time"

type TranscriptStatus string

const (
	StatusDraft     TranscriptStatus = "draft"
	StatusFinalized TranscriptStatus = "finalized"
)

type Transcript struct {
	ID              string           `json:"id" db:"id"`
	JobID           string           `json:"job_id" db:"job_id"`
	TenantID        string           `json:"tenant_id" db:"tenant_id"`
	Language        string           `json:"language" db:"language"`
	FullText        string           `json:"full_text" db:"full_text"`
	Segments        []Segment        `json:"segments" db:"segments"`
	Provider        string           `json:"provider" db:"provider"`
	Model           string           `json:"model" db:"model"`
	AudioDurationMs int64            `json:"audio_duration_ms" db:"audio_duration_ms"`
	WordCount       int              `json:"word_count" db:"word_count"`
	Confidence      float64          `json:"confidence" db:"confidence"`
	Status          TranscriptStatus `json:"status" db:"status"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at" db:"updated_at"`
}

type Segment struct {
	Index      int             `json:"index"`
	Text       string          `json:"text"`
	StartMs    int64           `json:"start_ms"`
	EndMs      int64           `json:"end_ms"`
	Confidence float64         `json:"confidence"`
	Speaker    string          `json:"speaker,omitempty"`
	Language   string          `json:"language,omitempty"`
	Words      []WordTimestamp `json:"words,omitempty"`
}

type WordTimestamp struct {
	Word       string  `json:"word"`
	StartMs    int64   `json:"start_ms"`
	EndMs      int64   `json:"end_ms"`
	Confidence float64 `json:"confidence"`
}

type SearchResult struct {
	TranscriptID    string           `json:"transcript_id"`
	Snippet         string           `json:"snippet"`
	Score           float64          `json:"score"`
	Language        string           `json:"language"`
	CreatedAt       time.Time        `json:"created_at"`
	WordCount       int              `json:"word_count"`
	AudioDurationMs int64            `json:"audio_duration_ms"`
	Status          TranscriptStatus `json:"status"`
}
