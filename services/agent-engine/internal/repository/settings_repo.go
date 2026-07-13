package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type SettingsRepo interface {
	GetByPurpose(ctx context.Context, tenantID, purpose string) (*domain.TenantSetting, error)
	ListByTenant(ctx context.Context, tenantID string) ([]domain.TenantSetting, error)
	Upsert(ctx context.Context, setting *domain.TenantSetting) error
	Delete(ctx context.Context, tenantID, purpose string) error
}

type PostgresSettingsRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresSettingsRepo(pool *pgxpool.Pool) *PostgresSettingsRepo {
	return &PostgresSettingsRepo{pool: pool}
}

func (r *PostgresSettingsRepo) GetByPurpose(ctx context.Context, tenantID, purpose string) (*domain.TenantSetting, error) {
	var s domain.TenantSetting
	err := r.pool.QueryRow(ctx,
		`SELECT tenant_id, purpose, credential_id, model, created_at, updated_at
		 FROM tenant_settings WHERE tenant_id = $1 AND purpose = $2`, tenantID, purpose,
	).Scan(&s.TenantID, &s.Purpose, &s.CredentialID, &s.Model, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying tenant setting: %w", err)
	}
	return &s, nil
}

func (r *PostgresSettingsRepo) ListByTenant(ctx context.Context, tenantID string) ([]domain.TenantSetting, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT tenant_id, purpose, credential_id, model, created_at, updated_at
		 FROM tenant_settings WHERE tenant_id = $1 ORDER BY purpose`, tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing tenant settings: %w", err)
	}
	defer rows.Close()

	var settings []domain.TenantSetting
	for rows.Next() {
		var s domain.TenantSetting
		if err := rows.Scan(&s.TenantID, &s.Purpose, &s.CredentialID, &s.Model, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning tenant setting: %w", err)
		}
		settings = append(settings, s)
	}
	return settings, nil
}

func (r *PostgresSettingsRepo) Upsert(ctx context.Context, setting *domain.TenantSetting) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tenant_settings (tenant_id, purpose, credential_id, model)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (tenant_id, purpose) DO UPDATE
		 SET credential_id = EXCLUDED.credential_id, model = EXCLUDED.model`,
		setting.TenantID, setting.Purpose, setting.CredentialID, setting.Model,
	)
	if err != nil {
		return fmt.Errorf("upserting tenant setting: %w", err)
	}
	return nil
}

func (r *PostgresSettingsRepo) Delete(ctx context.Context, tenantID, purpose string) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM tenant_settings WHERE tenant_id = $1 AND purpose = $2`, tenantID, purpose,
	)
	if err != nil {
		return fmt.Errorf("deleting tenant setting: %w", err)
	}
	return nil
}
