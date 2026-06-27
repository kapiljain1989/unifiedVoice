package repository

import (
	"context"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type SessionRepository interface {
	Create(ctx context.Context, s *domain.StreamSession) error
	Update(ctx context.Context, s *domain.StreamSession) error
}
