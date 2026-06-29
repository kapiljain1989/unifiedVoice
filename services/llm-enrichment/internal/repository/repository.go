package repository

import (
	"context"

	"github.com/unifiedvoice/services/llm-enrichment/internal/domain"
)

type EnrichmentRepository interface {
	Create(ctx context.Context, result *domain.EnrichmentResult) error
	GetByJobID(ctx context.Context, jobID string) (*domain.EnrichmentResult, error)
}
