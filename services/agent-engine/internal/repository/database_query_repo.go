package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const createDatabaseQuerySQL = `
	INSERT INTO database_queries (id, tenant_id, credential_id, name, description,
		sql_template, parameters, created_by)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

const getDatabaseQuerySQL = `
	SELECT id, tenant_id, credential_id, name, description, sql_template,
		parameters, created_by, created_at, updated_at
	FROM database_queries
	WHERE id = $1 AND tenant_id = $2`

const listDatabaseQueriesSQL = `
	SELECT id, tenant_id, credential_id, name, description, sql_template,
		parameters, created_by, created_at, updated_at
	FROM database_queries
	WHERE tenant_id = $1 AND credential_id = $2
	ORDER BY created_at DESC`

const updateDatabaseQuerySQL = `
	UPDATE database_queries
	SET name = $1, description = $2, sql_template = $3, parameters = $4
	WHERE id = $5 AND tenant_id = $6`

const deleteDatabaseQuerySQL = `
	DELETE FROM database_queries WHERE id = $1 AND tenant_id = $2`

// DatabaseQueryRepo implements DatabaseQueryRepoInterface using PostgreSQL (pgxpool).
// It persists saved SQL query templates that agents can execute against databases
// via DatabaseQuery tool nodes. Queries support parameterization.
// Table: database_queries (id ULID PRIMARY KEY, tenant_id for isolation).
type DatabaseQueryRepo struct {
	pool *pgxpool.Pool
}

// NewDatabaseQueryRepo creates a new PostgreSQL-backed database query repository.
// Example usage in cmd/server/main.go:
//
//	pool, _ := pgxpool.New(ctx, dbURL)
//	dbQueryRepo := repository.NewDatabaseQueryRepo(pool)
func NewDatabaseQueryRepo(pool *pgxpool.Pool) *DatabaseQueryRepo {
	return &DatabaseQueryRepo{pool: pool}
}

// Create inserts a new saved database query template.
// q.ID (ULID), q.TenantID, q.CredentialID, and q.SQLTemplate must be set by the caller.
// Parameters field stores parameterized placeholders (e.g., :param1, :param2).
func (r *DatabaseQueryRepo) Create(ctx context.Context, q *domain.DatabaseQuery) error {
	_, err := r.pool.Exec(ctx, createDatabaseQuerySQL,
		q.ID, q.TenantID, q.CredentialID, q.Name, q.Description,
		q.SQLTemplate, q.Parameters, q.CreatedBy,
	)
	if err != nil {
		return fmt.Errorf("inserting database query: %w", err)
	}
	return nil
}

// GetByID retrieves a saved query by ID within a tenant's scope.
// Returns nil (no error) if the query does not exist.
func (r *DatabaseQueryRepo) GetByID(ctx context.Context, tenantID, id string) (*domain.DatabaseQuery, error) {
	var q domain.DatabaseQuery
	err := r.pool.QueryRow(ctx, getDatabaseQuerySQL, id, tenantID).Scan(
		&q.ID, &q.TenantID, &q.CredentialID, &q.Name, &q.Description,
		&q.SQLTemplate, &q.Parameters, &q.CreatedBy, &q.CreatedAt, &q.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying database query: %w", err)
	}
	return &q, nil
}

// List retrieves all saved queries for a tenant and credential, sorted by created_at descending.
// Returns empty slice (not nil) if no queries exist.
func (r *DatabaseQueryRepo) List(ctx context.Context, tenantID, credentialID string) ([]domain.DatabaseQuery, error) {
	rows, err := r.pool.Query(ctx, listDatabaseQueriesSQL, tenantID, credentialID)
	if err != nil {
		return nil, fmt.Errorf("listing database queries: %w", err)
	}
	defer rows.Close()

	var queries []domain.DatabaseQuery
	for rows.Next() {
		var q domain.DatabaseQuery
		if err := rows.Scan(
			&q.ID, &q.TenantID, &q.CredentialID, &q.Name, &q.Description,
			&q.SQLTemplate, &q.Parameters, &q.CreatedBy, &q.CreatedAt, &q.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning database query: %w", err)
		}
		queries = append(queries, q)
	}
	if queries == nil {
		queries = []domain.DatabaseQuery{}
	}
	return queries, nil
}

// Update modifies an existing database query by ID and TenantID.
// Updates name, description, sql_template, and parameters.
func (r *DatabaseQueryRepo) Update(ctx context.Context, q *domain.DatabaseQuery) error {
	_, err := r.pool.Exec(ctx, updateDatabaseQuerySQL,
		q.Name, q.Description, q.SQLTemplate, q.Parameters,
		q.ID, q.TenantID,
	)
	if err != nil {
		return fmt.Errorf("updating database query: %w", err)
	}
	return nil
}

// Delete removes a database query from a tenant's scope by ID and TenantID.
func (r *DatabaseQueryRepo) Delete(ctx context.Context, tenantID, id string) error {
	_, err := r.pool.Exec(ctx, deleteDatabaseQuerySQL, id, tenantID)
	if err != nil {
		return fmt.Errorf("deleting database query: %w", err)
	}
	return nil
}
