package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type AzureDiarizationProvider struct {
	apiKey     string
	region     string
	httpClient *http.Client
}

func NewAzureDiarizationProvider(apiKey, region string) *AzureDiarizationProvider {
	if region == "" {
		region = "eastus"
	}
	return &AzureDiarizationProvider{
		apiKey: apiKey,
		region: region,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

type azureWord struct {
	Word     string `json:"Word"`
	Offset   int64  `json:"Offset"`
	Duration int64  `json:"Duration"`
}

type azureNBest struct {
	Words []azureWord `json:"Words"`
}

type azureResponse struct {
	RecognitionStatus string      `json:"RecognitionStatus"`
	NBest             []azureNBest `json:"NBest"`
}

func (a *AzureDiarizationProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	if len(audioData) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	wavData := diarizePCMToWAV(audioData)

	url := fmt.Sprintf(
		"https://%s.stt.speech.microsoft.com/speech/recognition/conversation/cognitiveservices/v1?language=en-US&format=detailed",
		a.region,
	)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(wavData))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Ocp-Apim-Subscription-Key", a.apiKey)
	req.Header.Set("Content-Type", "audio/wav")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http post to azure speech: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("azure speech returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result azureResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if len(result.NBest) == 0 || len(result.NBest[0].Words) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	words := result.NBest[0].Words
	if len(words) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	// Convert offset/duration (100ns ticks) to segments
	segments := convertAzureWordsToSegments(words)
	return segments, nil
}

func convertAzureWordsToSegments(words []azureWord) []domain.SpeakerSegment {
	if len(words) == 0 {
		return []domain.SpeakerSegment{}
	}

	// Azure conversation mode provides speaker info; for now, treat each word as Speaker_1
	// In a real scenario with speaker labels, we would group by speaker
	segments := []domain.SpeakerSegment{}

	for _, word := range words {
		startMs := word.Offset / 10000 // Convert 100ns ticks to ms
		endMs := (word.Offset + word.Duration) / 10000

		segments = append(segments, domain.SpeakerSegment{
			SpeakerID:  "Speaker_1",
			StartMs:    startMs,
			EndMs:      endMs,
			Confidence: 1.0,
		})
	}

	// Merge consecutive segments from same speaker
	if len(segments) == 0 {
		return segments
	}

	merged := []domain.SpeakerSegment{segments[0]}
	for i := 1; i < len(segments); i++ {
		if segments[i].SpeakerID == merged[len(merged)-1].SpeakerID {
			merged[len(merged)-1].EndMs = segments[i].EndMs
		} else {
			merged = append(merged, segments[i])
		}
	}

	return merged
}
