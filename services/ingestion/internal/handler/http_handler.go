package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/ingestion/internal/service"
)

type HTTPHandler struct {
	ingestionSvc service.IngestionService
}

func NewHTTPHandler(ingestionSvc service.IngestionService) *HTTPHandler {
	return &HTTPHandler{ingestionSvc: ingestionSvc}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.POST("/audio/upload", h.Upload)
		v1.GET("/jobs", h.ListJobs)
		v1.GET("/jobs/:job_id", h.GetJob)
		v1.DELETE("/jobs/:job_id", h.CancelJob)
	}
}

func (h *HTTPHandler) Upload(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		httputil.Error(c, apperrors.InvalidInput("file is required"))
		return
	}
	defer file.Close()

	var diarization *bool
	if v := c.PostForm("diarization"); v != "" {
		b := v == "true" || v == "1"
		diarization = &b
	}

	var expectedSpeakers *int
	if v := c.PostForm("expected_speakers"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil && n >= 1 && n <= 20 {
			expectedSpeakers = &n
		}
	}

	req := service.UploadRequest{
		TenantID:         uc.TenantID,
		UserID:           uc.UserID,
		File:             file,
		FileName:         header.Filename,
		FileSize:         header.Size,
		ContentType:      header.Header.Get("Content-Type"),
		Language:         c.DefaultPostForm("language", "auto"),
		Pipeline:         c.DefaultPostForm("pipeline", "standard"),
		Priority:         c.DefaultPostForm("priority", "normal"),
		Provider:         c.DefaultPostForm("provider", "auto"),
		Diarization:      diarization,
		ExpectedSpeakers: expectedSpeakers,
		CallbackURL:      c.PostForm("callback_url"),
	}

	resp, err := h.ingestionSvc.UploadFile(c.Request.Context(), req)
	if err != nil {
		httputil.Error(c, apperrors.Internal(fmt.Sprintf("upload failed: %v", err), err))
		return
	}

	httputil.Created(c, resp)
}

func (h *HTTPHandler) GetJob(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	jobID := c.Param("job_id")
	job, err := h.ingestionSvc.GetJob(c.Request.Context(), uc.TenantID, jobID)
	if err != nil {
		httputil.Error(c, apperrors.Internal(fmt.Sprintf("get job: %v", err), err))
		return
	}

	httputil.OK(c, job)
}

func (h *HTTPHandler) ListJobs(c *gin.Context) {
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
	if v := c.Query("priority"); v != "" {
		filter.Priority = &v
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter.Page = page
	filter.PageSize = pageSize

	jobs, total, err := h.ingestionSvc.ListJobs(c.Request.Context(), uc.TenantID, filter)
	if err != nil {
		httputil.Error(c, apperrors.Internal(fmt.Sprintf("listing jobs: %v", err), err))
		return
	}

	pagination := httputil.NewPaginationMeta(int64(total), httputil.PaginationParams{
		Page:     page,
		PageSize: pageSize,
	})

	httputil.SuccessWithPagination(c, jobs, pagination)
}

func (h *HTTPHandler) CancelJob(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	jobID := c.Param("job_id")
	if err := h.ingestionSvc.CancelJob(c.Request.Context(), uc.TenantID, jobID); err != nil {
		httputil.Error(c, apperrors.Internal("cancel failed", err))
		return
	}

	httputil.OK(c, map[string]interface{}{
		"job_id": jobID,
		"status": "cancelled",
	})
}
