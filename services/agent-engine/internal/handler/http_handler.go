package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

// HTTPHandler provides the main REST API for agent management, versioning,
// credentials, sessions, analytics, and templates. All endpoints require JWT
// authentication and are tenant-scoped.
//
// This is the primary handler — it covers everything except WebSocket sessions
// (WSHandler), SIP/Twilio webhooks (SIPCallHandler), RAGFlow management
// (RAGFlowHandler), database queries (DatabaseHandler), campaigns
// (CampaignHandler), and internal APIs (InternalHandler).
type HTTPHandler struct {
	agentSvc     service.AgentService
	credSvc      service.CredentialService
	settingsRepo repository.SettingsRepo
	sessionRepo  repository.SessionRepo
	templateRepo repository.TemplateRepo
	feedbackRepo repository.FeedbackRepo
}

// NewHTTPHandler creates the main HTTP handler.
func NewHTTPHandler(
	agentSvc service.AgentService,
	credSvc service.CredentialService,
	settingsRepo repository.SettingsRepo,
	sessionRepo repository.SessionRepo,
	templateRepo repository.TemplateRepo,
	feedbackRepo repository.FeedbackRepo,
) *HTTPHandler {
	return &HTTPHandler{
		agentSvc:     agentSvc,
		credSvc:      credSvc,
		settingsRepo: settingsRepo,
		sessionRepo:  sessionRepo,
		templateRepo: templateRepo,
		feedbackRepo: feedbackRepo,
	}
}

// RegisterRoutes mounts all agent-engine REST endpoints under /v1 with JWT middleware.
//
// Agent CRUD:
//
//	POST   /v1/agents                           — Create agent
//	GET    /v1/agents                           — List agents (paginated, filterable)
//	GET    /v1/agents/:agent_id                 — Get agent details
//	PUT    /v1/agents/:agent_id                 — Update agent
//	DELETE /v1/agents/:agent_id                 — Delete agent
//
// Agent lifecycle:
//
//	POST   /v1/agents/:agent_id/deploy          — Deploy a version
//	POST   /v1/agents/:agent_id/pause           — Pause a deployed agent
//	POST   /v1/agents/:agent_id/clone           — Clone agent (creates a copy)
//	POST   /v1/agents/:agent_id/validate        — Validate graph definition
//
// Versioning:
//
//	POST   /v1/agents/:agent_id/versions        — Save a new graph version
//	GET    /v1/agents/:agent_id/versions        — List all versions
//	POST   /v1/agents/:agent_id/rollback        — Rollback to a previous version
//
// Analytics & sessions:
//
//	GET    /v1/agents/:agent_id/analytics       — Aggregated session metrics
//	GET    /v1/agents/:agent_id/sessions        — List sessions (paginated)
//	GET    /v1/sessions/:session_id             — Session details
//	GET    /v1/sessions/:session_id/turns       — Conversation turns in a session
//
// Credentials:
//
//	POST   /v1/credentials                      — Create credential (encrypted at rest)
//	GET    /v1/credentials                      — List credentials
//	GET    /v1/credentials/:credential_id       — Get credential
//	PUT    /v1/credentials/:credential_id       — Update credential
//	DELETE /v1/credentials/:credential_id       — Delete credential
//	POST   /v1/credentials/:credential_id/test  — Test connection
//
// Templates:
//
//	GET    /v1/templates                        — List active agent templates
func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator, middlewares ...gin.HandlerFunc) {
	v1 := r.Group("/v1")
	v1.Use(auth.GinMiddleware(validator))
	v1.Use(middlewares...)
	{
		v1.POST("/agents", h.CreateAgent)
		v1.GET("/agents", h.ListAgents)
		v1.GET("/agents/:agent_id", h.GetAgent)
		v1.PUT("/agents/:agent_id", h.UpdateAgent)
		v1.DELETE("/agents/:agent_id", h.DeleteAgent)

		v1.POST("/agents/:agent_id/deploy", h.DeployAgent)
		v1.POST("/agents/:agent_id/pause", h.PauseAgent)
		v1.POST("/agents/:agent_id/clone", h.CloneAgent)
		v1.POST("/agents/:agent_id/validate", h.ValidateGraph)

		v1.POST("/agents/:agent_id/versions", h.SaveVersion)
		v1.GET("/agents/:agent_id/versions", h.ListVersions)
		v1.POST("/agents/:agent_id/rollback", h.RollbackVersion)

		v1.GET("/agents/:agent_id/analytics", h.GetAgentAnalytics)
		v1.GET("/agents/:agent_id/sessions", h.ListSessions)
		v1.GET("/sessions/:session_id", h.GetSession)
		v1.GET("/sessions/:session_id/turns", h.GetSessionTurns)
		v1.POST("/sessions/:session_id/feedback", h.SubmitFeedback)

		v1.GET("/credentials", h.ListCredentials)
		v1.GET("/credentials/:credential_id", h.GetCredential)
		v1.POST("/credentials/:credential_id/test", h.TestConnection)

		v1.GET("/settings/llm", h.ListLLMSettings)
		v1.GET("/settings/stt", h.ListSTTSettings)
		v1.GET("/settings/tts", h.ListTTSSettings)
		v1.GET("/settings/diarization", h.ListDiarizationSettings)

		v1.GET("/llm/providers", h.ListLLMProviders)
		v1.GET("/stt/providers", h.ListSTTProviders)
		v1.GET("/tts/providers", h.ListTTSProviders)
		v1.GET("/diarization/providers", h.ListDiarizationProviders)

		v1.GET("/templates", h.ListTemplates)
	}

	ownerOnly := v1.Group("", auth.RequireRole("owner", "super_admin"))
	{
		ownerOnly.POST("/credentials", h.CreateCredential)
		ownerOnly.PUT("/credentials/:credential_id", h.UpdateCredential)
		ownerOnly.DELETE("/credentials/:credential_id", h.DeleteCredential)

		ownerOnly.PUT("/settings/llm/:purpose", h.SetLLMSetting)
		ownerOnly.DELETE("/settings/llm/:purpose", h.DeleteLLMSetting)

		ownerOnly.PUT("/settings/stt/:purpose", h.SetSTTSetting)
		ownerOnly.DELETE("/settings/stt/:purpose", h.DeleteSTTSetting)

		ownerOnly.PUT("/settings/tts/:purpose", h.SetTTSSetting)
		ownerOnly.DELETE("/settings/tts/:purpose", h.DeleteTTSSetting)

		ownerOnly.PUT("/settings/diarization/:purpose", h.SetDiarizationSetting)
		ownerOnly.DELETE("/settings/diarization/:purpose", h.DeleteDiarizationSetting)
	}
}

// --- Agent CRUD ---
// Agents are the top-level resource: a named voice/chat bot with a graph definition,
// settings, and deployment status. Agents are tenant-scoped and versioned.

// CreateAgent creates a new agent in draft status.
//
//	POST /v1/agents
//
// Request body (CreateAgentRequest):
//
//	{
//	  "name": "Support Bot",
//	  "description": "Handles customer inquiries",
//	  "graph_data": { "nodes": [...], "edges": [...] },
//	  "settings": { "greeting_text": "Hello!", "idle_timeout_s": 300 }
//	}
//
// Returns 201 with the created Agent object.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/agents \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"name":"Support Bot","description":"Handles inquiries"}'
func (h *HTTPHandler) CreateAgent(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[service.CreateAgentRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	agent, err := h.agentSvc.Create(c.Request.Context(), uc.TenantID, uc.UserID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "creating agent"))
		return
	}

	httputil.Created(c, agent)
}

// ListAgents returns paginated agents for the tenant with optional filtering.
//
//	GET /v1/agents?status=deployed&search=support&sort_by=created_at&sort_order=desc&page=1&page_size=20
//
// Query parameters:
//   - status:     filter by agent status (draft, deployed, paused, archived)
//   - search:     full-text search on agent name/description
//   - sort_by:    sort field (default: "created_at")
//   - sort_order: "asc" or "desc" (default: "desc")
//   - page:       page number (default: 1)
//   - page_size:  results per page (default: 20)
//
// Returns 200 with paginated agent array and pagination metadata.
//
// Example curl:
//
//	curl "http://localhost:8097/v1/agents?status=deployed&page=1&page_size=10" \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) ListAgents(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	filter := service.AgentFilter{
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}
	if v := c.Query("status"); v != "" {
		filter.Status = &v
	}
	if v := c.Query("search"); v != "" {
		filter.Search = &v
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter.Page = page
	filter.PageSize = pageSize

	agents, total, err := h.agentSvc.List(c.Request.Context(), uc.TenantID, filter)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing agents"))
		return
	}

	pagination := httputil.NewPaginationMeta(int64(total), httputil.PaginationParams{
		Page:     page,
		PageSize: pageSize,
	})

	httputil.SuccessWithPagination(c, agents, pagination)
}

// GetAgent returns a single agent by ID.
//
//	GET /v1/agents/:agent_id
//
// Returns 200 with the Agent object, or 404 if not found.
//
// Example curl:
//
//	curl http://localhost:8097/v1/agents/01J4AGENT... \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) GetAgent(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	agent, err := h.agentSvc.Get(c.Request.Context(), uc.TenantID, c.Param("agent_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting agent"))
		return
	}
	if agent == nil {
		httputil.Error(c, apperrors.NotFound("Agent", c.Param("agent_id")))
		return
	}

	httputil.OK(c, agent)
}

// UpdateAgent modifies an agent's name, description, graph, or settings.
//
//	PUT /v1/agents/:agent_id
//
// Example curl (update name and graph):
//
//	curl -X PUT http://localhost:8097/v1/agents/01J4AGENT... \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"name":"Updated Bot","graph_data":{"nodes":[...],"edges":[...]}}'
func (h *HTTPHandler) UpdateAgent(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[service.UpdateAgentRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	agent, err := h.agentSvc.Update(c.Request.Context(), uc.TenantID, c.Param("agent_id"), req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "updating agent"))
		return
	}

	httputil.OK(c, agent)
}

// DeleteAgent permanently removes an agent and all its versions.
//
//	DELETE /v1/agents/:agent_id
//
// Returns 200 with {"agent_id": "...", "deleted": true}.
//
// Example curl:
//
//	curl -X DELETE http://localhost:8097/v1/agents/01J4AGENT... \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) DeleteAgent(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	agentID := c.Param("agent_id")
	if err := h.agentSvc.Delete(c.Request.Context(), uc.TenantID, agentID); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting agent"))
		return
	}

	httputil.OK(c, gin.H{"agent_id": agentID, "deleted": true})
}

// --- Agent Lifecycle ---
// Agents follow a status lifecycle: draft → deployed → paused → deployed.
// Only deployed or draft agents can accept WebSocket connections.

// DeployRequest specifies which version to deploy.
//
// Example: {"version": 3}
type DeployRequest struct {
	Version int `json:"version" binding:"required,min=1"`
}

// DeployAgent activates a specific version so it can accept connections.
// Sets agent status to "deployed" and records the deployed version number.
//
//	POST /v1/agents/:agent_id/deploy
//
// Request body:
//
//	{"version": 3}
//
// Returns 200 with the updated Agent (status=deployed, deployed_version=3).
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/agents/01J4AGENT.../deploy \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"version": 3}'
func (h *HTTPHandler) DeployAgent(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[DeployRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	agent, err := h.agentSvc.Deploy(c.Request.Context(), uc.TenantID, c.Param("agent_id"), req.Version)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deploying agent"))
		return
	}

	httputil.OK(c, agent)
}

// PauseAgent stops an agent from accepting new connections. Existing sessions
// continue until they end naturally. Sets status to "paused".
//
//	POST /v1/agents/:agent_id/pause
//
// Returns 200 with the updated Agent (status=paused).
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/agents/01J4AGENT.../pause \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) PauseAgent(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	agent, err := h.agentSvc.Pause(c.Request.Context(), uc.TenantID, c.Param("agent_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "pausing agent"))
		return
	}

	httputil.OK(c, agent)
}

// CloneAgent creates a copy of an agent with a new ID. The clone includes the
// latest graph definition and settings but starts in draft status.
//
//	POST /v1/agents/:agent_id/clone
//
// Returns 201 with the new Agent (name="Copy of <original>", status=draft).
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/agents/01J4AGENT.../clone \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) CloneAgent(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	agent, err := h.agentSvc.Clone(c.Request.Context(), uc.TenantID, uc.UserID, c.Param("agent_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "cloning agent"))
		return
	}

	httputil.Created(c, agent)
}

// ValidateRequest wraps a graph definition for validation.
//
// Example: {"graph_data": {"nodes": [...], "edges": [...]}}
type ValidateRequest struct {
	GraphData domain.GraphDefinition `json:"graph_data" binding:"required"`
}

// ValidationResult contains the validation outcome.
//
// Example (valid):   {"is_valid": true, "errors": []}
// Example (invalid): {"is_valid": false, "errors": [{"node_id": "n1", "message": "missing LLM credential"}]}
type ValidationResult struct {
	IsValid bool                    `json:"is_valid"`
	Errors  []domain.ValidationError `json:"errors"`
}

// ValidateGraph checks a graph definition for structural and configuration
// errors without deploying it. Validates node connections, required fields,
// credential references, and graph reachability.
//
//	POST /v1/agents/:agent_id/validate
//
// Request body:
//
//	{"graph_data": {"nodes": [...], "edges": [...]}}
//
// Returns 200 with {"is_valid": true/false, "errors": [...]}.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/agents/01J4AGENT.../validate \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"graph_data":{"nodes":[...],"edges":[...]}}'
func (h *HTTPHandler) ValidateGraph(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[ValidateRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	errs := h.agentSvc.Validate(c.Request.Context(), req.GraphData)
	httputil.OK(c, ValidationResult{
		IsValid: len(errs) == 0,
		Errors:  errs,
	})
}

// --- Versions ---
// Each save creates an immutable version (auto-incrementing number). Versions
// contain the full graph definition and validation state. Deploying or rolling
// back points the agent at a specific version number.

// SaveVersion saves the current graph definition as a new immutable version.
// Version numbers auto-increment (1, 2, 3, ...).
//
//	POST /v1/agents/:agent_id/versions
//
// Request body (SaveVersionRequest):
//
//	{
//	  "graph_data": {"nodes": [...], "edges": [...]},
//	  "description": "Added RAGFlow node for product lookup"
//	}
//
// Returns 201 with the created AgentVersion (includes version number and validation result).
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/agents/01J4AGENT.../versions \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"graph_data":{"nodes":[...],"edges":[...]},"description":"v3 with RAGFlow"}'
func (h *HTTPHandler) SaveVersion(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[service.SaveVersionRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	version, err := h.agentSvc.SaveVersion(c.Request.Context(), uc.TenantID, c.Param("agent_id"), uc.UserID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "saving version"))
		return
	}

	httputil.Created(c, version)
}

// ListVersions returns all saved versions for an agent, ordered by version number.
//
//	GET /v1/agents/:agent_id/versions
//
// Example curl:
//
//	curl http://localhost:8097/v1/agents/01J4AGENT.../versions \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) ListVersions(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	versions, err := h.agentSvc.ListVersions(c.Request.Context(), uc.TenantID, c.Param("agent_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing versions"))
		return
	}

	httputil.OK(c, versions)
}

// RollbackRequest specifies the target version to revert to.
//
// Example: {"version": 2}
type RollbackRequest struct {
	Version int `json:"version" binding:"required,min=1"`
}

// RollbackVersion deploys a previously saved version. Creates no new version —
// it points the agent's deployed_version at an existing version number.
//
//	POST /v1/agents/:agent_id/rollback
//
// Request body:
//
//	{"version": 2}
//
// Returns 200 with the updated Agent (deployed_version=2).
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/agents/01J4AGENT.../rollback \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"version": 2}'
func (h *HTTPHandler) RollbackVersion(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[RollbackRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	agent, err := h.agentSvc.Rollback(c.Request.Context(), uc.TenantID, c.Param("agent_id"), req.Version)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "rolling back"))
		return
	}

	httputil.OK(c, agent)
}

// --- Analytics ---

// GetAgentAnalytics returns aggregated session metrics for an agent within a date range.
// Includes total sessions, average duration, turn counts, token usage, and latency stats.
//
//	GET /v1/agents/:agent_id/analytics?from=2024-01-01&to=2024-12-31
//
// Query parameters:
//   - from: start date (default: "2000-01-01")
//   - to:   end date (default: "2100-01-01")
//
// Example curl:
//
//	curl "http://localhost:8097/v1/agents/01J4AGENT.../analytics?from=2024-06-01&to=2024-07-01" \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) GetAgentAnalytics(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	agentID := c.Param("agent_id")
	from := c.DefaultQuery("from", "2000-01-01")
	to := c.DefaultQuery("to", "2100-01-01")

	analytics, err := h.sessionRepo.GetAnalytics(c.Request.Context(), uc.TenantID, agentID, from, to)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting agent analytics"))
		return
	}

	if h.feedbackRepo != nil {
		summary, err := h.feedbackRepo.GetSummaryByAgent(c.Request.Context(), agentID, from, to)
		if err == nil {
			analytics.FeedbackSummary = *summary
		}
	}

	httputil.OK(c, analytics)
}

// --- Sessions ---
// Sessions represent individual conversations between a user and an agent.
// Each session contains multiple turns (user input → agent response cycles).

// ListSessions returns paginated sessions for an agent with optional filtering.
//
//	GET /v1/agents/:agent_id/sessions?status=active&sort_by=started_at&sort_order=desc&page=1&page_size=20
//
// Query parameters:
//   - status:     filter by session status (active, completed, error)
//   - sort_by:    sort field (default: "started_at")
//   - sort_order: "asc" or "desc" (default: "desc")
//   - page:       page number (default: 1)
//   - page_size:  results per page (default: 20)
//
// Example curl:
//
//	curl "http://localhost:8097/v1/agents/01J4AGENT.../sessions?status=completed&page=1" \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) ListSessions(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	filter := repository.SessionFilter{
		SortBy:    c.DefaultQuery("sort_by", "started_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}
	if v := c.Query("status"); v != "" {
		filter.Status = &v
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter.Page = page
	filter.PageSize = pageSize

	sessions, total, err := h.sessionRepo.ListByAgent(c.Request.Context(), uc.TenantID, c.Param("agent_id"), filter)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing sessions"))
		return
	}

	pagination := httputil.NewPaginationMeta(int64(total), httputil.PaginationParams{
		Page:     page,
		PageSize: pageSize,
	})

	httputil.SuccessWithPagination(c, sessions, pagination)
}

// GetSession returns details for a single session, including duration, turn count,
// token usage, and end reason.
//
//	GET /v1/sessions/:session_id
//
// Returns 200 with the AgentSession object, or 404 if not found.
//
// Example curl:
//
//	curl http://localhost:8097/v1/sessions/01J5SESS... \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) GetSession(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	session, err := h.sessionRepo.GetByID(c.Request.Context(), uc.TenantID, c.Param("session_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting session"))
		return
	}
	if session == nil {
		httputil.Error(c, apperrors.NotFound("Session", c.Param("session_id")))
		return
	}

	httputil.OK(c, session)
}

// GetSessionTurns returns the conversation history for a session. Each turn
// includes user text, agent response, STT/LLM/TTS latencies, and tool calls.
//
//	GET /v1/sessions/:session_id/turns
//
// Returns 200 with an array of SessionTurn objects.
//
// Example curl:
//
//	curl http://localhost:8097/v1/sessions/01J5SESS.../turns \
//	  -H "Authorization: Bearer $TOKEN"
//
// Example response:
//
//	[
//	  {
//	    "turn_number": 1,
//	    "user_text": "What's my order status?",
//	    "agent_text": "Let me look that up for you...",
//	    "stt_latency_ms": 120,
//	    "llm_latency_ms": 340,
//	    "tts_latency_ms": 85,
//	    "tool_calls": [{"name": "lookup_order", "duration_ms": 200}]
//	  }
//	]
func (h *HTTPHandler) GetSessionTurns(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	turns, err := h.sessionRepo.GetTurnsBySession(c.Request.Context(), uc.TenantID, c.Param("session_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting session turns"))
		return
	}

	httputil.OK(c, turns)
}

// --- Credentials ---
// Credentials store encrypted API keys and connection details for external
// services (LLM, TTS, STT, database, telephony, RAGFlow, MCP). They are
// referenced by node configurations in the agent graph and resolved at
// graph compilation time. Credential values are AES-256 encrypted at rest.

// SubmitFeedback records a satisfaction rating for a session.
//
//	POST /v1/sessions/:session_id/feedback
//
// Request body:
//
//	{"rating": 4}
//
// Rating must be 1-5. One rating per session (upserts on conflict).
func (h *HTTPHandler) SubmitFeedback(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	sessionID := c.Param("session_id")

	var req struct {
		Rating int `json:"rating" binding:"required,min=1,max=5"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput("rating must be between 1 and 5"))
		return
	}

	session, err := h.sessionRepo.GetByID(c.Request.Context(), uc.TenantID, sessionID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "looking up session"))
		return
	}
	if session == nil {
		httputil.Error(c, apperrors.NotFound("Session", sessionID))
		return
	}

	fb := &domain.SessionFeedback{
		FeedbackID: ulid.Make().String(),
		SessionID:  sessionID,
		AgentID:    session.AgentID,
		TenantID:   uc.TenantID,
		Rating:     req.Rating,
		Source:     "api",
	}

	if err := h.feedbackRepo.Upsert(c.Request.Context(), fb); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "saving feedback"))
		return
	}

	httputil.OK(c, fb)
}

// CreateCredential stores a new encrypted credential.
//
//	POST /v1/credentials
//
// Request body (CreateCredentialRequest):
//
//	{
//	  "name": "OpenAI Production",
//	  "type": "llm",
//	  "config": {
//	    "provider": "openai",
//	    "api_key": "sk-...",
//	    "model": "gpt-4o"
//	  }
//	}
//
// Supported types: "llm", "tts", "stt", "database", "telephony", "ragflow", "mcp"
//
// Returns 201 with the created credential (api_key is masked in response).
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/credentials \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"name":"OpenAI","type":"llm","config":{"provider":"openai","api_key":"sk-..."}}'
func (h *HTTPHandler) CreateCredential(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[service.CreateCredentialRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	cred, err := h.credSvc.Create(c.Request.Context(), uc.TenantID, uc.UserID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "creating credential"))
		return
	}

	httputil.Created(c, cred)
}

// ListCredentials returns all credentials for the tenant. Sensitive fields
// (api_key, password) are masked in the response.
//
//	GET /v1/credentials
//
// Example curl:
//
//	curl http://localhost:8097/v1/credentials \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) ListCredentials(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	creds, err := h.credSvc.List(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing credentials"))
		return
	}

	httputil.OK(c, creds)
}

// GetCredential returns a single credential by ID (sensitive fields masked).
//
//	GET /v1/credentials/:credential_id
//
// Example curl:
//
//	curl http://localhost:8097/v1/credentials/01J4CRED... \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) GetCredential(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	cred, err := h.credSvc.Get(c.Request.Context(), uc.TenantID, c.Param("credential_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting credential"))
		return
	}
	if cred == nil {
		httputil.Error(c, apperrors.NotFound("Credential", c.Param("credential_id")))
		return
	}

	httputil.OK(c, cred)
}

// UpdateCredential modifies a credential's name or config. To rotate an API key,
// update the config field with the new key.
//
//	PUT /v1/credentials/:credential_id
//
// Example curl (rotate API key):
//
//	curl -X PUT http://localhost:8097/v1/credentials/01J4CRED... \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"config":{"provider":"openai","api_key":"sk-new-key...","model":"gpt-4o"}}'
func (h *HTTPHandler) UpdateCredential(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[service.UpdateCredentialRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	cred, err := h.credSvc.Update(c.Request.Context(), uc.TenantID, c.Param("credential_id"), req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "updating credential"))
		return
	}

	httputil.OK(c, cred)
}

// DeleteCredential removes a credential. Agents referencing this credential
// will fail to compile until updated with a replacement.
//
//	DELETE /v1/credentials/:credential_id
//
// Returns 200 with {"credential_id": "...", "deleted": true}.
//
// Example curl:
//
//	curl -X DELETE http://localhost:8097/v1/credentials/01J4CRED... \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) DeleteCredential(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	credentialID := c.Param("credential_id")
	if err := h.credSvc.Delete(c.Request.Context(), uc.TenantID, credentialID); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting credential"))
		return
	}

	httputil.OK(c, gin.H{"credential_id": credentialID, "deleted": true})
}

// TestConnection verifies that a credential can connect to its external service.
// For LLM credentials, sends a simple completion; for database, opens a connection;
// for RAGFlow, calls the health endpoint.
//
//	POST /v1/credentials/:credential_id/test
//
// Returns 200 with test result (success/failure and latency).
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/credentials/01J4CRED.../test \
//	  -H "Authorization: Bearer $TOKEN"
func (h *HTTPHandler) TestConnection(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	result, err := h.credSvc.TestConnection(c.Request.Context(), uc.TenantID, c.Param("credential_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "testing connection"))
		return
	}

	httputil.OK(c, result)
}

// --- Templates ---
// Templates are pre-built agent graph definitions that serve as starting points.
// They are global (not tenant-scoped) and seeded via database migrations.

// ListTemplates returns all active agent templates. Used by the frontend's
// template picker to let users create agents from pre-configured graphs.
//
//	GET /v1/templates
//
// Returns 200 with an array of AgentTemplate objects (always returns [] if none exist).
//
// Example curl:
//
//	curl http://localhost:8097/v1/templates \
//	  -H "Authorization: Bearer $TOKEN"
//
// Example response:
//
//	[
//	  {
//	    "id": "01J...",
//	    "name": "IVR Voice Agent",
//	    "description": "Interactive voice response with DTMF menu",
//	    "category": "telephony",
//	    "graph_data": {"nodes": [...], "edges": [...]},
//	    "is_active": true
//	  }
//	]
func (h *HTTPHandler) ListTemplates(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	templates, err := h.templateRepo.ListActive(c.Request.Context())
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing templates"))
		return
	}

	if templates == nil {
		templates = []domain.AgentTemplate{}
	}
	httputil.OK(c, templates)
}

// --- LLM Settings ---

// ListLLMSettings returns the tenant's purpose→credential mappings.
//
//	GET /v1/settings/llm
func (h *HTTPHandler) ListLLMSettings(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	settings, err := h.settingsRepo.ListByTenant(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing LLM settings"))
		return
	}

	if settings == nil {
		settings = []domain.TenantSetting{}
	}
	httputil.OK(c, settings)
}

// SetLLMSetting maps a purpose to a credential + model.
//
//	PUT /v1/settings/llm/:purpose
func (h *HTTPHandler) SetLLMSetting(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	purpose := c.Param("purpose")
	var req struct {
		CredentialID string `json:"credential_id" binding:"required"`
		Model        string `json:"model"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput("invalid request body"))
		return
	}

	cred, err := h.credSvc.Get(c.Request.Context(), uc.TenantID, req.CredentialID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "verifying credential"))
		return
	}
	if cred == nil {
		httputil.Error(c, apperrors.NotFound("Credential", req.CredentialID))
		return
	}

	setting := &domain.TenantSetting{
		TenantID:     uc.TenantID,
		Purpose:      purpose,
		CredentialID: req.CredentialID,
		Model:        req.Model,
	}
	if err := h.settingsRepo.Upsert(c.Request.Context(), setting); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "saving LLM setting"))
		return
	}

	httputil.OK(c, setting)
}

// DeleteLLMSetting removes a purpose mapping.
//
//	DELETE /v1/settings/llm/:purpose
func (h *HTTPHandler) DeleteLLMSetting(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	purpose := c.Param("purpose")
	if err := h.settingsRepo.Delete(c.Request.Context(), uc.TenantID, purpose); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting LLM setting"))
		return
	}

	httputil.OK(c, gin.H{"deleted": true})
}

type llmProviderInfo struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	BaseURL     string   `json:"base_url"`
	RequiresKey bool     `json:"requires_key"`
	Models      []string `json:"example_models"`
}

// ListLLMProviders returns the well-known LLM providers.
//
//	GET /v1/llm/providers
func (h *HTTPHandler) ListLLMProviders(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	providers := []llmProviderInfo{
		{Name: "openai", Label: "OpenAI", BaseURL: "https://api.openai.com", RequiresKey: true, Models: []string{"gpt-4o", "gpt-4o-mini", "gpt-4-turbo", "o3-mini"}},
		{Name: "anthropic", Label: "Anthropic", BaseURL: "https://api.anthropic.com", RequiresKey: true, Models: []string{"claude-sonnet-4-5", "claude-haiku-4-5"}},
		{Name: "groq", Label: "Groq", BaseURL: "https://api.groq.com/openai", RequiresKey: true, Models: []string{"llama-3.3-70b-versatile", "mixtral-8x7b-32768"}},
		{Name: "mistral", Label: "Mistral AI", BaseURL: "https://api.mistral.ai", RequiresKey: true, Models: []string{"mistral-large-latest", "mistral-small-latest"}},
		{Name: "deepseek", Label: "DeepSeek", BaseURL: "https://api.deepseek.com", RequiresKey: true, Models: []string{"deepseek-chat", "deepseek-reasoner"}},
		{Name: "together-ai", Label: "Together AI", BaseURL: "https://api.together.xyz", RequiresKey: true, Models: []string{"meta-llama/Llama-3-70b-chat-hf"}},
		{Name: "fireworks", Label: "Fireworks AI", BaseURL: "https://api.fireworks.ai/inference", RequiresKey: true, Models: []string{"accounts/fireworks/models/llama-v3p1-70b-instruct"}},
		{Name: "openrouter", Label: "OpenRouter", BaseURL: "https://openrouter.ai/api", RequiresKey: true, Models: []string{"openai/gpt-4o", "anthropic/claude-sonnet-4-5"}},
		{Name: "perplexity", Label: "Perplexity", BaseURL: "https://api.perplexity.ai", RequiresKey: true, Models: []string{"sonar-pro", "sonar"}},
		{Name: "cohere", Label: "Cohere", BaseURL: "https://api.cohere.com/compatibility", RequiresKey: true, Models: []string{"command-r-plus", "command-r"}},
		{Name: "ollama", Label: "Ollama (Local)", BaseURL: "http://localhost:11434", RequiresKey: false, Models: []string{"llama3", "mistral", "codellama"}},
		{Name: "vllm", Label: "vLLM (Local)", BaseURL: "http://localhost:8000", RequiresKey: false, Models: []string{"meta-llama/Llama-3-8b-chat-hf"}},
		{Name: "lmstudio", Label: "LM Studio (Local)", BaseURL: "http://localhost:1234", RequiresKey: false, Models: []string{"loaded-model"}},
	}

	httputil.OK(c, providers)
}

// --- STT Settings ---

// ListSTTSettings returns STT-related purpose→credential mappings for the tenant.
func (h *HTTPHandler) ListSTTSettings(c *gin.Context) {
	h.listSettingsByPrefix(c, "stt")
}

// SetSTTSetting maps an STT purpose to a credential + model.
func (h *HTTPHandler) SetSTTSetting(c *gin.Context) {
	h.setSetting(c)
}

// DeleteSTTSetting removes an STT purpose mapping.
func (h *HTTPHandler) DeleteSTTSetting(c *gin.Context) {
	h.deleteSetting(c)
}

// ListSTTProviders returns the well-known STT providers.
func (h *HTTPHandler) ListSTTProviders(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	providers := []providerInfo{
		{Name: "deepgram", Label: "Deepgram", BaseURL: "https://api.deepgram.com", RequiresKey: true, Models: []string{"nova-2", "nova-2-general", "nova-2-meeting"}},
		{Name: "google", Label: "Google Speech-to-Text", BaseURL: "https://speech.googleapis.com", RequiresKey: true, Models: []string{"latest_long", "latest_short", "chirp"}},
		{Name: "azure", Label: "Azure Cognitive Services", BaseURL: "https://<region>.stt.speech.microsoft.com", RequiresKey: true, Models: []string{"en-US", "hi-IN"}},
		{Name: "aws", Label: "AWS Transcribe", BaseURL: "https://transcribe.<region>.amazonaws.com", RequiresKey: true, Models: []string{"default"}},
		{Name: "assemblyai", Label: "AssemblyAI", BaseURL: "https://api.assemblyai.com", RequiresKey: true, Models: []string{"best", "nano"}},
		{Name: "sarvam", Label: "Sarvam AI", BaseURL: "https://api.sarvam.ai", RequiresKey: true, Models: []string{"saarika:v2"}},
		{Name: "speechmatics", Label: "Speechmatics", BaseURL: "https://asr.api.speechmatics.com", RequiresKey: true, Models: []string{"enhanced", "standard"}},
		{Name: "openai", Label: "OpenAI Whisper", BaseURL: "https://api.openai.com", RequiresKey: true, Models: []string{"whisper-1"}},
		{Name: "whisper", Label: "Local Whisper", BaseURL: "http://whisper:8000", RequiresKey: false, Models: []string{"large-v3", "medium", "small"}},
		{Name: "whispercpp", Label: "Whisper.cpp (Local)", BaseURL: "http://whispercpp:8080", RequiresKey: false, Models: []string{"ggml-large-v3"}},
	}

	httputil.OK(c, providers)
}

// --- TTS Settings ---

// ListTTSSettings returns TTS-related purpose→credential mappings for the tenant.
func (h *HTTPHandler) ListTTSSettings(c *gin.Context) {
	h.listSettingsByPrefix(c, "tts")
}

// SetTTSSetting maps a TTS purpose to a credential + model.
func (h *HTTPHandler) SetTTSSetting(c *gin.Context) {
	h.setSetting(c)
}

// DeleteTTSSetting removes a TTS purpose mapping.
func (h *HTTPHandler) DeleteTTSSetting(c *gin.Context) {
	h.deleteSetting(c)
}

// ListTTSProviders returns the well-known TTS providers.
func (h *HTTPHandler) ListTTSProviders(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	providers := []providerInfo{
		{Name: "openai", Label: "OpenAI TTS", BaseURL: "https://api.openai.com", RequiresKey: true, Models: []string{"tts-1", "tts-1-hd"}},
		{Name: "elevenlabs", Label: "ElevenLabs", BaseURL: "https://api.elevenlabs.io", RequiresKey: true, Models: []string{"eleven_multilingual_v2", "eleven_turbo_v2_5"}},
		{Name: "deepgram", Label: "Deepgram Aura", BaseURL: "https://api.deepgram.com", RequiresKey: true, Models: []string{"aura-asteria-en", "aura-luna-en"}},
		{Name: "google", Label: "Google Cloud TTS", BaseURL: "https://texttospeech.googleapis.com", RequiresKey: true, Models: []string{"en-US-Studio-O", "en-US-Neural2-A"}},
		{Name: "aws-polly", Label: "AWS Polly", BaseURL: "https://polly.<region>.amazonaws.com", RequiresKey: true, Models: []string{"neural", "standard"}},
		{Name: "huggingface", Label: "HuggingFace", BaseURL: "https://api-inference.huggingface.co", RequiresKey: true, Models: []string{"facebook/mms-tts-eng"}},
		{Name: "piper", Label: "Piper (Local)", BaseURL: "http://piper:5000", RequiresKey: false, Models: []string{"en_US-lessac-medium", "en_US-amy-medium"}},
	}

	httputil.OK(c, providers)
}

// --- Diarization Settings ---

// ListDiarizationSettings returns diarization purpose→credential mappings.
func (h *HTTPHandler) ListDiarizationSettings(c *gin.Context) {
	h.listSettingsByPrefix(c, "diarization")
}

// SetDiarizationSetting maps a diarization purpose to a credential.
func (h *HTTPHandler) SetDiarizationSetting(c *gin.Context) {
	h.setSetting(c)
}

// DeleteDiarizationSetting removes a diarization purpose mapping.
func (h *HTTPHandler) DeleteDiarizationSetting(c *gin.Context) {
	h.deleteSetting(c)
}

// ListDiarizationProviders returns the well-known diarization providers.
func (h *HTTPHandler) ListDiarizationProviders(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	providers := []providerInfo{
		{Name: "pyannote", Label: "Pyannote (Local)", BaseURL: "http://pyannote:8089", RequiresKey: false, Models: []string{"pyannote/speaker-diarization-3.1"}},
		{Name: "deepgram", Label: "Deepgram", BaseURL: "https://api.deepgram.com", RequiresKey: true, Models: []string{"nova-2"}},
		{Name: "google", Label: "Google Speech", BaseURL: "https://speech.googleapis.com", RequiresKey: true, Models: []string{"latest_long"}},
		{Name: "azure", Label: "Azure Cognitive", BaseURL: "https://<region>.stt.speech.microsoft.com", RequiresKey: true, Models: []string{"conversation"}},
		{Name: "aws", Label: "AWS Transcribe", BaseURL: "https://transcribe.<region>.amazonaws.com", RequiresKey: true, Models: []string{"default"}},
		{Name: "assemblyai", Label: "AssemblyAI", BaseURL: "https://api.assemblyai.com", RequiresKey: true, Models: []string{"best"}},
		{Name: "speechmatics", Label: "Speechmatics", BaseURL: "https://asr.api.speechmatics.com", RequiresKey: true, Models: []string{"enhanced"}},
	}

	httputil.OK(c, providers)
}

// --- Shared settings helpers ---

type providerInfo struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	BaseURL     string   `json:"base_url"`
	RequiresKey bool     `json:"requires_key"`
	Models      []string `json:"example_models"`
}

func (h *HTTPHandler) listSettingsByPrefix(c *gin.Context, prefix string) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	all, err := h.settingsRepo.ListByTenant(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing settings"))
		return
	}

	var filtered []domain.TenantSetting
	for _, s := range all {
		if s.Purpose == prefix || len(s.Purpose) > len(prefix) && s.Purpose[:len(prefix)+1] == prefix+"-" {
			filtered = append(filtered, s)
		}
	}
	if filtered == nil {
		filtered = []domain.TenantSetting{}
	}
	httputil.OK(c, filtered)
}

func (h *HTTPHandler) setSetting(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	purpose := c.Param("purpose")
	var req struct {
		CredentialID string `json:"credential_id" binding:"required"`
		Model        string `json:"model"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput("invalid request body"))
		return
	}

	cred, err := h.credSvc.Get(c.Request.Context(), uc.TenantID, req.CredentialID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "verifying credential"))
		return
	}
	if cred == nil {
		httputil.Error(c, apperrors.NotFound("Credential", req.CredentialID))
		return
	}

	setting := &domain.TenantSetting{
		TenantID:     uc.TenantID,
		Purpose:      purpose,
		CredentialID: req.CredentialID,
		Model:        req.Model,
	}
	if err := h.settingsRepo.Upsert(c.Request.Context(), setting); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "saving setting"))
		return
	}

	httputil.OK(c, setting)
}

func (h *HTTPHandler) deleteSetting(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	purpose := c.Param("purpose")
	if err := h.settingsRepo.Delete(c.Request.Context(), uc.TenantID, purpose); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting setting"))
		return
	}

	httputil.OK(c, gin.H{"deleted": true})
}
