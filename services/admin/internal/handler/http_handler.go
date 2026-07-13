package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/admin/internal/domain"
	"github.com/unifiedvoice/services/admin/internal/service"
)

type HTTPHandler struct {
	adminSvc service.AdminService
}

func NewHTTPHandler(adminSvc service.AdminService) *HTTPHandler {
	return &HTTPHandler{adminSvc: adminSvc}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1/admin")
	v1.Use(auth.GinMiddleware(validator))
	v1.Use(auth.RequireRole("super_admin", "owner"))
	{
		v1.GET("/health", h.GetHealth)
		v1.GET("/tenants", h.ListTenants)

		v1.GET("/flags", h.ListFlags)
		v1.POST("/flags", h.CreateFlag)
		v1.PUT("/flags/:id", h.UpdateFlag)
		v1.DELETE("/flags/:id", h.DeleteFlag)

		v1.GET("/config", h.ListConfigs)
		v1.PUT("/config/:key", h.UpdateConfig)
	}

	internal := r.Group("/internal/v1/admin")
	{
		internal.GET("/flags/:key", h.GetFlagByKey)
	}
}

func (h *HTTPHandler) GetHealth(c *gin.Context) {
	health, err := h.adminSvc.GetServiceHealth(c.Request.Context())
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get service health"))
		return
	}

	httputil.OK(c, gin.H{"services": health})
}

func (h *HTTPHandler) ListTenants(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("invalid token"))
		return
	}

	tenants, err := h.adminSvc.ListTenants(c.Request.Context())
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list tenants"))
		return
	}

	if !uc.HasRole("super_admin") {
		var filtered []domain.TenantInfo
		for _, t := range tenants {
			if t.TenantID == uc.TenantID {
				filtered = append(filtered, t)
			}
		}
		tenants = filtered
	}

	httputil.OK(c, gin.H{"tenants": tenants})
}

func (h *HTTPHandler) ListFlags(c *gin.Context) {
	flags, err := h.adminSvc.ListFlags(c.Request.Context())
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list flags"))
		return
	}

	httputil.OK(c, gin.H{"flags": flags})
}

func (h *HTTPHandler) CreateFlag(c *gin.Context) {
	req, err := httputil.BindAndValidate[service.CreateFlagRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	flag, err := h.adminSvc.CreateFlag(c.Request.Context(), req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to create flag"))
		return
	}

	httputil.Created(c, flag)
}

func (h *HTTPHandler) UpdateFlag(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httputil.Error(c, apperrors.InvalidInput("id is required"))
		return
	}

	req, err := httputil.BindAndValidate[service.UpdateFlagRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	flag, err := h.adminSvc.UpdateFlag(c.Request.Context(), id, req)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, flag)
}

func (h *HTTPHandler) DeleteFlag(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httputil.Error(c, apperrors.InvalidInput("id is required"))
		return
	}

	if err := h.adminSvc.DeleteFlag(c.Request.Context(), id); err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{"deleted": true})
}

func (h *HTTPHandler) ListConfigs(c *gin.Context) {
	configs, err := h.adminSvc.ListConfigs(c.Request.Context())
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list configs"))
		return
	}

	httputil.OK(c, gin.H{"configs": configs})
}

func (h *HTTPHandler) UpdateConfig(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		httputil.Error(c, apperrors.InvalidInput("key is required"))
		return
	}

	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[service.UpdateConfigRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	cfg, err := h.adminSvc.UpdateConfig(c.Request.Context(), key, req, uc.UserID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to update config"))
		return
	}

	httputil.OK(c, cfg)
}

func (h *HTTPHandler) GetFlagByKey(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		httputil.Error(c, apperrors.InvalidInput("key is required"))
		return
	}

	flag, err := h.adminSvc.GetFlagByKey(c.Request.Context(), key)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{"key": flag.Key, "enabled": flag.Enabled})
}
