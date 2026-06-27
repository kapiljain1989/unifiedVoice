package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"github.com/unifiedvoice/pkg/observability"
)

type langDetectService struct {
	provider      LangDetectProvider
	storageClient StorageClient
	logger        *zap.Logger
}

func NewLangDetectService(provider LangDetectProvider, storageClient StorageClient) LangDetectService {
	logger := observability.Logger().Named("langdetect_service")
	return &langDetectService{
		provider:      provider,
		storageClient: storageClient,
		logger:        logger,
	}
}

func (s *langDetectService) DetectLanguage(ctx context.Context, jobID, tenantID, bucket, audioPath string) (*LangDetectResult, error) {
	s.logger.Info("detecting language",
		zap.String("job_id", jobID),
		zap.String("tenant_id", tenantID),
		zap.String("bucket", bucket),
		zap.String("audio_path", audioPath),
	)

	audioData, err := s.storageClient.Download(ctx, bucket, audioPath)
	if err != nil {
		return nil, fmt.Errorf("downloading audio from storage: %w", err)
	}

	if len(audioData) == 0 {
		return nil, fmt.Errorf("audio data is empty")
	}

	s.logger.Debug("downloaded audio",
		zap.String("job_id", jobID),
		zap.Int("size_bytes", len(audioData)),
	)

	// Detect language using provider
	result, err := s.provider.Detect(ctx, audioData)
	if err != nil {
		return nil, fmt.Errorf("language detection failed: %w", err)
	}

	s.logger.Info("language detected",
		zap.String("job_id", jobID),
		zap.String("primary_language", result.PrimaryLanguage),
		zap.Float64("confidence", result.Confidence),
	)

	return result, nil
}
