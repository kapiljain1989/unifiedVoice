package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type DeepgramProvider struct {
	apiKey          string
	model           string
	language        string
	ws              *websocket.Conn
	connected       bool
	mu              sync.Mutex
	segmentIndex    int
	partialQueue    *domain.PartialResult
	finalQueue      *domain.FinalResult
	closeCh         chan struct{}
	wg              sync.WaitGroup
	lastReceivedMs  int64
	segmentStartMs  int64
}

type deepgramMessage struct {
	Type    string `json:"type"`
	Channel struct {
		Alternatives []struct {
			Transcript string  `json:"transcript"`
			Confidence float64 `json:"confidence"`
		} `json:"alternatives"`
	} `json:"channel"`
	IsFinal bool `json:"is_final"`
}

func NewDeepgramProvider(apiKey, model, language string) *DeepgramProvider {
	if model == "" {
		model = "nova-2"
	}
	if language == "" {
		language = "en"
	}
	return &DeepgramProvider{
		apiKey:   apiKey,
		model:    model,
		language: language,
		closeCh:  make(chan struct{}),
	}
}

func (d *DeepgramProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	d.mu.Lock()
	d.language = language
	if d.language == "" {
		d.language = "en"
	}

	if !d.connected {
		if err := d.connect(ctx); err != nil {
			d.mu.Unlock()
			return nil, nil, fmt.Errorf("deepgram connect: %w", err)
		}
	}
	d.mu.Unlock()

	if err := d.sendAudio(audioData); err != nil {
		return nil, nil, fmt.Errorf("deepgram send audio: %w", err)
	}

	d.mu.Lock()
	partial := d.partialQueue
	final := d.finalQueue
	d.partialQueue = nil
	d.finalQueue = nil
	d.mu.Unlock()

	return partial, final, nil
}

func (d *DeepgramProvider) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.connected {
		_ = d.ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"CloseStream"}`))
		_ = d.ws.Close()
	}
	close(d.closeCh)
	d.wg.Wait()

	d.ws = nil
	d.connected = false
	d.segmentIndex = 0
	d.partialQueue = nil
	d.finalQueue = nil
	d.lastReceivedMs = 0
	d.segmentStartMs = 0
	d.closeCh = make(chan struct{})
}

func (d *DeepgramProvider) connect(ctx context.Context) error {
	u := url.URL{
		Scheme: "wss",
		Host:   "api.deepgram.com",
		Path:   "/v1/listen",
	}

	q := u.Query()
	q.Set("model", d.model)
	q.Set("language", d.language)
	q.Set("punctuate", "true")
	q.Set("interim_results", "true")
	q.Set("encoding", "linear16")
	q.Set("sample_rate", "16000")
	q.Set("channels", "1")
	u.RawQuery = q.Encode()

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	ws, _, err := dialer.DialContext(ctx, u.String(), map[string][]string{
		"Authorization": {"Token " + d.apiKey},
	})
	if err != nil {
		return fmt.Errorf("websocket dial: %w", err)
	}

	d.ws = ws
	d.connected = true
	d.wg.Add(1)
	go d.readResponses()

	return nil
}

func (d *DeepgramProvider) sendAudio(audioData []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.connected || d.ws == nil {
		return fmt.Errorf("not connected")
	}

	return d.ws.WriteMessage(websocket.BinaryMessage, audioData)
}

func (d *DeepgramProvider) readResponses() {
	defer d.wg.Done()

	for {
		_, data, err := d.ws.ReadMessage()
		if err != nil {
			select {
			case <-d.closeCh:
				return
			default:
			}
			d.mu.Lock()
			d.connected = false
			d.mu.Unlock()
			return
		}

		var msg deepgramMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		if msg.Type != "Results" || len(msg.Channel.Alternatives) == 0 {
			continue
		}

		d.mu.Lock()
		alt := msg.Channel.Alternatives[0]
		transcript := alt.Transcript
		confidence := alt.Confidence

		if msg.IsFinal {
			if transcript != "" && !isSTTHallucination(transcript) {
				d.lastReceivedMs += int64(len(transcript) * 50)
				d.finalQueue = &domain.FinalResult{
					Type:         "final",
					Text:         transcript,
					StartMs:      d.segmentStartMs,
					EndMs:        d.lastReceivedMs,
					Confidence:   confidence,
					SegmentIndex: d.segmentIndex,
				}
				d.segmentIndex++
				d.segmentStartMs = d.lastReceivedMs
			}
		} else {
			if transcript != "" {
				d.partialQueue = &domain.PartialResult{
					Type:         "partial",
					Text:         transcript,
					Confidence:   confidence,
					SegmentIndex: d.segmentIndex,
				}
			}
		}
		d.mu.Unlock()
	}
}
