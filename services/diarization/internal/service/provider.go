package service

import (
	"context"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type DiarizationProvider interface {
	Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error)
}
