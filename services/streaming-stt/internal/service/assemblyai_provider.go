package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type AssemblyAIProvider struct {
	apiKey          string
	language        string
	ws              *websocket.Conn
	mu              sync.Mutex
	buffer          []byte
	segmentCount    int
	responseQueue   []interface{}
	lastPartialText string
	dialer          *websocket.Dialer
	connected       bool
}

type assemblyAIPartial struct {
	MessageType string `json:"message_type"`
	Text        string `json:"text"`
}

type assemblyAIFinal struct {
	MessageType string  `json:"message_type"`
	Text        string  `json:"text"`
	Confidence  float64 `json:"confidence"`
	AudioStart  int64   `json:"audio_start"`
	AudioEnd    int64   `json:"audio_end"`
}

func NewAssemblyAIProvider(apiKey, language string) *AssemblyAIProvider {
	if language == "" {
		language = "en"
	}
	return &AssemblyAIProvider{
		apiKey:        apiKey,
		language:      language,
		responseQueue: make([]interface{}, 0),
		buffer:        make([]byte, 0, bufferThreshold*2),
		dialer: &websocket.Dialer{
			HandshakeTimeout: 10 * time.Second,
		},
	}
}

func (a *AssemblyAIProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if language != "" {
		a.language = language
	}

	if !a.connected {
		if err := a.connect(ctx); err != nil {
			return nil, nil, fmt.Errorf("connecting to assemblyai: %w", err)
		}
	}

	a.buffer = append(a.buffer, audioData...)

	if len(a.buffer) < bufferThreshold {
		bufferDuration := float64(len(a.buffer)) / float64(bytesPerSecond)
		partial := &domain.PartialResult{
			Type:         "partial",
			Text:         fmt.Sprintf("[%.1fs buffered...]", bufferDuration),
			Confidence:   0.0,
			SegmentIndex: a.segmentCount,
		}
		return partial, nil, nil
	}

	encoded := base64.StdEncoding.EncodeToString(a.buffer)
	msg := map[string]string{"audio_data": encoded}
	if err := a.ws.WriteJSON(msg); err != nil {
		return nil, nil, fmt.Errorf("sending audio to assemblyai: %w", err)
	}

	a.buffer = a.buffer[:0]

	a.readResponses()

	var partialResult *domain.PartialResult
	var finalResult *domain.FinalResult

	for len(a.responseQueue) > 0 {
		resp := a.responseQueue[0]
		a.responseQueue = a.responseQueue[1:]

		switch v := resp.(type) {
		case *assemblyAIPartial:
			a.lastPartialText = v.Text
			partialResult = &domain.PartialResult{
				Type:         "partial",
				Text:         v.Text,
				Confidence:   0.0,
				SegmentIndex: a.segmentCount,
			}
		case *assemblyAIFinal:
			finalResult = &domain.FinalResult{
				Type:         "final",
				Text:         v.Text,
				StartMs:      v.AudioStart,
				EndMs:        v.AudioEnd,
				Confidence:   v.Confidence,
				SegmentIndex: a.segmentCount,
			}
			a.segmentCount++
			a.lastPartialText = ""
		}
	}

	if finalResult != nil {
		return nil, finalResult, nil
	}
	if partialResult != nil {
		return partialResult, nil, nil
	}

	partial := &domain.PartialResult{
		Type:         "partial",
		Text:         a.lastPartialText,
		Confidence:   0.0,
		SegmentIndex: a.segmentCount,
	}
	return partial, nil, nil
}

func (a *AssemblyAIProvider) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.ws != nil {
		a.ws.Close()
		a.ws = nil
	}
	a.connected = false
	a.buffer = a.buffer[:0]
	a.segmentCount = 0
	a.responseQueue = a.responseQueue[:0]
	a.lastPartialText = ""
}

func (a *AssemblyAIProvider) connect(ctx context.Context) error {
	wsURL := fmt.Sprintf("wss://api.assemblyai.com/v2/realtime/ws?sample_rate=%d&token=%s", sampleRate, a.apiKey)

	ws, _, err := a.dialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return fmt.Errorf("websocket dial: %w", err)
	}

	a.ws = ws
	a.connected = true

	go a.readLoop()

	return nil
}

func (a *AssemblyAIProvider) readLoop() {
	for {
		var raw json.RawMessage
		if err := a.ws.ReadJSON(&raw); err != nil {
			a.mu.Lock()
			a.connected = false
			a.mu.Unlock()
			return
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		msgType, ok := msg["message_type"].(string)
		if !ok {
			continue
		}

		a.mu.Lock()
		switch msgType {
		case "PartialTranscript":
			partial := &assemblyAIPartial{
				MessageType: msgType,
				Text:        getString(msg, "text"),
			}
			a.responseQueue = append(a.responseQueue, partial)
		case "FinalTranscript":
			final := &assemblyAIFinal{
				MessageType: msgType,
				Text:        getString(msg, "text"),
				Confidence:  getFloat(msg, "confidence"),
				AudioStart:  getInt64(msg, "audio_start"),
				AudioEnd:    getInt64(msg, "audio_end"),
			}
			a.responseQueue = append(a.responseQueue, final)
		}
		a.mu.Unlock()
	}
}

func (a *AssemblyAIProvider) readResponses() {
	a.ws.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	defer a.ws.SetReadDeadline(time.Time{})

	for {
		var raw json.RawMessage
		if err := a.ws.ReadJSON(&raw); err != nil {
			return
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		msgType, ok := msg["message_type"].(string)
		if !ok {
			continue
		}

		switch msgType {
		case "PartialTranscript":
			partial := &assemblyAIPartial{
				MessageType: msgType,
				Text:        getString(msg, "text"),
			}
			a.responseQueue = append(a.responseQueue, partial)
		case "FinalTranscript":
			final := &assemblyAIFinal{
				MessageType: msgType,
				Text:        getString(msg, "text"),
				Confidence:  getFloat(msg, "confidence"),
				AudioStart:  getInt64(msg, "audio_start"),
				AudioEnd:    getInt64(msg, "audio_end"),
			}
			a.responseQueue = append(a.responseQueue, final)
		}
	}
}

func getString(m map[string]interface{}, key string) string {
	v, ok := m[key].(string)
	if !ok {
		return ""
	}
	return v
}

func getFloat(m map[string]interface{}, key string) float64 {
	v, ok := m[key].(float64)
	if !ok {
		return 0.0
	}
	return v
}

func getInt64(m map[string]interface{}, key string) int64 {
	v, ok := m[key].(float64)
	if !ok {
		return 0
	}
	return int64(v)
}
