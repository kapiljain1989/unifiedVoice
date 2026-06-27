package service

import (
	"context"
	"fmt"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type StubProvider struct {
	chunkCount   int
	segmentCount int
}

func NewStubProvider() *StubProvider {
	return &StubProvider{
		chunkCount:   0,
		segmentCount: 0,
	}
}

func (p *StubProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	p.chunkCount++

	// Always return a partial result
	partial := &domain.PartialResult{
		Type:         "partial",
		Text:         "Processing audio...",
		Confidence:   0.85,
		SegmentIndex: p.segmentCount,
	}

	// Every 5th chunk: return a final result
	if p.chunkCount%5 == 0 {
		p.segmentCount++
		startMs := int64((p.segmentCount - 1) * 5000)
		endMs := int64(p.segmentCount * 5000)

		final := &domain.FinalResult{
			Type:         "final",
			Text:         fmt.Sprintf("Streaming transcription segment %d.", p.segmentCount),
			StartMs:      startMs,
			EndMs:        endMs,
			Confidence:   0.90,
			SegmentIndex: p.segmentCount - 1,
		}

		return partial, final, nil
	}

	return partial, nil, nil
}

func (p *StubProvider) Reset() {
	p.chunkCount = 0
	p.segmentCount = 0
}
