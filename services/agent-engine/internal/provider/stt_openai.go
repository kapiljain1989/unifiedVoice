package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

type openAISTTHandle struct {
	id         string
	buf        *bytes.Buffer
	mu         sync.Mutex
	startedAt  time.Time
	sampleRate int
	language   string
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

func (p *OpenAISTTProvider) SendAudio(_ context.Context, handle STTStreamHandle, chunk []byte) (*STTPartialResult, *STTFinalResult, error) {
	h, ok := handle.(*openAISTTHandle)
	if !ok {
		return nil, nil, fmt.Errorf("invalid handle type")
	}

	h.mu.Lock()
	h.buf.Write(chunk)
	bufLen := h.buf.Len()
	h.mu.Unlock()

	bytesPerSecond := h.sampleRate * 2
	if bufLen >= bytesPerSecond {
		return &STTPartialResult{Text: "(processing...)", Confidence: 0.5}, nil, nil
	}

	return nil, nil, nil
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
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "audio.raw")
	if err != nil {
		return nil, fmt.Errorf("creating form file: %w", err)
	}
	if _, err := part.Write(audioData); err != nil {
		return nil, fmt.Errorf("writing audio data: %w", err)
	}

	_ = writer.WriteField("model", p.model)
	_ = writer.WriteField("response_format", "json")
	if language != "" {
		_ = writer.WriteField("language", language)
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
