package service

import (
	"context"

	"github.com/unifiedvoice/services/transcript/internal/domain"
)

type TranscriptService interface {
	Create(ctx context.Context, t *domain.Transcript) error
	GetByID(ctx context.Context, tenantID, id string) (*domain.Transcript, error)
	GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.Transcript, error)
	Update(ctx context.Context, tenantID, id string, req UpdateRequest) (*domain.Transcript, error)
	List(ctx context.Context, tenantID string, filter ListFilter) ([]domain.Transcript, int, error)
	Export(ctx context.Context, tenantID, id, format string) ([]byte, string, error)
}

type UpdateRequest struct {
	FullText *string          `json:"full_text"`
	Segments []domain.Segment `json:"segments,omitempty"`
	Status   *string          `json:"status"`
}

type ListFilter struct {
	Status    *string
	Language  *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}
