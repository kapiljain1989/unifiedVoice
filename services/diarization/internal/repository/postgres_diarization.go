package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/unifiedvoice/services/diarization/internal/domain"
)

type PostgresDiarizationRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresDiarizationRepository(pool *pgxpool.Pool) *PostgresDiarizationRepository {
	return &PostgresDiarizationRepository{pool: pool}
}

func (r *PostgresDiarizationRepository) Create(ctx context.Context, result *domain.DiarizationResult) error {
	segmentsJSON, err := json.Marshal(result.Segments)
	if err != nil {
		return fmt.Errorf("marshaling segments: %w", err)
	}

	query := `
		INSERT INTO diarization_results (job_id, tenant_id, speaker_count, segments, processing_ms, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err = r.pool.Exec(ctx, query,
		result.JobID,
		result.TenantID,
		result.SpeakerCount,
		segmentsJSON,
		result.ProcessingMs,
		result.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("inserting diarization result: %w", err)
	}

	return nil
}

func (r *PostgresDiarizationRepository) GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.DiarizationResult, error) {
	query := `
		SELECT job_id, tenant_id, speaker_count, segments, processing_ms, created_at
		FROM diarization_results
		WHERE job_id = $1 AND tenant_id = $2
	`

	var result domain.DiarizationResult
	var segmentsJSON []byte

	err := r.pool.QueryRow(ctx, query, jobID, tenantID).Scan(
		&result.JobID,
		&result.TenantID,
		&result.SpeakerCount,
		&segmentsJSON,
		&result.ProcessingMs,
		&result.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("querying diarization result: %w", err)
	}

	if err := json.Unmarshal(segmentsJSON, &result.Segments); err != nil {
		return nil, fmt.Errorf("unmarshaling segments: %w", err)
	}

	return &result, nil
}
