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

// SIPRouteRepo defines the contract for managing SIP phone number to agent routing.
// Routes map inbound phone numbers to agents and handle concurrent call limits.
type SIPRouteRepo interface {
	// Create inserts a new SIP route.
	Create(ctx context.Context, r *domain.SIPRoute) error
	// GetByID retrieves a route by ID, scoped to a specific tenant.
	// Returns nil if not found.
	GetByID(ctx context.Context, tenantID, id string) (*domain.SIPRoute, error)
	// GetByPhoneNumber retrieves an active route by phone number (globally scoped).
	// Returns nil if not found or if the route is inactive.
	GetByPhoneNumber(ctx context.Context, phoneNumber string) (*domain.SIPRoute, error)
	// List retrieves all routes for a tenant.
	List(ctx context.Context, tenantID string) ([]domain.SIPRoute, error)
	// Update modifies an existing route.
	Update(ctx context.Context, r *domain.SIPRoute) error
	// Delete removes a route from a tenant's scope.
	Delete(ctx context.Context, tenantID, id string) error
}

// postgresSIPRouteRepo implements SIPRouteRepo using PostgreSQL (pgxpool).
// It persists SIP phone number routes to agents for inbound call handling.
// Table: sip_routes (id ULID PRIMARY KEY, tenant_id for isolation).
type postgresSIPRouteRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresSIPRouteRepo creates a new PostgreSQL-backed SIP route repository.
// Example usage in cmd/server/main.go:
//
//	pool, _ := pgxpool.New(ctx, dbURL)
//	sipRouteRepo := repository.NewPostgresSIPRouteRepo(pool)
func NewPostgresSIPRouteRepo(pool *pgxpool.Pool) SIPRouteRepo {
	return &postgresSIPRouteRepo{pool: pool}
}

// Create inserts a new SIP route record.
// route.ID (ULID), route.TenantID, route.AgentID, and route.PhoneNumber must be set by the caller.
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

// GetByID retrieves a SIP route by ID within a tenant's scope.
// Returns nil (no error) if the route does not exist.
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

// GetByPhoneNumber retrieves an active SIP route by phone number (globally scoped, no tenant check).
// Returns nil (no error) if no active route is found for the number.
// Warning: globally scoped for inbound call routing; verify tenant context separately.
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

// List retrieves all SIP routes for a tenant, sorted by created_at descending.
// Returns empty slice if no routes exist.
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

// Update modifies an existing SIP route by ID and TenantID.
// Updates credential_id, agent_id, phone_number, description, active, and max_concurrent.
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

// Delete removes a SIP route from a tenant's scope by ID and TenantID.
func (r *postgresSIPRouteRepo) Delete(ctx context.Context, tenantID, id string) error {
	_, err := r.pool.Exec(ctx, deleteSIPRouteSQL, id, tenantID)
	if err != nil {
		return fmt.Errorf("deleting sip route: %w", err)
	}
	return nil
}
