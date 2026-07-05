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

// SIPService manages inbound phone number routing to agents.
// A SIP route binds a phone number to an agent and credential pair for incoming calls.
type SIPService interface {
	// CreateRoute creates a new inbound SIP route (phone number -> agent + credential).
	// Phone numbers must be unique across all routes; returns an error if already assigned.
	CreateRoute(ctx context.Context, tenantID, userID string, req CreateRouteRequest) (*domain.SIPRoute, error)

	// GetRoute retrieves a SIP route by ID within a tenant.
	GetRoute(ctx context.Context, tenantID, routeID string) (*domain.SIPRoute, error)

	// GetRouteByPhone looks up a route globally by phone number (for inbound call handling).
	GetRouteByPhone(ctx context.Context, phoneNumber string) (*domain.SIPRoute, error)

	// ListRoutes returns all routes for a tenant.
	ListRoutes(ctx context.Context, tenantID string) ([]domain.SIPRoute, error)

	// UpdateRoute modifies a route's configuration (agent, credentials, activation status, etc.).
	UpdateRoute(ctx context.Context, tenantID, routeID string, req UpdateRouteRequest) (*domain.SIPRoute, error)

	// DeleteRoute removes a route, freeing the phone number for re-assignment.
	DeleteRoute(ctx context.Context, tenantID, routeID string) error
}

// CreateRouteRequest is the payload for creating a SIP route.
type CreateRouteRequest struct {
	CredentialID  string `json:"credential_id" binding:"required"` // Telephony credential ID for SIP registration
	AgentID       string `json:"agent_id" binding:"required"`      // Agent to execute on incoming calls
	PhoneNumber   string `json:"phone_number" binding:"required"`  // E.164 phone number (e.g., +14155551234)
	Description   string `json:"description"`                      // User-friendly description
	MaxConcurrent int    `json:"max_concurrent"`                   // Max simultaneous calls on this number (default 10)
}

// UpdateRouteRequest is the payload for updating a SIP route (all fields optional).
type UpdateRouteRequest struct {
	CredentialID  *string `json:"credential_id,omitempty"`  // Telephony credential ID
	AgentID       *string `json:"agent_id,omitempty"`       // Agent to execute
	PhoneNumber   *string `json:"phone_number,omitempty"`   // Phone number (cannot conflict with other routes)
	Description   *string `json:"description,omitempty"`    // Description
	Active        *bool   `json:"active,omitempty"`         // Activation status (pause receiving calls)
	MaxConcurrent *int    `json:"max_concurrent,omitempty"` // Max concurrent calls
}

type sipService struct {
	routeRepo repository.SIPRouteRepo
	logger    *zap.Logger
}

// NewSIPService creates a SIP service with the given repository.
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
