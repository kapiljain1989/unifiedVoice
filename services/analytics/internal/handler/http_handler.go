package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/analytics/internal/service"
)

type HTTPHandler struct {
	svc service.AnalyticsService
}

func NewHTTPHandler(svc service.AnalyticsService) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1/analytics")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.GET("/overview", h.GetOverview)
		v1.GET("/pipelines/daily", h.GetDailyPipelineStats)
		v1.GET("/steps", h.GetStepPerformance)
		v1.GET("/errors", h.GetTopErrors)
	}
}

func (h *HTTPHandler) GetOverview(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	from := c.Query("from")
	to := c.Query("to")

	resp, err := h.svc.GetOverview(c.Request.Context(), uc.TenantID, from, to)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get overview"))
		return
	}

	httputil.OK(c, resp)
}

func (h *HTTPHandler) GetDailyPipelineStats(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	from := c.Query("from")
	to := c.Query("to")

	resp, err := h.svc.GetDailyPipelineStats(c.Request.Context(), uc.TenantID, from, to)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get daily stats"))
		return
	}

	httputil.OK(c, resp)
}

func (h *HTTPHandler) GetStepPerformance(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	from := c.Query("from")
	to := c.Query("to")

	resp, err := h.svc.GetStepPerformance(c.Request.Context(), uc.TenantID, from, to)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get step performance"))
		return
	}

	httputil.OK(c, resp)
}

func (h *HTTPHandler) GetTopErrors(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	from := c.Query("from")
	to := c.Query("to")
	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	resp, err := h.svc.GetTopErrors(c.Request.Context(), uc.TenantID, from, to, limit)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get top errors"))
		return
	}

	httputil.OK(c, resp)
}
