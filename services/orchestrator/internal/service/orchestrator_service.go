package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.uber.org/zap"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/orchestrator/internal/agent"
	"github.com/unifiedvoice/services/orchestrator/internal/domain"
	"github.com/unifiedvoice/services/orchestrator/internal/repository"
	ingestionv1 "github.com/unifiedvoice/proto/gen/ingestion/v1"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

type orchestratorService struct {
	repo       repository.PipelineRepository
	dispatcher StepDispatcher
	lifecycle  LifecyclePublisher
	agents     *agent.AgentManager
	logger     *zap.Logger
}

func NewOrchestratorService(repo repository.PipelineRepository, dispatcher StepDispatcher, lifecycle LifecyclePublisher, agents *agent.AgentManager) OrchestratorService {
	return &orchestratorService{
		repo:       repo,
		dispatcher: dispatcher,
		lifecycle:  lifecycle,
		agents:     agents,
		logger:     observability.Logger().Named("orchestrator"),
	}
}

func (s *orchestratorService) HandleJobCreated(ctx context.Context, event *ingestionv1.JobCreatedEvent) error {
	steps := domain.StepsForPipeline(event.PipelineConfig.GetSteps())

	now := time.Now()
	if len(steps) > 0 && steps[0].Step == domain.StepIngestion {
		ingestionStart := now
		if event.CreatedAt != nil {
			ingestionStart = event.CreatedAt.AsTime()
		}
		steps[0].StartedAt = &ingestionStart
		steps[0].CompletedAt = &now
		steps[0].DurationMs = now.Sub(ingestionStart).Milliseconds()
	}

	pipeline := &domain.JobPipeline{
		JobID:      event.JobId,
		TenantID:   event.TenantId,
		Status:     domain.PipelinePending,
		Steps:      steps,
		Priority:   event.Priority,
		MaxRetries: 3,
		DispatchParams: map[string]string{
			"job_id":         event.JobId,
			"tenant_id":     event.TenantId,
			"file_path":     event.FilePath,
			"language":      event.Language,
			"provider":      event.Provider,
			"pipeline_type": event.PipelineType,
		},
	}

	if err := s.repo.Create(ctx, pipeline); err != nil {
		return fmt.Errorf("creating pipeline: %w", err)
	}

	s.logger.Info("pipeline created",
		zap.String("job_id", event.JobId),
		zap.Int("step_count", len(steps)),
	)

	next := pipeline.NextPendingStep()
	if next == nil {
		return s.completePipeline(ctx, pipeline)
	}

	return s.dispatchStep(ctx, pipeline, *next, event)
}

func (s *orchestratorService) HandleStepCompleted(ctx context.Context, jobID, tenantID string, step domain.StepName, extraParams ...map[string]string) error {
	pipeline, err := s.repo.GetByID(ctx, tenantID, jobID)
	if err != nil {
		return fmt.Errorf("fetching pipeline: %w", err)
	}

	now := time.Now()
	for i := range pipeline.Steps {
		if pipeline.Steps[i].Step == step {
			pipeline.Steps[i].Status = domain.StepCompleted
			pipeline.Steps[i].CompletedAt = &now
			if pipeline.Steps[i].StartedAt != nil {
				pipeline.Steps[i].DurationMs = now.Sub(*pipeline.Steps[i].StartedAt).Milliseconds()
			}
			break
		}
	}

	for _, ep := range extraParams {
		for k, v := range ep {
			pipeline.DispatchParams[k] = v
		}
	}

	if s.agents != nil {
		qd := s.agents.CheckQuality(ctx, jobID, tenantID, step, pipeline.DispatchParams)
		if qd.Action == agent.ActionRetry && pipeline.RetryCount < pipeline.MaxRetries {
			pipeline.RetryCount++
			for i := range pipeline.Steps {
				if pipeline.Steps[i].Step == step {
					pipeline.Steps[i].Status = domain.StepPending
					pipeline.Steps[i].CompletedAt = nil
					break
				}
			}
			if qd.Provider != "" {
				pipeline.DispatchParams["provider"] = qd.Provider
			}
			if err := s.repo.Update(ctx, pipeline); err != nil {
				return fmt.Errorf("updating pipeline for quality retry: %w", err)
			}
			s.logger.Info("quality agent triggered retry",
				zap.String("job_id", jobID),
				zap.String("step", string(step)),
				zap.String("reason", qd.Reason),
			)
			return s.dispatcher.Dispatch(ctx, jobID, tenantID, step, pipeline.DispatchParams)
		}
	}

	if pipeline.Status == domain.PipelineCancelled {
		s.logger.Info("pipeline cancelled, skipping next step dispatch",
			zap.String("job_id", jobID),
			zap.String("completed_step", string(step)),
		)
		return s.repo.Update(ctx, pipeline)
	}

	next := pipeline.NextPendingStep()
	if next == nil {
		return s.completePipeline(ctx, pipeline)
	}

	pipeline.CurrentStep = *next
	pipeline.Status = domain.PipelineProcessing

	for i := range pipeline.Steps {
		if pipeline.Steps[i].Step == *next {
			pipeline.Steps[i].Status = domain.StepDispatched
			now := time.Now()
			pipeline.Steps[i].StartedAt = &now
			break
		}
	}

	if s.agents != nil {
		rd := s.agents.RouteStep(ctx, jobID, tenantID, *next, pipeline.DispatchParams)
		if rd.Provider != "" {
			pipeline.DispatchParams["provider"] = rd.Provider
		}
	}

	if err := s.repo.Update(ctx, pipeline); err != nil {
		return fmt.Errorf("updating pipeline: %w", err)
	}

	return s.dispatcher.Dispatch(ctx, jobID, tenantID, *next, pipeline.DispatchParams)
}

func (s *orchestratorService) HandleStepFailed(ctx context.Context, jobID, tenantID string, step domain.StepName, errMsg string) error {
	pipeline, err := s.repo.GetByID(ctx, tenantID, jobID)
	if err != nil {
		return fmt.Errorf("fetching pipeline: %w", err)
	}

	for i := range pipeline.Steps {
		if pipeline.Steps[i].Step == step {
			pipeline.Steps[i].Status = domain.StepFailed
			pipeline.Steps[i].ErrorMessage = errMsg
			now := time.Now()
			pipeline.Steps[i].CompletedAt = &now
			break
		}
	}

	if pipeline.Status == domain.PipelineCancelled {
		s.logger.Info("pipeline cancelled, skipping retry",
			zap.String("job_id", jobID),
			zap.String("failed_step", string(step)),
		)
		return s.repo.Update(ctx, pipeline)
	}

	if pipeline.RetryCount < pipeline.MaxRetries {
		pipeline.RetryCount++

		if s.agents != nil {
			rd := s.agents.HandleFailure(ctx, jobID, tenantID, step, pipeline.DispatchParams["provider"], pipeline.DispatchParams)
			if rd.Action == agent.ActionRetry && rd.Provider != "" {
				pipeline.DispatchParams["provider"] = rd.Provider
				s.logger.Warn("recovery agent suggested alternate provider",
					zap.String("job_id", jobID),
					zap.String("step", string(step)),
					zap.String("provider", rd.Provider),
					zap.String("reason", rd.Reason),
				)
			}
		}

		s.logger.Warn("step failed, retrying",
			zap.String("job_id", jobID),
			zap.String("step", string(step)),
			zap.Int("attempt", pipeline.RetryCount),
		)

		for i := range pipeline.Steps {
			if pipeline.Steps[i].Step == step {
				pipeline.Steps[i].Status = domain.StepPending
				pipeline.Steps[i].ErrorMessage = ""
				pipeline.Steps[i].CompletedAt = nil
				break
			}
		}

		if err := s.repo.Update(ctx, pipeline); err != nil {
			return fmt.Errorf("updating pipeline for retry: %w", err)
		}

		return s.dispatcher.Dispatch(ctx, jobID, tenantID, step, pipeline.DispatchParams)
	}

	now := time.Now()
	pipeline.Status = domain.PipelineFailed
	pipeline.CompletedAt = &now

	s.logger.Error("pipeline failed after max retries",
		zap.String("job_id", jobID),
		zap.String("step", string(step)),
		zap.String("error", errMsg),
	)

	if err := s.repo.Update(ctx, pipeline); err != nil {
		return err
	}

	durationMs := now.Sub(pipeline.CreatedAt).Milliseconds()
	s.publishLifecycle(ctx, pipeline, "failed", errMsg, durationMs)
	return nil
}

func (s *orchestratorService) HandleStepTimeout(ctx context.Context, jobID, tenantID string, step domain.StepName) error {
	cfg, ok := domain.StepConfig[step]
	if !ok || cfg.Required {
		return s.HandleStepFailed(ctx, jobID, tenantID, step, "step timed out")
	}

	pipeline, err := s.repo.GetByID(ctx, tenantID, jobID)
	if err != nil {
		return fmt.Errorf("fetching pipeline: %w", err)
	}

	now := time.Now()
	for i := range pipeline.Steps {
		if pipeline.Steps[i].Step == step {
			pipeline.Steps[i].Status = domain.StepSkipped
			pipeline.Steps[i].ErrorMessage = "step timed out (optional, skipped)"
			pipeline.Steps[i].CompletedAt = &now
			break
		}
	}

	s.logger.Warn("optional step timed out, skipping",
		zap.String("job_id", jobID),
		zap.String("step", string(step)),
	)

	next := pipeline.NextPendingStep()
	if next == nil {
		return s.completePipeline(ctx, pipeline)
	}

	pipeline.CurrentStep = *next
	for i := range pipeline.Steps {
		if pipeline.Steps[i].Step == *next {
			pipeline.Steps[i].Status = domain.StepDispatched
			pipeline.Steps[i].StartedAt = &now
			break
		}
	}

	if err := s.repo.Update(ctx, pipeline); err != nil {
		return fmt.Errorf("updating pipeline: %w", err)
	}

	return s.dispatcher.Dispatch(ctx, jobID, tenantID, *next, pipeline.DispatchParams)
}

func (s *orchestratorService) GetPipeline(ctx context.Context, tenantID, jobID string) (*domain.JobPipeline, error) {
	return s.repo.GetByID(ctx, tenantID, jobID)
}

func (s *orchestratorService) ListPipelines(ctx context.Context, tenantID string, filter ListFilter) ([]domain.JobPipeline, int, error) {
	repoFilter := repository.PipelineFilter{
		Status:    filter.Status,
		Page:      filter.Page,
		PageSize:  filter.PageSize,
		SortBy:    filter.SortBy,
		SortOrder: filter.SortOrder,
	}
	return s.repo.ListByTenant(ctx, tenantID, repoFilter)
}

func (s *orchestratorService) CancelPipeline(ctx context.Context, tenantID, jobID string) error {
	pipeline, err := s.repo.GetByID(ctx, tenantID, jobID)
	if err != nil {
		return fmt.Errorf("fetching pipeline: %w", err)
	}

	if pipeline.Status == domain.PipelineCompleted || pipeline.Status == domain.PipelineFailed {
		return apperrors.InvalidInput(fmt.Sprintf("cannot cancel pipeline in %s state", pipeline.Status))
	}

	now := time.Now()
	pipeline.Status = domain.PipelineCancelled
	pipeline.CompletedAt = &now

	for i := range pipeline.Steps {
		switch pipeline.Steps[i].Status {
		case domain.StepPending, domain.StepDispatched, domain.StepInProgress:
			pipeline.Steps[i].Status = domain.StepSkipped
		}
	}

	if err := s.repo.Update(ctx, pipeline); err != nil {
		return err
	}

	durationMs := now.Sub(pipeline.CreatedAt).Milliseconds()
	s.publishLifecycle(ctx, pipeline, "cancelled", "", durationMs)
	return nil
}

func (s *orchestratorService) completePipeline(ctx context.Context, pipeline *domain.JobPipeline) error {
	now := time.Now()
	pipeline.Status = domain.PipelineCompleted
	pipeline.CompletedAt = &now
	pipeline.CurrentStep = ""

	s.logger.Info("pipeline completed", zap.String("job_id", pipeline.JobID))

	if err := s.repo.Update(ctx, pipeline); err != nil {
		return err
	}

	durationMs := now.Sub(pipeline.CreatedAt).Milliseconds()
	s.publishLifecycle(ctx, pipeline, "completed", "", durationMs)
	return nil
}

func (s *orchestratorService) dispatchStep(ctx context.Context, pipeline *domain.JobPipeline, step domain.StepName, event *ingestionv1.JobCreatedEvent) error {
	pipeline.CurrentStep = step
	pipeline.Status = domain.PipelineProcessing

	for i := range pipeline.Steps {
		if pipeline.Steps[i].Step == step {
			pipeline.Steps[i].Status = domain.StepDispatched
			now := time.Now()
			pipeline.Steps[i].StartedAt = &now
			break
		}
	}

	params := map[string]string{
		"job_id":    event.JobId,
		"tenant_id": event.TenantId,
		"file_path": event.FilePath,
		"language":  event.Language,
		"provider":  event.Provider,
	}

	if s.agents != nil {
		rd := s.agents.RouteStep(ctx, event.JobId, event.TenantId, step, params)
		if rd.Provider != "" {
			params["provider"] = rd.Provider
		}
	}

	if err := s.repo.Update(ctx, pipeline); err != nil {
		return fmt.Errorf("updating pipeline: %w", err)
	}

	return s.dispatcher.Dispatch(ctx, event.JobId, event.TenantId, step, params)
}

func (s *orchestratorService) publishLifecycle(ctx context.Context, pipeline *domain.JobPipeline, status, errMsg string, durationMs int64) {
	var stepResults []*orchestratorv1.StepResult
	for _, ps := range pipeline.Steps {
		stepResults = append(stepResults, &orchestratorv1.StepResult{
			Step:         string(ps.Step),
			Status:       string(ps.Status),
			DurationMs:   ps.DurationMs,
			Provider:     ps.Provider,
			ErrorMessage: ps.ErrorMessage,
		})
	}

	var audioDurationMs int64
	if v, ok := pipeline.DispatchParams["audio_duration_ms"]; ok {
		audioDurationMs, _ = strconv.ParseInt(v, 10, 64)
	}

	event := &orchestratorv1.JobLifecycleEvent{
		JobId:           pipeline.JobID,
		TenantId:        pipeline.TenantID,
		Status:          status,
		CurrentStep:     string(pipeline.CurrentStep),
		ProgressPercent: int32(pipeline.ProgressPercent()),
		ErrorMessage:    errMsg,
		TotalDurationMs: durationMs,
		Timestamp:       timestamppb.Now(),
		PipelineType:    pipeline.DispatchParams["pipeline_type"],
		Steps:           stepResults,
		AudioDurationMs: audioDurationMs,
	}

	if err := s.lifecycle.PublishLifecycleEvent(ctx, event); err != nil {
		s.logger.Error("failed to publish lifecycle event",
			zap.String("job_id", pipeline.JobID),
			zap.String("status", status),
			zap.Error(err),
		)
	}
}
