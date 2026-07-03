package repository

import (
	"context"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type AgentRepo interface {
	Create(ctx context.Context, agent *domain.Agent) error
	GetByID(ctx context.Context, tenantID, agentID string) (*domain.Agent, error)
	GetByIDGlobal(ctx context.Context, agentID string) (*domain.Agent, error)
	Update(ctx context.Context, agent *domain.Agent) error
	Delete(ctx context.Context, tenantID, agentID string) error
	ListByTenant(ctx context.Context, tenantID string, filter AgentFilter) ([]domain.Agent, int, error)
}

type AgentFilter struct {
	Status    *string
	Search    *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

type VersionRepo interface {
	Create(ctx context.Context, version *domain.AgentVersion) error
	GetByAgentAndVersion(ctx context.Context, agentID string, version int) (*domain.AgentVersion, error)
	ListByAgent(ctx context.Context, agentID string) ([]domain.AgentVersion, error)
	CountByAgent(ctx context.Context, agentID string) (int, error)
	GetLatestVersion(ctx context.Context, agentID string) (*domain.AgentVersion, error)
}

type SessionRepo interface {
	Create(ctx context.Context, session *domain.AgentSession) error
	Update(ctx context.Context, session *domain.AgentSession) error
	GetByID(ctx context.Context, sessionID string) (*domain.AgentSession, error)
	ListByAgent(ctx context.Context, agentID string, filter SessionFilter) ([]domain.AgentSession, int, error)
	GetTurnsBySession(ctx context.Context, sessionID string) ([]domain.SessionTurn, error)
	BulkInsertTurns(ctx context.Context, turns []domain.SessionTurn) error
	FindActiveSessions(ctx context.Context) ([]domain.AgentSession, error)
	GetAnalytics(ctx context.Context, agentID string, from, to string) (*domain.AgentAnalytics, error)
}

type SessionFilter struct {
	Status    *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

type CredentialRepo interface {
	Create(ctx context.Context, cred *domain.AgentCredential) error
	GetByID(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, error)
	ListByTenant(ctx context.Context, tenantID string) ([]domain.AgentCredential, error)
	Update(ctx context.Context, cred *domain.AgentCredential) error
	Delete(ctx context.Context, tenantID, credentialID string) error
}

type TemplateRepo interface {
	ListActive(ctx context.Context) ([]domain.AgentTemplate, error)
	GetByID(ctx context.Context, templateID string) (*domain.AgentTemplate, error)
}

type DatabaseQueryRepoInterface interface {
	Create(ctx context.Context, q *domain.DatabaseQuery) error
	GetByID(ctx context.Context, tenantID, id string) (*domain.DatabaseQuery, error)
	List(ctx context.Context, tenantID, credentialID string) ([]domain.DatabaseQuery, error)
	Update(ctx context.Context, q *domain.DatabaseQuery) error
	Delete(ctx context.Context, tenantID, id string) error
}

type QueryHistoryRepoInterface interface {
	Record(ctx context.Context, h *domain.QueryHistory) error
	GetByID(ctx context.Context, tenantID, id string) (*domain.QueryHistory, error)
	List(ctx context.Context, tenantID, credentialID string, limit int) ([]domain.QueryHistory, error)
	GetPositiveExamples(ctx context.Context, tenantID, credentialID string, limit int) ([]PositiveExample, error)
	SetFeedback(ctx context.Context, tenantID, historyID, userID, feedbackID, rating, comment string) error
	GetFeedbackStats(ctx context.Context, tenantID, credentialID string) (*domain.FeedbackStats, error)
}
