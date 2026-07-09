package service

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"log"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type WhisperLiveProvider struct {
	serverURL string
	model     string
	conn      *websocket.Conn
	uid       string
	mu        sync.Mutex
	connected bool
	done      chan struct{}
	writeMu   sync.Mutex

	sentCompletedText string
	partialText       string
	lastPartialSent   string
	finalQueue        []*domain.FinalResult
	segmentCount      int
}

func NewWhisperLiveProvider(serverURL, model string) *WhisperLiveProvider {
	if model == "" {
		model = "Systran/faster-whisper-base"
	}
	return &WhisperLiveProvider{
		serverURL: serverURL,
		model:     model,
		uid:       uuid.New().String(),
	}
}

type wlConfig struct {
	UID            string `json:"uid"`
	Language       string `json:"language,omitempty"`
	Task           string `json:"task"`
	Model          string `json:"model"`
	UseVAD         bool   `json:"use_vad"`
	WordTimestamps bool   `json:"word_timestamps"`
	InitialPrompt  string `json:"initial_prompt,omitempty"`
}

type wlSegment struct {
	Start     json.Number `json:"start"`
	End       json.Number `json:"end"`
	Text      string      `json:"text"`
	Completed bool        `json:"completed"`
}

type wlResponse struct {
	UID      string      `json:"uid"`
	Message  string      `json:"message,omitempty"`
	Status   string      `json:"status,omitempty"`
	Segments []wlSegment `json:"segments,omitempty"`
	Language string      `json:"language,omitempty"`
}

func (p *WhisperLiveProvider) connect(language string) error {
	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, _, err := dialer.Dial(p.serverURL, http.Header{})
	if err != nil {
		return fmt.Errorf("dialing whisperlive: %w", err)
	}
	p.conn = conn

	lang := language
	if lang == "" || lang == "auto" {
		lang = "hi"
	}
	cfg := wlConfig{
		UID:            p.uid,
		Language:       lang,
		Task:           "transcribe",
		Model:          p.model,
		UseVAD:         false,
		WordTimestamps: false,
	}
	if lang == "hi" {
		cfg.InitialPrompt = "हिंदी में बातचीत।"
	}

	if err := conn.WriteJSON(cfg); err != nil {
		conn.Close()
		return fmt.Errorf("sending config: %w", err)
	}

	conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			conn.Close()
			return fmt.Errorf("waiting for SERVER_READY: %w", err)
		}
		var resp wlResponse
		if json.Unmarshal(msg, &resp) == nil {
			if resp.Message == "SERVER_READY" {
				break
			}
			if resp.Status == "ERROR" {
				conn.Close()
				return fmt.Errorf("server error: %s", resp.Message)
			}
		}
	}
	conn.SetReadDeadline(time.Time{})

	p.done = make(chan struct{})
	p.connected = true

	go p.readLoop()

	return nil
}

func (p *WhisperLiveProvider) readLoop() {
	defer func() {
		p.mu.Lock()
		p.connected = false
		p.mu.Unlock()
	}()

	for {
		select {
		case <-p.done:
			return
		default:
		}

		_, msg, err := p.conn.ReadMessage()
		if err != nil {
			log.Printf("[wl-read] read error: %v", err)
			return
		}

		var resp wlResponse
		if err := json.Unmarshal(msg, &resp); err != nil {
			continue
		}

		if resp.Message == "DISCONNECT" {
			log.Printf("[wl-read] got DISCONNECT")
			return
		}

		p.mu.Lock()
		var completedTexts []string
		var latestPartial string
		for _, seg := range resp.Segments {
			text := strings.TrimSpace(seg.Text)
			if text == "" || isSTTHallucination(text) {
				continue
			}
			if seg.Completed {
				completedTexts = append(completedTexts, text)
			} else {
				latestPartial = text
			}
		}

		newCompletedText := strings.Join(completedTexts, " ")

		if newCompletedText != "" && newCompletedText != p.sentCompletedText {
			newPart := newCompletedText
			if p.sentCompletedText != "" && strings.HasPrefix(newCompletedText, p.sentCompletedText) {
				newPart = strings.TrimSpace(newCompletedText[len(p.sentCompletedText):])
			} else if p.sentCompletedText != "" {
				// Model re-segmented — don't re-send already finalized text.
				// Just update our tracking without queuing a duplicate final.
				log.Printf("[wl-read] re-segmented, skipping final (old=%d new=%d)",
					len(p.sentCompletedText), len(newCompletedText))
				p.sentCompletedText = newCompletedText
				p.partialText = latestPartial
				p.mu.Unlock()
				continue
			}
			if newPart != "" && !isSTTHallucination(newPart) {
				log.Printf("[wl-read] queuing final: %q", newPart)
				p.finalQueue = append(p.finalQueue, &domain.FinalResult{
					Type:         "final",
					Text:         newPart,
					Confidence:   0.90,
					SegmentIndex: p.segmentCount,
				})
				p.segmentCount++
			}
			p.sentCompletedText = newCompletedText
		}

		p.partialText = latestPartial
		p.mu.Unlock()
	}
}

func (p *WhisperLiveProvider) ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	p.mu.Lock()
	if !p.connected {
		p.mu.Unlock()
		if err := p.connect(language); err != nil {
			return nil, nil, fmt.Errorf("whisperlive connect: %w", err)
		}
		p.mu.Lock()
	}
	defer p.mu.Unlock()

	float32Data := pcmInt16ToFloat32(audioData)

	p.writeMu.Lock()
	err := p.conn.WriteMessage(websocket.BinaryMessage, float32Data)
	p.writeMu.Unlock()
	if err != nil {
		p.connected = false
		return nil, nil, fmt.Errorf("sending audio: %w", err)
	}

	// Return queued finals first (completed segments)
	if len(p.finalQueue) > 0 {
		final := p.finalQueue[0]
		p.finalQueue = p.finalQueue[1:]
		return nil, final, nil
	}

	// Return partial (in-progress segment) if changed
	if p.partialText != "" && p.partialText != p.lastPartialSent {
		p.lastPartialSent = p.partialText
		return &domain.PartialResult{
			Type:         "partial",
			Text:         p.partialText,
			Confidence:   0.8,
			SegmentIndex: p.segmentCount,
		}, nil, nil
	}

	return nil, nil, nil
}

func (p *WhisperLiveProvider) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.done != nil {
		close(p.done)
	}

	if p.conn != nil {
		p.writeMu.Lock()
		p.conn.WriteMessage(websocket.BinaryMessage, []byte("END_OF_AUDIO"))
		p.writeMu.Unlock()
		time.Sleep(100 * time.Millisecond)
		p.conn.Close()
	}
	p.conn = nil
	p.connected = false
	p.done = nil
	p.sentCompletedText = ""
	p.partialText = ""
	p.lastPartialSent = ""
	p.finalQueue = nil
	p.segmentCount = 0
	p.uid = uuid.New().String()
}

func isSTTHallucination(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	cleaned := strings.NewReplacer(".", "", ",", "", "!", "", "?", "", "'", "", "।", "").Replace(lower)
	cleaned = strings.TrimSpace(cleaned)

	if cleaned == "" {
		return true
	}

	exact := []string{
		"thanks for watching", "thanks for listening",
		"thank you for watching", "thank you for listening",
		"bye", "goodbye", "oh", "you",
		"hmm", "uh", "um", "huh",
		"all right", "alright",
		"so", "and", "the", "a",
		"subtitles by", "translated by",
		"झाल", "झाल झाल", "हिंदी में बातचीत",
		"प्रणी में बातचीत",
	}
	for _, h := range exact {
		if cleaned == h {
			return true
		}
	}

	repeats := []string{
		"thank you", "all right", "okay", "good",
		"yeah", "yes", "no", "hello", "sorry",
	}
	for _, h := range repeats {
		if strings.Count(lower, h) >= 3 {
			return true
		}
	}

	words := strings.Fields(cleaned)

	if len(words) >= 4 {
		counts := make(map[string]int)
		for _, w := range words {
			counts[w]++
		}
		for _, c := range counts {
			if c >= 3 && float64(c)/float64(len(words)) > 0.4 {
				return true
			}
		}
	}

	return false
}

func pcmInt16ToFloat32(pcm []byte) []byte {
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
