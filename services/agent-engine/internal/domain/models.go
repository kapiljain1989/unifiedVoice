package domain

import (
	"encoding/json"
	"time"
)

type AgentStatus string

const (
	AgentDraft    AgentStatus = "draft"
	AgentDeployed AgentStatus = "deployed"
	AgentPaused   AgentStatus = "paused"
	AgentArchived AgentStatus = "archived"
)

type Agent struct {
	AgentID         string        `json:"agent_id" db:"agent_id"`
	TenantID        string        `json:"tenant_id" db:"tenant_id"`
	CreatedBy       string        `json:"created_by" db:"created_by"`
	Name            string        `json:"name" db:"name"`
	Description     string        `json:"description" db:"description"`
	Status          AgentStatus   `json:"status" db:"status"`
	DeployedVersion *int          `json:"deployed_version,omitempty" db:"deployed_version"`
	EndpointSlug    *string       `json:"endpoint_slug,omitempty" db:"endpoint_slug"`
	Tags            []string      `json:"tags" db:"tags"`
	Settings        AgentSettings `json:"settings" db:"settings"`
	CreatedAt       time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at" db:"updated_at"`
}

type AgentSettings struct {
	MaxSessionDurationS   int    `json:"max_session_duration_s"`
	MaxTurnsPerSession    int    `json:"max_turns_per_session"`
	MaxConcurrentSessions int    `json:"max_concurrent_sessions"`
	GreetingText          string `json:"greeting_text"`
	IdleTimeoutS          int    `json:"idle_timeout_s"`
	AudioFormat           string `json:"audio_format"`
	SampleRate            int    `json:"sample_rate"`
}

type AgentVersion struct {
	VersionID        string            `json:"version_id" db:"version_id"`
	AgentID          string            `json:"agent_id" db:"agent_id"`
	TenantID         string            `json:"tenant_id" db:"tenant_id"`
	Version          int               `json:"version" db:"version"`
	GraphData        GraphDefinition   `json:"graph_data" db:"graph_data"`
	NodeCount        int               `json:"node_count" db:"node_count"`
	EdgeCount        int               `json:"edge_count" db:"edge_count"`
	IsValid          bool              `json:"is_valid" db:"is_valid"`
	ValidationErrors []ValidationError `json:"validation_errors" db:"validation_errors"`
	ChangeSummary    string            `json:"change_summary" db:"change_summary"`
	CreatedBy        string            `json:"created_by" db:"created_by"`
	CreatedAt        time.Time         `json:"created_at" db:"created_at"`
}

type SessionStatus string

const (
	SessionConnecting SessionStatus = "connecting"
	SessionActive     SessionStatus = "active"
	SessionEnded      SessionStatus = "ended"
	SessionError      SessionStatus = "error"
	SessionRecovered  SessionStatus = "recovered"
)

type EndReason string

const (
	EndReasonUserHangup  EndReason = "user_hangup"
	EndReasonIdleTimeout EndReason = "idle_timeout"
	EndReasonMaxDuration EndReason = "max_duration"
	EndReasonAgentHangup EndReason = "agent_hangup"
	EndReasonError       EndReason = "error"
	EndReasonPodRestart  EndReason = "pod_restart"
)

type AgentSession struct {
	SessionID       string        `json:"session_id" db:"session_id"`
	AgentID         string        `json:"agent_id" db:"agent_id"`
	AgentVersion    int           `json:"agent_version" db:"agent_version"`
	TenantID        string        `json:"tenant_id" db:"tenant_id"`
	UserID          *string       `json:"user_id,omitempty" db:"user_id"`
	CallerIdentity  *string       `json:"caller_identity,omitempty" db:"caller_identity"`
	Status          SessionStatus `json:"status" db:"status"`
	EndReason       *EndReason    `json:"end_reason,omitempty" db:"end_reason"`
	TurnCount       int           `json:"turn_count" db:"turn_count"`
	TotalDurationMs int64         `json:"total_duration_ms" db:"total_duration_ms"`
	STTDurationMs   int64         `json:"stt_duration_ms" db:"stt_duration_ms"`
	LLMTokensUsed   int           `json:"llm_tokens_used" db:"llm_tokens_used"`
	TTSCharacters   int           `json:"tts_characters" db:"tts_characters"`
	ToolCallsCount  int           `json:"tool_calls_count" db:"tool_calls_count"`
	AvgTurnLatencyMs *int         `json:"avg_turn_latency_ms,omitempty" db:"avg_turn_latency_ms"`
	ClientInfo      ClientInfo    `json:"client_info" db:"client_info"`
	ErrorMessage    *string       `json:"error_message,omitempty" db:"error_message"`
	PodID           *string       `json:"pod_id,omitempty" db:"pod_id"`
	StartedAt       time.Time     `json:"started_at" db:"started_at"`
	EndedAt         *time.Time    `json:"ended_at,omitempty" db:"ended_at"`
	UpdatedAt       time.Time     `json:"updated_at" db:"updated_at"`
}

type ClientInfo struct {
	IP         string `json:"ip"`
	UserAgent  string `json:"user_agent"`
	SDKVersion string `json:"sdk_version"`
}

type SessionTurn struct {
	TurnID          string         `json:"turn_id" db:"turn_id"`
	SessionID       string         `json:"session_id" db:"session_id"`
	TenantID        string         `json:"tenant_id" db:"tenant_id"`
	TurnNumber      int            `json:"turn_number" db:"turn_number"`
	UserText        *string        `json:"user_text,omitempty" db:"user_text"`
	AgentText       *string        `json:"agent_text,omitempty" db:"agent_text"`
	WasInterrupted  bool           `json:"was_interrupted" db:"was_interrupted"`
	InterruptedAtChar *int         `json:"interrupted_at_char,omitempty" db:"interrupted_at_char"`
	ToolCalls       []TurnToolCall `json:"tool_calls" db:"tool_calls"`
	STTLatencyMs    *int           `json:"stt_latency_ms,omitempty" db:"stt_latency_ms"`
	LLMLatencyMs    *int           `json:"llm_latency_ms,omitempty" db:"llm_latency_ms"`
	TTSLatencyMs    *int           `json:"tts_latency_ms,omitempty" db:"tts_latency_ms"`
	TotalLatencyMs  *int           `json:"total_latency_ms,omitempty" db:"total_latency_ms"`
	LLMTokensIn     *int           `json:"llm_tokens_in,omitempty" db:"llm_tokens_in"`
	LLMTokensOut    *int           `json:"llm_tokens_out,omitempty" db:"llm_tokens_out"`
	TTSCharacters   *int           `json:"tts_characters,omitempty" db:"tts_characters"`
	StartedAt       time.Time      `json:"started_at" db:"started_at"`
	CompletedAt     *time.Time     `json:"completed_at,omitempty" db:"completed_at"`
}

type TurnToolCall struct {
	ToolName   string `json:"tool_name"`
	Arguments  string `json:"arguments"`
	Result     string `json:"result"`
	DurationMs int    `json:"duration_ms"`
	Status     string `json:"status"`
}

type CredentialType string

const (
	CredTypeMCPServer   CredentialType = "mcp_server"
	CredTypeRAGFlow     CredentialType = "ragflow"
	CredTypeLLMProvider CredentialType = "llm_provider"
	CredTypeSTTProvider CredentialType = "stt_provider"
	CredTypeTTSProvider CredentialType = "tts_provider"
	CredTypeDatabase    CredentialType = "database"
	CredTypeTelephony   CredentialType = "telephony"
)

type CredentialStatus string

const (
	CredStatusActive  CredentialStatus = "active"
	CredStatusRevoked CredentialStatus = "revoked"
	CredStatusExpired CredentialStatus = "expired"
)

type AgentCredential struct {
	CredentialID   string           `json:"credential_id" db:"credential_id"`
	TenantID       string           `json:"tenant_id" db:"tenant_id"`
	Name           string           `json:"name" db:"name"`
	CredentialType CredentialType   `json:"credential_type" db:"credential_type"`
	Provider       string           `json:"provider" db:"provider"`
	EncryptedData  []byte           `json:"-" db:"encrypted_data"`
	ConnectionConfig ConnectionConfig `json:"connection_config" db:"connection_config"`
	Status         CredentialStatus `json:"status" db:"status"`
	LastVerifiedAt *time.Time       `json:"last_verified_at,omitempty" db:"last_verified_at"`
	CreatedBy      string           `json:"created_by" db:"created_by"`
	CreatedAt      time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at" db:"updated_at"`
}

type DecryptedCredential struct {
	APIKey  string            `json:"api_key"`
	BaseURL string            `json:"base_url"`
	Extra   map[string]string `json:"extra,omitempty"`
}

type ConnectionConfig struct {
	Transport      string   `json:"transport,omitempty"`
	Command        string   `json:"command,omitempty"`
	Args           []string `json:"args,omitempty"`
	TimeoutS       int      `json:"timeout_s,omitempty"`
	MaxRetries     int      `json:"max_retries,omitempty"`
	HealthCheckURL string   `json:"health_check_url,omitempty"`
}

type DatabaseQuery struct {
	ID           string          `json:"id" db:"id"`
	TenantID     string          `json:"tenant_id" db:"tenant_id"`
	CredentialID string          `json:"credential_id" db:"credential_id"`
	Name         string          `json:"name" db:"name"`
	Description  string          `json:"description" db:"description"`
	SQLTemplate  string          `json:"sql_template" db:"sql_template"`
	Parameters   json.RawMessage `json:"parameters" db:"parameters"`
	CreatedBy    string          `json:"created_by" db:"created_by"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}

type QueryHistory struct {
	ID           string         `json:"id" db:"id"`
	TenantID     string         `json:"tenant_id" db:"tenant_id"`
	CredentialID string         `json:"credential_id" db:"credential_id"`
	UserID       string         `json:"user_id" db:"user_id"`
	NaturalQuery string         `json:"natural_query,omitempty" db:"natural_query"`
	GeneratedSQL string         `json:"generated_sql" db:"generated_sql"`
	RowCount     int            `json:"row_count" db:"row_count"`
	ExecutionMs  int            `json:"execution_ms" db:"execution_ms"`
	Status       string         `json:"status" db:"status"`
	ErrorMessage string         `json:"error_message,omitempty" db:"error_message"`
	Source       string         `json:"source" db:"source"`
	SavedQueryID string         `json:"saved_query_id,omitempty" db:"saved_query_id"`
	Feedback     *QueryFeedback `json:"feedback,omitempty"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at"`
}

type QueryFeedback struct {
	ID      string `json:"id" db:"id"`
	Rating  string `json:"rating" db:"rating"`
	Comment string `json:"comment,omitempty" db:"comment"`
}

type FeedbackStats struct {
	TotalQueries   int     `json:"total_queries"`
	RatedQueries   int     `json:"rated_queries"`
	GoodCount      int     `json:"good_count"`
	BadCount       int     `json:"bad_count"`
	AccuracyRate   float64 `json:"accuracy_rate"`
	TextToSQLTotal int     `json:"text_to_sql_total"`
	TextToSQLGood  int     `json:"text_to_sql_good"`
}

type SIPRoute struct {
	ID            string    `json:"id" db:"id"`
	TenantID      string    `json:"tenant_id" db:"tenant_id"`
	CredentialID  string    `json:"credential_id" db:"credential_id"`
	AgentID       string    `json:"agent_id" db:"agent_id"`
	PhoneNumber   string    `json:"phone_number" db:"phone_number"`
	Description   string    `json:"description" db:"description"`
	Active        bool      `json:"active" db:"active"`
	MaxConcurrent int       `json:"max_concurrent" db:"max_concurrent"`
	CreatedBy     string    `json:"created_by" db:"created_by"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type CallRecording struct {
	ID           string     `json:"id" db:"id"`
	TenantID     string     `json:"tenant_id" db:"tenant_id"`
	CallSID      string     `json:"call_sid" db:"call_sid"`
	AgentID      string     `json:"agent_id,omitempty" db:"agent_id"`
	Source       string     `json:"source" db:"source"`
	CallerURI    string     `json:"caller_uri,omitempty" db:"caller_uri"`
	CalleeURI    string     `json:"callee_uri,omitempty" db:"callee_uri"`
	RecordingURL string     `json:"recording_url,omitempty" db:"recording_url"`
	DurationS    int        `json:"duration_s" db:"duration_s"`
	StoragePath  string     `json:"storage_path,omitempty" db:"storage_path"`
	Channels     int        `json:"channels" db:"channels"`
	SampleRate   int        `json:"sample_rate" db:"sample_rate"`
	Status       string     `json:"status" db:"status"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

type AgentAnalytics struct {
	TotalSessions       int             `json:"total_sessions"`
	ActiveSessions      int             `json:"active_sessions"`
	AvgDurationS        float64         `json:"avg_duration_s"`
	AvgLatencyMs        float64         `json:"avg_latency_ms"`
	ErrorRate           float64         `json:"error_rate"`
	TotalTurns          int             `json:"total_turns"`
	AvgTurnsPerSession  float64         `json:"avg_turns_per_session"`
	SessionsByDay       []DayCount      `json:"sessions_by_day"`
}

type DayCount struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type AgentTemplate struct {
	TemplateID   string          `json:"template_id" db:"template_id"`
	Name         string          `json:"name" db:"name"`
	Description  string          `json:"description" db:"description"`
	Category     string          `json:"category" db:"category"`
	GraphData    GraphDefinition `json:"graph_data" db:"graph_data"`
	ThumbnailURL *string         `json:"thumbnail_url,omitempty" db:"thumbnail_url"`
	IsActive     bool            `json:"is_active" db:"is_active"`
	SortOrder    int             `json:"sort_order" db:"sort_order"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}
