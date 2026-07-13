package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type GoogleSpeechProvider struct {
	apiKey             string
	model              string
	httpClient         *http.Client
	buffer             []byte
	segmentCount       int
	totalBytesReceived int64
	language           string
}

func NewGoogleSpeechProvider(apiKey, model, language string) *GoogleSpeechProvider {
	if model == "" {
		model = "latest_long"
	}
	if language == "" {
		language = "en-US"
	}
	return &GoogleSpeechProvider{
		apiKey: apiKey,
		model:  model,
		language: language,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		buffer: make([]byte, 0, bufferThreshold*2),
	}
}

func (g *GoogleSpeechProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	if language != "" {
		g.language = language
	}
	g.buffer = append(g.buffer, audioData...)
	g.totalBytesReceived += int64(len(audioData))

	if len(g.buffer) < bufferThreshold {
		bufferDuration := float64(len(g.buffer)) / float64(bytesPerSecond)
		partial := &domain.PartialResult{
			Type:         "partial",
			Text:         fmt.Sprintf("[%.1fs buffered...]", bufferDuration),
			Confidence:   0.0,
			SegmentIndex: g.segmentCount,
		}
		return partial, nil, nil
	}

	text, confidence, err := g.transcribe(ctx, g.buffer)
	if err != nil {
		return nil, nil, fmt.Errorf("google speech transcription: %w", err)
	}

	text = strings.TrimSpace(text)
	if text == "" {
		g.buffer = g.buffer[:0]
		partial := &domain.PartialResult{
			Type:         "partial",
			Text:         "",
			Confidence:   0.0,
			SegmentIndex: g.segmentCount,
		}
		return partial, nil, nil
	}

	startMs := int64(g.segmentCount) * 3000
	endMs := startMs + int64(len(g.buffer))*1000/int64(bytesPerSecond)

	final := &domain.FinalResult{
		Type:         "final",
		Text:         text,
		StartMs:      startMs,
		EndMs:        endMs,
		Confidence:   confidence,
		SegmentIndex: g.segmentCount,
	}

	g.segmentCount++
	g.buffer = g.buffer[:0]

	return nil, final, nil
}

func (g *GoogleSpeechProvider) Reset() {
	g.buffer = g.buffer[:0]
	g.segmentCount = 0
	g.totalBytesReceived = 0
	g.language = ""
}

func (g *GoogleSpeechProvider) transcribe(ctx context.Context, pcmData []byte) (string, float64, error) {
	encodedAudio := base64.StdEncoding.EncodeToString(pcmData)

	reqBody := map[string]interface{}{
		"config": map[string]interface{}{
			"encoding":       "LINEAR16",
			"sampleRateHertz": sampleRate,
			"languageCode":   g.language,
			"model":          g.model,
		},
		"audio": map[string]string{
			"content": encodedAudio,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", 0, fmt.Errorf("marshaling request: %w", err)
	}

	url := fmt.Sprintf("https://speech.googleapis.com/v1/speech:recognize?key=%s", g.apiKey)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", 0, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("calling google speech API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", 0, fmt.Errorf("google speech API error: status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Results []struct {
			Alternatives []struct {
				Transcript string  `json:"transcript"`
				Confidence float64 `json:"confidence"`
			} `json:"alternatives"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", 0, fmt.Errorf("decoding response: %w", err)
	}

	if len(result.Results) == 0 || len(result.Results[0].Alternatives) == 0 {
		return "", 0, nil
	}

	alt := result.Results[0].Alternatives[0]
	return alt.Transcript, alt.Confidence, nil
}
