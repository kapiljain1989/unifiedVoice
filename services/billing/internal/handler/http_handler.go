package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/billing/internal/domain"
	"github.com/unifiedvoice/services/billing/internal/service"
)

type HTTPHandler struct {
	billingSvc service.BillingService
}

func NewHTTPHandler(billingSvc service.BillingService) *HTTPHandler {
	return &HTTPHandler{billingSvc: billingSvc}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1/billing")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.GET("/usage", h.GetUsage)
		v1.GET("/usage/daily", h.GetDailyUsage)
		v1.GET("/plan", h.GetPlan)
		v1.GET("/quota", h.GetQuota)
	}

	internal := r.Group("/internal/v1/billing")
	{
		internal.POST("/check-quota", h.CheckQuota)
		internal.GET("/tenants/usage", h.ListTenantsUsageInternal)
	}
}

func (h *HTTPHandler) GetUsage(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	period := c.DefaultQuery("period", "current")
	resp, err := h.billingSvc.GetUsageSummary(c.Request.Context(), uc.TenantID, period)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get usage"))
		return
	}

	httputil.OK(c, resp)
}

func (h *HTTPHandler) GetDailyUsage(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	resource := domain.ResourceType(c.Query("resource"))
	if resource == "" {
		resource = domain.ResourceSTTMinutes
	}
	from := c.Query("from")
	to := c.Query("to")

	summaries, err := h.billingSvc.GetDailyUsage(c.Request.Context(), uc.TenantID, resource, from, to)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get daily usage"))
		return
	}

	httputil.OK(c, summaries)
}

func (h *HTTPHandler) GetPlan(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	resp, err := h.billingSvc.GetPlan(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get plan"))
		return
	}

	httputil.OK(c, resp)
}

func (h *HTTPHandler) GetQuota(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	resp, err := h.billingSvc.GetQuotaStatus(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get quota status"))
		return
	}

	httputil.OK(c, resp)
}

type CheckQuotaRequest struct {
	TenantID        string              `json:"tenant_id" binding:"required"`
	Resource        domain.ResourceType `json:"resource" binding:"required"`
	RequestedAmount float64             `json:"requested_amount"`
}

func (h *HTTPHandler) CheckQuota(c *gin.Context) {
	req, err := httputil.BindAndValidate[CheckQuotaRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	result, err := h.billingSvc.CheckQuota(c.Request.Context(), domain.QuotaCheckRequest{
		TenantID:        req.TenantID,
		Resource:        req.Resource,
		RequestedAmount: req.RequestedAmount,
	})
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to check quota"))
		return
	}

	httputil.OK(c, result)
}

func (h *HTTPHandler) ListTenantsUsageInternal(c *gin.Context) {
	tenants, err := h.billingSvc.GetAllTenantsUsage(c.Request.Context())
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list tenant usage"))
		return
	}

	httputil.OK(c, gin.H{"tenants": tenants})
}
