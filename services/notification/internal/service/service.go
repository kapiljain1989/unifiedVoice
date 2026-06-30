package service

import (
	"context"

	"github.com/unifiedvoice/services/notification/internal/domain"
)

type NotificationService interface {
	CreateWebhook(ctx context.Context, tenantID, url string, events []string, secret string) (*domain.WebhookRegistration, error)
	ListWebhooks(ctx context.Context, tenantID string) ([]domain.WebhookRegistration, error)
	DeleteWebhook(ctx context.Context, tenantID, webhookID string) error
	GetDeliveries(ctx context.Context, webhookID string) ([]domain.WebhookDelivery, error)
	HandleLifecycleEvent(ctx context.Context, jobID, tenantID, status, errorMsg, transcriptID string) error

	HandleAgentSessionEvent(ctx context.Context, tenantID, eventType string, payload map[string]string) error

	ListNotifications(ctx context.Context, tenantID string, unreadOnly bool, limit int) ([]domain.Notification, error)
	CountUnread(ctx context.Context, tenantID string) (int, error)
	MarkRead(ctx context.Context, tenantID, notificationID string) error
	MarkAllRead(ctx context.Context, tenantID string) error
}
