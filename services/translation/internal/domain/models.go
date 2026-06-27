package domain

import "time"

type Translation struct {
	TranslationID string              `json:"translation_id" db:"translation_id"`
	JobID         string              `json:"job_id" db:"job_id"`
	TenantID      string              `json:"tenant_id" db:"tenant_id"`
	SourceLang    string              `json:"source_lang" db:"source_lang"`
	TargetLang    string              `json:"target_lang" db:"target_lang"`
	Provider      string              `json:"provider" db:"provider"`
	SegmentCount  int                 `json:"segment_count" db:"segment_count"`
	Segments      []TranslatedSegment `json:"segments" db:"segments"`
	CreatedAt     time.Time           `json:"created_at" db:"created_at"`
}

type TranslatedSegment struct {
	Text    string `json:"text"`
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
}

type TranslateRequest struct {
	JobID          string
	TenantID       string
	SourceLanguage string
	TargetLanguages []string
	Segments       []SourceSegment
}

type SourceSegment struct {
	Text    string
	StartMs int64
	EndMs   int64
}

type TranslateOutput struct {
	Language string
	Segments []TranslatedSegment
}
