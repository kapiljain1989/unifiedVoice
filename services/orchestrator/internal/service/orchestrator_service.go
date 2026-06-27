package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/orchestrator/internal/domain"
	"github.com/unifiedvoice/services/orchestrator/internal/repository"
	ingestionv1 "github.com/unifiedvoice/proto/gen/ingestion/v1"
)

type orchestratorService struct {
	repo       repository.PipelineRepository
	dispatcher StepDispatcher
	logger     *zap.Logger
}

func NewOrchestratorService(repo repository.PipelineRepository, dispatcher StepDispatcher) OrchestratorService {
	return &orchestratorService{
		repo:       repo,
		dispatcher: dispatcher,
		logger:     observability.Logger().Named("orchestrator"),
	}
}

func (s *orchestratorService) HandleJobCreated(ctx context.Context, event *ingestionv1.JobCreatedEvent) error {
	steps := domain.StepsForPipeline(event.PipelineConfig.GetSteps())

	pipeline := &domain.JobPipeline{
		JobID:      event.JobId,
		TenantID:   event.TenantId,
		Status:     domain.PipelinePending,
		Steps:      steps,
		Priority:   event.Priority,
		MaxRetries: 3,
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

func (s *orchestratorService) HandleStepCompleted(ctx context.Context, jobID, tenantID string, step domain.StepName) error {
	pipeline, err := s.repo.GetByID(ctx, tenantID, jobID)
	if err != nil {
		return fmt.Errorf("fetching pipeline: %w", err)
	}

	now := time.Now()
	for i := range pipeline.Steps {
		if pipeline.Steps[i].Step == step {
			pipeline.Steps[i].Status = domain.StepCompleted
			pipeline.Steps[i].CompletedAt = &now
			break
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
	if err := s.repo.Update(ctx, pipeline); err != nil {
		return fmt.Errorf("updating pipeline: %w", err)
	}

	params := map[string]string{
		"job_id":    jobID,
		"tenant_id": tenantID,
	}
	return s.dispatcher.Dispatch(ctx, jobID, tenantID, *next, params)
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

		params := map[string]string{
			"job_id":    jobID,
			"tenant_id": tenantID,
		}
		return s.dispatcher.Dispatch(ctx, jobID, tenantID, step, params)
	}

	now := time.Now()
	pipeline.Status = domain.PipelineFailed
	pipeline.CompletedAt = &now

	s.logger.Error("pipeline failed after max retries",
		zap.String("job_id", jobID),
		zap.String("step", string(step)),
		zap.String("error", errMsg),
	)

	return s.repo.Update(ctx, pipeline)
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
		return fmt.Errorf("cannot cancel pipeline in %s state", pipeline.Status)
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

	return s.repo.Update(ctx, pipeline)
}

func (s *orchestratorService) completePipeline(ctx context.Context, pipeline *domain.JobPipeline) error {
	now := time.Now()
	pipeline.Status = domain.PipelineCompleted
	pipeline.CompletedAt = &now
	pipeline.CurrentStep = ""

	s.logger.Info("pipeline completed", zap.String("job_id", pipeline.JobID))
	return s.repo.Update(ctx, pipeline)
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

	if err := s.repo.Update(ctx, pipeline); err != nil {
		return fmt.Errorf("updating pipeline: %w", err)
	}

	params := map[string]string{
		"job_id":    event.JobId,
		"tenant_id": event.TenantId,
		"file_path": event.FilePath,
		"language":  event.Language,
		"provider":  event.Provider,
	}

	return s.dispatcher.Dispatch(ctx, event.JobId, event.TenantId, step, params)
}
