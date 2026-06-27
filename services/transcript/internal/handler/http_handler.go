package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/transcript/internal/service"
)

type HTTPHandler struct {
	svc service.TranscriptService
}

func NewHTTPHandler(svc service.TranscriptService) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.GET("/transcripts", h.List)
		v1.GET("/transcripts/:id", h.Get)
		v1.GET("/transcripts/job/:job_id", h.GetByJobID)
		v1.PUT("/transcripts/:id", h.Update)
		v1.GET("/transcripts/:id/export", h.Export)
	}
}

func (h *HTTPHandler) Get(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	id := c.Param("id")
	t, err := h.svc.GetByID(c.Request.Context(), uc.TenantID, id)
	if err != nil {
		httputil.Error(c, apperrors.NotFound("transcript", id))
		return
	}

	httputil.OK(c, t)
}

func (h *HTTPHandler) GetByJobID(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	jobID := c.Param("job_id")
	t, err := h.svc.GetByJobID(c.Request.Context(), uc.TenantID, jobID)
	if err != nil {
		httputil.Error(c, apperrors.NotFound("transcript", jobID))
		return
	}

	httputil.OK(c, t)
}

func (h *HTTPHandler) List(c *gin.Context) {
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
	if v := c.Query("language"); v != "" {
		filter.Language = &v
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter.Page = page
	filter.PageSize = pageSize

	transcripts, total, err := h.svc.List(c.Request.Context(), uc.TenantID, filter)
	if err != nil {
		httputil.Error(c, apperrors.Internal("listing transcripts", err))
		return
	}

	pagination := httputil.NewPaginationMeta(int64(total), httputil.PaginationParams{
		Page:     page,
		PageSize: pageSize,
	})

	httputil.SuccessWithPagination(c, transcripts, pagination)
}

func (h *HTTPHandler) Update(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	id := c.Param("id")
	var req service.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput("invalid request body"))
		return
	}

	t, err := h.svc.Update(c.Request.Context(), uc.TenantID, id, req)
	if err != nil {
		httputil.Error(c, apperrors.Internal(fmt.Sprintf("update failed: %v", err), err))
		return
	}

	httputil.OK(c, t)
}

func (h *HTTPHandler) Export(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	id := c.Param("id")
	format := c.DefaultQuery("format", "txt")

	data, contentType, err := h.svc.Export(c.Request.Context(), uc.TenantID, id, format)
	if err != nil {
		httputil.Error(c, apperrors.Internal(fmt.Sprintf("export failed: %v", err), err))
		return
	}

	c.Data(200, contentType, data)
}
