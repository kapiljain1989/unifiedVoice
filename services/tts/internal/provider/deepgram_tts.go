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

type DeepgramTTSConfig struct {
	APIKey  string `mapstructure:"api_key"`
	Model   string `mapstructure:"model"`
	BaseURL string `mapstructure:"base_url"`
}

type deepgramTTSProvider struct {
	cfg    DeepgramTTSConfig
	client *http.Client
	logger *zap.Logger
}

func NewDeepgramTTSProvider(cfg DeepgramTTSConfig) service.TTSProvider {
	if cfg.Model == "" {
		cfg.Model = "aura-asteria-en"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.deepgram.com"
	}

	return &deepgramTTSProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Minute},
		logger: observability.Logger().Named("deepgram-tts"),
	}
}

type deepgramSpeakRequest struct {
	Text string `json:"text"`
}

func (p *deepgramTTSProvider) Name() string {
	return "deepgram"
}

func (p *deepgramTTSProvider) Synthesize(ctx context.Context, text, voice, format string) (*domain.SynthesisResult, error) {
	if format == "" {
		format = "mp3"
	}

	reqBody := deepgramSpeakRequest{
		Text: text,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	url := p.cfg.BaseURL + "/v1/speak?model=" + p.cfg.Model
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+p.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	p.logger.Info("sending TTS request",
		zap.String("model", p.cfg.Model),
		zap.String("voice", voice),
		zap.Int("characters", len(text)),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Deepgram TTS API: %w", err)
	}
	defer resp.Body.Close()

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Deepgram TTS API error (status %d): %s", resp.StatusCode, string(audioData))
	}

	durationMs := int64(len(text)) * 60

	return &domain.SynthesisResult{
		AudioData:  audioData,
		Format:     format,
		DurationMs: durationMs,
		Provider:   "deepgram",
		Model:      p.cfg.Model,
	}, nil
}

func (p *deepgramTTSProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	voices := []domain.Voice{
		{ID: "aura-asteria-en", Name: "Asteria", Language: "en", Gender: "neutral", Provider: "deepgram", Model: p.cfg.Model, IsDefault: true},
		{ID: "aura-luna-en", Name: "Luna", Language: "en", Gender: "female", Provider: "deepgram", Model: p.cfg.Model},
		{ID: "aura-orion-en", Name: "Orion", Language: "en", Gender: "male", Provider: "deepgram", Model: p.cfg.Model},
	}
	return voices, nil
}
