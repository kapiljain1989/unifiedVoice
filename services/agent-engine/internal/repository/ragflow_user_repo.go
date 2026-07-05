package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// newRAGFlowID generates a RAGFlow-compatible UUID without hyphens.
// RAGFlow uses this ID format for internal user and tenant identifiers.
func newRAGFlowID() string {
	return strings.ReplaceAll(uuid.New().String(), "-", "")
}

// RAGFlowUserRepo defines the contract for provisioning users in the RAGFlow knowledge base system.
// RAGFlow is used for document embedding and retrieval augmented generation.
// Note: This repo uses MySQL directly (sql.DB) to interface with RAGFlow's database.
type RAGFlowUserRepo interface {
	// ProvisionUser creates a new RAGFlow user and tenant with an API token.
	// Returns the generated userID (also serves as tenantID), API token for authentication, and error.
	// Internally creates: user, tenant, user_tenant mapping, API token, and builtin embedding model.
	ProvisionUser(ctx context.Context, email, nickname string) (userID, apiToken string, err error)
	// UserExistsByEmail checks if a RAGFlow user already exists with the given email.
	// Returns true if exists, false otherwise.
	UserExistsByEmail(ctx context.Context, email string) (bool, error)
}

// mysqlRAGFlowUserRepo implements RAGFlowUserRepo using MySQL (sql.DB).
// Connects directly to RAGFlow's database to provision users, tenants, and embeddings.
// Note: This is a RAGFlow-specific integration, separate from UnifiedVoice's PostgreSQL repositories.
type mysqlRAGFlowUserRepo struct {
	db *sql.DB
}

// NewMySQLRAGFlowUserRepo creates a new MySQL-backed RAGFlow user repository.
// Example usage in cmd/server/main.go:
//
//	mySQLDB, _ := sql.Open("mysql", "user:password@tcp(localhost:3306)/ragflow")
//	ragflowUserRepo := repository.NewMySQLRAGFlowUserRepo(mySQLDB)
func NewMySQLRAGFlowUserRepo(db *sql.DB) RAGFlowUserRepo {
	return &mysqlRAGFlowUserRepo{db: db}
}

const (
	// builtinEmbdID is the RAGFlow embedding model ID for BAAI/bge-small-en-v1.5
	builtinEmbdID = "BAAI/bge-small-en-v1.5@default@Builtin"
	// builtinModelName is the model name registered in RAGFlow
	builtinModelName = "BAAI/bge-small-en-v1.5"
)

// provisionBuiltinEmbedding sets up the default embedding model (BAAI/bge-small-en-v1.5)
// for a newly provisioned RAGFlow tenant.
// Creates tenant_model_provider, tenant_model_instance, and tenant_model records.
// Called within ProvisionUser's transaction.
func provisionBuiltinEmbedding(ctx context.Context, tx *sql.Tx, tenantID string, nowMs int64, now time.Time) error {
	providerID := newRAGFlowID()
	instanceID := newRAGFlowID()
	modelID := newRAGFlowID()

	_, err := tx.ExecContext(ctx,
		`UPDATE tenant SET embd_id = ? WHERE id = ?`,
		builtinEmbdID, tenantID,
	)
	if err != nil {
		return fmt.Errorf("set embd_id: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO tenant_model_provider (id, create_time, create_date, update_time, update_date, provider_name, tenant_id)
		VALUES (?, ?, ?, ?, ?, 'Builtin', ?)`,
		providerID, nowMs, now, nowMs, now, tenantID,
	)
	if err != nil {
		return fmt.Errorf("insert tenant_model_provider: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO tenant_model_instance (id, create_time, create_date, update_time, update_date, instance_name, provider_id, api_key, status, extra)
		VALUES (?, ?, ?, ?, ?, 'default', ?, '', 'active', '{}')`,
		instanceID, nowMs, now, nowMs, now, providerID,
	)
	if err != nil {
		return fmt.Errorf("insert tenant_model_instance: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO tenant_model (id, create_time, create_date, update_time, update_date, model_name, provider_id, instance_id, model_type, status, extra)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'embedding', 'active', '{"max_tokens": 512}')`,
		modelID, nowMs, now, nowMs, now, builtinModelName, providerID, instanceID,
	)
	if err != nil {
		return fmt.Errorf("insert tenant_model: %w", err)
	}

	return nil
}

// UserExistsByEmail checks if a RAGFlow user with the given email address exists.
// Returns true if a user is found, false otherwise.
func (r *mysqlRAGFlowUserRepo) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM user WHERE email = ?", email).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("checking ragflow user: %w", err)
	}
	return count > 0, nil
}

// ProvisionUser creates a new RAGFlow user and associated infrastructure (tenant, API token, embeddings).
// Generates a unique userID (RAGFlow format: UUID without hyphens) and API token.
// Sets up: user record, tenant (named after nickname), user_tenant mapping, API token, and builtin embedding model.
// Uses a transaction to ensure all-or-nothing semantics.
// Returns (userID, apiToken, error). Both are used for subsequent RAGFlow API calls.
func (r *mysqlRAGFlowUserRepo) ProvisionUser(ctx context.Context, email, nickname string) (string, string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	userID := newRAGFlowID()
	now := time.Now()
	nowMs := now.UnixMilli()

	accessTokenBytes := make([]byte, 16)
	if _, err := rand.Read(accessTokenBytes); err != nil {
		return "", "", fmt.Errorf("generating access token: %w", err)
	}
	accessToken := hex.EncodeToString(accessTokenBytes)

	_, err = tx.ExecContext(ctx,
		`INSERT INTO user (id, create_time, create_date, update_time, update_date, access_token, nickname, password, email, language, is_authenticated, is_active, is_anonymous, login_channel, status, is_superuser)
		VALUES (?, ?, ?, ?, ?, ?, ?, '', ?, 'English', '1', '1', '0', 'password', '1', 0)`,
		userID, nowMs, now, nowMs, now, accessToken, nickname, email,
	)
	if err != nil {
		return "", "", fmt.Errorf("insert ragflow user: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO tenant (id, create_time, create_date, update_time, update_date, name, llm_id, embd_id, asr_id, img2txt_id, rerank_id, parser_ids, credit, status)
		VALUES (?, ?, ?, ?, ?, ?, '', '', '', '', '', '', 1000000, '1')`,
		userID, nowMs, now, nowMs, now, nickname,
	)
	if err != nil {
		return "", "", fmt.Errorf("insert ragflow tenant: %w", err)
	}

	utID := newRAGFlowID()
	_, err = tx.ExecContext(ctx,
		`INSERT INTO user_tenant (id, create_time, create_date, update_time, update_date, user_id, tenant_id, role, invited_by, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'owner', '', '1')`,
		utID, nowMs, now, nowMs, now, userID, userID,
	)
	if err != nil {
		return "", "", fmt.Errorf("insert ragflow user_tenant: %w", err)
	}

	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", "", fmt.Errorf("generating api token: %w", err)
	}
	apiToken := hex.EncodeToString(tokenBytes)

	_, err = tx.ExecContext(ctx,
		`INSERT INTO api_token (create_time, create_date, update_time, update_date, token, tenant_id, dialog_id, source)
		VALUES (?, ?, ?, ?, ?, ?, '', 'agent')`,
		nowMs, now, nowMs, now, apiToken, userID,
	)
	if err != nil {
		return "", "", fmt.Errorf("insert ragflow api_token: %w", err)
	}

	if err := provisionBuiltinEmbedding(ctx, tx, userID, nowMs, now); err != nil {
		return "", "", fmt.Errorf("provision builtin embedding: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", "", fmt.Errorf("commit tx: %w", err)
	}

	return userID, apiToken, nil
}
