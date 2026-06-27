package repository

import (
	"context"
	"time"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
)

type PipelineRepository interface {
	Create(ctx context.Context, pipeline *domain.JobPipeline) error
	GetByID(ctx context.Context, tenantID, jobID string) (*domain.JobPipeline, error)
	Update(ctx context.Context, pipeline *domain.JobPipeline) error
	ListByTenant(ctx context.Context, tenantID string, filter PipelineFilter) ([]domain.JobPipeline, int, error)
	FindStalePipelines(ctx context.Context, updatedBefore time.Time) ([]domain.JobPipeline, error)
}

type PipelineFilter struct {
	Status    *string
	Priority  *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}
