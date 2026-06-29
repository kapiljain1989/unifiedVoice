package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
	"github.com/unifiedvoice/services/analytics/internal/domain"
	"github.com/unifiedvoice/services/analytics/internal/repository"
)

type analyticsService struct {
	eventRepo    repository.EventRepository
	pipelineRepo repository.PipelineStatsRepository
	stepRepo     repository.StepStatsRepository
	logger       *zap.Logger
}

func NewAnalyticsService(
	eventRepo repository.EventRepository,
	pipelineRepo repository.PipelineStatsRepository,
	stepRepo repository.StepStatsRepository,
	logger *zap.Logger,
) AnalyticsService {
	return &analyticsService{
		eventRepo:    eventRepo,
		pipelineRepo: pipelineRepo,
		stepRepo:     stepRepo,
		logger:       logger,
	}
}

func (s *analyticsService) RecordPipelineEvent(ctx context.Context, event *orchestratorv1.JobLifecycleEvent) error {
	var steps []domain.StepDetail
	for _, sr := range event.Steps {
		steps = append(steps, domain.StepDetail{
			Step:         sr.Step,
			Status:       sr.Status,
			DurationMs:   sr.DurationMs,
			Provider:     sr.Provider,
			ErrorMessage: sr.ErrorMessage,
		})
	}

	stepsJSON, err := json.Marshal(steps)
	if err != nil {
		return err
	}

	now := time.Now()
	day := now.Format("2006-01-02")

	pipelineType := event.PipelineType
	if pipelineType == "" {
		pipelineType = "standard"
	}

	pe := &domain.PipelineEvent{
		EventID:       "evt_" + uuid.New().String()[:21],
		JobID:         event.JobId,
		TenantID:      event.TenantId,
		Status:        event.Status,
		PipelineType:  pipelineType,
		TotalDuration: event.TotalDurationMs,
		StepCount:     len(event.Steps),
		ErrorMessage:  event.ErrorMessage,
		StepsJSON:     stepsJSON,
		CreatedAt:     now,
	}

	if err := s.eventRepo.InsertEvent(ctx, pe); err != nil {
		return err
	}

	if err := s.pipelineRepo.UpsertDailyStats(ctx, event.TenantId, pipelineType, event.Status, day, event.TotalDurationMs); err != nil {
		s.logger.Error("failed to upsert daily pipeline stats", zap.Error(err))
	}

	for _, sr := range event.Steps {
		if err := s.stepRepo.UpsertStepStats(ctx, event.TenantId, sr.Step, sr.Status, day, sr.DurationMs); err != nil {
			s.logger.Error("failed to upsert step stats",
				zap.String("step", sr.Step),
				zap.Error(err),
			)
		}
	}

	return nil
}

func (s *analyticsService) RecordTTSEvent(ctx context.Context, tenantID, requestID, provider string, characters int, durationMs int64) error {
	now := time.Now()
	day := now.Format("2006-01-02")

	steps := []domain.StepDetail{{
		Step:       "tts_synthesis",
		Status:     "completed",
		DurationMs: durationMs,
		Provider:   provider,
	}}

	stepsJSON, err := json.Marshal(steps)
	if err != nil {
		return err
	}

	pe := &domain.PipelineEvent{
		EventID:       "evt_" + uuid.New().String()[:21],
		JobID:         requestID,
		TenantID:      tenantID,
		Status:        "completed",
		PipelineType:  "tts",
		TotalDuration: durationMs,
		StepCount:     1,
		StepsJSON:     stepsJSON,
		CreatedAt:     now,
	}

	if err := s.eventRepo.InsertEvent(ctx, pe); err != nil {
		return err
	}

	if err := s.pipelineRepo.UpsertDailyStats(ctx, tenantID, "tts", "completed", day, durationMs); err != nil {
		s.logger.Error("failed to upsert daily TTS stats", zap.Error(err))
	}

	if err := s.stepRepo.UpsertStepStats(ctx, tenantID, "tts_synthesis", "completed", day, durationMs); err != nil {
		s.logger.Error("failed to upsert TTS step stats", zap.Error(err))
	}

	return nil
}

func (s *analyticsService) GetOverview(ctx context.Context, tenantID, from, to string) (*OverviewResponse, error) {
	from, to = defaultDateRange(from, to)

	result, err := s.pipelineRepo.GetOverview(ctx, tenantID, from, to)
	if err != nil {
		return nil, err
	}

	return &OverviewResponse{
		TotalJobs:     result.TotalJobs,
		CompletedJobs: result.CompletedJobs,
		FailedJobs:    result.FailedJobs,
		CancelledJobs: result.CancelledJobs,
		SuccessRate:   result.SuccessRate,
		AvgDurationMs: result.AvgDurationMs,
	}, nil
}

func (s *analyticsService) GetDailyPipelineStats(ctx context.Context, tenantID, from, to string) ([]DailyStatsResponse, error) {
	from, to = defaultDateRange(from, to)

	stats, err := s.pipelineRepo.GetDailyStats(ctx, tenantID, from, to)
	if err != nil {
		return nil, err
	}

	var results []DailyStatsResponse
	for _, ds := range stats {
		avgDur := int64(0)
		if ds.CompletedJobs > 0 {
			avgDur = ds.TotalDuration / ds.CompletedJobs
		}
		results = append(results, DailyStatsResponse{
			Day:           ds.Day.Format("2006-01-02"),
			PipelineType:  ds.PipelineType,
			TotalJobs:     ds.TotalJobs,
			CompletedJobs: ds.CompletedJobs,
			FailedJobs:    ds.FailedJobs,
			CancelledJobs: ds.CancelledJobs,
			AvgDurationMs: avgDur,
		})
	}
	return results, nil
}

func (s *analyticsService) GetStepPerformance(ctx context.Context, tenantID, from, to string) ([]StepPerformanceResponse, error) {
	from, to = defaultDateRange(from, to)

	perf, err := s.stepRepo.GetStepPerformance(ctx, tenantID, from, to)
	if err != nil {
		return nil, err
	}

	var results []StepPerformanceResponse
	for _, p := range perf {
		results = append(results, StepPerformanceResponse{
			StepName:      p.StepName,
			TotalRuns:     p.TotalRuns,
			AvgDurationMs: p.AvgDurationMs,
			P50DurationMs: p.P50DurationMs,
			P95DurationMs: p.P95DurationMs,
			FailureRate:   p.FailureRate,
		})
	}
	return results, nil
}

func (s *analyticsService) GetTopErrors(ctx context.Context, tenantID, from, to string, limit int) ([]repository.ErrorSummary, error) {
	from, to = defaultDateRange(from, to)
	if limit <= 0 {
		limit = 10
	}
	return s.eventRepo.GetTopErrors(ctx, tenantID, from, to, limit)
}

func defaultDateRange(from, to string) (string, string) {
	now := time.Now()
	if from == "" {
		from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	}
	if to == "" {
		to = now.Format("2006-01-02")
	}
	return from, to
}
