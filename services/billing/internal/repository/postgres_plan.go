package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/services/billing/internal/domain"
)

type postgresPlanRepo struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresPlanRepository(pool *pgxpool.Pool, logger *zap.Logger) PlanRepository {
	return &postgresPlanRepo{pool: pool, logger: logger}
}

func (r *postgresPlanRepo) GetPlan(ctx context.Context, planID string) (*domain.Plan, error) {
	var p domain.Plan
	var limitsJSON, pricingJSON []byte

	err := r.pool.QueryRow(ctx,
		`SELECT plan_id, name, limits, pricing, is_active, created_at
		 FROM plans WHERE plan_id = $1`,
		planID,
	).Scan(&p.PlanID, &p.Name, &limitsJSON, &pricingJSON, &p.IsActive, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("plan", planID)
	}
	if err != nil {
		return nil, err
	}

	_ = json.Unmarshal(limitsJSON, &p.Limits)
	_ = json.Unmarshal(pricingJSON, &p.Pricing)
	return &p, nil
}

func (r *postgresPlanRepo) ListPlans(ctx context.Context) ([]domain.Plan, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT plan_id, name, limits, pricing, is_active, created_at
		 FROM plans WHERE is_active = true ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []domain.Plan
	for rows.Next() {
		var p domain.Plan
		var limitsJSON, pricingJSON []byte
		if err := rows.Scan(&p.PlanID, &p.Name, &limitsJSON, &pricingJSON, &p.IsActive, &p.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(limitsJSON, &p.Limits)
		_ = json.Unmarshal(pricingJSON, &p.Pricing)
		plans = append(plans, p)
	}
	return plans, rows.Err()
}
