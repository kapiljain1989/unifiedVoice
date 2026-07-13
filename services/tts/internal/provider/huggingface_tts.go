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

type HuggingFaceConfig struct {
	APIKey  string `mapstructure:"api_key"`
	Model   string `mapstructure:"model"`
	BaseURL string `mapstructure:"base_url"`
}

type huggingFaceProvider struct {
	cfg    HuggingFaceConfig
	client *http.Client
	logger *zap.Logger
}

func NewHuggingFaceProvider(cfg HuggingFaceConfig) service.TTSProvider {
	if cfg.Model == "" {
		cfg.Model = "facebook/mms-tts-eng"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api-inference.huggingface.co"
	}

	return &huggingFaceProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Minute},
		logger: observability.Logger().Named("huggingface-tts"),
	}
}

type huggingFaceRequest struct {
	Inputs string `json:"inputs"`
}

func (p *huggingFaceProvider) Name() string {
	return "huggingface"
}

func (p *huggingFaceProvider) Synthesize(ctx context.Context, text, voice, format string) (*domain.SynthesisResult, error) {
	if format == "" {
		format = "wav"
	}

	reqBody := huggingFaceRequest{
		Inputs: text,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	url := p.cfg.BaseURL + "/models/" + p.cfg.Model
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
		return nil, fmt.Errorf("calling HuggingFace TTS API: %w", err)
	}
	defer resp.Body.Close()

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HuggingFace TTS API error (status %d): %s", resp.StatusCode, string(audioData))
	}

	durationMs := int64(len(text)) * 60

	return &domain.SynthesisResult{
		AudioData:  audioData,
		Format:     format,
		DurationMs: durationMs,
		Provider:   "huggingface",
		Model:      p.cfg.Model,
	}, nil
}

func (p *huggingFaceProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	voices := []domain.Voice{
		{ID: "default", Name: "Default", Language: "en", Gender: "neutral", Provider: "huggingface", Model: p.cfg.Model, IsDefault: true},
		{ID: "multilingual", Name: "Multilingual", Language: "en", Gender: "neutral", Provider: "huggingface", Model: p.cfg.Model},
	}
	return voices, nil
}
