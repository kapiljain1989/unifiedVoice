package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/analytics/internal/domain"
)

type postgresEventRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresEventRepository(pool *pgxpool.Pool, logger *zap.Logger) EventRepository {
	return &postgresEventRepository{pool: pool, logger: logger}
}

func (r *postgresEventRepository) InsertEvent(ctx context.Context, event *domain.PipelineEvent) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO pipeline_events (event_id, job_id, tenant_id, status, pipeline_type, total_duration_ms, step_count, error_message, steps_json, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		event.EventID, event.JobID, event.TenantID, event.Status, event.PipelineType,
		event.TotalDuration, event.StepCount, event.ErrorMessage, event.StepsJSON, event.CreatedAt,
	)
	return err
}

func (r *postgresEventRepository) GetTopErrors(ctx context.Context, tenantID, from, to string, limit int) ([]ErrorSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT error_message, COUNT(*) as cnt, MAX(created_at)::text as last_seen
		FROM pipeline_events
		WHERE tenant_id = $1
		  AND created_at >= $2::date
		  AND created_at < ($3::date + INTERVAL '1 day')
		  AND status = 'failed'
		  AND error_message != ''
		GROUP BY error_message
		ORDER BY cnt DESC
		LIMIT $4`,
		tenantID, from, to, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ErrorSummary
	for rows.Next() {
		var s ErrorSummary
		if err := rows.Scan(&s.ErrorMessage, &s.Count, &s.LastSeen); err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	return results, rows.Err()
}
