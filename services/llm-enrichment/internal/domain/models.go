package domain

import "time"

type EnrichmentResult struct {
	JobID        string    `json:"job_id" db:"job_id"`
	TenantID     string    `json:"tenant_id" db:"tenant_id"`
	Summary      string    `json:"summary" db:"summary"`
	Entities     []Entity  `json:"entities"`
	ActionItems  []string  `json:"action_items"`
	Sentiment    string    `json:"sentiment" db:"sentiment"`
	Provider     string    `json:"provider" db:"provider"`
	Model        string    `json:"model" db:"model"`
	ProcessingMs int64     `json:"processing_ms" db:"processing_ms"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Entity struct {
	Text  string `json:"text"`
	Type  string `json:"type"`
	Count int    `json:"count"`
}
