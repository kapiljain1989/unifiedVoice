package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
)

type PostgresPipelineRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresPipelineRepo(pool *pgxpool.Pool) *PostgresPipelineRepo {
	return &PostgresPipelineRepo{pool: pool}
}

func (r *PostgresPipelineRepo) Create(ctx context.Context, pipeline *domain.JobPipeline) error {
	stepsJSON, err := json.Marshal(pipeline.Steps)
	if err != nil {
		return fmt.Errorf("marshaling steps: %w", err)
	}

	paramsJSON, err := json.Marshal(pipeline.DispatchParams)
	if err != nil {
		return fmt.Errorf("marshaling dispatch_params: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO job_pipelines (job_id, tenant_id, status, steps, current_step, priority, max_retries, dispatch_params)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		pipeline.JobID, pipeline.TenantID, pipeline.Status, stepsJSON,
		pipeline.CurrentStep, pipeline.Priority, pipeline.MaxRetries, paramsJSON,
	)
	if err != nil {
		return fmt.Errorf("inserting pipeline: %w", err)
	}
	return nil
}

func (r *PostgresPipelineRepo) GetByID(ctx context.Context, tenantID, jobID string) (*domain.JobPipeline, error) {
	var p domain.JobPipeline
	var stepsJSON []byte
	var paramsJSON []byte

	err := r.pool.QueryRow(ctx, `
		SELECT job_id, tenant_id, status, steps, COALESCE(current_step, ''),
			priority, retry_count, max_retries, COALESCE(dispatch_params, '{}'), created_at, updated_at, completed_at
		FROM job_pipelines
		WHERE job_id = $1 AND tenant_id = $2`,
		jobID, tenantID,
	).Scan(
		&p.JobID, &p.TenantID, &p.Status, &stepsJSON, &p.CurrentStep,
		&p.Priority, &p.RetryCount, &p.MaxRetries, &paramsJSON, &p.CreatedAt, &p.UpdatedAt, &p.CompletedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("querying pipeline: %w", err)
	}

	if err := json.Unmarshal(stepsJSON, &p.Steps); err != nil {
		return nil, fmt.Errorf("unmarshaling steps: %w", err)
	}

	if err := json.Unmarshal(paramsJSON, &p.DispatchParams); err != nil {
		return nil, fmt.Errorf("unmarshaling dispatch_params: %w", err)
	}

	return &p, nil
}

func (r *PostgresPipelineRepo) Update(ctx context.Context, pipeline *domain.JobPipeline) error {
	stepsJSON, err := json.Marshal(pipeline.Steps)
	if err != nil {
		return fmt.Errorf("marshaling steps: %w", err)
	}

	paramsJSON, err := json.Marshal(pipeline.DispatchParams)
	if err != nil {
		return fmt.Errorf("marshaling dispatch_params: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		UPDATE job_pipelines
		SET status = $1, steps = $2, current_step = $3, retry_count = $4, completed_at = $5, dispatch_params = $6
		WHERE job_id = $7`,
		pipeline.Status, stepsJSON, pipeline.CurrentStep,
		pipeline.RetryCount, pipeline.CompletedAt, paramsJSON, pipeline.JobID,
	)
	if err != nil {
		return fmt.Errorf("updating pipeline: %w", err)
	}
	return nil
}

func (r *PostgresPipelineRepo) ListByTenant(ctx context.Context, tenantID string, filter PipelineFilter) ([]domain.JobPipeline, int, error) {
	countQuery := "SELECT COUNT(*) FROM job_pipelines WHERE tenant_id = $1"
	args := []interface{}{tenantID}
	argIdx := 2

	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting pipelines: %w", err)
	}

	sortBy := "created_at"
	allowed := map[string]bool{"created_at": true, "updated_at": true, "priority": true, "status": true}
	if filter.SortBy != "" && allowed[filter.SortBy] {
		sortBy = filter.SortBy
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	query := `
		SELECT job_id, tenant_id, status, steps, COALESCE(current_step, ''),
			priority, retry_count, max_retries, COALESCE(dispatch_params, '{}'), created_at, updated_at, completed_at
		FROM job_pipelines
		WHERE tenant_id = $1`

	filterArgs := []interface{}{tenantID}
	filterIdx := 2

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", filterIdx)
		filterArgs = append(filterArgs, *filter.Status)
		filterIdx++
	}

	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * pageSize

	query += fmt.Sprintf(" ORDER BY %s %s LIMIT $%d OFFSET $%d", sortBy, sortOrder, filterIdx, filterIdx+1)
	filterArgs = append(filterArgs, pageSize, offset)

	rows, err := r.pool.Query(ctx, query, filterArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing pipelines: %w", err)
	}
	defer rows.Close()

	var pipelines []domain.JobPipeline
	for rows.Next() {
		var p domain.JobPipeline
		var stepsJSON []byte
		var paramsJSON []byte

		if err := rows.Scan(
			&p.JobID, &p.TenantID, &p.Status, &stepsJSON, &p.CurrentStep,
			&p.Priority, &p.RetryCount, &p.MaxRetries, &paramsJSON, &p.CreatedAt, &p.UpdatedAt, &p.CompletedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning pipeline: %w", err)
		}

		if err := json.Unmarshal(stepsJSON, &p.Steps); err != nil {
			return nil, 0, fmt.Errorf("unmarshaling steps: %w", err)
		}

		if err := json.Unmarshal(paramsJSON, &p.DispatchParams); err != nil {
			return nil, 0, fmt.Errorf("unmarshaling dispatch_params: %w", err)
		}

		pipelines = append(pipelines, p)
	}

	return pipelines, total, nil
}

func (r *PostgresPipelineRepo) FindStalePipelines(ctx context.Context, updatedBefore time.Time) ([]domain.JobPipeline, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT job_id, tenant_id, status, steps, COALESCE(current_step, ''),
			priority, retry_count, max_retries, COALESCE(dispatch_params, '{}'), created_at, updated_at, completed_at
		FROM job_pipelines
		WHERE status = 'processing' AND updated_at < $1`,
		updatedBefore,
	)
	if err != nil {
		return nil, fmt.Errorf("querying stale pipelines: %w", err)
	}
	defer rows.Close()

	var pipelines []domain.JobPipeline
	for rows.Next() {
		var p domain.JobPipeline
		var stepsJSON, paramsJSON []byte

		if err := rows.Scan(
			&p.JobID, &p.TenantID, &p.Status, &stepsJSON, &p.CurrentStep,
			&p.Priority, &p.RetryCount, &p.MaxRetries, &paramsJSON, &p.CreatedAt, &p.UpdatedAt, &p.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning stale pipeline: %w", err)
		}

		if err := json.Unmarshal(stepsJSON, &p.Steps); err != nil {
			return nil, fmt.Errorf("unmarshaling steps: %w", err)
		}
		if err := json.Unmarshal(paramsJSON, &p.DispatchParams); err != nil {
			return nil, fmt.Errorf("unmarshaling dispatch_params: %w", err)
		}

		pipelines = append(pipelines, p)
	}

	return pipelines, nil
}
