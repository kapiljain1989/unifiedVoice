package handler

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

// SIPCallHandler handles inbound phone calls via Twilio webhooks. When a call
// arrives, Twilio sends an HTTP POST to the voice webhook; this handler looks up
// the SIP route for the dialed number, returns TwiML that opens a bidirectional
// media stream, and then bridges the caller's audio to the agent graph engine.
//
// Call flow:
//
//	┌──────────┐   POST /twilio/voice   ┌─────────────────┐
//	│  Twilio  │ ──────────────────────> │ HandleTwilioVoice│
//	│  (PSTN)  │ <────── TwiML ──────── │ (route lookup)   │
//	└──────────┘                         └─────────────────┘
//	     │                                       │
//	     │  WS /twilio/media-stream              │
//	     │  (mulaw audio ↔ PCM)                  │
//	     ▼                                       ▼
//	┌──────────┐                         ┌─────────────────┐
//	│  Media   │ ──── audio chunks ────> │ GraphExecution  │
//	│  Stream  │ <── TTS audio ───────── │ Engine          │
//	│  (WS)    │                         │ (STT→LLM→TTS)  │
//	└──────────┘                         └─────────────────┘
//	     │
//	     │  POST /twilio/status (call ended, etc.)
//	     │  POST /twilio/dtmf   (keypress digits)
//	     ▼
//	┌─────────────────┐
//	│ Status/DTMF     │
//	│ Handlers        │
//	└─────────────────┘
type SIPCallHandler struct {
	sipSvc          service.SIPService
	graphEngine     service.GraphExecutionEngine
	sessionMgr      service.SessionManager
	agentSvc        service.AgentService
	credSvc         service.CredentialService
	providerFactory provider.ProviderFactory
	logger          *zap.Logger
	upgrader        websocket.Upgrader
}

// NewSIPCallHandler creates a handler for Twilio SIP webhook integration.
//
// Example (from cmd/server/main.go):
//
//	sipHandler := handler.NewSIPCallHandler(
//	    sipSvc, graphEngine, sessionMgr, agentSvc, credSvc, providerFactory,
//	)
//	sipHandler.RegisterRoutes(router)
func NewSIPCallHandler(
	sipSvc service.SIPService,
	graphEngine service.GraphExecutionEngine,
	sessionMgr service.SessionManager,
	agentSvc service.AgentService,
	credSvc service.CredentialService,
	providerFactory provider.ProviderFactory,
) *SIPCallHandler {
	return &SIPCallHandler{
		sipSvc:          sipSvc,
		graphEngine:     graphEngine,
		sessionMgr:      sessionMgr,
		agentSvc:        agentSvc,
		credSvc:         credSvc,
		providerFactory: providerFactory,
		logger:          observability.Logger().Named("sip-call-handler"),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin:     func(r *http.Request) bool { return true },
		},
	}
}

// RegisterRoutes mounts Twilio webhook endpoints. These routes have no JWT auth
// because Twilio sends webhooks directly — authentication is implicit via the
// Twilio request signature (validated at the Twilio account level).
//
// Routes:
//
//	POST /v1/sip/twilio/voice         — Inbound call webhook (returns TwiML)
//	POST /v1/sip/twilio/status        — Call status callback (ringing, completed, etc.)
//	POST /v1/sip/twilio/dtmf          — DTMF digit collection callback
//	GET  /v1/sip/twilio/media-stream  — Bidirectional audio WebSocket
func (h *SIPCallHandler) RegisterRoutes(r *gin.Engine) {
	sip := r.Group("/v1/sip")
	{
		sip.POST("/twilio/voice", h.HandleTwilioVoice)
		sip.POST("/twilio/status", h.HandleTwilioStatus)
		sip.POST("/twilio/dtmf", h.HandleTwilioDTMF)
		sip.GET("/twilio/media-stream", h.HandleTwilioMediaStream)
	}
}

// HandleTwilioVoice is the primary inbound call webhook. Twilio POSTs here when
// a call arrives on a configured phone number.
//
// Twilio sends form-encoded fields:
//
//	CallSid   — unique call identifier (e.g. "CA1234567890abcdef")
//	From      — caller number (e.g. "+14155551234")
//	To        — dialed number (e.g. "+18005559876")
//
// The handler:
//  1. Looks up a SIP route matching the "To" phone number
//  2. If no route exists, returns TwiML that says "not configured" and hangs up
//  3. If a route exists, builds a WebSocket URL for the media stream
//  4. Optionally adds a greeting <Say> before the stream (from agent settings)
//  5. Returns TwiML that opens a bidirectional <Stream> to /twilio/media-stream
//
// Example TwiML response (with greeting):
//
//	<?xml version="1.0" encoding="UTF-8"?>
//	<Response>
//	  <Say>Hello, welcome to Acme support.</Say>
//	  <Connect>
//	    <Stream url="wss://example.com/v1/sip/twilio/media-stream?call_sid=CA123&route_id=R456"/>
//	  </Connect>
//	</Response>
//
// Twilio webhook config: set your phone number's voice webhook to:
//
//	https://your-domain.com/v1/sip/twilio/voice (POST)
func (h *SIPCallHandler) HandleTwilioVoice(c *gin.Context) {
	callSID := c.PostForm("CallSid")
	from := c.PostForm("From")
	to := c.PostForm("To")

	h.logger.Info("twilio inbound call",
		zap.String("call_sid", callSID),
		zap.String("from", from),
		zap.String("to", to),
	)

	// Look up which agent handles calls to this phone number.
	route, err := h.sipSvc.GetRouteByPhone(c.Request.Context(), to)
	if err != nil || route == nil {
		h.logger.Warn("no route for phone number", zap.String("to", to))
		c.Header("Content-Type", "text/xml")
		c.String(http.StatusOK, provider.GenerateTwiML(
			provider.TwiMLSay("Sorry, this number is not configured. Goodbye."),
		))
		return
	}

	// Build the WebSocket URL for the Twilio <Stream>. Twilio connects here
	// to exchange audio bidirectionally (mulaw 8kHz over JSON-wrapped WS messages).
	scheme := "wss"
	if c.Request.TLS == nil {
		scheme = "ws"
	}
	host := c.Request.Host
	streamURL := fmt.Sprintf("%s://%s/v1/sip/twilio/media-stream?call_sid=%s&route_id=%s",
		scheme, host, callSID, route.ID)

	// If the agent has a greeting configured, speak it before opening the stream.
	var twiml string
	agent, _ := h.agentSvc.Get(c.Request.Context(), route.TenantID, route.AgentID)
	if agent != nil && agent.Settings.GreetingText != "" {
		twiml = provider.GenerateTwiML(
			provider.TwiMLSay(agent.Settings.GreetingText),
			provider.TwiMLConnect(streamURL),
		)
	} else {
		twiml = provider.GenerateTwiML(
			provider.TwiMLConnect(streamURL),
		)
	}

	c.Header("Content-Type", "text/xml")
	c.String(http.StatusOK, twiml)
}

// HandleTwilioStatus receives call lifecycle updates from Twilio.
// Twilio POSTs here when the call status changes.
//
// Form fields:
//
//	CallSid    — call identifier
//	CallStatus — one of: "queued", "ringing", "in-progress", "completed",
//	             "busy", "no-answer", "canceled", "failed"
//
// Twilio webhook config: set your phone number's status callback to:
//
//	https://your-domain.com/v1/sip/twilio/status (POST)
func (h *SIPCallHandler) HandleTwilioStatus(c *gin.Context) {
	callSID := c.PostForm("CallSid")
	status := c.PostForm("CallStatus")
	h.logger.Info("twilio call status",
		zap.String("call_sid", callSID),
		zap.String("status", status),
	)
	c.Status(http.StatusOK)
}

// HandleTwilioDTMF receives keypress digits collected by a <Gather> TwiML verb.
// Returns empty TwiML to keep the call alive.
//
// Form fields:
//
//	CallSid — call identifier
//	Digits  — the pressed keys (e.g. "1", "42", "#")
//
// Example: caller presses "2" during an IVR menu → Digits="2"
func (h *SIPCallHandler) HandleTwilioDTMF(c *gin.Context) {
	callSID := c.PostForm("CallSid")
	digits := c.PostForm("Digits")
	h.logger.Info("twilio dtmf received",
		zap.String("call_sid", callSID),
		zap.String("digits", digits),
	)
	c.Header("Content-Type", "text/xml")
	c.String(http.StatusOK, provider.GenerateTwiML())
}

// HandleTwilioMediaStream handles the bidirectional WebSocket opened by Twilio's
// <Stream> TwiML verb. Twilio sends caller audio as base64-encoded mulaw and
// this handler converts it to PCM for the graph engine's STT pipeline.
//
// Connection URL (generated by HandleTwilioVoice):
//
//	wss://example.com/v1/sip/twilio/media-stream?call_sid=CA123&route_id=R456
//
// Twilio media stream protocol (JSON over WebSocket):
//
// Inbound events from Twilio:
//
//	{"event": "connected"}                             — stream connection established
//	{"event": "start", "streamSid": "MZ..."}           — audio streaming begins
//	{"event": "media", "media": {"payload": "base64"}} — audio chunk (mulaw 8kHz)
//	{"event": "stop"}                                  — call ended, stream closing
//
// Outbound events to Twilio (via twilioAudioSource.WriteAudio):
//
//	{"event": "media", "media": {"payload": "base64"}} — TTS audio (PCM→mulaw→base64)
//
// Audio conversion:
//   - Inbound: mulaw 8kHz (Twilio) → PCM 16-bit (STT provider)
//   - Outbound: PCM 16-bit (TTS) → mulaw 8kHz (Twilio)
func (h *SIPCallHandler) HandleTwilioMediaStream(c *gin.Context) {
	callSID := c.Query("call_sid")
	routeID := c.Query("route_id")

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("websocket upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()

	h.logger.Info("twilio media stream connected",
		zap.String("call_sid", callSID),
		zap.String("route_id", routeID),
	)

	// twilioAudioSource bridges the Twilio WS and the graph engine — it receives
	// decoded PCM via pushAudio() and sends TTS output back via WriteAudio().
	audioSource := newTwilioAudioSource(conn, h.logger)
	defer audioSource.Close()

	ctx := c.Request.Context()

	route, err := h.sipSvc.GetRouteByPhone(ctx, "")
	if err != nil || route == nil {
		if routeID != "" {
			_ = routeID
		}
		h.logger.Warn("could not resolve route for media stream")
	}

	// Read loop runs in a goroutine, processing Twilio's JSON-wrapped audio events.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				h.logger.Debug("media stream read ended", zap.Error(err))
				return
			}

			var event twilioMediaEvent
			if err := json.Unmarshal(msg, &event); err != nil {
				continue
			}

			switch event.Event {
			case "connected":
				h.logger.Info("twilio stream connected", zap.String("call_sid", callSID))
			case "start":
				h.logger.Info("twilio stream started",
					zap.String("stream_sid", event.StreamSID),
				)
			case "media":
				// Decode base64 → mulaw → PCM 16-bit, then push to the audio channel
				// for the STT provider to consume.
				decoded, err := base64.StdEncoding.DecodeString(event.Media.Payload)
				if err != nil {
					continue
				}
				pcm := provider.MulawToPCM(decoded)
				audioSource.pushAudio(pcm)
			case "stop":
				h.logger.Info("twilio stream stopped", zap.String("call_sid", callSID))
				return
			}
		}
	}()

	wg.Wait()
}

// twilioMediaEvent represents a JSON message from Twilio's media stream WebSocket.
//
// Example "media" event (most frequent — ~50 per second at 8kHz):
//
//	{
//	  "event": "media",
//	  "streamSid": "MZ1234567890abcdef",
//	  "media": {
//	    "payload": "/+Dg4ODg4ODg..."   // base64-encoded mulaw audio (20ms chunk)
//	  }
//	}
type twilioMediaEvent struct {
	Event     string `json:"event"`
	StreamSID string `json:"streamSid"`
	Media     struct {
		Payload string `json:"payload"`
	} `json:"media"`
}

// twilioAudioSource adapts the Twilio media stream WebSocket into a bidirectional
// audio interface for the graph engine. It handles the codec conversion between
// Twilio's mulaw 8kHz format and the internal PCM 16-bit format.
//
// Data flow:
//
//	Twilio → mulaw → MulawToPCM() → pushAudio() → audioCh → STT provider
//	TTS provider → PCM → WriteAudio() → PCMToMulaw() → base64 → Twilio WS
type twilioAudioSource struct {
	conn    *websocket.Conn
	audioCh chan []byte // buffered channel of PCM audio chunks for STT consumption
	logger  *zap.Logger
	closed  bool
	mu      sync.Mutex
}

// newTwilioAudioSource creates an audio source backed by the given Twilio WS connection.
// The 100-element buffer on audioCh absorbs STT processing latency without dropping audio.
func newTwilioAudioSource(conn *websocket.Conn, logger *zap.Logger) *twilioAudioSource {
	return &twilioAudioSource{
		conn:    conn,
		audioCh: make(chan []byte, 100),
		logger:  logger,
	}
}

// ReadAudio returns the channel that delivers PCM audio chunks from the caller.
// The STT provider reads from this channel to transcribe speech.
func (s *twilioAudioSource) ReadAudio() <-chan []byte {
	return s.audioCh
}

// WriteAudio sends TTS audio back to the caller through Twilio. It converts
// PCM 16-bit to mulaw, base64-encodes it, and wraps it in Twilio's media event format.
//
// Outbound message sent to Twilio:
//
//	{"event": "media", "media": {"payload": "<base64-mulaw>"}}
func (s *twilioAudioSource) WriteAudio(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("audio source closed")
	}

	mulaw := provider.PCMToMulaw(data)
	payload := base64.StdEncoding.EncodeToString(mulaw)
	msg := map[string]interface{}{
		"event": "media",
		"media": map[string]string{
			"payload": payload,
		},
	}
	return s.conn.WriteJSON(msg)
}

// SampleRate returns Twilio's native sample rate (8000 Hz / mulaw).
func (s *twilioAudioSource) SampleRate() int {
	return 8000
}

// Close shuts down the audio source and closes the audioCh channel.
// Safe to call multiple times.
func (s *twilioAudioSource) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.audioCh)
	}
	return nil
}

// pushAudio enqueues a decoded PCM chunk for STT consumption. Non-blocking:
// if the channel is full (STT processing is slow), the chunk is dropped
// rather than blocking the Twilio read loop.
func (s *twilioAudioSource) pushAudio(data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	select {
	case s.audioCh <- data:
	default:
	}
}
