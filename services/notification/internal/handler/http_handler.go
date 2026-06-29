package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/notification/internal/domain"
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

		v1.GET("/notifications", h.ListNotifications)
		v1.GET("/notifications/unread-count", h.GetUnreadCount)
		v1.PUT("/notifications/:id/read", h.MarkRead)
		v1.PUT("/notifications/read-all", h.MarkAllRead)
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

func (h *HTTPHandler) ListNotifications(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	unreadOnly := c.Query("unread_only") == "true"
	limit := 20
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	notifications, err := h.notificationSvc.ListNotifications(c.Request.Context(), uc.TenantID, unreadOnly, limit)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list notifications"))
		return
	}

	if notifications == nil {
		notifications = []domain.Notification{}
	}

	httputil.OK(c, gin.H{"notifications": notifications})
}

func (h *HTTPHandler) GetUnreadCount(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	count, err := h.notificationSvc.CountUnread(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to count unread"))
		return
	}

	httputil.OK(c, gin.H{"unread_count": count})
}

func (h *HTTPHandler) MarkRead(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	notificationID := c.Param("id")
	if notificationID == "" {
		httputil.Error(c, apperrors.InvalidInput("notification id is required"))
		return
	}

	if err := h.notificationSvc.MarkRead(c.Request.Context(), uc.TenantID, notificationID); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to mark read"))
		return
	}

	httputil.OK(c, gin.H{"notification_id": notificationID, "read": true})
}

func (h *HTTPHandler) MarkAllRead(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	if err := h.notificationSvc.MarkAllRead(c.Request.Context(), uc.TenantID); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to mark all read"))
		return
	}

	httputil.OK(c, gin.H{"marked_all_read": true})
}
