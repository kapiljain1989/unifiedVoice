package repository

import (
	"context"

	"github.com/unifiedvoice/services/translation/internal/domain"
)

type TranslationRepository interface {
	Create(ctx context.Context, t *domain.Translation) error
	GetByJobID(ctx context.Context, tenantID, jobID string) ([]domain.Translation, error)
}
