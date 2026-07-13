package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const createCredentialSQL = `
	INSERT INTO agent_credentials (credential_id, tenant_id, name, credential_type,
	    provider, encrypted_data, connection_config, status, scope, created_by)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

const getCredentialSQL = `
	SELECT credential_id, tenant_id, name, credential_type, provider,
	       encrypted_data, connection_config, status, scope, last_verified_at,
	       created_by, created_at, updated_at
	FROM agent_credentials
	WHERE credential_id = $1 AND tenant_id = $2`

const listCredentialsByTenantSQL = `
	SELECT credential_id, tenant_id, name, credential_type, provider,
	       encrypted_data, connection_config, status, scope, last_verified_at,
	       created_by, created_at, updated_at
	FROM agent_credentials
	WHERE tenant_id = $1
	ORDER BY created_at DESC`

const listPlatformCredentialsSQL = `
	SELECT credential_id, tenant_id, name, credential_type, provider,
	       encrypted_data, connection_config, status, scope, last_verified_at,
	       created_by, created_at, updated_at
	FROM agent_credentials
	WHERE scope = 'platform'
	ORDER BY created_at DESC`

const updateCredentialSQL = `
	UPDATE agent_credentials
	SET name = $1, credential_type = $2, provider = $3, encrypted_data = $4,
	    connection_config = $5, status = $6, last_verified_at = $7
	WHERE credential_id = $8 AND tenant_id = $9`

const deleteCredentialSQL = `
	DELETE FROM agent_credentials WHERE credential_id = $1 AND tenant_id = $2`

// PostgresCredentialRepo implements CredentialRepo using PostgreSQL (pgxpool).
// It persists third-party credentials (API keys, database connection strings, etc.)
// that agents use to access external services. Credentials are encrypted at rest
// and tenant-scoped.
// Table: agent_credentials (credential_id ULID PRIMARY KEY, tenant_id for isolation).
type PostgresCredentialRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresCredentialRepo creates a new PostgreSQL-backed credential repository.
// Example usage in cmd/server/main.go:
//
//	pool, _ := pgxpool.New(ctx, dbURL)
//	credentialRepo := repository.NewPostgresCredentialRepo(pool)
func NewPostgresCredentialRepo(pool *pgxpool.Pool) *PostgresCredentialRepo {
	return &PostgresCredentialRepo{pool: pool}
}

// Create inserts a new credential record for a tenant.
// Serializes ConnectionConfig as JSONB.
// cred.CredentialID (ULID), cred.TenantID, and cred.EncryptedData must be set by the caller.
func (r *PostgresCredentialRepo) Create(ctx context.Context, cred *domain.AgentCredential) error {
	connConfigJSON, err := json.Marshal(cred.ConnectionConfig)
	if err != nil {
		return fmt.Errorf("marshaling connection_config: %w", err)
	}

	scope := cred.Scope
	if scope == "" {
		scope = "tenant"
	}
	_, err = r.pool.Exec(ctx, createCredentialSQL,
		cred.CredentialID, cred.TenantID, cred.Name, cred.CredentialType,
		cred.Provider, cred.EncryptedData, connConfigJSON, cred.Status, scope, cred.CreatedBy,
	)
	if err != nil {
		return fmt.Errorf("inserting credential: %w", err)
	}
	return nil
}

// GetByID retrieves a credential by ID within a tenant's scope.
// Returns nil (no error) if the credential does not exist.
// Deserializes ConnectionConfig from JSONB.
func (r *PostgresCredentialRepo) GetByID(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, error) {
	var c domain.AgentCredential
	var connConfigJSON []byte

	err := r.pool.QueryRow(ctx, getCredentialSQL, credentialID, tenantID).Scan(
		&c.CredentialID, &c.TenantID, &c.Name, &c.CredentialType, &c.Provider,
		&c.EncryptedData, &connConfigJSON, &c.Status, &c.Scope, &c.LastVerifiedAt,
		&c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying credential: %w", err)
	}

	if err := json.Unmarshal(connConfigJSON, &c.ConnectionConfig); err != nil {
		return nil, fmt.Errorf("unmarshaling connection_config: %w", err)
	}

	return &c, nil
}

// ListByTenant retrieves all credentials for a tenant, sorted by created_at descending.
// Returns empty slice if no credentials exist.
func (r *PostgresCredentialRepo) ListByTenant(ctx context.Context, tenantID string) ([]domain.AgentCredential, error) {
	rows, err := r.pool.Query(ctx, listCredentialsByTenantSQL, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listing credentials: %w", err)
	}
	defer rows.Close()

	var credentials []domain.AgentCredential
	for rows.Next() {
		var c domain.AgentCredential
		var connConfigJSON []byte

		if err := rows.Scan(
			&c.CredentialID, &c.TenantID, &c.Name, &c.CredentialType, &c.Provider,
			&c.EncryptedData, &connConfigJSON, &c.Status, &c.Scope, &c.LastVerifiedAt,
			&c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning credential: %w", err)
		}

		if err := json.Unmarshal(connConfigJSON, &c.ConnectionConfig); err != nil {
			return nil, fmt.Errorf("unmarshaling connection_config: %w", err)
		}

		credentials = append(credentials, c)
	}

	return credentials, nil
}

// Update modifies an existing credential record by CredentialID and TenantID.
// Updates name, credential_type, provider, encrypted_data, connection_config,
// status, and last_verified_at.
func (r *PostgresCredentialRepo) Update(ctx context.Context, cred *domain.AgentCredential) error {
	connConfigJSON, err := json.Marshal(cred.ConnectionConfig)
	if err != nil {
		return fmt.Errorf("marshaling connection_config: %w", err)
	}

	_, err = r.pool.Exec(ctx, updateCredentialSQL,
		cred.Name, cred.CredentialType, cred.Provider, cred.EncryptedData,
		connConfigJSON, cred.Status, cred.LastVerifiedAt,
		cred.CredentialID, cred.TenantID,
	)
	if err != nil {
		return fmt.Errorf("updating credential: %w", err)
	}
	return nil
}

// ListPlatform retrieves all platform-scoped credentials.
func (r *PostgresCredentialRepo) ListPlatform(ctx context.Context) ([]domain.AgentCredential, error) {
	rows, err := r.pool.Query(ctx, listPlatformCredentialsSQL)
	if err != nil {
		return nil, fmt.Errorf("listing platform credentials: %w", err)
	}
	defer rows.Close()

	var credentials []domain.AgentCredential
	for rows.Next() {
		var c domain.AgentCredential
		var connConfigJSON []byte

		if err := rows.Scan(
			&c.CredentialID, &c.TenantID, &c.Name, &c.CredentialType, &c.Provider,
			&c.EncryptedData, &connConfigJSON, &c.Status, &c.Scope, &c.LastVerifiedAt,
			&c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning platform credential: %w", err)
		}

		if err := json.Unmarshal(connConfigJSON, &c.ConnectionConfig); err != nil {
			return nil, fmt.Errorf("unmarshaling connection_config: %w", err)
		}

		credentials = append(credentials, c)
	}

	return credentials, nil
}

// Delete removes a credential from a tenant's scope by CredentialID and TenantID.
func (r *PostgresCredentialRepo) Delete(ctx context.Context, tenantID, credentialID string) error {
	_, err := r.pool.Exec(ctx, deleteCredentialSQL, credentialID, tenantID)
	if err != nil {
		return fmt.Errorf("deleting credential: %w", err)
	}
	return nil
}
