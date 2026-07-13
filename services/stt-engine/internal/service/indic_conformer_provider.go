package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/stt-engine/internal/domain"
)

type IndicConformerConfig struct {
	BaseURL string `mapstructure:"base_url"`
	Model   string `mapstructure:"model"`
}

type indicConformerProvider struct {
	cfg    IndicConformerConfig
	client *http.Client
	logger *zap.Logger
}

func NewIndicConformerProvider(cfg IndicConformerConfig) STTProvider {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://indic-stt:8200"
	}
	if cfg.Model == "" {
		cfg.Model = "indic-conformer-600m-multilingual"
	}
	return &indicConformerProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Minute},
		logger: observability.Logger().Named("indic-conformer-stt"),
	}
}

func (p *indicConformerProvider) Name() string {
	return "indic-conformer"
}

type indicSTTResponse struct {
	Text            string `json:"text"`
	Language        string `json:"language"`
	AudioDurationMs int64  `json:"audio_duration_ms"`
	ProcessingMs    int64  `json:"processing_ms"`
	InferenceMs     int64  `json:"inference_ms"`
}

func (p *indicConformerProvider) Transcribe(ctx context.Context, audioData []byte, language string) (*domain.TranscriptionResult, error) {
	start := time.Now()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, fmt.Errorf("creating form file: %w", err)
	}
	if _, err := part.Write(audioData); err != nil {
		return nil, fmt.Errorf("writing audio data: %w", err)
	}

	if language != "" && language != "auto" {
		_ = writer.WriteField("language", language)
	} else {
		_ = writer.WriteField("language", "hi")
	}

	writer.Close()

	url := strings.TrimRight(p.cfg.BaseURL, "/") + "/transcribe"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	p.logger.Info("sending transcription request",
		zap.String("model", p.cfg.Model),
		zap.Int("audio_bytes", len(audioData)),
		zap.String("language", language),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Indic Conformer API: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Indic Conformer API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var icResp indicSTTResponse
	if err := json.Unmarshal(respBody, &icResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	processingMs := time.Since(start).Milliseconds()

	segments := []domain.TranscriptSegment{
		{
			Index:      0,
			Text:       icResp.Text,
			StartMs:    0,
			EndMs:      icResp.AudioDurationMs,
			Confidence: 0.90,
			Language:   icResp.Language,
		},
	}

	return &domain.TranscriptionResult{
		Segments:             segments,
		Language:             icResp.Language,
		Provider:             "indic-conformer",
		Model:                p.cfg.Model,
		AudioDurationMs:      icResp.AudioDurationMs,
		ProcessingDurationMs: processingMs,
	}, nil
}
