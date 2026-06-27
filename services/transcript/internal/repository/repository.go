package repository

import (
	"context"

	"github.com/unifiedvoice/services/transcript/internal/domain"
)

type TranscriptRepository interface {
	Create(ctx context.Context, t *domain.Transcript) error
	GetByID(ctx context.Context, tenantID, id string) (*domain.Transcript, error)
	GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.Transcript, error)
	Update(ctx context.Context, t *domain.Transcript) error
	ListByTenant(ctx context.Context, tenantID string, filter TranscriptFilter) ([]domain.Transcript, int, error)
}

type TranscriptFilter struct {
	Status    *string
	Language  *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}
