package provider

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
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

type openAISTTHandle struct {
	id              string
	buf             *bytes.Buffer
	mu              sync.Mutex
	startedAt       time.Time
	sampleRate      int
	language        string
	hasSpeech       bool
	silentChunks    int
	lastChunkSpeech bool
}

func (h *openAISTTHandle) ID() string { return h.id }

type OpenAISTTProvider struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
	logger  *zap.Logger
	counter atomic.Int64
}

func NewOpenAISTTProvider(apiKey, baseURL, model string) STTStreamingProvider {
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	if model == "" {
		model = "whisper-1"
	}
	return &OpenAISTTProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 30 * time.Second},
		logger:  observability.Logger().Named("stt-openai"),
	}
}

func (p *OpenAISTTProvider) StartStream(_ context.Context, language string, sampleRate int) (STTStreamHandle, error) {
	id := fmt.Sprintf("stt-%d", p.counter.Add(1))
	return &openAISTTHandle{
		id:         id,
		buf:        &bytes.Buffer{},
		startedAt:  time.Now(),
		sampleRate: sampleRate,
		language:   language,
	}, nil
}

func (p *OpenAISTTProvider) SendAudio(ctx context.Context, handle STTStreamHandle, chunk []byte) (*STTPartialResult, *STTFinalResult, error) {
	h, ok := handle.(*openAISTTHandle)
	if !ok {
		return nil, nil, fmt.Errorf("invalid handle type")
	}

	isSpeech := detectSpeech(chunk)

	h.mu.Lock()
	h.buf.Write(chunk)
	bufLen := h.buf.Len()

	if isSpeech {
		h.hasSpeech = true
		h.silentChunks = 0
		h.lastChunkSpeech = true
	} else if h.hasSpeech {
		h.silentChunks++
	}

	silenceThreshold := 15
	shouldTranscribe := h.hasSpeech && h.silentChunks >= silenceThreshold
	h.mu.Unlock()

	if shouldTranscribe {
		h.mu.Lock()
		audioData := make([]byte, h.buf.Len())
		copy(audioData, h.buf.Bytes())
		h.buf.Reset()
		h.hasSpeech = false
		h.silentChunks = 0
		h.lastChunkSpeech = false
		h.mu.Unlock()

		result, err := p.transcribe(ctx, audioData, h.language)
		if err != nil {
			p.logger.Error("transcription failed", zap.Error(err))
			return nil, nil, nil
		}
		if result.Text == "" {
			return nil, nil, nil
		}
		return nil, result, nil
	}

	bytesPerSecond := h.sampleRate * 2
	if h.hasSpeech && bufLen >= bytesPerSecond {
		return &STTPartialResult{Text: "(listening...)", Confidence: 0.5}, nil, nil
	}

	return nil, nil, nil
}

func detectSpeech(chunk []byte) bool {
	if len(chunk) < 2 {
		return false
	}
	var sumSquared int64
	samples := len(chunk) / 2
	for i := 0; i < len(chunk)-1; i += 2 {
		sample := int16(chunk[i]) | int16(chunk[i+1])<<8
		sumSquared += int64(sample) * int64(sample)
	}
	rms := sumSquared / int64(samples)
	return rms > 500000
}

func (p *OpenAISTTProvider) EndStream(ctx context.Context, handle STTStreamHandle) (*STTFinalResult, error) {
	h, ok := handle.(*openAISTTHandle)
	if !ok {
		return nil, fmt.Errorf("invalid handle type")
	}

	h.mu.Lock()
	audioData := h.buf.Bytes()
	h.mu.Unlock()

	if len(audioData) == 0 {
		return &STTFinalResult{Text: "", Confidence: 0}, nil
	}

	result, err := p.transcribe(ctx, audioData, h.language)
	if err != nil {
		return nil, err
	}

	result.DurationMs = time.Since(h.startedAt).Milliseconds()
	return result, nil
}

func (p *OpenAISTTProvider) Close(handle STTStreamHandle) error {
	h, ok := handle.(*openAISTTHandle)
	if !ok {
		return fmt.Errorf("invalid handle type")
	}
	h.mu.Lock()
	h.buf.Reset()
	h.mu.Unlock()
	return nil
}

func (p *OpenAISTTProvider) transcribe(ctx context.Context, audioData []byte, language string) (*STTFinalResult, error) {
	wavData := pcmToWAV(audioData, 16000, 1, 16)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, fmt.Errorf("creating form file: %w", err)
	}
	if _, err := part.Write(wavData); err != nil {
		return nil, fmt.Errorf("writing audio data: %w", err)
	}

	_ = writer.WriteField("model", p.model)
	_ = writer.WriteField("response_format", "json")
	if language != "" {
		lang := language
		if idx := strings.IndexByte(lang, '-'); idx > 0 {
			lang = lang[:idx]
		}
		_ = writer.WriteField("language", lang)
	}
	writer.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/audio/transcriptions", &body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OpenAI STT error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &STTFinalResult{
		Text:       result.Text,
		Confidence: 1.0,
	}, nil
}

func pcmToWAV(pcm []byte, sampleRate, channels, bitsPerSample int) []byte {
	dataSize := len(pcm)
	byteRate := sampleRate * channels * bitsPerSample / 8
	blockAlign := channels * bitsPerSample / 8

	buf := &bytes.Buffer{}
	buf.WriteString("RIFF")
	binary.Write(buf, binary.LittleEndian, uint32(36+dataSize))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	binary.Write(buf, binary.LittleEndian, uint32(16))
	binary.Write(buf, binary.LittleEndian, uint16(1))
	binary.Write(buf, binary.LittleEndian, uint16(channels))
	binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	binary.Write(buf, binary.LittleEndian, uint32(byteRate))
	binary.Write(buf, binary.LittleEndian, uint16(blockAlign))
	binary.Write(buf, binary.LittleEndian, uint16(bitsPerSample))
	buf.WriteString("data")
	binary.Write(buf, binary.LittleEndian, uint32(dataSize))
	buf.Write(pcm)
	return buf.Bytes()
}
