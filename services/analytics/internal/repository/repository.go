package repository

import (
	"context"

	"github.com/unifiedvoice/services/analytics/internal/domain"
)

type EventRepository interface {
	InsertEvent(ctx context.Context, event *domain.PipelineEvent) error
	GetTopErrors(ctx context.Context, tenantID, from, to string, limit int) ([]ErrorSummary, error)
}

type PipelineStatsRepository interface {
	UpsertDailyStats(ctx context.Context, tenantID, pipelineType, status string, day string, durationMs int64) error
	GetDailyStats(ctx context.Context, tenantID, from, to string) ([]domain.DailyPipelineStats, error)
	GetOverview(ctx context.Context, tenantID, from, to string) (*OverviewResult, error)
}

type StepStatsRepository interface {
	UpsertStepStats(ctx context.Context, tenantID, stepName, status string, day string, durationMs int64) error
	GetStepPerformance(ctx context.Context, tenantID, from, to string) ([]StepPerformanceResult, error)
}

type OverviewResult struct {
	TotalJobs     int64   `json:"total_jobs"`
	CompletedJobs int64   `json:"completed_jobs"`
	FailedJobs    int64   `json:"failed_jobs"`
	CancelledJobs int64   `json:"cancelled_jobs"`
	SuccessRate   float64 `json:"success_rate"`
	AvgDurationMs int64   `json:"avg_duration_ms"`
}

type StepPerformanceResult struct {
	StepName      string  `json:"step_name"`
	TotalRuns     int64   `json:"total_runs"`
	AvgDurationMs int64   `json:"avg_duration_ms"`
	P50DurationMs int64   `json:"p50_duration_ms"`
	P95DurationMs int64   `json:"p95_duration_ms"`
	FailureRate   float64 `json:"failure_rate"`
}

type ErrorSummary struct {
	ErrorMessage string `json:"error_message"`
	Count        int64  `json:"count"`
	LastSeen     string `json:"last_seen"`
}
