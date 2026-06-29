package service

import (
	"context"

	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
	"github.com/unifiedvoice/services/analytics/internal/repository"
)

type AnalyticsService interface {
	RecordPipelineEvent(ctx context.Context, event *orchestratorv1.JobLifecycleEvent) error
	RecordTTSEvent(ctx context.Context, tenantID, requestID, provider string, characters int, durationMs int64) error
	GetOverview(ctx context.Context, tenantID, from, to string) (*OverviewResponse, error)
	GetDailyPipelineStats(ctx context.Context, tenantID, from, to string) ([]DailyStatsResponse, error)
	GetStepPerformance(ctx context.Context, tenantID, from, to string) ([]StepPerformanceResponse, error)
	GetTopErrors(ctx context.Context, tenantID, from, to string, limit int) ([]repository.ErrorSummary, error)
}

type OverviewResponse struct {
	TotalJobs     int64   `json:"total_jobs"`
	CompletedJobs int64   `json:"completed_jobs"`
	FailedJobs    int64   `json:"failed_jobs"`
	CancelledJobs int64   `json:"cancelled_jobs"`
	SuccessRate   float64 `json:"success_rate"`
	AvgDurationMs int64   `json:"avg_duration_ms"`
}

type DailyStatsResponse struct {
	Day           string `json:"day"`
	PipelineType  string `json:"pipeline_type"`
	TotalJobs     int64  `json:"total_jobs"`
	CompletedJobs int64  `json:"completed_jobs"`
	FailedJobs    int64  `json:"failed_jobs"`
	CancelledJobs int64  `json:"cancelled_jobs"`
	AvgDurationMs int64  `json:"avg_duration_ms"`
}

type StepPerformanceResponse struct {
	StepName      string  `json:"step_name"`
	TotalRuns     int64   `json:"total_runs"`
	AvgDurationMs int64   `json:"avg_duration_ms"`
	P50DurationMs int64   `json:"p50_duration_ms"`
	P95DurationMs int64   `json:"p95_duration_ms"`
	FailureRate   float64 `json:"failure_rate"`
}
