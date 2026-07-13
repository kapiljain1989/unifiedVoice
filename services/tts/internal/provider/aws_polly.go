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

type AWSPollyConfig struct {
	APIKey string `mapstructure:"api_key"`
	Region string `mapstructure:"region"`
	Model  string `mapstructure:"model"`
	BaseURL string `mapstructure:"base_url"`
}

type awsPollyProvider struct {
	cfg    AWSPollyConfig
	client *http.Client
	logger *zap.Logger
}

func NewAWSPollyProvider(cfg AWSPollyConfig) service.TTSProvider {
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	if cfg.Model == "" {
		cfg.Model = "neural"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://polly." + cfg.Region + ".amazonaws.com"
	}

	return &awsPollyProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Minute},
		logger: observability.Logger().Named("aws-polly-tts"),
	}
}

type awsPollyRequest struct {
	Engine       string `json:"Engine"`
	LanguageCode string `json:"LanguageCode"`
	OutputFormat string `json:"OutputFormat"`
	Text         string `json:"Text"`
	VoiceID      string `json:"VoiceId"`
}

func (p *awsPollyProvider) Name() string {
	return "aws-polly"
}

func (p *awsPollyProvider) Synthesize(ctx context.Context, text, voice, format string) (*domain.SynthesisResult, error) {
	if voice == "" {
		voice = "Joanna"
	}
	if format == "" {
		format = "mp3"
	}

	reqBody := awsPollyRequest{
		Engine:       p.cfg.Model,
		LanguageCode: "en-US",
		OutputFormat: format,
		Text:         text,
		VoiceID:      voice,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	url := p.cfg.BaseURL + "/v1/speech"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("x-api-key", p.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	p.logger.Info("sending TTS request",
		zap.String("model", p.cfg.Model),
		zap.String("voice", voice),
		zap.Int("characters", len(text)),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling AWS Polly TTS API: %w", err)
	}
	defer resp.Body.Close()

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AWS Polly TTS API error (status %d): %s", resp.StatusCode, string(audioData))
	}

	durationMs := int64(len(text)) * 60

	return &domain.SynthesisResult{
		AudioData:  audioData,
		Format:     format,
		DurationMs: durationMs,
		Provider:   "aws-polly",
		Model:      p.cfg.Model,
	}, nil
}

func (p *awsPollyProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	voices := []domain.Voice{
		{ID: "Joanna", Name: "Joanna", Language: "en", Gender: "female", Provider: "aws-polly", Model: p.cfg.Model, IsDefault: true},
		{ID: "Matthew", Name: "Matthew", Language: "en", Gender: "male", Provider: "aws-polly", Model: p.cfg.Model},
		{ID: "Ivy", Name: "Ivy", Language: "en", Gender: "female", Provider: "aws-polly", Model: p.cfg.Model},
	}
	return voices, nil
}
