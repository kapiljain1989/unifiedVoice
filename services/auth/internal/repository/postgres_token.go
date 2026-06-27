package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/auth/internal/domain"

	apperrors "github.com/unifiedvoice/pkg/errors"
)

type postgresRefreshTokenRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRefreshTokenRepo(pool *pgxpool.Pool) RefreshTokenRepository {
	return &postgresRefreshTokenRepo{pool: pool}
}

func (r *postgresRefreshTokenRepo) Create(ctx context.Context, token *domain.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (token_id, user_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at`

	return r.pool.QueryRow(ctx, query,
		token.TokenID, token.UserID, token.TokenHash, token.ExpiresAt,
	).Scan(&token.CreatedAt)
}

func (r *postgresRefreshTokenRepo) GetByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	query := `
		SELECT token_id, user_id, token_hash, expires_at, created_at, revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()`

	token := &domain.RefreshToken{}
	err := r.pool.QueryRow(ctx, query, tokenHash).Scan(
		&token.TokenID, &token.UserID, &token.TokenHash,
		&token.ExpiresAt, &token.CreatedAt, &token.RevokedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.Unauthorized("invalid or expired refresh token")
		}
		return nil, err
	}
	return token, nil
}

func (r *postgresRefreshTokenRepo) Revoke(ctx context.Context, tokenID string) error {
	query := `UPDATE refresh_tokens SET revoked_at = NOW() WHERE token_id = $1`
	_, err := r.pool.Exec(ctx, query, tokenID)
	return err
}

func (r *postgresRefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID string) error {
	query := `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`
	_, err := r.pool.Exec(ctx, query, userID)
	return err
}

func (r *postgresRefreshTokenRepo) DeleteExpired(ctx context.Context, before time.Time) error {
	query := `DELETE FROM refresh_tokens WHERE expires_at < $1`
	_, err := r.pool.Exec(ctx, query, before)
	return err
}

type postgresLoginAttemptRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresLoginAttemptRepo(pool *pgxpool.Pool) LoginAttemptRepository {
	return &postgresLoginAttemptRepo{pool: pool}
}

func (r *postgresLoginAttemptRepo) Record(ctx context.Context, attempt *domain.LoginAttempt) error {
	query := `
		INSERT INTO login_attempts (email, ip_address, success, user_agent)
		VALUES ($1, $2, $3, $4)`

	_, err := r.pool.Exec(ctx, query,
		attempt.Email, attempt.IPAddress, attempt.Success, attempt.UserAgent,
	)
	return err
}

func (r *postgresLoginAttemptRepo) CountRecentFailures(ctx context.Context, email string, since time.Time) (int, error) {
	query := `
		SELECT COUNT(*) FROM login_attempts
		WHERE email = $1 AND success = false AND created_at > $2`

	var count int
	err := r.pool.QueryRow(ctx, query, email, since).Scan(&count)
	return count, err
}
