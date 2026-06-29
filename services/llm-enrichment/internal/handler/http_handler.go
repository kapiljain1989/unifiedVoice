package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/llm-enrichment/internal/service"
)

type HTTPHandler struct {
	svc service.EnrichmentService
}

func NewHTTPHandler(svc service.EnrichmentService) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.GET("/enrichments/job/:job_id", h.GetByJobID)
	}
}

func (h *HTTPHandler) GetByJobID(c *gin.Context) {
	jobID := c.Param("job_id")
	result, err := h.svc.GetByJobID(c.Request.Context(), jobID)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	httputil.OK(c, result)
}
