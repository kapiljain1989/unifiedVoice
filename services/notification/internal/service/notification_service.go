package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/notification/internal/domain"
	"github.com/unifiedvoice/services/notification/internal/repository"
)

type notificationService struct {
	repo       repository.WebhookRepository
	notifRepo  repository.NotificationRepository
	dispatcher *WebhookDispatcher
	logger     *zap.Logger
}

func NewNotificationService(
	repo repository.WebhookRepository,
	notifRepo repository.NotificationRepository,
	dispatcher *WebhookDispatcher,
	logger *zap.Logger,
) NotificationService {
	return &notificationService{
		repo:       repo,
		notifRepo:  notifRepo,
		dispatcher: dispatcher,
		logger:     logger,
	}
}

func (s *notificationService) CreateWebhook(ctx context.Context, tenantID, webhookURL string, events []string, secret string) (*domain.WebhookRegistration, error) {
	// Validate URL
	if _, err := url.Parse(webhookURL); err != nil {
		return nil, fmt.Errorf("invalid webhook URL: %w", err)
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("at least one event type must be specified")
	}

	webhookID := "wh_" + uuid.New().String()

	// Hash the secret
	hash := sha256.Sum256([]byte(secret))
	secretHash := fmt.Sprintf("%x", hash)

	w := &domain.WebhookRegistration{
		WebhookID: webhookID,
		TenantID:  tenantID,
		URL:       webhookURL,
		Events:    events,
		Secret:    secretHash,
		Enabled:   true,
	}

	if err := s.repo.CreateWebhook(ctx, w); err != nil {
		return nil, fmt.Errorf("creating webhook: %w", err)
	}

	s.logger.Info("webhook created", zap.String("webhook_id", webhookID), zap.String("tenant_id", tenantID))

	return w, nil
}

func (s *notificationService) ListWebhooks(ctx context.Context, tenantID string) ([]domain.WebhookRegistration, error) {
	webhooks, err := s.repo.ListWebhooks(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listing webhooks: %w", err)
	}
	return webhooks, nil
}

func (s *notificationService) DeleteWebhook(ctx context.Context, tenantID, webhookID string) error {
	if err := s.repo.DeleteWebhook(ctx, tenantID, webhookID); err != nil {
		return fmt.Errorf("deleting webhook: %w", err)
	}

	s.logger.Info("webhook deleted", zap.String("webhook_id", webhookID), zap.String("tenant_id", tenantID))

	return nil
}

func (s *notificationService) GetDeliveries(ctx context.Context, webhookID string) ([]domain.WebhookDelivery, error) {
	deliveries, err := s.repo.ListDeliveries(ctx, webhookID)
	if err != nil {
		return nil, fmt.Errorf("listing deliveries: %w", err)
	}
	return deliveries, nil
}

func (s *notificationService) HandleLifecycleEvent(ctx context.Context, jobID, tenantID, status, errorMsg, transcriptID string) error {
	var eventType string
	switch status {
	case "completed":
		eventType = "job.completed"
	case "failed":
		eventType = "job.failed"
	case "cancelled":
		eventType = "job.cancelled"
	default:
		s.logger.Debug("ignoring non-terminal status", zap.String("status", status))
		return nil
	}

	s.logger.Debug("handling lifecycle event",
		zap.String("job_id", jobID),
		zap.String("event_type", eventType),
		zap.String("tenant_id", tenantID),
	)

	// Create in-app notification
	s.createInAppNotification(ctx, tenantID, jobID, eventType, errorMsg)

	// Find matching webhooks
	webhooks, err := s.repo.FindMatchingWebhooks(ctx, tenantID, eventType)
	if err != nil {
		return fmt.Errorf("finding matching webhooks: %w", err)
	}

	if len(webhooks) == 0 {
		s.logger.Debug("no matching webhooks found", zap.String("event_type", eventType))
		return nil
	}

	payload := map[string]string{
		"job_id":        jobID,
		"status":        status,
		"transcript_id": transcriptID,
	}
	if errorMsg != "" {
		payload["error"] = errorMsg
	}

	for _, webhook := range webhooks {
		wh := webhook
		go func() {
			if err := s.dispatcher.Dispatch(context.Background(), &wh, eventType, payload); err != nil {
				s.logger.Error("webhook dispatch error",
					zap.String("webhook_id", wh.WebhookID),
					zap.String("event_type", eventType),
					zap.Error(err),
				)
			}
		}()
	}

	return nil
}

func (s *notificationService) createInAppNotification(ctx context.Context, tenantID, jobID, eventType, errorMsg string) {
	var title, message string
	switch eventType {
	case "job.completed":
		title = "Job completed"
		message = "Pipeline finished successfully"
	case "job.failed":
		title = "Job failed"
		message = errorMsg
		if message == "" {
			message = "Pipeline encountered an error"
		}
	case "job.cancelled":
		title = "Job cancelled"
		message = "Pipeline was cancelled"
	}

	notif := &domain.Notification{
		NotificationID: "notif_" + uuid.New().String(),
		TenantID:       tenantID,
		Type:           eventType,
		Title:          title,
		Message:        message,
		ResourceID:     jobID,
	}

	if err := s.notifRepo.Create(ctx, notif); err != nil {
		s.logger.Error("failed to create in-app notification",
			zap.String("job_id", jobID),
			zap.Error(err),
		)
	}
}

func (s *notificationService) HandleAgentSessionEvent(ctx context.Context, tenantID, eventType string, payload map[string]string) error {
	webhookEventType := "agent." + eventType

	webhooks, err := s.repo.FindMatchingWebhooks(ctx, tenantID, webhookEventType)
	if err != nil {
		return fmt.Errorf("finding matching webhooks for agent event: %w", err)
	}

	if len(webhooks) == 0 {
		s.logger.Debug("no matching webhooks for agent event", zap.String("event_type", webhookEventType))
		return nil
	}

	for _, webhook := range webhooks {
		wh := webhook
		go func() {
			if err := s.dispatcher.Dispatch(context.Background(), &wh, webhookEventType, payload); err != nil {
				s.logger.Error("agent webhook dispatch error",
					zap.String("webhook_id", wh.WebhookID),
					zap.String("event_type", webhookEventType),
					zap.Error(err),
				)
			}
		}()
	}

	return nil
}

func (s *notificationService) ListNotifications(ctx context.Context, tenantID string, unreadOnly bool, limit int) ([]domain.Notification, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.notifRepo.ListByTenant(ctx, tenantID, unreadOnly, limit)
}

func (s *notificationService) CountUnread(ctx context.Context, tenantID string) (int, error) {
	return s.notifRepo.CountUnread(ctx, tenantID)
}

func (s *notificationService) MarkRead(ctx context.Context, tenantID, notificationID string) error {
	return s.notifRepo.MarkRead(ctx, tenantID, notificationID)
}

func (s *notificationService) MarkAllRead(ctx context.Context, tenantID string) error {
	return s.notifRepo.MarkAllRead(ctx, tenantID)
}
