package repository

import (
	"context"

	"github.com/unifiedvoice/services/notification/internal/domain"
)

type WebhookRepository interface {
	CreateWebhook(ctx context.Context, w *domain.WebhookRegistration) error
	GetWebhook(ctx context.Context, tenantID, webhookID string) (*domain.WebhookRegistration, error)
	ListWebhooks(ctx context.Context, tenantID string) ([]domain.WebhookRegistration, error)
	DeleteWebhook(ctx context.Context, tenantID, webhookID string) error
	FindMatchingWebhooks(ctx context.Context, tenantID, eventType string) ([]domain.WebhookRegistration, error)
	CreateDelivery(ctx context.Context, d *domain.WebhookDelivery) error
	UpdateDelivery(ctx context.Context, d *domain.WebhookDelivery) error
	ListDeliveries(ctx context.Context, webhookID string) ([]domain.WebhookDelivery, error)
}

type NotificationRepository interface {
	Create(ctx context.Context, n *domain.Notification) error
	ListByTenant(ctx context.Context, tenantID string, unreadOnly bool, limit int) ([]domain.Notification, error)
	CountUnread(ctx context.Context, tenantID string) (int, error)
	MarkRead(ctx context.Context, tenantID, notificationID string) error
	MarkAllRead(ctx context.Context, tenantID string) error
}
