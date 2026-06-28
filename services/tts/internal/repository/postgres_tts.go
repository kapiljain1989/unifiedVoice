package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/tts/internal/domain"
)

type postgresTTSRepo struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresTTSRepository(pool *pgxpool.Pool, logger *zap.Logger) TTSRepository {
	return &postgresTTSRepo{pool: pool, logger: logger}
}

func (r *postgresTTSRepo) Create(ctx context.Context, req *domain.TTSRequest) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tts_requests (id, tenant_id, user_id, job_id, text, voice_id, language, format, provider, model, status, characters, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		req.ID, req.TenantID, req.UserID, req.JobID, req.Text, req.VoiceID,
		req.Language, req.Format, req.Provider, req.Model, req.Status,
		req.Characters, req.CreatedAt, req.UpdatedAt,
	)
	return err
}

func (r *postgresTTSRepo) GetByID(ctx context.Context, tenantID, id string) (*domain.TTSRequest, error) {
	var req domain.TTSRequest
	var durationMs *int64
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, user_id, job_id, text, voice_id, language, format, provider, model,
		        status, duration_ms, characters, file_path, audio_url, error_message, created_at, updated_at
		 FROM tts_requests WHERE id = $1 AND tenant_id = $2`,
		id, tenantID,
	).Scan(
		&req.ID, &req.TenantID, &req.UserID, &req.JobID, &req.Text, &req.VoiceID,
		&req.Language, &req.Format, &req.Provider, &req.Model, &req.Status,
		&durationMs, &req.Characters, &req.FilePath, &req.AudioURL,
		&req.ErrorMessage, &req.CreatedAt, &req.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	req.DurationMs = durationMs
	return &req, nil
}

func (r *postgresTTSRepo) List(ctx context.Context, tenantID, userID string, limit, offset int) ([]domain.TTSRequest, int, error) {
	var total int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM tts_requests WHERE tenant_id = $1 AND user_id = $2`,
		tenantID, userID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, user_id, job_id, text, voice_id, language, format, provider, model,
		        status, duration_ms, characters, file_path, audio_url, error_message, created_at, updated_at
		 FROM tts_requests WHERE tenant_id = $1 AND user_id = $2
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		tenantID, userID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var requests []domain.TTSRequest
	for rows.Next() {
		var req domain.TTSRequest
		var durationMs *int64
		if err := rows.Scan(
			&req.ID, &req.TenantID, &req.UserID, &req.JobID, &req.Text, &req.VoiceID,
			&req.Language, &req.Format, &req.Provider, &req.Model, &req.Status,
			&durationMs, &req.Characters, &req.FilePath, &req.AudioURL,
			&req.ErrorMessage, &req.CreatedAt, &req.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		req.DurationMs = durationMs
		requests = append(requests, req)
	}

	return requests, total, nil
}

func (r *postgresTTSRepo) UpdateStatus(ctx context.Context, id string, status domain.TTSStatus, updates map[string]interface{}) error {
	query := `UPDATE tts_requests SET status = $1`
	args := []interface{}{status}
	argIdx := 2

	if v, ok := updates["duration_ms"]; ok {
		query += fmt.Sprintf(", duration_ms = $%d", argIdx)
		args = append(args, v)
		argIdx++
	}
	if v, ok := updates["file_path"]; ok {
		query += fmt.Sprintf(", file_path = $%d", argIdx)
		args = append(args, v)
		argIdx++
	}
	if v, ok := updates["audio_url"]; ok {
		query += fmt.Sprintf(", audio_url = $%d", argIdx)
		args = append(args, v)
		argIdx++
	}
	if v, ok := updates["error_message"]; ok {
		query += fmt.Sprintf(", error_message = $%d", argIdx)
		args = append(args, v)
		argIdx++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argIdx)
	args = append(args, id)

	_, err := r.pool.Exec(ctx, query, args...)
	return err
}

type postgresVoiceRepo struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresVoiceRepository(pool *pgxpool.Pool, logger *zap.Logger) VoiceRepository {
	return &postgresVoiceRepo{pool: pool, logger: logger}
}

func (r *postgresVoiceRepo) List(ctx context.Context, provider, language, gender string) ([]domain.Voice, error) {
	query := `SELECT id, name, language, gender, provider, model, is_default, sample_url, created_at FROM voices WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if provider != "" {
		query += fmt.Sprintf(" AND provider = $%d", argIdx)
		args = append(args, provider)
		argIdx++
	}
	if language != "" {
		query += fmt.Sprintf(" AND language = $%d", argIdx)
		args = append(args, language)
		argIdx++
	}
	if gender != "" {
		query += fmt.Sprintf(" AND gender = $%d", argIdx)
		args = append(args, gender)
		argIdx++
	}

	query += " ORDER BY is_default DESC, name ASC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var voices []domain.Voice
	for rows.Next() {
		var v domain.Voice
		if err := rows.Scan(&v.ID, &v.Name, &v.Language, &v.Gender, &v.Provider, &v.Model, &v.IsDefault, &v.SampleURL, &v.CreatedAt); err != nil {
			return nil, err
		}
		voices = append(voices, v)
	}

	return voices, nil
}

func (r *postgresVoiceRepo) GetByID(ctx context.Context, id string) (*domain.Voice, error) {
	var v domain.Voice
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, language, gender, provider, model, is_default, sample_url, created_at FROM voices WHERE id = $1`,
		id,
	).Scan(&v.ID, &v.Name, &v.Language, &v.Gender, &v.Provider, &v.Model, &v.IsDefault, &v.SampleURL, &v.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}
