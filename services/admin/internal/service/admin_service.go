package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/admin/internal/domain"
	"github.com/unifiedvoice/services/admin/internal/repository"
)

type adminService struct {
	flagRepo       repository.FeatureFlagRepository
	configRepo     repository.SystemConfigRepository
	services       []ServiceConfig
	authBaseURL    string
	billingBaseURL string
	httpClient     *http.Client
	logger         *zap.Logger
}

func NewAdminService(
	flagRepo repository.FeatureFlagRepository,
	configRepo repository.SystemConfigRepository,
	services []ServiceConfig,
	authBaseURL string,
	billingBaseURL string,
	logger *zap.Logger,
) AdminService {
	return &adminService{
		flagRepo:       flagRepo,
		configRepo:     configRepo,
		services:       services,
		authBaseURL:    authBaseURL,
		billingBaseURL: billingBaseURL,
		httpClient:     &http.Client{Timeout: 5 * time.Second},
		logger:         logger,
	}
}

func (s *adminService) ListFlags(ctx context.Context) ([]domain.FeatureFlag, error) {
	return s.flagRepo.List(ctx)
}

func (s *adminService) CreateFlag(ctx context.Context, req CreateFlagRequest) (*domain.FeatureFlag, error) {
	flag := &domain.FeatureFlag{
		ID:          "ff_" + uuid.New().String()[:21],
		Key:         req.Key,
		Description: req.Description,
		Enabled:     req.Enabled,
		TenantID:    req.TenantID,
		Metadata:    req.Metadata,
	}
	if flag.Metadata == nil {
		flag.Metadata = map[string]interface{}{}
	}

	if err := s.flagRepo.Create(ctx, flag); err != nil {
		return nil, fmt.Errorf("create flag: %w", err)
	}
	return flag, nil
}

func (s *adminService) UpdateFlag(ctx context.Context, id string, req UpdateFlagRequest) (*domain.FeatureFlag, error) {
	flag, err := s.flagRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Key != nil {
		flag.Key = *req.Key
	}
	if req.Description != nil {
		flag.Description = *req.Description
	}
	if req.Enabled != nil {
		flag.Enabled = *req.Enabled
	}
	if req.TenantID != nil {
		flag.TenantID = req.TenantID
	}
	if req.Metadata != nil {
		flag.Metadata = req.Metadata
	}

	if err := s.flagRepo.Update(ctx, flag); err != nil {
		return nil, fmt.Errorf("update flag: %w", err)
	}
	return flag, nil
}

func (s *adminService) DeleteFlag(ctx context.Context, id string) error {
	return s.flagRepo.Delete(ctx, id)
}

func (s *adminService) GetFlagByKey(ctx context.Context, key string) (*domain.FeatureFlag, error) {
	return s.flagRepo.GetByKey(ctx, key)
}

func (s *adminService) GetServiceHealth(ctx context.Context) ([]domain.ServiceHealth, error) {
	results := make([]domain.ServiceHealth, len(s.services))
	var wg sync.WaitGroup

	for i, svc := range s.services {
		wg.Add(1)
		go func(idx int, sc ServiceConfig) {
			defer wg.Done()
			result := domain.ServiceHealth{
				Name: sc.Name,
				URL:  sc.URL,
			}

			start := time.Now()
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, sc.URL+"/healthz", nil)
			resp, err := s.httpClient.Do(req)
			result.LatencyMs = time.Since(start).Milliseconds()

			if err != nil {
				result.Status = "down"
				result.Error = err.Error()
			} else {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					result.Status = "up"
				} else {
					result.Status = "down"
					result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
				}
			}

			results[idx] = result
		}(i, svc)
	}

	wg.Wait()
	return results, nil
}

type authTenantsResponse struct {
	Tenants []struct {
		TenantID    string `json:"tenant_id"`
		OrgName     string `json:"org_name"`
		Plan        string `json:"plan"`
		MemberCount int    `json:"member_count"`
	} `json:"tenants"`
}

type billingTenantsResponse struct {
	Tenants []struct {
		TenantID        string  `json:"tenant_id"`
		PlanID          string  `json:"plan_id"`
		PlanName        string  `json:"plan_name"`
		STTMinutesUsed  float64 `json:"stt_minutes_used"`
		STTMinutesLimit float64 `json:"stt_minutes_limit"`
	} `json:"tenants"`
}

func (s *adminService) ListTenants(ctx context.Context) ([]domain.TenantInfo, error) {
	var authData authTenantsResponse
	var billingData billingTenantsResponse
	var authErr, billingErr error
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		authData, authErr = s.fetchAuthTenants(ctx)
	}()
	go func() {
		defer wg.Done()
		billingData, billingErr = s.fetchBillingTenants(ctx)
	}()
	wg.Wait()

	if authErr != nil {
		s.logger.Warn("failed to fetch auth tenants", zap.Error(authErr))
	}
	if billingErr != nil {
		s.logger.Warn("failed to fetch billing tenants", zap.Error(billingErr))
	}

	if authErr != nil && billingErr != nil {
		return nil, fmt.Errorf("failed to fetch tenant data from both services")
	}

	billingMap := make(map[string]struct {
		PlanID          string
		PlanName        string
		STTMinutesUsed  float64
		STTMinutesLimit float64
	})
	for _, bt := range billingData.Tenants {
		billingMap[bt.TenantID] = struct {
			PlanID          string
			PlanName        string
			STTMinutesUsed  float64
			STTMinutesLimit float64
		}{bt.PlanID, bt.PlanName, bt.STTMinutesUsed, bt.STTMinutesLimit}
	}

	var tenants []domain.TenantInfo
	for _, at := range authData.Tenants {
		t := domain.TenantInfo{
			TenantID:    at.TenantID,
			OrgName:     at.OrgName,
			MemberCount: at.MemberCount,
		}
		if bt, ok := billingMap[at.TenantID]; ok {
			t.PlanID = bt.PlanID
			t.PlanName = bt.PlanName
			t.STTMinutesUsed = bt.STTMinutesUsed
			t.STTMinutesLimit = bt.STTMinutesLimit
		}
		tenants = append(tenants, t)
	}

	return tenants, nil
}

func (s *adminService) fetchAuthTenants(ctx context.Context) (authTenantsResponse, error) {
	var result authTenantsResponse
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.authBaseURL+"/internal/v1/auth/tenants", nil)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	var envelope struct {
		Data authTenantsResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return result, fmt.Errorf("decode auth tenants: %w", err)
	}
	return envelope.Data, nil
}

func (s *adminService) fetchBillingTenants(ctx context.Context) (billingTenantsResponse, error) {
	var result billingTenantsResponse
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.billingBaseURL+"/internal/v1/billing/tenants/usage", nil)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	var envelope struct {
		Data billingTenantsResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return result, fmt.Errorf("decode billing tenants: %w", err)
	}
	return envelope.Data, nil
}

func (s *adminService) ListConfigs(ctx context.Context) ([]domain.SystemConfig, error) {
	return s.configRepo.List(ctx)
}

func (s *adminService) UpdateConfig(ctx context.Context, key string, req UpdateConfigRequest, updatedBy string) (*domain.SystemConfig, error) {
	cfg := &domain.SystemConfig{
		Key:         key,
		Value:       req.Value,
		Description: req.Description,
		UpdatedBy:   updatedBy,
	}
	if err := s.configRepo.Upsert(ctx, cfg); err != nil {
		return nil, fmt.Errorf("upsert config: %w", err)
	}

	return s.configRepo.GetByKey(ctx, key)
}
