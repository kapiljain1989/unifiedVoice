package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/orchestrator/internal/domain"
	"github.com/unifiedvoice/services/orchestrator/internal/repository"
)

type StepReaper struct {
	repo     repository.PipelineRepository
	svc      OrchestratorService
	interval time.Duration
	logger   *zap.Logger
}

func NewStepReaper(repo repository.PipelineRepository, svc OrchestratorService, interval time.Duration) *StepReaper {
	return &StepReaper{
		repo:     repo,
		svc:      svc,
		interval: interval,
		logger:   observability.Logger().Named("step_reaper"),
	}
}

func (r *StepReaper) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	r.logger.Info("step reaper started", zap.Duration("interval", r.interval))

	for {
		select {
		case <-ctx.Done():
			r.logger.Info("step reaper stopped")
			return
		case <-ticker.C:
			r.reap(ctx)
		}
	}
}

func (r *StepReaper) reap(ctx context.Context) {
	pipelines, err := r.repo.FindStalePipelines(ctx, time.Now().Add(-30*time.Second))
	if err != nil {
		r.logger.Error("failed to find stale pipelines", zap.Error(err))
		return
	}

	for _, pipeline := range pipelines {
		for _, step := range pipeline.Steps {
			if step.Status != domain.StepDispatched && step.Status != domain.StepInProgress {
				continue
			}
			if step.StartedAt == nil {
				continue
			}

			cfg, ok := domain.StepConfig[step.Step]
			if !ok {
				continue
			}

			if time.Since(*step.StartedAt) <= cfg.Timeout {
				continue
			}

			r.logger.Warn("step timed out",
				zap.String("job_id", pipeline.JobID),
				zap.String("step", string(step.Step)),
				zap.Duration("elapsed", time.Since(*step.StartedAt)),
				zap.Duration("timeout", cfg.Timeout),
			)

			if err := r.svc.HandleStepTimeout(ctx, pipeline.JobID, pipeline.TenantID, step.Step); err != nil {
				r.logger.Error("failed to handle step timeout",
					zap.String("job_id", pipeline.JobID),
					zap.String("step", string(step.Step)),
					zap.Error(err),
				)
			}
		}
	}
}
