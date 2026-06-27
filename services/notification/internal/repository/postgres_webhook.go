package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/notification/internal/domain"
)

type PostgresWebhookRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresWebhookRepository(pool *pgxpool.Pool, logger *zap.Logger) *PostgresWebhookRepository {
	return &PostgresWebhookRepository{
		pool:   pool,
		logger: logger,
	}
}

func (r *PostgresWebhookRepository) CreateWebhook(ctx context.Context, w *domain.WebhookRegistration) error {
	eventsJSON, err := json.Marshal(w.Events)
	if err != nil {
		return fmt.Errorf("marshaling events: %w", err)
	}

	query := `
		INSERT INTO webhook_registrations
		(webhook_id, tenant_id, url, events, secret_hash, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
	`
	_, err = r.pool.Exec(ctx, query,
		w.WebhookID, w.TenantID, w.URL, eventsJSON, w.Secret, w.Enabled)
	if err != nil {
		return fmt.Errorf("inserting webhook: %w", err)
	}
	return nil
}

func (r *PostgresWebhookRepository) GetWebhook(ctx context.Context, tenantID, webhookID string) (*domain.WebhookRegistration, error) {
	query := `
		SELECT webhook_id, tenant_id, url, events, secret_hash, enabled, created_at, updated_at
		FROM webhook_registrations
		WHERE webhook_id = $1 AND tenant_id = $2
	`
	row := r.pool.QueryRow(ctx, query, webhookID, tenantID)

	var w domain.WebhookRegistration
	var eventsJSON []byte
	err := row.Scan(
		&w.WebhookID, &w.TenantID, &w.URL, &eventsJSON, &w.Secret,
		&w.Enabled, &w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("querying webhook: %w", err)
	}

	if err := json.Unmarshal(eventsJSON, &w.Events); err != nil {
		return nil, fmt.Errorf("unmarshaling events: %w", err)
	}

	return &w, nil
}

func (r *PostgresWebhookRepository) ListWebhooks(ctx context.Context, tenantID string) ([]domain.WebhookRegistration, error) {
	query := `
		SELECT webhook_id, tenant_id, url, events, secret_hash, enabled, created_at, updated_at
		FROM webhook_registrations
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("querying webhooks: %w", err)
	}
	defer rows.Close()

	var webhooks []domain.WebhookRegistration
	for rows.Next() {
		var w domain.WebhookRegistration
		var eventsJSON []byte
		err := rows.Scan(
			&w.WebhookID, &w.TenantID, &w.URL, &eventsJSON, &w.Secret,
			&w.Enabled, &w.CreatedAt, &w.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning webhook: %w", err)
		}

		if err := json.Unmarshal(eventsJSON, &w.Events); err != nil {
			return nil, fmt.Errorf("unmarshaling events: %w", err)
		}

		webhooks = append(webhooks, w)
	}

	return webhooks, rows.Err()
}

func (r *PostgresWebhookRepository) DeleteWebhook(ctx context.Context, tenantID, webhookID string) error {
	query := `
		DELETE FROM webhook_registrations
		WHERE webhook_id = $1 AND tenant_id = $2
	`
	result, err := r.pool.Exec(ctx, query, webhookID, tenantID)
	if err != nil {
		return fmt.Errorf("deleting webhook: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("webhook not found")
	}

	return nil
}

func (r *PostgresWebhookRepository) FindMatchingWebhooks(ctx context.Context, tenantID, eventType string) ([]domain.WebhookRegistration, error) {
	query := `
		SELECT webhook_id, tenant_id, url, events, secret_hash, enabled, created_at, updated_at
		FROM webhook_registrations
		WHERE tenant_id = $1 AND enabled = true
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("querying webhooks: %w", err)
	}
	defer rows.Close()

	var webhooks []domain.WebhookRegistration
	for rows.Next() {
		var w domain.WebhookRegistration
		var eventsJSON []byte
		err := rows.Scan(
			&w.WebhookID, &w.TenantID, &w.URL, &eventsJSON, &w.Secret,
			&w.Enabled, &w.CreatedAt, &w.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning webhook: %w", err)
		}

		if err := json.Unmarshal(eventsJSON, &w.Events); err != nil {
			return nil, fmt.Errorf("unmarshaling events: %w", err)
		}

		// Filter in Go: check if events array contains the event type
		for _, e := range w.Events {
			if e == eventType {
				webhooks = append(webhooks, w)
				break
			}
		}
	}

	return webhooks, rows.Err()
}

func (r *PostgresWebhookRepository) CreateDelivery(ctx context.Context, d *domain.WebhookDelivery) error {
	query := `
		INSERT INTO webhook_deliveries
		(delivery_id, webhook_id, event_type, status, http_status, attempt, payload_size, response_time_ms, error, next_retry_at, delivered_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		d.DeliveryID, d.WebhookID, d.EventType, d.Status, d.HTTPStatus,
		d.Attempt, d.PayloadSize, d.ResponseTimeMs, d.Error, d.NextRetryAt, d.DeliveredAt,
	)
	if err != nil {
		return fmt.Errorf("inserting delivery: %w", err)
	}
	return nil
}

func (r *PostgresWebhookRepository) UpdateDelivery(ctx context.Context, d *domain.WebhookDelivery) error {
	query := `
		UPDATE webhook_deliveries
		SET status = $1, http_status = $2, response_time_ms = $3, error = $4, delivered_at = $5, next_retry_at = $6
		WHERE delivery_id = $7
	`
	_, err := r.pool.Exec(ctx, query,
		d.Status, d.HTTPStatus, d.ResponseTimeMs, d.Error, d.DeliveredAt, d.NextRetryAt, d.DeliveryID,
	)
	if err != nil {
		return fmt.Errorf("updating delivery: %w", err)
	}
	return nil
}

func (r *PostgresWebhookRepository) ListDeliveries(ctx context.Context, webhookID string) ([]domain.WebhookDelivery, error) {
	query := `
		SELECT delivery_id, webhook_id, event_type, status, http_status, attempt, payload_size, response_time_ms, error, next_retry_at, delivered_at, created_at
		FROM webhook_deliveries
		WHERE webhook_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`
	rows, err := r.pool.Query(ctx, query, webhookID)
	if err != nil {
		return nil, fmt.Errorf("querying deliveries: %w", err)
	}
	defer rows.Close()

	var deliveries []domain.WebhookDelivery
	for rows.Next() {
		var d domain.WebhookDelivery
		err := rows.Scan(
			&d.DeliveryID, &d.WebhookID, &d.EventType, &d.Status, &d.HTTPStatus,
			&d.Attempt, &d.PayloadSize, &d.ResponseTimeMs, &d.Error, &d.NextRetryAt,
			&d.DeliveredAt, &d.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning delivery: %w", err)
		}

		deliveries = append(deliveries, d)
	}

	return deliveries, rows.Err()
}
