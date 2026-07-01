package service

import (
	"context"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/services/auth/internal/domain"
	"github.com/unifiedvoice/services/auth/internal/repository"
)

var validRoles = map[string]bool{
	"owner":  true,
	"admin":  true,
	"member": true,
	"viewer": true,
}

var invitableRoles = map[string]bool{
	"admin":  true,
	"member": true,
	"viewer": true,
}

type orgMemberServiceImpl struct {
	memberRepo repository.OrgMemberRepository
	userRepo   repository.UserRepository
	tokenRepo  repository.RefreshTokenRepository
}

func NewOrgMemberService(memberRepo repository.OrgMemberRepository, userRepo repository.UserRepository, tokenRepo repository.RefreshTokenRepository) OrgMemberService {
	return &orgMemberServiceImpl{memberRepo: memberRepo, userRepo: userRepo, tokenRepo: tokenRepo}
}

func (s *orgMemberServiceImpl) InviteMember(ctx context.Context, orgID, email, role string) (*MemberResponse, error) {
	if !invitableRoles[role] {
		return nil, apperrors.InvalidInput("role must be admin, member, or viewer")
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if apperrors.IsNotFound(err) {
			return nil, apperrors.NotFound("user", email)
		}
		return nil, err
	}

	existing, err := s.memberRepo.GetByUserAndOrg(ctx, user.UserID, orgID)
	if err != nil && !apperrors.IsNotFound(err) {
		return nil, err
	}
	if existing != nil {
		return nil, apperrors.Conflict("user is already a member of this organization")
	}

	member := &domain.OrgMember{
		UserID: user.UserID,
		OrgID:  orgID,
		Role:   role,
	}
	if err := s.memberRepo.Add(ctx, member); err != nil {
		return nil, err
	}

	return &MemberResponse{
		UserID:   user.UserID,
		Email:    user.Email,
		FullName: user.FullName,
		Role:     member.Role,
		JoinedAt: member.JoinedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *orgMemberServiceImpl) ListMembers(ctx context.Context, orgID string) ([]MemberResponse, error) {
	members, err := s.memberRepo.ListByOrg(ctx, orgID)
	if err != nil {
		return nil, err
	}

	result := make([]MemberResponse, 0, len(members))
	for _, m := range members {
		user, err := s.userRepo.GetByID(ctx, m.UserID)
		if err != nil {
			continue
		}
		result = append(result, MemberResponse{
			UserID:   m.UserID,
			Email:    user.Email,
			FullName: user.FullName,
			Role:     m.Role,
			JoinedAt: m.JoinedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return result, nil
}

func (s *orgMemberServiceImpl) UpdateMemberRole(ctx context.Context, orgID, targetUserID, role string) error {
	if !validRoles[role] {
		return apperrors.InvalidInput("role must be owner, admin, member, or viewer")
	}

	current, err := s.memberRepo.GetByUserAndOrg(ctx, targetUserID, orgID)
	if err != nil {
		return err
	}

	if current.Role == "owner" && role != "owner" {
		count, err := s.memberRepo.CountByOrgAndRole(ctx, orgID, "owner")
		if err != nil {
			return err
		}
		if count <= 1 {
			return apperrors.InvalidInput("cannot change role of the last owner")
		}
	}

	if err := s.memberRepo.UpdateRole(ctx, targetUserID, orgID, role); err != nil {
		return err
	}
	_ = s.tokenRepo.RevokeAllForUser(ctx, targetUserID)
	return nil
}

func (s *orgMemberServiceImpl) RemoveMember(ctx context.Context, orgID, targetUserID string) error {
	current, err := s.memberRepo.GetByUserAndOrg(ctx, targetUserID, orgID)
	if err != nil {
		return err
	}

	if current.Role == "owner" {
		count, err := s.memberRepo.CountByOrgAndRole(ctx, orgID, "owner")
		if err != nil {
			return err
		}
		if count <= 1 {
			return apperrors.InvalidInput("cannot remove the last owner")
		}
	}

	if err := s.memberRepo.Remove(ctx, targetUserID, orgID); err != nil {
		return err
	}
	_ = s.tokenRepo.RevokeAllForUser(ctx, targetUserID)
	return nil
}
