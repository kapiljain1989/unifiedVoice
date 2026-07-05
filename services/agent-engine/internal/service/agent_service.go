package service

import (
	"context"
	"fmt"

	"github.com/oklog/ulid/v2"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
)

// AgentService manages the full lifecycle of voice agents — from creation through
// deployment, versioning, and cloning. Every method is tenant-scoped (except
// GetGlobal, which is used for service-to-service lookups).
//
// Agent lifecycle:
//
//	Create (draft) → SaveVersion → Deploy (deployed) → Pause (paused)
//	                                                  → Rollback (deployed, older version)
//	                                                  → Delete (only if not deployed)
//
// Versioning:
//
// Each call to SaveVersion auto-increments the version number and validates
// the graph. Only valid versions can be deployed. Versions are immutable once
// saved — edits create a new version rather than modifying an existing one.
//
// Usage (from http_handler.go):
//
//	svc := service.NewAgentService(agentRepo, versionRepo, templateRepo)
//	agent, err := svc.Create(ctx, tenantID, userID, service.CreateAgentRequest{
//	    Name: "Customer Support Agent",
//	})
//	version, _ := svc.SaveVersion(ctx, tenantID, agent.AgentID, userID, service.SaveVersionRequest{
//	    GraphData: graphDef,
//	    ChangeSummary: "add greeting node",
//	})
//	deployed, _ := svc.Deploy(ctx, tenantID, agent.AgentID, version.Version)
type AgentService interface {
	Create(ctx context.Context, tenantID, userID string, req CreateAgentRequest) (*domain.Agent, error)
	Get(ctx context.Context, tenantID, agentID string) (*domain.Agent, error)
	GetGlobal(ctx context.Context, agentID string) (*domain.Agent, error)
	Update(ctx context.Context, tenantID, agentID string, req UpdateAgentRequest) (*domain.Agent, error)
	Delete(ctx context.Context, tenantID, agentID string) error
	List(ctx context.Context, tenantID string, filter AgentFilter) ([]domain.Agent, int, error)
	Deploy(ctx context.Context, tenantID, agentID string, version int) (*domain.Agent, error)
	Pause(ctx context.Context, tenantID, agentID string) (*domain.Agent, error)
	SaveVersion(ctx context.Context, tenantID, agentID, userID string, req SaveVersionRequest) (*domain.AgentVersion, error)
	ListVersions(ctx context.Context, tenantID, agentID string) ([]domain.AgentVersion, error)
	GetVersion(ctx context.Context, agentID string, version int) (*domain.AgentVersion, error)
	Rollback(ctx context.Context, tenantID, agentID string, version int) (*domain.Agent, error)
	Clone(ctx context.Context, tenantID, userID, agentID string) (*domain.Agent, error)
	Validate(ctx context.Context, graphData domain.GraphDefinition) []domain.ValidationError
}

// CreateAgentRequest is the payload for creating a new agent.
//
// If TemplateID is provided, the agent is initialized with the template's graph
// definition as version 1 (e.g. the "IVR" template pre-populates a greeting →
// menu → transfer flow). Without a template, the agent starts with no versions.
//
// Example JSON:
//
//	{"name": "Support Agent", "description": "Handles support calls", "tags": ["support"]}
//	{"name": "IVR Agent", "template_id": "01J4TMPL..."}
type CreateAgentRequest struct {
	Name        string   `json:"name" binding:"required,min=1,max=200"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	TemplateID  *string  `json:"template_id,omitempty"`
}

// UpdateAgentRequest supports partial updates via pointer fields. Only non-nil
// fields are applied, so a client can update a single property without sending
// the entire agent object.
//
// Example JSON (update name only):
//
//	{"name": "Renamed Agent"}
//
// Example JSON (update settings):
//
//	{"settings": {"max_session_duration_s": 3600, "max_turns_per_session": 50}}
type UpdateAgentRequest struct {
	Name         *string               `json:"name,omitempty"`
	Description  *string               `json:"description,omitempty"`
	Tags         []string              `json:"tags,omitempty"`
	Settings     *domain.AgentSettings `json:"settings,omitempty"`
	EndpointSlug *string               `json:"endpoint_slug,omitempty"`
}

// SaveVersionRequest contains the graph definition to save as a new immutable
// version. The graph is validated automatically; if validation fails the version
// is still saved but marked as IsValid=false and cannot be deployed.
//
// Example JSON:
//
//	{
//	  "graph_data": {"nodes": [...], "edges": [...]},
//	  "change_summary": "add transfer node for billing department"
//	}
type SaveVersionRequest struct {
	GraphData     domain.GraphDefinition `json:"graph_data" binding:"required"`
	ChangeSummary string                 `json:"change_summary"`
}

// AgentFilter controls pagination, sorting, and filtering for List.
// Status filters by agent lifecycle state (draft/deployed/paused).
// Search performs a case-insensitive match on agent name.
//
// Example:
//
//	filter := service.AgentFilter{
//	    Status:    ptr("deployed"),
//	    Page:      1,
//	    PageSize:  20,
//	    SortBy:    "created_at",
//	    SortOrder: "desc",
//	}
//	agents, total, _ := svc.List(ctx, tenantID, filter)
type AgentFilter struct {
	Status    *string
	Search    *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

// agentService implements AgentService with repository-backed persistence.
type agentService struct {
	agentRepo    repository.AgentRepo
	versionRepo  repository.VersionRepo
	templateRepo repository.TemplateRepo
	logger       *zap.Logger
}

// NewAgentService creates an agent service wired to the given repositories.
//
// Example (from cmd/server/main.go):
//
//	agentRepo := repository.NewAgentRepo(pool)
//	versionRepo := repository.NewVersionRepo(pool)
//	templateRepo := repository.NewTemplateRepo(pool)
//	agentSvc := service.NewAgentService(agentRepo, versionRepo, templateRepo)
func NewAgentService(
	agentRepo repository.AgentRepo,
	versionRepo repository.VersionRepo,
	templateRepo repository.TemplateRepo,
) AgentService {
	return &agentService{
		agentRepo:    agentRepo,
		versionRepo:  versionRepo,
		templateRepo: templateRepo,
		logger:       observability.Logger().Named("agent-service"),
	}
}

// Create builds a new agent in draft status with sensible defaults for session
// limits and audio format (PCM 16-bit 16kHz). If a TemplateID is provided, the
// template's graph is saved as version 1 so the agent is immediately ready for
// deployment.
//
// Default settings applied:
//
//	MaxSessionDurationS:   7200  (2 hours)
//	MaxTurnsPerSession:    100
//	MaxConcurrentSessions: 10
//	IdleTimeoutS:          300   (5 minutes)
//	AudioFormat:           "pcm_s16le"
//	SampleRate:            16000
//
// Example:
//
//	agent, err := svc.Create(ctx, "tenant_acme", "user_123", service.CreateAgentRequest{
//	    Name:       "IVR Agent",
//	    TemplateID: &templateID,  // optional — pre-populates graph
//	})
func (s *agentService) Create(ctx context.Context, tenantID, userID string, req CreateAgentRequest) (*domain.Agent, error) {
	agent := &domain.Agent{
		AgentID:   ulid.Make().String(),
		TenantID:  tenantID,
		CreatedBy: userID,
		Name:      req.Name,
		Description: req.Description,
		Status:    domain.AgentDraft,
		Tags:      req.Tags,
		Settings: domain.AgentSettings{
			MaxSessionDurationS:   7200,
			MaxTurnsPerSession:    100,
			MaxConcurrentSessions: 10,
			IdleTimeoutS:          300,
			AudioFormat:           "pcm_s16le",
			SampleRate:            16000,
		},
	}
	if agent.Tags == nil {
		agent.Tags = []string{}
	}

	if req.TemplateID != nil {
		tmpl, err := s.templateRepo.GetByID(ctx, *req.TemplateID)
		if err != nil {
			return nil, fmt.Errorf("fetching template: %w", err)
		}
		if tmpl == nil {
			return nil, fmt.Errorf("template not found: %s", *req.TemplateID)
		}

		if err := s.agentRepo.Create(ctx, agent); err != nil {
			return nil, fmt.Errorf("creating agent: %w", err)
		}

		versionReq := SaveVersionRequest{
			GraphData:     tmpl.GraphData,
			ChangeSummary: "initial version from template: " + tmpl.Name,
		}
		if _, err := s.SaveVersion(ctx, tenantID, agent.AgentID, userID, versionReq); err != nil {
			return nil, fmt.Errorf("saving initial version from template: %w", err)
		}

		return s.Get(ctx, tenantID, agent.AgentID)
	}

	if err := s.agentRepo.Create(ctx, agent); err != nil {
		return nil, fmt.Errorf("creating agent: %w", err)
	}

	return agent, nil
}

// Get retrieves an agent scoped to the given tenant. Returns nil if not found.
func (s *agentService) Get(ctx context.Context, tenantID, agentID string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	return agent, nil
}

// GetGlobal retrieves an agent without tenant scoping. Used by service-role
// tokens (e.g. voice-gateway looking up an agent for an inbound SIP call)
// where the caller is a trusted service that doesn't belong to a specific tenant.
func (s *agentService) GetGlobal(ctx context.Context, agentID string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByIDGlobal(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	return agent, nil
}

// Update applies a partial update to an agent. Only non-nil fields in the
// request are changed, allowing single-field updates without overwriting other
// properties. Fetches the current agent first to merge changes.
//
// Example (rename only):
//
//	name := "New Name"
//	updated, err := svc.Update(ctx, tenantID, agentID, service.UpdateAgentRequest{
//	    Name: &name,
//	})
func (s *agentService) Update(ctx context.Context, tenantID, agentID string, req UpdateAgentRequest) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}

	if req.Name != nil {
		agent.Name = *req.Name
	}
	if req.Description != nil {
		agent.Description = *req.Description
	}
	if req.Tags != nil {
		agent.Tags = req.Tags
	}
	if req.Settings != nil {
		agent.Settings = *req.Settings
	}
	if req.EndpointSlug != nil {
		agent.EndpointSlug = req.EndpointSlug
	}

	if err := s.agentRepo.Update(ctx, agent); err != nil {
		return nil, fmt.Errorf("updating agent: %w", err)
	}

	return agent, nil
}

// Delete removes an agent and its associated data. Deployed agents cannot be
// deleted — they must be paused first. This prevents accidentally removing an
// agent that is actively handling calls.
//
// Example:
//
//	// Must pause before deleting a deployed agent:
//	svc.Pause(ctx, tenantID, agentID)
//	err := svc.Delete(ctx, tenantID, agentID)
func (s *agentService) Delete(ctx context.Context, tenantID, agentID string) error {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return fmt.Errorf("getting agent: %w", err)
	}
	if agent == nil {
		return fmt.Errorf("agent not found: %s", agentID)
	}
	if agent.Status == domain.AgentDeployed {
		return fmt.Errorf("cannot delete deployed agent, pause it first")
	}

	if err := s.agentRepo.Delete(ctx, tenantID, agentID); err != nil {
		return fmt.Errorf("deleting agent: %w", err)
	}
	return nil
}

// List returns a paginated, filterable list of agents for a tenant. The second
// return value is the total count (for pagination headers). Maps the service-layer
// AgentFilter to the repository-layer filter to keep domain boundaries clean.
func (s *agentService) List(ctx context.Context, tenantID string, filter AgentFilter) ([]domain.Agent, int, error) {
	repoFilter := repository.AgentFilter{
		Status:    filter.Status,
		Search:    filter.Search,
		Page:      filter.Page,
		PageSize:  filter.PageSize,
		SortBy:    filter.SortBy,
		SortOrder: filter.SortOrder,
	}
	agents, total, err := s.agentRepo.ListByTenant(ctx, tenantID, repoFilter)
	if err != nil {
		return nil, 0, fmt.Errorf("listing agents: %w", err)
	}
	return agents, total, nil
}

// Deploy activates a specific version of the agent, making it available for
// WebSocket and SIP sessions. The version must exist and pass graph validation
// (IsValid=true). Sets the agent status to "deployed" and records which version
// is active.
//
// Example:
//
//	// Deploy version 3:
//	agent, err := svc.Deploy(ctx, tenantID, agentID, 3)
//	// agent.Status == "deployed", agent.DeployedVersion == 3
//
// Fails if:
//   - Agent or version not found
//   - Version has validation errors (IsValid=false)
func (s *agentService) Deploy(ctx context.Context, tenantID, agentID string, version int) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}

	v, err := s.versionRepo.GetByAgentAndVersion(ctx, agentID, version)
	if err != nil {
		return nil, fmt.Errorf("getting version: %w", err)
	}
	if v == nil {
		return nil, fmt.Errorf("version %d not found for agent %s", version, agentID)
	}
	if !v.IsValid {
		return nil, fmt.Errorf("cannot deploy invalid graph version %d", version)
	}

	agent.Status = domain.AgentDeployed
	agent.DeployedVersion = &version

	if err := s.agentRepo.Update(ctx, agent); err != nil {
		return nil, fmt.Errorf("updating agent: %w", err)
	}

	s.logger.Info("agent deployed",
		zap.String("agent_id", agentID),
		zap.Int("version", version),
	)

	return agent, nil
}

// Pause transitions a deployed agent to paused status. Only deployed agents can
// be paused — calling Pause on a draft or already-paused agent returns an error.
// Pausing prevents new sessions but does not terminate in-flight sessions.
//
// Example:
//
//	agent, err := svc.Pause(ctx, tenantID, agentID)
//	// agent.Status == "paused", agent.DeployedVersion unchanged
func (s *agentService) Pause(ctx context.Context, tenantID, agentID string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}
	if agent.Status != domain.AgentDeployed {
		return nil, fmt.Errorf("can only pause deployed agents, current status: %s", agent.Status)
	}

	agent.Status = domain.AgentPaused

	if err := s.agentRepo.Update(ctx, agent); err != nil {
		return nil, fmt.Errorf("updating agent: %w", err)
	}

	return agent, nil
}

// SaveVersion creates a new immutable version of the agent's graph. The version
// number is auto-incremented (count of existing versions + 1). The graph is
// validated automatically — if validation fails, the version is still saved but
// marked IsValid=false, which prevents it from being deployed.
//
// Example:
//
//	version, err := svc.SaveVersion(ctx, tenantID, agentID, userID, service.SaveVersionRequest{
//	    GraphData:     graphDef,
//	    ChangeSummary: "add hold music node between greeting and transfer",
//	})
//	// version.Version == 4 (auto-incremented)
//	// version.IsValid == true (if graph passed validation)
//	// version.NodeCount, version.EdgeCount populated from graph
func (s *agentService) SaveVersion(ctx context.Context, tenantID, agentID, userID string, req SaveVersionRequest) (*domain.AgentVersion, error) {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}

	count, err := s.versionRepo.CountByAgent(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("counting versions: %w", err)
	}

	validationErrors := req.GraphData.Validate()

	version := &domain.AgentVersion{
		VersionID:        ulid.Make().String(),
		AgentID:          agentID,
		TenantID:         tenantID,
		Version:          count + 1,
		GraphData:        req.GraphData,
		NodeCount:        len(req.GraphData.Nodes),
		EdgeCount:        len(req.GraphData.Edges),
		IsValid:          len(validationErrors) == 0,
		ValidationErrors: validationErrors,
		ChangeSummary:    req.ChangeSummary,
		CreatedBy:        userID,
	}

	if err := s.versionRepo.Create(ctx, version); err != nil {
		return nil, fmt.Errorf("creating version: %w", err)
	}

	return version, nil
}

// ListVersions returns all saved versions for an agent, ordered by version number.
func (s *agentService) ListVersions(ctx context.Context, tenantID, agentID string) ([]domain.AgentVersion, error) {
	versions, err := s.versionRepo.ListByAgent(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("listing versions: %w", err)
	}
	return versions, nil
}

// GetVersion retrieves a specific version by agent ID and version number.
// Returns nil if the version does not exist. Used by Deploy and the graph
// engine to load the active version's graph definition.
func (s *agentService) GetVersion(ctx context.Context, agentID string, version int) (*domain.AgentVersion, error) {
	v, err := s.versionRepo.GetByAgentAndVersion(ctx, agentID, version)
	if err != nil {
		return nil, fmt.Errorf("getting version: %w", err)
	}
	return v, nil
}

// Rollback switches the deployed version to an older (or different) version.
// Like Deploy, the target version must exist and be valid. The agent status is
// set to "deployed" regardless of its current status, so Rollback can also
// re-activate a paused agent.
//
// Example:
//
//	// Roll back from version 5 to version 3:
//	agent, err := svc.Rollback(ctx, tenantID, agentID, 3)
//	// agent.DeployedVersion == 3, agent.Status == "deployed"
func (s *agentService) Rollback(ctx context.Context, tenantID, agentID string, version int) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}

	v, err := s.versionRepo.GetByAgentAndVersion(ctx, agentID, version)
	if err != nil {
		return nil, fmt.Errorf("getting version: %w", err)
	}
	if v == nil {
		return nil, fmt.Errorf("version %d not found for agent %s", version, agentID)
	}
	if !v.IsValid {
		return nil, fmt.Errorf("cannot rollback to invalid graph version %d", version)
	}

	agent.DeployedVersion = &version
	agent.Status = domain.AgentDeployed

	if err := s.agentRepo.Update(ctx, agent); err != nil {
		return nil, fmt.Errorf("updating agent: %w", err)
	}

	s.logger.Info("agent rolled back",
		zap.String("agent_id", agentID),
		zap.Int("version", version),
	)

	return agent, nil
}

// Clone duplicates an agent and its latest version with new IDs. The cloned
// agent starts in draft status with " (copy)" appended to its name. Only the
// latest version is copied (as version 1 of the clone), not the full version
// history.
//
// Example:
//
//	cloned, err := svc.Clone(ctx, tenantID, userID, agentID)
//	// cloned.Name == "Original Agent (copy)"
//	// cloned.Status == "draft"
//	// cloned has version 1 with the same graph as the original's latest version
func (s *agentService) Clone(ctx context.Context, tenantID, userID, agentID string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}

	cloned := &domain.Agent{
		AgentID:     ulid.Make().String(),
		TenantID:    tenantID,
		CreatedBy:   userID,
		Name:        agent.Name + " (copy)",
		Description: agent.Description,
		Status:      domain.AgentDraft,
		Tags:        agent.Tags,
		Settings:    agent.Settings,
	}
	if cloned.Tags == nil {
		cloned.Tags = []string{}
	}

	if err := s.agentRepo.Create(ctx, cloned); err != nil {
		return nil, fmt.Errorf("creating cloned agent: %w", err)
	}

	latestVersion, err := s.versionRepo.GetLatestVersion(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting latest version: %w", err)
	}
	if latestVersion != nil {
		clonedVersion := &domain.AgentVersion{
			VersionID:        ulid.Make().String(),
			AgentID:          cloned.AgentID,
			TenantID:         tenantID,
			Version:          1,
			GraphData:        latestVersion.GraphData,
			NodeCount:        latestVersion.NodeCount,
			EdgeCount:        latestVersion.EdgeCount,
			IsValid:          latestVersion.IsValid,
			ValidationErrors: latestVersion.ValidationErrors,
			ChangeSummary:    "cloned from " + agentID,
			CreatedBy:        userID,
		}
		if err := s.versionRepo.Create(ctx, clonedVersion); err != nil {
			return nil, fmt.Errorf("creating cloned version: %w", err)
		}
	}

	return cloned, nil
}

// Validate checks a graph definition for structural errors without saving it.
// Returns an empty slice if the graph is valid. Used by the canvas UI to show
// real-time validation feedback as the user edits the graph.
//
// Example:
//
//	errors := svc.Validate(ctx, graphDef)
//	if len(errors) > 0 {
//	    // Show validation errors in the UI
//	}
func (s *agentService) Validate(_ context.Context, graphData domain.GraphDefinition) []domain.ValidationError {
	return graphData.Validate()
}
