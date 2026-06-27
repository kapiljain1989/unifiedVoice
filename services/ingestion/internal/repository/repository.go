package repository

import (
	"context"

	"github.com/unifiedvoice/services/ingestion/internal/domain"
)

type JobRepository interface {
	Create(ctx context.Context, job *domain.Job) error
	GetByID(ctx context.Context, tenantID, jobID string) (*domain.Job, error)
	UpdateStatus(ctx context.Context, jobID string, status domain.JobStatus, errMsg string) error
	UpdateJobCompletion(ctx context.Context, jobID string, status domain.JobStatus, errMsg, transcriptID string) error
	ListByTenant(ctx context.Context, tenantID string, filter JobFilter) ([]domain.Job, int, error)
}

type JobFilter struct {
	Status    *domain.JobStatus
	Priority  *domain.Priority
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}
