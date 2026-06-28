package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/billing/internal/domain"
)

type postgresSubscriptionRepo struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresSubscriptionRepository(pool *pgxpool.Pool, logger *zap.Logger) SubscriptionRepository {
	return &postgresSubscriptionRepo{pool: pool, logger: logger}
}

func (r *postgresSubscriptionRepo) GetSubscription(ctx context.Context, tenantID string) (*domain.TenantSubscription, error) {
	var s domain.TenantSubscription
	err := r.pool.QueryRow(ctx,
		`SELECT tenant_id, plan_id, status, started_at, expires_at, created_at, updated_at
		 FROM tenant_subscriptions WHERE tenant_id = $1`,
		tenantID,
	).Scan(&s.TenantID, &s.PlanID, &s.Status, &s.StartedAt, &s.ExpiresAt, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *postgresSubscriptionRepo) UpsertSubscription(ctx context.Context, sub *domain.TenantSubscription) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tenant_subscriptions (tenant_id, plan_id, status, started_at, expires_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (tenant_id)
		 DO UPDATE SET plan_id = $2, status = $3, expires_at = $5, updated_at = NOW()`,
		sub.TenantID, sub.PlanID, sub.Status, sub.StartedAt, sub.ExpiresAt,
	)
	return err
}

func (r *postgresSubscriptionRepo) ListAllSubscriptions(ctx context.Context) ([]domain.TenantSubscription, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT tenant_id, plan_id, status, started_at, expires_at, created_at, updated_at
		 FROM tenant_subscriptions ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []domain.TenantSubscription
	for rows.Next() {
		var s domain.TenantSubscription
		if err := rows.Scan(&s.TenantID, &s.PlanID, &s.Status, &s.StartedAt, &s.ExpiresAt, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}
