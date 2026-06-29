package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type postgresStepStatsRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresStepStatsRepository(pool *pgxpool.Pool, logger *zap.Logger) StepStatsRepository {
	return &postgresStepStatsRepository{pool: pool, logger: logger}
}

func (r *postgresStepStatsRepository) UpsertStepStats(ctx context.Context, tenantID, stepName, status string, day string, durationMs int64) error {
	var completedInc, failedInc, skippedInc int64
	switch status {
	case "completed":
		completedInc = 1
	case "failed":
		failedInc = 1
	case "skipped":
		skippedInc = 1
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO daily_step_stats (tenant_id, day, step_name, total_runs, completed_runs, failed_runs, skipped_runs, total_duration_ms, min_duration_ms, max_duration_ms)
		VALUES ($1, $2::date, $3, 1, $4, $5, $6, $7, $7, $7)
		ON CONFLICT (tenant_id, day, step_name) DO UPDATE SET
			total_runs = daily_step_stats.total_runs + 1,
			completed_runs = daily_step_stats.completed_runs + $4,
			failed_runs = daily_step_stats.failed_runs + $5,
			skipped_runs = daily_step_stats.skipped_runs + $6,
			total_duration_ms = daily_step_stats.total_duration_ms + $7,
			min_duration_ms = LEAST(daily_step_stats.min_duration_ms, $7),
			max_duration_ms = GREATEST(daily_step_stats.max_duration_ms, $7)`,
		tenantID, day, stepName, completedInc, failedInc, skippedInc, durationMs,
	)
	return err
}

func (r *postgresStepStatsRepository) GetStepPerformance(ctx context.Context, tenantID, from, to string) ([]StepPerformanceResult, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			step_name,
			SUM(total_runs)::BIGINT as total_runs,
			CASE WHEN SUM(completed_runs) = 0 THEN 0
				ELSE (SUM(total_duration_ms) / SUM(completed_runs))::BIGINT
			END as avg_duration_ms,
			CASE WHEN SUM(total_runs) = 0 THEN 0
				ELSE ROUND(SUM(failed_runs)::numeric / SUM(total_runs) * 100, 1)
			END as failure_rate,
			MIN(min_duration_ms) as min_duration_ms,
			MAX(max_duration_ms) as max_duration_ms
		FROM daily_step_stats
		WHERE tenant_id = $1
		  AND day >= $2::date
		  AND day <= $3::date
		GROUP BY step_name
		ORDER BY step_name`,
		tenantID, from, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []StepPerformanceResult
	for rows.Next() {
		var s StepPerformanceResult
		var minDur, maxDur int64
		if err := rows.Scan(&s.StepName, &s.TotalRuns, &s.AvgDurationMs, &s.FailureRate, &minDur, &maxDur); err != nil {
			return nil, err
		}
		s.P50DurationMs = (minDur + s.AvgDurationMs) / 2
		s.P95DurationMs = maxDur
		results = append(results, s)
	}
	return results, rows.Err()
}
