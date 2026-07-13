package repository

import (
	"context"
	"encoding/json"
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
	var configJSON []byte
	err := r.pool.QueryRow(ctx,
		`SELECT tenant_id, purpose, credential_id, model, config, created_at, updated_at
		 FROM tenant_settings WHERE tenant_id = $1 AND purpose = $2`, tenantID, purpose,
	).Scan(&s.TenantID, &s.Purpose, &s.CredentialID, &s.Model, &configJSON, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying tenant setting: %w", err)
	}
	if len(configJSON) > 0 {
		_ = json.Unmarshal(configJSON, &s.Config)
	}
	return &s, nil
}

func (r *PostgresSettingsRepo) ListByTenant(ctx context.Context, tenantID string) ([]domain.TenantSetting, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT tenant_id, purpose, credential_id, model, config, created_at, updated_at
		 FROM tenant_settings WHERE tenant_id = $1 ORDER BY purpose`, tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing tenant settings: %w", err)
	}
	defer rows.Close()

	var settings []domain.TenantSetting
	for rows.Next() {
		var s domain.TenantSetting
		var configJSON []byte
		if err := rows.Scan(&s.TenantID, &s.Purpose, &s.CredentialID, &s.Model, &configJSON, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning tenant setting: %w", err)
		}
		if len(configJSON) > 0 {
			_ = json.Unmarshal(configJSON, &s.Config)
		}
		settings = append(settings, s)
	}
	return settings, nil
}

func (r *PostgresSettingsRepo) Upsert(ctx context.Context, setting *domain.TenantSetting) error {
	configJSON, err := json.Marshal(setting.Config)
	if err != nil {
		return fmt.Errorf("marshalling config: %w", err)
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO tenant_settings (tenant_id, purpose, credential_id, model, config)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (tenant_id, purpose) DO UPDATE
		 SET credential_id = EXCLUDED.credential_id, model = EXCLUDED.model, config = EXCLUDED.config`,
		setting.TenantID, setting.Purpose, setting.CredentialID, setting.Model, configJSON,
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
