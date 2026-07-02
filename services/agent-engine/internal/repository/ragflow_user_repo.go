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

func newRAGFlowID() string {
	return strings.ReplaceAll(uuid.New().String(), "-", "")
}

type RAGFlowUserRepo interface {
	ProvisionUser(ctx context.Context, email, nickname string) (userID, apiToken string, err error)
	UserExistsByEmail(ctx context.Context, email string) (bool, error)
}

type mysqlRAGFlowUserRepo struct {
	db *sql.DB
}

func NewMySQLRAGFlowUserRepo(db *sql.DB) RAGFlowUserRepo {
	return &mysqlRAGFlowUserRepo{db: db}
}

const (
	builtinEmbdID    = "BAAI/bge-small-en-v1.5@default@Builtin"
	builtinModelName = "BAAI/bge-small-en-v1.5"
)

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

func (r *mysqlRAGFlowUserRepo) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM user WHERE email = ?", email).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("checking ragflow user: %w", err)
	}
	return count > 0, nil
}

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
