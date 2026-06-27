package service

import (
	"context"

	"github.com/unifiedvoice/services/translation/internal/domain"
)

type TranslationService interface {
	Translate(ctx context.Context, req *domain.TranslateRequest) ([]domain.TranslateOutput, error)
}
