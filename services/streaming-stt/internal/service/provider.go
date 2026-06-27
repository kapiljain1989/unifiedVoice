package service

import (
	"context"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type StreamingSTTProvider interface {
	ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error)
	Reset()
}
