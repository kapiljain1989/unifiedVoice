package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type SarvamProvider struct {
	apiKey       string
	baseURL      string
	model        string
	language     string
	httpClient   *http.Client
	buffer       []byte
	segmentCount int
}

func NewSarvamProvider(apiKey, baseURL, model, language string) *SarvamProvider {
	if baseURL == "" {
		baseURL = "https://api.sarvam.ai"
	}
	if model == "" {
		model = "saarika:v2"
	}
	if language == "" {
		language = "hi-IN"
	}
	return &SarvamProvider{
		apiKey:     apiKey,
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		model:      model,
		language:   language,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		buffer:     make([]byte, 0, bufferThreshold*2),
	}
}

func (s *SarvamProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	if language != "" {
		s.language = language
	}
	s.buffer = append(s.buffer, audioData...)

	if len(s.buffer) < bufferThreshold {
		bufferDuration := float64(len(s.buffer)) / float64(bytesPerSecond)
		return &domain.PartialResult{
			Type:         "partial",
			Text:         fmt.Sprintf("[%.1fs buffered...]", bufferDuration),
			Confidence:   0.0,
			SegmentIndex: s.segmentCount,
		}, nil, nil
	}

	text, confidence, err := s.transcribe(ctx, s.buffer)
	if err != nil {
		return nil, nil, fmt.Errorf("sarvam transcription: %w", err)
	}

	text = strings.TrimSpace(text)
	if text == "" {
		s.buffer = s.buffer[:0]
		return &domain.PartialResult{
			Type:         "partial",
			Text:         "",
			Confidence:   0.0,
			SegmentIndex: s.segmentCount,
		}, nil, nil
	}

	startMs := int64(s.segmentCount) * 3000
	endMs := startMs + int64(len(s.buffer))*1000/int64(bytesPerSecond)

	final := &domain.FinalResult{
		Type:         "final",
		Text:         text,
		StartMs:      startMs,
		EndMs:        endMs,
		Confidence:   confidence,
		SegmentIndex: s.segmentCount,
	}

	s.segmentCount++
	s.buffer = s.buffer[:0]

	return nil, final, nil
}

func (s *SarvamProvider) Reset() {
	s.buffer = s.buffer[:0]
	s.segmentCount = 0
}

func (s *SarvamProvider) transcribe(ctx context.Context, pcmData []byte) (string, float64, error) {
	wavData := pcmToWAV(pcmData, sampleRate, 1, bytesPerSample*8)

	reqBody := map[string]interface{}{
		"audio":         wavData,
		"language_code": s.language,
		"model":         s.model,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", 0, fmt.Errorf("marshaling request: %w", err)
	}

	url := s.baseURL + "/speech-to-text"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", 0, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("API-Subscription-Key", s.apiKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("calling sarvam API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", 0, fmt.Errorf("sarvam API error: status %d, body: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Transcript string  `json:"transcript"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", 0, fmt.Errorf("decoding response: %w", err)
	}

	conf := result.Confidence
	if conf == 0 {
		conf = 0.85
	}

	return result.Transcript, conf, nil
}
