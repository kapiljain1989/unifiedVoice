package domain

import (
	"encoding/json"
	"time"
)

// AgentStatus represents the lifecycle state of an agent.
// Valid values are: draft, deployed, paused, archived.
type AgentStatus string

const (
	// AgentDraft indicates the agent is in development and not available for sessions.
	AgentDraft AgentStatus = "draft"
	// AgentDeployed indicates the agent is live and accepting sessions.
	AgentDeployed AgentStatus = "deployed"
	// AgentPaused indicates the agent is temporarily unavailable for new sessions.
	AgentPaused AgentStatus = "paused"
	// AgentArchived indicates the agent has been retired and is no longer available.
	AgentArchived AgentStatus = "archived"
)

// Agent represents a voice agent in the system.
// An agent is a container for versioned execution graphs and shared settings.
//
// Example JSON:
//
//	{
//	  "agent_id": "agent_123",
//	  "tenant_id": "tenant_456",
//	  "created_by": "user_789",
//	  "name": "Customer Support Bot",
//	  "description": "Handles billing inquiries",
//	  "status": "deployed",
//	  "deployed_version": 2,
//	  "endpoint_slug": "support-bot",
//	  "settings": {...},
//	  "created_at": "2026-07-01T10:00:00Z",
//	  "updated_at": "2026-07-05T15:30:00Z"
//	}
type Agent struct {
	// AgentID is the unique identifier for this agent.
	AgentID string `json:"agent_id" db:"agent_id"`
	// TenantID identifies the tenant that owns this agent.
	TenantID string `json:"-" db:"tenant_id"`
	// CreatedBy is the user ID of who created this agent.
	CreatedBy string `json:"created_by" db:"created_by"`
	// Name is the human-readable name of the agent.
	Name string `json:"name" db:"name"`
	// Description provides details about the agent's purpose and capabilities.
	Description string `json:"description" db:"description"`
	// Status indicates the agent's lifecycle state.
	Status AgentStatus `json:"status" db:"status"`
	// DeployedVersion is the version currently in production (nil if not deployed).
	DeployedVersion *int `json:"deployed_version,omitempty" db:"deployed_version"`
	// EndpointSlug is a URL-friendly identifier for accessing the agent.
	EndpointSlug *string `json:"endpoint_slug,omitempty" db:"endpoint_slug"`
	// Tags are arbitrary labels for organizing and filtering agents.
	Tags []string `json:"tags" db:"tags"`
	// Settings contains agent-wide configuration (session limits, audio format, etc.).
	Settings AgentSettings `json:"settings" db:"settings"`
	// CreatedAt is the timestamp when the agent was created.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// UpdatedAt is the timestamp of the last modification.
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// AgentSettings contains agent-wide configuration that applies to all sessions.
//
// Example JSON:
//
//	{
//	  "max_session_duration_s": 1800,
//	  "max_turns_per_session": 100,
//	  "max_concurrent_sessions": 50,
//	  "greeting_text": "Welcome to support",
//	  "idle_timeout_s": 300,
//	  "audio_format": "wav",
//	  "sample_rate": 16000
//	}
type AgentSettings struct {
	// MaxSessionDurationS is the maximum duration of a session in seconds.
	MaxSessionDurationS int `json:"max_session_duration_s"`
	// MaxTurnsPerSession limits the number of user/agent interactions per session.
	MaxTurnsPerSession int `json:"max_turns_per_session"`
	// MaxConcurrentSessions limits how many sessions can run simultaneously.
	MaxConcurrentSessions int `json:"max_concurrent_sessions"`
	// GreetingText is an optional welcome message played at session start.
	GreetingText string `json:"greeting_text"`
	// IdleTimeoutS is the inactivity timeout before the session is terminated.
	IdleTimeoutS int `json:"idle_timeout_s"`
	// AudioFormat is the audio codec (e.g., "wav", "mp3", "pcm").
	AudioFormat string `json:"audio_format"`
	// SampleRate is the audio sample rate in Hz (e.g., 16000, 8000).
	SampleRate int `json:"sample_rate"`
}

// AgentVersion represents a snapshot of an agent's execution graph.
// Each version is immutable and can be independently deployed.
//
// Example JSON:
//
//	{
//	  "version_id": "version_abc123",
//	  "agent_id": "agent_123",
//	  "tenant_id": "tenant_456",
//	  "version": 2,
//	  "graph_data": {...},
//	  "node_count": 8,
//	  "edge_count": 7,
//	  "is_valid": true,
//	  "validation_errors": [],
//	  "change_summary": "Added DTMF node for menu selection",
//	  "created_by": "user_789",
//	  "created_at": "2026-07-05T14:22:00Z"
//	}
type AgentVersion struct {
	// VersionID is the unique identifier for this version.
	VersionID string `json:"version_id" db:"version_id"`
	// AgentID is the parent agent this version belongs to.
	AgentID string `json:"agent_id" db:"agent_id"`
	// TenantID identifies the tenant that owns this version.
	TenantID string `json:"-" db:"tenant_id"`
	// Version is the sequential version number (incrementing from 1).
	Version int `json:"version" db:"version"`
	// GraphData is the visual execution graph definition.
	GraphData GraphDefinition `json:"graph_data" db:"graph_data"`
	// NodeCount is the total number of nodes in the graph.
	NodeCount int `json:"node_count" db:"node_count"`
	// EdgeCount is the total number of edges in the graph.
	EdgeCount int `json:"edge_count" db:"edge_count"`
	// IsValid indicates whether the graph passed validation.
	IsValid bool `json:"is_valid" db:"is_valid"`
	// ValidationErrors contains any validation failures (empty if IsValid is true).
	ValidationErrors []ValidationError `json:"validation_errors" db:"validation_errors"`
	// ChangeSummary describes what changed in this version.
	ChangeSummary string `json:"change_summary" db:"change_summary"`
	// CreatedBy is the user ID of who created this version.
	CreatedBy string `json:"created_by" db:"created_by"`
	// CreatedAt is the timestamp when this version was created.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// SessionStatus represents the lifecycle state of an agent session.
// Valid values are: connecting, active, ended, error, recovered.
type SessionStatus string

const (
	// SessionConnecting indicates the session is being established.
	SessionConnecting SessionStatus = "connecting"
	// SessionActive indicates the session is live and processing.
	SessionActive SessionStatus = "active"
	// SessionEnded indicates the session has terminated normally.
	SessionEnded SessionStatus = "ended"
	// SessionError indicates the session terminated due to an error.
	SessionError SessionStatus = "error"
	// SessionRecovered indicates a disconnected session has been restored.
	SessionRecovered SessionStatus = "recovered"
)

// EndReason indicates why a session terminated.
// Valid values are: user_hangup, idle_timeout, max_duration, agent_hangup, error, pod_restart.
type EndReason string

const (
	// EndReasonUserHangup indicates the user hung up or disconnected.
	EndReasonUserHangup EndReason = "user_hangup"
	// EndReasonIdleTimeout indicates the session ended due to inactivity.
	EndReasonIdleTimeout EndReason = "idle_timeout"
	// EndReasonMaxDuration indicates the session reached maximum duration.
	EndReasonMaxDuration EndReason = "max_duration"
	// EndReasonAgentHangup indicates the agent terminated the session.
	EndReasonAgentHangup EndReason = "agent_hangup"
	// EndReasonError indicates the session ended due to a fatal error.
	EndReasonError EndReason = "error"
	// EndReasonPodRestart indicates the session was lost due to pod restart.
	EndReasonPodRestart EndReason = "pod_restart"
)

// AgentSession represents a single conversation session with an agent.
// It tracks session state, metrics, and call details.
//
// Example JSON:
//
//	{
//	  "session_id": "session_123",
//	  "agent_id": "agent_456",
//	  "agent_version": 2,
//	  "tenant_id": "tenant_789",
//	  "user_id": "user_111",
//	  "caller_identity": "+15551234567",
//	  "status": "ended",
//	  "end_reason": "user_hangup",
//	  "turn_count": 5,
//	  "total_duration_ms": 45000,
//	  "stt_duration_ms": 5000,
//	  "llm_tokens_used": 250,
//	  "started_at": "2026-07-05T10:30:00Z",
//	  "ended_at": "2026-07-05T10:31:45Z"
//	}
type AgentSession struct {
	// SessionID is the unique identifier for this session.
	SessionID string `json:"session_id" db:"session_id"`
	// AgentID is the agent that handled this session.
	AgentID string `json:"agent_id" db:"agent_id"`
	// AgentVersion is the agent version number that was deployed.
	AgentVersion int `json:"agent_version" db:"agent_version"`
	// TenantID identifies the tenant that owns this session.
	TenantID string `json:"-" db:"tenant_id"`
	// UserID is the authenticated user ID (nil for anonymous sessions).
	UserID *string `json:"user_id,omitempty" db:"user_id"`
	// CallerIdentity is the caller's phone number or identifier (for SIP calls).
	CallerIdentity *string `json:"caller_identity,omitempty" db:"caller_identity"`
	// Status is the current session state.
	Status SessionStatus `json:"status" db:"status"`
	// EndReason indicates why the session ended (nil if still active).
	EndReason *EndReason `json:"end_reason,omitempty" db:"end_reason"`
	// TurnCount is the total number of user/agent interaction turns.
	TurnCount int `json:"turn_count" db:"turn_count"`
	// TotalDurationMs is the total session duration in milliseconds.
	TotalDurationMs int64 `json:"total_duration_ms" db:"total_duration_ms"`
	// STTDurationMs is the cumulative time spent in speech-to-text processing.
	STTDurationMs int64 `json:"stt_duration_ms" db:"stt_duration_ms"`
	// LLMTokensUsed is the total LLM tokens consumed in this session.
	LLMTokensUsed int `json:"llm_tokens_used" db:"llm_tokens_used"`
	// TTSCharacters is the total characters processed by text-to-speech.
	TTSCharacters int `json:"tts_characters" db:"tts_characters"`
	// ToolCallsCount is the number of external tool invocations.
	ToolCallsCount int `json:"tool_calls_count" db:"tool_calls_count"`
	// AvgTurnLatencyMs is the average latency per turn in milliseconds.
	AvgTurnLatencyMs *int `json:"avg_turn_latency_ms,omitempty" db:"avg_turn_latency_ms"`
	// ClientInfo contains details about the client connection.
	ClientInfo ClientInfo `json:"client_info" db:"client_info"`
	// ErrorMessage contains details if the session ended with an error.
	ErrorMessage *string `json:"error_message,omitempty" db:"error_message"`
	// PodID identifies which Kubernetes pod handled this session.
	PodID *string `json:"pod_id,omitempty" db:"pod_id"`
	// StartedAt is the timestamp when the session began.
	StartedAt time.Time `json:"started_at" db:"started_at"`
	// EndedAt is the timestamp when the session terminated (nil if active).
	EndedAt *time.Time `json:"ended_at,omitempty" db:"ended_at"`
	// UpdatedAt is the timestamp of the last modification.
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// ClientInfo contains metadata about the client connection.
//
// Example JSON:
//
//	{
//	  "ip": "192.168.1.100",
//	  "user_agent": "unifiedvoice-sdk/1.2.3",
//	  "sdk_version": "1.2.3"
//	}
type ClientInfo struct {
	// IP is the client's IP address.
	IP string `json:"ip"`
	// UserAgent is the client's user agent string.
	UserAgent string `json:"user_agent"`
	// SDKVersion is the version of the SDK used by the client.
	SDKVersion string `json:"sdk_version"`
}

// SessionTurn represents a single user/agent interaction within a session.
// Each turn captures one complete cycle of user input → agent processing → agent output.
//
// Example JSON:
//
//	{
//	  "turn_id": "turn_001",
//	  "session_id": "session_123",
//	  "tenant_id": "tenant_456",
//	  "turn_number": 1,
//	  "user_text": "Can I reschedule my appointment?",
//	  "agent_text": "Of course! Let me check your calendar.",
//	  "was_interrupted": false,
//	  "tool_calls": [],
//	  "stt_latency_ms": 1000,
//	  "llm_latency_ms": 500,
//	  "tts_latency_ms": 2000,
//	  "llm_tokens_in": 150,
//	  "llm_tokens_out": 50,
//	  "tts_characters": 40,
//	  "started_at": "2026-07-05T10:30:00Z",
//	  "completed_at": "2026-07-05T10:30:04Z"
//	}
type SessionTurn struct {
	// TurnID is the unique identifier for this turn.
	TurnID string `json:"turn_id" db:"turn_id"`
	// SessionID identifies the parent session.
	SessionID string `json:"session_id" db:"session_id"`
	// TenantID identifies the tenant that owns this turn.
	TenantID string `json:"-" db:"tenant_id"`
	// TurnNumber is the sequential turn number within the session (1-indexed).
	TurnNumber int `json:"turn_number" db:"turn_number"`
	// UserText is the user's input transcribed to text (nil if turn is incomplete).
	UserText *string `json:"user_text,omitempty" db:"user_text"`
	// AgentText is the agent's response text (nil if turn is incomplete).
	AgentText *string `json:"agent_text,omitempty" db:"agent_text"`
	// WasInterrupted indicates whether the agent was interrupted by the user.
	WasInterrupted bool `json:"was_interrupted" db:"was_interrupted"`
	// InterruptedAtChar is the character position where interruption occurred (if WasInterrupted is true).
	InterruptedAtChar *int `json:"interrupted_at_char,omitempty" db:"interrupted_at_char"`
	// ToolCalls is a list of external tools invoked during this turn.
	ToolCalls []TurnToolCall `json:"tool_calls" db:"tool_calls"`
	// STTLatencyMs is the time spent in speech-to-text processing.
	STTLatencyMs *int `json:"stt_latency_ms,omitempty" db:"stt_latency_ms"`
	// LLMLatencyMs is the time spent in LLM processing.
	LLMLatencyMs *int `json:"llm_latency_ms,omitempty" db:"llm_latency_ms"`
	// TTSLatencyMs is the time spent in text-to-speech processing.
	TTSLatencyMs *int `json:"tts_latency_ms,omitempty" db:"tts_latency_ms"`
	// TotalLatencyMs is the total time from user input to agent output.
	TotalLatencyMs *int `json:"total_latency_ms,omitempty" db:"total_latency_ms"`
	// LLMTokensIn is the number of input tokens consumed by the LLM.
	LLMTokensIn *int `json:"llm_tokens_in,omitempty" db:"llm_tokens_in"`
	// LLMTokensOut is the number of output tokens generated by the LLM.
	LLMTokensOut *int `json:"llm_tokens_out,omitempty" db:"llm_tokens_out"`
	// TTSCharacters is the number of characters processed by text-to-speech.
	TTSCharacters *int `json:"tts_characters,omitempty" db:"tts_characters"`
	// StartedAt is the timestamp when the turn began.
	StartedAt time.Time `json:"started_at" db:"started_at"`
	// CompletedAt is the timestamp when the turn completed (nil if incomplete).
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

// TurnToolCall represents a single tool invocation during a turn.
//
// Example JSON:
//
//	{
//	  "tool_name": "schedule_appointment",
//	  "arguments": "{\"date\": \"2026-07-10\", \"time\": \"14:00\"}",
//	  "result": "{\"appointment_id\": \"apt_123\", \"confirmed\": true}",
//	  "duration_ms": 450,
//	  "status": "success"
//	}
type TurnToolCall struct {
	// ToolName is the name of the tool invoked.
	ToolName string `json:"tool_name"`
	// Arguments is the JSON-serialized arguments passed to the tool.
	Arguments string `json:"arguments"`
	// Result is the JSON-serialized result returned by the tool.
	Result string `json:"result"`
	// DurationMs is the time the tool took to execute.
	DurationMs int `json:"duration_ms"`
	// Status indicates the outcome (e.g., "success", "error", "timeout").
	Status string `json:"status"`
}

// CredentialType categorizes what service a credential provides access to.
// Valid values are: mcp_server, ragflow, llm_provider, stt_provider, tts_provider, database, telephony.
type CredentialType string

const (
	// CredTypeMCPServer indicates credentials for an MCP (Model Context Protocol) server.
	CredTypeMCPServer CredentialType = "mcp_server"
	// CredTypeRAGFlow indicates credentials for a RAGFlow knowledge base.
	CredTypeRAGFlow CredentialType = "ragflow"
	// CredTypeLLMProvider indicates credentials for an LLM provider (e.g., Anthropic, OpenAI).
	CredTypeLLMProvider CredentialType = "llm_provider"
	// CredTypeSTTProvider indicates credentials for a speech-to-text provider.
	CredTypeSTTProvider CredentialType = "stt_provider"
	// CredTypeTTSProvider indicates credentials for a text-to-speech provider.
	CredTypeTTSProvider CredentialType = "tts_provider"
	// CredTypeDatabase indicates credentials for a database connection.
	CredTypeDatabase CredentialType = "database"
	// CredTypeTelephony indicates credentials for a SIP/telephony provider.
	CredTypeTelephony CredentialType = "telephony"
)

// CredentialStatus indicates the operational state of a credential.
// Valid values are: active, revoked, expired.
type CredentialStatus string

const (
	// CredStatusActive indicates the credential is valid and usable.
	CredStatusActive CredentialStatus = "active"
	// CredStatusRevoked indicates the credential has been manually disabled.
	CredStatusRevoked CredentialStatus = "revoked"
	// CredStatusExpired indicates the credential has reached its expiration date.
	CredStatusExpired CredentialStatus = "expired"
)

// CredentialScope distinguishes platform-managed vs tenant-owned credentials.
type CredentialScope string

const (
	CredScopePlatform CredentialScope = "platform"
	CredScopeTenant   CredentialScope = "tenant"
)

// AgentCredential stores sensitive authentication data for external services.
// The EncryptedData field is never exposed in JSON responses.
//
// Example JSON (without encrypted data):
//
//	{
//	  "credential_id": "cred_123",
//	  "tenant_id": "tenant_456",
//	  "name": "Anthropic API Key",
//	  "credential_type": "llm_provider",
//	  "provider": "anthropic",
//	  "connection_config": {"timeout_s": 30, "max_retries": 3},
//	  "status": "active",
//	  "created_by": "user_789",
//	  "created_at": "2026-07-01T12:00:00Z"
//	}
type AgentCredential struct {
	// CredentialID is the unique identifier for this credential.
	CredentialID string `json:"credential_id" db:"credential_id"`
	// TenantID identifies the tenant that owns this credential.
	TenantID string `json:"-" db:"tenant_id"`
	// Name is a human-readable label for the credential.
	Name string `json:"name" db:"name"`
	// CredentialType categorizes what service this credential provides access to.
	CredentialType CredentialType `json:"credential_type" db:"credential_type"`
	// Provider is the specific provider name (e.g., "anthropic", "openai", "elevenlabs").
	Provider string `json:"provider" db:"provider"`
	// EncryptedData is the encrypted secret (API key, password, etc.) - never exposed in JSON.
	EncryptedData []byte `json:"-" db:"encrypted_data"`
	// ConnectionConfig contains optional connection parameters (timeouts, retries, etc.).
	ConnectionConfig ConnectionConfig `json:"connection_config" db:"connection_config"`
	// Scope is "platform" (super_admin managed, shared) or "tenant" (owner managed, private).
	Scope CredentialScope `json:"scope" db:"scope"`
	// Status indicates whether the credential is usable.
	Status CredentialStatus `json:"status" db:"status"`
	// LastVerifiedAt is when the credential was last tested (nil if never verified).
	LastVerifiedAt *time.Time `json:"last_verified_at,omitempty" db:"last_verified_at"`
	// CreatedBy is the user ID of who created this credential.
	CreatedBy string `json:"created_by" db:"created_by"`
	// CreatedAt is the timestamp when the credential was created.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// UpdatedAt is the timestamp of the last modification.
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// DecryptedCredential represents the decrypted contents of an AgentCredential.
// Used internally to access the actual secret data.
//
// Example JSON:
//
//	{
//	  "api_key": "sk-ant-v1-...",
//	  "base_url": "https://api.anthropic.com",
//	  "extra": {"model": "claude-opus"}
//	}
type DecryptedCredential struct {
	// APIKey is the primary authentication secret (API key, token, password).
	APIKey string `json:"api_key"`
	// BaseURL is the service endpoint URL (optional, provider-specific).
	BaseURL string `json:"base_url"`
	// Extra contains additional configuration key-value pairs.
	Extra map[string]string `json:"extra,omitempty"`
}

// TenantSetting maps a purpose (e.g. "voice", "text-to-sql") to a credential + model + config.
type TenantSetting struct {
	TenantID     string            `json:"tenant_id" db:"tenant_id"`
	Purpose      string            `json:"purpose" db:"purpose"`
	CredentialID string            `json:"credential_id" db:"credential_id"`
	Model        string            `json:"model" db:"model"`
	Config       map[string]string `json:"config" db:"config"`
	CreatedAt    time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at" db:"updated_at"`
}

// LLMUsageRecord tracks a single LLM request for billing and analytics.
type LLMUsageRecord struct {
	TenantID         string `json:"tenant_id" db:"tenant_id"`
	CredentialID     string `json:"credential_id" db:"credential_id"`
	Scope            string `json:"scope" db:"scope"`
	Purpose          string `json:"purpose" db:"purpose"`
	Provider         string `json:"provider" db:"provider"`
	Model            string `json:"model" db:"model"`
	PromptTokens     int    `json:"prompt_tokens" db:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens" db:"completion_tokens"`
	TotalTokens      int    `json:"total_tokens" db:"total_tokens"`
	LatencyMs        int    `json:"latency_ms" db:"latency_ms"`
	Status           string `json:"status" db:"status"`
}

// LLMUsageSummary aggregates usage stats for a time period.
type LLMUsageSummary struct {
	Purpose          string `json:"purpose" db:"purpose"`
	Provider         string `json:"provider" db:"provider"`
	Model            string `json:"model" db:"model"`
	Scope            string `json:"scope" db:"scope"`
	RequestCount     int    `json:"request_count" db:"request_count"`
	TotalTokens      int    `json:"total_tokens" db:"total_tokens"`
	PromptTokens     int    `json:"prompt_tokens" db:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens" db:"completion_tokens"`
}

// ConnectionConfig specifies optional parameters for connecting to external services.
//
// Example JSON:
//
//	{
//	  "transport": "http",
//	  "timeout_s": 30,
//	  "max_retries": 3,
//	  "health_check_url": "https://api.example.com/health"
//	}
type ConnectionConfig struct {
	// Transport specifies the connection type (e.g., "http", "grpc", "stdio").
	Transport string `json:"transport,omitempty"`
	// Command is the command to execute (for stdio-based connections like MCP).
	Command string `json:"command,omitempty"`
	// Args are command-line arguments for the executable.
	Args []string `json:"args,omitempty"`
	// TimeoutS is the request timeout in seconds.
	TimeoutS int `json:"timeout_s,omitempty"`
	// MaxRetries is the maximum number of retry attempts.
	MaxRetries int `json:"max_retries,omitempty"`
	// HealthCheckURL is an endpoint to verify service availability.
	HealthCheckURL string `json:"health_check_url,omitempty"`
}

// DatabaseQuery represents a reusable database query template.
// Used by agents to avoid having to define SQL inline.
//
// Example JSON:
//
//	{
//	  "id": "query_123",
//	  "tenant_id": "tenant_456",
//	  "credential_id": "cred_789",
//	  "name": "Get User Appointments",
//	  "description": "Retrieve appointments for a given user",
//	  "sql_template": "SELECT * FROM appointments WHERE user_id = $1 LIMIT 10",
//	  "parameters": [{"name": "user_id", "type": "string"}],
//	  "created_by": "user_111",
//	  "created_at": "2026-07-01T10:00:00Z"
//	}
type DatabaseQuery struct {
	// ID is the unique identifier for this query.
	ID string `json:"id" db:"id"`
	// TenantID identifies the tenant that owns this query.
	TenantID string `json:"-" db:"tenant_id"`
	// CredentialID references the database credential to use.
	CredentialID string `json:"credential_id" db:"credential_id"`
	// Name is a human-readable name for the query.
	Name string `json:"name" db:"name"`
	// Description explains what the query does.
	Description string `json:"description" db:"description"`
	// SQLTemplate is the SQL statement with parameter placeholders.
	SQLTemplate string `json:"sql_template" db:"sql_template"`
	// Parameters describes the input parameters as JSON (schema for LLM).
	Parameters json.RawMessage `json:"parameters" db:"parameters"`
	// CreatedBy is the user ID of who created this query.
	CreatedBy string `json:"created_by" db:"created_by"`
	// CreatedAt is the timestamp when the query was created.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// UpdatedAt is the timestamp of the last modification.
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// QueryHistory tracks the execution of database queries for auditing and learning.
// Can be linked to user feedback to improve text-to-SQL generation.
//
// Example JSON:
//
//	{
//	  "id": "hist_123",
//	  "tenant_id": "tenant_456",
//	  "credential_id": "cred_789",
//	  "user_id": "user_111",
//	  "natural_query": "Show me all appointments tomorrow",
//	  "generated_sql": "SELECT * FROM appointments WHERE date = CURRENT_DATE + 1",
//	  "row_count": 5,
//	  "execution_ms": 45,
//	  "status": "success",
//	  "source": "agent_session",
//	  "feedback": {"rating": "good"},
//	  "created_at": "2026-07-05T10:30:00Z"
//	}
type QueryHistory struct {
	// ID is the unique identifier for this query execution record.
	ID string `json:"id" db:"id"`
	// TenantID identifies the tenant that owns this record.
	TenantID string `json:"-" db:"tenant_id"`
	// CredentialID identifies which database was queried.
	CredentialID string `json:"credential_id" db:"credential_id"`
	// UserID is the user who initiated the query (or the agent).
	UserID string `json:"user_id" db:"user_id"`
	// NaturalQuery is the original user request (for text-to-SQL queries).
	NaturalQuery string `json:"natural_query,omitempty" db:"natural_query"`
	// GeneratedSQL is the actual SQL that was executed.
	GeneratedSQL string `json:"generated_sql" db:"generated_sql"`
	// RowCount is the number of rows returned.
	RowCount int `json:"row_count" db:"row_count"`
	// ExecutionMs is the query execution time in milliseconds.
	ExecutionMs int `json:"execution_ms" db:"execution_ms"`
	// Status indicates the outcome ("success", "error", "timeout").
	Status string `json:"status" db:"status"`
	// ErrorMessage contains error details if Status is not "success".
	ErrorMessage string `json:"error_message,omitempty" db:"error_message"`
	// Source indicates where the query originated (e.g., "agent_session", "manual").
	Source string `json:"source" db:"source"`
	// SavedQueryID links to a DatabaseQuery if a template was used.
	SavedQueryID string `json:"saved_query_id,omitempty" db:"saved_query_id"`
	// Feedback contains optional user feedback for ML training.
	Feedback *QueryFeedback `json:"feedback,omitempty"`
	// CreatedAt is the timestamp when the query was executed.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// QueryFeedback captures user assessment of a query execution.
// Used to improve text-to-SQL model accuracy.
//
// Example JSON:
//
//	{
//	  "id": "feedback_123",
//	  "rating": "good",
//	  "comment": "Query was correct but slow"
//	}
type QueryFeedback struct {
	// ID is the unique identifier for this feedback.
	ID string `json:"id" db:"id"`
	// Rating indicates whether the query was correct ("good", "bad", "partial").
	Rating string `json:"rating" db:"rating"`
	// Comment is optional additional feedback from the user.
	Comment string `json:"comment,omitempty" db:"comment"`
}

// FeedbackStats aggregates query performance metrics for analysis.
//
// Example JSON:
//
//	{
//	  "total_queries": 100,
//	  "rated_queries": 75,
//	  "good_count": 60,
//	  "bad_count": 15,
//	  "accuracy_rate": 0.8,
//	  "text_to_sql_total": 50,
//	  "text_to_sql_good": 40
//	}
type FeedbackStats struct {
	// TotalQueries is the total number of queries executed.
	TotalQueries int `json:"total_queries"`
	// RatedQueries is the number of queries that received feedback.
	RatedQueries int `json:"rated_queries"`
	// GoodCount is the number of queries rated as correct.
	GoodCount int `json:"good_count"`
	// BadCount is the number of queries rated as incorrect.
	BadCount int `json:"bad_count"`
	// AccuracyRate is the percentage of correct queries (0.0 to 1.0).
	AccuracyRate float64 `json:"accuracy_rate"`
	// TextToSQLTotal is the total number of text-to-SQL queries.
	TextToSQLTotal int `json:"text_to_sql_total"`
	// TextToSQLGood is the number of correct text-to-SQL generations.
	TextToSQLGood int `json:"text_to_sql_good"`
}

// SIPRoute maps incoming SIP calls to an agent.
// Allows different phone numbers or SIP URIs to route to specific agents.
//
// Example JSON:
//
//	{
//	  "id": "route_123",
//	  "tenant_id": "tenant_456",
//	  "credential_id": "cred_789",
//	  "agent_id": "agent_111",
//	  "phone_number": "+15551234567",
//	  "description": "Customer support line",
//	  "active": true,
//	  "max_concurrent": 10,
//	  "created_by": "user_222",
//	  "created_at": "2026-07-01T12:00:00Z"
//	}
type SIPRoute struct {
	// ID is the unique identifier for this route.
	ID string `json:"id" db:"id"`
	// TenantID identifies the tenant that owns this route.
	TenantID string `json:"-" db:"tenant_id"`
	// CredentialID references the SIP server credentials.
	CredentialID string `json:"credential_id" db:"credential_id"`
	// AgentID is the agent that handles calls routed through this number.
	AgentID string `json:"agent_id" db:"agent_id"`
	// PhoneNumber is the phone number or SIP URI to monitor.
	PhoneNumber string `json:"phone_number" db:"phone_number"`
	// Description provides context about the route's purpose.
	Description string `json:"description" db:"description"`
	// Active indicates whether this route is enabled.
	Active bool `json:"active" db:"active"`
	// MaxConcurrent limits the number of simultaneous calls for this route.
	MaxConcurrent int `json:"max_concurrent" db:"max_concurrent"`
	// CreatedBy is the user ID of who created this route.
	CreatedBy string `json:"created_by" db:"created_by"`
	// CreatedAt is the timestamp when the route was created.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// UpdatedAt is the timestamp of the last modification.
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CallRecording tracks a single call's audio recording metadata.
// The actual audio file is stored separately in object storage.
//
// Example JSON:
//
//	{
//	  "id": "rec_123",
//	  "tenant_id": "tenant_456",
//	  "call_sid": "call_789",
//	  "agent_id": "agent_111",
//	  "source": "sip_gateway",
//	  "caller_uri": "sip:user@example.com",
//	  "callee_uri": "+15551234567",
//	  "recording_url": "s3://bucket/recordings/rec_123.wav",
//	  "duration_s": 300,
//	  "channels": 1,
//	  "sample_rate": 8000,
//	  "status": "completed",
//	  "created_at": "2026-07-05T10:30:00Z",
//	  "completed_at": "2026-07-05T10:35:00Z"
//	}
type CallRecording struct {
	// ID is the unique identifier for this recording.
	ID string `json:"id" db:"id"`
	// TenantID identifies the tenant that owns this recording.
	TenantID string `json:"-" db:"tenant_id"`
	// CallSID is the unique identifier for the SIP call.
	CallSID string `json:"call_sid" db:"call_sid"`
	// AgentID is the agent that handled the call (if applicable).
	AgentID string `json:"agent_id,omitempty" db:"agent_id"`
	// Source indicates where the call originated (e.g., "sip_gateway", "outbound").
	Source string `json:"source" db:"source"`
	// CallerURI is the caller's SIP URI or phone number.
	CallerURI string `json:"caller_uri,omitempty" db:"caller_uri"`
	// CalleeURI is the callee's SIP URI or phone number.
	CalleeURI string `json:"callee_uri,omitempty" db:"callee_uri"`
	// RecordingURL is the URL where the recording can be accessed or downloaded.
	RecordingURL string `json:"recording_url,omitempty" db:"recording_url"`
	// DurationS is the call duration in seconds.
	DurationS int `json:"duration_s" db:"duration_s"`
	// StoragePath is the internal path where the recording is stored.
	StoragePath string `json:"storage_path,omitempty" db:"storage_path"`
	// Channels is the number of audio channels (1 for mono, 2 for stereo).
	Channels int `json:"channels" db:"channels"`
	// SampleRate is the audio sample rate in Hz.
	SampleRate int `json:"sample_rate" db:"sample_rate"`
	// Status indicates the recording state ("in_progress", "completed", "failed").
	Status string `json:"status" db:"status"`
	// CreatedAt is the timestamp when recording started.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// CompletedAt is the timestamp when recording finished (nil if still recording).
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

// AgentAnalytics aggregates key metrics for an agent.
// Used for dashboard display and performance monitoring.
//
// Example JSON:
//
//	{
//	  "total_sessions": 1250,
//	  "active_sessions": 8,
//	  "avg_duration_s": 180,
//	  "avg_latency_ms": 450,
//	  "error_rate": 0.02,
//	  "total_turns": 5000,
//	  "avg_turns_per_session": 4.2,
//	  "sessions_by_day": [
//	    {"day": "2026-07-05", "count": 125},
//	    {"day": "2026-07-04", "count": 112}
//	  ]
//	}
type AgentAnalytics struct {
	// TotalSessions is the cumulative number of sessions.
	TotalSessions int `json:"total_sessions"`
	// ActiveSessions is the current number of ongoing sessions.
	ActiveSessions int `json:"active_sessions"`
	// AvgDurationS is the average session duration in seconds.
	AvgDurationS float64 `json:"avg_duration_s"`
	// AvgLatencyMs is the average turn latency in milliseconds.
	AvgLatencyMs float64 `json:"avg_latency_ms"`
	// ErrorRate is the proportion of sessions that ended with errors (0.0 to 1.0).
	ErrorRate float64 `json:"error_rate"`
	// TotalTurns is the cumulative number of interaction turns.
	TotalTurns int `json:"total_turns"`
	// AvgTurnsPerSession is the average number of turns per session.
	AvgTurnsPerSession float64 `json:"avg_turns_per_session"`
	// SessionsByDay is a time-series breakdown of sessions by calendar day.
	SessionsByDay []DayCount `json:"sessions_by_day"`
	// TalkMinutes summarizes total and average talk time.
	TalkMinutes TalkMinutesAnalytics `json:"talk_minutes"`
	// Transfers tracks call transfer metrics and destinations.
	Transfers TransferAnalytics `json:"transfers"`
	// Interruptions tracks barge-in / user interruption metrics.
	Interruptions InterruptionAnalytics `json:"interruptions"`
	// ToolUsage lists the most-used tools with call counts and latency.
	ToolUsage []ToolUsageMetric `json:"tool_usage"`
	// CostEstimate provides estimated LLM, TTS, and STT costs in USD.
	CostEstimate CostEstimate `json:"cost_estimate"`
	// CallOutcomes breaks down sessions by end reason.
	CallOutcomes []CallOutcomeMetric `json:"call_outcomes"`
	// LatencyTrend tracks daily average latency and response length.
	LatencyTrend []DayLatency `json:"latency_trend"`
	// FeedbackSummary aggregates satisfaction ratings from session feedback.
	FeedbackSummary FeedbackSummary `json:"feedback_summary"`
}

// DayCount represents a daily count metric (e.g., sessions per day).
//
// Example JSON:
//
//	{"day": "2026-07-05", "count": 125}
type DayCount struct {
	// Day is the calendar date in YYYY-MM-DD format.
	Day string `json:"day"`
	// Count is the metric value for that day.
	Count int `json:"count"`
}

// TalkMinutesAnalytics summarizes total and average talk time for an agent.
type TalkMinutesAnalytics struct {
	TotalMinutes float64 `json:"total_minutes"`
	AvgMinutes   float64 `json:"avg_minutes"`
}

// TransferAnalytics tracks call transfer metrics: total count, rate,
// blind vs attended breakdown, and top destinations.
type TransferAnalytics struct {
	TotalTransfers      int                   `json:"total_transfers"`
	TransferRate        float64               `json:"transfer_rate"`
	BlindTransfers      int                   `json:"blind_transfers"`
	AttendedTransfers   int                   `json:"attended_transfers"`
	TransferToHumanRate float64               `json:"transfer_to_human_rate"`
	TopDestinations     []TransferDestination `json:"top_destinations"`
}

// TransferDestination is a call transfer target with a count of how many
// times calls were transferred there.
type TransferDestination struct {
	Target string `json:"target"`
	Count  int    `json:"count"`
}

// InterruptionAnalytics tracks barge-in (user interruption) metrics.
type InterruptionAnalytics struct {
	TotalInterruptions int     `json:"total_interruptions"`
	BargeInRate        float64 `json:"barge_in_rate"`
	AvgInterruptPoint  float64 `json:"avg_interrupt_point"`
}

// ToolUsageMetric summarizes usage of a specific tool across sessions.
type ToolUsageMetric struct {
	ToolName     string  `json:"tool_name"`
	CallCount    int     `json:"call_count"`
	SuccessRate  float64 `json:"success_rate"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
}

// CostEstimate provides estimated costs based on LLM tokens, TTS characters,
// and STT duration using configurable per-unit rates.
type CostEstimate struct {
	LLMCostUSD   float64 `json:"llm_cost_usd"`
	TTSCostUSD   float64 `json:"tts_cost_usd"`
	STTCostUSD   float64 `json:"stt_cost_usd"`
	TotalCostUSD float64 `json:"total_cost_usd"`
}

// CallOutcomeMetric represents a breakdown of session end reasons.
type CallOutcomeMetric struct {
	EndReason string  `json:"end_reason"`
	Count     int     `json:"count"`
	Percent   float64 `json:"percent"`
}

// DayLatency tracks daily latency and response length trends.
type DayLatency struct {
	Day            string  `json:"day"`
	AvgLatencyMs   float64 `json:"avg_latency_ms"`
	AvgResponseLen float64 `json:"avg_response_len"`
}

// FeedbackSummary aggregates session feedback ratings for an agent.
// RatingCounts is indexed 0-4 corresponding to ratings 1-5.
type FeedbackSummary struct {
	TotalRatings    int     `json:"total_ratings"`
	AvgRating       float64 `json:"avg_rating"`
	RatingCounts    [5]int  `json:"rating_counts"`
	SatisfactionPct float64 `json:"satisfaction_pct"`
}

// SessionFeedback stores a user's satisfaction rating for a session,
// collected via DTMF survey or submitted via API.
type SessionFeedback struct {
	FeedbackID string    `json:"feedback_id" db:"feedback_id"`
	SessionID  string    `json:"session_id" db:"session_id"`
	AgentID    string    `json:"agent_id" db:"agent_id"`
	TenantID   string    `json:"-" db:"tenant_id"`
	Rating     int       `json:"rating" db:"rating"`
	Source     string    `json:"source" db:"source"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// AgentTemplate is a pre-built agent configuration that users can use as a starting point.
// Templates allow users to quickly create agents for common use cases.
//
// Example JSON:
//
//	{
//	  "template_id": "template_customer_support",
//	  "name": "Customer Support Agent",
//	  "description": "Handles general customer inquiries",
//	  "category": "customer_service",
//	  "graph_data": {...},
//	  "thumbnail_url": "https://cdn.example.com/template_icon.png",
//	  "is_active": true,
//	  "sort_order": 1,
//	  "created_at": "2026-07-01T00:00:00Z"
//	}
type AgentTemplate struct {
	// TemplateID is the unique identifier for this template.
	TemplateID string `json:"template_id" db:"template_id"`
	// Name is the human-readable name of the template.
	Name string `json:"name" db:"name"`
	// Description explains what the template is for.
	Description string `json:"description" db:"description"`
	// Category groups templates by use case (e.g., "customer_service", "hr", "technical_support").
	Category string `json:"category" db:"category"`
	// GraphData is the pre-configured execution graph.
	GraphData GraphDefinition `json:"graph_data" db:"graph_data"`
	// ThumbnailURL is the URL to a preview image for the template.
	ThumbnailURL *string `json:"thumbnail_url,omitempty" db:"thumbnail_url"`
	// IsActive indicates whether the template is available for use.
	IsActive bool `json:"is_active" db:"is_active"`
	// SortOrder controls the display order in template lists.
	SortOrder int `json:"sort_order" db:"sort_order"`
	// CreatedAt is the timestamp when the template was created.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
