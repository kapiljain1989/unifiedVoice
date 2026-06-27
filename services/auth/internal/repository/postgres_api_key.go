package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/auth/internal/domain"

	apperrors "github.com/unifiedvoice/pkg/errors"
)

type postgresAPIKeyRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresAPIKeyRepo(pool *pgxpool.Pool) APIKeyRepository {
	return &postgresAPIKeyRepo{pool: pool}
}

func (r *postgresAPIKeyRepo) Create(ctx context.Context, key *domain.APIKey) error {
	query := `
		INSERT INTO api_keys (key_id, user_id, org_id, tenant_id, name, key_prefix, key_hash, scopes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at, updated_at`

	return r.pool.QueryRow(ctx, query,
		key.KeyID, key.UserID, key.OrgID, key.TenantID, key.Name, key.KeyPrefix, key.KeyHash, key.Scopes,
	).Scan(&key.CreatedAt, &key.UpdatedAt)
}

func (r *postgresAPIKeyRepo) GetByHash(ctx context.Context, hash string) (*domain.APIKey, error) {
	query := `
		SELECT key_id, user_id, org_id, tenant_id, name, key_prefix, key_hash, scopes, last_used_at, expires_at, revoked_at, created_at, updated_at
		FROM api_keys
		WHERE key_hash = $1 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > NOW())`

	key := &domain.APIKey{}
	err := r.pool.QueryRow(ctx, query, hash).Scan(
		&key.KeyID, &key.UserID, &key.OrgID, &key.TenantID, &key.Name, &key.KeyPrefix,
		&key.KeyHash, &key.Scopes, &key.LastUsedAt, &key.ExpiresAt, &key.RevokedAt, &key.CreatedAt, &key.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("api_key", hash)
		}
		return nil, err
	}
	return key, nil
}

func (r *postgresAPIKeyRepo) ListByUser(ctx context.Context, userID string) ([]domain.APIKey, error) {
	query := `
		SELECT key_id, user_id, org_id, tenant_id, name, key_prefix, key_hash, scopes, last_used_at, expires_at, revoked_at, created_at, updated_at
		FROM api_keys
		WHERE user_id = $1
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []domain.APIKey
	for rows.Next() {
		var k domain.APIKey
		if err := rows.Scan(
			&k.KeyID, &k.UserID, &k.OrgID, &k.TenantID, &k.Name, &k.KeyPrefix,
			&k.KeyHash, &k.Scopes, &k.LastUsedAt, &k.ExpiresAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt,
		); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (r *postgresAPIKeyRepo) Revoke(ctx context.Context, keyID string) error {
	query := `
		UPDATE api_keys
		SET revoked_at = NOW(), updated_at = NOW()
		WHERE key_id = $1`

	ct, err := r.pool.Exec(ctx, query, keyID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return apperrors.NotFound("api_key", keyID)
	}
	return nil
}

func (r *postgresAPIKeyRepo) UpdateLastUsed(ctx context.Context, keyID string) error {
	query := `
		UPDATE api_keys
		SET last_used_at = NOW(), updated_at = NOW()
		WHERE key_id = $1`

	ct, err := r.pool.Exec(ctx, query, keyID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return apperrors.NotFound("api_key", keyID)
	}
	return nil
}
