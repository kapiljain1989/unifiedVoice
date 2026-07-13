package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type GoogleDiarizationProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewGoogleDiarizationProvider(apiKey, baseURL string) *GoogleDiarizationProvider {
	if baseURL == "" {
		baseURL = "https://speech.googleapis.com"
	}
	return &GoogleDiarizationProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

type googleDiarizationConfig struct {
	EnableSpeakerDiarization bool `json:"enableSpeakerDiarization"`
	MinSpeakerCount          int  `json:"minSpeakerCount"`
	MaxSpeakerCount          int  `json:"maxSpeakerCount"`
}

type googleConfig struct {
	Encoding              string                   `json:"encoding"`
	SampleRateHertz       int                      `json:"sampleRateHertz"`
	DiarizationConfig     googleDiarizationConfig  `json:"diarizationConfig"`
	LanguageCode          string                   `json:"languageCode"`
	EnableAutomaticPunctu bool                     `json:"enableAutomaticPunctuation"`
}

type googleAudio struct {
	Content string `json:"content"`
}

type googleRequest struct {
	Config googleConfig `json:"config"`
	Audio  googleAudio  `json:"audio"`
}

type googleWord struct {
	Word       string  `json:"word"`
	StartTime  string  `json:"startTime"`
	EndTime    string  `json:"endTime"`
	Confidence float64 `json:"confidence"`
	SpeakerTag int     `json:"speakerTag"`
}

type googleAlternative struct {
	Words []googleWord `json:"words"`
}

type googleResult struct {
	Alternatives []googleAlternative `json:"alternatives"`
}

type googleResponse struct {
	Results []googleResult `json:"results"`
}

func (g *GoogleDiarizationProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	if len(audioData) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	wavData := diarizePCMToWAV(audioData)
	encodedAudio := base64.StdEncoding.EncodeToString(wavData)

	maxSpeakers := expectedSpeakers
	if maxSpeakers <= 0 {
		maxSpeakers = 10
	}

	req := googleRequest{
		Config: googleConfig{
			Encoding:        "LINEAR16",
			SampleRateHertz: 16000,
			LanguageCode:    "en-US",
			DiarizationConfig: googleDiarizationConfig{
				EnableSpeakerDiarization: true,
				MinSpeakerCount:          2,
				MaxSpeakerCount:          maxSpeakers,
			},
			EnableAutomaticPunctu: true,
		},
		Audio: googleAudio{
			Content: encodedAudio,
		},
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	url := g.baseURL + "/v1/speech:recognize?key=" + g.apiKey
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http post to google speech: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("google speech returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result googleResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if len(result.Results) == 0 || len(result.Results[len(result.Results)-1].Alternatives) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	words := result.Results[len(result.Results)-1].Alternatives[0].Words
	if len(words) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	// Group consecutive words by speaker tag
	segments := groupGoogleWordsBySpeker(words)
	return segments, nil
}

func groupGoogleWordsBySpeker(words []googleWord) []domain.SpeakerSegment {
	if len(words) == 0 {
		return []domain.SpeakerSegment{}
	}

	segments := []domain.SpeakerSegment{}
	currentSpeaker := words[0].SpeakerTag
	startMs := parseGoogleTime(words[0].StartTime)
	endMs := parseGoogleTime(words[0].EndTime)
	confidenceSum := words[0].Confidence
	count := 1

	for i := 1; i < len(words); i++ {
		if words[i].SpeakerTag == currentSpeaker {
			endMs = parseGoogleTime(words[i].EndTime)
			confidenceSum += words[i].Confidence
			count++
		} else {
			segments = append(segments, domain.SpeakerSegment{
				SpeakerID:  fmt.Sprintf("Speaker_%d", currentSpeaker),
				StartMs:    startMs,
				EndMs:      endMs,
				Confidence: confidenceSum / float64(count),
			})
			currentSpeaker = words[i].SpeakerTag
			startMs = parseGoogleTime(words[i].StartTime)
			endMs = parseGoogleTime(words[i].EndTime)
			confidenceSum = words[i].Confidence
			count = 1
		}
	}

	// Append final segment
	segments = append(segments, domain.SpeakerSegment{
		SpeakerID:  fmt.Sprintf("Speaker_%d", currentSpeaker),
		StartMs:    startMs,
		EndMs:      endMs,
		Confidence: confidenceSum / float64(count),
	})

	return segments
}

// parseGoogleTime converts Google's time format (e.g., "1.5s") to milliseconds
func parseGoogleTime(timeStr string) int64 {
	var seconds float64
	fmt.Sscanf(timeStr, "%fs", &seconds)
	return int64(seconds * 1000)
}
