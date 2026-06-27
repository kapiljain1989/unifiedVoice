package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type PostgresSessionRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresSessionRepository(pool *pgxpool.Pool) *PostgresSessionRepository {
	return &PostgresSessionRepository{pool: pool}
}

func (r *PostgresSessionRepository) Create(ctx context.Context, s *domain.StreamSession) error {
	query := `
		INSERT INTO streaming_sessions
		(session_id, tenant_id, user_id, language, provider, model, status, duration_ms, word_count, segment_count, started_at, ended_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.pool.Exec(ctx, query,
		s.SessionID, s.TenantID, s.UserID, s.Language, s.Provider, s.Model,
		s.Status, s.DurationMs, s.WordCount, s.SegmentCount, s.StartedAt, s.EndedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create streaming session: %w", err)
	}
	return nil
}

func (r *PostgresSessionRepository) Update(ctx context.Context, s *domain.StreamSession) error {
	query := `
		UPDATE streaming_sessions
		SET status = $1, duration_ms = $2, word_count = $3, segment_count = $4, ended_at = $5
		WHERE session_id = $6
	`
	_, err := r.pool.Exec(ctx, query,
		s.Status, s.DurationMs, s.WordCount, s.SegmentCount, s.EndedAt, s.SessionID,
	)
	if err != nil {
		return fmt.Errorf("failed to update streaming session: %w", err)
	}
	return nil
}
