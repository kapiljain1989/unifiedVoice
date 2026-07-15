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

// openAISTTHandle maintains state for an active speech-to-text streaming session.
// It buffers audio chunks and detects speech to trigger transcription.
type openAISTTHandle struct {
	id              string       // Unique stream ID
	buf             *bytes.Buffer // Audio buffer
	mu              sync.Mutex    // Protects buf and state
	startedAt       time.Time     // Stream start time
	sampleRate      int           // Audio sample rate in Hz
	language        string        // Language code (e.g., "en", "es")
	hasSpeech       bool          // Whether speech has been detected
	silentChunks    int           // Count of consecutive silent chunks
	lastChunkSpeech bool          // Whether the last chunk contained speech
}

// ID returns the unique identifier for this STT stream.
func (h *openAISTTHandle) ID() string { return h.id }

// OpenAISTTProvider implements STTStreamingProvider for OpenAI Whisper and compatible APIs.
// It supports both cloud (api.openai.com) and local Whisper deployments.
// Audio is buffered and transcribed when silence is detected.
type OpenAISTTProvider struct {
	apiKey   string
	baseURL  string
	model    string
	endpoint string // resolved transcription path: "/v1/audio/transcriptions" or "/inference"
	client   *http.Client
	logger   *zap.Logger
	counter  atomic.Int64 // For generating unique stream IDs
	endpointOnce sync.Once
}

// NewOpenAISTTProvider creates a new OpenAI Whisper STT provider.
// If baseURL is empty, defaults to "https://api.openai.com".
// If model is empty, defaults to "whisper-1".
// apiKey can be empty for local services.
//
// Example:
//
//	// Cloud Whisper
//	provider := NewOpenAISTTProvider("sk-...", "https://api.openai.com", "whisper-1")
//	// Local Whisper
//	provider := NewOpenAISTTProvider("", "http://localhost:8000", "whisper-1")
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
		client:  &http.Client{Timeout: 5 * time.Minute},
		logger:  observability.Logger().Named("stt-openai"),
	}
}

// StartStream initializes a new speech-to-text streaming session with language and sample rate.
// Returns a handle to be used with SendAudio and EndStream.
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

// SendAudio processes an audio chunk and returns partial/final transcription results.
// Returns partial when speech is detected, final when silence threshold is reached or buffer is full.
// Uses speech detection (RMS-based) and silence threshold of 15 chunks to trigger transcription.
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

// detectSpeech determines if audio chunk contains speech using RMS (root mean square) energy.
// Returns true if RMS > 500000, indicating speech-like audio.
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

// EndStream finalizes the stream and returns any remaining buffered audio as a transcription.
// Call this when you have no more audio to send.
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

// Close releases resources associated with the stream handle.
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

// transcribe sends PCM audio to the Whisper API and returns the transcribed text.
func (p *OpenAISTTProvider) transcribe(ctx context.Context, audioData []byte, language string) (*STTFinalResult, error) {
	wavData := pcmToWAV(audioData, 16000, 1, 16)
	result, err := p.Transcribe(ctx, wavData, language)
	if err != nil {
		return nil, err
	}
	return &STTFinalResult{
		Text:       result.Text,
		Confidence: result.Confidence,
		DurationMs: result.DurationMs,
	}, nil
}

func (p *OpenAISTTProvider) resolveEndpoint() string {
	p.endpointOnce.Do(func() {
		// Try OpenAI-compatible endpoint first
		resp, err := p.client.Head(p.baseURL + "/v1/audio/transcriptions")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode != http.StatusNotFound {
				p.endpoint = "/v1/audio/transcriptions"
				p.logger.Info("using OpenAI-compatible endpoint", zap.String("url", p.baseURL+p.endpoint))
				return
			}
		}
		p.endpoint = "/inference"
		p.logger.Info("using whisper-cpp endpoint", zap.String("url", p.baseURL+p.endpoint))
	})
	return p.endpoint
}

// Transcribe performs a single-shot transcription of pre-built WAV audio.
// Implements STTBatchProvider for the internal /stt/transcribe endpoint.
func (p *OpenAISTTProvider) Transcribe(ctx context.Context, wavData []byte, language string) (*STTBatchResult, error) {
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
	_ = writer.WriteField("response_format", "verbose_json")
	_ = writer.WriteField("temperature", "0")
	_ = writer.WriteField("vad_filter", "false")
	_ = writer.WriteField("beam_size", "5")
	_ = writer.WriteField("no_speech_threshold", "0.5")
	lang := language
	if lang == "" || lang == "auto" {
		lang = "en"
	}
	if idx := strings.IndexByte(lang, '-'); idx > 0 {
		lang = lang[:idx]
	}
	_ = writer.WriteField("language", lang)
	writer.Close()

	endpoint := p.resolveEndpoint()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+endpoint, &body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("whisper STT error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var whisperResp struct {
		Text     string  `json:"text"`
		Language string  `json:"language"`
		Duration float64 `json:"duration"`
		Segments []struct {
			Text  string  `json:"text"`
			Start float64 `json:"start"`
			End   float64 `json:"end"`
		} `json:"segments"`
		Words []struct {
			Word  string  `json:"word"`
			Start float64 `json:"start"`
			End   float64 `json:"end"`
		} `json:"words"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&whisperResp); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	result := &STTBatchResult{
		Text:       whisperResp.Text,
		Language:   whisperResp.Language,
		Confidence: 0.95,
		DurationMs: int64(whisperResp.Duration * 1000),
	}

	for _, seg := range whisperResp.Segments {
		result.Segments = append(result.Segments, STTSegment{
			Text:       seg.Text,
			StartMs:    int64(seg.Start * 1000),
			EndMs:      int64(seg.End * 1000),
			Confidence: 0.95,
			Language:   whisperResp.Language,
		})
	}

	wordIdx := 0
	for i := range result.Segments {
		for wordIdx < len(whisperResp.Words) {
			w := whisperResp.Words[wordIdx]
			wStartMs := int64(w.Start * 1000)
			if wStartMs >= result.Segments[i].EndMs && i < len(result.Segments)-1 {
				break
			}
			result.Segments[i].Words = append(result.Segments[i].Words, STTWord{
				Word:    w.Word,
				StartMs: wStartMs,
				EndMs:   int64(w.End * 1000),
			})
			wordIdx++
		}
	}

	p.logger.Info("transcription complete",
		zap.String("language", whisperResp.Language),
		zap.Int("segments", len(result.Segments)),
		zap.Int64("duration_ms", result.DurationMs),
	)

	return result, nil
}

// pcmToWAV converts raw PCM audio data to WAV format with the given parameters.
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
