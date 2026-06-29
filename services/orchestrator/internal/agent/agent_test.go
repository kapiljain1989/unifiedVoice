package agent

import (
	"context"
	"testing"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
)

func TestRoutingAgent_STT_CJKLanguage(t *testing.T) {
	ra := NewRoutingAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepSTT,
		Params:   map[string]string{"language": "zh"},
	}

	result, err := ra.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Provider != "whisper-large-v3" {
		t.Errorf("expected whisper-large-v3 for CJK, got %s", result.Provider)
	}
}

func TestRoutingAgent_STT_LongAudio(t *testing.T) {
	ra := NewRoutingAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepSTT,
		Params:   map[string]string{"language": "en", "audio_duration_ms": "700000"},
	}

	result, err := ra.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Provider != "whisper-large-v3" {
		t.Errorf("expected whisper-large-v3 for long audio, got %s", result.Provider)
	}
}

func TestRoutingAgent_STT_ShortAudio(t *testing.T) {
	ra := NewRoutingAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepSTT,
		Params:   map[string]string{"language": "en", "audio_duration_ms": "15000"},
	}

	result, err := ra.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Provider != "whisper-base" {
		t.Errorf("expected whisper-base for short audio, got %s", result.Provider)
	}
}

func TestRoutingAgent_DefaultStep(t *testing.T) {
	ra := NewRoutingAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepPreprocessing,
		Params:   map[string]string{"provider": "ffmpeg"},
	}

	result, err := ra.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Provider != "ffmpeg" {
		t.Errorf("expected ffmpeg for default step, got %s", result.Provider)
	}
}

func TestRecoveryAgent_FallbackChain(t *testing.T) {
	ra := NewRecoveryAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepSTT,
		Provider: "whisper-large-v3",
		Params:   map[string]string{"provider": "whisper-large-v3"},
	}

	result, err := ra.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != ActionRetry {
		t.Errorf("expected retry action, got %s", result.Action)
	}
	if result.Provider != "whisper-base" {
		t.Errorf("expected whisper-base as fallback, got %s", result.Provider)
	}
}

func TestRecoveryAgent_ExhaustedChain(t *testing.T) {
	ra := NewRecoveryAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepSTT,
		Provider: "google",
		Params:   map[string]string{"provider": "google"},
	}

	result, err := ra.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != ActionSkip {
		t.Errorf("expected skip action when chain exhausted, got %s", result.Action)
	}
}

func TestRecoveryAgent_NoChain(t *testing.T) {
	ra := NewRecoveryAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepPreprocessing,
		Provider: "ffmpeg",
		Params:   map[string]string{"provider": "ffmpeg"},
	}

	result, err := ra.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != ActionSkip {
		t.Errorf("expected skip action for step without chain, got %s", result.Action)
	}
}

func TestQualityAgent_LowConfidence(t *testing.T) {
	qa := NewQualityAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepSTT,
		Params: map[string]string{
			"stt_confidence": "0.3",
			"word_count":     "100",
		},
	}

	result, err := qa.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != ActionRetry {
		t.Errorf("expected retry for low confidence, got %s", result.Action)
	}
}

func TestQualityAgent_GoodQuality(t *testing.T) {
	qa := NewQualityAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepSTT,
		Params: map[string]string{
			"stt_confidence": "0.85",
			"word_count":     "500",
		},
	}

	result, err := qa.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != ActionAccept {
		t.Errorf("expected accept for good quality, got %s", result.Action)
	}
}

func TestQualityAgent_ShortTranscript(t *testing.T) {
	qa := NewQualityAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepSTT,
		Params: map[string]string{
			"word_count":       "5",
			"audio_duration_ms": "60000",
		},
	}

	result, err := qa.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != ActionRetry {
		t.Errorf("expected retry for suspiciously short transcript, got %s", result.Action)
	}
}

func TestQualityAgent_NonSTTStep(t *testing.T) {
	qa := NewQualityAgent()
	d := &Decision{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Step:     domain.StepDiarization,
		Params:   map[string]string{},
	}

	result, err := qa.Execute(context.Background(), d)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != ActionAccept {
		t.Errorf("expected accept for non-STT step, got %s", result.Action)
	}
}
