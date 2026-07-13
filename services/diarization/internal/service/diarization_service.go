package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/diarization/internal/domain"
	"github.com/unifiedvoice/services/diarization/internal/repository"
)

const processedBucket = "audio-processed"

type DiarizationServiceImpl struct {
	provider     DiarizationProvider
	credResolver *CredentialResolver
	repository   repository.DiarizationRepository
	storage      StorageClient
	logger       *zap.Logger
}

func NewDiarizationService(provider DiarizationProvider, repo repository.DiarizationRepository, storage StorageClient) *DiarizationServiceImpl {
	return &DiarizationServiceImpl{
		provider:   provider,
		repository: repo,
		storage:    storage,
		logger:     observability.Logger().Named("diarization"),
	}
}

func NewDiarizationServiceWithCredentials(provider DiarizationProvider, repo repository.DiarizationRepository, storage StorageClient, credResolver *CredentialResolver) *DiarizationServiceImpl {
	return &DiarizationServiceImpl{
		provider:     provider,
		credResolver: credResolver,
		repository:   repo,
		storage:      storage,
		logger:       observability.Logger().Named("diarization"),
	}
}

func (s *DiarizationServiceImpl) Diarize(ctx context.Context, jobID, tenantID, audioPath string, audioDurationMs int64, expectedSpeakers int) (*domain.DiarizationResult, error) {
	startTime := time.Now()

	var audioData []byte
	if s.storage != nil && audioPath != "" {
		s.logger.Info("downloading audio for diarization",
			zap.String("job_id", jobID),
			zap.String("path", audioPath),
		)
		var err error
		audioData, err = s.storage.Download(ctx, processedBucket, audioPath)
		if err != nil {
			return nil, fmt.Errorf("downloading audio: %w", err)
		}
		s.logger.Info("audio downloaded",
			zap.String("job_id", jobID),
			zap.Int("bytes", len(audioData)),
		)
	}

	activeProvider := s.provider
	if s.credResolver != nil {
		cred, err := s.credResolver.Resolve(ctx, tenantID, "diarization")
		if err == nil {
			p, factoryErr := CreateDiarizationProvider(cred.Provider, cred.APIKey, cred.BaseURL)
			if factoryErr == nil {
				activeProvider = p
				s.logger.Info("using tenant-configured diarization provider",
					zap.String("tenant_id", tenantID),
					zap.String("provider", cred.Provider),
				)
			}
		}
	}

	segments, err := activeProvider.Diarize(ctx, audioData, expectedSpeakers, audioDurationMs)
	if err != nil {
		return nil, err
	}

	processingMs := time.Since(startTime).Milliseconds()

	speakerSet := make(map[string]struct{})
	for _, seg := range segments {
		speakerSet[seg.SpeakerID] = struct{}{}
	}
	speakerCount := len(speakerSet)
	if speakerCount == 0 {
		speakerCount = expectedSpeakers
	}

	result := &domain.DiarizationResult{
		JobID:        jobID,
		TenantID:     tenantID,
		SpeakerCount: speakerCount,
		Segments:     segments,
		ProcessingMs: processingMs,
		CreatedAt:    time.Now(),
	}

	if err := s.repository.Create(ctx, result); err != nil {
		return nil, err
	}

	return result, nil
}
