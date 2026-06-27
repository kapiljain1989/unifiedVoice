package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/notification/internal/domain"
	"github.com/unifiedvoice/services/notification/internal/repository"
)

type WebhookDispatcher struct {
	client *http.Client
	repo   repository.WebhookRepository
	logger *zap.Logger
}

func NewWebhookDispatcher(repo repository.WebhookRepository, logger *zap.Logger) *WebhookDispatcher {
	return &WebhookDispatcher{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		repo:   repo,
		logger: logger,
	}
}

type WebhookPayload struct {
	EventType string            `json:"event_type"`
	EventID   string            `json:"event_id"`
	TenantID  string            `json:"tenant_id"`
	Timestamp string            `json:"timestamp"`
	Data      map[string]string `json:"data"`
}

func (d *WebhookDispatcher) Dispatch(ctx context.Context, webhook *domain.WebhookRegistration, eventType string, payload map[string]string) error {
	deliveryID := "del_" + uuid.New().String()
	startTime := time.Now()

	// Build webhook payload
	webhookPayload := WebhookPayload{
		EventType: eventType,
		EventID:   "evt_" + uuid.New().String(),
		TenantID:  webhook.TenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Data:      payload,
	}

	// Marshal to JSON
	payloadBytes, err := json.Marshal(webhookPayload)
	if err != nil {
		d.logger.Error("failed to marshal webhook payload", zap.Error(err))
		return err
	}

	// Compute HMAC signature
	hmacHash := hmac.New(sha256.New, []byte(webhook.Secret))
	hmacHash.Write(payloadBytes)
	signature := "sha256=" + hex.EncodeToString(hmacHash.Sum(nil))

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook.URL, bytes.NewReader(payloadBytes))
	if err != nil {
		d.logger.Error("failed to create request", zap.Error(err))
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-UnifiedVoice-Signature", signature)
	req.Header.Set("X-UnifiedVoice-Event", eventType)
	req.Header.Set("X-UnifiedVoice-Delivery", deliveryID)

	// Create delivery record
	delivery := &domain.WebhookDelivery{
		DeliveryID:  deliveryID,
		WebhookID:   webhook.WebhookID,
		EventType:   eventType,
		Status:      "pending",
		Attempt:     1,
		PayloadSize: len(payloadBytes),
	}

	// Send HTTP request
	resp, err := d.client.Do(req)
	responseTimeMs := int64(time.Since(startTime).Milliseconds())
	delivery.ResponseTimeMs = responseTimeMs

	if err != nil {
		// Network error
		delivery.Status = "failed"
		delivery.Error = fmt.Sprintf("network error: %v", err)
		d.logger.Error("webhook delivery failed (network)",
			zap.String("webhook_id", webhook.WebhookID),
			zap.String("delivery_id", deliveryID),
			zap.Error(err),
		)

		if err := d.repo.CreateDelivery(ctx, delivery); err != nil {
			d.logger.Error("failed to record delivery", zap.Error(err))
		}
		return err
	}
	defer resp.Body.Close()

	// Read response body
	respBody, _ := io.ReadAll(resp.Body)
	delivery.HTTPStatus = resp.StatusCode

	// Check HTTP status
	if resp.StatusCode >= 400 {
		// HTTP error (4xx or 5xx)
		delivery.Status = "failed"
		delivery.Error = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respBody))
		d.logger.Warn("webhook delivery failed (HTTP error)",
			zap.String("webhook_id", webhook.WebhookID),
			zap.String("delivery_id", deliveryID),
			zap.Int("status", resp.StatusCode),
		)

		if err := d.repo.CreateDelivery(ctx, delivery); err != nil {
			d.logger.Error("failed to record delivery", zap.Error(err))
		}
		return fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	// Success
	now := time.Now()
	delivery.Status = "delivered"
	delivery.DeliveredAt = &now

	d.logger.Info("webhook delivered successfully",
		zap.String("webhook_id", webhook.WebhookID),
		zap.String("delivery_id", deliveryID),
		zap.Int("status", resp.StatusCode),
		zap.Int64("response_time_ms", responseTimeMs),
	)

	if err := d.repo.CreateDelivery(ctx, delivery); err != nil {
		d.logger.Error("failed to record delivery", zap.Error(err))
		return err
	}

	return nil
}
