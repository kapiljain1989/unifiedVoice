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

type AgentEngineProvider struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
}

func NewAgentEngineProvider(baseURL string) *AgentEngineProvider {
	return &AgentEngineProvider{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Minute},
		logger:     observability.Logger().Named("stt-agent-engine"),
	}
}

func (p *AgentEngineProvider) Name() string { return "agent-engine" }

func (p *AgentEngineProvider) Transcribe(ctx context.Context, audioData []byte, language string) (*domain.TranscriptionResult, error) {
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

	_ = writer.WriteField("tenant_id", "default")
	if language != "" && language != "auto" {
		_ = writer.WriteField("language", language)
	}
	writer.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/internal/v1/stt/transcribe", &body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	p.logger.Info("sending transcription request",
		zap.Int("audio_bytes", len(audioData)),
	)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling agent-engine STT: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("agent-engine STT error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var sttResp struct {
		Text       string  `json:"text"`
		Language   string  `json:"language"`
		Confidence float64 `json:"confidence"`
		DurationMs int64   `json:"duration_ms"`
		Segments   []struct {
			Text       string  `json:"text"`
			StartMs    int64   `json:"start_ms"`
			EndMs      int64   `json:"end_ms"`
			Confidence float64 `json:"confidence"`
			Language   string  `json:"language"`
			Words      []struct {
				Word    string `json:"word"`
				StartMs int64  `json:"start_ms"`
				EndMs   int64  `json:"end_ms"`
			} `json:"words"`
		} `json:"segments"`
	}
	if err := json.Unmarshal(respBody, &sttResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	processingMs := time.Since(start).Milliseconds()

	segments := make([]domain.TranscriptSegment, 0, len(sttResp.Segments))
	for i, seg := range sttResp.Segments {
		words := make([]domain.WordTimestamp, 0, len(seg.Words))
		for _, w := range seg.Words {
			words = append(words, domain.WordTimestamp{
				Word:       w.Word,
				StartMs:    w.StartMs,
				EndMs:      w.EndMs,
				Confidence: seg.Confidence,
			})
		}
		segments = append(segments, domain.TranscriptSegment{
			Index:      i,
			Text:       seg.Text,
			StartMs:    seg.StartMs,
			EndMs:      seg.EndMs,
			Confidence: seg.Confidence,
			Language:   seg.Language,
			Words:      words,
		})
	}

	if len(segments) == 0 && sttResp.Text != "" {
		segments = append(segments, domain.TranscriptSegment{
			Index:      0,
			Text:       sttResp.Text,
			StartMs:    0,
			EndMs:      sttResp.DurationMs,
			Confidence: sttResp.Confidence,
			Language:   sttResp.Language,
		})
	}

	return &domain.TranscriptionResult{
		Segments:             segments,
		Language:             sttResp.Language,
		Provider:             "agent-engine",
		Model:                "centralized",
		AudioDurationMs:      sttResp.DurationMs,
		ProcessingDurationMs: processingMs,
	}, nil
}
