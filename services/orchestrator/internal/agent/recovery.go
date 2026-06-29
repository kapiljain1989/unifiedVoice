package agent

import (
	"context"
	"fmt"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
)

var fallbackChains = map[domain.StepName][]string{
	domain.StepSTT:           {"whisper-large-v3", "whisper-base", "google"},
	domain.StepTTS:           {"google", "azure", "stub"},
	domain.StepLLMEnrichment: {"vertex", "openai", "stub"},
	domain.StepDiarization:   {"pyannote", "stub"},
	domain.StepTranslation:   {"google", "deepl", "stub"},
}

type RecoveryAgent struct{}

func NewRecoveryAgent() *RecoveryAgent {
	return &RecoveryAgent{}
}

func (a *RecoveryAgent) Name() string { return "recovery" }

func (a *RecoveryAgent) Execute(_ context.Context, d *Decision) (*Decision, error) {
	chain, ok := fallbackChains[d.Step]
	if !ok {
		return &Decision{
			JobID:    d.JobID,
			TenantID: d.TenantID,
			Step:     d.Step,
			Action:   ActionSkip,
			Reason:   fmt.Sprintf("no fallback chain for step %s", d.Step),
		}, nil
	}

	failedProvider := d.Provider
	if failedProvider == "" {
		failedProvider = d.Params["provider"]
	}

	for i, p := range chain {
		if p == failedProvider && i+1 < len(chain) {
			alt := chain[i+1]
			params := copyParams(d.Params)
			params["provider"] = alt
			return &Decision{
				JobID:      d.JobID,
				TenantID:   d.TenantID,
				Step:       d.Step,
				Action:     ActionRetry,
				Provider:   alt,
				Params:     params,
				Confidence: 0.7,
				Reason:     fmt.Sprintf("failed with %s, falling back to %s", failedProvider, alt),
			}, nil
		}
	}

	return &Decision{
		JobID:    d.JobID,
		TenantID: d.TenantID,
		Step:     d.Step,
		Action:   ActionSkip,
		Reason:   fmt.Sprintf("exhausted fallback chain for %s after %s", d.Step, failedProvider),
	}, nil
}

func copyParams(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
