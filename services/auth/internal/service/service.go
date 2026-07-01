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
	MFACode  string `json:"mfa_code,omitempty"`
}

type LoginResponse struct {
	TokenPair   *domain.TokenPair `json:"token_pair,omitempty"`
	User        *domain.User      `json:"user,omitempty"`
	MFARequired bool              `json:"mfa_required,omitempty"`
}

type MFASetupResponse struct {
	Secret         string `json:"secret"`
	ProvisioningURL string `json:"provisioning_url"`
}

type MFAService interface {
	SetupMFA(ctx context.Context, userID string) (*MFASetupResponse, error)
	VerifyAndEnableMFA(ctx context.Context, userID, code string) error
	DisableMFA(ctx context.Context, userID, code string) error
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
	ListAllTenants(ctx context.Context) ([]TenantInfo, error)
}

type TenantInfo struct {
	TenantID    string `json:"tenant_id"`
	OrgName     string `json:"org_name"`
	Plan        string `json:"plan"`
	MemberCount int    `json:"member_count"`
}

// APIKeyService defines API key management operations.
type APIKeyService interface {
	CreateAPIKey(ctx context.Context, userID, orgID, tenantID, name string) (*domain.APIKey, string, error)
	ListAPIKeys(ctx context.Context, userID string) ([]domain.APIKey, error)
	RevokeAPIKey(ctx context.Context, keyID string) error
}

type MemberResponse struct {
	UserID   string `json:"user_id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	JoinedAt string `json:"joined_at"`
}

// OrgMemberService defines org member management operations.
type OrgMemberService interface {
	InviteMember(ctx context.Context, orgID, email, role string) (*MemberResponse, error)
	ListMembers(ctx context.Context, orgID string) ([]MemberResponse, error)
	UpdateMemberRole(ctx context.Context, orgID, targetUserID, role string) error
	RemoveMember(ctx context.Context, orgID, targetUserID string) error
}
