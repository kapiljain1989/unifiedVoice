package service

import (
	"context"
	"time"

	"github.com/unifiedvoice/services/diarization/internal/domain"
	"github.com/unifiedvoice/services/diarization/internal/repository"
)

type DiarizationServiceImpl struct {
	provider   DiarizationProvider
	repository repository.DiarizationRepository
}

func NewDiarizationService(provider DiarizationProvider, repo repository.DiarizationRepository) *DiarizationServiceImpl {
	return &DiarizationServiceImpl{
		provider:   provider,
		repository: repo,
	}
}

func (s *DiarizationServiceImpl) Diarize(ctx context.Context, jobID, tenantID string, audioDurationMs int64, expectedSpeakers int) (*domain.DiarizationResult, error) {
	startTime := time.Now()

	segments, err := s.provider.Diarize(ctx, nil, expectedSpeakers, audioDurationMs)
	if err != nil {
		return nil, err
	}

	processingMs := time.Since(startTime).Milliseconds()

	result := &domain.DiarizationResult{
		JobID:        jobID,
		TenantID:     tenantID,
		SpeakerCount: expectedSpeakers,
		Segments:     segments,
		ProcessingMs: processingMs,
		CreatedAt:    time.Now(),
	}

	if err := s.repository.Create(ctx, result); err != nil {
		return nil, err
	}

	return result, nil
}
