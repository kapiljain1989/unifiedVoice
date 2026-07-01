package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

type SIPRouteHandler struct {
	sipSvc service.SIPService
}

func NewSIPRouteHandler(sipSvc service.SIPService) *SIPRouteHandler {
	return &SIPRouteHandler{sipSvc: sipSvc}
}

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
