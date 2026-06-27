package repository

import (
	"context"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type DiarizationRepository interface {
	Create(ctx context.Context, result *domain.DiarizationResult) error
	GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.DiarizationResult, error)
}
