package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/orchestrator/internal/service"
)

type HTTPHandler struct {
	svc service.OrchestratorService
}

func NewHTTPHandler(svc service.OrchestratorService) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator, middlewares ...gin.HandlerFunc) {
	v1 := r.Group("/v1")
	v1.Use(auth.GinMiddleware(validator))
	v1.Use(middlewares...)
	{
		v1.GET("/pipelines", h.ListPipelines)
		v1.GET("/pipelines/:job_id", h.GetPipeline)
		v1.DELETE("/pipelines/:job_id", h.CancelPipeline)
	}
}

func (h *HTTPHandler) GetPipeline(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	jobID := c.Param("job_id")
	pipeline, err := h.svc.GetPipeline(c.Request.Context(), uc.TenantID, jobID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "get pipeline"))
		return
	}

	httputil.OK(c, map[string]interface{}{
		"job_id":           pipeline.JobID,
		"tenant_id":        pipeline.TenantID,
		"status":           pipeline.Status,
		"current_step":     pipeline.CurrentStep,
		"steps":            pipeline.Steps,
		"progress_percent": pipeline.ProgressPercent(),
		"priority":         pipeline.Priority,
		"retry_count":      pipeline.RetryCount,
		"max_retries":      pipeline.MaxRetries,
		"created_at":       pipeline.CreatedAt,
		"updated_at":       pipeline.UpdatedAt,
		"completed_at":     pipeline.CompletedAt,
	})
}

func (h *HTTPHandler) ListPipelines(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	filter := service.ListFilter{
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	if v := c.Query("status"); v != "" {
		filter.Status = &v
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter.Page = page
	filter.PageSize = pageSize

	pipelines, total, err := h.svc.ListPipelines(c.Request.Context(), uc.TenantID, filter)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing pipelines"))
		return
	}

	items := make([]map[string]interface{}, 0, len(pipelines))
	for _, p := range pipelines {
		items = append(items, map[string]interface{}{
			"job_id":           p.JobID,
			"status":           p.Status,
			"current_step":     p.CurrentStep,
			"progress_percent": p.ProgressPercent(),
			"priority":         p.Priority,
			"created_at":       p.CreatedAt,
			"updated_at":       p.UpdatedAt,
		})
	}

	pagination := httputil.NewPaginationMeta(int64(total), httputil.PaginationParams{
		Page:     page,
		PageSize: pageSize,
	})

	httputil.SuccessWithPagination(c, items, pagination)
}

func (h *HTTPHandler) CancelPipeline(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	jobID := c.Param("job_id")
	if err := h.svc.CancelPipeline(c.Request.Context(), uc.TenantID, jobID); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "cancel failed"))
		return
	}

	httputil.OK(c, map[string]interface{}{
		"job_id": jobID,
		"status": "cancelled",
	})
}
