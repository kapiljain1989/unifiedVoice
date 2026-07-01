package service

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/services/auth/internal/domain"
	"github.com/unifiedvoice/services/auth/internal/repository"
)

type userServiceImpl struct {
	userRepo  repository.UserRepository
	orgRepo   repository.OrganizationRepository
	tokenRepo repository.RefreshTokenRepository
}

func NewUserService(userRepo repository.UserRepository, orgRepo repository.OrganizationRepository, tokenRepo repository.RefreshTokenRepository) UserService {
	return &userServiceImpl{userRepo: userRepo, orgRepo: orgRepo, tokenRepo: tokenRepo}
}

func (s *userServiceImpl) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

func (s *userServiceImpl) UpdateProfile(ctx context.Context, userID, fullName string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	user.FullName = fullName
	return s.userRepo.Update(ctx, user)
}

func (s *userServiceImpl) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return apperrors.Unauthorized("invalid current password")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return apperrors.Internal("failed to hash password", err)
	}

	user.PasswordHash = string(hash)
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}
	return s.tokenRepo.RevokeAllForUser(ctx, userID)
}

func (s *userServiceImpl) ListAllTenants(ctx context.Context) ([]TenantInfo, error) {
	repoTenants, err := s.orgRepo.ListAllWithMemberCounts(ctx)
	if err != nil {
		return nil, err
	}

	tenants := make([]TenantInfo, len(repoTenants))
	for i, t := range repoTenants {
		tenants[i] = TenantInfo{
			TenantID:    t.TenantID,
			OrgName:     t.OrgName,
			Plan:        t.Plan,
			MemberCount: t.MemberCount,
		}
	}
	return tenants, nil
}
