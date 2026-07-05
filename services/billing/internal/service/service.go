package service

import (
	"context"

	"github.com/unifiedvoice/services/billing/internal/domain"
)

type BillingService interface {
	RecordJobUsage(ctx context.Context, jobID, tenantID, status string, durationMs int64) error
	RecordTTSUsage(ctx context.Context, requestID, tenantID string, characters int) error
	RecordAgentUsage(ctx context.Context, sessionID, tenantID string, durationMs int64, ttsCharacters int) error
	RecordCallUsage(ctx context.Context, callID, tenantID string, durationSec int, sttMinutes float64) error
	RecordCampaignUsage(ctx context.Context, agentID, tenantID string, totalTasks int, totalDurationMs int64) error
	GetUsageSummary(ctx context.Context, tenantID, period string) (*UsageSummaryResponse, error)
	GetDailyUsage(ctx context.Context, tenantID string, resource domain.ResourceType, from, to string) ([]domain.UsageSummary, error)
	GetPlan(ctx context.Context, tenantID string) (*PlanResponse, error)
	GetQuotaStatus(ctx context.Context, tenantID string) (*QuotaStatusResponse, error)
	CheckQuota(ctx context.Context, req domain.QuotaCheckRequest) (*domain.QuotaCheckResult, error)
	EnsureSubscription(ctx context.Context, tenantID string) error
	GetAllTenantsUsage(ctx context.Context) ([]TenantUsageInfo, error)
}

type TenantUsageInfo struct {
	TenantID             string  `json:"tenant_id"`
	PlanID               string  `json:"plan_id"`
	PlanName             string  `json:"plan_name"`
	STTMinutesUsed       float64 `json:"stt_minutes_used"`
	STTMinutesLimit      float64 `json:"stt_minutes_limit"`
	TTSCharactersUsed    float64 `json:"tts_characters_used"`
	TTSCharactersLimit   float64 `json:"tts_characters_limit"`
	AgentMinutesUsed     float64 `json:"agent_minutes_used"`
	AgentMinutesLimit    float64 `json:"agent_minutes_limit"`
	CallMinutesUsed      float64 `json:"call_minutes_used"`
	CallMinutesLimit     float64 `json:"call_minutes_limit"`
	CampaignMinutesUsed  float64 `json:"campaign_minutes_used"`
	CampaignMinutesLimit float64 `json:"campaign_minutes_limit"`
}

type UsageSummaryResponse struct {
	TenantID string                       `json:"tenant_id"`
	Period   string                       `json:"period"`
	Usage    map[domain.ResourceType]float64 `json:"usage"`
	PlanID   string                       `json:"plan_id"`
}

type PlanResponse struct {
	PlanID  string            `json:"plan_id"`
	Name    string            `json:"name"`
	Limits  domain.PlanLimits `json:"limits"`
	Pricing domain.PlanPricing `json:"pricing"`
	Status  string            `json:"status"`
}

type QuotaResource struct {
	Resource  domain.ResourceType `json:"resource"`
	Used      float64             `json:"used"`
	Limit     float64             `json:"limit"`
	Remaining float64             `json:"remaining"`
	Percent   float64             `json:"percent"`
}

type QuotaStatusResponse struct {
	TenantID  string          `json:"tenant_id"`
	PlanID    string          `json:"plan_id"`
	Period    string          `json:"period"`
	Resources []QuotaResource `json:"resources"`
}
