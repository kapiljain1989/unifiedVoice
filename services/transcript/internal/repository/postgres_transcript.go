package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/services/transcript/internal/domain"
)

type PostgresTranscriptRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresTranscriptRepo(pool *pgxpool.Pool) *PostgresTranscriptRepo {
	return &PostgresTranscriptRepo{pool: pool}
}

func (r *PostgresTranscriptRepo) Create(ctx context.Context, t *domain.Transcript) error {
	segJSON, err := json.Marshal(t.Segments)
	if err != nil {
		return fmt.Errorf("marshaling segments: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO transcripts (id, job_id, tenant_id, language, full_text, segments,
			provider, model, audio_duration_ms, word_count, confidence, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		t.ID, t.JobID, t.TenantID, t.Language, t.FullText, segJSON,
		t.Provider, t.Model, t.AudioDurationMs, t.WordCount, t.Confidence, t.Status,
	)
	if err != nil {
		return fmt.Errorf("inserting transcript: %w", err)
	}
	return nil
}

func (r *PostgresTranscriptRepo) GetByID(ctx context.Context, tenantID, id string) (*domain.Transcript, error) {
	var t domain.Transcript
	var segJSON []byte

	err := r.pool.QueryRow(ctx, `
		SELECT id, job_id, tenant_id, language, full_text, segments,
			COALESCE(provider, ''), COALESCE(model, ''),
			audio_duration_ms, word_count, confidence, status, created_at, updated_at
		FROM transcripts
		WHERE id = $1 AND tenant_id = $2`, id, tenantID,
	).Scan(
		&t.ID, &t.JobID, &t.TenantID, &t.Language, &t.FullText, &segJSON,
		&t.Provider, &t.Model,
		&t.AudioDurationMs, &t.WordCount, &t.Confidence, &t.Status, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("transcript", id)
		}
		return nil, fmt.Errorf("querying transcript: %w", err)
	}

	if err := json.Unmarshal(segJSON, &t.Segments); err != nil {
		return nil, fmt.Errorf("unmarshaling segments: %w", err)
	}

	return &t, nil
}

func (r *PostgresTranscriptRepo) GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.Transcript, error) {
	var t domain.Transcript
	var segJSON []byte

	err := r.pool.QueryRow(ctx, `
		SELECT id, job_id, tenant_id, language, full_text, segments,
			COALESCE(provider, ''), COALESCE(model, ''),
			audio_duration_ms, word_count, confidence, status, created_at, updated_at
		FROM transcripts
		WHERE job_id = $1 AND tenant_id = $2`, jobID, tenantID,
	).Scan(
		&t.ID, &t.JobID, &t.TenantID, &t.Language, &t.FullText, &segJSON,
		&t.Provider, &t.Model,
		&t.AudioDurationMs, &t.WordCount, &t.Confidence, &t.Status, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("transcript", jobID)
		}
		return nil, fmt.Errorf("querying transcript by job: %w", err)
	}

	if err := json.Unmarshal(segJSON, &t.Segments); err != nil {
		return nil, fmt.Errorf("unmarshaling segments: %w", err)
	}

	return &t, nil
}

func (r *PostgresTranscriptRepo) GetTextByJobID(ctx context.Context, jobID string) (string, error) {
	var text string
	err := r.pool.QueryRow(ctx, `SELECT full_text FROM transcripts WHERE job_id = $1`, jobID).Scan(&text)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", apperrors.NotFound("transcript", jobID)
		}
		return "", fmt.Errorf("querying transcript text: %w", err)
	}
	return text, nil
}

func (r *PostgresTranscriptRepo) Update(ctx context.Context, t *domain.Transcript) error {
	segJSON, err := json.Marshal(t.Segments)
	if err != nil {
		return fmt.Errorf("marshaling segments: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		UPDATE transcripts
		SET full_text = $1, segments = $2, word_count = $3, status = $4
		WHERE id = $5 AND tenant_id = $6`,
		t.FullText, segJSON, t.WordCount, t.Status, t.ID, t.TenantID,
	)
	if err != nil {
		return fmt.Errorf("updating transcript: %w", err)
	}
	return nil
}

func (r *PostgresTranscriptRepo) ListByTenant(ctx context.Context, tenantID string, filter TranscriptFilter) ([]domain.Transcript, int, error) {
	countQuery := "SELECT COUNT(*) FROM transcripts WHERE tenant_id = $1"
	args := []interface{}{tenantID}
	argIdx := 2

	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.Language != nil {
		countQuery += fmt.Sprintf(" AND language = $%d", argIdx)
		args = append(args, *filter.Language)
		argIdx++
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting transcripts: %w", err)
	}

	sortBy := "created_at"
	allowed := map[string]bool{"created_at": true, "updated_at": true, "audio_duration_ms": true, "language": true}
	if filter.SortBy != "" && allowed[filter.SortBy] {
		sortBy = filter.SortBy
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	query := `
		SELECT id, job_id, tenant_id, language, full_text, segments,
			COALESCE(provider, ''), COALESCE(model, ''),
			audio_duration_ms, word_count, confidence, status, created_at, updated_at
		FROM transcripts
		WHERE tenant_id = $1`

	filterArgs := []interface{}{tenantID}
	filterIdx := 2

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", filterIdx)
		filterArgs = append(filterArgs, *filter.Status)
		filterIdx++
	}
	if filter.Language != nil {
		query += fmt.Sprintf(" AND language = $%d", filterIdx)
		filterArgs = append(filterArgs, *filter.Language)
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
		return nil, 0, fmt.Errorf("listing transcripts: %w", err)
	}
	defer rows.Close()

	var transcripts []domain.Transcript
	for rows.Next() {
		var t domain.Transcript
		var segJSON []byte

		if err := rows.Scan(
			&t.ID, &t.JobID, &t.TenantID, &t.Language, &t.FullText, &segJSON,
			&t.Provider, &t.Model,
			&t.AudioDurationMs, &t.WordCount, &t.Confidence, &t.Status, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning transcript: %w", err)
		}

		if err := json.Unmarshal(segJSON, &t.Segments); err != nil {
			return nil, 0, fmt.Errorf("unmarshaling segments: %w", err)
		}

		transcripts = append(transcripts, t)
	}

	return transcripts, total, nil
}

func (r *PostgresTranscriptRepo) Search(ctx context.Context, tenantID string, filter SearchFilter) ([]domain.SearchResult, int, error) {
	countQuery := "SELECT COUNT(*) FROM transcripts WHERE tenant_id = $1 AND search_vector @@ plainto_tsquery('english', $2)"
	args := []interface{}{tenantID, filter.Query}
	argIdx := 3

	if filter.Language != nil {
		countQuery += fmt.Sprintf(" AND language = $%d", argIdx)
		args = append(args, *filter.Language)
		argIdx++
	}
	if filter.From != nil {
		countQuery += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *filter.From)
		argIdx++
	}
	if filter.To != nil {
		countQuery += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *filter.To)
		argIdx++
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting search results: %w", err)
	}

	if total == 0 {
		return []domain.SearchResult{}, 0, nil
	}

	query := `
		SELECT id,
			ts_headline('english', full_text, plainto_tsquery('english', $2),
				'StartSel=<em>, StopSel=</em>, MaxWords=50, MinWords=20, MaxFragments=3') AS snippet,
			ts_rank(search_vector, plainto_tsquery('english', $2)) AS score,
			language, created_at, word_count, audio_duration_ms, status
		FROM transcripts
		WHERE tenant_id = $1 AND search_vector @@ plainto_tsquery('english', $2)`

	dataArgs := []interface{}{tenantID, filter.Query}
	dataIdx := 3

	if filter.Language != nil {
		query += fmt.Sprintf(" AND language = $%d", dataIdx)
		dataArgs = append(dataArgs, *filter.Language)
		dataIdx++
	}
	if filter.From != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", dataIdx)
		dataArgs = append(dataArgs, *filter.From)
		dataIdx++
	}
	if filter.To != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", dataIdx)
		dataArgs = append(dataArgs, *filter.To)
		dataIdx++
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

	query += fmt.Sprintf(" ORDER BY score DESC, created_at DESC LIMIT $%d OFFSET $%d", dataIdx, dataIdx+1)
	dataArgs = append(dataArgs, pageSize, offset)

	rows, err := r.pool.Query(ctx, query, dataArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("searching transcripts: %w", err)
	}
	defer rows.Close()

	var results []domain.SearchResult
	for rows.Next() {
		var r domain.SearchResult
		if err := rows.Scan(
			&r.TranscriptID, &r.Snippet, &r.Score,
			&r.Language, &r.CreatedAt, &r.WordCount, &r.AudioDurationMs, &r.Status,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning search result: %w", err)
		}
		results = append(results, r)
	}

	return results, total, nil
}
