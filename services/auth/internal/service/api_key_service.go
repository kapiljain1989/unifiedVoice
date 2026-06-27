package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/auth/internal/domain"
	"github.com/unifiedvoice/services/auth/internal/repository"
)

const (
	apiKeyPrefix = "uv_k_"
	keyLength    = 32
)

// apiKeyServiceImpl implements APIKeyService and auth.APIKeyValidator.
type apiKeyServiceImpl struct {
	apiKeyRepo repository.APIKeyRepository
	memberRepo repository.OrgMemberRepository
	userRepo   repository.UserRepository
	orgRepo    repository.OrganizationRepository
}

func NewAPIKeyService(
	apiKeyRepo repository.APIKeyRepository,
	memberRepo repository.OrgMemberRepository,
	userRepo repository.UserRepository,
	orgRepo repository.OrganizationRepository,
) APIKeyService {
	return &apiKeyServiceImpl{
		apiKeyRepo: apiKeyRepo,
		memberRepo: memberRepo,
		userRepo:   userRepo,
		orgRepo:    orgRepo,
	}
}

// NewAPIKeyValidator creates an API key validator. It can be used as auth.APIKeyValidator interface.
func NewAPIKeyValidator(
	apiKeyRepo repository.APIKeyRepository,
	memberRepo repository.OrgMemberRepository,
	userRepo repository.UserRepository,
	orgRepo repository.OrganizationRepository,
) auth.APIKeyValidator {
	return &apiKeyServiceImpl{
		apiKeyRepo: apiKeyRepo,
		memberRepo: memberRepo,
		userRepo:   userRepo,
		orgRepo:    orgRepo,
	}
}

func (s *apiKeyServiceImpl) CreateAPIKey(ctx context.Context, userID, orgID, tenantID, name string) (*domain.APIKey, string, error) {
	logger := observability.ContextLogger(ctx)

	if name == "" {
		return nil, "", apperrors.InvalidInput("api key name cannot be empty")
	}

	// Generate raw key
	rawKey, err := generateAPIKey()
	if err != nil {
		return nil, "", apperrors.Internal("failed to generate api key", err)
	}

	// Hash the key for storage
	keyHash := hashAPIKey(rawKey)

	// Create key ID
	keyID := "key_" + uuid.New().String()[:20]

	// Extract 8-char prefix from raw key (after "uv_k_" prefix)
	keyPrefix := rawKey[len(apiKeyPrefix) : len(apiKeyPrefix)+8]

	apiKey := &domain.APIKey{
		KeyID:     keyID,
		UserID:    userID,
		OrgID:     orgID,
		TenantID:  tenantID,
		Name:      name,
		KeyPrefix: keyPrefix,
		KeyHash:   keyHash,
		Scopes:    []string{},
	}

	if err := s.apiKeyRepo.Create(ctx, apiKey); err != nil {
		return nil, "", apperrors.Internal("failed to create api key", err)
	}

	logger.Info("api key created",
		zap.String("key_id", keyID),
		zap.String("user_id", userID),
		zap.String("org_id", orgID),
	)

	return apiKey, rawKey, nil
}

func (s *apiKeyServiceImpl) ListAPIKeys(ctx context.Context, userID string) ([]domain.APIKey, error) {
	keys, err := s.apiKeyRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list api keys", err)
	}
	return keys, nil
}

func (s *apiKeyServiceImpl) RevokeAPIKey(ctx context.Context, keyID string) error {
	logger := observability.ContextLogger(ctx)

	if err := s.apiKeyRepo.Revoke(ctx, keyID); err != nil {
		return apperrors.Internal("failed to revoke api key", err)
	}

	logger.Info("api key revoked", zap.String("key_id", keyID))
	return nil
}

// ValidateAPIKey implements auth.APIKeyValidator interface.
// It validates the API key and returns the user context with roles and permissions.
func (s *apiKeyServiceImpl) ValidateAPIKey(key string) (*auth.UserContext, error) {
	ctx := context.Background()
	logger := observability.ContextLogger(ctx)

	// Hash the provided key
	keyHash := hashAPIKey(key)

	// Look up the key in database
	apiKey, err := s.apiKeyRepo.GetByHash(ctx, keyHash)
	if err != nil {
		return nil, apperrors.Unauthorized("invalid api key")
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, apiKey.UserID)
	if err != nil {
		return nil, apperrors.Internal("failed to get user", err)
	}

	// Get user's organization membership (first one)
	members, err := s.memberRepo.ListByUser(ctx, apiKey.UserID)
	if err != nil {
		return nil, apperrors.Internal("failed to get user membership", err)
	}
	if len(members) == 0 {
		return nil, apperrors.Internal("user has no organization membership", nil)
	}

	member := members[0]

	// Get organization
	org, err := s.orgRepo.GetByID(ctx, member.OrgID)
	if err != nil {
		return nil, apperrors.Internal("failed to get organization", err)
	}

	// Update last_used timestamp in background (don't fail the request if this fails)
	go func() {
		if err := s.apiKeyRepo.UpdateLastUsed(context.Background(), apiKey.KeyID); err != nil {
			logger.Warn("failed to update api key last_used", zap.Error(err))
		}
	}()

	// Build user context
	roles := []string{member.Role}
	permissions := auth.PermissionsForRoles(roles)

	userCtx := &auth.UserContext{
		UserID:      user.UserID,
		TenantID:    org.TenantID,
		OrgID:       org.OrgID,
		Roles:       roles,
		Permissions: permissions,
	}

	return userCtx, nil
}

func generateAPIKey() (string, error) {
	bytes := make([]byte, keyLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return apiKeyPrefix + hex.EncodeToString(bytes), nil
}

func hashAPIKey(key string) string {
	h := sha256.Sum256([]byte(key))
	return hex.EncodeToString(h[:])
}
