package service

import (
	"context"
	"fmt"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type StubProvider struct{}

func NewStubProvider() *StubProvider {
	return &StubProvider{}
}

func (p *StubProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	if expectedSpeakers <= 0 {
		expectedSpeakers = 2
	}

	if audioDurationMs <= 0 {
		return []domain.SpeakerSegment{}, nil
	}

	const segmentDurationMs int64 = 10000
	const gapMs int64 = 500
	const confidence float64 = 0.85

	var segments []domain.SpeakerSegment
	currentMs := int64(0)
	speakerIndex := 0

	for currentMs < audioDurationMs {
		speakerID := fmt.Sprintf("Speaker_%d", speakerIndex%expectedSpeakers+1)
		endMs := currentMs + segmentDurationMs

		if endMs > audioDurationMs {
			endMs = audioDurationMs
		}

		segment := domain.SpeakerSegment{
			SpeakerID:  speakerID,
			StartMs:    currentMs,
			EndMs:      endMs,
			Confidence: confidence,
		}

		segments = append(segments, segment)

		currentMs = endMs + gapMs
		speakerIndex++
	}

	return segments, nil
}
