package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type WhisperLiveClient struct {
	serverURL string
	model     string
}

func NewWhisperLiveClient(serverURL, model string) *WhisperLiveClient {
	if model == "" {
		model = "Systran/faster-whisper-base"
	}
	return &WhisperLiveClient{
		serverURL: serverURL,
		model:     model,
	}
}

type WhisperLiveSession struct {
	conn        *websocket.Conn
	uid         string
	Transcripts chan string
	done        chan struct{}
	closeOnce   sync.Once
	log         *slog.Logger
}

type wlClientConfig struct {
	UID            string `json:"uid"`
	Language       string `json:"language,omitempty"`
	Task           string `json:"task"`
	Model          string `json:"model"`
	UseVAD         bool   `json:"use_vad"`
	WordTimestamps bool   `json:"word_timestamps"`
}

type wlClientSegment struct {
	Start     json.Number `json:"start"`
	End       json.Number `json:"end"`
	Text      string      `json:"text"`
	Completed bool        `json:"completed"`
}

type wlClientResponse struct {
	UID      string            `json:"uid"`
	Message  string            `json:"message,omitempty"`
	Status   string            `json:"status,omitempty"`
	Segments []wlClientSegment `json:"segments,omitempty"`
}

func (c *WhisperLiveClient) NewSession(ctx context.Context, language string, log *slog.Logger) (*WhisperLiveSession, error) {
	uid := uuid.New().String()

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, _, err := dialer.DialContext(ctx, c.serverURL, http.Header{})
	if err != nil {
		return nil, fmt.Errorf("dialing whisperlive: %w", err)
	}

	lang := language
	if lang == "" || lang == "auto" {
		lang = "en"
	}

	cfg := wlClientConfig{
		UID:            uid,
		Language:       lang,
		Task:           "transcribe",
		Model:          c.model,
		UseVAD:         true,
		WordTimestamps: false,
	}

	if err := conn.WriteJSON(cfg); err != nil {
		conn.Close()
		return nil, fmt.Errorf("sending config: %w", err)
	}

	// Wait for SERVER_READY
	conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("waiting for SERVER_READY: %w", err)
		}
		var resp wlClientResponse
		if json.Unmarshal(msg, &resp) == nil {
			if resp.Message == "SERVER_READY" {
				break
			}
			if resp.Status == "ERROR" {
				conn.Close()
				return nil, fmt.Errorf("server error: %s", resp.Message)
			}
		}
	}
	conn.SetReadDeadline(time.Time{})

	sess := &WhisperLiveSession{
		conn:        conn,
		uid:         uid,
		Transcripts: make(chan string, 50),
		done:        make(chan struct{}),
		log:         log,
	}

	go sess.readLoop()

	return sess, nil
}

func (s *WhisperLiveSession) readLoop() {
	defer close(s.done)
	for {
		_, msg, err := s.conn.ReadMessage()
		if err != nil {
			return
		}

		var resp wlClientResponse
		if err := json.Unmarshal(msg, &resp); err != nil {
			continue
		}

		if resp.Message == "DISCONNECT" {
			return
		}

		for _, seg := range resp.Segments {
			if seg.Completed && seg.Text != "" {
				select {
				case s.Transcripts <- seg.Text:
				default:
					s.log.Warn("transcript channel full, dropping", "text", seg.Text)
				}
			}
		}
	}
}

func (s *WhisperLiveSession) SendAudio(pcm []byte) error {
	float32Data := gwPcmInt16ToFloat32(pcm)
	return s.conn.WriteMessage(websocket.BinaryMessage, float32Data)
}

func (s *WhisperLiveSession) Close() {
	s.closeOnce.Do(func() {
		if s.conn != nil {
			s.conn.WriteMessage(websocket.BinaryMessage, []byte("END_OF_AUDIO"))
			time.Sleep(100 * time.Millisecond)
			s.conn.Close()
		}
	})
}

func gwPcmInt16ToFloat32(pcm []byte) []byte {
	samples := len(pcm) / 2
	out := make([]byte, samples*4)
	for i := 0; i < samples; i++ {
		sample := int16(pcm[i*2]) | int16(pcm[i*2+1])<<8
		f := float32(sample) / 32768.0
		bits := math.Float32bits(f)
		binary.LittleEndian.PutUint32(out[i*4:], bits)
	}
	return out
}
