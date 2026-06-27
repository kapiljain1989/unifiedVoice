package service

import (
	"context"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
	ingestionv1 "github.com/unifiedvoice/proto/gen/ingestion/v1"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

type OrchestratorService interface {
	HandleJobCreated(ctx context.Context, event *ingestionv1.JobCreatedEvent) error
	HandleStepCompleted(ctx context.Context, jobID, tenantID string, step domain.StepName, extraParams ...map[string]string) error
	HandleStepFailed(ctx context.Context, jobID, tenantID string, step domain.StepName, errMsg string) error
	HandleStepTimeout(ctx context.Context, jobID, tenantID string, step domain.StepName) error
	GetPipeline(ctx context.Context, tenantID, jobID string) (*domain.JobPipeline, error)
	ListPipelines(ctx context.Context, tenantID string, filter ListFilter) ([]domain.JobPipeline, int, error)
	CancelPipeline(ctx context.Context, tenantID, jobID string) error
}

type StepDispatcher interface {
	Dispatch(ctx context.Context, jobID, tenantID string, step domain.StepName, params map[string]string) error
}

type LifecyclePublisher interface {
	PublishLifecycleEvent(ctx context.Context, event *orchestratorv1.JobLifecycleEvent) error
}

type ListFilter struct {
	Status    *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}
