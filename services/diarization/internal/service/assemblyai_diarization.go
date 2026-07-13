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

type AssemblyAIDiarizationProvider struct {
	apiKey     string
	httpClient *http.Client
}

func NewAssemblyAIDiarizationProvider(apiKey string) *AssemblyAIDiarizationProvider {
	return &AssemblyAIDiarizationProvider{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

type assemblyAIUploadResponse struct {
	UploadURL string `json:"upload_url"`
}

type assemblyAITranscriptRequest struct {
	AudioURL      string `json:"audio_url"`
	SpeakerLabels bool   `json:"speaker_labels"`
}

type assemblyAIUtterance struct {
	Speaker    string  `json:"speaker"`
	Start      int64   `json:"start"`
	End        int64   `json:"end"`
	Confidence float64 `json:"confidence"`
	Text       string  `json:"text"`
}

type assemblyAITranscriptResponse struct {
	ID         string                `json:"id"`
	Status     string                `json:"status"`
	Utterances []assemblyAIUtterance `json:"utterances"`
}

func (a *AssemblyAIDiarizationProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	if len(audioData) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	// Step 1: Upload audio
	uploadURL, err := a.uploadAudio(ctx, audioData)
	if err != nil {
		return nil, fmt.Errorf("uploading audio: %w", err)
	}

	// Step 2: Request transcription
	jobID, err := a.requestTranscription(ctx, uploadURL)
	if err != nil {
		return nil, fmt.Errorf("requesting transcription: %w", err)
	}

	// Step 3: Poll for completion
	transcript, err := a.pollForCompletion(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("polling for completion: %w", err)
	}

	if len(transcript.Utterances) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	segments := convertAssemblyAIUtterances(transcript.Utterances)
	return segments, nil
}

func (a *AssemblyAIDiarizationProvider) uploadAudio(ctx context.Context, audioData []byte) (string, error) {
	wavData := diarizePCMToWAV(audioData)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.assemblyai.com/v2/upload", bytes.NewReader(wavData))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", a.apiKey)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http post to assemblyai upload: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("assemblyai upload returned %d: %s", resp.StatusCode, string(respBody))
	}

	var uploadResp assemblyAIUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
		return "", fmt.Errorf("decoding upload response: %w", err)
	}

	return uploadResp.UploadURL, nil
}

func (a *AssemblyAIDiarizationProvider) requestTranscription(ctx context.Context, audioURL string) (string, error) {
	transcriptReq := assemblyAITranscriptRequest{
		AudioURL:      audioURL,
		SpeakerLabels: true,
	}

	reqBody, err := json.Marshal(transcriptReq)
	if err != nil {
		return "", fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.assemblyai.com/v2/transcript", bytes.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", a.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http post to assemblyai transcript: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("assemblyai transcript returned %d: %s", resp.StatusCode, string(respBody))
	}

	var transcriptResp assemblyAITranscriptResponse
	if err := json.NewDecoder(resp.Body).Decode(&transcriptResp); err != nil {
		return "", fmt.Errorf("decoding transcript response: %w", err)
	}

	return transcriptResp.ID, nil
}

func (a *AssemblyAIDiarizationProvider) pollForCompletion(ctx context.Context, jobID string) (*assemblyAITranscriptResponse, error) {
	pollInterval := 3 * time.Second
	maxWait := 5 * time.Minute
	deadline := time.Now().Add(maxWait)

	for {
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("polling timeout after %v", maxWait)
		}

		url := fmt.Sprintf("https://api.assemblyai.com/v2/transcript/%s", jobID)
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}

		req.Header.Set("Authorization", a.apiKey)

		resp, err := a.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("http get to assemblyai: %w", err)
		}

		var transcript assemblyAITranscriptResponse
		err = json.NewDecoder(resp.Body).Decode(&transcript)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("decoding response: %w", err)
		}

		if transcript.Status == "completed" {
			return &transcript, nil
		}

		if transcript.Status == "error" {
			return nil, fmt.Errorf("transcription failed")
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}

func convertAssemblyAIUtterances(utterances []assemblyAIUtterance) []domain.SpeakerSegment {
	speakerMap := make(map[string]int)
	speakerCount := 0
	segments := []domain.SpeakerSegment{}

	for _, utt := range utterances {
		speakerID := utt.Speaker

		if _, exists := speakerMap[speakerID]; !exists {
			speakerCount++
			speakerMap[speakerID] = speakerCount
		}

		segments = append(segments, domain.SpeakerSegment{
			SpeakerID:  fmt.Sprintf("Speaker_%d", speakerMap[speakerID]),
			StartMs:    utt.Start,
			EndMs:      utt.End,
			Confidence: utt.Confidence,
		})
	}

	return segments
}
