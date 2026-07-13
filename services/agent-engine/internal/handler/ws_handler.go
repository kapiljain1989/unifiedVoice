package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

// wsUpgrader configures the HTTP → WebSocket upgrade. 8KB buffers accommodate
// PCM audio chunks (typically 3200 bytes for 100ms of 16kHz 16-bit mono).
// CheckOrigin allows all origins for dev; restrict in production.
var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  8192,
	WriteBufferSize: 8192,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// WSHandler manages real-time agent sessions over WebSocket. A single connection
// carries both binary audio frames and JSON control/event messages.
//
// Client connection:
//
//	ws://localhost:8097/v1/agents/AGENT_ID/connect?token=JWT_TOKEN&version=2
//
// Inbound (client → server):
//   - Binary frames: PCM 16-bit 16kHz mono audio chunks
//   - Text frames (JSON):
//     {"type": "text_input", "text": "hello"}
//     {"type": "update_variables", "variables": {"customer_id": "123"}}
//     {"type": "pause_audio"}
//     {"type": "resume_audio"}
//     {"type": "end_session"}
//
// Outbound (server → client):
//   - Binary frames: TTS audio chunks (PCM 16-bit 16kHz)
//   - Text frames (JSON): session_started, transcript_partial, transcript_final,
//     llm_token, tool_call_start/end, tts_start/end/stop, trace, session_end, error
type WSHandler struct {
	agentSvc      service.AgentService
	graphEngine   service.GraphExecutionEngine
	sessionMgr    service.SessionManager
	credSvc       service.CredentialService
	dbSvc         service.DatabaseService
	sttCorrector  *service.STTCorrector
	logger        *zap.Logger
}

// NewWSHandler creates a WebSocket handler wired to agent, graph, session,
// credential, database, and STT correction services.
func NewWSHandler(
	agentSvc service.AgentService,
	graphEngine service.GraphExecutionEngine,
	sessionMgr service.SessionManager,
	credSvc service.CredentialService,
	dbSvc service.DatabaseService,
	sttCorrector *service.STTCorrector,
) *WSHandler {
	return &WSHandler{
		agentSvc:      agentSvc,
		graphEngine:   graphEngine,
		sessionMgr:    sessionMgr,
		credSvc:       credSvc,
		dbSvc:         dbSvc,
		sttCorrector:  sttCorrector,
		logger:        observability.Logger().Named("ws-handler"),
	}
}

// RegisterRoutes mounts the WebSocket connect endpoint. JWT validation is done
// manually from the query param (not middleware) because browsers cannot set
// Authorization headers on WebSocket upgrade requests.
//
// Route: GET /v1/agents/:agent_id/connect?token=JWT&version=N
func (h *WSHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	r.GET("/v1/agents/:agent_id/connect", h.handleConnect(validator))
}

// handleConnect is the main WebSocket endpoint handler. It performs the following
// sequence before entering the read loop:
//
//  1. Authenticate: extract and validate JWT from ?token query param
//  2. Load agent: fetch agent by ID, verify it's deployed (or draft for testing)
//  3. Resolve version: use ?version param, or fall back to agent.DeployedVersion
//  4. Compile graph: load the graph definition, resolve all node credentials
//  5. Create session: allocate a tracked session (enforces max_concurrent limit)
//  6. Upgrade to WebSocket: switch from HTTP to persistent WS connection
//  7. Send session_started: notify client with session ID and agent info
//  8. Start write loop: background goroutine multiplexes audio/trace/text/json → WS
//  9. Run greeting turn: if a voiceTrigger node exists, execute an initial empty turn
//  10. Enter read loop: process inbound audio chunks and control messages
//
// Example client connection (JavaScript):
//
//	const ws = new WebSocket(
//	  `ws://localhost:8097/v1/agents/${agentId}/connect?token=${jwt}&version=2`
//	);
//	ws.binaryType = "arraybuffer";
//	ws.onmessage = (e) => {
//	  if (e.data instanceof ArrayBuffer) {
//	    playAudio(e.data); // TTS audio chunk
//	  } else {
//	    const msg = JSON.parse(e.data);
//	    switch (msg.type) {
//	      case "session_started":  console.log("Session:", msg.session_id); break;
//	      case "transcript_final": console.log("User said:", msg.text); break;
//	      case "llm_token":        appendToken(msg.token); break;
//	      case "tts_start":        console.log("Agent speaking..."); break;
//	      case "session_end":      ws.close(); break;
//	    }
//	  }
//	};
//	// Send audio from microphone
//	mediaRecorder.ondataavailable = (e) => ws.send(e.data);
//	// Or send text directly
//	ws.send(JSON.stringify({type: "text_input", text: "Hello"}));
func (h *WSHandler) handleConnect(validator auth.TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		// --- Phase 1: Authentication ---
		// JWT is passed as a query param because browsers cannot set headers on WS upgrades.
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
			return
		}

		userCtx, err := validator.ValidateJWT(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		// --- Phase 2: Agent lookup ---
		// Service-role tokens bypass tenant isolation (used by SIP/campaign internal calls).
		agentID := c.Param("agent_id")

		var agent *domain.Agent
		if userCtx.HasRole("service") {
			agent, err = h.agentSvc.GetGlobal(c.Request.Context(), agentID)
		} else {
			agent, err = h.agentSvc.Get(c.Request.Context(), userCtx.TenantID, agentID)
		}
		if err != nil || agent == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
			return
		}

		tenantID := agent.TenantID

		// Only deployed or draft agents can accept connections.
		if agent.Status != domain.AgentDeployed && agent.Status != domain.AgentDraft {
			c.JSON(http.StatusConflict, gin.H{"error": "agent not deployed"})
			return
		}

		// --- Phase 3: Version resolution ---
		// Explicit ?version=N takes priority; otherwise use the agent's deployed version.
		versionNum := 0
		if v := c.Query("version"); v != "" {
			versionNum, _ = strconv.Atoi(v)
		}
		if versionNum == 0 && agent.DeployedVersion != nil {
			versionNum = *agent.DeployedVersion
		}
		if versionNum == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no version specified and no deployed version"})
			return
		}

		version, err := h.agentSvc.GetVersion(c.Request.Context(), agentID, versionNum)
		if err != nil || version == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "version not found"})
			return
		}

		// --- Phase 4: Graph compilation ---
		// Resolves credentials from the credential store and builds the execution plan.
		credResolver, ok := h.credSvc.(service.CredentialResolver)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "credential service does not support resolution"})
			return
		}
		compiledGraph, err := h.graphEngine.LoadGraph(c.Request.Context(), version.GraphData, credResolver, tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to compile graph"})
			return
		}

		clientInfo := domain.ClientInfo{
			IP:        c.ClientIP(),
			UserAgent: c.Request.UserAgent(),
		}

		// --- Phase 5: Session creation ---
		// SessionManager enforces max_concurrent limit; returns 503 when full.
		session, err := h.sessionMgr.CreateSession(c.Request.Context(), agentID, versionNum, tenantID, userCtx.UserID, clientInfo)
		if err != nil {
			h.logger.Error("failed to create session", zap.Error(err))
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "session limit reached"})
			return
		}

		// --- Phase 6: WebSocket upgrade ---
		conn, err := wsUpgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			h.logger.Error("websocket upgrade failed", zap.Error(err))
			h.sessionMgr.EndSession(c.Request.Context(), session.SessionID, domain.EndReasonError)
			return
		}
		defer conn.Close()

		sessionStart := time.Now()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// --- Phase 7: Build execution session ---
		// ExecutionSession holds all per-session state: compiled graph, variables,
		// audio buffer for STT accumulation, and the tool call limit.
		execSession := &service.ExecutionSession{
			SessionID:       session.SessionID,
			AgentID:         agentID,
			TenantID:        tenantID,
			UserID:          userCtx.UserID,
			Graph:           compiledGraph,
			DatabaseService: h.dbSvc,
			Variables:       make(domain.SessionVariables),
			AudioBuffer:     service.NewAudioBuffer(),
			MaxToolCalls:    5,
			DTMFCh:          make(chan string, 10),
			ControlCh:       make(chan map[string]string, 10),
		}

		// Notify client the session is ready.
		// Client receives: {"type":"session_started","session_id":"01J...","agent_name":"Support Bot","version":2}
		_ = conn.WriteJSON(domain.OutSessionStarted{
			Type:      "session_started",
			SessionID: session.SessionID,
			AgentName: agent.Name,
			Version:   version.Version,
		})

		// --- Phase 8: Start write loop ---
		// Four channels feed the single write goroutine to avoid concurrent writes on the WS conn:
		//   audioOut  — TTS PCM chunks (binary frames)
		//   traceOut  — node enter/exit trace events (JSON)
		//   textOut   — streaming LLM tokens (JSON)
		//   jsonOut   — all other JSON messages (transcript, tts_start/end, errors, session_end)
		audioOut := make(chan []byte, 100)
		traceOut := make(chan domain.OutTraceEvent, 50)
		textOut := make(chan domain.OutLLMToken, 100)
		jsonOut := make(chan interface{}, 100)
		execSession.TextOut = textOut

		go h.writeLoop(ctx, conn, audioOut, traceOut, textOut, jsonOut, session.SessionID)

		// --- Phase 9: Greeting turn ---
		// If the graph has a voiceTrigger node, run an initial turn with empty user text
		// to produce the agent's welcome message (e.g. "Hello, how can I help you?").
		if execSession.Graph.VoiceTrigger.ID != "" {
			go func() {
				h.logger.Info("running initial greeting turn", zap.String("session_id", session.SessionID))
				jsonOut <- domain.OutTTSStart{Type: "tts_start"}
				if err := h.graphEngine.ExecuteTurn(ctx, execSession, "", audioOut, traceOut); err != nil {
					h.logger.Error("greeting turn error", zap.String("session_id", session.SessionID), zap.Error(err))
					jsonOut <- domain.OutError{Type: "error", Code: "GREETING_ERROR", Message: err.Error()}
				}
				h.logger.Info("greeting turn completed", zap.String("session_id", session.SessionID))
				jsonOut <- domain.OutTTSEnd{Type: "tts_end"}
			}()
		}

		// Idle timeout closes the connection if no messages arrive within the window.
		// Configurable per-agent via agent.Settings.IdleTimeoutS; defaults to 5 minutes.
		idleTimeout := time.Duration(agent.Settings.IdleTimeoutS) * time.Second
		if idleTimeout == 0 {
			idleTimeout = 5 * time.Minute
		}
		idleTimer := time.NewTimer(idleTimeout)
		defer idleTimer.Stop()

		go func() {
			select {
			case <-idleTimer.C:
				h.logger.Info("idle timeout", zap.String("session_id", session.SessionID))
				conn.Close()
			case <-ctx.Done():
			}
		}()

		// DTMF debounce: collect digits for a short window before triggering a turn.
		var dtmfDigits []byte
		var dtmfTimer *time.Timer
		const dtmfDebounceMs = 500

		// --- Phase 10: Read loop ---
		// Blocks on conn.ReadMessage(), dispatching binary (audio) and text (JSON control) frames.
		// Every inbound message resets the idle timer. The loop exits on read error (client
		// disconnect, idle timeout close, or network failure) or explicit "end_session" message.
		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				h.logger.Info("websocket read ended", zap.String("session_id", session.SessionID), zap.Error(err))
				break
			}

			idleTimer.Reset(idleTimeout)

			if messageType == websocket.BinaryMessage {
				// Binary frames are PCM audio from the client's microphone.
				// RouteAudioChunk feeds audio to the STT provider and returns:
				//   partial — intermediate transcript (displayed as typing indicator)
				//   final   — completed utterance (triggers a new agent turn)
				partial, final, err := h.graphEngine.RouteAudioChunk(ctx, execSession, message)
				if err != nil {
					h.logger.Error("audio processing error", zap.String("session_id", session.SessionID), zap.Error(err))
					jsonOut <- domain.OutError{Type: "error", Code: "PROCESSING_ERROR", Message: err.Error()}
					continue
				}

				// Barge-in detection: if the user speaks while TTS audio is buffered,
				// cancel the current TTS playback so the agent stops talking.
				if execSession.AudioBuffer != nil && !execSession.AudioBuffer.IsEmpty() && partial != nil {
					h.graphEngine.HandleBargeIn(ctx, execSession)
					jsonOut <- domain.OutTTSStop{Type: "tts_stop"}
				}

				// Send partial transcript: {"type":"transcript_partial","text":"hel"}
				if partial != nil {
					jsonOut <- partial
				}

				// Final transcript triggers a full turn: STT text → LLM → TTS → output.
				// Runs in a goroutine so the read loop can continue accepting audio
				// (important for barge-in during the agent's response).
				if final != nil {
					jsonOut <- final
					go func(text string) {
						if h.sttCorrector != nil && execSession.Graph.STTConfig.EnableCorrection {
							text = h.sttCorrector.Correct(ctx, execSession, text)
						}
						jsonOut <- domain.OutTTSStart{Type: "tts_start"}
						if err := h.graphEngine.ExecuteTurn(ctx, execSession, text, audioOut, traceOut); err != nil {
							h.logger.Error("turn execution error", zap.String("session_id", session.SessionID), zap.Error(err))
							jsonOut <- domain.OutError{Type: "error", Code: "TURN_ERROR", Message: err.Error()}
						}
						h.logger.Info("ExecuteTurn returned", zap.String("session_id", session.SessionID), zap.Bool("flow_complete", execSession.FlowComplete))
						jsonOut <- domain.OutTTSEnd{Type: "tts_end"}
						// If the graph reached an outputEnd node, the flow is complete.
						if execSession.FlowComplete {
							h.logger.Info("sending session_end to jsonOut", zap.String("session_id", session.SessionID))
							durationMs := time.Since(sessionStart).Milliseconds()
							jsonOut <- domain.OutSessionEnd{
								Type:       "session_end",
								TurnCount:  execSession.TurnNumber,
								DurationMs: durationMs,
								EndReason:  "flow_complete",
							}
							h.logger.Info("session_end queued in jsonOut", zap.String("session_id", session.SessionID))
						}
					}(final.Text)
				}

			} else if messageType == websocket.TextMessage {
				// Text frames carry JSON control messages from the client.
				var inbound domain.InboundMessage
				if err := json.Unmarshal(message, &inbound); err != nil {
					continue
				}

				switch inbound.Type {
				case "end_session":
					// Client requests graceful disconnect: ws.send('{"type":"end_session"}')
					goto cleanup

				case "pause_audio":
					// Temporarily stop processing audio (e.g. user muted mic)

				case "resume_audio":
					// Resume processing audio after pause

				case "update_variables":
					// Inject or update session variables at runtime.
					// Example: ws.send('{"type":"update_variables","variables":{"customer_id":"C-123","lang":"es"}}')
					// Variables are available to LLM system prompts and conditional nodes.
					var msg domain.ControlUpdateVars
					json.Unmarshal(message, &msg)
					for k, v := range msg.Variables {
						execSession.Variables[k] = v
					}

				case "dtmf_input":
					var msg struct {
						Type  string `json:"type"`
						Digit string `json:"digit"`
					}
					json.Unmarshal(message, &msg)
					if msg.Digit != "" {
						h.logger.Info("DTMF received", zap.String("session_id", session.SessionID), zap.String("digit", msg.Digit))
						select {
						case execSession.DTMFCh <- msg.Digit:
						default:
						}
						idleTimer.Reset(idleTimeout)

						// Cancel any in-flight TTS (greeting or previous response)
						h.graphEngine.HandleBargeIn(ctx, execSession)
						jsonOut <- domain.OutTTSStop{Type: "tts_stop"}

						// Debounce: collect digits for dtmfDebounceMs before triggering the turn.
						dtmfDigits = append(dtmfDigits, msg.Digit[0])
						if dtmfTimer != nil {
							dtmfTimer.Stop()
						}
						collectedDigits := &dtmfDigits
						dtmfTimer = time.AfterFunc(time.Duration(dtmfDebounceMs)*time.Millisecond, func() {
							digits := string(*collectedDigits)
							*collectedDigits = nil
							h.logger.Info("DTMF debounce fired", zap.String("session_id", session.SessionID), zap.String("digits", digits))
							jsonOut <- domain.OutTTSStart{Type: "tts_start"}
							text := "User pressed: " + digits
							if err := h.graphEngine.ExecuteTurn(ctx, execSession, text, audioOut, traceOut); err != nil {
								h.logger.Error("DTMF turn error", zap.String("session_id", session.SessionID), zap.Error(err))
								jsonOut <- domain.OutError{Type: "error", Code: "TURN_ERROR", Message: err.Error()}
							}
						drainControl:
							for {
								select {
								case evt := <-execSession.ControlCh:
									jsonOut <- evt
								default:
									break drainControl
								}
							}
							jsonOut <- domain.OutTTSEnd{Type: "tts_end"}
							if execSession.FlowComplete {
								durationMs := time.Since(sessionStart).Milliseconds()
								jsonOut <- domain.OutSessionEnd{
									Type:       "session_end",
									TurnCount:  execSession.TurnNumber,
									DurationMs: durationMs,
									EndReason:  "flow_complete",
								}
							}
						})
					}

				case "text_input":
					// Text-based input bypasses STT entirely — used for chat UIs or testing.
					// Example: ws.send('{"type":"text_input","text":"What is my account balance?"}')
					var msg struct {
						Type string `json:"type"`
						Text string `json:"text"`
					}
					json.Unmarshal(message, &msg)
					if msg.Text != "" {
						idleTimer.Reset(idleTimeout)
						// Echo back as transcript_final so the UI shows user input consistently.
						jsonOut <- domain.OutFinalSTT{Type: "transcript_final", Text: msg.Text}
						go func(text string) {
							jsonOut <- domain.OutTTSStart{Type: "tts_start"}
							if err := h.graphEngine.ExecuteTurn(ctx, execSession, text, audioOut, traceOut); err != nil {
								h.logger.Error("turn execution error", zap.String("session_id", session.SessionID), zap.Error(err))
								jsonOut <- domain.OutError{Type: "error", Code: "TURN_ERROR", Message: err.Error()}
							}
							jsonOut <- domain.OutTTSEnd{Type: "tts_end"}
							if execSession.FlowComplete {
								durationMs := time.Since(sessionStart).Milliseconds()
								jsonOut <- domain.OutSessionEnd{
									Type:       "session_end",
									TurnCount:  execSession.TurnNumber,
									DurationMs: durationMs,
									EndReason:  "flow_complete",
								}
							}
						}(msg.Text)
					}
				}
			}
		}

	// --- Cleanup ---
	// Reached on read loop break (disconnect/error) or explicit "end_session" message.
	// Sequence: shutdown providers → send session_end if not already sent → close channels →
	// send WS close frame → record session end in DB + publish lifecycle event.
	cleanup:
		h.logger.Info("cleanup started", zap.String("session_id", session.SessionID), zap.Bool("flow_complete", execSession.FlowComplete))
		// Release STT/TTS/LLM provider resources for this session.
		h.graphEngine.Shutdown(context.Background(), execSession)
		// If the graph didn't reach an outputEnd node, send session_end with "session_end" reason.
		if !execSession.FlowComplete {
			durationMs := time.Since(sessionStart).Milliseconds()
			jsonOut <- domain.OutSessionEnd{
				Type:       "session_end",
				TurnCount:  execSession.TurnNumber,
				DurationMs: durationMs,
				EndReason:  "session_end",
			}
		}
		// Close jsonOut to signal the writeLoop to drain and exit.
		close(jsonOut)
		// Brief wait for the writeLoop to flush the session_end message to the client.
		time.Sleep(500 * time.Millisecond)
		cancel()
		conn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		// Persist session end in DB and publish lifecycle event to Kafka.
		h.sessionMgr.EndSession(context.Background(), session.SessionID, domain.EndReasonUserHangup)
	}
}

// writeLoop is the single goroutine allowed to write to the WebSocket connection.
// It multiplexes four input channels onto the connection, ensuring no concurrent writes:
//
//	audioOut  → binary frames  (TTS PCM chunks sent to client speaker)
//	traceOut  → JSON frames    (node execution traces for debugging UI)
//	textOut   → JSON frames    (streaming LLM tokens: {"type":"llm_token","token":"Hi"})
//	jsonOut   → JSON frames    (all other events: transcript, tts signals, errors, session_end)
//
// The loop exits when ctx is cancelled, any channel is closed, or a session_end message
// is sent (triggering a graceful WS close from the server side).
//
// Channel priority is implicit via select fairness — no channel starves, but audio and
// text tokens may interleave. The client should handle both concurrently (play audio
// while rendering tokens).
func (h *WSHandler) writeLoop(ctx context.Context, conn *websocket.Conn, audioOut <-chan []byte, traceOut <-chan domain.OutTraceEvent, textOut <-chan domain.OutLLMToken, jsonOut <-chan interface{}, sessionID string) {
	for {
		select {
		case <-ctx.Done():
			return

		case chunk, ok := <-audioOut:
			if !ok {
				return
			}
			// TTS audio: sent as binary WS frames (PCM 16-bit 16kHz mono).
			if err := conn.WriteMessage(websocket.BinaryMessage, chunk); err != nil {
				h.logger.Error("failed to write audio", zap.String("session_id", sessionID), zap.Error(err))
				return
			}

		case trace, ok := <-traceOut:
			if !ok {
				return
			}
			// Trace events: {"type":"trace","node_id":"n1","node_type":"llmBrain","event":"enter","duration_ms":0}
			if err := conn.WriteJSON(trace); err != nil {
				h.logger.Error("failed to write trace", zap.String("session_id", sessionID), zap.Error(err))
				return
			}

		case token, ok := <-textOut:
			if !ok {
				return
			}
			// LLM tokens: {"type":"llm_token","token":"Hello"} — streamed word by word.
			if err := conn.WriteJSON(token); err != nil {
				h.logger.Error("failed to write token", zap.String("session_id", sessionID), zap.Error(err))
				return
			}

		case msg, ok := <-jsonOut:
			if !ok {
				return
			}
			if err := conn.WriteJSON(msg); err != nil {
				h.logger.Error("failed to write json", zap.String("session_id", sessionID), zap.Error(err))
				return
			}
			// When session_end is sent, initiate server-side close so the client
			// receives the message before the connection drops.
			if _, isEnd := msg.(domain.OutSessionEnd); isEnd {
				h.logger.Info("session_end sent to client, closing connection", zap.String("session_id", sessionID))
				time.Sleep(200 * time.Millisecond)
				conn.WriteMessage(websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				conn.Close()
				return
			}
		}
	}
}
