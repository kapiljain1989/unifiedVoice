package agent

import (
	"context"
	"strconv"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
)

const (
	minSTTConfidence     = 0.5
	minTranscriptLength  = 10
)

type QualityAgent struct{}

func NewQualityAgent() *QualityAgent {
	return &QualityAgent{}
}

func (a *QualityAgent) Name() string { return "quality" }

func (a *QualityAgent) Execute(_ context.Context, d *Decision) (*Decision, error) {
	switch d.Step {
	case domain.StepSTT:
		return a.checkSTTQuality(d), nil
	default:
		return &Decision{
			JobID:      d.JobID,
			TenantID:   d.TenantID,
			Step:       d.Step,
			Action:     ActionAccept,
			Confidence: 1.0,
			Reason:     "no quality checks for this step",
		}, nil
	}
}

func (a *QualityAgent) checkSTTQuality(d *Decision) *Decision {
	confidenceStr := d.Params["stt_confidence"]
	wordCountStr := d.Params["word_count"]

	confidence, _ := strconv.ParseFloat(confidenceStr, 64)
	wordCount, _ := strconv.ParseInt(wordCountStr, 10, 64)

	if confidence > 0 && confidence < minSTTConfidence {
		return &Decision{
			JobID:      d.JobID,
			TenantID:   d.TenantID,
			Step:       d.Step,
			Action:     ActionRetry,
			Provider:   "whisper-large-v3",
			Confidence: 0.6,
			Reason:     "STT confidence below threshold, recommending re-run with larger model",
			Params:     d.Params,
		}
	}

	if wordCount > 0 && wordCount < minTranscriptLength {
		audioDurationMs, _ := strconv.ParseInt(d.Params["audio_duration_ms"], 10, 64)
		if audioDurationMs > 10000 {
			return &Decision{
				JobID:      d.JobID,
				TenantID:   d.TenantID,
				Step:       d.Step,
				Action:     ActionRetry,
				Provider:   "whisper-large-v3",
				Confidence: 0.5,
				Reason:     "suspiciously short transcript for audio length, recommending re-run",
				Params:     d.Params,
			}
		}
	}

	return &Decision{
		JobID:      d.JobID,
		TenantID:   d.TenantID,
		Step:       d.Step,
		Action:     ActionAccept,
		Confidence: 1.0,
		Reason:     "STT quality acceptable",
	}
}
