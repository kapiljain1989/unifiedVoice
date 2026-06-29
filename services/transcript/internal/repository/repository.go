package repository

import (
	"context"
	"time"

	"github.com/unifiedvoice/services/transcript/internal/domain"
)

type TranscriptRepository interface {
	Create(ctx context.Context, t *domain.Transcript) error
	GetByID(ctx context.Context, tenantID, id string) (*domain.Transcript, error)
	GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.Transcript, error)
	GetTextByJobID(ctx context.Context, jobID string) (string, error)
	Update(ctx context.Context, t *domain.Transcript) error
	ListByTenant(ctx context.Context, tenantID string, filter TranscriptFilter) ([]domain.Transcript, int, error)
	Search(ctx context.Context, tenantID string, filter SearchFilter) ([]domain.SearchResult, int, error)
}

type TranscriptFilter struct {
	Status    *string
	Language  *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

type SearchFilter struct {
	Query    string
	Language *string
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
}
