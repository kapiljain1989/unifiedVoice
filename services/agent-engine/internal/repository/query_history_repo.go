package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const recordQueryHistorySQL = `
	INSERT INTO query_history (id, tenant_id, credential_id, user_id, natural_query,
		generated_sql, row_count, execution_ms, status, error_message, source, saved_query_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

const listQueryHistorySQL = `
	SELECT h.id, h.tenant_id, h.credential_id, h.user_id, h.natural_query,
		h.generated_sql, h.row_count, h.execution_ms, h.status, h.error_message,
		h.source, h.saved_query_id, h.created_at,
		f.id, f.rating, f.comment
	FROM query_history h
	LEFT JOIN query_feedback f ON f.query_history_id = h.id
	WHERE h.tenant_id = $1 AND h.credential_id = $2
	ORDER BY h.created_at DESC
	LIMIT $3`

const getQueryHistoryByIDSQL = `
	SELECT h.id, h.tenant_id, h.credential_id, h.user_id, h.natural_query,
		h.generated_sql, h.row_count, h.execution_ms, h.status, h.error_message,
		h.source, h.saved_query_id, h.created_at,
		f.id, f.rating, f.comment
	FROM query_history h
	LEFT JOIN query_feedback f ON f.query_history_id = h.id
	WHERE h.id = $1 AND h.tenant_id = $2`

const getPositiveExamplesSQL = `
	SELECT h.natural_query, h.generated_sql
	FROM query_history h
	INNER JOIN query_feedback f ON f.query_history_id = h.id
	WHERE h.tenant_id = $1 AND h.credential_id = $2
		AND h.source = 'text_to_sql' AND f.rating = 'good'
		AND h.natural_query IS NOT NULL AND h.natural_query != ''
	ORDER BY f.created_at DESC
	LIMIT $3`

const setFeedbackSQL = `
	INSERT INTO query_feedback (id, query_history_id, tenant_id, user_id, rating, comment)
	VALUES ($1, $2, $3, $4, $5, $6)
	ON CONFLICT (query_history_id)
	DO UPDATE SET rating = EXCLUDED.rating, comment = EXCLUDED.comment`

const getFeedbackStatsSQL = `
	SELECT
		COUNT(h.id) AS total_queries,
		COUNT(f.id) AS rated_queries,
		COUNT(CASE WHEN f.rating = 'good' THEN 1 END) AS good_count,
		COUNT(CASE WHEN f.rating = 'bad' THEN 1 END) AS bad_count,
		COUNT(CASE WHEN h.source = 'text_to_sql' THEN 1 END) AS text_to_sql_total,
		COUNT(CASE WHEN h.source = 'text_to_sql' AND f.rating = 'good' THEN 1 END) AS text_to_sql_good
	FROM query_history h
	LEFT JOIN query_feedback f ON f.query_history_id = h.id
	WHERE h.tenant_id = $1 AND h.credential_id = $2`

// QueryHistoryRepo implements QueryHistoryRepoInterface using PostgreSQL (pgxpool).
// It records historical database query executions and user feedback for ML model improvement.
// Supports text-to-SQL training data extraction and feedback statistics.
// Tables: query_history (id ULID PRIMARY KEY, tenant_id for isolation),
// query_feedback (id ULID PRIMARY KEY, query_history_id foreign key).
type QueryHistoryRepo struct {
	pool *pgxpool.Pool
}

// NewQueryHistoryRepo creates a new PostgreSQL-backed query history repository.
// Example usage in cmd/server/main.go:
//
//	pool, _ := pgxpool.New(ctx, dbURL)
//	queryHistoryRepo := repository.NewQueryHistoryRepo(pool)
func NewQueryHistoryRepo(pool *pgxpool.Pool) *QueryHistoryRepo {
	return &QueryHistoryRepo{pool: pool}
}

// Record inserts a new query execution history entry.
// h.ID (ULID), h.TenantID, h.CredentialID, h.GeneratedSQL, and h.Status must be set by the caller.
// Optional fields (NaturalQuery, ErrorMessage, SavedQueryID) are stored as nullable.
func (r *QueryHistoryRepo) Record(ctx context.Context, h *domain.QueryHistory) error {
	var savedQueryID *string
	if h.SavedQueryID != "" {
		savedQueryID = &h.SavedQueryID
	}
	var naturalQuery *string
	if h.NaturalQuery != "" {
		naturalQuery = &h.NaturalQuery
	}
	var errorMsg *string
	if h.ErrorMessage != "" {
		errorMsg = &h.ErrorMessage
	}

	_, err := r.pool.Exec(ctx, recordQueryHistorySQL,
		h.ID, h.TenantID, h.CredentialID, h.UserID, naturalQuery,
		h.GeneratedSQL, h.RowCount, h.ExecutionMs, h.Status, errorMsg,
		h.Source, savedQueryID,
	)
	if err != nil {
		return fmt.Errorf("recording query history: %w", err)
	}
	return nil
}

// GetByID retrieves a query history entry by ID within a tenant's scope.
// Includes associated feedback (rating, comment) if present.
// Returns nil (no error) if the entry does not exist.
func (r *QueryHistoryRepo) GetByID(ctx context.Context, tenantID, id string) (*domain.QueryHistory, error) {
	h, err := scanHistoryRow(r.pool.QueryRow(ctx, getQueryHistoryByIDSQL, id, tenantID))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying history entry: %w", err)
	}
	return h, nil
}

// List retrieves recent query history entries for a tenant and credential, up to a limit.
// Results are sorted by created_at descending (newest first).
// Includes associated feedback for each entry.
// If limit <= 0, defaults to 50.
// Returns empty slice (not nil) if no entries exist.
func (r *QueryHistoryRepo) List(ctx context.Context, tenantID, credentialID string, limit int) ([]domain.QueryHistory, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, listQueryHistorySQL, tenantID, credentialID, limit)
	if err != nil {
		return nil, fmt.Errorf("listing query history: %w", err)
	}
	defer rows.Close()

	var history []domain.QueryHistory
	for rows.Next() {
		var h domain.QueryHistory
		var naturalQuery, errorMsg, savedQueryID *string
		var fID, fRating, fComment *string

		if err := rows.Scan(
			&h.ID, &h.TenantID, &h.CredentialID, &h.UserID, &naturalQuery,
			&h.GeneratedSQL, &h.RowCount, &h.ExecutionMs, &h.Status, &errorMsg,
			&h.Source, &savedQueryID, &h.CreatedAt,
			&fID, &fRating, &fComment,
		); err != nil {
			return nil, fmt.Errorf("scanning history row: %w", err)
		}

		if naturalQuery != nil {
			h.NaturalQuery = *naturalQuery
		}
		if errorMsg != nil {
			h.ErrorMessage = *errorMsg
		}
		if savedQueryID != nil {
			h.SavedQueryID = *savedQueryID
		}
		if fID != nil {
			h.Feedback = &domain.QueryFeedback{ID: *fID, Rating: *fRating}
			if fComment != nil {
				h.Feedback.Comment = *fComment
			}
		}

		history = append(history, h)
	}
	if history == nil {
		history = []domain.QueryHistory{}
	}
	return history, nil
}

// PositiveExample represents a natural language to SQL query pair with positive user feedback.
// Used for text-to-SQL model fine-tuning.
type PositiveExample struct {
	NaturalQuery string // Natural language query as input to the model
	GeneratedSQL string // SQL query marked as correct by user feedback
}

// GetPositiveExamples retrieves successful text-to-SQL query pairs (source='text_to_sql' and rating='good')
// for a tenant and credential, limited by count.
// Used to extract training data for model improvement.
// Returns empty slice if no positive examples exist.
func (r *QueryHistoryRepo) GetPositiveExamples(ctx context.Context, tenantID, credentialID string, limit int) ([]PositiveExample, error) {
	rows, err := r.pool.Query(ctx, getPositiveExamplesSQL, tenantID, credentialID, limit)
	if err != nil {
		return nil, fmt.Errorf("getting positive examples: %w", err)
	}
	defer rows.Close()

	var examples []PositiveExample
	for rows.Next() {
		var e PositiveExample
		if err := rows.Scan(&e.NaturalQuery, &e.GeneratedSQL); err != nil {
			return nil, fmt.Errorf("scanning positive example: %w", err)
		}
		examples = append(examples, e)
	}
	return examples, nil
}

// SetFeedback records or updates user feedback (good/bad rating + optional comment) on a query execution.
// Uses upsert semantics: if feedback already exists for the query, it is updated.
// feedbackID (ULID) must be unique and set by the caller.
// rating should be "good" or "bad".
func (r *QueryHistoryRepo) SetFeedback(ctx context.Context, tenantID, historyID, userID, feedbackID, rating, comment string) error {
	_, err := r.pool.Exec(ctx, setFeedbackSQL,
		feedbackID, historyID, tenantID, userID, rating, comment,
	)
	if err != nil {
		return fmt.Errorf("setting feedback: %w", err)
	}
	return nil
}

// GetFeedbackStats computes aggregated feedback statistics for a tenant and credential.
// Returns total queries, rated queries, good/bad counts, text-to-SQL metrics, and accuracy rate.
// AccuracyRate is calculated as GoodCount / RatedQueries (0 if no rated queries).
func (r *QueryHistoryRepo) GetFeedbackStats(ctx context.Context, tenantID, credentialID string) (*domain.FeedbackStats, error) {
	var stats domain.FeedbackStats
	err := r.pool.QueryRow(ctx, getFeedbackStatsSQL, tenantID, credentialID).Scan(
		&stats.TotalQueries, &stats.RatedQueries,
		&stats.GoodCount, &stats.BadCount,
		&stats.TextToSQLTotal, &stats.TextToSQLGood,
	)
	if err != nil {
		return nil, fmt.Errorf("getting feedback stats: %w", err)
	}
	if stats.RatedQueries > 0 {
		stats.AccuracyRate = float64(stats.GoodCount) / float64(stats.RatedQueries)
	}
	return &stats, nil
}

// scanHistoryRow unmarshals a single query history row with optional feedback.
// Helper method shared by GetByID and List queries.
// Handles nullable fields: natural_query, error_message, saved_query_id, feedback.
func scanHistoryRow(row pgx.Row) (*domain.QueryHistory, error) {
	var h domain.QueryHistory
	var naturalQuery, errorMsg, savedQueryID *string
	var fID, fRating, fComment *string

	err := row.Scan(
		&h.ID, &h.TenantID, &h.CredentialID, &h.UserID, &naturalQuery,
		&h.GeneratedSQL, &h.RowCount, &h.ExecutionMs, &h.Status, &errorMsg,
		&h.Source, &savedQueryID, &h.CreatedAt,
		&fID, &fRating, &fComment,
	)
	if err != nil {
		return nil, err
	}

	if naturalQuery != nil {
		h.NaturalQuery = *naturalQuery
	}
	if errorMsg != nil {
		h.ErrorMessage = *errorMsg
	}
	if savedQueryID != nil {
		h.SavedQueryID = *savedQueryID
	}
	if fID != nil {
		h.Feedback = &domain.QueryFeedback{ID: *fID, Rating: *fRating}
		if fComment != nil {
			h.Feedback.Comment = *fComment
		}
	}

	return &h, nil
}
