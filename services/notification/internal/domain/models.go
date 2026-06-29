package domain

import "time"

type WebhookRegistration struct {
	WebhookID string    `json:"webhook_id" db:"webhook_id"`
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	URL       string    `json:"url" db:"url"`
	Events    []string  `json:"events" db:"events"`
	Secret    string    `json:"-" db:"secret_hash"`
	Enabled   bool      `json:"enabled" db:"enabled"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Notification struct {
	NotificationID string     `json:"notification_id" db:"notification_id"`
	TenantID       string     `json:"tenant_id" db:"tenant_id"`
	UserID         string     `json:"user_id" db:"user_id"`
	Type           string     `json:"type" db:"type"`
	Title          string     `json:"title" db:"title"`
	Message        string     `json:"message,omitempty" db:"message"`
	ResourceID     string     `json:"resource_id,omitempty" db:"resource_id"`
	Read           bool       `json:"read" db:"read"`
	ReadAt         *time.Time `json:"read_at,omitempty" db:"read_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

type WebhookDelivery struct {
	DeliveryID     string     `json:"delivery_id" db:"delivery_id"`
	WebhookID      string     `json:"webhook_id" db:"webhook_id"`
	EventType      string     `json:"event_type" db:"event_type"`
	Status         string     `json:"status" db:"status"`
	HTTPStatus     int        `json:"http_status,omitempty" db:"http_status"`
	Attempt        int        `json:"attempt" db:"attempt"`
	PayloadSize    int        `json:"payload_size" db:"payload_size"`
	ResponseTimeMs int64      `json:"response_time_ms,omitempty" db:"response_time_ms"`
	Error          string     `json:"error,omitempty" db:"error"`
	NextRetryAt    *time.Time `json:"next_retry_at,omitempty" db:"next_retry_at"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty" db:"delivered_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}
