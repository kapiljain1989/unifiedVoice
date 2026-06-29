package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/notification/internal/domain"
)

type PostgresNotificationRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresNotificationRepository(pool *pgxpool.Pool, logger *zap.Logger) *PostgresNotificationRepository {
	return &PostgresNotificationRepository{pool: pool, logger: logger}
}

func (r *PostgresNotificationRepository) Create(ctx context.Context, n *domain.Notification) error {
	query := `
		INSERT INTO notifications
		(notification_id, tenant_id, user_id, type, title, message, resource_id, read, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, false, NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		n.NotificationID, n.TenantID, n.UserID, n.Type, n.Title, n.Message, n.ResourceID,
	)
	if err != nil {
		return fmt.Errorf("inserting notification: %w", err)
	}
	return nil
}

func (r *PostgresNotificationRepository) ListByTenant(ctx context.Context, tenantID string, unreadOnly bool, limit int) ([]domain.Notification, error) {
	query := `
		SELECT notification_id, tenant_id, user_id, type, title, message, resource_id, read, read_at, created_at
		FROM notifications
		WHERE tenant_id = $1
	`
	if unreadOnly {
		query += ` AND read = false`
	}
	query += ` ORDER BY created_at DESC LIMIT $2`

	rows, err := r.pool.Query(ctx, query, tenantID, limit)
	if err != nil {
		return nil, fmt.Errorf("querying notifications: %w", err)
	}
	defer rows.Close()

	var notifications []domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(
			&n.NotificationID, &n.TenantID, &n.UserID, &n.Type, &n.Title,
			&n.Message, &n.ResourceID, &n.Read, &n.ReadAt, &n.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning notification: %w", err)
		}
		notifications = append(notifications, n)
	}
	return notifications, rows.Err()
}

func (r *PostgresNotificationRepository) CountUnread(ctx context.Context, tenantID string) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM notifications WHERE tenant_id = $1 AND read = false`,
		tenantID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting unread: %w", err)
	}
	return count, nil
}

func (r *PostgresNotificationRepository) MarkRead(ctx context.Context, tenantID, notificationID string) error {
	now := time.Now()
	result, err := r.pool.Exec(ctx,
		`UPDATE notifications SET read = true, read_at = $1 WHERE notification_id = $2 AND tenant_id = $3`,
		now, notificationID, tenantID,
	)
	if err != nil {
		return fmt.Errorf("marking read: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("notification not found")
	}
	return nil
}

func (r *PostgresNotificationRepository) MarkAllRead(ctx context.Context, tenantID string) error {
	now := time.Now()
	_, err := r.pool.Exec(ctx,
		`UPDATE notifications SET read = true, read_at = $1 WHERE tenant_id = $2 AND read = false`,
		now, tenantID,
	)
	if err != nil {
		return fmt.Errorf("marking all read: %w", err)
	}
	return nil
}
