package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/auth/internal/domain"
	"github.com/unifiedvoice/services/auth/internal/repository"
)

const (
	maxLoginAttempts   = 5
	lockoutDuration    = 15 * time.Minute
	accessTokenTTL     = 15 * time.Minute
	refreshTokenTTL    = 7 * 24 * time.Hour
	minPasswordLength  = 12
)

var commonPasswords = map[string]bool{
	"password1234": true, "123456789012": true, "qwertyuiop12": true,
	"admin1234567": true, "letmein12345": true, "welcome12345": true,
	"password1!ab": true, "changeme1234": true, "iloveyou1234": true,
}

func validatePasswordComplexity(password string) error {
	if len(password) < minPasswordLength {
		return apperrors.InvalidInput(fmt.Sprintf("password must be at least %d characters", minPasswordLength))
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return apperrors.InvalidInput("password must contain uppercase, lowercase, digit, and special character")
	}
	if commonPasswords[strings.ToLower(password)] {
		return apperrors.InvalidInput("password is too common")
	}
	return nil
}

// authServiceImpl implements AuthService.
// All dependencies are injected via constructor (Dependency Inversion).
type authServiceImpl struct {
	userRepo            repository.UserRepository
	orgRepo             repository.OrganizationRepository
	memberRepo          repository.OrgMemberRepository
	tokenRepo           repository.RefreshTokenRepository
	attemptRepo         repository.LoginAttemptRepository
	jwtIssuer           *auth.JWTIssuer
	jwtValidator        auth.TokenValidator
	ragflowProvisioner  RAGFlowProvisioner
}

func NewAuthService(
	userRepo repository.UserRepository,
	orgRepo repository.OrganizationRepository,
	memberRepo repository.OrgMemberRepository,
	tokenRepo repository.RefreshTokenRepository,
	attemptRepo repository.LoginAttemptRepository,
	jwtIssuer *auth.JWTIssuer,
	jwtValidator auth.TokenValidator,
	ragflowProvisioner RAGFlowProvisioner,
) AuthService {
	return &authServiceImpl{
		userRepo:            userRepo,
		orgRepo:             orgRepo,
		memberRepo:          memberRepo,
		tokenRepo:           tokenRepo,
		attemptRepo:         attemptRepo,
		jwtIssuer:           jwtIssuer,
		jwtValidator:        jwtValidator,
		ragflowProvisioner:  ragflowProvisioner,
	}
}

func (s *authServiceImpl) Register(ctx context.Context, req RegisterRequest) (*RegisterResponse, error) {
	logger := observability.ContextLogger(ctx)

	existing, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existing != nil {
		return nil, apperrors.Conflict("email already registered")
	}

	if err := validatePasswordComplexity(req.Password); err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperrors.Internal("failed to hash password", err)
	}

	userID := "user_" + uuid.New().String()[:20]
	orgID := "org_" + uuid.New().String()[:20]
	tenantID := "tenant_" + uuid.New().String()[:20]

	user := &domain.User{
		UserID:       userID,
		Email:        req.Email,
		PasswordHash: string(hash),
		FullName:     req.FullName,
		Status:       "active",
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, apperrors.Internal("failed to create user", err)
	}

	org := &domain.Organization{
		OrgID:    orgID,
		TenantID: tenantID,
		Name:     req.OrganizationName,
		Plan:     "free",
	}

	if err := s.orgRepo.Create(ctx, org); err != nil {
		return nil, apperrors.Internal("failed to create organization", err)
	}

	member := &domain.OrgMember{
		UserID: userID,
		OrgID:  orgID,
		Role:   string(auth.RoleOwner),
	}

	if err := s.memberRepo.Add(ctx, member); err != nil {
		return nil, apperrors.Internal("failed to add org member", err)
	}

	logger.Info("user registered",
		zap.String("user_id", userID),
		zap.String("org_id", orgID),
		zap.String("tenant_id", tenantID),
	)

	if s.ragflowProvisioner != nil {
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := s.ragflowProvisioner.ProvisionUser(bgCtx, tenantID, userID, req.Email, req.FullName); err != nil {
				observability.Logger().Warn("ragflow provisioning failed",
					zap.String("user_id", userID),
					zap.Error(err),
				)
			}
		}()
	}

	return &RegisterResponse{
		User:         user,
		Organization: org,
	}, nil
}

func (s *authServiceImpl) Login(ctx context.Context, req LoginRequest, ipAddress, userAgent string) (*LoginResponse, error) {
	logger := observability.ContextLogger(ctx)

	failureCount, err := s.attemptRepo.CountRecentFailures(ctx, req.Email, time.Now().Add(-lockoutDuration))
	if err != nil {
		return nil, apperrors.Internal("failed to check login attempts", err)
	}
	if failureCount >= maxLoginAttempts {
		return nil, &apperrors.AppError{
			Code:    "ACCOUNT_LOCKED",
			Message: fmt.Sprintf("account locked due to %d failed attempts, try again later", maxLoginAttempts),
		}
	}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		s.recordAttempt(ctx, req.Email, ipAddress, userAgent, false)
		return nil, apperrors.Unauthorized("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		s.recordAttempt(ctx, req.Email, ipAddress, userAgent, false)
		return nil, apperrors.Unauthorized("invalid credentials")
	}

	s.recordAttempt(ctx, req.Email, ipAddress, userAgent, true)

	if user.MFAEnabled {
		if req.MFACode == "" {
			return &LoginResponse{MFARequired: true}, nil
		}
		if !totp.Validate(req.MFACode, user.MFASecret) {
			return nil, apperrors.Unauthorized("invalid MFA code")
		}
	}

	member, err := s.findUserMembership(ctx, user.UserID)
	if err != nil {
		return nil, apperrors.Internal("failed to get user membership", err)
	}

	org, err := s.orgRepo.GetByID(ctx, member.OrgID)
	if err != nil {
		return nil, apperrors.Internal("failed to get organization", err)
	}

	roles := []string{member.Role}
	permissions := auth.PermissionsForRoles(roles)

	accessToken, err := s.jwtIssuer.Issue(user.UserID, org.TenantID, org.OrgID, roles, permissions, accessTokenTTL)
	if err != nil {
		return nil, apperrors.Internal("failed to issue access token", err)
	}

	refreshTokenStr := uuid.New().String()
	refreshHash := hashToken(refreshTokenStr)

	refreshToken := &domain.RefreshToken{
		TokenID:   "rt_" + uuid.New().String()[:20],
		UserID:    user.UserID,
		TokenHash: refreshHash,
		ExpiresAt: time.Now().Add(refreshTokenTTL),
	}

	if err := s.tokenRepo.Create(ctx, refreshToken); err != nil {
		return nil, apperrors.Internal("failed to store refresh token", err)
	}

	logger.Info("user logged in", zap.String("user_id", user.UserID))

	return &LoginResponse{
		TokenPair: &domain.TokenPair{
			AccessToken:  accessToken,
			RefreshToken: refreshTokenStr,
			TokenType:    "Bearer",
			ExpiresIn:    int(accessTokenTTL.Seconds()),
		},
		User: user,
	}, nil
}

func (s *authServiceImpl) RefreshToken(ctx context.Context, refreshTokenStr string) (*domain.TokenPair, error) {
	tokenHash := hashToken(refreshTokenStr)

	storedToken, err := s.tokenRepo.GetByHash(ctx, tokenHash)
	if err != nil {
		return nil, err
	}

	// Rotate: revoke old refresh token
	if err := s.tokenRepo.Revoke(ctx, storedToken.TokenID); err != nil {
		return nil, apperrors.Internal("failed to revoke old refresh token", err)
	}

	user, err := s.userRepo.GetByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, apperrors.Internal("failed to get user", err)
	}

	member, err := s.findUserMembership(ctx, user.UserID)
	if err != nil {
		return nil, apperrors.Internal("failed to get user membership", err)
	}

	org, err := s.orgRepo.GetByID(ctx, member.OrgID)
	if err != nil {
		return nil, apperrors.Internal("failed to get organization", err)
	}

	roles := []string{member.Role}
	permissions := auth.PermissionsForRoles(roles)

	accessToken, err := s.jwtIssuer.Issue(user.UserID, org.TenantID, org.OrgID, roles, permissions, accessTokenTTL)
	if err != nil {
		return nil, apperrors.Internal("failed to issue access token", err)
	}

	newRefreshStr := uuid.New().String()
	newRefreshHash := hashToken(newRefreshStr)

	newRefreshToken := &domain.RefreshToken{
		TokenID:   "rt_" + uuid.New().String()[:20],
		UserID:    user.UserID,
		TokenHash: newRefreshHash,
		ExpiresAt: time.Now().Add(refreshTokenTTL),
	}

	if err := s.tokenRepo.Create(ctx, newRefreshToken); err != nil {
		return nil, apperrors.Internal("failed to store new refresh token", err)
	}

	return &domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshStr,
		TokenType:    "Bearer",
		ExpiresIn:    int(accessTokenTTL.Seconds()),
	}, nil
}

func (s *authServiceImpl) Logout(ctx context.Context, userID string) error {
	return s.tokenRepo.RevokeAllForUser(ctx, userID)
}

func (s *authServiceImpl) ValidateToken(ctx context.Context, token string) (*auth.UserContext, error) {
	return s.jwtValidator.ValidateJWT(token)
}

func (s *authServiceImpl) findUserMembership(ctx context.Context, userID string) (*domain.OrgMember, error) {
	members, err := s.memberRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, apperrors.Internal(fmt.Sprintf("querying memberships for user %s", userID), err)
	}
	if len(members) == 0 {
		return nil, apperrors.NotFound("membership", userID)
	}
	return &members[0], nil
}

func (s *authServiceImpl) recordAttempt(ctx context.Context, email, ipAddress, userAgent string, success bool) {
	attempt := &domain.LoginAttempt{
		Email:     email,
		IPAddress: ipAddress,
		Success:   success,
		UserAgent: userAgent,
	}
	if err := s.attemptRepo.Record(ctx, attempt); err != nil {
		observability.ContextLogger(ctx).Warn("failed to record login attempt", zap.Error(err))
	}
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
