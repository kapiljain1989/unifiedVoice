package domain

import "time"

type ResourceType string

const (
	ResourceSTTMinutes       ResourceType = "stt_minutes"
	ResourceStorageBytes     ResourceType = "storage_bytes"
	ResourceAPICalls         ResourceType = "api_calls"
	ResourceStreamingMinutes ResourceType = "streaming_minutes"
	ResourceTTSCharacters    ResourceType = "tts_characters"
	ResourceAgentMinutes     ResourceType = "agent_minutes"
	ResourceCallMinutes      ResourceType = "call_minutes"
	ResourceCampaignMinutes  ResourceType = "campaign_minutes"
)

type UsageEvent struct {
	EventID    string                 `json:"event_id" db:"event_id"`
	TenantID   string                 `json:"tenant_id" db:"tenant_id"`
	Resource   ResourceType           `json:"resource" db:"resource"`
	Quantity   float64                `json:"quantity" db:"quantity"`
	JobID      string                 `json:"job_id,omitempty" db:"job_id"`
	Provider   string                 `json:"provider,omitempty" db:"provider"`
	Dimensions map[string]interface{} `json:"dimensions,omitempty" db:"dimensions"`
	CreatedAt  time.Time              `json:"created_at" db:"created_at"`
}

type UsageSummary struct {
	TenantID  string       `json:"tenant_id" db:"tenant_id"`
	Resource  ResourceType `json:"resource" db:"resource"`
	Period    string       `json:"period" db:"period"`
	Total     float64      `json:"total" db:"total"`
	Count     int64        `json:"count" db:"count"`
	UpdatedAt time.Time    `json:"updated_at" db:"updated_at"`
}

type PlanLimits struct {
	STTMinutes       float64 `json:"stt_minutes"`
	StorageBytes     float64 `json:"storage_bytes"`
	APICalls         float64 `json:"api_calls"`
	StreamingMinutes float64 `json:"streaming_minutes"`
	TTSCharacters    float64 `json:"tts_characters"`
	AgentMinutes     float64 `json:"agent_minutes"`
	CallMinutes      float64 `json:"call_minutes"`
	CampaignMinutes  float64 `json:"campaign_minutes"`
}

func (l PlanLimits) Get(resource ResourceType) float64 {
	switch resource {
	case ResourceSTTMinutes:
		return l.STTMinutes
	case ResourceStorageBytes:
		return l.StorageBytes
	case ResourceAPICalls:
		return l.APICalls
	case ResourceStreamingMinutes:
		return l.StreamingMinutes
	case ResourceTTSCharacters:
		return l.TTSCharacters
	case ResourceAgentMinutes:
		return l.AgentMinutes
	case ResourceCallMinutes:
		return l.CallMinutes
	case ResourceCampaignMinutes:
		return l.CampaignMinutes
	default:
		return 0
	}
}

type PlanPricing struct {
	MonthlyPriceCents     int     `json:"monthly_price_cents"`
	STTPerMinuteCents     float64 `json:"stt_per_minute_cents,omitempty"`
	StoragePerGBMonthCents float64 `json:"storage_per_gb_month_cents,omitempty"`
}

type Plan struct {
	PlanID    string      `json:"plan_id" db:"plan_id"`
	Name      string      `json:"name" db:"name"`
	Limits    PlanLimits  `json:"limits"`
	Pricing   PlanPricing `json:"pricing"`
	IsActive  bool        `json:"is_active" db:"is_active"`
	CreatedAt time.Time   `json:"created_at" db:"created_at"`
}

type SubscriptionStatus string

const (
	StatusActive    SubscriptionStatus = "active"
	StatusSuspended SubscriptionStatus = "suspended"
	StatusExpired   SubscriptionStatus = "expired"
)

type TenantSubscription struct {
	TenantID  string             `json:"tenant_id" db:"tenant_id"`
	PlanID    string             `json:"plan_id" db:"plan_id"`
	Status    SubscriptionStatus `json:"status" db:"status"`
	StartedAt time.Time          `json:"started_at" db:"started_at"`
	ExpiresAt *time.Time         `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt time.Time          `json:"created_at" db:"created_at"`
	UpdatedAt time.Time          `json:"updated_at" db:"updated_at"`
}

type QuotaCheckRequest struct {
	TenantID        string       `json:"tenant_id"`
	Resource        ResourceType `json:"resource"`
	RequestedAmount float64      `json:"requested_amount"`
}

type QuotaCheckResult struct {
	Allowed   bool    `json:"allowed"`
	Used      float64 `json:"used"`
	Limit     float64 `json:"limit"`
	Remaining float64 `json:"remaining"`
}

type QuotaAlert struct {
	TenantID         string       `json:"tenant_id"`
	Resource         ResourceType `json:"resource"`
	ThresholdPercent int          `json:"threshold_percent"`
	Used             float64      `json:"used"`
	Limit            float64      `json:"limit"`
	Period           string       `json:"period"`
	Timestamp        time.Time    `json:"timestamp"`
}
