package service

import (
	"context"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type DiarizationService interface {
	Diarize(ctx context.Context, jobID, tenantID, audioPath string, audioDurationMs int64, expectedSpeakers int) (*domain.DiarizationResult, error)
}
