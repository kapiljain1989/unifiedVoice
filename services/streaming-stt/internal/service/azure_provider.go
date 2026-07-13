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

type AzureProvider struct {
	apiKey       string
	region       string
	language     string
	httpClient   *http.Client
	buffer       []byte
	segmentCount int
}

func NewAzureProvider(apiKey, region, language string) *AzureProvider {
	if region == "" {
		region = "eastus"
	}
	if language == "" {
		language = "en-US"
	}
	return &AzureProvider{
		apiKey:   apiKey,
		region:   region,
		language: language,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		buffer: make([]byte, 0, bufferThreshold*2),
	}
}

func (a *AzureProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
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
		return nil, nil, fmt.Errorf("azure transcription: %w", err)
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

func (a *AzureProvider) Reset() {
	a.buffer = a.buffer[:0]
	a.segmentCount = 0
}

func (a *AzureProvider) transcribe(ctx context.Context, pcmData []byte) (string, float64, error) {
	wavData := pcmToWAV(pcmData, sampleRate, 1, bytesPerSample*8)

	url := fmt.Sprintf("https://%s.stt.speech.microsoft.com/speech/recognition/conversation/cognitiveservices/v1?language=%s&format=detailed",
		a.region, a.language)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(wavData))
	if err != nil {
		return "", 0, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Ocp-Apim-Subscription-Key", a.apiKey)
	req.Header.Set("Content-Type", "audio/wav")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("calling azure API: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("azure API error: status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		DisplayText string `json:"DisplayText"`
		NBest       []struct {
			Confidence float64 `json:"Confidence"`
		} `json:"NBest"`
	}
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return "", 0, fmt.Errorf("decoding response: %w", err)
	}

	confidence := 0.9
	if len(result.NBest) > 0 {
		confidence = result.NBest[0].Confidence
	}

	return result.DisplayText, confidence, nil
}
