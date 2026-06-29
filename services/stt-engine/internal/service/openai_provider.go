package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/stt-engine/internal/domain"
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

func NewOpenAIProvider(cfg OpenAIConfig) STTProvider {
	if cfg.Model == "" {
		cfg.Model = "whisper-1"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.openai.com/v1"
	}

	return &openaiProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Minute},
		logger: observability.Logger().Named("openai-stt"),
	}
}

func (p *openaiProvider) Name() string {
	return "openai"
}

type whisperResponse struct {
	Text     string           `json:"text"`
	Language string           `json:"language"`
	Duration float64          `json:"duration"`
	Segments []whisperSegment `json:"segments"`
	Words    []whisperWord    `json:"words"`
}

type whisperSegment struct {
	ID    int     `json:"id"`
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

type whisperWord struct {
	Word  string  `json:"word"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

func (p *openaiProvider) Transcribe(ctx context.Context, audioData []byte, language string) (*domain.TranscriptionResult, error) {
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

	_ = writer.WriteField("model", p.cfg.Model)
	_ = writer.WriteField("response_format", "verbose_json")
	_ = writer.WriteField("timestamp_granularities[]", "word")
	_ = writer.WriteField("timestamp_granularities[]", "segment")

	if language != "" && language != "auto" {
		_ = writer.WriteField("language", language)
	}

	writer.Close()

	url := p.cfg.BaseURL + "/audio/transcriptions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	p.logger.Info("sending transcription request",
		zap.String("model", p.cfg.Model),
		zap.Int("audio_bytes", len(audioData)),
	)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling OpenAI API: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenAI API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var whisperResp whisperResponse
	if err := json.Unmarshal(respBody, &whisperResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	processingMs := time.Since(start).Milliseconds()

	segments := make([]domain.TranscriptSegment, 0, len(whisperResp.Segments))
	for i, seg := range whisperResp.Segments {
		segments = append(segments, domain.TranscriptSegment{
			Index:      i,
			Text:       seg.Text,
			StartMs:    int64(seg.Start * 1000),
			EndMs:      int64(seg.End * 1000),
			Confidence: 0.95,
			Language:   whisperResp.Language,
		})
	}

	if len(segments) == 0 && whisperResp.Text != "" {
		segments = append(segments, domain.TranscriptSegment{
			Index:      0,
			Text:       whisperResp.Text,
			StartMs:    0,
			EndMs:      int64(whisperResp.Duration * 1000),
			Confidence: 0.95,
			Language:   whisperResp.Language,
		})
	}

	wordIdx := 0
	for i := range segments {
		var words []domain.WordTimestamp
		for wordIdx < len(whisperResp.Words) {
			w := whisperResp.Words[wordIdx]
			wStartMs := int64(w.Start * 1000)
			if wStartMs >= segments[i].EndMs && i < len(segments)-1 {
				break
			}
			words = append(words, domain.WordTimestamp{
				Word:       w.Word,
				StartMs:    wStartMs,
				EndMs:      int64(w.End * 1000),
				Confidence: 0.95,
			})
			wordIdx++
		}
		segments[i].Words = words
	}

	return &domain.TranscriptionResult{
		Segments:             segments,
		Language:             whisperResp.Language,
		Provider:             "openai",
		Model:                p.cfg.Model,
		AudioDurationMs:      int64(whisperResp.Duration * 1000),
		ProcessingDurationMs: processingMs,
	}, nil
}
