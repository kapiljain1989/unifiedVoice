package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/services/admin/internal/domain"
)

type postgresFeatureFlagRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresFeatureFlagRepo(pool *pgxpool.Pool) FeatureFlagRepository {
	return &postgresFeatureFlagRepo{pool: pool}
}

func (r *postgresFeatureFlagRepo) List(ctx context.Context) ([]domain.FeatureFlag, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, key, description, enabled, tenant_id, metadata, created_at, updated_at
		 FROM feature_flags ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var flags []domain.FeatureFlag
	for rows.Next() {
		var f domain.FeatureFlag
		var metaJSON []byte
		if err := rows.Scan(&f.ID, &f.Key, &f.Description, &f.Enabled, &f.TenantID, &metaJSON, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(metaJSON, &f.Metadata)
		if f.Metadata == nil {
			f.Metadata = map[string]interface{}{}
		}
		flags = append(flags, f)
	}
	return flags, rows.Err()
}

func (r *postgresFeatureFlagRepo) GetByID(ctx context.Context, id string) (*domain.FeatureFlag, error) {
	var f domain.FeatureFlag
	var metaJSON []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, key, description, enabled, tenant_id, metadata, created_at, updated_at
		 FROM feature_flags WHERE id = $1`, id,
	).Scan(&f.ID, &f.Key, &f.Description, &f.Enabled, &f.TenantID, &metaJSON, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("feature_flag", id)
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(metaJSON, &f.Metadata)
	if f.Metadata == nil {
		f.Metadata = map[string]interface{}{}
	}
	return &f, nil
}

func (r *postgresFeatureFlagRepo) GetByKey(ctx context.Context, key string) (*domain.FeatureFlag, error) {
	var f domain.FeatureFlag
	var metaJSON []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, key, description, enabled, tenant_id, metadata, created_at, updated_at
		 FROM feature_flags WHERE key = $1 AND tenant_id IS NULL`, key,
	).Scan(&f.ID, &f.Key, &f.Description, &f.Enabled, &f.TenantID, &metaJSON, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("feature_flag", key)
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(metaJSON, &f.Metadata)
	if f.Metadata == nil {
		f.Metadata = map[string]interface{}{}
	}
	return &f, nil
}

func (r *postgresFeatureFlagRepo) Create(ctx context.Context, flag *domain.FeatureFlag) error {
	metaJSON, _ := json.Marshal(flag.Metadata)
	return r.pool.QueryRow(ctx,
		`INSERT INTO feature_flags (id, key, description, enabled, tenant_id, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING created_at, updated_at`,
		flag.ID, flag.Key, flag.Description, flag.Enabled, flag.TenantID, metaJSON,
	).Scan(&flag.CreatedAt, &flag.UpdatedAt)
}

func (r *postgresFeatureFlagRepo) Update(ctx context.Context, flag *domain.FeatureFlag) error {
	metaJSON, _ := json.Marshal(flag.Metadata)
	tag, err := r.pool.Exec(ctx,
		`UPDATE feature_flags SET key = $2, description = $3, enabled = $4, tenant_id = $5, metadata = $6
		 WHERE id = $1`,
		flag.ID, flag.Key, flag.Description, flag.Enabled, flag.TenantID, metaJSON,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("feature_flag", flag.ID)
	}
	return nil
}

func (r *postgresFeatureFlagRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM feature_flags WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("feature_flag", id)
	}
	return nil
}
