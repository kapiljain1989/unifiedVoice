package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/unifiedvoice/pkg/kafka"
	"go.uber.org/zap"
)

const (
	ActionLogin           = "login"
	ActionLoginFailed     = "login_failed"
	ActionLogout          = "logout"
	ActionRegister        = "register"
	ActionPasswordChange  = "password_change"
	ActionAPIKeyCreate    = "api_key_create"
	ActionAPIKeyRevoke    = "api_key_revoke"
	ActionUserCreate      = "user_create"
	ActionUserUpdate      = "user_update"
	ActionUserDelete      = "user_delete"
	ActionRecordingAccess = "recording_access"
	ActionFileUpload      = "file_upload"
	ActionDataExport      = "data_export"
	ActionDataDelete      = "data_delete"
	ActionTenantUpdate    = "tenant_update"
	ActionRoleChange      = "role_change"
	ActionMFASetup        = "mfa_setup"
	ActionMFAEnabled      = "mfa_enabled"
	ActionMFADisabled     = "mfa_disabled"
)

type Event struct {
	UserID    string         `json:"user_id"`
	TenantID  string         `json:"tenant_id"`
	Action    string         `json:"action"`
	Resource  string         `json:"resource"`
	IPAddress string         `json:"ip_address"`
	UserAgent string         `json:"user_agent"`
	Details   map[string]any `json:"details,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
}

type Logger struct {
	pool     *pgxpool.Pool
	producer *kafka.Producer
	logger   *zap.Logger
}

func NewLogger(pool *pgxpool.Pool, producer *kafka.Producer, logger *zap.Logger) *Logger {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Logger{
		pool:     pool,
		producer: producer,
		logger:   logger.Named("audit"),
	}
}

func (l *Logger) Log(ctx context.Context, event Event) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	if l.pool != nil {
		l.writeDB(ctx, event)
	}

	if l.producer != nil {
		l.publishKafka(ctx, event)
	}
}

func (l *Logger) writeDB(ctx context.Context, event Event) {
	dbCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	detailsJSON, _ := json.Marshal(event.Details)

	_, err := l.pool.Exec(dbCtx, `
		INSERT INTO auth_audit_log (user_id, tenant_id, action, resource, ip_address, user_agent, details)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		event.UserID, event.TenantID, event.Action, event.Resource,
		event.IPAddress, event.UserAgent, detailsJSON)
	if err != nil {
		l.logger.Error("failed to write audit log",
			zap.String("action", event.Action),
			zap.String("user_id", event.UserID),
			zap.Error(err))
	}
}

func (l *Logger) publishKafka(ctx context.Context, event Event) {
	data, err := json.Marshal(event)
	if err != nil {
		l.logger.Error("failed to marshal audit event", zap.Error(err))
		return
	}

	key := fmt.Sprintf("%s:%s", event.TenantID, event.Action)
	if err := l.producer.Publish(ctx, key, data); err != nil {
		l.logger.Error("failed to publish audit event",
			zap.String("action", event.Action),
			zap.Error(err))
	}
}

func (l *Logger) Close() {
	if l.producer != nil {
		l.producer.Close()
	}
}
