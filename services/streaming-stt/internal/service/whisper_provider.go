package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

const (
	sampleRate       = 16000
	bytesPerSample   = 2
	bytesPerSecond   = sampleRate * bytesPerSample
	bufferThreshold  = bytesPerSecond * 3 // 3 seconds of audio
)

type WhisperProvider struct {
	baseURL            string
	model              string
	httpClient         *http.Client
	buffer             []byte
	segmentCount       int
	totalBytesReceived int64
	language           string
	detectedLanguage   string
}

func NewWhisperProvider(baseURL, model string) *WhisperProvider {
	if model == "" {
		model = "Systran/faster-whisper-base"
	}
	return &WhisperProvider{
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		buffer: make([]byte, 0, bufferThreshold*2),
	}
}

func (w *WhisperProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	w.language = language
	w.buffer = append(w.buffer, audioData...)
	w.totalBytesReceived += int64(len(audioData))

	if len(w.buffer) < bufferThreshold {
		bufferDuration := float64(len(w.buffer)) / float64(bytesPerSecond)
		partial := &domain.PartialResult{
			Type:         "partial",
			Text:         fmt.Sprintf("[%.1fs buffered...]", bufferDuration),
			Confidence:   0.0,
			SegmentIndex: w.segmentCount,
		}
		return partial, nil, nil
	}

	text, err := w.transcribe(ctx, w.buffer)
	if err != nil {
		return nil, nil, fmt.Errorf("whisper transcription: %w", err)
	}

	text = strings.TrimSpace(text)
	if text == "" {
		w.buffer = w.buffer[:0]
		partial := &domain.PartialResult{
			Type:         "partial",
			Text:         "",
			Confidence:   0.0,
			SegmentIndex: w.segmentCount,
		}
		return partial, nil, nil
	}

	startMs := int64(w.segmentCount) * 3000
	endMs := startMs + int64(len(w.buffer))*1000/int64(bytesPerSecond)

	final := &domain.FinalResult{
		Type:         "final",
		Text:         text,
		StartMs:      startMs,
		EndMs:        endMs,
		Confidence:   0.90,
		SegmentIndex: w.segmentCount,
	}

	w.segmentCount++
	w.buffer = w.buffer[:0]

	return nil, final, nil
}

func (w *WhisperProvider) Reset() {
	w.buffer = w.buffer[:0]
	w.segmentCount = 0
	w.totalBytesReceived = 0
	w.language = ""
	w.detectedLanguage = ""
}

func (w *WhisperProvider) effectiveLanguage() string {
	if w.detectedLanguage != "" {
		return w.detectedLanguage
	}
	return w.language
}

func (w *WhisperProvider) transcribe(ctx context.Context, pcmData []byte) (string, error) {
	wavData := pcmToWAV(pcmData, sampleRate, 1, bytesPerSample*8)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", fmt.Errorf("creating form file: %w", err)
	}
	if _, err := part.Write(wavData); err != nil {
		return "", fmt.Errorf("writing audio data: %w", err)
	}

	_ = writer.WriteField("model", w.model)

	lang := w.effectiveLanguage()
	needDetect := (lang == "" || lang == "auto") && w.detectedLanguage == ""

	if needDetect {
		_ = writer.WriteField("response_format", "verbose_json")
	} else {
		_ = writer.WriteField("response_format", "json")
	}

	if lang != "" && lang != "auto" {
		_ = writer.WriteField("language", lang)
	}

	writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", w.baseURL+"/v1/audio/transcriptions", body)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("calling whisper API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("whisper API error: status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Text     string `json:"text"`
		Language string `json:"language"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decoding response: %w", err)
	}

	if needDetect && result.Language != "" {
		w.detectedLanguage = result.Language
	}

	return result.Text, nil
}

func pcmToWAV(pcmData []byte, sampleRate, channels, bitsPerSample int) []byte {
	dataSize := len(pcmData)
	fileSize := 36 + dataSize

	buf := &bytes.Buffer{}
	buf.Grow(44 + dataSize)

	buf.WriteString("RIFF")
	_ = binary.Write(buf, binary.LittleEndian, uint32(fileSize))
	buf.WriteString("WAVE")

	buf.WriteString("fmt ")
	_ = binary.Write(buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(buf, binary.LittleEndian, uint16(1)) // PCM
	_ = binary.Write(buf, binary.LittleEndian, uint16(channels))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sampleRate*channels*bitsPerSample/8))
	_ = binary.Write(buf, binary.LittleEndian, uint16(channels*bitsPerSample/8))
	_ = binary.Write(buf, binary.LittleEndian, uint16(bitsPerSample))

	buf.WriteString("data")
	_ = binary.Write(buf, binary.LittleEndian, uint32(dataSize))
	buf.Write(pcmData)

	return buf.Bytes()
}
