package repository

import (
	"context"

	"github.com/unifiedvoice/services/billing/internal/domain"
)

type UsageRepository interface {
	InsertEvent(ctx context.Context, event *domain.UsageEvent) error
	UpsertSummary(ctx context.Context, tenantID string, resource domain.ResourceType, period string, quantity float64) error
	GetSummary(ctx context.Context, tenantID string, resource domain.ResourceType, period string) (*domain.UsageSummary, error)
	GetSummaries(ctx context.Context, tenantID string, period string) ([]domain.UsageSummary, error)
	GetDailySummaries(ctx context.Context, tenantID string, resource domain.ResourceType, from, to string) ([]domain.UsageSummary, error)
}

type PlanRepository interface {
	GetPlan(ctx context.Context, planID string) (*domain.Plan, error)
	ListPlans(ctx context.Context) ([]domain.Plan, error)
}

type SubscriptionRepository interface {
	GetSubscription(ctx context.Context, tenantID string) (*domain.TenantSubscription, error)
	UpsertSubscription(ctx context.Context, sub *domain.TenantSubscription) error
	ListAllSubscriptions(ctx context.Context) ([]domain.TenantSubscription, error)
}
