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
)

// OpenAITTSProvider implements TTSStreamingProvider for OpenAI TTS.
// Supports text-to-speech synthesis with multiple voices and speeds.
// Returns audio in PCM format suitable for real-time playback.
type OpenAITTSProvider struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
	logger  *zap.Logger
}

// NewOpenAITTSProvider creates a new OpenAI TTS provider.
// If baseURL is empty, defaults to "https://api.openai.com".
// If model is empty, defaults to "tts-1" (fast, lower quality).
// For higher quality, use "tts-1-hd".
//
// Example:
//
//	provider := NewOpenAITTSProvider("sk-...", "https://api.openai.com", "tts-1-hd")
func NewOpenAITTSProvider(apiKey, baseURL, model string) TTSStreamingProvider {
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	if model == "" {
		model = "tts-1"
	}
	return &OpenAITTSProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 60 * time.Second},
		logger:  observability.Logger().Named("tts-openai"),
	}
}

type openAITTSRequest struct {
	Model          string  `json:"model"`
	Input          string  `json:"input"`
	Voice          string  `json:"voice"`
	ResponseFormat string  `json:"response_format"`
	Speed          float64 `json:"speed,omitempty"`
}

// Synthesize converts text to speech and streams PCM audio data.
// Supported voices: "alloy", "echo", "fable", "onyx", "nova", "shimmer".
// Returns a channel of PCM audio chunks that closes when synthesis is complete.
func (p *OpenAITTSProvider) Synthesize(ctx context.Context, text string, config TTSConfig) (<-chan []byte, error) {
	voice := config.Voice
	if voice == "" {
		voice = "alloy"
	}
	speed := config.Speed
	if speed == 0 {
		speed = 1.0
	}

	reqBody := openAITTSRequest{
		Model:          p.model,
		Input:          text,
		Voice:          voice,
		ResponseFormat: "pcm",
		Speed:          speed,
	}

	bodyJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/audio/speech", bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OpenAI TTS error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	out := make(chan []byte, 64)
	go p.streamAudio(ctx, resp.Body, out)

	return out, nil
}

// streamAudio reads PCM audio from the OpenAI response and sends chunks via a channel.
func (p *OpenAITTSProvider) streamAudio(ctx context.Context, body io.ReadCloser, out chan<- []byte) {
	defer close(out)
	defer body.Close()

	buf := make([]byte, 4096)
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		n, err := body.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])

			select {
			case out <- chunk:
			case <-ctx.Done():
				return
			}
		}
		if err != nil {
			if err != io.EOF {
				p.logger.Warn("error reading TTS audio stream", zap.Error(err))
			}
			return
		}
	}
}
