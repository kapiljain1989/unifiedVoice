package service

import (
	"context"
	"fmt"

	"github.com/oklog/ulid/v2"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
)

type SIPService interface {
	CreateRoute(ctx context.Context, tenantID, userID string, req CreateRouteRequest) (*domain.SIPRoute, error)
	GetRoute(ctx context.Context, tenantID, routeID string) (*domain.SIPRoute, error)
	GetRouteByPhone(ctx context.Context, phoneNumber string) (*domain.SIPRoute, error)
	ListRoutes(ctx context.Context, tenantID string) ([]domain.SIPRoute, error)
	UpdateRoute(ctx context.Context, tenantID, routeID string, req UpdateRouteRequest) (*domain.SIPRoute, error)
	DeleteRoute(ctx context.Context, tenantID, routeID string) error
}

type CreateRouteRequest struct {
	CredentialID  string `json:"credential_id" binding:"required"`
	AgentID       string `json:"agent_id" binding:"required"`
	PhoneNumber   string `json:"phone_number" binding:"required"`
	Description   string `json:"description"`
	MaxConcurrent int    `json:"max_concurrent"`
}

type UpdateRouteRequest struct {
	CredentialID  *string `json:"credential_id,omitempty"`
	AgentID       *string `json:"agent_id,omitempty"`
	PhoneNumber   *string `json:"phone_number,omitempty"`
	Description   *string `json:"description,omitempty"`
	Active        *bool   `json:"active,omitempty"`
	MaxConcurrent *int    `json:"max_concurrent,omitempty"`
}

type sipService struct {
	routeRepo repository.SIPRouteRepo
	logger    *zap.Logger
}

func NewSIPService(routeRepo repository.SIPRouteRepo) SIPService {
	return &sipService{
		routeRepo: routeRepo,
		logger:    observability.Logger().Named("sip-service"),
	}
}

func (s *sipService) CreateRoute(ctx context.Context, tenantID, userID string, req CreateRouteRequest) (*domain.SIPRoute, error) {
	existing, err := s.routeRepo.GetByPhoneNumber(ctx, req.PhoneNumber)
	if err != nil {
		return nil, fmt.Errorf("checking phone number: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("phone number %s is already assigned to another route", req.PhoneNumber)
	}

	maxConcurrent := req.MaxConcurrent
	if maxConcurrent <= 0 {
		maxConcurrent = 10
	}

	route := &domain.SIPRoute{
		ID:            ulid.Make().String(),
		TenantID:      tenantID,
		CredentialID:  req.CredentialID,
		AgentID:       req.AgentID,
		PhoneNumber:   req.PhoneNumber,
		Description:   req.Description,
		Active:        true,
		MaxConcurrent: maxConcurrent,
		CreatedBy:     userID,
	}

	if err := s.routeRepo.Create(ctx, route); err != nil {
		return nil, fmt.Errorf("creating route: %w", err)
	}

	s.logger.Info("sip route created",
		zap.String("route_id", route.ID),
		zap.String("phone", route.PhoneNumber),
		zap.String("agent_id", route.AgentID),
	)
	return route, nil
}

func (s *sipService) GetRoute(ctx context.Context, tenantID, routeID string) (*domain.SIPRoute, error) {
	route, err := s.routeRepo.GetByID(ctx, tenantID, routeID)
	if err != nil {
		return nil, fmt.Errorf("getting route: %w", err)
	}
	return route, nil
}

func (s *sipService) GetRouteByPhone(ctx context.Context, phoneNumber string) (*domain.SIPRoute, error) {
	route, err := s.routeRepo.GetByPhoneNumber(ctx, phoneNumber)
	if err != nil {
		return nil, fmt.Errorf("getting route by phone: %w", err)
	}
	return route, nil
}

func (s *sipService) ListRoutes(ctx context.Context, tenantID string) ([]domain.SIPRoute, error) {
	routes, err := s.routeRepo.List(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listing routes: %w", err)
	}
	return routes, nil
}

func (s *sipService) UpdateRoute(ctx context.Context, tenantID, routeID string, req UpdateRouteRequest) (*domain.SIPRoute, error) {
	route, err := s.routeRepo.GetByID(ctx, tenantID, routeID)
	if err != nil {
		return nil, fmt.Errorf("getting route: %w", err)
	}
	if route == nil {
		return nil, fmt.Errorf("route not found: %s", routeID)
	}

	if req.CredentialID != nil {
		route.CredentialID = *req.CredentialID
	}
	if req.AgentID != nil {
		route.AgentID = *req.AgentID
	}
	if req.PhoneNumber != nil {
		route.PhoneNumber = *req.PhoneNumber
	}
	if req.Description != nil {
		route.Description = *req.Description
	}
	if req.Active != nil {
		route.Active = *req.Active
	}
	if req.MaxConcurrent != nil {
		route.MaxConcurrent = *req.MaxConcurrent
	}

	if err := s.routeRepo.Update(ctx, route); err != nil {
		return nil, fmt.Errorf("updating route: %w", err)
	}
	return route, nil
}

func (s *sipService) DeleteRoute(ctx context.Context, tenantID, routeID string) error {
	if err := s.routeRepo.Delete(ctx, tenantID, routeID); err != nil {
		return fmt.Errorf("deleting route: %w", err)
	}
	return nil
}
