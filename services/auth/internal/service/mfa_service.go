package service

import (
	"context"

	"github.com/pquerna/otp/totp"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/services/auth/internal/repository"
)

type mfaServiceImpl struct {
	userRepo  repository.UserRepository
	tokenRepo repository.RefreshTokenRepository
}

func NewMFAService(userRepo repository.UserRepository, tokenRepo repository.RefreshTokenRepository) MFAService {
	return &mfaServiceImpl{userRepo: userRepo, tokenRepo: tokenRepo}
}

func (s *mfaServiceImpl) SetupMFA(ctx context.Context, userID string) (*MFASetupResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.MFAEnabled {
		return nil, apperrors.InvalidInput("MFA is already enabled")
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "UnifiedVoice",
		AccountName: user.Email,
	})
	if err != nil {
		return nil, apperrors.Internal("failed to generate TOTP key", err)
	}

	user.MFASecret = key.Secret()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return &MFASetupResponse{
		Secret:          key.Secret(),
		ProvisioningURL: key.URL(),
	}, nil
}

func (s *mfaServiceImpl) VerifyAndEnableMFA(ctx context.Context, userID, code string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if user.MFAEnabled {
		return apperrors.InvalidInput("MFA is already enabled")
	}
	if user.MFASecret == "" {
		return apperrors.InvalidInput("MFA setup not initiated")
	}

	if !totp.Validate(code, user.MFASecret) {
		return apperrors.Unauthorized("invalid MFA code")
	}

	user.MFAEnabled = true
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	return s.tokenRepo.RevokeAllForUser(ctx, userID)
}

func (s *mfaServiceImpl) DisableMFA(ctx context.Context, userID, code string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if !user.MFAEnabled {
		return apperrors.InvalidInput("MFA is not enabled")
	}

	if !totp.Validate(code, user.MFASecret) {
		return apperrors.Unauthorized("invalid MFA code")
	}

	user.MFAEnabled = false
	user.MFASecret = ""
	return s.userRepo.Update(ctx, user)
}
