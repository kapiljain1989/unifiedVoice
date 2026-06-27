package domain

import "time"

type DiarizationResult struct {
	JobID        string           `json:"job_id" db:"job_id"`
	TenantID     string           `json:"tenant_id" db:"tenant_id"`
	SpeakerCount int              `json:"speaker_count" db:"speaker_count"`
	Segments     []SpeakerSegment `json:"segments" db:"segments"`
	ProcessingMs int64            `json:"processing_ms" db:"processing_ms"`
	CreatedAt    time.Time        `json:"created_at" db:"created_at"`
}

type SpeakerSegment struct {
	SpeakerID  string  `json:"speaker_id"`
	StartMs    int64   `json:"start_ms"`
	EndMs      int64   `json:"end_ms"`
	Confidence float64 `json:"confidence"`
}
