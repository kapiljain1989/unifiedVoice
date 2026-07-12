package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type PostgresFeedbackRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresFeedbackRepo(pool *pgxpool.Pool) *PostgresFeedbackRepo {
	return &PostgresFeedbackRepo{pool: pool}
}

func (r *PostgresFeedbackRepo) Upsert(ctx context.Context, fb *domain.SessionFeedback) error {
	sql := `
		INSERT INTO session_feedback (feedback_id, session_id, agent_id, tenant_id, rating, source)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (session_id) DO UPDATE SET rating = $5, source = $6`

	_, err := r.pool.Exec(ctx, sql,
		fb.FeedbackID, fb.SessionID, fb.AgentID, fb.TenantID, fb.Rating, fb.Source,
	)
	if err != nil {
		return fmt.Errorf("upserting feedback: %w", err)
	}
	return nil
}

func (r *PostgresFeedbackRepo) GetBySession(ctx context.Context, sessionID string) (*domain.SessionFeedback, error) {
	sql := `
		SELECT feedback_id, session_id, agent_id, tenant_id, rating, source, created_at
		FROM session_feedback
		WHERE session_id = $1`

	var fb domain.SessionFeedback
	err := r.pool.QueryRow(ctx, sql, sessionID).Scan(
		&fb.FeedbackID, &fb.SessionID, &fb.AgentID, &fb.TenantID,
		&fb.Rating, &fb.Source, &fb.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying feedback: %w", err)
	}
	return &fb, nil
}

func (r *PostgresFeedbackRepo) GetSummaryByAgent(ctx context.Context, agentID, from, to string) (*domain.FeedbackSummary, error) {
	sql := `
		SELECT
			COUNT(*) AS total_ratings,
			COALESCE(AVG(rating), 0) AS avg_rating,
			COUNT(*) FILTER (WHERE rating = 1) AS r1,
			COUNT(*) FILTER (WHERE rating = 2) AS r2,
			COUNT(*) FILTER (WHERE rating = 3) AS r3,
			COUNT(*) FILTER (WHERE rating = 4) AS r4,
			COUNT(*) FILTER (WHERE rating = 5) AS r5
		FROM session_feedback
		WHERE agent_id = $1 AND created_at >= $2::timestamptz AND created_at <= $3::timestamptz`

	var s domain.FeedbackSummary
	err := r.pool.QueryRow(ctx, sql, agentID, from, to).Scan(
		&s.TotalRatings, &s.AvgRating,
		&s.RatingCounts[0], &s.RatingCounts[1], &s.RatingCounts[2],
		&s.RatingCounts[3], &s.RatingCounts[4],
	)
	if err != nil {
		return nil, fmt.Errorf("querying feedback summary: %w", err)
	}

	if s.TotalRatings > 0 {
		satisfied := s.RatingCounts[3] + s.RatingCounts[4] // ratings 4 and 5
		s.SatisfactionPct = float64(satisfied) / float64(s.TotalRatings) * 100
	}

	return &s, nil
}
