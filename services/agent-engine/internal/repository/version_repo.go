package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const createVersionSQL = `
	INSERT INTO agent_versions (version_id, agent_id, tenant_id, version, graph_data,
	                            node_count, edge_count, is_valid, validation_errors,
	                            change_summary, created_by)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

const getVersionSQL = `
	SELECT version_id, agent_id, tenant_id, version, graph_data,
	       node_count, edge_count, is_valid, validation_errors, change_summary,
	       created_by, created_at
	FROM agent_versions
	WHERE agent_id = $1 AND version = $2`

const listVersionsSQL = `
	SELECT version_id, agent_id, tenant_id, version, graph_data,
	       node_count, edge_count, is_valid, validation_errors, change_summary,
	       created_by, created_at
	FROM agent_versions
	WHERE agent_id = $1
	ORDER BY version DESC`

const countVersionsSQL = `
	SELECT COUNT(*) FROM agent_versions WHERE agent_id = $1`

const latestVersionSQL = `
	SELECT version_id, agent_id, tenant_id, version, graph_data,
	       node_count, edge_count, is_valid, validation_errors, change_summary,
	       created_by, created_at
	FROM agent_versions
	WHERE agent_id = $1
	ORDER BY version DESC
	LIMIT 1`

// PostgresVersionRepo implements VersionRepo using PostgreSQL (pgxpool).
// It persists immutable snapshots of agent graph configurations for versioning,
// deployment, and rollback.
// Table: agent_versions (version_id ULID PRIMARY KEY, agent_id + version composite key).
type PostgresVersionRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresVersionRepo creates a new PostgreSQL-backed agent version repository.
// Example usage in cmd/server/main.go:
//
//	pool, _ := pgxpool.New(ctx, dbURL)
//	versionRepo := repository.NewPostgresVersionRepo(pool)
func NewPostgresVersionRepo(pool *pgxpool.Pool) *PostgresVersionRepo {
	return &PostgresVersionRepo{pool: pool}
}

// Create inserts a new agent version record as an immutable snapshot.
// Serializes GraphData and ValidationErrors as JSONB.
// version.VersionID (ULID), version.AgentID, version.TenantID, and version.Version
// must be set by the caller.
func (r *PostgresVersionRepo) Create(ctx context.Context, version *domain.AgentVersion) error {
	graphJSON, err := json.Marshal(version.GraphData)
	if err != nil {
		return fmt.Errorf("marshaling graph_data: %w", err)
	}

	errorsJSON, err := json.Marshal(version.ValidationErrors)
	if err != nil {
		return fmt.Errorf("marshaling validation_errors: %w", err)
	}

	_, err = r.pool.Exec(ctx, createVersionSQL,
		version.VersionID, version.AgentID, version.TenantID, version.Version,
		graphJSON, version.NodeCount, version.EdgeCount, version.IsValid,
		errorsJSON, version.ChangeSummary, version.CreatedBy,
	)
	if err != nil {
		return fmt.Errorf("inserting version: %w", err)
	}
	return nil
}

// GetByAgentAndVersion retrieves a specific version of an agent by agent ID and version number.
// Returns nil (no error) if the version does not exist.
func (r *PostgresVersionRepo) GetByAgentAndVersion(ctx context.Context, agentID string, version int) (*domain.AgentVersion, error) {
	return r.scanVersion(r.pool.QueryRow(ctx, getVersionSQL, agentID, version))
}

// ListByAgent retrieves all versions of an agent, sorted by version descending (newest first).
// Returns empty slice if no versions exist.
func (r *PostgresVersionRepo) ListByAgent(ctx context.Context, agentID string) ([]domain.AgentVersion, error) {
	rows, err := r.pool.Query(ctx, listVersionsSQL, agentID)
	if err != nil {
		return nil, fmt.Errorf("listing versions: %w", err)
	}
	defer rows.Close()

	var versions []domain.AgentVersion
	for rows.Next() {
		v, err := r.scanVersionRow(rows)
		if err != nil {
			return nil, err
		}
		versions = append(versions, *v)
	}

	return versions, nil
}

// CountByAgent returns the total number of versions for an agent.
func (r *PostgresVersionRepo) CountByAgent(ctx context.Context, agentID string) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, countVersionsSQL, agentID).Scan(&count); err != nil {
		return 0, fmt.Errorf("counting versions: %w", err)
	}
	return count, nil
}

// GetLatestVersion retrieves the most recent version of an agent (highest version number).
// Returns nil (no error) if no versions exist.
func (r *PostgresVersionRepo) GetLatestVersion(ctx context.Context, agentID string) (*domain.AgentVersion, error) {
	return r.scanVersion(r.pool.QueryRow(ctx, latestVersionSQL, agentID))
}

// scanVersion unmarshals a single version row from a pgx.Row.
// Helper method shared by single-row queries.
func (r *PostgresVersionRepo) scanVersion(row pgx.Row) (*domain.AgentVersion, error) {
	var v domain.AgentVersion
	var graphJSON, errorsJSON []byte

	err := row.Scan(
		&v.VersionID, &v.AgentID, &v.TenantID, &v.Version, &graphJSON,
		&v.NodeCount, &v.EdgeCount, &v.IsValid, &errorsJSON, &v.ChangeSummary,
		&v.CreatedBy, &v.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying version: %w", err)
	}

	if err := json.Unmarshal(graphJSON, &v.GraphData); err != nil {
		return nil, fmt.Errorf("unmarshaling graph_data: %w", err)
	}
	if err := json.Unmarshal(errorsJSON, &v.ValidationErrors); err != nil {
		return nil, fmt.Errorf("unmarshaling validation_errors: %w", err)
	}

	return &v, nil
}

// scanVersionRow unmarshals a single version row from pgx.Rows.
// Helper method shared by multi-row queries.
func (r *PostgresVersionRepo) scanVersionRow(rows pgx.Rows) (*domain.AgentVersion, error) {
	var v domain.AgentVersion
	var graphJSON, errorsJSON []byte

	if err := rows.Scan(
		&v.VersionID, &v.AgentID, &v.TenantID, &v.Version, &graphJSON,
		&v.NodeCount, &v.EdgeCount, &v.IsValid, &errorsJSON, &v.ChangeSummary,
		&v.CreatedBy, &v.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("scanning version: %w", err)
	}

	if err := json.Unmarshal(graphJSON, &v.GraphData); err != nil {
		return nil, fmt.Errorf("unmarshaling graph_data: %w", err)
	}
	if err := json.Unmarshal(errorsJSON, &v.ValidationErrors); err != nil {
		return nil, fmt.Errorf("unmarshaling validation_errors: %w", err)
	}

	return &v, nil
}
