package service

import (
	"context"

	"github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/services/auth/internal/domain"
)

type RegisterRequest struct {
	Email            string `json:"email" binding:"required,email"`
	Password         string `json:"password" binding:"required,min=8"`
	FullName         string `json:"full_name" binding:"required"`
	OrganizationName string `json:"organization_name" binding:"required"`
}

type RegisterResponse struct {
	User         *domain.User         `json:"user"`
	Organization *domain.Organization `json:"organization"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	TokenPair *domain.TokenPair `json:"token_pair"`
	User      *domain.User      `json:"user"`
}

// AuthService defines authentication business logic.
// Handlers depend on this interface (Dependency Inversion), not the concrete implementation.
type AuthService interface {
	Register(ctx context.Context, req RegisterRequest) (*RegisterResponse, error)
	Login(ctx context.Context, req LoginRequest, ipAddress, userAgent string) (*LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*domain.TokenPair, error)
	Logout(ctx context.Context, userID string) error
	ValidateToken(ctx context.Context, token string) (*auth.UserContext, error)
}

// UserService defines user profile operations.
type UserService interface {
	GetProfile(ctx context.Context, userID string) (*domain.User, error)
	UpdateProfile(ctx context.Context, userID, fullName string) error
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
}

// APIKeyService defines API key management operations.
type APIKeyService interface {
	CreateAPIKey(ctx context.Context, userID, orgID, tenantID, name string) (*domain.APIKey, string, error)
	ListAPIKeys(ctx context.Context, userID string) ([]domain.APIKey, error)
	RevokeAPIKey(ctx context.Context, keyID string) error
}
