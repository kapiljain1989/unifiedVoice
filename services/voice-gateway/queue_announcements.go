package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// QueueAnnouncer sends position/wait announcements to callers waiting in queue.
// Generates TTS via Piper and sends audio back via RTP.
type QueueAnnouncer struct {
	gw     *gateway
	active map[string]context.CancelFunc // callID → cancel
	mu     sync.Mutex
	ttsURL string
}

func NewQueueAnnouncer(gw *gateway) *QueueAnnouncer {
	return &QueueAnnouncer{
		gw:     gw,
		active: make(map[string]context.CancelFunc),
		ttsURL: gw.cfg.TTSURL,
	}
}

// StartAnnouncements begins periodic announcements for a caller in queue.
func (qa *QueueAnnouncer) StartAnnouncements(callID, queueName string, copilot *siprecSession) {
	qa.mu.Lock()
	if _, exists := qa.active[callID]; exists {
		qa.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	qa.active[callID] = cancel
	qa.mu.Unlock()

	go qa.announcementLoop(ctx, callID, queueName, copilot)
}

// StopAnnouncements stops announcements for a caller (when picked or hung up).
func (qa *QueueAnnouncer) StopAnnouncements(callID string) {
	qa.mu.Lock()
	if cancel, ok := qa.active[callID]; ok {
		cancel()
		delete(qa.active, callID)
	}
	qa.mu.Unlock()
}

func (qa *QueueAnnouncer) announcementLoop(ctx context.Context, callID, queueName string, copilot *siprecSession) {
	defer func() {
		qa.mu.Lock()
		delete(qa.active, callID)
		qa.mu.Unlock()
	}()

	log := slog.With("call_id", callID, "queue", queueName, "component", "announcer")
	log.Info("queue announcements started")

	// Welcome message
	welcome := fmt.Sprintf("Thank you for calling %s. Please hold while we connect you to the next available agent.", queueName)
	qa.playTTS(ctx, welcome, copilot, log)

	// Periodic announcements every 30 seconds, with comfort noise in between
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Comfort noise ticker — send silence every 20ms to keep RTP alive
	comfortTicker := time.NewTicker(20 * time.Millisecond)
	defer comfortTicker.Stop()

	silenceFrame := make([]byte, 640) // 20ms silence at 16kHz L16

	for {
		select {
		case <-ctx.Done():
			log.Info("queue announcements stopped")
			return

		case <-ticker.C:
			position, waitSec := qa.getQueuePosition(callID, queueName)
			if position <= 0 {
				log.Info("caller left queue, stopping announcements")
				return
			}

			var msg string
			if waitSec >= 120 {
				msg = fmt.Sprintf("You are caller number %d in the queue. Estimated wait time is about %d minutes. Thank you for your patience.", position, waitSec/60)
			} else if waitSec >= 60 {
				msg = fmt.Sprintf("You are caller number %d in the queue. Estimated wait time is about one minute. An agent will be with you shortly.", position)
			} else {
				msg = fmt.Sprintf("You are caller number %d in the queue. An agent will be with you shortly. Thank you for holding.", position)
			}

			qa.playTTS(ctx, msg, copilot, log)

		case <-comfortTicker.C:
			if copilot == nil || copilot.rtpSession == nil {
				continue
			}
			if err := copilot.rtpSession.listener.SendPCM(silenceFrame); err != nil {
				log.Info("comfort noise send failed, stopping announcements")
				return
			}
		}
	}
}

func (qa *QueueAnnouncer) getQueuePosition(callID, queueName string) (position int, waitSeconds int) {
	if qa.gw == nil || qa.gw.queueMgr == nil {
		return 0, 0
	}

	qa.gw.queueMgr.mu.Lock()
	defer qa.gw.queueMgr.mu.Unlock()

	q, ok := qa.gw.queueMgr.queues[queueName]
	if !ok {
		return 0, 0
	}

	for i, c := range q.Callers {
		if c.CallID == callID {
			position = i + 1
			waitSeconds = position * 180 // 3 minutes per caller ahead
			if waitSeconds < 60 {
				waitSeconds = 60
			}
			return
		}
	}

	return 0, 0
}

func (qa *QueueAnnouncer) playTTS(ctx context.Context, text string, copilot *siprecSession, log *slog.Logger) {
	if copilot == nil || copilot.rtpSession == nil {
		log.Warn("playTTS: no RTP session")
		return
	}

	select {
	case <-ctx.Done():
		return
	default:
	}

	pcm, err := qa.synthesize(ctx, text)
	if err != nil {
		log.Warn("TTS synthesis failed", "err", err)
		return
	}

	log.Info("queue announcement playing", "text", text[:min(80, len(text))], "pcm_bytes", len(pcm))

	listener := copilot.rtpSession.listener
	frameSize := 640 // 20ms at 16kHz L16

	for off := 0; off < len(pcm); off += frameSize {
		select {
		case <-ctx.Done():
			return
		default:
		}

		end := off + frameSize
		if end > len(pcm) {
			end = len(pcm)
		}
		chunk := pcm[off:end]

		if len(chunk) < frameSize {
			padded := make([]byte, frameSize)
			copy(padded, chunk)
			chunk = padded
		}

		if err := listener.SendPCM(chunk); err != nil {
			log.Warn("RTP send failed during announcement", "err", err)
			return
		}
		time.Sleep(18 * time.Millisecond)
	}
}

func (qa *QueueAnnouncer) synthesize(ctx context.Context, text string) ([]byte, error) {
	if qa.ttsURL == "" {
		return nil, fmt.Errorf("TTS not configured")
	}

	// Piper expects GET /api/tts?text=...
	u, err := url.Parse(qa.ttsURL)
	if err != nil {
		return nil, fmt.Errorf("invalid TTS URL: %w", err)
	}
	u.Path = "/api/tts"
	q := u.Query()
	q.Set("text", text)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("TTS %d: %s", resp.StatusCode, b)
	}

	wav, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	pcm := stripWAVHeader(wav)

	// Piper outputs 22050 Hz → resample to 16000 Hz
	return resample(pcm, 22050, sampleRate), nil
}

// playHoldMusic sends hold music to the caller while on hold.
func (qa *QueueAnnouncer) playHoldMusic(copilot *siprecSession, bridgeCallID string) {
	if copilot == nil || copilot.rtpSession == nil {
		return
	}

	log := slog.With("call_id", bridgeCallID)
	log.Info("hold music started")

	ctx := context.Background()
	qa.playTTS(ctx, "Please hold. Your agent will return shortly.", copilot, log)

	silenceFrame := make([]byte, 640) // 20ms silence at 16kHz L16
	listener := copilot.rtpSession.listener

	for {
		siprecSessionsMu.Lock()
		_, exists := siprecSessions[extractSIPRECCallID(bridgeCallID)]
		siprecSessionsMu.Unlock()
		if !exists {
			break
		}

		for i := 0; i < 100; i++ {
			if err := listener.SendPCM(silenceFrame); err != nil {
				log.Info("hold music ended (send error)")
				return
			}
			time.Sleep(18 * time.Millisecond)
		}
	}

	log.Info("hold music ended")
}

// GenerateTone creates a simple tone as PCM for testing (no TTS needed)
func GenerateTone(freq float64, durationMs int) []byte {
	samples := sampleRate * durationMs / 1000
	pcm := make([]byte, samples*bytesPerSample)
	for i := 0; i < samples; i++ {
		t := float64(i) / float64(sampleRate)
		val := int16(8000 * sin(2*3.14159*freq*t))
		pcm[i*2] = byte(val)
		pcm[i*2+1] = byte(val >> 8)
	}
	return pcm
}

func sin(x float64) float64 {
	x = x - float64(int(x/(2*3.14159)))*2*3.14159
	if x > 3.14159 {
		x -= 2 * 3.14159
	}
	x3 := x * x * x
	x5 := x3 * x * x
	x7 := x5 * x * x
	return x - x3/6 + x5/120 - x7/5040
}
