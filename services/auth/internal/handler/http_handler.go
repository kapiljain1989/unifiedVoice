package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/auth/internal/service"
)

// HTTPHandler handles REST API requests.
// Depends on service interfaces (Dependency Inversion), not concrete implementations.
type HTTPHandler struct {
	authService   service.AuthService
	userService   service.UserService
	apiKeyService service.APIKeyService
}

func NewHTTPHandler(authService service.AuthService, userService service.UserService, apiKeyService service.APIKeyService) *HTTPHandler {
	return &HTTPHandler{
		authService:   authService,
		userService:   userService,
		apiKeyService: apiKeyService,
	}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, jwtValidator auth.TokenValidator, apiKeyValidators ...auth.APIKeyValidator) {
	v1 := r.Group("/v1")
	{
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", h.Register)
			authGroup.POST("/login", h.Login)
			authGroup.POST("/refresh", h.Refresh)
		}

		protected := v1.Group("")
		protected.Use(auth.GinMiddleware(jwtValidator, apiKeyValidators...))
		{
			protected.POST("/auth/logout", h.Logout)
			protected.GET("/users/me", h.GetProfile)
			protected.PUT("/users/me", h.UpdateProfile)

			// API key management
			protected.POST("/api-keys", auth.RequirePermission("api_key:manage"), h.CreateAPIKey)
			protected.GET("/api-keys", h.ListAPIKeys)
			protected.DELETE("/api-keys/:key_id", auth.RequirePermission("api_key:manage"), h.RevokeAPIKey)
		}
	}
}

func (h *HTTPHandler) Register(c *gin.Context) {
	req, err := httputil.BindAndValidate[service.RegisterRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	resp, err := h.authService.Register(c.Request.Context(), req)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.Created(c, gin.H{
		"user_id": resp.User.UserID,
		"email":   resp.User.Email,
		"full_name": resp.User.FullName,
		"organization": gin.H{
			"org_id":    resp.Organization.OrgID,
			"name":      resp.Organization.Name,
			"tenant_id": resp.Organization.TenantID,
		},
		"role":       "owner",
		"created_at": resp.User.CreatedAt,
	})
}

func (h *HTTPHandler) Login(c *gin.Context) {
	req, err := httputil.BindAndValidate[service.LoginRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.authService.Login(c.Request.Context(), req, ipAddress, userAgent)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{
		"access_token":  resp.TokenPair.AccessToken,
		"refresh_token": resp.TokenPair.RefreshToken,
		"token_type":    resp.TokenPair.TokenType,
		"expires_in":    resp.TokenPair.ExpiresIn,
		"user": gin.H{
			"user_id":   resp.User.UserID,
			"email":     resp.User.Email,
			"full_name": resp.User.FullName,
		},
	})
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type updateProfileRequest struct {
	FullName string `json:"full_name" binding:"required"`
}

func (h *HTTPHandler) Refresh(c *gin.Context) {
	req, err := httputil.BindAndValidate[refreshRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	tokenPair, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
	})
}

func (h *HTTPHandler) Logout(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	if err := h.authService.Logout(c.Request.Context(), uc.UserID); err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{"revoked": true})
}

func (h *HTTPHandler) GetProfile(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	user, err := h.userService.GetProfile(c.Request.Context(), uc.UserID)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{
		"user_id":   user.UserID,
		"email":     user.Email,
		"full_name": user.FullName,
		"status":    user.Status,
	})
}

func (h *HTTPHandler) UpdateProfile(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	req, err := httputil.BindAndValidate[updateProfileRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	if err := h.userService.UpdateProfile(c.Request.Context(), uc.UserID, req.FullName); err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{"updated": true})
}

type createAPIKeyRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *HTTPHandler) CreateAPIKey(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	req, err := httputil.BindAndValidate[createAPIKeyRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	apiKey, rawKey, err := h.apiKeyService.CreateAPIKey(
		c.Request.Context(), uc.UserID, uc.OrgID, uc.TenantID, req.Name,
	)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.Created(c, gin.H{
		"key_id":     apiKey.KeyID,
		"name":       apiKey.Name,
		"key_prefix": apiKey.KeyPrefix,
		"key":        rawKey,
		"created_at": apiKey.CreatedAt,
	})
}

func (h *HTTPHandler) ListAPIKeys(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	keys, err := h.apiKeyService.ListAPIKeys(c.Request.Context(), uc.UserID)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	// Omit the key hash from the response
	var keyResponses []gin.H
	for _, key := range keys {
		keyResponses = append(keyResponses, gin.H{
			"key_id":       key.KeyID,
			"name":         key.Name,
			"key_prefix":   key.KeyPrefix,
			"last_used_at": key.LastUsedAt,
			"expires_at":   key.ExpiresAt,
			"revoked_at":   key.RevokedAt,
			"created_at":   key.CreatedAt,
		})
	}

	httputil.OK(c, gin.H{"api_keys": keyResponses})
}

func (h *HTTPHandler) RevokeAPIKey(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	keyID := c.Param("key_id")
	if keyID == "" {
		httputil.Error(c, apperrors.InvalidInput("key_id is required"))
		return
	}

	if err := h.apiKeyService.RevokeAPIKey(c.Request.Context(), keyID); err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{"revoked": true})
}
