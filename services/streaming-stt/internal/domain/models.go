package domain

import "time"

type SessionStatus string

const (
	SessionActive SessionStatus = "active"
	SessionEnded  SessionStatus = "ended"
	SessionError  SessionStatus = "error"
)

type StreamSession struct {
	SessionID    string        `json:"session_id" db:"session_id"`
	TenantID     string        `json:"tenant_id" db:"tenant_id"`
	UserID       string        `json:"user_id" db:"user_id"`
	Language     string        `json:"language" db:"language"`
	Provider     string        `json:"provider" db:"provider"`
	Model        string        `json:"model" db:"model"`
	Status       SessionStatus `json:"status" db:"status"`
	DurationMs   int64         `json:"duration_ms" db:"duration_ms"`
	WordCount    int           `json:"word_count" db:"word_count"`
	SegmentCount int           `json:"segment_count" db:"segment_count"`
	StartedAt    time.Time     `json:"started_at" db:"started_at"`
	EndedAt      *time.Time    `json:"ended_at,omitempty" db:"ended_at"`
}

type SessionConfig struct {
	Language       string   `json:"language"`
	SampleRate     int      `json:"sample_rate"`
	Encoding       string   `json:"encoding"`
	InterimResults bool     `json:"interim_results"`
	Vocabulary     []string `json:"vocabulary,omitempty"`
}

// WebSocket message types (server → client)
type PartialResult struct {
	Type         string  `json:"type"` // "partial"
	Text         string  `json:"text"`
	Confidence   float64 `json:"confidence"`
	SegmentIndex int     `json:"segment_index"`
}

type FinalResult struct {
	Type         string  `json:"type"` // "final"
	Text         string  `json:"text"`
	StartMs      int64   `json:"start_ms"`
	EndMs        int64   `json:"end_ms"`
	Confidence   float64 `json:"confidence"`
	SegmentIndex int     `json:"segment_index"`
	SpeakerID    string  `json:"speaker_id,omitempty"`
}

type SessionEnd struct {
	Type         string `json:"type"` // "session_end"
	DurationMs   int64  `json:"duration_ms"`
	WordCount    int    `json:"word_count"`
	SegmentCount int    `json:"segment_count"`
}

type ErrorMessage struct {
	Type    string `json:"type"` // "error"
	Code    string `json:"code"`
	Message string `json:"message"`
}
