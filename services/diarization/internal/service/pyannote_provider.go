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

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type PyannoteProvider struct {
	baseURL    string
	httpClient *http.Client
}

func NewPyannoteProvider(baseURL string) *PyannoteProvider {
	return &PyannoteProvider{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

type pyannoteResponse struct {
	Segments     []pyannoteSegment `json:"segments"`
	SpeakerCount int               `json:"speaker_count"`
	ProcessingMs int64             `json:"processing_ms"`
	Error        string            `json:"error,omitempty"`
}

type pyannoteSegment struct {
	SpeakerID  string  `json:"speaker_id"`
	StartMs    int64   `json:"start_ms"`
	EndMs      int64   `json:"end_ms"`
	Confidence float64 `json:"confidence"`
}

func (p *PyannoteProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	if len(audioData) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, fmt.Errorf("creating form file: %w", err)
	}
	if _, err := part.Write(audioData); err != nil {
		return nil, fmt.Errorf("writing audio: %w", err)
	}

	if expectedSpeakers > 0 {
		writer.WriteField("num_speakers", fmt.Sprintf("%d", expectedSpeakers))
	}
	writer.Close()

	url := p.baseURL + "/diarize"
	req, err := http.NewRequestWithContext(ctx, "POST", url, &body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http post to diarization worker: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("diarization worker returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result pyannoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	if result.Error != "" {
		return nil, fmt.Errorf("diarization worker error: %s", result.Error)
	}

	segments := make([]domain.SpeakerSegment, 0, len(result.Segments))
	for _, seg := range result.Segments {
		segments = append(segments, domain.SpeakerSegment{
			SpeakerID:  seg.SpeakerID,
			StartMs:    seg.StartMs,
			EndMs:      seg.EndMs,
			Confidence: seg.Confidence,
		})
	}

	return segments, nil
}
