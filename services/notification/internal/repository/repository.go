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
