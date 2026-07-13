package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type SpeechmaticsProvider struct {
	apiKey   string
	wsURL    string
	language string

	mu           sync.Mutex
	conn         *websocket.Conn
	connected    bool
	segmentCount int
	partials     []*domain.PartialResult
	finals       []*domain.FinalResult
	done         chan struct{}
	readErr      error
}

func NewSpeechmaticsProvider(apiKey, wsURL, language string) *SpeechmaticsProvider {
	if wsURL == "" {
		wsURL = "wss://eu2.rt.speechmatics.com/v2"
	}
	if language == "" {
		language = "en"
	}
	return &SpeechmaticsProvider{
		apiKey:   apiKey,
		wsURL:    strings.TrimSuffix(wsURL, "/"),
		language: language,
		done:     make(chan struct{}),
	}
}

func (s *SpeechmaticsProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	if language != "" {
		s.language = language
	}

	s.mu.Lock()
	if !s.connected {
		if err := s.connect(); err != nil {
			s.mu.Unlock()
			return nil, nil, fmt.Errorf("speechmatics connect: %w", err)
		}
	}

	if s.readErr != nil {
		err := s.readErr
		s.mu.Unlock()
		return nil, nil, fmt.Errorf("speechmatics read error: %w", err)
	}

	if len(s.finals) > 0 {
		f := s.finals[0]
		s.finals = s.finals[1:]
		s.mu.Unlock()
		return nil, f, nil
	}

	var partial *domain.PartialResult
	if len(s.partials) > 0 {
		partial = s.partials[len(s.partials)-1]
		s.partials = s.partials[:0]
	}
	s.mu.Unlock()

	if err := s.conn.WriteMessage(websocket.BinaryMessage, audioData); err != nil {
		return nil, nil, fmt.Errorf("speechmatics send audio: %w", err)
	}

	return partial, nil, nil
}

func (s *SpeechmaticsProvider) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn != nil {
		endMsg := map[string]interface{}{
			"message":      "EndOfStream",
			"last_seq_no":  s.segmentCount,
		}
		data, _ := json.Marshal(endMsg)
		s.conn.WriteMessage(websocket.TextMessage, data)
		s.conn.Close()
		s.conn = nil
	}

	if s.done != nil {
		select {
		case <-s.done:
		default:
			close(s.done)
		}
	}

	s.connected = false
	s.segmentCount = 0
	s.partials = nil
	s.finals = nil
	s.readErr = nil
	s.done = make(chan struct{})
}

func (s *SpeechmaticsProvider) connect() error {
	header := http.Header{}
	header.Set("Authorization", "Bearer "+s.apiKey)

	conn, _, err := websocket.DefaultDialer.Dial(s.wsURL, header)
	if err != nil {
		return fmt.Errorf("dialing speechmatics: %w", err)
	}

	startMsg := map[string]interface{}{
		"message": "StartRecognition",
		"audio_format": map[string]interface{}{
			"type":        "raw",
			"encoding":    "pcm_s16le",
			"sample_rate": 16000,
		},
		"transcription_config": map[string]interface{}{
			"language":                  s.language,
			"enable_partials":           true,
			"max_delay":                 2.0,
			"enable_entities":           false,
		},
	}

	data, _ := json.Marshal(startMsg)
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		conn.Close()
		return fmt.Errorf("sending start message: %w", err)
	}

	s.conn = conn
	s.connected = true

	go s.readLoop()

	return nil
}

func (s *SpeechmaticsProvider) readLoop() {
	defer func() {
		select {
		case <-s.done:
		default:
			close(s.done)
		}
	}()

	for {
		_, message, err := s.conn.ReadMessage()
		if err != nil {
			s.mu.Lock()
			s.readErr = err
			s.mu.Unlock()
			return
		}

		var msg struct {
			Message    string `json:"message"`
			Metadata   struct {
				Transcript string  `json:"transcript"`
				StartTime  float64 `json:"start_time"`
				EndTime    float64 `json:"end_time"`
			} `json:"metadata"`
			Results []struct {
				Alternatives []struct {
					Content    string  `json:"content"`
					Confidence float64 `json:"confidence"`
				} `json:"alternatives"`
				StartTime float64 `json:"start_time"`
				EndTime   float64 `json:"end_time"`
				Type      string  `json:"type"`
			} `json:"results"`
		}
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		s.mu.Lock()
		switch msg.Message {
		case "AddPartialTranscript":
			var text string
			for _, r := range msg.Results {
				if len(r.Alternatives) > 0 {
					text += r.Alternatives[0].Content + " "
				}
			}
			text = strings.TrimSpace(text)
			if text != "" {
				s.partials = append(s.partials, &domain.PartialResult{
					Type:         "partial",
					Text:         text,
					Confidence:   0.8,
					SegmentIndex: s.segmentCount,
				})
			}

		case "AddTranscript":
			var text string
			var conf float64
			var startTime, endTime float64
			for _, r := range msg.Results {
				if len(r.Alternatives) > 0 {
					text += r.Alternatives[0].Content + " "
					conf = r.Alternatives[0].Confidence
				}
				if r.StartTime < startTime || startTime == 0 {
					startTime = r.StartTime
				}
				if r.EndTime > endTime {
					endTime = r.EndTime
				}
			}
			text = strings.TrimSpace(text)
			if text != "" {
				s.finals = append(s.finals, &domain.FinalResult{
					Type:         "final",
					Text:         text,
					StartMs:      int64(startTime * 1000),
					EndMs:        int64(endTime * 1000),
					Confidence:   conf,
					SegmentIndex: s.segmentCount,
				})
				s.segmentCount++
			}

		case "EndOfTranscript":
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
	}
}
