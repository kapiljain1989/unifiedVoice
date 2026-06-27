package service

import (
	"context"

	"github.com/unifiedvoice/services/stt-engine/internal/domain"
)

type STTService interface {
	Transcribe(ctx context.Context, jobID, tenantID, audioPath, language, provider string) (*domain.TranscriptionResult, error)
}

type STTProvider interface {
	Name() string
	Transcribe(ctx context.Context, audioData []byte, language string) (*domain.TranscriptionResult, error)
}

type StorageClient interface {
	Download(ctx context.Context, bucket, objectPath string) ([]byte, error)
}
