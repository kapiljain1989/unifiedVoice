package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/services/admin/internal/domain"
)

type postgresSystemConfigRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresSystemConfigRepo(pool *pgxpool.Pool) SystemConfigRepository {
	return &postgresSystemConfigRepo{pool: pool}
}

func (r *postgresSystemConfigRepo) List(ctx context.Context) ([]domain.SystemConfig, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT key, value, description, updated_at, COALESCE(updated_by, '') FROM system_configs ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []domain.SystemConfig
	for rows.Next() {
		var c domain.SystemConfig
		if err := rows.Scan(&c.Key, &c.Value, &c.Description, &c.UpdatedAt, &c.UpdatedBy); err != nil {
			return nil, err
		}
		configs = append(configs, c)
	}
	return configs, rows.Err()
}

func (r *postgresSystemConfigRepo) GetByKey(ctx context.Context, key string) (*domain.SystemConfig, error) {
	var c domain.SystemConfig
	err := r.pool.QueryRow(ctx,
		`SELECT key, value, description, updated_at, COALESCE(updated_by, '') FROM system_configs WHERE key = $1`, key,
	).Scan(&c.Key, &c.Value, &c.Description, &c.UpdatedAt, &c.UpdatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("system_config", key)
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *postgresSystemConfigRepo) Upsert(ctx context.Context, cfg *domain.SystemConfig) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO system_configs (key, value, description, updated_by)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (key)
		 DO UPDATE SET value = $2, description = $3, updated_by = $4, updated_at = NOW()`,
		cfg.Key, cfg.Value, cfg.Description, cfg.UpdatedBy,
	)
	return err
}
