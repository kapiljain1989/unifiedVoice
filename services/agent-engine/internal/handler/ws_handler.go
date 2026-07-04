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

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  8192,
	WriteBufferSize: 8192,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WSHandler struct {
	agentSvc    service.AgentService
	graphEngine service.GraphExecutionEngine
	sessionMgr  service.SessionManager
	credSvc     service.CredentialService
	dbSvc       service.DatabaseService
	logger      *zap.Logger
}

func NewWSHandler(
	agentSvc service.AgentService,
	graphEngine service.GraphExecutionEngine,
	sessionMgr service.SessionManager,
	credSvc service.CredentialService,
	dbSvc service.DatabaseService,
) *WSHandler {
	return &WSHandler{
		agentSvc:    agentSvc,
		graphEngine: graphEngine,
		sessionMgr:  sessionMgr,
		credSvc:     credSvc,
		dbSvc:       dbSvc,
		logger:      observability.Logger().Named("ws-handler"),
	}
}

func (h *WSHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	r.GET("/v1/agents/:agent_id/connect", h.handleConnect(validator))
}

func (h *WSHandler) handleConnect(validator auth.TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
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

		if agent.Status != domain.AgentDeployed && agent.Status != domain.AgentDraft {
			c.JSON(http.StatusConflict, gin.H{"error": "agent not deployed"})
			return
		}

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

		session, err := h.sessionMgr.CreateSession(c.Request.Context(), agentID, versionNum, tenantID, userCtx.UserID, clientInfo)
		if err != nil {
			h.logger.Error("failed to create session", zap.Error(err))
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "session limit reached"})
			return
		}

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

		execSession := &service.ExecutionSession{
			SessionID:       session.SessionID,
			TenantID:        tenantID,
			UserID:          userCtx.UserID,
			Graph:           compiledGraph,
			DatabaseService: h.dbSvc,
			Variables:       make(domain.SessionVariables),
			AudioBuffer:     service.NewAudioBuffer(),
			MaxToolCalls:    5,
		}

		_ = conn.WriteJSON(domain.OutSessionStarted{
			Type:      "session_started",
			SessionID: session.SessionID,
			AgentName: agent.Name,
			Version:   version.Version,
		})

		audioOut := make(chan []byte, 100)
		traceOut := make(chan domain.OutTraceEvent, 50)
		textOut := make(chan domain.OutLLMToken, 100)
		jsonOut := make(chan interface{}, 100)
		execSession.TextOut = textOut

		go h.writeLoop(ctx, conn, audioOut, traceOut, textOut, jsonOut, session.SessionID)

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

		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				h.logger.Info("websocket read ended", zap.String("session_id", session.SessionID), zap.Error(err))
				break
			}

			idleTimer.Reset(idleTimeout)

			if messageType == websocket.BinaryMessage {
				partial, final, err := h.graphEngine.RouteAudioChunk(ctx, execSession, message)
				if err != nil {
					h.logger.Error("audio processing error", zap.String("session_id", session.SessionID), zap.Error(err))
					jsonOut <- domain.OutError{Type: "error", Code: "PROCESSING_ERROR", Message: err.Error()}
					continue
				}

				if execSession.AudioBuffer != nil && !execSession.AudioBuffer.IsEmpty() && partial != nil {
					h.graphEngine.HandleBargeIn(ctx, execSession)
					jsonOut <- domain.OutTTSStop{Type: "tts_stop"}
				}

				if partial != nil {
					jsonOut <- partial
				}

				if final != nil {
					jsonOut <- final
					go func(text string) {
						jsonOut <- domain.OutTTSStart{Type: "tts_start"}
						if err := h.graphEngine.ExecuteTurn(ctx, execSession, text, audioOut, traceOut); err != nil {
							h.logger.Error("turn execution error", zap.String("session_id", session.SessionID), zap.Error(err))
							jsonOut <- domain.OutError{Type: "error", Code: "TURN_ERROR", Message: err.Error()}
						}
						h.logger.Info("ExecuteTurn returned", zap.String("session_id", session.SessionID), zap.Bool("flow_complete", execSession.FlowComplete))
						jsonOut <- domain.OutTTSEnd{Type: "tts_end"}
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
				var inbound domain.InboundMessage
				if err := json.Unmarshal(message, &inbound); err != nil {
					continue
				}

				switch inbound.Type {
				case "end_session":
					goto cleanup
				case "pause_audio":
					// pause STT processing
				case "resume_audio":
					// resume STT processing
				case "update_variables":
					var msg domain.ControlUpdateVars
					json.Unmarshal(message, &msg)
					for k, v := range msg.Variables {
						execSession.Variables[k] = v
					}
				case "text_input":
					var msg struct {
						Type string `json:"type"`
						Text string `json:"text"`
					}
					json.Unmarshal(message, &msg)
					if msg.Text != "" {
						idleTimer.Reset(idleTimeout)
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

	cleanup:
		h.logger.Info("cleanup started", zap.String("session_id", session.SessionID), zap.Bool("flow_complete", execSession.FlowComplete))
		h.graphEngine.Shutdown(context.Background(), execSession)
		if !execSession.FlowComplete {
			durationMs := time.Since(sessionStart).Milliseconds()
			jsonOut <- domain.OutSessionEnd{
				Type:       "session_end",
				TurnCount:  execSession.TurnNumber,
				DurationMs: durationMs,
				EndReason:  "session_end",
			}
		}
		close(jsonOut)
		time.Sleep(500 * time.Millisecond)
		cancel()
		conn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		h.sessionMgr.EndSession(context.Background(), session.SessionID, domain.EndReasonUserHangup)
	}
}

func (h *WSHandler) writeLoop(ctx context.Context, conn *websocket.Conn, audioOut <-chan []byte, traceOut <-chan domain.OutTraceEvent, textOut <-chan domain.OutLLMToken, jsonOut <-chan interface{}, sessionID string) {
	for {
		select {
		case <-ctx.Done():
			return
		case chunk, ok := <-audioOut:
			if !ok {
				return
			}
			if err := conn.WriteMessage(websocket.BinaryMessage, chunk); err != nil {
				h.logger.Error("failed to write audio", zap.String("session_id", sessionID), zap.Error(err))
				return
			}
		case trace, ok := <-traceOut:
			if !ok {
				return
			}
			if err := conn.WriteJSON(trace); err != nil {
				h.logger.Error("failed to write trace", zap.String("session_id", sessionID), zap.Error(err))
				return
			}
		case token, ok := <-textOut:
			if !ok {
				return
			}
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
