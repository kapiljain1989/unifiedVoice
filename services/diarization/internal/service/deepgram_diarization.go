package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

// diarizePCMToWAV converts raw PCM audio data to WAV format.
// Assumes 16-bit PCM, 16kHz mono.
func diarizePCMToWAV(pcmData []byte) []byte {
	const (
		sampleRate    = 16000
		numChannels   = 1
		bitsPerSample = 16
		byteRate      = sampleRate * numChannels * bitsPerSample / 8
		blockAlign    = numChannels * bitsPerSample / 8
	)

	subchunk2Size := len(pcmData)
	chunkSize := 36 + subchunk2Size

	wav := new(bytes.Buffer)

	// RIFF header
	wav.WriteString("RIFF")
	binary.Write(wav, binary.LittleEndian, int32(chunkSize))
	wav.WriteString("WAVE")

	// fmt subchunk
	wav.WriteString("fmt ")
	binary.Write(wav, binary.LittleEndian, int32(16))                    // subchunk1Size
	binary.Write(wav, binary.LittleEndian, int16(1))                     // audioFormat (PCM)
	binary.Write(wav, binary.LittleEndian, int16(numChannels))           // numChannels
	binary.Write(wav, binary.LittleEndian, int32(sampleRate))            // sampleRate
	binary.Write(wav, binary.LittleEndian, int32(byteRate))              // byteRate
	binary.Write(wav, binary.LittleEndian, int16(blockAlign))            // blockAlign
	binary.Write(wav, binary.LittleEndian, int16(bitsPerSample))         // bitsPerSample

	// data subchunk
	wav.WriteString("data")
	binary.Write(wav, binary.LittleEndian, int32(subchunk2Size))
	wav.Write(pcmData)

	return wav.Bytes()
}

type DeepgramDiarizationProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewDeepgramDiarizationProvider(apiKey, baseURL string) *DeepgramDiarizationProvider {
	if baseURL == "" {
		baseURL = "https://api.deepgram.com"
	}
	return &DeepgramDiarizationProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

type deepgramWord struct {
	Speaker    int     `json:"speaker"`
	Start      float64 `json:"start"`
	End        float64 `json:"end"`
	Confidence float64 `json:"confidence"`
	Word       string  `json:"word"`
}

type deepgramAlternative struct {
	Words []deepgramWord `json:"words"`
}

type deepgramChannel struct {
	Alternatives []deepgramAlternative `json:"alternatives"`
}

type deepgramResults struct {
	Channels []deepgramChannel `json:"channels"`
}

type deepgramResponse struct {
	Results deepgramResults `json:"results"`
}

func (d *DeepgramDiarizationProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	if len(audioData) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	wavData := diarizePCMToWAV(audioData)

	url := d.baseURL + "/v1/listen?diarize=true&punctuate=true&model=nova-2"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(wavData))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+d.apiKey)
	req.Header.Set("Content-Type", "audio/wav")

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http post to deepgram: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("deepgram returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result deepgramResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if len(result.Results.Channels) == 0 || len(result.Results.Channels[0].Alternatives) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	words := result.Results.Channels[0].Alternatives[0].Words
	if len(words) == 0 {
		return []domain.SpeakerSegment{}, nil
	}

	// Group consecutive words by speaker
	segments := groupWordsBySpaker(words)
	return segments, nil
}

func groupWordsBySpaker(words []deepgramWord) []domain.SpeakerSegment {
	if len(words) == 0 {
		return []domain.SpeakerSegment{}
	}

	segments := []domain.SpeakerSegment{}
	currentSpeaker := words[0].Speaker
	startMs := int64(words[0].Start * 1000)
	endMs := int64(words[0].End * 1000)
	confidenceSum := words[0].Confidence
	count := 1

	for i := 1; i < len(words); i++ {
		if words[i].Speaker == currentSpeaker {
			endMs = int64(words[i].End * 1000)
			confidenceSum += words[i].Confidence
			count++
		} else {
			segments = append(segments, domain.SpeakerSegment{
				SpeakerID:  fmt.Sprintf("Speaker_%d", currentSpeaker+1),
				StartMs:    startMs,
				EndMs:      endMs,
				Confidence: confidenceSum / float64(count),
			})
			currentSpeaker = words[i].Speaker
			startMs = int64(words[i].Start * 1000)
			endMs = int64(words[i].End * 1000)
			confidenceSum = words[i].Confidence
			count = 1
		}
	}

	// Append final segment
	segments = append(segments, domain.SpeakerSegment{
		SpeakerID:  fmt.Sprintf("Speaker_%d", currentSpeaker+1),
		StartMs:    startMs,
		EndMs:      endMs,
		Confidence: confidenceSum / float64(count),
	})

	return segments
}
