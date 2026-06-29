package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/billing/internal/domain"
	"github.com/unifiedvoice/services/billing/internal/repository"
)

type billingService struct {
	usageRepo repository.UsageRepository
	planRepo  repository.PlanRepository
	subRepo   repository.SubscriptionRepository
	alerts    AlertPublisher
	logger    *zap.Logger
}

func NewBillingService(
	usageRepo repository.UsageRepository,
	planRepo repository.PlanRepository,
	subRepo repository.SubscriptionRepository,
	alerts AlertPublisher,
	logger *zap.Logger,
) BillingService {
	return &billingService{
		usageRepo: usageRepo,
		planRepo:  planRepo,
		subRepo:   subRepo,
		alerts:    alerts,
		logger:    logger,
	}
}

func (s *billingService) RecordJobUsage(ctx context.Context, jobID, tenantID, status string, durationMs int64) error {
	if status != "completed" {
		return nil
	}

	minutes := math.Ceil(float64(durationMs)/60000.0*100) / 100
	if minutes <= 0 {
		minutes = 0.01
	}

	now := time.Now().UTC()
	event := &domain.UsageEvent{
		EventID:   "evt_" + uuid.New().String()[:21],
		TenantID:  tenantID,
		Resource:  domain.ResourceSTTMinutes,
		Quantity:  minutes,
		JobID:     jobID,
		CreatedAt: now,
	}

	if err := s.usageRepo.InsertEvent(ctx, event); err != nil {
		return fmt.Errorf("insert usage event: %w", err)
	}

	monthlyPeriod := now.Format("2006-01")
	dailyPeriod := now.Format("2006-01-02")

	if err := s.usageRepo.UpsertSummary(ctx, tenantID, domain.ResourceSTTMinutes, monthlyPeriod, minutes); err != nil {
		return fmt.Errorf("upsert monthly summary: %w", err)
	}
	if err := s.usageRepo.UpsertSummary(ctx, tenantID, domain.ResourceSTTMinutes, dailyPeriod, minutes); err != nil {
		s.logger.Warn("failed to upsert daily summary", zap.Error(err))
	}

	s.checkThresholds(ctx, tenantID, domain.ResourceSTTMinutes, monthlyPeriod)
	return nil
}

func (s *billingService) RecordTTSUsage(ctx context.Context, requestID, tenantID string, characters int) error {
	if characters <= 0 {
		return nil
	}

	now := time.Now().UTC()
	event := &domain.UsageEvent{
		EventID:   "evt_" + uuid.New().String()[:21],
		TenantID:  tenantID,
		Resource:  domain.ResourceTTSCharacters,
		Quantity:  float64(characters),
		JobID:     requestID,
		CreatedAt: now,
	}

	if err := s.usageRepo.InsertEvent(ctx, event); err != nil {
		return fmt.Errorf("insert TTS usage event: %w", err)
	}

	monthlyPeriod := now.Format("2006-01")
	dailyPeriod := now.Format("2006-01-02")

	if err := s.usageRepo.UpsertSummary(ctx, tenantID, domain.ResourceTTSCharacters, monthlyPeriod, float64(characters)); err != nil {
		return fmt.Errorf("upsert monthly TTS summary: %w", err)
	}
	if err := s.usageRepo.UpsertSummary(ctx, tenantID, domain.ResourceTTSCharacters, dailyPeriod, float64(characters)); err != nil {
		s.logger.Warn("failed to upsert daily TTS summary", zap.Error(err))
	}

	s.checkThresholds(ctx, tenantID, domain.ResourceTTSCharacters, monthlyPeriod)
	return nil
}

func (s *billingService) checkThresholds(ctx context.Context, tenantID string, resource domain.ResourceType, period string) {
	if err := s.EnsureSubscription(ctx, tenantID); err != nil {
		return
	}

	sub, err := s.subRepo.GetSubscription(ctx, tenantID)
	if err != nil || sub == nil {
		return
	}

	plan, err := s.planRepo.GetPlan(ctx, sub.PlanID)
	if err != nil {
		return
	}

	limit := plan.Limits.Get(resource)
	if limit <= 0 {
		return
	}

	summary, err := s.usageRepo.GetSummary(ctx, tenantID, resource, period)
	if err != nil {
		return
	}

	percent := (summary.Total / limit) * 100
	thresholds := []int{100, 90, 80}
	for _, threshold := range thresholds {
		if percent >= float64(threshold) {
			alert := &domain.QuotaAlert{
				TenantID:         tenantID,
				Resource:         resource,
				ThresholdPercent: threshold,
				Used:             summary.Total,
				Limit:            limit,
				Period:           period,
				Timestamp:        time.Now().UTC(),
			}
			if err := s.alerts.PublishQuotaAlert(ctx, alert); err != nil {
				s.logger.Warn("failed to publish quota alert", zap.Error(err))
			}
			break
		}
	}
}

func (s *billingService) CheckQuota(ctx context.Context, req domain.QuotaCheckRequest) (*domain.QuotaCheckResult, error) {
	if err := s.EnsureSubscription(ctx, req.TenantID); err != nil {
		return nil, fmt.Errorf("ensure subscription: %w", err)
	}

	sub, err := s.subRepo.GetSubscription(ctx, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("get subscription: %w", err)
	}

	if sub.Status != domain.StatusActive {
		return &domain.QuotaCheckResult{Allowed: false}, nil
	}

	plan, err := s.planRepo.GetPlan(ctx, sub.PlanID)
	if err != nil {
		return nil, fmt.Errorf("get plan: %w", err)
	}

	limit := plan.Limits.Get(req.Resource)
	if limit <= 0 {
		return &domain.QuotaCheckResult{Allowed: true, Limit: 0, Remaining: 0}, nil
	}

	period := time.Now().UTC().Format("2006-01")
	summary, err := s.usageRepo.GetSummary(ctx, req.TenantID, req.Resource, period)
	if err != nil {
		return nil, fmt.Errorf("get usage summary: %w", err)
	}

	remaining := limit - summary.Total
	allowed := summary.Total+req.RequestedAmount <= limit

	return &domain.QuotaCheckResult{
		Allowed:   allowed,
		Used:      summary.Total,
		Limit:     limit,
		Remaining: math.Max(0, remaining),
	}, nil
}

func (s *billingService) GetUsageSummary(ctx context.Context, tenantID, period string) (*UsageSummaryResponse, error) {
	if err := s.EnsureSubscription(ctx, tenantID); err != nil {
		return nil, err
	}

	resolvedPeriod := resolvePeriod(period)

	summaries, err := s.usageRepo.GetSummaries(ctx, tenantID, resolvedPeriod)
	if err != nil {
		return nil, fmt.Errorf("get summaries: %w", err)
	}

	sub, _ := s.subRepo.GetSubscription(ctx, tenantID)
	planID := "free"
	if sub != nil {
		planID = sub.PlanID
	}

	usage := make(map[domain.ResourceType]float64)
	for _, s := range summaries {
		usage[s.Resource] = s.Total
	}

	return &UsageSummaryResponse{
		TenantID: tenantID,
		Period:   resolvedPeriod,
		Usage:    usage,
		PlanID:   planID,
	}, nil
}

func (s *billingService) GetDailyUsage(ctx context.Context, tenantID string, resource domain.ResourceType, from, to string) ([]domain.UsageSummary, error) {
	return s.usageRepo.GetDailySummaries(ctx, tenantID, resource, from, to)
}

func (s *billingService) GetPlan(ctx context.Context, tenantID string) (*PlanResponse, error) {
	if err := s.EnsureSubscription(ctx, tenantID); err != nil {
		return nil, err
	}

	sub, err := s.subRepo.GetSubscription(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("get subscription: %w", err)
	}

	plan, err := s.planRepo.GetPlan(ctx, sub.PlanID)
	if err != nil {
		return nil, fmt.Errorf("get plan: %w", err)
	}

	return &PlanResponse{
		PlanID:  plan.PlanID,
		Name:    plan.Name,
		Limits:  plan.Limits,
		Pricing: plan.Pricing,
		Status:  string(sub.Status),
	}, nil
}

func (s *billingService) GetQuotaStatus(ctx context.Context, tenantID string) (*QuotaStatusResponse, error) {
	if err := s.EnsureSubscription(ctx, tenantID); err != nil {
		return nil, err
	}

	sub, err := s.subRepo.GetSubscription(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("get subscription: %w", err)
	}

	plan, err := s.planRepo.GetPlan(ctx, sub.PlanID)
	if err != nil {
		return nil, fmt.Errorf("get plan: %w", err)
	}

	period := time.Now().UTC().Format("2006-01")
	resources := []domain.ResourceType{
		domain.ResourceSTTMinutes,
		domain.ResourceStorageBytes,
		domain.ResourceAPICalls,
		domain.ResourceStreamingMinutes,
		domain.ResourceTTSCharacters,
	}

	var quotas []QuotaResource
	for _, r := range resources {
		limit := plan.Limits.Get(r)
		summary, _ := s.usageRepo.GetSummary(ctx, tenantID, r, period)
		used := float64(0)
		if summary != nil {
			used = summary.Total
		}
		remaining := math.Max(0, limit-used)
		pct := float64(0)
		if limit > 0 {
			pct = math.Round(used / limit * 10000) / 100
		}
		quotas = append(quotas, QuotaResource{
			Resource:  r,
			Used:      used,
			Limit:     limit,
			Remaining: remaining,
			Percent:   pct,
		})
	}

	return &QuotaStatusResponse{
		TenantID:  tenantID,
		PlanID:    sub.PlanID,
		Period:    period,
		Resources: quotas,
	}, nil
}

func (s *billingService) EnsureSubscription(ctx context.Context, tenantID string) error {
	sub, err := s.subRepo.GetSubscription(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("get subscription: %w", err)
	}
	if sub != nil {
		return nil
	}

	newSub := &domain.TenantSubscription{
		TenantID:  tenantID,
		PlanID:    "free",
		Status:    domain.StatusActive,
		StartedAt: time.Now().UTC(),
	}
	return s.subRepo.UpsertSubscription(ctx, newSub)
}

func (s *billingService) GetAllTenantsUsage(ctx context.Context) ([]TenantUsageInfo, error) {
	subs, err := s.subRepo.ListAllSubscriptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}

	period := time.Now().UTC().Format("2006-01")
	var results []TenantUsageInfo

	for _, sub := range subs {
		plan, err := s.planRepo.GetPlan(ctx, sub.PlanID)
		if err != nil {
			continue
		}

		sttSummary, _ := s.usageRepo.GetSummary(ctx, sub.TenantID, domain.ResourceSTTMinutes, period)
		sttUsed := float64(0)
		if sttSummary != nil {
			sttUsed = sttSummary.Total
		}

		ttsSummary, _ := s.usageRepo.GetSummary(ctx, sub.TenantID, domain.ResourceTTSCharacters, period)
		ttsUsed := float64(0)
		if ttsSummary != nil {
			ttsUsed = ttsSummary.Total
		}

		results = append(results, TenantUsageInfo{
			TenantID:           sub.TenantID,
			PlanID:             sub.PlanID,
			PlanName:           plan.Name,
			STTMinutesUsed:     sttUsed,
			STTMinutesLimit:    plan.Limits.STTMinutes,
			TTSCharactersUsed:  ttsUsed,
			TTSCharactersLimit: plan.Limits.TTSCharacters,
		})
	}

	return results, nil
}

func resolvePeriod(period string) string {
	now := time.Now().UTC()
	switch period {
	case "current", "":
		return now.Format("2006-01")
	case "previous":
		return now.AddDate(0, -1, 0).Format("2006-01")
	default:
		return period
	}
}
