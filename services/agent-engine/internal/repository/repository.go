// Package repository provides data access layer abstractions and implementations
// for the agent engine service using PostgreSQL (pgxpool) and MySQL (sql.DB).
// All repositories use ULID primary keys and enforce tenant isolation via tenant_id.
package repository

import (
	"context"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

// AgentRepo defines the contract for persisting and retrieving agent configurations.
// Agents represent the core voice interaction entities with graph-based node configurations,
// versions, and deployment state. All operations are tenant-scoped except GetByIDGlobal.
type AgentRepo interface {
	// Create inserts a new agent record for a tenant.
	Create(ctx context.Context, agent *domain.Agent) error
	// GetByID retrieves an agent by ID, scoped to a specific tenant.
	// Returns nil if not found.
	GetByID(ctx context.Context, tenantID, agentID string) (*domain.Agent, error)
	// GetByIDGlobal retrieves an agent by ID without tenant scoping.
	// Returns nil if not found.
	GetByIDGlobal(ctx context.Context, agentID string) (*domain.Agent, error)
	// Update modifies an existing agent record.
	Update(ctx context.Context, agent *domain.Agent) error
	// Delete removes an agent record from a tenant's scope.
	Delete(ctx context.Context, tenantID, agentID string) error
	// ListByTenant retrieves paginated agents for a tenant with optional filtering and sorting.
	// Returns the agents list, total count, and error.
	ListByTenant(ctx context.Context, tenantID string, filter AgentFilter) ([]domain.Agent, int, error)
}

// AgentFilter provides filtering, pagination, and sorting options for agent listing.
// Example usage:
//
//	filter := AgentFilter{
//	  Status:    lo.ToPtr("active"),
//	  Search:    lo.ToPtr("support"),
//	  Page:      1,
//	  PageSize:  20,
//	  SortBy:    "created_at",
//	  SortOrder: "desc",
//	}
type AgentFilter struct {
	Status    *string // Optional: filter by agent status (e.g., "draft", "active", "archived")
	Search    *string // Optional: search agent name or description (ILIKE pattern)
	Page      int     // Page number for pagination (1-indexed; 0 defaults to 1)
	PageSize  int     // Results per page (0 defaults to 20)
	SortBy    string  // Column to sort by (allowed: "created_at", "updated_at", "name", "status")
	SortOrder string  // Sort direction ("asc" or "desc"; defaults to "desc")
}

// VersionRepo defines the contract for persisting and retrieving immutable agent versions.
// Each version represents a snapshot of an agent's graph configuration at a point in time.
// Versions are immutable and used for deployment and rollback.
type VersionRepo interface {
	// Create inserts a new agent version record.
	Create(ctx context.Context, version *domain.AgentVersion) error
	// GetByAgentAndVersion retrieves a specific version of an agent.
	// Returns nil if not found.
	GetByAgentAndVersion(ctx context.Context, agentID string, version int) (*domain.AgentVersion, error)
	// ListByAgent retrieves all versions of an agent in descending order (newest first).
	ListByAgent(ctx context.Context, agentID string) ([]domain.AgentVersion, error)
	// CountByAgent returns the total number of versions for an agent.
	CountByAgent(ctx context.Context, agentID string) (int, error)
	// GetLatestVersion retrieves the most recent version of an agent.
	// Returns nil if not found.
	GetLatestVersion(ctx context.Context, agentID string) (*domain.AgentVersion, error)
}

// SessionRepo defines the contract for persisting and retrieving agent session data,
// including conversation turns, call metrics, and analytics.
// Sessions represent individual user interactions with an agent.
type SessionRepo interface {
	// Create inserts a new agent session record.
	Create(ctx context.Context, session *domain.AgentSession) error
	// Update modifies an existing session record (e.g., status, metrics, end reason).
	Update(ctx context.Context, session *domain.AgentSession) error
	// GetByID retrieves a session by ID, scoped to a specific tenant.
	// Returns nil if not found or if the session belongs to a different tenant.
	GetByID(ctx context.Context, tenantID, sessionID string) (*domain.AgentSession, error)
	// GetByIDInternal retrieves a session by ID without tenant filtering.
	// For system-level operations only (e.g., session cleanup on pod recovery).
	GetByIDInternal(ctx context.Context, sessionID string) (*domain.AgentSession, error)
	// ListByAgent retrieves paginated sessions for an agent, scoped to a tenant.
	// Returns the sessions list, total count, and error.
	ListByAgent(ctx context.Context, tenantID, agentID string, filter SessionFilter) ([]domain.AgentSession, int, error)
	// GetTurnsBySession retrieves all conversation turns for a session, scoped to a tenant.
	GetTurnsBySession(ctx context.Context, tenantID, sessionID string) ([]domain.SessionTurn, error)
	// BulkInsertTurns performs a batch insert of multiple conversation turns for efficiency.
	BulkInsertTurns(ctx context.Context, turns []domain.SessionTurn) error
	// FindActiveSessions retrieves all sessions with status 'connecting' or 'active'.
	FindActiveSessions(ctx context.Context) ([]domain.AgentSession, error)
	// GetAnalytics computes session-level analytics for an agent within a time range, scoped to a tenant.
	GetAnalytics(ctx context.Context, tenantID, agentID string, from, to string) (*domain.AgentAnalytics, error)
}

// SessionFilter provides filtering, pagination, and sorting options for session listing.
// Example usage:
//
//	filter := SessionFilter{
//	  Status:    lo.ToPtr("completed"),
//	  Page:      1,
//	  PageSize:  50,
//	  SortBy:    "started_at",
//	  SortOrder: "desc",
//	}
type SessionFilter struct {
	Status    *string // Optional: filter by session status (e.g., "active", "completed", "error")
	Page      int     // Page number for pagination (1-indexed; 0 defaults to 1)
	PageSize  int     // Results per page (0 defaults to 20)
	SortBy    string  // Column to sort by (allowed: "started_at", "ended_at", "turn_count", "total_duration_ms", "status")
	SortOrder string  // Sort direction ("asc" or "desc"; defaults to "desc")
}

// CredentialRepo defines the contract for persisting and retrieving third-party credentials
// used by agents to access external services (APIs, databases, etc.).
// Credentials are encrypted at rest and tenant-scoped.
type CredentialRepo interface {
	// Create inserts a new credential record for a tenant.
	Create(ctx context.Context, cred *domain.AgentCredential) error
	// GetByID retrieves a credential by ID, scoped to a specific tenant.
	// Returns nil if not found.
	GetByID(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, error)
	// ListByTenant retrieves all credentials for a tenant.
	ListByTenant(ctx context.Context, tenantID string) ([]domain.AgentCredential, error)
	// Update modifies an existing credential record (e.g., encrypted_data, status).
	Update(ctx context.Context, cred *domain.AgentCredential) error
	// Delete removes a credential from a tenant's scope.
	Delete(ctx context.Context, tenantID, credentialID string) error
}

// TemplateRepo defines the contract for retrieving pre-built agent templates.
// Templates are system-wide (not tenant-scoped) and provide starter graphs for new agents.
type TemplateRepo interface {
	// ListActive retrieves all active agent templates sorted by order and name.
	ListActive(ctx context.Context) ([]domain.AgentTemplate, error)
	// GetByID retrieves a template by its ID.
	// Returns nil if not found or if the template is inactive.
	GetByID(ctx context.Context, templateID string) (*domain.AgentTemplate, error)
}

// FeedbackRepo defines the contract for persisting and retrieving session feedback
// (satisfaction ratings collected via DTMF survey or API submission).
type FeedbackRepo interface {
	// Upsert inserts or updates a session feedback record (one rating per session).
	Upsert(ctx context.Context, fb *domain.SessionFeedback) error
	// GetBySession retrieves the feedback for a specific session.
	// Returns nil if no feedback exists.
	GetBySession(ctx context.Context, sessionID string) (*domain.SessionFeedback, error)
	// GetSummaryByAgent computes aggregated feedback statistics for an agent within a time range.
	GetSummaryByAgent(ctx context.Context, agentID, from, to string) (*domain.FeedbackSummary, error)
}

// DatabaseQueryRepoInterface defines the contract for persisting and retrieving
// saved SQL queries that agents can execute against databases via DatabaseQuery tool nodes.
type DatabaseQueryRepoInterface interface {
	// Create inserts a new saved database query for a tenant.
	Create(ctx context.Context, q *domain.DatabaseQuery) error
	// GetByID retrieves a saved query by ID, scoped to a specific tenant.
	// Returns nil if not found.
	GetByID(ctx context.Context, tenantID, id string) (*domain.DatabaseQuery, error)
	// List retrieves all saved queries for a tenant and credential.
	List(ctx context.Context, tenantID, credentialID string) ([]domain.DatabaseQuery, error)
	// Update modifies an existing query template.
	Update(ctx context.Context, q *domain.DatabaseQuery) error
	// Delete removes a saved query from a tenant's scope.
	Delete(ctx context.Context, tenantID, id string) error
}

// QueryHistoryRepoInterface defines the contract for recording and analyzing
// historical database queries executed by agents, including user feedback for ML model improvement.
type QueryHistoryRepoInterface interface {
	// Record inserts a new query execution history entry.
	Record(ctx context.Context, h *domain.QueryHistory) error
	// GetByID retrieves a query history entry by ID, scoped to a specific tenant.
	// Returns nil if not found.
	GetByID(ctx context.Context, tenantID, id string) (*domain.QueryHistory, error)
	// List retrieves recent query history entries for a tenant and credential up to a limit.
	List(ctx context.Context, tenantID, credentialID string, limit int) ([]domain.QueryHistory, error)
	// GetPositiveExamples retrieves successful text-to-SQL query pairs for model fine-tuning.
	GetPositiveExamples(ctx context.Context, tenantID, credentialID string, limit int) ([]PositiveExample, error)
	// SetFeedback records or updates user feedback (good/bad rating + comment) on a query.
	SetFeedback(ctx context.Context, tenantID, historyID, userID, feedbackID, rating, comment string) error
	// GetFeedbackStats computes aggregated feedback statistics for a tenant and credential.
	GetFeedbackStats(ctx context.Context, tenantID, credentialID string) (*domain.FeedbackStats, error)
}
