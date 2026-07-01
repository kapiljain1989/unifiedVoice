package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const createSIPRouteSQL = `
	INSERT INTO sip_routes (id, tenant_id, credential_id, agent_id, phone_number,
	    description, active, max_concurrent, created_by)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

const getSIPRouteByIDSQL = `
	SELECT id, tenant_id, credential_id, agent_id, phone_number,
	       description, active, max_concurrent, created_by, created_at, updated_at
	FROM sip_routes
	WHERE id = $1 AND tenant_id = $2`

const getSIPRouteByPhoneSQL = `
	SELECT id, tenant_id, credential_id, agent_id, phone_number,
	       description, active, max_concurrent, created_by, created_at, updated_at
	FROM sip_routes
	WHERE phone_number = $1 AND active = true`

const listSIPRoutesByTenantSQL = `
	SELECT id, tenant_id, credential_id, agent_id, phone_number,
	       description, active, max_concurrent, created_by, created_at, updated_at
	FROM sip_routes
	WHERE tenant_id = $1
	ORDER BY created_at DESC`

const updateSIPRouteSQL = `
	UPDATE sip_routes
	SET credential_id = $1, agent_id = $2, phone_number = $3,
	    description = $4, active = $5, max_concurrent = $6
	WHERE id = $7 AND tenant_id = $8`

const deleteSIPRouteSQL = `
	DELETE FROM sip_routes WHERE id = $1 AND tenant_id = $2`

type SIPRouteRepo interface {
	Create(ctx context.Context, r *domain.SIPRoute) error
	GetByID(ctx context.Context, tenantID, id string) (*domain.SIPRoute, error)
	GetByPhoneNumber(ctx context.Context, phoneNumber string) (*domain.SIPRoute, error)
	List(ctx context.Context, tenantID string) ([]domain.SIPRoute, error)
	Update(ctx context.Context, r *domain.SIPRoute) error
	Delete(ctx context.Context, tenantID, id string) error
}

type postgresSIPRouteRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresSIPRouteRepo(pool *pgxpool.Pool) SIPRouteRepo {
	return &postgresSIPRouteRepo{pool: pool}
}

func (r *postgresSIPRouteRepo) Create(ctx context.Context, route *domain.SIPRoute) error {
	_, err := r.pool.Exec(ctx, createSIPRouteSQL,
		route.ID, route.TenantID, route.CredentialID, route.AgentID,
		route.PhoneNumber, route.Description, route.Active, route.MaxConcurrent,
		route.CreatedBy,
	)
	if err != nil {
		return fmt.Errorf("inserting sip route: %w", err)
	}
	return nil
}

func (r *postgresSIPRouteRepo) GetByID(ctx context.Context, tenantID, id string) (*domain.SIPRoute, error) {
	var route domain.SIPRoute
	err := r.pool.QueryRow(ctx, getSIPRouteByIDSQL, id, tenantID).Scan(
		&route.ID, &route.TenantID, &route.CredentialID, &route.AgentID,
		&route.PhoneNumber, &route.Description, &route.Active, &route.MaxConcurrent,
		&route.CreatedBy, &route.CreatedAt, &route.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying sip route: %w", err)
	}
	return &route, nil
}

func (r *postgresSIPRouteRepo) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*domain.SIPRoute, error) {
	var route domain.SIPRoute
	err := r.pool.QueryRow(ctx, getSIPRouteByPhoneSQL, phoneNumber).Scan(
		&route.ID, &route.TenantID, &route.CredentialID, &route.AgentID,
		&route.PhoneNumber, &route.Description, &route.Active, &route.MaxConcurrent,
		&route.CreatedBy, &route.CreatedAt, &route.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying sip route by phone: %w", err)
	}
	return &route, nil
}

func (r *postgresSIPRouteRepo) List(ctx context.Context, tenantID string) ([]domain.SIPRoute, error) {
	rows, err := r.pool.Query(ctx, listSIPRoutesByTenantSQL, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listing sip routes: %w", err)
	}
	defer rows.Close()

	var routes []domain.SIPRoute
	for rows.Next() {
		var route domain.SIPRoute
		if err := rows.Scan(
			&route.ID, &route.TenantID, &route.CredentialID, &route.AgentID,
			&route.PhoneNumber, &route.Description, &route.Active, &route.MaxConcurrent,
			&route.CreatedBy, &route.CreatedAt, &route.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning sip route: %w", err)
		}
		routes = append(routes, route)
	}
	return routes, nil
}

func (r *postgresSIPRouteRepo) Update(ctx context.Context, route *domain.SIPRoute) error {
	_, err := r.pool.Exec(ctx, updateSIPRouteSQL,
		route.CredentialID, route.AgentID, route.PhoneNumber,
		route.Description, route.Active, route.MaxConcurrent,
		route.ID, route.TenantID,
	)
	if err != nil {
		return fmt.Errorf("updating sip route: %w", err)
	}
	return nil
}

func (r *postgresSIPRouteRepo) Delete(ctx context.Context, tenantID, id string) error {
	_, err := r.pool.Exec(ctx, deleteSIPRouteSQL, id, tenantID)
	if err != nil {
		return fmt.Errorf("deleting sip route: %w", err)
	}
	return nil
}
