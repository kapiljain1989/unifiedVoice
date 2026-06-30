package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

type HTTPHandler struct {
	agentSvc     service.AgentService
	credSvc      service.CredentialService
	sessionRepo  repository.SessionRepo
	templateRepo repository.TemplateRepo
}

func NewHTTPHandler(
	agentSvc service.AgentService,
	credSvc service.CredentialService,
	sessionRepo repository.SessionRepo,
	templateRepo repository.TemplateRepo,
) *HTTPHandler {
	return &HTTPHandler{
		agentSvc:     agentSvc,
		credSvc:      credSvc,
		sessionRepo:  sessionRepo,
		templateRepo: templateRepo,
	}
}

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

		v1.POST("/credentials", h.CreateCredential)
		v1.GET("/credentials", h.ListCredentials)
		v1.GET("/credentials/:credential_id", h.GetCredential)
		v1.PUT("/credentials/:credential_id", h.UpdateCredential)
		v1.DELETE("/credentials/:credential_id", h.DeleteCredential)
		v1.POST("/credentials/:credential_id/test", h.TestConnection)

		v1.GET("/templates", h.ListTemplates)
	}
}

// --- Agent CRUD ---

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

type DeployRequest struct {
	Version int `json:"version" binding:"required,min=1"`
}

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

type ValidateRequest struct {
	GraphData domain.GraphDefinition `json:"graph_data" binding:"required"`
}

type ValidationResult struct {
	IsValid bool                    `json:"is_valid"`
	Errors  []domain.ValidationError `json:"errors"`
}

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

type RollbackRequest struct {
	Version int `json:"version" binding:"required,min=1"`
}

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

func (h *HTTPHandler) GetAgentAnalytics(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	from := c.DefaultQuery("from", "2000-01-01")
	to := c.DefaultQuery("to", "2100-01-01")

	analytics, err := h.sessionRepo.GetAnalytics(c.Request.Context(), c.Param("agent_id"), from, to)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting agent analytics"))
		return
	}

	httputil.OK(c, analytics)
}

// --- Sessions ---

func (h *HTTPHandler) ListSessions(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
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

	sessions, total, err := h.sessionRepo.ListByAgent(c.Request.Context(), c.Param("agent_id"), filter)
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

func (h *HTTPHandler) GetSession(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	session, err := h.sessionRepo.GetByID(c.Request.Context(), c.Param("session_id"))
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

func (h *HTTPHandler) GetSessionTurns(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	turns, err := h.sessionRepo.GetTurnsBySession(c.Request.Context(), c.Param("session_id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting session turns"))
		return
	}

	httputil.OK(c, turns)
}

// --- Credentials ---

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
