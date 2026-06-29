package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/analytics/internal/domain"
)

type postgresPipelineStatsRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresPipelineStatsRepository(pool *pgxpool.Pool, logger *zap.Logger) PipelineStatsRepository {
	return &postgresPipelineStatsRepository{pool: pool, logger: logger}
}

func (r *postgresPipelineStatsRepository) UpsertDailyStats(ctx context.Context, tenantID, pipelineType, status string, day string, durationMs int64) error {
	var completedInc, failedInc, cancelledInc int64
	var durationInc int64
	switch status {
	case "completed":
		completedInc = 1
		durationInc = durationMs
	case "failed":
		failedInc = 1
	case "cancelled":
		cancelledInc = 1
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO daily_pipeline_stats (tenant_id, day, pipeline_type, total_jobs, completed_jobs, failed_jobs, cancelled_jobs, total_duration_ms)
		VALUES ($1, $2::date, $3, 1, $4, $5, $6, $7)
		ON CONFLICT (tenant_id, day, pipeline_type) DO UPDATE SET
			total_jobs = daily_pipeline_stats.total_jobs + 1,
			completed_jobs = daily_pipeline_stats.completed_jobs + $4,
			failed_jobs = daily_pipeline_stats.failed_jobs + $5,
			cancelled_jobs = daily_pipeline_stats.cancelled_jobs + $6,
			total_duration_ms = daily_pipeline_stats.total_duration_ms + $7`,
		tenantID, day, pipelineType, completedInc, failedInc, cancelledInc, durationInc,
	)
	return err
}

func (r *postgresPipelineStatsRepository) GetDailyStats(ctx context.Context, tenantID, from, to string) ([]domain.DailyPipelineStats, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT tenant_id, day, pipeline_type, total_jobs, completed_jobs, failed_jobs, cancelled_jobs, total_duration_ms, updated_at
		FROM daily_pipeline_stats
		WHERE tenant_id = $1
		  AND day >= $2::date
		  AND day <= $3::date
		ORDER BY day ASC`,
		tenantID, from, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.DailyPipelineStats
	for rows.Next() {
		var s domain.DailyPipelineStats
		if err := rows.Scan(&s.TenantID, &s.Day, &s.PipelineType, &s.TotalJobs, &s.CompletedJobs, &s.FailedJobs, &s.CancelledJobs, &s.TotalDuration, &s.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	return results, rows.Err()
}

func (r *postgresPipelineStatsRepository) GetOverview(ctx context.Context, tenantID, from, to string) (*OverviewResult, error) {
	var result OverviewResult
	err := r.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(total_jobs), 0)::BIGINT,
			COALESCE(SUM(completed_jobs), 0)::BIGINT,
			COALESCE(SUM(failed_jobs), 0)::BIGINT,
			COALESCE(SUM(cancelled_jobs), 0)::BIGINT,
			CASE WHEN COALESCE(SUM(total_jobs), 0) = 0 THEN 0
				ELSE ROUND(COALESCE(SUM(completed_jobs), 0)::numeric / SUM(total_jobs) * 100, 1)
			END,
			CASE WHEN COALESCE(SUM(completed_jobs), 0) = 0 THEN 0
				ELSE (COALESCE(SUM(total_duration_ms), 0) / SUM(completed_jobs))::BIGINT
			END
		FROM daily_pipeline_stats
		WHERE tenant_id = $1
		  AND day >= $2::date
		  AND day <= $3::date`,
		tenantID, from, to,
	).Scan(&result.TotalJobs, &result.CompletedJobs, &result.FailedJobs, &result.CancelledJobs, &result.SuccessRate, &result.AvgDurationMs)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
