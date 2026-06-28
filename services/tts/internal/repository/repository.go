package repository

import (
	"context"

	"github.com/unifiedvoice/services/tts/internal/domain"
)

type TTSRepository interface {
	Create(ctx context.Context, req *domain.TTSRequest) error
	GetByID(ctx context.Context, tenantID, id string) (*domain.TTSRequest, error)
	List(ctx context.Context, tenantID, userID string, limit, offset int) ([]domain.TTSRequest, int, error)
	UpdateStatus(ctx context.Context, id string, status domain.TTSStatus, updates map[string]interface{}) error
}

type VoiceRepository interface {
	List(ctx context.Context, provider, language, gender string) ([]domain.Voice, error)
	GetByID(ctx context.Context, id string) (*domain.Voice, error)
}
