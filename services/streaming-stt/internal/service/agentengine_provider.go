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
	"time"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

const (
	aeBufferThreshold = bytesPerSecond * 3
)

type AgentEngineSTTProvider struct {
	baseURL      string
	httpClient   *http.Client
	buffer       []byte
	segmentCount int
	language     string
}

func NewAgentEngineSTTProvider(baseURL string) *AgentEngineSTTProvider {
	return &AgentEngineSTTProvider{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		buffer:     make([]byte, 0, aeBufferThreshold*2),
	}
}

func (p *AgentEngineSTTProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	p.language = language
	p.buffer = append(p.buffer, audioData...)

	if len(p.buffer) < aeBufferThreshold {
		bufferDuration := float64(len(p.buffer)) / float64(bytesPerSecond)
		return &domain.PartialResult{
			Type:         "partial",
			Text:         fmt.Sprintf("[%.1fs buffered...]", bufferDuration),
			Confidence:   0.0,
			SegmentIndex: p.segmentCount,
		}, nil, nil
	}

	wavData := aePcmToWAV(p.buffer, sampleRate, 1, bytesPerSample*8)

	text, err := p.transcribe(ctx, wavData, p.language)
	if err != nil {
		return nil, nil, fmt.Errorf("agent-engine transcription: %w", err)
	}

	if text == "" {
		p.buffer = p.buffer[:0]
		return &domain.PartialResult{
			Type:         "partial",
			Text:         "",
			Confidence:   0.0,
			SegmentIndex: p.segmentCount,
		}, nil, nil
	}

	startMs := int64(p.segmentCount) * 3000
	endMs := startMs + int64(len(p.buffer))*1000/int64(bytesPerSecond)

	final := &domain.FinalResult{
		Type:         "final",
		Text:         text,
		StartMs:      startMs,
		EndMs:        endMs,
		Confidence:   0.90,
		SegmentIndex: p.segmentCount,
	}

	p.segmentCount++
	p.buffer = p.buffer[:0]

	return nil, final, nil
}

func (p *AgentEngineSTTProvider) Reset() {
	p.buffer = p.buffer[:0]
	p.segmentCount = 0
	p.language = ""
}

func (p *AgentEngineSTTProvider) transcribe(ctx context.Context, wavData []byte, language string) (string, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", err
	}
	part.Write(wavData)

	_ = writer.WriteField("tenant_id", "default")
	if language != "" && language != "auto" {
		_ = writer.WriteField("language", language)
	}
	writer.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/internal/v1/stt/transcribe", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("calling agent-engine: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("agent-engine STT error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.Text, nil
}

func aePcmToWAV(pcmData []byte, sr, channels, bitsPerSample int) []byte {
	dataSize := len(pcmData)
	fileSize := 36 + dataSize

	buf := &bytes.Buffer{}
	buf.Grow(44 + dataSize)

	buf.WriteString("RIFF")
	_ = binary.Write(buf, binary.LittleEndian, uint32(fileSize))
	buf.WriteString("WAVE")

	buf.WriteString("fmt ")
	_ = binary.Write(buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(buf, binary.LittleEndian, uint16(channels))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sr))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sr*channels*bitsPerSample/8))
	_ = binary.Write(buf, binary.LittleEndian, uint16(channels*bitsPerSample/8))
	_ = binary.Write(buf, binary.LittleEndian, uint16(bitsPerSample))

	buf.WriteString("data")
	_ = binary.Write(buf, binary.LittleEndian, uint32(dataSize))
	buf.Write(pcmData)

	return buf.Bytes()
}
