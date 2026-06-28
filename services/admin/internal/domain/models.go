package domain

import "time"

type FeatureFlag struct {
	ID          string                 `json:"id" db:"id"`
	Key         string                 `json:"key" db:"key"`
	Description string                 `json:"description" db:"description"`
	Enabled     bool                   `json:"enabled" db:"enabled"`
	TenantID    *string                `json:"tenant_id,omitempty" db:"tenant_id"`
	Metadata    map[string]interface{} `json:"metadata" db:"metadata"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
}

type SystemConfig struct {
	Key         string    `json:"key" db:"key"`
	Value       string    `json:"value" db:"value"`
	Description string    `json:"description" db:"description"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	UpdatedBy   string    `json:"updated_by" db:"updated_by"`
}

type ServiceHealth struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Status    string `json:"status"`
	LatencyMs int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

type TenantInfo struct {
	TenantID        string  `json:"tenant_id"`
	OrgName         string  `json:"org_name"`
	PlanID          string  `json:"plan_id"`
	PlanName        string  `json:"plan_name"`
	STTMinutesUsed  float64 `json:"stt_minutes_used"`
	STTMinutesLimit float64 `json:"stt_minutes_limit"`
	MemberCount     int     `json:"member_count"`
}
