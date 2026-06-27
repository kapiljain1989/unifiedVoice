package service

import (
	"context"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type StreamingSTTService interface {
	StartSession(ctx context.Context, tenantID, userID, language string) (*domain.StreamSession, error)
	ProcessAudioChunk(ctx context.Context, sessionID string, audioData []byte) (*domain.PartialResult, *domain.FinalResult, error)
	EndSession(ctx context.Context, sessionID string) (*domain.SessionEnd, error)
}
