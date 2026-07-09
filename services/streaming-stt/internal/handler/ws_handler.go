package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
	"github.com/unifiedvoice/services/streaming-stt/internal/service"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return checkWebSocketOrigin(r)
	},
}

func checkWebSocketOrigin(r *http.Request) bool {
	env := os.Getenv("CORS_ALLOWED_ORIGINS")
	if env == "" {
		return true
	}
	origin := r.Header.Get("Origin")
	for _, o := range strings.Split(env, ",") {
		if strings.EqualFold(strings.TrimSpace(o), origin) {
			return true
		}
	}
	return false
}

func RegisterRoutes(router *gin.Engine, svc service.StreamingSTTService, jwtValidator auth.TokenValidator) {
	router.GET("/v1/stream/stt", handleStreamSTT(svc, jwtValidator))
}

func handleStreamSTT(svc service.StreamingSTTService, jwtValidator auth.TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := observability.Logger()

		// Extract JWT from query param
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "UNAUTHORIZED", "message": "token required"},
			})
			return
		}

		// Validate JWT
		userCtx, err := jwtValidator.ValidateJWT(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "UNAUTHORIZED", "message": "invalid or expired token"},
			})
			return
		}

		// Upgrade to WebSocket
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			logger.Error("failed to upgrade websocket", zap.Error(err))
			return
		}
		defer conn.Close()

		// Read first message for SessionConfig
		_, message, err := conn.ReadMessage()
		if err != nil {
			logger.Error("failed to read config message", zap.Error(err))
			_ = sendErrorMessage(conn, "CONFIG_ERROR", "failed to read config")
			return
		}

		var config domain.SessionConfig
		if err := json.Unmarshal(message, &config); err != nil {
			logger.Error("failed to parse config", zap.Error(err))
			_ = sendErrorMessage(conn, "INVALID_CONFIG", "invalid config format")
			return
		}

		// Start session
		session, err := svc.StartSession(c.Request.Context(), userCtx.TenantID, userCtx.UserID, config.Language)
		if err != nil {
			logger.Error("failed to start session", zap.Error(err))
			_ = sendErrorMessage(conn, "SESSION_ERROR", "failed to start session")
			return
		}

		sessionID := session.SessionID
		logger.Info("session started", zap.String("session_id", sessionID), zap.String("tenant_id", userCtx.TenantID))

		// Send session started confirmation
		_ = conn.WriteJSON(gin.H{
			"type":       "session_started",
			"session_id": sessionID,
		})

		// Main message loop
		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					logger.Error("websocket error", zap.Error(err))
				}
				// Cleanup on disconnect
				cleanupSession(c.Request.Context(), svc, sessionID, logger)
				break
			}

			if messageType == websocket.BinaryMessage {
				// Audio data
				logger.Info("audio chunk received", zap.Int("bytes", len(message)))
				partial, final, err := svc.ProcessAudioChunk(c.Request.Context(), sessionID, message)
				if err != nil {
					logger.Warn("chunk processing error, will retry on next chunk", zap.Error(err))
					continue
				}

				// Send partial result
				if partial != nil {
					logger.Info("sending partial to browser", zap.String("text", partial.Text[:min(len(partial.Text), 60)]))
					if err := conn.WriteJSON(partial); err != nil {
						logger.Error("failed to send partial result", zap.Error(err))
						cleanupSession(c.Request.Context(), svc, sessionID, logger)
						break
					}
				}

				// Send final result if available
				if final != nil {
					logger.Info("sending final to browser", zap.String("text", final.Text[:min(len(final.Text), 60)]))
					if err := conn.WriteJSON(final); err != nil {
						logger.Error("failed to send final result", zap.Error(err))
						cleanupSession(c.Request.Context(), svc, sessionID, logger)
						break
					}
				}

			} else if messageType == websocket.TextMessage {
				// Control message
				var controlMsg map[string]interface{}
				if err := json.Unmarshal(message, &controlMsg); err != nil {
					logger.Error("failed to parse control message", zap.Error(err))
					continue
				}

				msgType, ok := controlMsg["type"].(string)
				if !ok {
					continue
				}

				if msgType == "end_of_stream" {
					// End session
					sessionEnd, err := svc.EndSession(c.Request.Context(), sessionID)
					if err != nil {
						logger.Error("failed to end session", zap.Error(err))
						_ = sendErrorMessage(conn, "SESSION_ERROR", "failed to end session")
					} else {
						// Send session_end message
						if err := conn.WriteJSON(sessionEnd); err != nil {
							logger.Error("failed to send session_end", zap.Error(err))
						}
					}

					logger.Info("session ended", zap.String("session_id", sessionID))
					conn.Close()
					break
				}
			}
		}
	}
}

func sendErrorMessage(conn *websocket.Conn, code string, message string) error {
	return conn.WriteJSON(domain.ErrorMessage{
		Type:    "error",
		Code:    code,
		Message: message,
	})
}

func cleanupSession(ctx context.Context, svc service.StreamingSTTService, sessionID string, logger *zap.Logger) {
	// Attempt to end the session gracefully
	_, err := svc.EndSession(ctx, sessionID)
	if err != nil {
		// Session may not exist, which is fine
		if !strings.Contains(err.Error(), "not found") {
			logger.Error("failed to cleanup session", zap.String("session_id", sessionID), zap.Error(err))
		}
	}
}
