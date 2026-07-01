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

func (h *SIPCallHandler) RegisterRoutes(r *gin.Engine) {
	sip := r.Group("/v1/sip")
	{
		sip.POST("/twilio/voice", h.HandleTwilioVoice)
		sip.POST("/twilio/status", h.HandleTwilioStatus)
		sip.POST("/twilio/dtmf", h.HandleTwilioDTMF)
		sip.GET("/twilio/media-stream", h.HandleTwilioMediaStream)
	}
}

func (h *SIPCallHandler) HandleTwilioVoice(c *gin.Context) {
	callSID := c.PostForm("CallSid")
	from := c.PostForm("From")
	to := c.PostForm("To")

	h.logger.Info("twilio inbound call",
		zap.String("call_sid", callSID),
		zap.String("from", from),
		zap.String("to", to),
	)

	route, err := h.sipSvc.GetRouteByPhone(c.Request.Context(), to)
	if err != nil || route == nil {
		h.logger.Warn("no route for phone number", zap.String("to", to))
		c.Header("Content-Type", "text/xml")
		c.String(http.StatusOK, provider.GenerateTwiML(
			provider.TwiMLSay("Sorry, this number is not configured. Goodbye."),
		))
		return
	}

	scheme := "wss"
	if c.Request.TLS == nil {
		scheme = "ws"
	}
	host := c.Request.Host
	streamURL := fmt.Sprintf("%s://%s/v1/sip/twilio/media-stream?call_sid=%s&route_id=%s",
		scheme, host, callSID, route.ID)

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

func (h *SIPCallHandler) HandleTwilioStatus(c *gin.Context) {
	callSID := c.PostForm("CallSid")
	status := c.PostForm("CallStatus")
	h.logger.Info("twilio call status",
		zap.String("call_sid", callSID),
		zap.String("status", status),
	)
	c.Status(http.StatusOK)
}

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

type twilioMediaEvent struct {
	Event     string `json:"event"`
	StreamSID string `json:"streamSid"`
	Media     struct {
		Payload string `json:"payload"`
	} `json:"media"`
}

type twilioAudioSource struct {
	conn       *websocket.Conn
	audioCh    chan []byte
	logger     *zap.Logger
	closed     bool
	mu         sync.Mutex
}

func newTwilioAudioSource(conn *websocket.Conn, logger *zap.Logger) *twilioAudioSource {
	return &twilioAudioSource{
		conn:    conn,
		audioCh: make(chan []byte, 100),
		logger:  logger,
	}
}

func (s *twilioAudioSource) ReadAudio() <-chan []byte {
	return s.audioCh
}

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

func (s *twilioAudioSource) SampleRate() int {
	return 8000
}

func (s *twilioAudioSource) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.audioCh)
	}
	return nil
}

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
