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

type CampaignHandler struct {
	svc    service.CampaignService
	logger *zap.Logger
}

func NewCampaignHandler(svc service.CampaignService) *CampaignHandler {
	return &CampaignHandler{
		svc:    svc,
		logger: observability.Logger().Named("campaign-handler"),
	}
}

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

type campaignStartRequest struct {
	AgentID     string `json:"agent_id" binding:"required"`
	Concurrency int    `json:"concurrency"`
}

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

type campaignStopRequest struct {
	AgentID string `json:"agent_id" binding:"required"`
}

func (h *CampaignHandler) Stop(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	var req campaignStopRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	if err := h.svc.Stop(c.Request.Context(), req.AgentID); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	httputil.OK(c, gin.H{"status": "stopped"})
}

func (h *CampaignHandler) Reset(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	var req campaignStopRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	if err := h.svc.Reset(c.Request.Context(), req.AgentID); err != nil {
		httputil.Error(c, apperrors.InvalidInput(err.Error()))
		return
	}

	httputil.OK(c, gin.H{"status": "idle"})
}

func (h *CampaignHandler) GetStatus(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	agentID := c.Param("agent_id")
	run, err := h.svc.GetStatus(c.Request.Context(), agentID)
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

func (h *CampaignHandler) handleStream(validator auth.TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.JSON(401, gin.H{"error": "token required"})
			return
		}
		if _, err := validator.ValidateJWT(token); err != nil {
			c.JSON(401, gin.H{"error": "invalid token"})
			return
		}

		agentID := c.Param("agent_id")
		run := h.svc.GetRun(agentID)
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

		go func() {
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()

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

func (h *CampaignHandler) List(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	runs, err := h.svc.List(c.Request.Context())
	if err != nil {
		httputil.Error(c, apperrors.Internal(err.Error(), err))
		return
	}

	if runs == nil {
		runs = []*domain.CampaignRun{}
	}
	httputil.OK(c, runs)
}

func countInProgress(tasks []domain.CampaignTask) int {
	count := 0
	for _, t := range tasks {
		if t.Status == "in_progress" {
			count++
		}
	}
	return count
}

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

func errorRate(run *domain.CampaignRun) float64 {
	if run.TotalTasks == 0 {
		return 0
	}
	return float64(run.FailedTasks) / float64(run.TotalTasks) * 100
}
