package service

import (
	"context"

	"github.com/unifiedvoice/services/admin/internal/domain"
)

type CreateFlagRequest struct {
	Key         string                 `json:"key" binding:"required"`
	Description string                 `json:"description"`
	Enabled     bool                   `json:"enabled"`
	TenantID    *string                `json:"tenant_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type UpdateFlagRequest struct {
	Key         *string                `json:"key,omitempty"`
	Description *string                `json:"description,omitempty"`
	Enabled     *bool                  `json:"enabled,omitempty"`
	TenantID    *string                `json:"tenant_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type UpdateConfigRequest struct {
	Value       string `json:"value" binding:"required"`
	Description string `json:"description"`
}

type ServiceConfig struct {
	Name string `mapstructure:"name"`
	URL  string `mapstructure:"url"`
}

type AdminService interface {
	ListFlags(ctx context.Context) ([]domain.FeatureFlag, error)
	CreateFlag(ctx context.Context, req CreateFlagRequest) (*domain.FeatureFlag, error)
	UpdateFlag(ctx context.Context, id string, req UpdateFlagRequest) (*domain.FeatureFlag, error)
	DeleteFlag(ctx context.Context, id string) error
	GetFlagByKey(ctx context.Context, key string) (*domain.FeatureFlag, error)

	GetServiceHealth(ctx context.Context) ([]domain.ServiceHealth, error)
	ListTenants(ctx context.Context) ([]domain.TenantInfo, error)

	ListConfigs(ctx context.Context) ([]domain.SystemConfig, error)
	UpdateConfig(ctx context.Context, key string, req UpdateConfigRequest, updatedBy string) (*domain.SystemConfig, error)
}
