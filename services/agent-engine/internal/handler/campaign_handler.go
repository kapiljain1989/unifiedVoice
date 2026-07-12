package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

// CampaignHandler manages batch agent execution campaigns. A campaign runs an
// agent against a set of tasks concurrently (e.g. outbound calling lists,
// batch text processing). Each task is an independent agent turn with its own
// variables, and results are tracked per-task with completion status and metrics.
//
// Campaign lifecycle:
//
//	Start (idle → running) → tasks execute concurrently → all done → completed
//	                       → Stop (running → stopped)
//	                       → Reset (any → idle, clears task log)
//
// Real-time monitoring is available via a WebSocket stream that delivers
// task events and TTS audio as they happen.
type CampaignHandler struct {
	svc    service.CampaignService
	logger *zap.Logger
}

// NewCampaignHandler creates a campaign management handler.
//
// Example (from cmd/server/main.go):
//
//	campaignHandler := handler.NewCampaignHandler(campaignSvc)
//	campaignHandler.RegisterRoutes(router, jwtValidator)
func NewCampaignHandler(svc service.CampaignService) *CampaignHandler {
	return &CampaignHandler{
		svc:    svc,
		logger: observability.Logger().Named("campaign-handler"),
	}
}

// RegisterRoutes mounts campaign management endpoints with JWT middleware.
// The stream endpoint uses query-param JWT auth (same pattern as WebSocket handler).
//
// Routes:
//
//	POST /v1/campaigns/start              — Start a campaign
//	POST /v1/campaigns/stop               — Stop a running campaign
//	POST /v1/campaigns/reset              — Reset campaign state
//	GET  /v1/campaigns/:agent_id/status   — Get campaign status and task log
//	GET  /v1/campaigns                    — List all campaigns
//	GET  /v1/campaigns/:agent_id/stream   — WebSocket: real-time events + audio
func (h *CampaignHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1/campaigns")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.POST("/start", h.Start)
		v1.POST("/stop", h.Stop)
		v1.POST("/reset", h.Reset)
		v1.GET("/:agent_id/status", h.GetStatus)
		v1.GET("", h.List)
	}
	r.GET("/v1/campaigns/:agent_id/stream", h.handleStream(validator))
}

// campaignStartRequest specifies which agent to run and how many concurrent workers.
//
// Example: {"agent_id": "01J4AGENT...", "concurrency": 5}
type campaignStartRequest struct {
	AgentID     string `json:"agent_id" binding:"required"`
	Concurrency int    `json:"concurrency"`
}

// Start launches a campaign that executes the agent's graph against its task list.
// Tasks run concurrently up to the specified concurrency limit (1-10 workers).
//
//	POST /v1/campaigns/start
//
// Request body:
//
//	{
//	  "agent_id": "01J4AGENT...",
//	  "concurrency": 5
//	}
//
// Returns 200 with {"status": "running", "agent_id": "..."}.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/campaigns/start \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"agent_id":"01J4AGENT...","concurrency":3}'
func (h *CampaignHandler) Start(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	var req campaignStartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	if err := h.svc.Start(c.Request.Context(), uc.TenantID, req.AgentID, req.Concurrency); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	httputil.OK(c, gin.H{
		"status":   "running",
		"agent_id": req.AgentID,
	})
}

// campaignStopRequest identifies the campaign to stop or reset.
//
// Example: {"agent_id": "01J4AGENT..."}
type campaignStopRequest struct {
	AgentID string `json:"agent_id" binding:"required"`
}

// Stop cancels a running campaign. In-progress tasks finish but no new tasks start.
//
//	POST /v1/campaigns/stop
//
// Request body:
//
//	{"agent_id": "01J4AGENT..."}
//
// Returns 200 with {"status": "stopped"}.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/campaigns/stop \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"agent_id":"01J4AGENT..."}'
func (h *CampaignHandler) Stop(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	var req campaignStopRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	if err := h.svc.Stop(c.Request.Context(), uc.TenantID, req.AgentID); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	httputil.OK(c, gin.H{"status": "stopped"})
}

// Reset clears a campaign's task log and returns it to idle state, ready for
// a new run. Can be called in any state (running, stopped, completed).
//
//	POST /v1/campaigns/reset
//
// Request body:
//
//	{"agent_id": "01J4AGENT..."}
//
// Returns 200 with {"status": "idle"}.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/campaigns/reset \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"agent_id":"01J4AGENT..."}'
func (h *CampaignHandler) Reset(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	var req campaignStopRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	if err := h.svc.Reset(c.Request.Context(), uc.TenantID, req.AgentID); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	httputil.OK(c, gin.H{"status": "idle"})
}

// GetStatus returns detailed campaign status including task-level progress,
// summary metrics, and the full task log.
//
//	GET /v1/campaigns/:agent_id/status
//
// Example curl:
//
//	curl http://localhost:8097/v1/campaigns/01J4AGENT.../status \
//	  -H "Authorization: Bearer $TOKEN"
//
// Example response:
//
//	{
//	  "agent_id": "01J4AGENT...",
//	  "status": "running",
//	  "concurrency": 3,
//	  "started_at": "2024-07-04T10:00:00Z",
//	  "running_for": "2m30s",
//	  "active_sessions": 3,
//	  "summary": {
//	    "total": 50,
//	    "completed": 35,
//	    "failed": 2,
//	    "in_progress": 3,
//	    "avg_duration_ms": 4500,
//	    "error_rate": 4.0
//	  },
//	  "task_log": [
//	    {"task_id": "T1", "status": "completed", "duration_ms": 3200, "result": "..."},
//	    {"task_id": "T2", "status": "in_progress"},
//	    ...
//	  ]
//	}
func (h *CampaignHandler) GetStatus(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	agentID := c.Param("agent_id")
	run, err := h.svc.GetStatus(c.Request.Context(), uc.TenantID, agentID)
	if err != nil {
		httputil.Error(c, apperrors.Internal(err.Error(), err))
		return
	}

	summary := gin.H{
		"total":           run.TotalTasks,
		"completed":       run.CompletedTasks,
		"failed":          run.FailedTasks,
		"in_progress":     countInProgress(run.TaskLog),
		"avg_duration_ms": avgDuration(run.TaskLog),
		"error_rate":      errorRate(run),
	}

	var runningFor string
	if run.Status != domain.CampaignIdle {
		runningFor = time.Since(run.StartedAt).Truncate(time.Second).String()
	}

	resp := gin.H{
		"agent_id":        run.AgentID,
		"status":          run.Status,
		"concurrency":     run.Concurrency,
		"started_at":      run.StartedAt,
		"running_for":     runningFor,
		"active_sessions": run.Concurrency,
		"summary":         summary,
		"task_log":        run.TaskLog,
	}
	if run.ErrorMsg != "" {
		resp["error"] = run.ErrorMsg
	}
	httputil.OK(c, resp)
}

// handleStream provides a real-time WebSocket stream of campaign events and audio.
// Uses query-param JWT auth (same as the agent WebSocket handler) because browsers
// cannot set headers on WebSocket upgrade requests.
//
// Connection URL:
//
//	ws://localhost:8097/v1/campaigns/01J4AGENT.../stream?token=JWT_TOKEN
//
// The stream delivers two types of messages:
//   - Binary frames: TTS audio chunks from agent responses (PCM 16-bit 16kHz)
//   - JSON frames: task lifecycle events from the campaign
//
// Example JSON events:
//
//	{"type": "task_started", "task_id": "T1", "variables": {"phone": "+1..."}}
//	{"type": "task_completed", "task_id": "T1", "duration_ms": 4500, "result": "..."}
//	{"type": "task_failed", "task_id": "T2", "error": "connection timeout"}
//	{"type": "campaign_completed", "total": 50, "failed": 2}
//
// The stream closes automatically when the campaign completes or is stopped.
//
// Example client (JavaScript):
//
//	const ws = new WebSocket(
//	  `ws://localhost:8097/v1/campaigns/${agentId}/stream?token=${jwt}`
//	);
//	ws.onmessage = (e) => {
//	  if (e.data instanceof ArrayBuffer) {
//	    playAudio(e.data);
//	  } else {
//	    const evt = JSON.parse(e.data);
//	    console.log(`Task ${evt.task_id}: ${evt.type}`);
//	  }
//	};
func (h *CampaignHandler) handleStream(validator auth.TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.JSON(401, gin.H{"error": "token required"})
			return
		}
		claims, err := validator.ValidateJWT(token)
		if err != nil {
			c.JSON(401, gin.H{"error": "invalid token"})
			return
		}

		agentID := c.Param("agent_id")
		run := h.svc.GetRun(claims.TenantID, agentID)
		if run == nil {
			c.JSON(404, gin.H{"error": "no campaign running"})
			return
		}

		conn, err := wsUpgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			h.logger.Error("campaign WS upgrade failed", zap.Error(err))
			return
		}
		defer conn.Close()

		// Drain inbound messages (client shouldn't send any, but keeps the
		// connection alive and detects disconnects).
		go func() {
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()

		// Multiplex audio and event channels onto the WebSocket connection.
		// When both channels close, the campaign is done and the stream ends.
		audioOut := run.AudioOut
		eventOut := run.EventOut

		if audioOut == nil && eventOut == nil {
			conn.WriteJSON(gin.H{"type": "error", "message": "no stream channels"})
			return
		}

		for {
			select {
			case chunk, ok := <-audioOut:
				if !ok {
					audioOut = nil
					if eventOut == nil {
						return
					}
					continue
				}
				if err := conn.WriteMessage(websocket.BinaryMessage, chunk); err != nil {
					h.logger.Error("campaign WS write audio failed", zap.Error(err))
					return
				}
			case evt, ok := <-eventOut:
				if !ok {
					eventOut = nil
					if audioOut == nil {
						return
					}
					continue
				}
				if err := conn.WriteJSON(evt); err != nil {
					h.logger.Error("campaign WS write event failed", zap.Error(err))
					return
				}
			}
		}
	}
}

// List returns all campaigns (running, stopped, completed) across all agents.
//
//	GET /v1/campaigns
//
// Returns 200 with an array of CampaignRun objects (empty array if none).
//
// Example curl:
//
//	curl http://localhost:8097/v1/campaigns \
//	  -H "Authorization: Bearer $TOKEN"
func (h *CampaignHandler) List(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	runs, err := h.svc.List(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Internal(err.Error(), err))
		return
	}

	if runs == nil {
		runs = []*domain.CampaignRun{}
	}
	httputil.OK(c, runs)
}

// countInProgress counts tasks currently being executed by worker goroutines.
func countInProgress(tasks []domain.CampaignTask) int {
	count := 0
	for _, t := range tasks {
		if t.Status == "in_progress" {
			count++
		}
	}
	return count
}

// avgDuration calculates the mean execution time across all completed tasks.
func avgDuration(tasks []domain.CampaignTask) int64 {
	var total int64
	var count int64
	for _, t := range tasks {
		if t.Status == "completed" && t.DurationMs > 0 {
			total += t.DurationMs
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return total / count
}

// errorRate returns the percentage of failed tasks (0-100).
func errorRate(run *domain.CampaignRun) float64 {
	if run.TotalTasks == 0 {
		return 0
	}
	return float64(run.FailedTasks) / float64(run.TotalTasks) * 100
}
