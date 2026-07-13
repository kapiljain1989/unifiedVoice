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

type IndicTTSConfig struct {
	BaseURL         string `mapstructure:"base_url"`
	Model           string `mapstructure:"model"`
	DefaultVoice    string `mapstructure:"default_voice"`
	DefaultLanguage string `mapstructure:"default_language"`
}

type indicTTSProvider struct {
	cfg    IndicTTSConfig
	client *http.Client
	logger *zap.Logger
}

func NewIndicTTSProvider(cfg IndicTTSConfig) service.TTSProvider {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://indic-tts:8201"
	}
	if cfg.DefaultVoice == "" {
		cfg.DefaultVoice = "hi-female"
	}
	if cfg.DefaultLanguage == "" {
		cfg.DefaultLanguage = "hi"
	}
	return &indicTTSProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Minute},
		logger: observability.Logger().Named("indic-tts"),
	}
}

func (p *indicTTSProvider) Name() string {
	return "indic-tts"
}

type synthesizeRequest struct {
	Text     string `json:"text"`
	Language string `json:"language"`
	Speaker  string `json:"speaker"`
}

var indicSupportedLanguages = map[string]bool{
	"hi": true, "bn": true, "ta": true, "te": true, "kn": true,
	"ml": true, "mr": true, "gu": true, "pa": true, "as": true,
	"or": true, "ur": true, "ne": true, "si": true, "sa": true,
	"sd": true, "ks": true, "doi": true, "mni": true, "kok": true,
	"mai": true, "bo": true,
}

func (p *indicTTSProvider) Synthesize(ctx context.Context, text, voice, format string) (*domain.SynthesisResult, error) {
	language := p.cfg.DefaultLanguage
	speaker := "female"

	if voice != "" {
		parts := splitVoiceID(voice)
		if len(parts) == 2 {
			language = parts[0]
			speaker = parts[1]
		}
	}

	if !indicSupportedLanguages[language] {
		language = p.cfg.DefaultLanguage
	}

	reqBody := synthesizeRequest{
		Text:     text,
		Language: language,
		Speaker:  speaker,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	url := fmt.Sprintf("%s/synthesize", p.cfg.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	p.logger.Info("sending Indic TTS request",
		zap.String("language", language),
		zap.String("speaker", speaker),
		zap.Int("characters", len(text)),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Indic TTS API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Indic TTS error (status %d): %s", resp.StatusCode, string(body))
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, resp.Body); err != nil {
		return nil, fmt.Errorf("reading audio response: %w", err)
	}

	var durationMs int64
	if durHeader := resp.Header.Get("X-Audio-Duration-Ms"); durHeader != "" {
		fmt.Sscanf(durHeader, "%d", &durationMs)
	}
	if durationMs == 0 {
		durationMs = int64(len(text)) * 60
	}

	return &domain.SynthesisResult{
		AudioData:  buf.Bytes(),
		Format:     "wav",
		DurationMs: durationMs,
		Provider:   "indic-tts",
		Model:      p.cfg.Model,
	}, nil
}

func (p *indicTTSProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	url := fmt.Sprintf("%s/voices", p.cfg.BaseURL)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return p.fallbackVoices(), nil
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return p.fallbackVoices(), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return p.fallbackVoices(), nil
	}

	var result struct {
		Voices []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Language  string `json:"language"`
			Gender    string `json:"gender"`
			IsDefault bool   `json:"is_default"`
		} `json:"voices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return p.fallbackVoices(), nil
	}

	voices := make([]domain.Voice, 0, len(result.Voices))
	for _, v := range result.Voices {
		voices = append(voices, domain.Voice{
			ID:        v.ID,
			Name:      v.Name,
			Language:  v.Language,
			Gender:    v.Gender,
			Provider:  "indic-tts",
			Model:     p.cfg.Model,
			IsDefault: v.IsDefault,
		})
	}

	return voices, nil
}

func (p *indicTTSProvider) fallbackVoices() []domain.Voice {
	return []domain.Voice{
		{ID: "hi-female", Name: "Hindi Female", Language: "hi", Gender: "female", Provider: "indic-tts", IsDefault: true},
		{ID: "hi-male", Name: "Hindi Male", Language: "hi", Gender: "male", Provider: "indic-tts"},
		{ID: "bn-female", Name: "Bengali Female", Language: "bn", Gender: "female", Provider: "indic-tts"},
		{ID: "ta-female", Name: "Tamil Female", Language: "ta", Gender: "female", Provider: "indic-tts"},
		{ID: "te-female", Name: "Telugu Female", Language: "te", Gender: "female", Provider: "indic-tts"},
		{ID: "kn-female", Name: "Kannada Female", Language: "kn", Gender: "female", Provider: "indic-tts"},
		{ID: "ml-female", Name: "Malayalam Female", Language: "ml", Gender: "female", Provider: "indic-tts"},
		{ID: "mr-female", Name: "Marathi Female", Language: "mr", Gender: "female", Provider: "indic-tts"},
		{ID: "gu-female", Name: "Gujarati Female", Language: "gu", Gender: "female", Provider: "indic-tts"},
	}
}

func splitVoiceID(voice string) []string {
	for i := len(voice) - 1; i >= 0; i-- {
		if voice[i] == '-' {
			return []string{voice[:i], voice[i+1:]}
		}
	}
	return []string{voice}
}
