package provider

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/tts/internal/domain"
	"github.com/unifiedvoice/services/tts/internal/service"
)

type PiperConfig struct {
	BaseURL      string `mapstructure:"base_url"`
	Model        string `mapstructure:"model"`
	DefaultVoice string `mapstructure:"default_voice"`
}

type piperProvider struct {
	cfg    PiperConfig
	client *http.Client
	logger *zap.Logger
}

func NewPiperProvider(cfg PiperConfig) service.TTSProvider {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:5000"
	}
	if cfg.DefaultVoice == "" {
		cfg.DefaultVoice = "en_US-lessac-medium"
	}

	return &piperProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Minute},
		logger: observability.Logger().Named("piper-tts"),
	}
}

var piperVoiceMap = map[string]string{
	"en-female": "en_US-lessac-medium",
	"en-male":   "en_US-ryan-medium",
}

func (p *piperProvider) Name() string {
	return "piper"
}

func (p *piperProvider) Synthesize(ctx context.Context, text, voiceID, format string) (*domain.SynthesisResult, error) {
	voice := p.cfg.DefaultVoice
	if mapped, ok := piperVoiceMap[voiceID]; ok {
		voice = mapped
	}

	params := url.Values{}
	params.Set("text", text)
	params.Set("voice", voice)

	reqURL := fmt.Sprintf("%s/api/tts?%s", p.cfg.BaseURL, params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	p.logger.Info("sending Piper TTS request",
		zap.String("voice", voice),
		zap.Int("characters", len(text)),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Piper TTS API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Piper TTS error (status %d): %s", resp.StatusCode, string(body))
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, resp.Body); err != nil {
		return nil, fmt.Errorf("reading audio response: %w", err)
	}

	durationMs := int64(len(text)) * 60

	return &domain.SynthesisResult{
		AudioData:  buf.Bytes(),
		Format:     "wav",
		DurationMs: durationMs,
		Provider:   "piper",
		Model:      p.cfg.Model,
	}, nil
}

func (p *piperProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	return []domain.Voice{
		{
			ID:        "01VOICE_PIPER00000",
			Name:      "Lessac",
			Language:  "en",
			Gender:    "neutral",
			Provider:  "piper",
			Model:     p.cfg.Model,
			IsDefault: true,
		},
	}, nil
}
