package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/tts/internal/domain"
	"github.com/unifiedvoice/services/tts/internal/service"
)

type OpenAIConfig struct {
	APIKey  string `mapstructure:"api_key"`
	Model   string `mapstructure:"model"`
	BaseURL string `mapstructure:"base_url"`
}

type openaiProvider struct {
	cfg    OpenAIConfig
	client *http.Client
	logger *zap.Logger
}

func NewOpenAIProvider(cfg OpenAIConfig) service.TTSProvider {
	if cfg.Model == "" {
		cfg.Model = "tts-1"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.openai.com"
	}

	return &openaiProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Minute},
		logger: observability.Logger().Named("openai-tts"),
	}
}

type speechRequest struct {
	Model          string `json:"model"`
	Input          string `json:"input"`
	Voice          string `json:"voice"`
	ResponseFormat string `json:"response_format,omitempty"`
}

func (p *openaiProvider) Name() string {
	return "openai"
}

func (p *openaiProvider) Synthesize(ctx context.Context, text, voice, format string) (*domain.SynthesisResult, error) {
	if voice == "" {
		voice = "alloy"
	}
	if format == "" {
		format = "mp3"
	}

	reqBody := speechRequest{
		Model:          p.cfg.Model,
		Input:          text,
		Voice:          voice,
		ResponseFormat: format,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	url := p.cfg.BaseURL + "/v1/audio/speech"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	p.logger.Info("sending TTS request",
		zap.String("model", p.cfg.Model),
		zap.String("voice", voice),
		zap.Int("characters", len(text)),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling OpenAI TTS API: %w", err)
	}
	defer resp.Body.Close()

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenAI TTS API error (status %d): %s", resp.StatusCode, string(audioData))
	}

	durationMs := int64(len(text)) * 60

	return &domain.SynthesisResult{
		AudioData:  audioData,
		Format:     format,
		DurationMs: durationMs,
		Provider:   "openai",
		Model:      p.cfg.Model,
	}, nil
}

func (p *openaiProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	voices := []domain.Voice{
		{ID: "01VOICE_ALLOY00000", Name: "Alloy", Language: "en", Gender: "neutral", Provider: "openai", Model: p.cfg.Model, IsDefault: true},
		{ID: "01VOICE_ECHO000000", Name: "Echo", Language: "en", Gender: "male", Provider: "openai", Model: p.cfg.Model},
		{ID: "01VOICE_FABLE00000", Name: "Fable", Language: "en", Gender: "female", Provider: "openai", Model: p.cfg.Model},
		{ID: "01VOICE_ONYX000000", Name: "Onyx", Language: "en", Gender: "male", Provider: "openai", Model: p.cfg.Model},
		{ID: "01VOICE_NOVA000000", Name: "Nova", Language: "en", Gender: "female", Provider: "openai", Model: p.cfg.Model},
		{ID: "01VOICE_SHIMMER000", Name: "Shimmer", Language: "en", Gender: "female", Provider: "openai", Model: p.cfg.Model},
	}
	return voices, nil
}
