package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const createAgentSQL = `
	INSERT INTO agents (agent_id, tenant_id, created_by, name, description, status, tags, settings)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

const getAgentSQL = `
	SELECT agent_id, tenant_id, created_by, name, description, status,
	       deployed_version, endpoint_slug, tags, settings, created_at, updated_at
	FROM agents
	WHERE agent_id = $1 AND tenant_id = $2`

const updateAgentSQL = `
	UPDATE agents
	SET name = $1, description = $2, status = $3, deployed_version = $4,
	    endpoint_slug = $5, tags = $6, settings = $7
	WHERE agent_id = $8 AND tenant_id = $9`

const getAgentGlobalSQL = `
	SELECT agent_id, tenant_id, created_by, name, description, status,
	       deployed_version, endpoint_slug, tags, settings, created_at, updated_at
	FROM agents
	WHERE agent_id = $1`

const deleteAgentSQL = `DELETE FROM agents WHERE agent_id = $1 AND tenant_id = $2`

// PostgresAgentRepo implements AgentRepo using PostgreSQL (pgxpool).
// It persists agent configurations, metadata, settings, and deployment state.
// Table: agents (agent_id ULID PRIMARY KEY, tenant_id for isolation).
type PostgresAgentRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresAgentRepo creates a new PostgreSQL-backed agent repository.
// Example usage in cmd/server/main.go:
//
//	pool, _ := pgxpool.New(ctx, dbURL)
//	agentRepo := repository.NewPostgresAgentRepo(pool)
func NewPostgresAgentRepo(pool *pgxpool.Pool) *PostgresAgentRepo {
	return &PostgresAgentRepo{pool: pool}
}

// Create inserts a new agent record. Serializes Settings as JSONB.
// agent.AgentID (ULID) and agent.TenantID must be set by the caller.
// Error: wraps insert errors with context.
func (r *PostgresAgentRepo) Create(ctx context.Context, agent *domain.Agent) error {
	settingsJSON, err := json.Marshal(agent.Settings)
	if err != nil {
		return fmt.Errorf("marshaling settings: %w", err)
	}

	_, err = r.pool.Exec(ctx, createAgentSQL,
		agent.AgentID, agent.TenantID, agent.CreatedBy,
		agent.Name, agent.Description, agent.Status,
		agent.Tags, settingsJSON,
	)
	if err != nil {
		return fmt.Errorf("inserting agent: %w", err)
	}
	return nil
}

// GetByID retrieves an agent by ID within a tenant's scope.
// Returns nil (no error) if the agent does not exist.
// Deserializes Settings from JSONB.
func (r *PostgresAgentRepo) GetByID(ctx context.Context, tenantID, agentID string) (*domain.Agent, error) {
	var a domain.Agent
	var settingsJSON []byte

	err := r.pool.QueryRow(ctx, getAgentSQL, agentID, tenantID).Scan(
		&a.AgentID, &a.TenantID, &a.CreatedBy, &a.Name, &a.Description, &a.Status,
		&a.DeployedVersion, &a.EndpointSlug, &a.Tags, &settingsJSON, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying agent: %w", err)
	}

	if err := json.Unmarshal(settingsJSON, &a.Settings); err != nil {
		return nil, fmt.Errorf("unmarshaling settings: %w", err)
	}

	return &a, nil
}

// GetByIDGlobal retrieves an agent by ID without tenant isolation.
// Warning: bypasses tenant scoping—use only in system-level operations.
// Returns nil (no error) if the agent does not exist.
func (r *PostgresAgentRepo) GetByIDGlobal(ctx context.Context, agentID string) (*domain.Agent, error) {
	var a domain.Agent
	var settingsJSON []byte

	err := r.pool.QueryRow(ctx, getAgentGlobalSQL, agentID).Scan(
		&a.AgentID, &a.TenantID, &a.CreatedBy, &a.Name, &a.Description, &a.Status,
		&a.DeployedVersion, &a.EndpointSlug, &a.Tags, &settingsJSON, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying agent: %w", err)
	}

	if err := json.Unmarshal(settingsJSON, &a.Settings); err != nil {
		return nil, fmt.Errorf("unmarshaling settings: %w", err)
	}

	return &a, nil
}

// Update modifies an existing agent record by AgentID and TenantID.
// Updates name, description, status, deployed_version, endpoint_slug, tags, and settings.
// Does not modify created_at or created_by.
func (r *PostgresAgentRepo) Update(ctx context.Context, agent *domain.Agent) error {
	settingsJSON, err := json.Marshal(agent.Settings)
	if err != nil {
		return fmt.Errorf("marshaling settings: %w", err)
	}

	_, err = r.pool.Exec(ctx, updateAgentSQL,
		agent.Name, agent.Description, agent.Status, agent.DeployedVersion,
		agent.EndpointSlug, agent.Tags, settingsJSON,
		agent.AgentID, agent.TenantID,
	)
	if err != nil {
		return fmt.Errorf("updating agent: %w", err)
	}
	return nil
}

// Delete removes an agent from a tenant's scope by AgentID and TenantID.
func (r *PostgresAgentRepo) Delete(ctx context.Context, tenantID, agentID string) error {
	_, err := r.pool.Exec(ctx, deleteAgentSQL, agentID, tenantID)
	if err != nil {
		return fmt.Errorf("deleting agent: %w", err)
	}
	return nil
}

// ListByTenant retrieves paginated agents for a tenant with optional filtering and sorting.
// Supports filtering by status and search term (name/description ILIKE).
// Returns (agents slice, total count, error).
// If PageSize <= 0, defaults to 20; if Page <= 0, defaults to 1.
func (r *PostgresAgentRepo) ListByTenant(ctx context.Context, tenantID string, filter AgentFilter) ([]domain.Agent, int, error) {
	countQuery := "SELECT COUNT(*) FROM agents WHERE tenant_id = $1"
	args := []interface{}{tenantID}
	argIdx := 2

	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.Search != nil {
		countQuery += fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", argIdx, argIdx)
		args = append(args, "%"+*filter.Search+"%")
		argIdx++
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting agents: %w", err)
	}

	sortBy := "created_at"
	allowed := map[string]bool{"created_at": true, "updated_at": true, "name": true, "status": true}
	if filter.SortBy != "" && allowed[filter.SortBy] {
		sortBy = filter.SortBy
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	query := `
		SELECT agent_id, tenant_id, created_by, name, description, status,
		       deployed_version, endpoint_slug, tags, settings, created_at, updated_at
		FROM agents
		WHERE tenant_id = $1`

	filterArgs := []interface{}{tenantID}
	filterIdx := 2

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", filterIdx)
		filterArgs = append(filterArgs, *filter.Status)
		filterIdx++
	}
	if filter.Search != nil {
		query += fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", filterIdx, filterIdx)
		filterArgs = append(filterArgs, "%"+*filter.Search+"%")
		filterIdx++
	}

	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * pageSize

	query += fmt.Sprintf(" ORDER BY %s %s LIMIT $%d OFFSET $%d", sortBy, sortOrder, filterIdx, filterIdx+1)
	filterArgs = append(filterArgs, pageSize, offset)

	rows, err := r.pool.Query(ctx, query, filterArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing agents: %w", err)
	}
	defer rows.Close()

	var agents []domain.Agent
	for rows.Next() {
		var a domain.Agent
		var settingsJSON []byte

		if err := rows.Scan(
			&a.AgentID, &a.TenantID, &a.CreatedBy, &a.Name, &a.Description, &a.Status,
			&a.DeployedVersion, &a.EndpointSlug, &a.Tags, &settingsJSON, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning agent: %w", err)
		}

		if err := json.Unmarshal(settingsJSON, &a.Settings); err != nil {
			return nil, 0, fmt.Errorf("unmarshaling settings: %w", err)
		}

		agents = append(agents, a)
	}

	return agents, total, nil
}
