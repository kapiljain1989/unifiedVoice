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
	authService service.AuthService
	userService service.UserService
}

func NewHTTPHandler(authService service.AuthService, userService service.UserService) *HTTPHandler {
	return &HTTPHandler{
		authService: authService,
		userService: userService,
	}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1")
	{
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", h.Register)
			authGroup.POST("/login", h.Login)
			authGroup.POST("/refresh", h.Refresh)
		}

		protected := v1.Group("")
		protected.Use(auth.GinMiddleware(validator))
		{
			protected.POST("/auth/logout", h.Logout)
			protected.GET("/users/me", h.GetProfile)
			protected.PUT("/users/me", h.UpdateProfile)
		}
	}
}

func (h *HTTPHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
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
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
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

func (h *HTTPHandler) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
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

	var req struct {
		FullName string `json:"full_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, err)
		return
	}

	if err := h.userService.UpdateProfile(c.Request.Context(), uc.UserID, req.FullName); err != nil {
		httputil.Error(c, err)
		return
	}

	httputil.OK(c, gin.H{"updated": true})
}
