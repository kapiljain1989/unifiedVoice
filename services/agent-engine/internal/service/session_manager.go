package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
)

type SessionManager interface {
	CreateSession(ctx context.Context, agentID string, version int, tenantID, userID string, clientInfo domain.ClientInfo) (*domain.AgentSession, error)
	EndSession(ctx context.Context, sessionID string, reason domain.EndReason) error
	RecoverSession(ctx context.Context, sessionID string) (*domain.SessionState, error)
	SessionCount() int
	PersistTurns(ctx context.Context, sessionID string, turns []domain.SessionTurn) error
	UpdateSessionMetrics(ctx context.Context, session *domain.AgentSession) error
	RunCleanup(ctx context.Context, interval time.Duration)

	GetSessionState(ctx context.Context, sessionID string) (*domain.SessionState, error)
	UpdateSessionState(ctx context.Context, state *domain.SessionState) error
	AppendConversationHistory(ctx context.Context, sessionID string, msg domain.ConversationMessage) error
	GetConversationHistory(ctx context.Context, sessionID string) ([]domain.ConversationMessage, error)
	DeleteSessionState(ctx context.Context, sessionID string) error
}

type SessionMetrics struct {
	TurnCount        int
	TotalDurationMs  int64
	STTDurationMs    int64
	LLMTokensUsed    int
	TTSCharacters    int
	ToolCallsCount   int
	AvgTurnLatencyMs int
}

type sessionManager struct {
	sessionRepo       repository.SessionRepo
	redisCache        RedisCache
	lifecycleProducer LifecycleProducer
	maxConcurrent     int
	activeSessions    map[string]struct{}
	mu                sync.RWMutex
	logger            *zap.Logger
}

func NewSessionManager(
	sessionRepo repository.SessionRepo,
	redisCache RedisCache,
	lifecycleProducer LifecycleProducer,
	maxConcurrent int,
) SessionManager {
	return &sessionManager{
		sessionRepo:       sessionRepo,
		redisCache:        redisCache,
		lifecycleProducer: lifecycleProducer,
		maxConcurrent:     maxConcurrent,
		activeSessions:    make(map[string]struct{}),
		logger:            observability.Logger().Named("session-manager"),
	}
}

func (m *sessionManager) CreateSession(ctx context.Context, agentID string, version int, tenantID, userID string, clientInfo domain.ClientInfo) (*domain.AgentSession, error) {
	m.mu.Lock()
	if len(m.activeSessions) >= m.maxConcurrent {
		m.mu.Unlock()
		return nil, fmt.Errorf("concurrent session limit reached (%d)", m.maxConcurrent)
	}

	sessionID := ulid.Make().String()
	m.activeSessions[sessionID] = struct{}{}
	m.mu.Unlock()

	session := &domain.AgentSession{
		SessionID:    sessionID,
		AgentID:      agentID,
		AgentVersion: version,
		TenantID:     tenantID,
		UserID:       &userID,
		Status:       domain.SessionActive,
		ClientInfo:   clientInfo,
	}

	if err := m.sessionRepo.Create(ctx, session); err != nil {
		m.mu.Lock()
		delete(m.activeSessions, sessionID)
		m.mu.Unlock()
		return nil, fmt.Errorf("creating session in DB: %w", err)
	}

	state := &domain.SessionState{
		SessionID: sessionID,
		AgentID:   agentID,
		Version:   version,
		TenantID:  tenantID,
		UserID:    userID,
		Status:    domain.SessionActive,
		StartedAt: time.Now(),
		Variables: make(domain.SessionVariables),
	}

	if err := m.UpdateSessionState(ctx, state); err != nil {
		m.logger.Warn("failed to set Redis session state", zap.Error(err))
	}

	if m.lifecycleProducer != nil {
		_ = m.lifecycleProducer.PublishSessionStarted(ctx, sessionID, agentID, tenantID)
	}

	m.logger.Info("session created",
		zap.String("session_id", sessionID),
		zap.String("agent_id", agentID),
		zap.Int("version", version),
	)

	return session, nil
}

func (m *sessionManager) EndSession(ctx context.Context, sessionID string, reason domain.EndReason) error {
	m.mu.Lock()
	delete(m.activeSessions, sessionID)
	m.mu.Unlock()

	session, err := m.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("getting session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	now := time.Now()
	session.Status = domain.SessionEnded
	session.EndReason = &reason
	session.EndedAt = &now

	if session.StartedAt.IsZero() {
		session.TotalDurationMs = 0
	} else {
		session.TotalDurationMs = now.Sub(session.StartedAt).Milliseconds()
	}

	if err := m.sessionRepo.Update(ctx, session); err != nil {
		return fmt.Errorf("updating session: %w", err)
	}

	if err := m.DeleteSessionState(ctx, sessionID); err != nil {
		m.logger.Warn("failed to delete Redis session state", zap.Error(err))
	}

	if m.lifecycleProducer != nil {
		_ = m.lifecycleProducer.PublishSessionEnded(ctx, sessionID, session.AgentID, session.TenantID, string(reason))
	}

	m.logger.Info("session ended",
		zap.String("session_id", sessionID),
		zap.String("reason", string(reason)),
	)

	return nil
}

func (m *sessionManager) RecoverSession(ctx context.Context, sessionID string) (*domain.SessionState, error) {
	state, err := m.GetSessionState(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("getting session state: %w", err)
	}
	if state == nil {
		return nil, fmt.Errorf("no session state found for: %s", sessionID)
	}

	m.mu.Lock()
	m.activeSessions[sessionID] = struct{}{}
	m.mu.Unlock()

	return state, nil
}

func (m *sessionManager) SessionCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.activeSessions)
}

func (m *sessionManager) PersistTurns(ctx context.Context, _ string, turns []domain.SessionTurn) error {
	if len(turns) == 0 {
		return nil
	}
	return m.sessionRepo.BulkInsertTurns(ctx, turns)
}

func (m *sessionManager) UpdateSessionMetrics(ctx context.Context, session *domain.AgentSession) error {
	return m.sessionRepo.Update(ctx, session)
}

func (m *sessionManager) RunCleanup(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.cleanupIdleSessions(ctx)
		}
	}
}

func (m *sessionManager) cleanupIdleSessions(ctx context.Context) {
	m.mu.RLock()
	sessionIDs := make([]string, 0, len(m.activeSessions))
	for id := range m.activeSessions {
		sessionIDs = append(sessionIDs, id)
	}
	m.mu.RUnlock()

	for _, sid := range sessionIDs {
		if m.redisCache == nil {
			continue
		}
		state, err := m.GetSessionState(ctx, sid)
		if err != nil || state == nil {
			m.logger.Info("cleaning up orphaned session", zap.String("session_id", sid))
			_ = m.EndSession(ctx, sid, domain.EndReasonIdleTimeout)
			continue
		}

		if state.LastTurnAt != nil && time.Since(*state.LastTurnAt) > 5*time.Minute {
			m.logger.Info("ending idle session", zap.String("session_id", sid))
			_ = m.EndSession(ctx, sid, domain.EndReasonIdleTimeout)
		}
	}
}

const sessionStateTTL = 7200

func (m *sessionManager) GetSessionState(ctx context.Context, sessionID string) (*domain.SessionState, error) {
	if m.redisCache == nil {
		return nil, nil
	}
	key := "session:" + sessionID + ":state"
	data, err := m.redisCache.Get(ctx, key)
	if err != nil || data == "" {
		return nil, err
	}

	var state domain.SessionState
	if err := json.Unmarshal([]byte(data), &state); err != nil {
		return nil, fmt.Errorf("unmarshaling session state: %w", err)
	}

	return &state, nil
}

func (m *sessionManager) UpdateSessionState(ctx context.Context, state *domain.SessionState) error {
	if m.redisCache == nil {
		return nil
	}
	key := "session:" + state.SessionID + ":state"
	return m.redisCache.Set(ctx, key, state, sessionStateTTL)
}

func (m *sessionManager) AppendConversationHistory(ctx context.Context, sessionID string, msg domain.ConversationMessage) error {
	if m.redisCache == nil {
		return nil
	}
	key := "session:" + sessionID + ":history"
	msgJSON, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshaling message: %w", err)
	}
	if err := m.redisCache.RPush(ctx, key, string(msgJSON)); err != nil {
		return fmt.Errorf("appending to history: %w", err)
	}
	return m.redisCache.Expire(ctx, key, sessionStateTTL)
}

func (m *sessionManager) GetConversationHistory(ctx context.Context, sessionID string) ([]domain.ConversationMessage, error) {
	if m.redisCache == nil {
		return nil, nil
	}
	key := "session:" + sessionID + ":history"
	items, err := m.redisCache.LRange(ctx, key, 0, -1)
	if err != nil {
		return nil, fmt.Errorf("getting history: %w", err)
	}

	messages := make([]domain.ConversationMessage, 0, len(items))
	for _, item := range items {
		var msg domain.ConversationMessage
		if err := json.Unmarshal([]byte(item), &msg); err != nil {
			return nil, fmt.Errorf("unmarshaling message: %w", err)
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

func (m *sessionManager) DeleteSessionState(ctx context.Context, sessionID string) error {
	if m.redisCache == nil {
		return nil
	}
	return m.redisCache.Del(ctx,
		"session:"+sessionID+":state",
		"session:"+sessionID+":history",
	)
}
