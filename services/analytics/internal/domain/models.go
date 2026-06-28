package domain

import (
	"encoding/json"
	"time"
)

type PipelineEvent struct {
	EventID       string          `json:"event_id" db:"event_id"`
	JobID         string          `json:"job_id" db:"job_id"`
	TenantID      string          `json:"tenant_id" db:"tenant_id"`
	Status        string          `json:"status" db:"status"`
	PipelineType  string          `json:"pipeline_type" db:"pipeline_type"`
	TotalDuration int64           `json:"total_duration_ms" db:"total_duration_ms"`
	StepCount     int             `json:"step_count" db:"step_count"`
	ErrorMessage  string          `json:"error_message" db:"error_message"`
	StepsJSON     json.RawMessage `json:"steps_json" db:"steps_json"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

type StepDetail struct {
	Step         string `json:"step"`
	Status       string `json:"status"`
	DurationMs   int64  `json:"duration_ms"`
	Provider     string `json:"provider,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

type DailyPipelineStats struct {
	TenantID      string    `json:"tenant_id" db:"tenant_id"`
	Day           time.Time `json:"day" db:"day"`
	PipelineType  string    `json:"pipeline_type" db:"pipeline_type"`
	TotalJobs     int64     `json:"total_jobs" db:"total_jobs"`
	CompletedJobs int64     `json:"completed_jobs" db:"completed_jobs"`
	FailedJobs    int64     `json:"failed_jobs" db:"failed_jobs"`
	CancelledJobs int64     `json:"cancelled_jobs" db:"cancelled_jobs"`
	TotalDuration int64     `json:"total_duration_ms" db:"total_duration_ms"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type DailyStepStats struct {
	TenantID      string    `json:"tenant_id" db:"tenant_id"`
	Day           time.Time `json:"day" db:"day"`
	StepName      string    `json:"step_name" db:"step_name"`
	TotalRuns     int64     `json:"total_runs" db:"total_runs"`
	CompletedRuns int64     `json:"completed_runs" db:"completed_runs"`
	FailedRuns    int64     `json:"failed_runs" db:"failed_runs"`
	SkippedRuns   int64     `json:"skipped_runs" db:"skipped_runs"`
	TotalDuration int64     `json:"total_duration_ms" db:"total_duration_ms"`
	MinDuration   int64     `json:"min_duration_ms" db:"min_duration_ms"`
	MaxDuration   int64     `json:"max_duration_ms" db:"max_duration_ms"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}
