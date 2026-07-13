package repository

import (
	"context"

	"github.com/unifiedvoice/services/admin/internal/domain"
)

type FeatureFlagRepository interface {
	List(ctx context.Context) ([]domain.FeatureFlag, error)
	GetByID(ctx context.Context, id string) (*domain.FeatureFlag, error)
	GetByKey(ctx context.Context, key string) (*domain.FeatureFlag, error)
	Create(ctx context.Context, flag *domain.FeatureFlag) error
	Update(ctx context.Context, flag *domain.FeatureFlag) error
	Delete(ctx context.Context, id string) error
}

type SystemConfigRepository interface {
	List(ctx context.Context) ([]domain.SystemConfig, error)
	GetByKey(ctx context.Context, key string) (*domain.SystemConfig, error)
	Upsert(ctx context.Context, cfg *domain.SystemConfig) error
}
