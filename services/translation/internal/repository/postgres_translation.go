package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/translation/internal/domain"
)

type PostgresTranslationRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresTranslationRepo(pool *pgxpool.Pool) *PostgresTranslationRepo {
	return &PostgresTranslationRepo{pool: pool}
}

func (r *PostgresTranslationRepo) Create(ctx context.Context, t *domain.Translation) error {
	segmentsJSON, err := json.Marshal(t.Segments)
	if err != nil {
		return fmt.Errorf("marshaling segments: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO translations (
			translation_id, job_id, tenant_id, source_lang, target_lang,
			provider, segment_count, segments, created_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9
		)`,
		t.TranslationID, t.JobID, t.TenantID, t.SourceLang, t.TargetLang,
		t.Provider, t.SegmentCount, segmentsJSON, t.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting translation: %w", err)
	}
	return nil
}

func (r *PostgresTranslationRepo) GetByJobID(ctx context.Context, tenantID, jobID string) ([]domain.Translation, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT translation_id, job_id, tenant_id, source_lang, target_lang,
			provider, segment_count, segments, created_at
		FROM translations
		WHERE job_id = $1 AND tenant_id = $2`,
		jobID, tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying translations: %w", err)
	}
	defer rows.Close()

	var translations []domain.Translation
	for rows.Next() {
		var t domain.Translation
		var segmentsJSON []byte

		err := rows.Scan(
			&t.TranslationID, &t.JobID, &t.TenantID, &t.SourceLang, &t.TargetLang,
			&t.Provider, &t.SegmentCount, &segmentsJSON, &t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning row: %w", err)
		}

		if err := json.Unmarshal(segmentsJSON, &t.Segments); err != nil {
			return nil, fmt.Errorf("unmarshaling segments: %w", err)
		}

		translations = append(translations, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating rows: %w", err)
	}

	return translations, nil
}
