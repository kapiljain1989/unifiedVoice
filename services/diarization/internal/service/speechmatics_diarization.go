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

type SpeechmaticsDiarizationProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewSpeechmaticsDiarizationProvider(apiKey, baseURL string) *SpeechmaticsDiarizationProvider {
	if baseURL == "" {
		baseURL = "https://asr.api.speechmatics.com"
	}
	return &SpeechmaticsDiarizationProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

type speechmaticsTranscriptionConfig struct {
	Language    string `json:"language"`
	Diarization string `json:"diarization"`
}

type speechmaticsOutputConfig struct {
	ContentType string `json:"content_type"`
}

type speechmaticsJobConfig struct {
	Type                  string                          `json:"type"`
	TranscriptionConfig   speechmaticsTranscriptionConfig `json:"transcription_config"`
	OutputConfig          speechmaticsOutputConfig        `json:"output_config"`
}

type speechmaticsJobResponse struct {
	ID string `json:"id"`
}

type speechmaticsWord struct {
	Word       string  `json:"word"`
	StartTime  float64 `json:"start_time"`
	EndTime    float64 `json:"end_time"`
	Confidence float64 `json:"confidence"`
	Speaker    string  `json:"speaker"`
}

type speechmaticsAlternative struct {
	Words      []speechmaticsWord `json:"words"`
	Confidence float64            `json:"confidence"`
	Speaker    string             `json:"speaker"`
}

type speechmaticsResult struct {
	Alternatives []speechmaticsAlternative `json:"alternatives"`
	StartTime    float64                   `json:"start_time"`
	EndTime      float64                   `json:"end_time"`
}

type speechmaticsTranscriptResponse struct {
	Results []speechmaticsResult `json:"results"`
}

type speechmaticsStatusResponse struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Duration int    `json:"duration"`
}

func (s *SpeechmaticsDiarizationProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	if len(audioData) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	// Step 1: Submit job
	jobID, err := s.submitJob(ctx, audioData)
	if err != nil {
		return nil, fmt.Errorf("submitting job: %w", err)
	}

	// Step 2: Poll for completion
	transcript, err := s.pollForCompletion(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("polling for completion: %w", err)
	}

	if len(transcript.Results) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	segments := convertSpeechmaticsResults(transcript.Results)
	return segments, nil
}

func (s *SpeechmaticsDiarizationProvider) submitJob(ctx context.Context, audioData []byte) (string, error) {
	wavData := diarizePCMToWAV(audioData)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	// Write config
	configData := speechmaticsJobConfig{
		Type: "transcription",
		TranscriptionConfig: speechmaticsTranscriptionConfig{
			Language:    "en",
			Diarization: "speaker",
		},
		OutputConfig: speechmaticsOutputConfig{
			ContentType: "application/json",
		},
	}

	configBytes, err := json.Marshal(configData)
	if err != nil {
		return "", fmt.Errorf("marshaling config: %w", err)
	}

	configPart, err := writer.CreateFormField("config")
	if err != nil {
		return "", fmt.Errorf("creating config part: %w", err)
	}
	if _, err := configPart.Write(configBytes); err != nil {
		return "", fmt.Errorf("writing config: %w", err)
	}

	// Write audio file
	audioPart, err := writer.CreateFormFile("data_file", "audio.wav")
	if err != nil {
		return "", fmt.Errorf("creating audio part: %w", err)
	}
	if _, err := audioPart.Write(wavData); err != nil {
		return "", fmt.Errorf("writing audio: %w", err)
	}

	writer.Close()

	url := s.baseURL + "/v2/jobs"
	req, err := http.NewRequestWithContext(ctx, "POST", url, &body)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http post to speechmatics: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("speechmatics returned %d: %s", resp.StatusCode, string(respBody))
	}

	var jobResp speechmaticsJobResponse
	if err := json.NewDecoder(resp.Body).Decode(&jobResp); err != nil {
		return "", fmt.Errorf("decoding response: %w", err)
	}

	return jobResp.ID, nil
}

func (s *SpeechmaticsDiarizationProvider) pollForCompletion(ctx context.Context, jobID string) (*speechmaticsTranscriptResponse, error) {
	pollInterval := 3 * time.Second
	maxWait := 5 * time.Minute
	deadline := time.Now().Add(maxWait)

	for {
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("polling timeout after %v", maxWait)
		}

		url := fmt.Sprintf("%s/v2/jobs/%s/transcript", s.baseURL, jobID)
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}

		req.Header.Set("Authorization", "Bearer " + s.apiKey)

		resp, err := s.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("http get to speechmatics: %w", err)
		}

		if resp.StatusCode == http.StatusOK {
			var transcript speechmaticsTranscriptResponse
			err := json.NewDecoder(resp.Body).Decode(&transcript)
			resp.Body.Close()
			if err != nil {
				return nil, fmt.Errorf("decoding response: %w", err)
			}
			return &transcript, nil
		}

		resp.Body.Close()

		// If not ready yet, check status
		statusURL := fmt.Sprintf("%s/v2/jobs/%s", s.baseURL, jobID)
		statusReq, err := http.NewRequestWithContext(ctx, "GET", statusURL, nil)
		if err != nil {
			return nil, fmt.Errorf("creating status request: %w", err)
		}

		statusReq.Header.Set("Authorization", "Bearer " + s.apiKey)

		statusResp, err := s.httpClient.Do(statusReq)
		if err != nil {
			return nil, fmt.Errorf("http get status: %w", err)
		}

		var status speechmaticsStatusResponse
		err = json.NewDecoder(statusResp.Body).Decode(&status)
		statusResp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("decoding status: %w", err)
		}

		if status.Status == "error" {
			return nil, fmt.Errorf("job failed")
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}

func convertSpeechmaticsResults(results []speechmaticsResult) []domain.SpeakerSegment {
	segments := []domain.SpeakerSegment{}
	speakerMap := make(map[string]int)
	speakerCount := 0

	for _, result := range results {
		if len(result.Alternatives) == 0 {
			continue
		}

		alt := result.Alternatives[0]
		speakerID := alt.Speaker

		if _, exists := speakerMap[speakerID]; !exists {
			speakerCount++
			speakerMap[speakerID] = speakerCount
		}

		startMs := int64(result.StartTime * 1000)
		endMs := int64(result.EndTime * 1000)

		segments = append(segments, domain.SpeakerSegment{
			SpeakerID:  fmt.Sprintf("Speaker_%d", speakerMap[speakerID]),
			StartMs:    startMs,
			EndMs:      endMs,
			Confidence: alt.Confidence,
		})
	}

	return segments
}
