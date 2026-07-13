package provider

import (
	"bytes"
	"context"
	"encoding/base64"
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

type GoogleTTSConfig struct {
	APIKey  string `mapstructure:"api_key"`
	Model   string `mapstructure:"model"`
	BaseURL string `mapstructure:"base_url"`
}

type googleTTSProvider struct {
	cfg    GoogleTTSConfig
	client *http.Client
	logger *zap.Logger
}

func NewGoogleTTSProvider(cfg GoogleTTSConfig) service.TTSProvider {
	if cfg.Model == "" {
		cfg.Model = "en-US-Standard-C"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://texttospeech.googleapis.com"
	}

	return &googleTTSProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Minute},
		logger: observability.Logger().Named("google-tts"),
	}
}

type googleSynthesizeRequest struct {
	Input       googleInput       `json:"input"`
	Voice       googleVoice       `json:"voice"`
	AudioConfig googleAudioConfig `json:"audioConfig"`
}

type googleInput struct {
	Text string `json:"text"`
}

type googleVoice struct {
	LanguageCode string `json:"languageCode"`
	Name         string `json:"name"`
}

type googleAudioConfig struct {
	AudioEncoding string `json:"audioEncoding"`
}

type googleSynthesizeResponse struct {
	AudioContent string `json:"audioContent"`
}

func (p *googleTTSProvider) Name() string {
	return "google"
}

func (p *googleTTSProvider) Synthesize(ctx context.Context, text, voice, format string) (*domain.SynthesisResult, error) {
	if voice == "" {
		voice = "en-US-Standard-C"
	}
	if format == "" {
		format = "mp3"
	}

	reqBody := googleSynthesizeRequest{
		Input: googleInput{
			Text: text,
		},
		Voice: googleVoice{
			LanguageCode: "en-US",
			Name:         voice,
		},
		AudioConfig: googleAudioConfig{
			AudioEncoding: "MP3",
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	url := p.cfg.BaseURL + "/v1/text:synthesize?key=" + p.cfg.APIKey
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	p.logger.Info("sending TTS request",
		zap.String("model", p.cfg.Model),
		zap.String("voice", voice),
		zap.Int("characters", len(text)),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Google TTS API: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Google TTS API error (status %d): %s", resp.StatusCode, string(respBytes))
	}

	var respBody googleSynthesizeResponse
	if err := json.Unmarshal(respBytes, &respBody); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	audioData, err := base64.StdEncoding.DecodeString(respBody.AudioContent)
	if err != nil {
		return nil, fmt.Errorf("decoding base64 audio: %w", err)
	}

	durationMs := int64(len(text)) * 60

	return &domain.SynthesisResult{
		AudioData:  audioData,
		Format:     format,
		DurationMs: durationMs,
		Provider:   "google",
		Model:      p.cfg.Model,
	}, nil
}

func (p *googleTTSProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	voices := []domain.Voice{
		{ID: "en-US-Standard-C", Name: "Standard-C", Language: "en", Gender: "female", Provider: "google", Model: p.cfg.Model, IsDefault: true},
		{ID: "en-US-Standard-D", Name: "Standard-D", Language: "en", Gender: "male", Provider: "google", Model: p.cfg.Model},
		{ID: "en-US-Neural2-C", Name: "Neural2-C", Language: "en", Gender: "female", Provider: "google", Model: p.cfg.Model},
	}
	return voices, nil
}
