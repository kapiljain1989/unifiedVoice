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

type CreateAgentRequest struct {
	Name        string   `json:"name" binding:"required,min=1,max=200"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	TemplateID  *string  `json:"template_id,omitempty"`
}

type UpdateAgentRequest struct {
	Name         *string               `json:"name,omitempty"`
	Description  *string               `json:"description,omitempty"`
	Tags         []string              `json:"tags,omitempty"`
	Settings     *domain.AgentSettings `json:"settings,omitempty"`
	EndpointSlug *string               `json:"endpoint_slug,omitempty"`
}

type SaveVersionRequest struct {
	GraphData     domain.GraphDefinition `json:"graph_data" binding:"required"`
	ChangeSummary string                 `json:"change_summary"`
}

type AgentFilter struct {
	Status    *string
	Search    *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

type agentService struct {
	agentRepo    repository.AgentRepo
	versionRepo  repository.VersionRepo
	templateRepo repository.TemplateRepo
	logger       *zap.Logger
}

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

func (s *agentService) Get(ctx context.Context, tenantID, agentID string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, tenantID, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	return agent, nil
}

func (s *agentService) GetGlobal(ctx context.Context, agentID string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByIDGlobal(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("getting agent: %w", err)
	}
	return agent, nil
}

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

func (s *agentService) ListVersions(ctx context.Context, tenantID, agentID string) ([]domain.AgentVersion, error) {
	versions, err := s.versionRepo.ListByAgent(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("listing versions: %w", err)
	}
	return versions, nil
}

func (s *agentService) GetVersion(ctx context.Context, agentID string, version int) (*domain.AgentVersion, error) {
	v, err := s.versionRepo.GetByAgentAndVersion(ctx, agentID, version)
	if err != nil {
		return nil, fmt.Errorf("getting version: %w", err)
	}
	return v, nil
}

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

func (s *agentService) Validate(_ context.Context, graphData domain.GraphDefinition) []domain.ValidationError {
	return graphData.Validate()
}
