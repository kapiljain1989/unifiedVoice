package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/auth/internal/domain"

	apperrors "github.com/unifiedvoice/pkg/errors"
)

type postgresUserRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepo(pool *pgxpool.Pool) UserRepository {
	return &postgresUserRepo{pool: pool}
}

func (r *postgresUserRepo) Create(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (user_id, email, password_hash, full_name, status, mfa_enabled)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at`

	return r.pool.QueryRow(ctx, query,
		user.UserID, user.Email, user.PasswordHash, user.FullName, user.Status, user.MFAEnabled,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
}

func (r *postgresUserRepo) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	query := `
		SELECT user_id, email, password_hash, full_name, status, mfa_enabled, COALESCE(mfa_secret, ''), created_at, updated_at
		FROM users WHERE user_id = $1`

	user := &domain.User{}
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&user.UserID, &user.Email, &user.PasswordHash, &user.FullName,
		&user.Status, &user.MFAEnabled, &user.MFASecret, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user", userID)
		}
		return nil, err
	}
	return user, nil
}

func (r *postgresUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT user_id, email, password_hash, full_name, status, mfa_enabled, COALESCE(mfa_secret, ''), created_at, updated_at
		FROM users WHERE email = $1`

	user := &domain.User{}
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.UserID, &user.Email, &user.PasswordHash, &user.FullName,
		&user.Status, &user.MFAEnabled, &user.MFASecret, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user", email)
		}
		return nil, err
	}
	return user, nil
}

func (r *postgresUserRepo) Update(ctx context.Context, user *domain.User) error {
	query := `
		UPDATE users
		SET full_name = $2, password_hash = $3, status = $4, mfa_enabled = $5, mfa_secret = $6
		WHERE user_id = $1`

	ct, err := r.pool.Exec(ctx, query,
		user.UserID, user.FullName, user.PasswordHash, user.Status, user.MFAEnabled, user.MFASecret,
	)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return apperrors.NotFound("user", user.UserID)
	}
	return nil
}
