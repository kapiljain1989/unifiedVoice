package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/stt-engine/internal/domain"
)

const processedBucket = "audio-processed"

type sttService struct {
	providers map[string]STTProvider
	storage   StorageClient
	logger    *zap.Logger
}

func NewSTTService(providers []STTProvider, storage StorageClient) STTService {
	pm := make(map[string]STTProvider)
	for _, p := range providers {
		pm[p.Name()] = p
	}
	return &sttService{
		providers: pm,
		storage:   storage,
		logger:    observability.Logger().Named("stt"),
	}
}

func (s *sttService) Transcribe(ctx context.Context, jobID, tenantID, audioPath, language, providerName string) (*domain.TranscriptionResult, error) {
	provider, err := s.resolveProvider(providerName)
	if err != nil {
		return nil, err
	}

	s.logger.Info("downloading processed audio",
		zap.String("job_id", jobID),
		zap.String("path", audioPath),
	)

	audioData, err := s.storage.Download(ctx, processedBucket, audioPath)
	if err != nil {
		return nil, fmt.Errorf("downloading audio: %w", err)
	}

	s.logger.Info("starting transcription",
		zap.String("job_id", jobID),
		zap.String("provider", provider.Name()),
		zap.Int("audio_bytes", len(audioData)),
	)

	result, err := provider.Transcribe(ctx, audioData, language)
	if err != nil {
		return nil, fmt.Errorf("transcription failed: %w", err)
	}

	s.logger.Info("transcription complete",
		zap.String("job_id", jobID),
		zap.Int("segments", len(result.Segments)),
		zap.String("language", result.Language),
		zap.Int64("duration_ms", result.AudioDurationMs),
	)

	return result, nil
}

func (s *sttService) resolveProvider(name string) (STTProvider, error) {
	if name == "" || name == "auto" {
		for _, p := range s.providers {
			return p, nil
		}
		return nil, fmt.Errorf("no STT providers configured")
	}

	p, ok := s.providers[name]
	if !ok {
		s.logger.Warn("requested provider not found, using default",
			zap.String("requested", name),
		)
		for _, p := range s.providers {
			return p, nil
		}
		return nil, fmt.Errorf("no STT providers configured")
	}
	return p, nil
}
