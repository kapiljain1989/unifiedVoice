package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type AWSDiarizationProvider struct {
	apiKey     string
	region     string
	httpClient *http.Client
}

func NewAWSDiarizationProvider(apiKey, region string) *AWSDiarizationProvider {
	if region == "" {
		region = "us-east-1"
	}
	return &AWSDiarizationProvider{
		apiKey:  apiKey,
		region:  region,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

type awsSpeakerSegment struct {
	SpeakerLabel string `json:"speaker_label"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
}

type awsSpeakerLabels struct {
	Segments []awsSpeakerSegment `json:"segments"`
}

type awsResults struct {
	SpeakerLabels awsSpeakerLabels `json:"speaker_labels"`
}

type awsResponse struct {
	Results awsResults `json:"results"`
}

func (a *AWSDiarizationProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	if len(audioData) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	wavData := diarizePCMToWAV(audioData)

	url := fmt.Sprintf(
		"https://transcribe.%s.amazonaws.com/transcribe?show_speaker_labels=true",
		a.region,
	)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(wavData))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("x-api-key", a.apiKey)
	req.Header.Set("Content-Type", "audio/wav")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http post to aws transcribe: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("aws transcribe returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result awsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if len(result.Results.SpeakerLabels.Segments) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	segments := convertAWSSegmentsToSpeakerSegments(result.Results.SpeakerLabels.Segments)
	return segments, nil
}

func convertAWSSegmentsToSpeakerSegments(segments []awsSpeakerSegment) []domain.SpeakerSegment {
	result := []domain.SpeakerSegment{}

	for _, seg := range segments {
		startMs := parseAWSTime(seg.StartTime)
		endMs := parseAWSTime(seg.EndTime)

		result = append(result, domain.SpeakerSegment{
			SpeakerID:  seg.SpeakerLabel,
			StartMs:    startMs,
			EndMs:      endMs,
			Confidence: 1.0,
		})
	}

	return result
}

func parseAWSTime(timeStr string) int64 {
	val, err := strconv.ParseFloat(timeStr, 64)
	if err != nil {
		return 0
	}
	return int64(val * 1000)
}
