package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/ingestion/internal/domain"
)

type PostgresJobRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresJobRepo(pool *pgxpool.Pool) *PostgresJobRepo {
	return &PostgresJobRepo{pool: pool}
}

func (r *PostgresJobRepo) Create(ctx context.Context, job *domain.Job) error {
	pipelineJSON, err := json.Marshal(job.PipelineConfig)
	if err != nil {
		return fmt.Errorf("marshaling pipeline config: %w", err)
	}

	metadata := job.CustomMetadata
	if metadata == nil {
		metadata = map[string]string{}
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("marshaling metadata: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO jobs (
			id, tenant_id, user_id, status, file_name, file_path,
			file_size_bytes, duration_ms, codec, sample_rate, channels,
			language, pipeline, priority, provider, pipeline_config,
			callback_url, custom_metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16,
			$17, $18
		)`,
		job.ID, job.TenantID, job.UserID, job.Status, job.FileName, job.FilePath,
		job.FileSizeBytes, job.DurationMs, job.Codec, job.SampleRate, job.Channels,
		job.Language, job.Pipeline, job.Priority, job.Provider, pipelineJSON,
		job.CallbackURL, metadataJSON,
	)
	if err != nil {
		return fmt.Errorf("inserting job: %w", err)
	}
	return nil
}

func (r *PostgresJobRepo) GetByID(ctx context.Context, tenantID, jobID string) (*domain.Job, error) {
	var job domain.Job
	var pipelineJSON, metadataJSON []byte

	err := r.pool.QueryRow(ctx, `
		SELECT id, tenant_id, user_id, status, file_name, file_path,
			file_size_bytes, duration_ms, codec, sample_rate, channels,
			language, pipeline, priority, provider, pipeline_config,
			COALESCE(callback_url, ''), COALESCE(custom_metadata, '{}'), COALESCE(error_message, ''),
			COALESCE(transcript_id, ''), created_at, updated_at
		FROM jobs
		WHERE id = $1 AND tenant_id = $2`,
		jobID, tenantID,
	).Scan(
		&job.ID, &job.TenantID, &job.UserID, &job.Status, &job.FileName, &job.FilePath,
		&job.FileSizeBytes, &job.DurationMs, &job.Codec, &job.SampleRate, &job.Channels,
		&job.Language, &job.Pipeline, &job.Priority, &job.Provider, &pipelineJSON,
		&job.CallbackURL, &metadataJSON, &job.ErrorMessage,
		&job.TranscriptID, &job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("querying job: %w", err)
	}

	if err := json.Unmarshal(pipelineJSON, &job.PipelineConfig); err != nil {
		return nil, fmt.Errorf("unmarshaling pipeline config: %w", err)
	}
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &job.CustomMetadata); err != nil {
			return nil, fmt.Errorf("unmarshaling metadata: %w", err)
		}
	}

	return &job, nil
}

func (r *PostgresJobRepo) UpdateStatus(ctx context.Context, jobID string, status domain.JobStatus, errMsg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs SET status = $1, error_message = $2 WHERE id = $3`,
		status, errMsg, jobID,
	)
	if err != nil {
		return fmt.Errorf("updating job status: %w", err)
	}
	return nil
}

func (r *PostgresJobRepo) UpdateJobCompletion(ctx context.Context, jobID string, status domain.JobStatus, errMsg, transcriptID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs SET status = $1, error_message = $2, transcript_id = $3, updated_at = NOW() WHERE id = $4`,
		status, errMsg, transcriptID, jobID,
	)
	if err != nil {
		return fmt.Errorf("updating job completion: %w", err)
	}
	return nil
}

func (r *PostgresJobRepo) ListByTenant(ctx context.Context, tenantID string, filter JobFilter) ([]domain.Job, int, error) {
	countQuery := "SELECT COUNT(*) FROM jobs WHERE tenant_id = $1"
	args := []interface{}{tenantID}
	argIdx := 2

	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.Priority != nil {
		countQuery += fmt.Sprintf(" AND priority = $%d", argIdx)
		args = append(args, *filter.Priority)
		argIdx++
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting jobs: %w", err)
	}

	sortBy := "created_at"
	if filter.SortBy != "" {
		allowed := map[string]bool{"created_at": true, "updated_at": true, "priority": true, "status": true, "file_name": true}
		if allowed[filter.SortBy] {
			sortBy = filter.SortBy
		}
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	query := `
		SELECT id, tenant_id, user_id, status, file_name, file_path,
			file_size_bytes, duration_ms, codec, sample_rate, channels,
			language, pipeline, priority, provider, pipeline_config,
			COALESCE(callback_url, ''), COALESCE(custom_metadata, '{}'), COALESCE(error_message, ''),
			COALESCE(transcript_id, ''), created_at, updated_at
		FROM jobs
		WHERE tenant_id = $1`

	filterArgs := []interface{}{tenantID}
	filterIdx := 2

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", filterIdx)
		filterArgs = append(filterArgs, *filter.Status)
		filterIdx++
	}
	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", filterIdx)
		filterArgs = append(filterArgs, *filter.Priority)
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
		return nil, 0, fmt.Errorf("listing jobs: %w", err)
	}
	defer rows.Close()

	var jobs []domain.Job
	for rows.Next() {
		var job domain.Job
		var pipelineJSON, metadataJSON []byte

		if err := rows.Scan(
			&job.ID, &job.TenantID, &job.UserID, &job.Status, &job.FileName, &job.FilePath,
			&job.FileSizeBytes, &job.DurationMs, &job.Codec, &job.SampleRate, &job.Channels,
			&job.Language, &job.Pipeline, &job.Priority, &job.Provider, &pipelineJSON,
			&job.CallbackURL, &metadataJSON, &job.ErrorMessage,
			&job.TranscriptID, &job.CreatedAt, &job.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning job: %w", err)
		}

		if err := json.Unmarshal(pipelineJSON, &job.PipelineConfig); err != nil {
			return nil, 0, fmt.Errorf("unmarshaling pipeline config: %w", err)
		}
		if len(metadataJSON) > 0 {
			json.Unmarshal(metadataJSON, &job.CustomMetadata)
		}

		jobs = append(jobs, job)
	}

	return jobs, total, nil
}
