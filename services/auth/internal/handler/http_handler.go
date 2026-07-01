package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/audit"
	"github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/cache"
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
	memberService service.OrgMemberService
	mfaService    service.MFAService
	auditLogger   *audit.Logger
	redisCache    *cache.Cache
}

func NewHTTPHandler(authService service.AuthService, userService service.UserService, apiKeyService service.APIKeyService, memberService service.OrgMemberService, mfaService service.MFAService, auditLogger *audit.Logger, redisCache *cache.Cache) *HTTPHandler {
	return &HTTPHandler{
		authService:   authService,
		userService:   userService,
		apiKeyService: apiKeyService,
		memberService: memberService,
		mfaService:    mfaService,
		auditLogger:   auditLogger,
		redisCache:    redisCache,
	}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, jwtValidator auth.TokenValidator, apiKeyValidators ...auth.APIKeyValidator) {
	v1 := r.Group("/v1")
	{
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", httputil.IPRateLimitMiddleware(h.redisCache, 5, time.Minute), h.Register)
			authGroup.POST("/login", httputil.IPRateLimitMiddleware(h.redisCache, 10, time.Minute), h.Login)
			authGroup.POST("/refresh", httputil.IPRateLimitMiddleware(h.redisCache, 20, time.Minute), h.Refresh)
		}

		protected := v1.Group("")
		protected.Use(auth.GinMiddleware(jwtValidator, apiKeyValidators...))
		protected.Use(httputil.RateLimitMiddleware(h.redisCache, 100, time.Minute))
		{
			protected.POST("/auth/logout", h.Logout)
			protected.GET("/users/me", h.GetProfile)
			protected.PUT("/users/me", h.UpdateProfile)

			// API key management
			protected.POST("/api-keys", auth.RequirePermission("api_key:manage"), h.CreateAPIKey)
			protected.GET("/api-keys", h.ListAPIKeys)
			protected.DELETE("/api-keys/:key_id", auth.RequirePermission("api_key:manage"), h.RevokeAPIKey)

			// MFA management
			mfa := protected.Group("/mfa")
			{
				mfa.POST("/setup", h.SetupMFA)
				mfa.POST("/verify", h.VerifyMFA)
				mfa.POST("/disable", h.DisableMFA)
			}

			// Org member management
			members := protected.Group("/members")
			{
				members.POST("", auth.RequirePermission("org:invite"), h.InviteMember)
				members.GET("", h.ListMembers)
				members.PUT("/:user_id/role", auth.RequirePermission("org:manage"), h.UpdateMemberRole)
				members.DELETE("/:user_id", auth.RequirePermission("org:manage"), h.RemoveMember)
			}
		}
	}

	internal := r.Group("/internal/v1/auth")
	{
		internal.GET("/tenants", h.ListTenantsInternal)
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

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    resp.User.UserID,
			TenantID:  resp.Organization.TenantID,
			Action:    audit.ActionRegister,
			Resource:  "user:" + resp.User.UserID,
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
			Details:   map[string]any{"email": resp.User.Email},
		})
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
		if h.auditLogger != nil {
			h.auditLogger.Log(c.Request.Context(), audit.Event{
				Action:    audit.ActionLoginFailed,
				Resource:  "auth",
				IPAddress: ipAddress,
				UserAgent: userAgent,
				Details:   map[string]any{"email": req.Email},
			})
		}
		httputil.Error(c, err)
		return
	}

	if resp.MFARequired {
		httputil.OK(c, gin.H{"mfa_required": true})
		return
	}

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    resp.User.UserID,
			Action:    audit.ActionLogin,
			Resource:  "auth",
			IPAddress: ipAddress,
			UserAgent: userAgent,
		})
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

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionLogout,
			Resource:  "auth",
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
		})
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

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionAPIKeyCreate,
			Resource:  "api_key:" + apiKey.KeyID,
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
			Details:   map[string]any{"name": req.Name},
		})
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
	uc, ok := auth.FromGinContext(c)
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

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionAPIKeyRevoke,
			Resource:  "api_key:" + keyID,
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
		})
	}

	httputil.OK(c, gin.H{"revoked": true})
}

type inviteMemberRequest struct {
	Email string `json:"email" binding:"required,email"`
	Role  string `json:"role" binding:"required"`
}

type updateRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

func (h *HTTPHandler) InviteMember(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	req, err := httputil.BindAndValidate[inviteMemberRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	member, err := h.memberService.InviteMember(c.Request.Context(), uc.OrgID, req.Email, req.Role)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionUserCreate,
			Resource:  "member",
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
			Details:   map[string]any{"email": req.Email, "role": req.Role},
		})
	}

	httputil.Created(c, member)
}

func (h *HTTPHandler) ListMembers(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	members, err := h.memberService.ListMembers(c.Request.Context(), uc.OrgID)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{"members": members})
}

func (h *HTTPHandler) UpdateMemberRole(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	targetUserID := c.Param("user_id")
	if targetUserID == "" {
		httputil.Error(c, apperrors.InvalidInput("user_id is required"))
		return
	}

	req, err := httputil.BindAndValidate[updateRoleRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	if err := h.memberService.UpdateMemberRole(c.Request.Context(), uc.OrgID, targetUserID, req.Role); err != nil {
		httputil.Error(c, err)
		return
	}

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionRoleChange,
			Resource:  "member:" + targetUserID,
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
			Details:   map[string]any{"new_role": req.Role},
		})
	}

	httputil.OK(c, gin.H{"updated": true})
}

func (h *HTTPHandler) RemoveMember(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	targetUserID := c.Param("user_id")
	if targetUserID == "" {
		httputil.Error(c, apperrors.InvalidInput("user_id is required"))
		return
	}

	if err := h.memberService.RemoveMember(c.Request.Context(), uc.OrgID, targetUserID); err != nil {
		httputil.Error(c, err)
		return
	}

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionUserDelete,
			Resource:  "member:" + targetUserID,
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
		})
	}

	httputil.OK(c, gin.H{"removed": true})
}

type mfaCodeRequest struct {
	Code string `json:"code" binding:"required"`
}

func (h *HTTPHandler) SetupMFA(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	resp, err := h.mfaService.SetupMFA(c.Request.Context(), uc.UserID)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionMFASetup,
			Resource:  "user:" + uc.UserID,
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
		})
	}

	httputil.OK(c, gin.H{
		"secret":           resp.Secret,
		"provisioning_url": resp.ProvisioningURL,
	})
}

func (h *HTTPHandler) VerifyMFA(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	req, err := httputil.BindAndValidate[mfaCodeRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	if err := h.mfaService.VerifyAndEnableMFA(c.Request.Context(), uc.UserID, req.Code); err != nil {
		httputil.Error(c, err)
		return
	}

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionMFAEnabled,
			Resource:  "user:" + uc.UserID,
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
		})
	}

	httputil.OK(c, gin.H{"mfa_enabled": true})
}

func (h *HTTPHandler) DisableMFA(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("no user context"))
		return
	}

	req, err := httputil.BindAndValidate[mfaCodeRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	if err := h.mfaService.DisableMFA(c.Request.Context(), uc.UserID, req.Code); err != nil {
		httputil.Error(c, err)
		return
	}

	if h.auditLogger != nil {
		h.auditLogger.Log(c.Request.Context(), audit.Event{
			UserID:    uc.UserID,
			TenantID:  uc.TenantID,
			Action:    audit.ActionMFADisabled,
			Resource:  "user:" + uc.UserID,
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
		})
	}

	httputil.OK(c, gin.H{"mfa_disabled": true})
}

func (h *HTTPHandler) ListTenantsInternal(c *gin.Context) {
	tenants, err := h.userService.ListAllTenants(c.Request.Context())
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list tenants"))
		return
	}

	httputil.OK(c, gin.H{"tenants": tenants})
}
