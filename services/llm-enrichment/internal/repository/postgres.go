package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/services/llm-enrichment/internal/domain"
)

type postgresRepo struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresRepository(pool *pgxpool.Pool, logger *zap.Logger) EnrichmentRepository {
	return &postgresRepo{pool: pool, logger: logger}
}

func (r *postgresRepo) Create(ctx context.Context, result *domain.EnrichmentResult) error {
	entitiesJSON, err := json.Marshal(result.Entities)
	if err != nil {
		return fmt.Errorf("marshaling entities: %w", err)
	}

	actionItemsJSON, err := json.Marshal(result.ActionItems)
	if err != nil {
		return fmt.Errorf("marshaling action items: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO enrichment_results (job_id, tenant_id, summary, entities, action_items, sentiment, provider, model, processing_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (job_id) DO UPDATE SET
			summary = EXCLUDED.summary,
			entities = EXCLUDED.entities,
			action_items = EXCLUDED.action_items,
			sentiment = EXCLUDED.sentiment,
			provider = EXCLUDED.provider,
			model = EXCLUDED.model,
			processing_ms = EXCLUDED.processing_ms
	`, result.JobID, result.TenantID, result.Summary, entitiesJSON, actionItemsJSON,
		result.Sentiment, result.Provider, result.Model, result.ProcessingMs)

	if err != nil {
		return fmt.Errorf("inserting enrichment result: %w", err)
	}

	return nil
}

func (r *postgresRepo) GetByJobID(ctx context.Context, jobID string) (*domain.EnrichmentResult, error) {
	var result domain.EnrichmentResult
	var entitiesJSON, actionItemsJSON []byte

	err := r.pool.QueryRow(ctx, `
		SELECT job_id, tenant_id, summary, entities, action_items, sentiment, provider, model, processing_ms, created_at
		FROM enrichment_results
		WHERE job_id = $1
	`, jobID).Scan(
		&result.JobID, &result.TenantID, &result.Summary,
		&entitiesJSON, &actionItemsJSON,
		&result.Sentiment, &result.Provider, &result.Model,
		&result.ProcessingMs, &result.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("enrichment", jobID)
		}
		return nil, fmt.Errorf("querying enrichment result: %w", err)
	}

	if err := json.Unmarshal(entitiesJSON, &result.Entities); err != nil {
		return nil, fmt.Errorf("unmarshaling entities: %w", err)
	}

	if err := json.Unmarshal(actionItemsJSON, &result.ActionItems); err != nil {
		return nil, fmt.Errorf("unmarshaling action items: %w", err)
	}

	return &result, nil
}
