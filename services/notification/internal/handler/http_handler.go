package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/notification/internal/service"
)

type HTTPHandler struct {
	notificationSvc service.NotificationService
}

func NewHTTPHandler(notificationSvc service.NotificationService) *HTTPHandler {
	return &HTTPHandler{
		notificationSvc: notificationSvc,
	}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.POST("/webhooks", h.CreateWebhook)
		v1.GET("/webhooks", h.ListWebhooks)
		v1.DELETE("/webhooks/:id", h.DeleteWebhook)
		v1.GET("/webhooks/:id/deliveries", h.GetDeliveries)
	}
}

type CreateWebhookRequest struct {
	URL    string   `json:"url" binding:"required,url"`
	Events []string `json:"events" binding:"required"`
	Secret string   `json:"secret" binding:"required"`
}

func (h *HTTPHandler) CreateWebhook(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[CreateWebhookRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	webhook, err := h.notificationSvc.CreateWebhook(c.Request.Context(), uc.TenantID, req.URL, req.Events, req.Secret)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to create webhook"))
		return
	}

	httputil.Created(c, webhook)
}

func (h *HTTPHandler) ListWebhooks(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	webhooks, err := h.notificationSvc.ListWebhooks(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list webhooks"))
		return
	}

	httputil.OK(c, webhooks)
}

func (h *HTTPHandler) DeleteWebhook(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	webhookID := c.Param("id")
	if webhookID == "" {
		httputil.Error(c, apperrors.InvalidInput("webhook id is required"))
		return
	}

	if err := h.notificationSvc.DeleteWebhook(c.Request.Context(), uc.TenantID, webhookID); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to delete webhook"))
		return
	}

	httputil.OK(c, gin.H{
		"webhook_id": webhookID,
		"deleted":    true,
	})
}

func (h *HTTPHandler) GetDeliveries(c *gin.Context) {
	webhookID := c.Param("id")
	if webhookID == "" {
		httputil.Error(c, apperrors.InvalidInput("webhook id is required"))
		return
	}

	deliveries, err := h.notificationSvc.GetDeliveries(c.Request.Context(), webhookID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get deliveries"))
		return
	}

	httputil.OK(c, deliveries)
}
