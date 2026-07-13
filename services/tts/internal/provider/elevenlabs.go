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

type ElevenLabsConfig struct {
	APIKey  string `mapstructure:"api_key"`
	Model   string `mapstructure:"model"`
	BaseURL string `mapstructure:"base_url"`
}

type elevenLabsProvider struct {
	cfg    ElevenLabsConfig
	client *http.Client
	logger *zap.Logger
}

func NewElevenLabsProvider(cfg ElevenLabsConfig) service.TTSProvider {
	if cfg.Model == "" {
		cfg.Model = "eleven_multilingual_v2"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.elevenlabs.io"
	}

	return &elevenLabsProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Minute},
		logger: observability.Logger().Named("elevenlabs-tts"),
	}
}

type elevenLabsRequest struct {
	Text           string                    `json:"text"`
	ModelID        string                    `json:"model_id"`
	VoiceSettings  elevenLabsVoiceSettings   `json:"voice_settings"`
}

type elevenLabsVoiceSettings struct {
	Stability      float64 `json:"stability"`
	SimilarityBoost float64 `json:"similarity_boost"`
}

func (p *elevenLabsProvider) Name() string {
	return "elevenlabs"
}

func (p *elevenLabsProvider) Synthesize(ctx context.Context, text, voice, format string) (*domain.SynthesisResult, error) {
	if voice == "" {
		voice = "21m00Tcm4TlvDq8ikWAM"
	}
	if format == "" {
		format = "mp3"
	}

	reqBody := elevenLabsRequest{
		Text:    text,
		ModelID: p.cfg.Model,
		VoiceSettings: elevenLabsVoiceSettings{
			Stability:       0.5,
			SimilarityBoost: 0.75,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	url := p.cfg.BaseURL + "/v1/text-to-speech/" + voice
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("xi-api-key", p.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "audio/mpeg")

	p.logger.Info("sending TTS request",
		zap.String("model", p.cfg.Model),
		zap.String("voice", voice),
		zap.Int("characters", len(text)),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling ElevenLabs TTS API: %w", err)
	}
	defer resp.Body.Close()

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ElevenLabs TTS API error (status %d): %s", resp.StatusCode, string(audioData))
	}

	durationMs := int64(len(text)) * 60

	return &domain.SynthesisResult{
		AudioData:  audioData,
		Format:     format,
		DurationMs: durationMs,
		Provider:   "elevenlabs",
		Model:      p.cfg.Model,
	}, nil
}

func (p *elevenLabsProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	voices := []domain.Voice{
		{ID: "21m00Tcm4TlvDq8ikWAM", Name: "Rachel", Language: "en", Gender: "female", Provider: "elevenlabs", Model: p.cfg.Model, IsDefault: true},
		{ID: "AZnzlk1mvXvGcYXQ", Name: "Domi", Language: "en", Gender: "female", Provider: "elevenlabs", Model: p.cfg.Model},
		{ID: "EXAVITQu4vr4xnSDxMaL", Name: "Bella", Language: "en", Gender: "female", Provider: "elevenlabs", Model: p.cfg.Model},
		{ID: "ErXwobaYiN84hAsIZ5VK", Name: "Antoni", Language: "en", Gender: "male", Provider: "elevenlabs", Model: p.cfg.Model},
	}
	return voices, nil
}
