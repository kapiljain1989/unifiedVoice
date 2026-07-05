package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

// SIPRouteHandler provides CRUD endpoints for managing SIP routes. A SIP route
// maps a phone number to an agent, so that inbound calls on that number are
// handled by the specified agent's graph. Routes are tenant-scoped.
//
// All endpoints require JWT authentication via the auth middleware.
//
// Example: assign phone number +18005559876 to agent "support-bot":
//
//	POST /v1/sip/routes
//	{
//	  "credential_id": "01J4CRED...",
//	  "agent_id": "01J4AGENT...",
//	  "phone_number": "+18005559876",
//	  "description": "Main support line",
//	  "max_concurrent": 10
//	}
//
// Response (201 Created):
//
//	{
//	  "id": "01J5ROUTE...",
//	  "tenant_id": "tenant_acme",
//	  "credential_id": "01J4CRED...",
//	  "agent_id": "01J4AGENT...",
//	  "phone_number": "+18005559876",
//	  "description": "Main support line",
//	  "active": true,
//	  "max_concurrent": 10,
//	  "created_by": "user_123",
//	  "created_at": "2024-07-04T10:00:00Z",
//	  "updated_at": "2024-07-04T10:00:00Z"
//	}
type SIPRouteHandler struct {
	sipSvc service.SIPService
}

// NewSIPRouteHandler creates a handler for SIP route management.
//
// Example (from cmd/server/main.go):
//
//	sipRouteHandler := handler.NewSIPRouteHandler(sipSvc)
//	sipRouteHandler.RegisterRoutes(v1AuthGroup)
func NewSIPRouteHandler(sipSvc service.SIPService) *SIPRouteHandler {
	return &SIPRouteHandler{sipSvc: sipSvc}
}

// RegisterRoutes mounts SIP route CRUD endpoints under the given router group.
// The router group should already have JWT auth middleware applied.
//
// Routes:
//
//	POST   /sip/routes      — Create a new phone-to-agent route
//	GET    /sip/routes      — List all routes for the tenant
//	GET    /sip/routes/:id  — Get a specific route by ID
//	PUT    /sip/routes/:id  — Update route fields (partial update via pointer fields)
//	DELETE /sip/routes/:id  — Delete a route
func (h *SIPRouteHandler) RegisterRoutes(rg *gin.RouterGroup) {
	sip := rg.Group("/sip")
	{
		sip.POST("/routes", h.CreateRoute)
		sip.GET("/routes", h.ListRoutes)
		sip.GET("/routes/:id", h.GetRoute)
		sip.PUT("/routes/:id", h.UpdateRoute)
		sip.DELETE("/routes/:id", h.DeleteRoute)
	}
}

// CreateRoute creates a new phone-number-to-agent mapping.
//
//	POST /v1/sip/routes
//
// Request body (CreateRouteRequest):
//
//	{
//	  "credential_id": "01J4CRED...",    // Twilio credential (required)
//	  "agent_id": "01J4AGENT...",        // Agent to handle calls (required)
//	  "phone_number": "+18005559876",    // E.164 format (required)
//	  "description": "Main support line",
//	  "max_concurrent": 10               // Max simultaneous calls on this number
//	}
//
// Returns 201 with the created SIPRoute.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/sip/routes \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"credential_id":"01J4C...","agent_id":"01J4A...","phone_number":"+18005559876"}'
func (h *SIPRouteHandler) CreateRoute(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	var req service.CreateRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput("invalid request: "+err.Error()))
		return
	}

	route, err := h.sipSvc.CreateRoute(c.Request.Context(), uc.TenantID, uc.UserID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "creating sip route"))
		return
	}

	httputil.Created(c, route)
}

// ListRoutes returns all SIP routes for the authenticated user's tenant.
//
//	GET /v1/sip/routes
//
// Returns 200 with an array of SIPRoute objects.
//
// Example curl:
//
//	curl http://localhost:8097/v1/sip/routes \
//	  -H "Authorization: Bearer $TOKEN"
//
// Example response:
//
//	[
//	  {
//	    "id": "01J5ROUTE...",
//	    "phone_number": "+18005559876",
//	    "agent_id": "01J4AGENT...",
//	    "active": true,
//	    "max_concurrent": 10,
//	    ...
//	  }
//	]
func (h *SIPRouteHandler) ListRoutes(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	routes, err := h.sipSvc.ListRoutes(c.Request.Context(), uc.TenantID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing sip routes"))
		return
	}

	httputil.OK(c, routes)
}

// GetRoute returns a single SIP route by ID.
//
//	GET /v1/sip/routes/:id
//
// Returns 200 with the SIPRoute, or 404 if not found.
//
// Example curl:
//
//	curl http://localhost:8097/v1/sip/routes/01J5ROUTE... \
//	  -H "Authorization: Bearer $TOKEN"
func (h *SIPRouteHandler) GetRoute(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	route, err := h.sipSvc.GetRoute(c.Request.Context(), uc.TenantID, c.Param("id"))
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting sip route"))
		return
	}
	if route == nil {
		httputil.Error(c, apperrors.NotFound("SIPRoute", c.Param("id")))
		return
	}

	httputil.OK(c, route)
}

// UpdateRoute partially updates a SIP route. Only non-nil fields in the request
// body are applied (pointer-based partial update pattern).
//
//	PUT /v1/sip/routes/:id
//
// Request body (UpdateRouteRequest — all fields optional):
//
//	{
//	  "agent_id": "01J4NEW...",          // Reassign to a different agent
//	  "active": false,                   // Disable the route without deleting
//	  "max_concurrent": 20               // Increase capacity
//	}
//
// Returns 200 with the updated SIPRoute.
//
// Example curl (disable a route):
//
//	curl -X PUT http://localhost:8097/v1/sip/routes/01J5ROUTE... \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"active": false}'
func (h *SIPRouteHandler) UpdateRoute(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	var req service.UpdateRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, apperrors.InvalidInput("invalid request: "+err.Error()))
		return
	}

	route, err := h.sipSvc.UpdateRoute(c.Request.Context(), uc.TenantID, c.Param("id"), req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "updating sip route"))
		return
	}

	httputil.OK(c, route)
}

// DeleteRoute permanently removes a SIP route. Inbound calls to the phone number
// will no longer be routed to an agent (Twilio will get a "not configured" response).
//
//	DELETE /v1/sip/routes/:id
//
// Returns 200 with {"deleted": true}.
//
// Example curl:
//
//	curl -X DELETE http://localhost:8097/v1/sip/routes/01J5ROUTE... \
//	  -H "Authorization: Bearer $TOKEN"
func (h *SIPRouteHandler) DeleteRoute(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	if err := h.sipSvc.DeleteRoute(c.Request.Context(), uc.TenantID, c.Param("id")); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting sip route"))
		return
	}

	httputil.OK(c, gin.H{"deleted": true})
}
