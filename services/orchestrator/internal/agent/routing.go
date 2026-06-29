package agent

import (
	"context"
	"strconv"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
)

type RoutingAgent struct{}

func NewRoutingAgent() *RoutingAgent {
	return &RoutingAgent{}
}

func (a *RoutingAgent) Name() string { return "routing" }

func (a *RoutingAgent) Execute(_ context.Context, d *Decision) (*Decision, error) {
	result := &Decision{
		JobID:    d.JobID,
		TenantID: d.TenantID,
		Step:     d.Step,
		Action:   ActionRoute,
		Params:   d.Params,
	}

	switch d.Step {
	case domain.StepSTT:
		result.Provider, result.Confidence, result.Reason = a.routeSTT(d.Params)
	case domain.StepTTS:
		result.Provider, result.Confidence, result.Reason = a.routeTTS(d.Params)
	case domain.StepLLMEnrichment:
		result.Provider, result.Confidence, result.Reason = a.routeLLM(d.Params)
	default:
		result.Provider = d.Params["provider"]
		result.Confidence = 1.0
		result.Reason = "default routing"
	}

	if result.Provider != "" && result.Params != nil {
		result.Params["provider"] = result.Provider
	}

	return result, nil
}

func (a *RoutingAgent) routeSTT(params map[string]string) (string, float64, string) {
	lang := params["language"]

	durationMs, _ := strconv.ParseInt(params["audio_duration_ms"], 10, 64)

	switch {
	case lang == "zh" || lang == "ja" || lang == "ko":
		return "whisper-large-v3", 0.85, "CJK languages benefit from larger model"
	case durationMs > 600000:
		return "whisper-large-v3", 0.8, "long audio (>10min) routed to large model"
	case durationMs > 0 && durationMs < 30000:
		return "whisper-base", 0.9, "short audio (<30s) routed to base model for speed"
	default:
		return "whisper", 0.9, "default whisper model for standard audio"
	}
}

func (a *RoutingAgent) routeTTS(params map[string]string) (string, float64, string) {
	provider := params["tts_provider"]
	if provider != "" {
		return provider, 1.0, "user-specified TTS provider"
	}
	return "stub", 0.9, "default TTS provider"
}

func (a *RoutingAgent) routeLLM(params map[string]string) (string, float64, string) {
	provider := params["llm_provider"]
	if provider != "" {
		return provider, 1.0, "user-specified LLM provider"
	}
	return "stub", 0.9, "default LLM provider"
}
