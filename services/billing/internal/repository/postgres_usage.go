package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/billing/internal/domain"
)

type postgresUsageRepo struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresUsageRepository(pool *pgxpool.Pool, logger *zap.Logger) UsageRepository {
	return &postgresUsageRepo{pool: pool, logger: logger}
}

func (r *postgresUsageRepo) InsertEvent(ctx context.Context, event *domain.UsageEvent) error {
	dims, _ := json.Marshal(event.Dimensions)

	_, err := r.pool.Exec(ctx,
		`INSERT INTO usage_events (event_id, tenant_id, resource, quantity, job_id, provider, dimensions, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		event.EventID, event.TenantID, event.Resource, event.Quantity,
		event.JobID, event.Provider, dims, event.CreatedAt,
	)
	return err
}

func (r *postgresUsageRepo) UpsertSummary(ctx context.Context, tenantID string, resource domain.ResourceType, period string, quantity float64) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO usage_summaries (tenant_id, resource, period, total, count, updated_at)
		 VALUES ($1, $2, $3, $4, 1, NOW())
		 ON CONFLICT (tenant_id, resource, period)
		 DO UPDATE SET total = usage_summaries.total + $4, count = usage_summaries.count + 1, updated_at = NOW()`,
		tenantID, resource, period, quantity,
	)
	return err
}

func (r *postgresUsageRepo) GetSummary(ctx context.Context, tenantID string, resource domain.ResourceType, period string) (*domain.UsageSummary, error) {
	var s domain.UsageSummary
	err := r.pool.QueryRow(ctx,
		`SELECT tenant_id, resource, period, total, count, updated_at
		 FROM usage_summaries
		 WHERE tenant_id = $1 AND resource = $2 AND period = $3`,
		tenantID, resource, period,
	).Scan(&s.TenantID, &s.Resource, &s.Period, &s.Total, &s.Count, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return &domain.UsageSummary{
			TenantID: tenantID,
			Resource: resource,
			Period:   period,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *postgresUsageRepo) GetSummaries(ctx context.Context, tenantID string, period string) ([]domain.UsageSummary, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT tenant_id, resource, period, total, count, updated_at
		 FROM usage_summaries
		 WHERE tenant_id = $1 AND period = $2`,
		tenantID, period,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []domain.UsageSummary
	for rows.Next() {
		var s domain.UsageSummary
		if err := rows.Scan(&s.TenantID, &s.Resource, &s.Period, &s.Total, &s.Count, &s.UpdatedAt); err != nil {
			return nil, err
		}
		summaries = append(summaries, s)
	}
	return summaries, rows.Err()
}

func (r *postgresUsageRepo) GetDailySummaries(ctx context.Context, tenantID string, resource domain.ResourceType, from, to string) ([]domain.UsageSummary, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT tenant_id, resource, period, total, count, updated_at
		 FROM usage_summaries
		 WHERE tenant_id = $1 AND resource = $2 AND period >= $3 AND period <= $4 AND length(period) = 10
		 ORDER BY period`,
		tenantID, resource, from, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []domain.UsageSummary
	for rows.Next() {
		var s domain.UsageSummary
		if err := rows.Scan(&s.TenantID, &s.Resource, &s.Period, &s.Total, &s.Count, &s.UpdatedAt); err != nil {
			return nil, err
		}
		summaries = append(summaries, s)
	}
	return summaries, rows.Err()
}
