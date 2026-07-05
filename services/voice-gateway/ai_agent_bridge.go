package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// AIAgentBridge connects a SIP/RTP call to an agent-engine AI agent
// via WebSocket. It translates between G.711 8kHz telephony audio and
// PCM Int16 16kHz that the agent-engine expects.
//
// Audio flow:
//   Caller RTP (G.711 PCMU 8kHz)
//     → DecodeG711 → resample 8→16kHz → WebSocket binary → agent-engine
//   agent-engine TTS (PCM Int16 16kHz)
//     → WebSocket binary → resample 16→8kHz → EncodeG711 → RTP to caller

type AIAgentBridge struct {
	callID      string
	agentID     string
	tenantID    string
	sessionID   string
	wsConn      *websocket.Conn
	rtpListener *RTPListener
	pcmIn       <-chan []byte
	sipSession  *siprecRTPSession
	sipServer   *SIPServer
	gw          *gateway
	cancel      context.CancelFunc
	log         *slog.Logger

	mu                 sync.Mutex
	ttsSuppressSTT     bool
	closed             bool
	transferredToQueue bool

	callerNumber string
	calledNumber string
	startTime    time.Time
	transcript   []transcriptEntry

	binaryFrames int
	binaryBytes  int64
	pcmForwarded int
}

type transcriptEntry struct {
	Speaker string `json:"speaker"`
	Text    string `json:"text"`
	Time    string `json:"time"`
}

type agentEngineEvent struct {
	Type       string `json:"type"`
	Text       string `json:"text,omitempty"`
	Token      string `json:"token,omitempty"`
	SessionID  string `json:"session_id,omitempty"`
	AgentName  string `json:"agent_name,omitempty"`
	ToolName   string `json:"tool_name,omitempty"`
	CallID     string `json:"call_id,omitempty"`
	Status     string `json:"status,omitempty"`
	Code       string `json:"code,omitempty"`
	Message    string `json:"message,omitempty"`
	EndReason  string `json:"end_reason,omitempty"`
	TurnCount  int    `json:"turn_count,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
	Target     string `json:"target,omitempty"`
	Mode       string `json:"mode,omitempty"`
}

func NewAIAgentBridge(gw *gateway, sipServer *SIPServer, callID, agentID, tenantID string,
	rtpListener *RTPListener, sipSession *siprecRTPSession,
	callerNumber, calledNumber string, pcmIn <-chan []byte) *AIAgentBridge {

	return &AIAgentBridge{
		callID:       callID,
		agentID:      agentID,
		tenantID:     tenantID,
		rtpListener:  rtpListener,
		pcmIn:        pcmIn,
		sipSession:   sipSession,
		sipServer:    sipServer,
		gw:           gw,
		callerNumber: callerNumber,
		calledNumber: calledNumber,
		startTime:    time.Now(),
		log:          slog.With("call_id", callID, "agent_id", agentID, "bridge", "ai_agent"),
	}
}

// Start connects to agent-engine and begins bidirectional audio bridging.
func (b *AIAgentBridge) Start(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	b.cancel = cancel

	if err := b.connectToAgentEngine(ctx); err != nil {
		cancel()
		return fmt.Errorf("agent-engine connect: %w", err)
	}

	b.log.Info("AI agent bridge started", "caller", b.callerNumber, "called", b.calledNumber)

	b.rtpListener.SetDTMFCallback(b.onDTMF)

	go b.rtpToAgent(ctx)
	go b.agentToRTP(ctx)

	go func() {
		<-ctx.Done()
		b.Close("context_cancelled")
	}()

	return nil
}

func (b *AIAgentBridge) connectToAgentEngine(ctx context.Context) error {
	agentEngineURL := envOr("AGENT_ENGINE_URL", "http://agent-engine:8097")
	agentEngineURL = strings.Replace(agentEngineURL, "http://", "ws://", 1)
	agentEngineURL = strings.Replace(agentEngineURL, "https://", "wss://", 1)

	token := os.Getenv("AGENT_ENGINE_SERVICE_TOKEN")
	if token == "" {
		return fmt.Errorf("AGENT_ENGINE_SERVICE_TOKEN not set")
	}

	wsURL := fmt.Sprintf("%s/v1/agents/%s/connect?token=%s", agentEngineURL, b.agentID, token)

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, resp, err := dialer.DialContext(ctx, wsURL, http.Header{})
	if err != nil {
		if resp != nil {
			b.log.Error("agent-engine WebSocket failed", "status", resp.StatusCode, "err", err)
		}
		return err
	}

	b.wsConn = conn
	b.log.Info("connected to agent-engine", "url", agentEngineURL)
	return nil
}

// rtpToAgent reads PCM from the shared pcmIn channel (fed by sipserver's
// ReceiveAndDecode) and forwards to agent-engine via WebSocket.
func (b *AIAgentBridge) rtpToAgent(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case pcm, ok := <-b.pcmIn:
			if !ok {
				return
			}

			b.mu.Lock()
			suppress := b.ttsSuppressSTT
			b.pcmForwarded++
			first := b.pcmForwarded == 1
			b.mu.Unlock()

			if first {
				b.log.Info("first PCM chunk forwarded to agent-engine", "bytes", len(pcm))
			}

			if suppress {
				continue
			}

			if b.wsConn == nil {
				continue
			}

			if err := b.wsConn.WriteMessage(websocket.BinaryMessage, pcm); err != nil {
				b.log.Error("write to agent-engine", "err", err)
				b.Close("ws_write_error")
				return
			}
		}
	}
}

// agentToRTP reads from the agent-engine WebSocket and handles events/audio.
func (b *AIAgentBridge) agentToRTP(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if b.wsConn == nil {
			return
		}

		messageType, message, err := b.wsConn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				b.log.Error("agent-engine read error", "err", err)
			}
			b.Close("ws_read_error")
			return
		}

		if messageType == websocket.BinaryMessage {
			b.mu.Lock()
			b.binaryFrames++
			b.binaryBytes += int64(len(message))
			frameNum := b.binaryFrames
			b.mu.Unlock()

			if frameNum == 1 {
				b.log.Info("first binary frame from agent-engine",
					"bytes", len(message), "remote_rtp", b.rtpListener.RemoteAddrStr())
			}

			if err := b.rtpListener.SendPCM(message); err != nil {
				if frameNum <= 3 {
					b.log.Warn("rtp send failed", "err", err, "frame", frameNum)
				}
			} else if frameNum == 1 {
				b.log.Info("first RTP packet sent to caller")
			}

		} else if messageType == websocket.TextMessage {
			var event agentEngineEvent
			if err := json.Unmarshal(message, &event); err != nil {
				b.log.Debug("parse event", "err", err)
				continue
			}
			b.handleEvent(ctx, &event)
		}
	}
}

func (b *AIAgentBridge) onDTMF(evt *DTMFEvent) {
	b.log.Info("DTMF detected", "digit", evt.Digit, "duration_ms", evt.Duration)
	if b.wsConn == nil {
		return
	}
	msg := map[string]string{"type": "dtmf_input", "digit": evt.Digit}
	if err := b.wsConn.WriteJSON(msg); err != nil {
		b.log.Error("send DTMF to agent-engine", "err", err)
	}
}

func (b *AIAgentBridge) handleEvent(ctx context.Context, event *agentEngineEvent) {
	switch event.Type {
	case "session_started":
		b.sessionID = event.SessionID
		b.log.Info("agent session started", "session_id", event.SessionID, "agent_name", event.AgentName)

	case "transcript_partial":
		// Partial STT — no action needed

	case "transcript_final":
		b.log.Info("caller said", "text", event.Text)
		b.mu.Lock()
		b.transcript = append(b.transcript, transcriptEntry{
			Speaker: "caller",
			Text:    event.Text,
			Time:    time.Now().Format(time.RFC3339),
		})
		b.mu.Unlock()

	case "llm_token":
		// Streaming LLM text — accumulate for transcript

	case "tts_start":
		b.mu.Lock()
		b.ttsSuppressSTT = true
		b.mu.Unlock()

	case "tts_end":
		b.mu.Lock()
		b.ttsSuppressSTT = false
		b.mu.Unlock()

	case "tts_stop":
		// Barge-in: agent-engine stopped TTS
		b.mu.Lock()
		b.ttsSuppressSTT = false
		b.mu.Unlock()

	case "tool_call_start":
		b.log.Info("tool call started", "tool", event.ToolName, "call_id", event.CallID)
		b.handleToolCall(ctx, event)

	case "tool_call_end":
		b.log.Info("tool call completed", "call_id", event.CallID, "status", event.Status)

	case "session_end":
		b.log.Info("agent session ended", "reason", event.EndReason, "turns", event.TurnCount)
		b.Close("session_end")

	case "error":
		b.log.Error("agent-engine error", "code", event.Code, "message", event.Message)

	case "transfer_call":
		b.log.Info("transfer_call event received", "target", event.Target, "mode", event.Mode)
		if event.Target != "" && b.gw != nil && b.gw.queueMgr != nil {
			queueName := event.Target
			if len(queueName) > 0 {
				queueName = strings.ToUpper(queueName[:1]) + queueName[1:]
			}
			b.mu.Lock()
			b.transferredToQueue = true
			b.mu.Unlock()

			b.gw.queueMgr.AddCaller(queueName, queueEntry{
				ID:       fmt.Sprintf("q-%d", time.Now().UnixNano()),
				CallID:   b.callID,
				Number:   b.callerNumber,
				Reason:   "IVR transfer",
				Priority: "normal",
			})
			b.log.Info("caller added to queue", "queue", queueName, "caller", b.callerNumber)

			if b.gw.announcer != nil && b.sipSession != nil && b.sipSession.copilot != nil {
				b.gw.announcer.StartAnnouncements(b.callID, queueName, b.sipSession.copilot)
			}

			// AI agent's job is done — close bridge to free agent-engine resources.
			// SIP/RTP stays alive because transferredToQueue is set.
			go b.Close("transfer_to_queue")
		}

	case "trace":
		// Graph execution trace — ignore at bridge level
	}
}

func (b *AIAgentBridge) handleToolCall(ctx context.Context, event *agentEngineEvent) {
	switch event.ToolName {
	case "transfer_call":
		b.log.Info("AI agent requesting call transfer")
		// Transfer will be handled when the tool result comes back with a target

	case "call_control":
		b.log.Info("AI agent requesting call control")

	case "hangup":
		b.log.Info("AI agent requesting hangup")
		go func() {
			time.Sleep(500 * time.Millisecond)
			b.Close("agent_hangup")
		}()

	case "collect_dtmf":
		b.log.Info("AI agent requesting DTMF collection")

	case "outbound_dial":
		b.log.Info("AI agent requesting outbound dial")
	}
}

// Close tears down the bridge. If the call was transferred to a queue,
// keeps the SIP/RTP alive so the caller can wait for an agent.
func (b *AIAgentBridge) Close(reason string) {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	transcript := b.transcript
	queued := b.transferredToQueue
	b.mu.Unlock()

	b.log.Info("closing AI agent bridge", "reason", reason, "queued", queued,
		"duration", time.Since(b.startTime),
		"binary_frames_received", b.binaryFrames, "binary_bytes", b.binaryBytes,
		"pcm_forwarded", b.pcmForwarded)

	// Send end_session to agent-engine
	if b.wsConn != nil {
		b.wsConn.WriteJSON(map[string]string{"type": "end_session"})
		b.wsConn.Close()
	}

	// Cancel the bridge context (stops rtpToAgent/agentToRTP goroutines)
	if b.cancel != nil {
		b.cancel()
	}

	// Clear DTMF callback so the RTP listener doesn't fire into a closed bridge
	if b.rtpListener != nil {
		b.rtpListener.SetDTMFCallback(nil)
	}

	if queued {
		// Transferred to queue: keep SIP/RTP alive for queue announcements.
		// The call will be torn down when an agent picks from the queue or caller hangs up.
		b.log.Info("call handed off to queue, keeping SIP/RTP alive")
	} else {
		// Normal close: tear down the full call
		if b.rtpListener != nil {
			b.rtpListener.Close()
		}
		if b.sipServer != nil {
			b.sipServer.SendBYE(b.callID)
		}
	}

	// Save call record
	duration := int(time.Since(b.startTime).Seconds())
	b.saveCallRecord(duration, reason, transcript)
}

func (b *AIAgentBridge) saveCallRecord(duration int, reason string, transcript []transcriptEntry) {
	if database == nil {
		return
	}

	transcriptJSON, _ := json.Marshal(transcript)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := database.DB().ExecContext(ctx,
		`INSERT INTO calls (caller_number, called_number, mode, status, duration, tenant_id, transcript)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		b.callerNumber, b.calledNumber, "ai_agent", "completed", duration, b.tenantID, transcriptJSON)
	if err != nil {
		b.log.Error("save call record", "err", err)
	}

	if b.gw != nil && b.gw.usagePub != nil {
		b.gw.usagePub.PublishCallUsage(b.callID, b.tenantID, duration, "ai_agent", 0, b.callerNumber)
	}
}
