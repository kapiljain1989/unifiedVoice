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

type AWSTranscribeProvider struct {
	accessKey    string
	region       string
	language     string
	model        string
	baseURL      string
	httpClient   *http.Client
	buffer       []byte
	segmentCount int
}

func NewAWSTranscribeProvider(apiKey, region, language, model string) *AWSTranscribeProvider {
	if region == "" {
		region = "us-east-1"
	}
	if language == "" {
		language = "en-US"
	}
	if model == "" {
		model = "general"
	}
	return &AWSTranscribeProvider{
		accessKey: apiKey,
		region:    region,
		language:  language,
		model:     model,
		baseURL:   fmt.Sprintf("https://transcribe.%s.amazonaws.com", region),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		buffer: make([]byte, 0, bufferThreshold*2),
	}
}

func (a *AWSTranscribeProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	if language != "" {
		a.language = language
	}
	a.buffer = append(a.buffer, audioData...)

	if len(a.buffer) < bufferThreshold {
		bufferDuration := float64(len(a.buffer)) / float64(bytesPerSecond)
		partial := &domain.PartialResult{
			Type:         "partial",
			Text:         fmt.Sprintf("[%.1fs buffered...]", bufferDuration),
			Confidence:   0.0,
			SegmentIndex: a.segmentCount,
		}
		return partial, nil, nil
	}

	text, confidence, err := a.transcribe(ctx, a.buffer)
	if err != nil {
		return nil, nil, fmt.Errorf("aws transcribe: %w", err)
	}

	text = strings.TrimSpace(text)
	if text == "" {
		a.buffer = a.buffer[:0]
		partial := &domain.PartialResult{
			Type:         "partial",
			Text:         "",
			Confidence:   0.0,
			SegmentIndex: a.segmentCount,
		}
		return partial, nil, nil
	}

	startMs := int64(a.segmentCount) * 3000
	endMs := startMs + int64(len(a.buffer))*1000/int64(bytesPerSecond)

	final := &domain.FinalResult{
		Type:         "final",
		Text:         text,
		StartMs:      startMs,
		EndMs:        endMs,
		Confidence:   confidence,
		SegmentIndex: a.segmentCount,
	}

	a.segmentCount++
	a.buffer = a.buffer[:0]

	return nil, final, nil
}

func (a *AWSTranscribeProvider) Reset() {
	a.buffer = a.buffer[:0]
	a.segmentCount = 0
}

func (a *AWSTranscribeProvider) transcribe(ctx context.Context, pcmData []byte) (string, float64, error) {
	wavData := pcmToWAV(pcmData, sampleRate, 1, bytesPerSample*8)

	url := fmt.Sprintf("%s/transcribe", a.baseURL)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(wavData))
	if err != nil {
		return "", 0, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "audio/wav")
	req.Header.Set("x-api-key", a.accessKey)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("calling aws transcribe API: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("aws transcribe API error: status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Transcript string  `json:"transcript"`
		Confidence float64 `json:"confidence"`
		Results    struct {
			Transcripts []struct {
				Transcript string  `json:"transcript"`
				Confidence float64 `json:"confidence"`
			} `json:"transcripts"`
		} `json:"results"`
	}
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return "", 0, fmt.Errorf("decoding response: %w", err)
	}

	transcript := result.Transcript
	confidence := result.Confidence

	if transcript == "" && len(result.Results.Transcripts) > 0 {
		transcript = result.Results.Transcripts[0].Transcript
		confidence = result.Results.Transcripts[0].Confidence
	}

	if confidence == 0 {
		confidence = 0.9
	}

	return transcript, confidence, nil
}
