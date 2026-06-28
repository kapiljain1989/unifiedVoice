package repository

import (
	"context"
	"time"

	"github.com/unifiedvoice/services/auth/internal/domain"
)

// UserRepository defines data access for users (Interface Segregation — focused on user operations only).
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, userID string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
}

type TenantInfo struct {
	TenantID    string `json:"tenant_id"`
	OrgName     string `json:"org_name"`
	Plan        string `json:"plan"`
	MemberCount int    `json:"member_count"`
}

// OrganizationRepository defines data access for organizations.
type OrganizationRepository interface {
	Create(ctx context.Context, org *domain.Organization) error
	GetByID(ctx context.Context, orgID string) (*domain.Organization, error)
	ListAllWithMemberCounts(ctx context.Context) ([]TenantInfo, error)
}

// OrgMemberRepository defines data access for org membership.
type OrgMemberRepository interface {
	Add(ctx context.Context, member *domain.OrgMember) error
	GetByUserAndOrg(ctx context.Context, userID, orgID string) (*domain.OrgMember, error)
	ListByOrg(ctx context.Context, orgID string) ([]domain.OrgMember, error)
	ListByUser(ctx context.Context, userID string) ([]domain.OrgMember, error)
	UpdateRole(ctx context.Context, userID, orgID, role string) error
	Remove(ctx context.Context, userID, orgID string) error
	CountByOrgAndRole(ctx context.Context, orgID, role string) (int, error)
}

// RefreshTokenRepository defines data access for refresh tokens.
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *domain.RefreshToken) error
	GetByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	Revoke(ctx context.Context, tokenID string) error
	RevokeAllForUser(ctx context.Context, userID string) error
	DeleteExpired(ctx context.Context, before time.Time) error
}

// LoginAttemptRepository defines data access for login attempt tracking.
type LoginAttemptRepository interface {
	Record(ctx context.Context, attempt *domain.LoginAttempt) error
	CountRecentFailures(ctx context.Context, email string, since time.Time) (int, error)
}

// APIKeyRepository defines data access for API keys.
type APIKeyRepository interface {
	Create(ctx context.Context, key *domain.APIKey) error
	GetByHash(ctx context.Context, hash string) (*domain.APIKey, error)
	ListByUser(ctx context.Context, userID string) ([]domain.APIKey, error)
	Revoke(ctx context.Context, keyID string) error
	UpdateLastUsed(ctx context.Context, keyID string) error
}
