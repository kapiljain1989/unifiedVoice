# Advanced Agent Node -- Low-Level Design (LLD) Document

## UnifiedVoice -- Visual Voice Agent Builder

**Status:** Implemented
**Date:** 2026-06-29
**Version:** 1.0
**Implementation Completed:** 2026-06-29 — All domain models, services, handlers, providers, integrations, and frontend components built
**Depends On:** [Agent Node HLD](./AGENT-NODE-HLD.md), [Agent Node Requirements](./AGENT-NODE-REQUIREMENTS.md)

---

## Table of Contents

1. Backend Domain Models
2. Backend Service Layer
3. Backend Repository Layer
4. Backend HTTP Handler
5. Backend WebSocket Handler
6. Integration Layer
7. Provider Layer
8. Frontend Component Specifications
9. Frontend WebSocket Hook
10. Infrastructure
11. Testing Strategy

---

# 1. Backend Domain Models

All structs follow the established `json/db` tag pattern from `services/orchestrator/internal/domain/models.go`. ULIDs as `VARCHAR(26)` strings, pointer types for nullable fields, string-typed enums with const blocks.

File: `services/agent-engine/internal/domain/models.go`

```go
package domain

import "time"

// ─── Agent Status Lifecycle ───────────────────────────────

type AgentStatus string

const (
    AgentDraft    AgentStatus = "draft"
    AgentDeployed AgentStatus = "deployed"
    AgentPaused   AgentStatus = "paused"
    AgentArchived AgentStatus = "archived"
)

// ─── Agent ────────────────────────────────────────────────

type Agent struct {
    AgentID         string       `json:"agent_id" db:"agent_id"`
    TenantID        string       `json:"tenant_id" db:"tenant_id"`
    CreatedBy       string       `json:"created_by" db:"created_by"`
    Name            string       `json:"name" db:"name"`
    Description     string       `json:"description" db:"description"`
    Status          AgentStatus  `json:"status" db:"status"`
    DeployedVersion *int         `json:"deployed_version,omitempty" db:"deployed_version"`
    EndpointSlug    *string      `json:"endpoint_slug,omitempty" db:"endpoint_slug"`
    Tags            []string     `json:"tags" db:"tags"`
    Settings        AgentSettings `json:"settings" db:"settings"`
    CreatedAt       time.Time    `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time    `json:"updated_at" db:"updated_at"`
}

type AgentSettings struct {
    MaxSessionDurationS    int    `json:"max_session_duration_s"`
    MaxTurnsPerSession     int    `json:"max_turns_per_session"`
    MaxConcurrentSessions  int    `json:"max_concurrent_sessions"`
    GreetingText           string `json:"greeting_text"`
    IdleTimeoutS           int    `json:"idle_timeout_s"`
    AudioFormat            string `json:"audio_format"`
    SampleRate             int    `json:"sample_rate"`
}

// ─── Agent Version (immutable snapshot) ───────────────────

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

// ─── Session Status ───────────────────────────────────────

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
    EndReasonUserHangup   EndReason = "user_hangup"
    EndReasonIdleTimeout  EndReason = "idle_timeout"
    EndReasonMaxDuration  EndReason = "max_duration"
    EndReasonAgentHangup  EndReason = "agent_hangup"
    EndReasonError        EndReason = "error"
    EndReasonPodRestart   EndReason = "pod_restart"
)

// ─── Agent Session ────────────────────────────────────────

type AgentSession struct {
    SessionID        string        `json:"session_id" db:"session_id"`
    AgentID          string        `json:"agent_id" db:"agent_id"`
    AgentVersion     int           `json:"agent_version" db:"agent_version"`
    TenantID         string        `json:"tenant_id" db:"tenant_id"`
    UserID           *string       `json:"user_id,omitempty" db:"user_id"`
    CallerIdentity   *string       `json:"caller_identity,omitempty" db:"caller_identity"`
    Status           SessionStatus `json:"status" db:"status"`
    EndReason        *EndReason    `json:"end_reason,omitempty" db:"end_reason"`
    TurnCount        int           `json:"turn_count" db:"turn_count"`
    TotalDurationMs  int64         `json:"total_duration_ms" db:"total_duration_ms"`
    STTDurationMs    int64         `json:"stt_duration_ms" db:"stt_duration_ms"`
    LLMTokensUsed    int           `json:"llm_tokens_used" db:"llm_tokens_used"`
    TTSCharacters    int           `json:"tts_characters" db:"tts_characters"`
    ToolCallsCount   int           `json:"tool_calls_count" db:"tool_calls_count"`
    AvgTurnLatencyMs *int          `json:"avg_turn_latency_ms,omitempty" db:"avg_turn_latency_ms"`
    ClientInfo       ClientInfo    `json:"client_info" db:"client_info"`
    ErrorMessage     *string       `json:"error_message,omitempty" db:"error_message"`
    PodID            *string       `json:"pod_id,omitempty" db:"pod_id"`
    StartedAt        time.Time     `json:"started_at" db:"started_at"`
    EndedAt          *time.Time    `json:"ended_at,omitempty" db:"ended_at"`
    UpdatedAt        time.Time     `json:"updated_at" db:"updated_at"`
}

type ClientInfo struct {
    IP         string `json:"ip"`
    UserAgent  string `json:"user_agent"`
    SDKVersion string `json:"sdk_version"`
}

// ─── Session Turn ─────────────────────────────────────────

type SessionTurn struct {
    TurnID           string          `json:"turn_id" db:"turn_id"`
    SessionID        string          `json:"session_id" db:"session_id"`
    TenantID         string          `json:"tenant_id" db:"tenant_id"`
    TurnNumber       int             `json:"turn_number" db:"turn_number"`
    UserText         *string         `json:"user_text,omitempty" db:"user_text"`
    AgentText        *string         `json:"agent_text,omitempty" db:"agent_text"`
    WasInterrupted   bool            `json:"was_interrupted" db:"was_interrupted"`
    InterruptedAtChar *int           `json:"interrupted_at_char,omitempty" db:"interrupted_at_char"`
    ToolCalls        []TurnToolCall  `json:"tool_calls" db:"tool_calls"`
    STTLatencyMs     *int            `json:"stt_latency_ms,omitempty" db:"stt_latency_ms"`
    LLMLatencyMs     *int            `json:"llm_latency_ms,omitempty" db:"llm_latency_ms"`
    TTSLatencyMs     *int            `json:"tts_latency_ms,omitempty" db:"tts_latency_ms"`
    TotalLatencyMs   *int            `json:"total_latency_ms,omitempty" db:"total_latency_ms"`
    LLMTokensIn      *int            `json:"llm_tokens_in,omitempty" db:"llm_tokens_in"`
    LLMTokensOut     *int            `json:"llm_tokens_out,omitempty" db:"llm_tokens_out"`
    TTSCharacters    *int            `json:"tts_characters,omitempty" db:"tts_characters"`
    StartedAt        time.Time       `json:"started_at" db:"started_at"`
    CompletedAt      *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type TurnToolCall struct {
    ToolName   string `json:"tool_name"`
    Arguments  string `json:"arguments"`
    Result     string `json:"result"`
    DurationMs int    `json:"duration_ms"`
    Status     string `json:"status"` // "success" | "error" | "timeout"
}

// ─── Credential Types ─────────────────────────────────────

type CredentialType string

const (
    CredTypeMCPServer   CredentialType = "mcp_server"
    CredTypeRAGFlow     CredentialType = "ragflow"
    CredTypeLLMProvider CredentialType = "llm_provider"
    CredTypeSTTProvider CredentialType = "stt_provider"
    CredTypeTTSProvider CredentialType = "tts_provider"
)

type CredentialStatus string

const (
    CredStatusActive  CredentialStatus = "active"
    CredStatusRevoked CredentialStatus = "revoked"
    CredStatusExpired CredentialStatus = "expired"
)

type AgentCredential struct {
    CredentialID     string           `json:"credential_id" db:"credential_id"`
    TenantID         string           `json:"tenant_id" db:"tenant_id"`
    Name             string           `json:"name" db:"name"`
    CredentialType   CredentialType   `json:"credential_type" db:"credential_type"`
    Provider         string           `json:"provider" db:"provider"`
    EncryptedData    []byte           `json:"-" db:"encrypted_data"`
    ConnectionConfig ConnectionConfig `json:"connection_config" db:"connection_config"`
    Status           CredentialStatus `json:"status" db:"status"`
    LastVerifiedAt   *time.Time       `json:"last_verified_at,omitempty" db:"last_verified_at"`
    CreatedBy        string           `json:"created_by" db:"created_by"`
    CreatedAt        time.Time        `json:"created_at" db:"created_at"`
    UpdatedAt        time.Time        `json:"updated_at" db:"updated_at"`
}

// DecryptedCredential is a transient struct never stored in DB directly.
type DecryptedCredential struct {
    APIKey  string            `json:"api_key"`
    BaseURL string            `json:"base_url"`
    Extra   map[string]string `json:"extra,omitempty"`
}

type ConnectionConfig struct {
    Transport      string   `json:"transport,omitempty"`       // "stdio" | "sse" | "streamable_http"
    Command        string   `json:"command,omitempty"`         // for stdio transport
    Args           []string `json:"args,omitempty"`            // for stdio transport
    TimeoutS       int      `json:"timeout_s,omitempty"`
    MaxRetries     int      `json:"max_retries,omitempty"`
    HealthCheckURL string   `json:"health_check_url,omitempty"`
}

// ─── Agent Template ───────────────────────────────────────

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
```

File: `services/agent-engine/internal/domain/graph.go`

```go
package domain

// ─── Node Types ───────────────────────────────────────────

type NodeType string

const (
    NodeVoiceTrigger      NodeType = "voiceTrigger"
    NodeSTT               NodeType = "stt"
    NodeLLMBrain          NodeType = "llmBrain"
    NodeTTS               NodeType = "tts"
    NodeRAGFlow           NodeType = "ragflow"
    NodeMCPTool           NodeType = "mcpTool"
    NodeConditional       NodeType = "conditional"
    NodeVariable          NodeType = "variable"
    NodeConversationMemory NodeType = "conversationMemory"
    NodeHumanHandoff      NodeType = "humanHandoff"
    NodeFunction          NodeType = "function"
)

// ─── Edge Types ───────────────────────────────────────────

type EdgeType string

const (
    EdgeAudio EdgeType = "audio"
    EdgeText  EdgeType = "text"
    EdgeTool  EdgeType = "tool"
)

// ─── Graph Definition (serialized as JSONB) ───────────────

type GraphDefinition struct {
    Nodes    []GraphNode  `json:"nodes"`
    Edges    []GraphEdge  `json:"edges"`
    Viewport Viewport     `json:"viewport"`
}

type Viewport struct {
    X    float64 `json:"x"`
    Y    float64 `json:"y"`
    Zoom float64 `json:"zoom"`
}

type GraphNode struct {
    ID       string        `json:"id"`
    Type     NodeType      `json:"type"`
    Position Position      `json:"position"`
    Data     GraphNodeData `json:"data"`
}

type Position struct {
    X float64 `json:"x"`
    Y float64 `json:"y"`
}

type GraphNodeData struct {
    Label  string      `json:"label"`
    Config interface{} `json:"config"` // type-specific; deserialized per NodeType
}

type GraphEdge struct {
    ID         string   `json:"id"`
    Source     string   `json:"source"`
    Target     string   `json:"target"`
    SourceHandle *string `json:"sourceHandle,omitempty"`
    TargetHandle *string `json:"targetHandle,omitempty"`
    Type       EdgeType `json:"type"`
}

// ─── Per-Node-Type Config Structs ─────────────────────────

type VoiceTriggerConfig struct {
    Protocol string `json:"protocol"` // "websocket" | "twilio" | "sip"
    Auth     string `json:"auth"`     // "jwt" | "api_key"
}

type STTConfig struct {
    Provider       string  `json:"provider"`        // "openai" | "local"
    Model          string  `json:"model"`           // "whisper-1"
    Language       string  `json:"language"`        // "auto" | "en" | "es" ...
    VADSensitivity float64 `json:"vad_sensitivity"` // 0.0 - 1.0
    CredentialID   string  `json:"credential_id"`
}

type LLMBrainConfig struct {
    Provider     string   `json:"provider"`      // "openai" | "vertex" | "local"
    Model        string   `json:"model"`         // "gpt-4o" | "gpt-4o-mini"
    SystemPrompt string   `json:"system_prompt"`
    Temperature  float64  `json:"temperature"`
    MaxTokens    int      `json:"max_tokens"`
    ToolsEnabled bool     `json:"tools_enabled"`
    CredentialID string   `json:"credential_id"`
}

type TTSConfig struct {
    Provider     string  `json:"provider"`      // "openai" | "piper" | "elevenlabs"
    Voice        string  `json:"voice"`         // "alloy" | "echo" | ...
    Speed        float64 `json:"speed"`         // 0.25 - 4.0
    Format       string  `json:"format"`        // "pcm_s16le"
    CredentialID string  `json:"credential_id"`
}

type RAGFlowConfig struct {
    CredentialID        string  `json:"credential_id"`
    DatasetID           string  `json:"dataset_id"`
    ChatID              string  `json:"chat_id,omitempty"`       // RAGFlow chat assistant ID for multi-turn conversations
    TopK                int     `json:"top_k"`
    SimilarityThreshold float64 `json:"similarity_threshold"`
    Reranking           bool    `json:"reranking"`
}

type MCPToolConfig struct {
    CredentialID   string   `json:"credential_id"`
    SelectedTools  []string `json:"selected_tools"`   // tool names to expose to LLM
    TimeoutS       int      `json:"timeout_s"`        // per-tool timeout
    MaxResultBytes int      `json:"max_result_bytes"` // max 10240
}

type ConditionalConfig struct {
    Conditions []ConditionBranch `json:"conditions"`
}

type ConditionBranch struct {
    ID         string `json:"id"`
    Expression string `json:"expression"` // e.g., "sentiment == 'negative'"
    TargetHandle string `json:"target_handle"`
}

type VariableConfig struct {
    Action   string `json:"action"`   // "set" | "get"
    VarName  string `json:"var_name"`
    VarValue string `json:"var_value,omitempty"` // for "set"; template string allowed
}

type ConversationMemoryConfig struct {
    Strategy  string `json:"strategy"`   // "sliding_window" | "summary" | "full"
    MaxTokens int    `json:"max_tokens"` // context window limit
}

type HumanHandoffConfig struct {
    TransferProtocol string `json:"transfer_protocol"` // "webhook" | "sip"
    AgentQueue       string `json:"agent_queue"`
    ContextPassthrough bool `json:"context_passthrough"`
}

type FunctionConfig struct {
    FunctionBody string `json:"function_body"` // JavaScript source
    TimeoutMs    int    `json:"timeout_ms"`    // execution timeout, max 5000
}

// ─── Validation ───────────────────────────────────────────

type ValidationError struct {
    NodeID  string `json:"node_id"`
    Message string `json:"message"`
}

func (g *GraphDefinition) Validate() []ValidationError {
    var errs []ValidationError

    // Must have exactly one VoiceTrigger
    triggerCount := 0
    for _, n := range g.Nodes {
        if n.Type == NodeVoiceTrigger {
            triggerCount++
        }
    }
    if triggerCount == 0 {
        errs = append(errs, ValidationError{NodeID: "", Message: "graph must have at least one Voice Trigger node"})
    }
    if triggerCount > 1 {
        errs = append(errs, ValidationError{NodeID: "", Message: "graph must have exactly one Voice Trigger node"})
    }

    // Must have at least one STT, LLM, TTS
    hasSTT, hasLLM, hasTTS := false, false, false
    for _, n := range g.Nodes {
        switch n.Type {
        case NodeSTT:
            hasSTT = true
        case NodeLLMBrain:
            hasLLM = true
        case NodeTTS:
            hasTTS = true
        }
    }
    if !hasSTT {
        errs = append(errs, ValidationError{NodeID: "", Message: "graph must have at least one STT node"})
    }
    if !hasLLM {
        errs = append(errs, ValidationError{NodeID: "", Message: "graph must have at least one LLM Brain node"})
    }
    if !hasTTS {
        errs = append(errs, ValidationError{NodeID: "", Message: "graph must have at least one TTS node"})
    }

    // Build adjacency for connectivity check
    nodeSet := make(map[string]bool, len(g.Nodes))
    for _, n := range g.Nodes {
        nodeSet[n.ID] = true
    }
    for _, e := range g.Edges {
        if !nodeSet[e.Source] {
            errs = append(errs, ValidationError{NodeID: e.Source, Message: "edge references nonexistent source node"})
        }
        if !nodeSet[e.Target] {
            errs = append(errs, ValidationError{NodeID: e.Target, Message: "edge references nonexistent target node"})
        }
    }

    // Node count limit
    if len(g.Nodes) > 50 {
        errs = append(errs, ValidationError{NodeID: "", Message: "graph exceeds maximum of 50 nodes"})
    }

    return errs
}
```

File: `services/agent-engine/internal/domain/session.go`

```go
package domain

import "time"

// ─── Session State (kept in Redis, not in DB) ─────────────

type SessionState struct {
    SessionID   string            `json:"session_id"`
    AgentID     string            `json:"agent_id"`
    Version     int               `json:"version"`
    TenantID    string            `json:"tenant_id"`
    UserID      string            `json:"user_id"`
    Status      SessionStatus     `json:"status"`
    StartedAt   time.Time         `json:"started_at"`
    TurnCount   int               `json:"turn_count"`
    Variables   SessionVariables  `json:"variables"`
    LastTurnAt  *time.Time        `json:"last_turn_at,omitempty"`
}

type SessionVariables map[string]interface{}

// ConversationTurn is the in-memory representation used during streaming.
type ConversationTurn struct {
    TurnNumber     int
    UserText       string
    AgentText      string
    WasInterrupted bool
    InterruptedAt  int // character offset
    ToolCalls      []TurnToolCall
    STTStartedAt   time.Time
    LLMFirstToken  time.Time
    TTSFirstByte   time.Time
    CompletedAt    time.Time
}

// ConversationHistory holds the messages for LLM context.
type ConversationMessage struct {
    Role       string          `json:"role"`    // "system" | "user" | "assistant" | "tool"
    Content    string          `json:"content"`
    ToolCallID string          `json:"tool_call_id,omitempty"`
    ToolCalls  []LLMToolCall   `json:"tool_calls,omitempty"`
}

type LLMToolCall struct {
    ID       string `json:"id"`
    Type     string `json:"type"` // "function"
    Function struct {
        Name      string `json:"name"`
        Arguments string `json:"arguments"`
    } `json:"function"`
}
```

File: `services/agent-engine/internal/domain/messages.go`

```go
package domain

// ─── Client -> Server (Text frames) ──────────────────────

// InboundMessage is the envelope for all client-to-server text messages.
type InboundMessage struct {
    Type string `json:"type"`
}

// ControlEndSession: client requests graceful session end.
// {"type": "end_session"}
type ControlEndSession struct {
    Type string `json:"type"` // "end_session"
}

// ControlPauseAudio: client signals to pause audio capture temporarily.
// {"type": "pause_audio"}
type ControlPauseAudio struct {
    Type string `json:"type"` // "pause_audio"
}

// ControlResumeAudio: client signals to resume audio capture.
// {"type": "resume_audio"}
type ControlResumeAudio struct {
    Type string `json:"type"` // "resume_audio"
}

// ControlUpdateVars: client pushes variable updates mid-session.
// {"type": "update_variables", "variables": {"key": "value"}}
type ControlUpdateVars struct {
    Type      string                 `json:"type"` // "update_variables"
    Variables map[string]interface{} `json:"variables"`
}

// Client -> Server: Binary frames are raw PCM audio (Int16, 16kHz, mono).
// No JSON envelope for binary; the WS message type (binary) implies audio.

// ─── Server -> Client ────────────────────────────────────

// OutSessionStarted: sent after successful WebSocket upgrade and session creation.
type OutSessionStarted struct {
    Type      string `json:"type"`       // "session_started"
    SessionID string `json:"session_id"`
    AgentName string `json:"agent_name"`
    Version   int    `json:"version"`
}

// OutSessionRecovered: sent if reconnecting to an existing session after pod restart.
type OutSessionRecovered struct {
    Type     string `json:"type"`      // "session_recovered"
    LastTurn int    `json:"last_turn"`
}

// OutSessionExpired: sent if session state cannot be recovered.
type OutSessionExpired struct {
    Type string `json:"type"` // "session_expired"
}

// OutPartialSTT: partial (non-final) STT transcript.
type OutPartialSTT struct {
    Type string `json:"type"` // "partial"
    Text string `json:"text"`
}

// OutFinalSTT: final STT transcript for a user utterance.
type OutFinalSTT struct {
    Type string `json:"type"` // "stt_final"
    Text string `json:"text"`
}

// OutLLMToken: streaming LLM text token (optional for UI trace; text also sent to TTS internally).
type OutLLMToken struct {
    Type  string `json:"type"`  // "llm_token"
    Token string `json:"token"`
}

// OutToolCallStart: signals that the LLM has invoked a tool.
type OutToolCallStart struct {
    Type     string `json:"type"`      // "tool_call_start"
    ToolName string `json:"tool_name"`
    CallID   string `json:"call_id"`
}

// OutToolCallEnd: signals tool execution completed.
type OutToolCallEnd struct {
    Type       string `json:"type"`        // "tool_call_end"
    CallID     string `json:"call_id"`
    DurationMs int    `json:"duration_ms"`
    Status     string `json:"status"`      // "success" | "error" | "timeout"
}

// OutTTSStart: signals TTS audio is about to begin streaming.
type OutTTSStart struct {
    Type string `json:"type"` // "tts_start"
}

// Server -> Client: binary frames are PCM audio chunks from TTS.

// OutTTSEnd: signals all TTS audio for this turn has been sent.
type OutTTSEnd struct {
    Type string `json:"type"` // "tts_end"
}

// OutTTSStop: signals TTS was interrupted (barge-in).
type OutTTSStop struct {
    Type string `json:"type"` // "tts_stop"
}

// OutTraceEvent: execution trace for UI overlay (P1 feature).
type OutTraceEvent struct {
    Type       string `json:"type"`        // "trace"
    NodeID     string `json:"node_id"`
    NodeType   string `json:"node_type"`
    Event      string `json:"event"`       // "enter" | "exit"
    DurationMs *int   `json:"duration_ms,omitempty"`
    Timestamp  int64  `json:"timestamp"`   // Unix ms
}

// OutSessionEnd: sent when session terminates.
type OutSessionEnd struct {
    Type          string `json:"type"` // "session_end"
    TurnCount     int    `json:"turn_count"`
    DurationMs    int64  `json:"duration_ms"`
    EndReason     string `json:"end_reason"`
}

// OutError: sent on error conditions.
type OutError struct {
    Type    string `json:"type"`    // "error"
    Code    string `json:"code"`
    Message string `json:"message"`
}
```

---

# 2. Backend Service Layer

All constructor signatures follow the `NewTTSService(...)` pattern: accept interfaces, return interface, create private struct with `observability.Logger().Named("name")`.

File: `services/agent-engine/internal/service/agent_service.go`

```go
package service

import (
    "context"

    "github.com/unifiedvoice/services/agent-engine/internal/domain"
    "github.com/unifiedvoice/services/agent-engine/internal/repository"
)

type AgentService interface {
    Create(ctx context.Context, tenantID, userID string, req CreateAgentRequest) (*domain.Agent, error)
    Get(ctx context.Context, tenantID, agentID string) (*domain.Agent, error)
    Update(ctx context.Context, tenantID, agentID string, req UpdateAgentRequest) (*domain.Agent, error)
    Delete(ctx context.Context, tenantID, agentID string) error
    List(ctx context.Context, tenantID string, filter AgentFilter) ([]domain.Agent, int, error)
    Deploy(ctx context.Context, tenantID, agentID string, version int) (*domain.Agent, error)
    Pause(ctx context.Context, tenantID, agentID string) (*domain.Agent, error)
    SaveVersion(ctx context.Context, tenantID, agentID, userID string, req SaveVersionRequest) (*domain.AgentVersion, error)
    ListVersions(ctx context.Context, tenantID, agentID string) ([]domain.AgentVersion, error)
    GetVersion(ctx context.Context, agentID string, version int) (*domain.AgentVersion, error)
    Rollback(ctx context.Context, tenantID, agentID string, version int) (*domain.Agent, error)
    Clone(ctx context.Context, tenantID, userID, agentID string) (*domain.Agent, error)
    Validate(ctx context.Context, graphData domain.GraphDefinition) []domain.ValidationError
}

type CreateAgentRequest struct {
    Name        string   `json:"name" binding:"required,min=1,max=200"`
    Description string   `json:"description"`
    Tags        []string `json:"tags"`
    TemplateID  *string  `json:"template_id,omitempty"`
}

type UpdateAgentRequest struct {
    Name         *string            `json:"name,omitempty"`
    Description  *string            `json:"description,omitempty"`
    Tags         []string           `json:"tags,omitempty"`
    Settings     *domain.AgentSettings `json:"settings,omitempty"`
    EndpointSlug *string            `json:"endpoint_slug,omitempty"`
}

type SaveVersionRequest struct {
    GraphData     domain.GraphDefinition `json:"graph_data" binding:"required"`
    ChangeSummary string                 `json:"change_summary"`
}

type AgentFilter struct {
    Status    *string
    Search    *string
    Page      int
    PageSize  int
    SortBy    string
    SortOrder string
}

// Constructor

func NewAgentService(
    agentRepo repository.AgentRepo,
    versionRepo repository.VersionRepo,
    templateRepo repository.TemplateRepo,
    redisCache RedisCache,
) AgentService {
    return &agentService{
        agentRepo:    agentRepo,
        versionRepo:  versionRepo,
        templateRepo: templateRepo,
        redisCache:   redisCache,
        logger:       observability.Logger().Named("agent-service"),
    }
}
```

File: `services/agent-engine/internal/service/session_manager.go`

```go
package service

import (
    "context"
    "time"

    "github.com/unifiedvoice/services/agent-engine/internal/domain"
    "github.com/unifiedvoice/services/agent-engine/internal/repository"
)

type SessionManager interface {
    CreateSession(ctx context.Context, agentID string, version int, tenantID, userID string, clientInfo domain.ClientInfo) (*domain.AgentSession, error)
    EndSession(ctx context.Context, sessionID string, reason domain.EndReason) error
    RecoverSession(ctx context.Context, sessionID string) (*domain.SessionState, error)
    GetActiveByAgent(ctx context.Context, agentID string) ([]domain.AgentSession, error)
    CleanupStale(ctx context.Context) (int, error)
    SessionCount() int
    PersistTurns(ctx context.Context, sessionID string, turns []domain.SessionTurn) error
    UpdateSessionMetrics(ctx context.Context, sessionID string, metrics SessionMetrics) error
    RunCleanup(ctx context.Context, interval time.Duration)

    // Redis session state operations
    GetSessionState(ctx context.Context, sessionID string) (*domain.SessionState, error)
    UpdateSessionState(ctx context.Context, state *domain.SessionState) error
    AppendConversationHistory(ctx context.Context, sessionID string, msg domain.ConversationMessage) error
    GetConversationHistory(ctx context.Context, sessionID string) ([]domain.ConversationMessage, error)
    DeleteSessionState(ctx context.Context, sessionID string) error
}

type SessionMetrics struct {
    TurnCount       int
    TotalDurationMs int64
    STTDurationMs   int64
    LLMTokensUsed   int
    TTSCharacters   int
    ToolCallsCount  int
    AvgTurnLatencyMs int
}

func NewSessionManager(
    sessionRepo repository.SessionRepo,
    redisCache RedisCache,
    lifecycleProducer LifecycleProducer,
    maxConcurrent int,
) SessionManager {
    return &sessionManager{
        sessionRepo:       sessionRepo,
        redisCache:        redisCache,
        lifecycleProducer: lifecycleProducer,
        maxConcurrent:     maxConcurrent,
        activeSessions:    make(map[string]struct{}),
        logger:            observability.Logger().Named("session-manager"),
    }
}
```

File: `services/agent-engine/internal/service/graph_engine.go`

```go
package service

import (
    "context"

    "github.com/unifiedvoice/services/agent-engine/internal/domain"
    "github.com/unifiedvoice/services/agent-engine/internal/provider"
    "github.com/unifiedvoice/services/agent-engine/internal/integration"
)

// GraphExecutionEngine orchestrates the real-time voice processing pipeline.
type GraphExecutionEngine interface {
    // LoadGraph compiles a graph definition into an executable representation.
    LoadGraph(ctx context.Context, graphData domain.GraphDefinition, credentialResolver CredentialResolver) (*CompiledGraph, error)

    // ExecuteTurn runs a complete turn: STT-final text -> LLM (with tool calls) -> TTS audio.
    // It writes TTS audio chunks to the audioOut channel and trace events to traceOut.
    ExecuteTurn(ctx context.Context, session *ExecutionSession, userText string, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) error

    // RouteAudioChunk feeds raw PCM audio into the STT streaming provider.
    // Returns partial and final STT results via the session's output channels.
    RouteAudioChunk(ctx context.Context, session *ExecutionSession, audioData []byte) (*domain.OutPartialSTT, *domain.OutFinalSTT, error)

    // HandleBargeIn cancels active TTS generation, flushes audio buffer,
    // records interrupted context, and resets STT for new user speech.
    HandleBargeIn(ctx context.Context, session *ExecutionSession) error

    // Shutdown cleanly tears down all provider connections for a session.
    Shutdown(ctx context.Context, session *ExecutionSession) error
}

// CompiledGraph is the pre-processed, validated graph ready for execution.
type CompiledGraph struct {
    VoiceTrigger  domain.GraphNode
    STTNode       domain.GraphNode
    STTConfig     domain.STTConfig
    LLMNode       domain.GraphNode
    LLMConfig     domain.LLMBrainConfig
    TTSNode       domain.GraphNode
    TTSConfig     domain.TTSConfig
    ToolNodes     []domain.GraphNode       // RAGFlow + MCP nodes
    MemoryNode    *domain.GraphNode        // optional
    MemoryConfig  *domain.ConversationMemoryConfig
    Conditionals  []domain.GraphNode
    Variables     []domain.GraphNode
    Edges         []domain.GraphEdge
    ToolDefs      []LLMToolDefinition      // pre-translated for LLM
}

// LLMToolDefinition follows the OpenAI function-calling schema.
type LLMToolDefinition struct {
    Type     string              `json:"type"` // "function"
    Function LLMFunctionDef      `json:"function"`
    SourceNodeID string          `json:"-"` // which graph node provides this tool
}

type LLMFunctionDef struct {
    Name        string      `json:"name"`
    Description string      `json:"description"`
    Parameters  interface{} `json:"parameters"` // JSON Schema object
}

// ExecutionSession holds all per-session mutable state.
type ExecutionSession struct {
    SessionID      string
    Graph          *CompiledGraph
    STTProvider    provider.STTStreamingProvider
    STTHandle      provider.STTStreamHandle
    LLMProvider    provider.LLMStreamingProvider
    TTSProvider    provider.TTSStreamingProvider
    MCPClients     map[string]*integration.MCPClient // keyed by node ID
    RAGFlowClient    *integration.RAGFlowClient
    RAGFlowSessionID string                       // lazily created on first multi-turn RAG call
    RAGFlowChatID    string                       // tracks which chat assistant owns the session
    ConvHistory      []domain.ConversationMessage
    Variables      domain.SessionVariables
    TurnNumber     int
    CurrentTurn    *domain.ConversationTurn
    AudioBuffer    *AudioBuffer
    BargeInCancel  context.CancelFunc // cancels active TTS generation
    MaxToolCalls   int                // per turn, default 5
    TotalToolCalls int                // across session, max 50
}

// AudioBuffer manages backpressure for TTS output.
type AudioBuffer struct {
    chunks        [][]byte
    totalDuration int64 // milliseconds of buffered audio
    maxDurationMs int64 // 2000ms (2s) backpressure threshold
    resumeMs      int64 // 1000ms resume threshold
    paused        bool
}

func NewGraphExecutionEngine(
    credSvc CredentialService,
    providerFactory provider.ProviderFactory,
    mcpPool *integration.MCPConnectionPool,
) GraphExecutionEngine {
    return &graphExecutionEngine{
        credSvc:         credSvc,
        providerFactory: providerFactory,
        mcpPool:         mcpPool,
        logger:          observability.Logger().Named("graph-engine"),
    }
}
```

### ExecuteTurn Algorithm (pseudocode)

This is the most complex method. It chains STT-final text through LLM with streaming, handles tool calls (single and parallel), and pipes sentence fragments to TTS for speculative synthesis.

```
func ExecuteTurn(ctx, session, userText, audioOut, traceOut):
    turn := newConversationTurn(session.TurnNumber + 1)
    turn.UserText = userText
    turn.STTStartedAt = now()

    // 1. Emit trace: LLM node entered
    traceOut <- TraceEvent{NodeID: llmNode.ID, Event: "enter"}

    // 2. Build messages array for LLM
    messages := buildContext(session.ConvHistory, session.Graph.MemoryConfig, userText)

    // 3. Prepare tool definitions (if tools enabled and tool nodes exist)
    tools := session.Graph.ToolDefs // pre-compiled in LoadGraph

    // 4. Stream LLM completion
    llmStream, err := session.LLMProvider.StreamCompletion(ctx, messages, tools, session.Graph.LLMConfig)
    turn.LLMFirstToken = time() // set on first chunk

    sentenceBuffer := ""
    fullResponse := ""
    toolCallAccumulator := map[string]*pendingToolCall{}
    turnToolCallCount := 0

    for chunk := range llmStream:
        switch chunk.Type:
        case TextDelta:
            if turn.LLMFirstToken.IsZero():
                turn.LLMFirstToken = now()
            sentenceBuffer += chunk.Text
            fullResponse += chunk.Text

            // Check for sentence boundary (".", "!", "?", "\n")
            if boundary := findSentenceBoundary(sentenceBuffer):
                sentence := sentenceBuffer[:boundary+1]
                sentenceBuffer = sentenceBuffer[boundary+1:]

                // Speculative TTS: send sentence to TTS without waiting for full response
                ttsCtx, ttsCancel := context.WithCancel(ctx)
                session.BargeInCancel = ttsCancel
                go streamTTSToClient(ttsCtx, session, sentence, audioOut, traceOut)

        case ToolCallDelta:
            // Accumulate tool call arguments (streaming arrives in fragments)
            tc := toolCallAccumulator[chunk.ToolCallID]
            if tc == nil:
                tc = &pendingToolCall{ID: chunk.ToolCallID, Name: chunk.ToolCallName}
                toolCallAccumulator[chunk.ToolCallID] = tc
            tc.ArgumentsBuffer += chunk.ToolCallArgFragment

        case Done:
            break loop

        case Error:
            return chunk.Error

    // 5. If tool calls were requested, execute them
    if len(toolCallAccumulator) > 0:
        // Check turn tool call limit
        turnToolCallCount += len(toolCallAccumulator)
        if turnToolCallCount > session.MaxToolCalls:
            inject limit-reached system message, skip to response

        // Check session total tool call limit
        session.TotalToolCalls += len(toolCallAccumulator)
        if session.TotalToolCalls > 50:
            inject limit-reached system message, skip to response

        // Dispatch tool calls (parallel if multiple)
        results := parallelToolDispatch(ctx, session, toolCallAccumulator, traceOut)

        // Append assistant message with tool_calls to conversation
        // Append tool result messages
        // Re-call LLM with tool results (recursive, but with remaining limit)
        return executeTurnWithToolResults(ctx, session, messages, results, audioOut, traceOut, turnToolCallCount)

    // 6. Flush remaining sentence buffer to TTS
    if sentenceBuffer != "":
        go streamTTSToClient(ctx, session, sentenceBuffer, audioOut, traceOut)

    // 7. Append to conversation history
    session.ConvHistory = append(session.ConvHistory,
        {Role: "user", Content: userText},
        {Role: "assistant", Content: fullResponse})

    // 8. Record turn metrics
    turn.AgentText = fullResponse
    turn.CompletedAt = now()
    session.TurnNumber++

    traceOut <- TraceEvent{NodeID: llmNode.ID, Event: "exit", DurationMs: elapsed}

    return nil
```

```
func parallelToolDispatch(ctx, session, toolCalls, traceOut):
    var wg sync.WaitGroup
    results := make([]toolResult, len(toolCalls))
    i := 0
    for _, tc := range toolCalls:
        wg.Add(1)
        go func(idx int, call pendingToolCall):
            defer wg.Done()
            traceOut <- TraceEvent{NodeID: sourceNodeID, Event: "enter"}

            // Determine which node handles this tool
            toolCtx, cancel := context.WithTimeout(ctx, toolTimeoutDuration)
            defer cancel()

            result, err := dispatchToolCall(toolCtx, session, call)

            traceOut <- TraceEvent{NodeID: sourceNodeID, Event: "exit", DurationMs: elapsed}
            results[idx] = toolResult{CallID: call.ID, Content: result, Error: err}
        (i, tc)
        i++
    wg.Wait()
    return results

func dispatchToolCall(ctx, session, call):
    // Look up which node provides this tool
    for _, toolDef := range session.Graph.ToolDefs:
        if toolDef.Function.Name == call.Name:
            sourceNode := findNode(toolDef.SourceNodeID)
            switch sourceNode.Type:
            case NodeRAGFlow:
                ragCfg := parseNodeConfig[RAGFlowConfig](sourceNode)
                if ragCfg.ChatID != "":
                    // Multi-turn: lazy-create RAGFlow session, then converse
                    if session.RAGFlowSessionID == "":
                        session.RAGFlowSessionID = RAGFlowClient.CreateSession(ctx, ragCfg.ChatID, ...)
                        session.RAGFlowChatID = ragCfg.ChatID
                    return session.RAGFlowClient.Converse(ctx, {ChatID, SessionID, Question})
                // Stateless retrieval fallback
                return session.RAGFlowClient.Retrieve(ctx, ...)
            case NodeMCPTool:
                client := session.MCPClients[sourceNode.ID]
                return client.CallTool(ctx, call.Name, call.Arguments)
            case NodeFunction:
                return executeSandboxedFunction(ctx, sourceNode, call.Arguments)
    return "", errors.New("unknown tool: " + call.Name)
```

File: `services/agent-engine/internal/service/credential_service.go`

```go
package service

import (
    "context"

    "github.com/unifiedvoice/services/agent-engine/internal/domain"
    "github.com/unifiedvoice/services/agent-engine/internal/repository"
)

type CredentialService interface {
    Create(ctx context.Context, tenantID, userID string, req CreateCredentialRequest) (*domain.AgentCredential, error)
    Get(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, error)
    GetDecrypted(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, *domain.DecryptedCredential, error)
    List(ctx context.Context, tenantID string) ([]domain.AgentCredential, error)
    Update(ctx context.Context, tenantID, credentialID string, req UpdateCredentialRequest) (*domain.AgentCredential, error)
    Delete(ctx context.Context, tenantID, credentialID string) error
    TestConnection(ctx context.Context, tenantID, credentialID string) (*ConnectionTestResult, error)
}

// CredentialResolver is used by the graph engine to resolve credentials by ID.
type CredentialResolver interface {
    Resolve(ctx context.Context, tenantID, credentialID string) (*domain.DecryptedCredential, *domain.ConnectionConfig, error)
}

type CreateCredentialRequest struct {
    Name             string                 `json:"name" binding:"required,min=1,max=200"`
    CredentialType   domain.CredentialType  `json:"credential_type" binding:"required"`
    Provider         string                 `json:"provider" binding:"required"`
    SecretData       domain.DecryptedCredential `json:"secret_data" binding:"required"`
    ConnectionConfig domain.ConnectionConfig `json:"connection_config"`
}

type UpdateCredentialRequest struct {
    Name             *string                       `json:"name,omitempty"`
    SecretData       *domain.DecryptedCredential   `json:"secret_data,omitempty"`
    ConnectionConfig *domain.ConnectionConfig       `json:"connection_config,omitempty"`
    Status           *domain.CredentialStatus       `json:"status,omitempty"`
}

type ConnectionTestResult struct {
    Success    bool   `json:"success"`
    LatencyMs  int    `json:"latency_ms"`
    Message    string `json:"message"`
    ToolCount  *int   `json:"tool_count,omitempty"` // for MCP: number of discovered tools
}

func NewCredentialService(
    credRepo repository.CredentialRepo,
    encryptionKey []byte, // 32 bytes for AES-256-GCM
) CredentialService {
    return &credentialService{
        credRepo:      credRepo,
        encryptionKey: encryptionKey,
        logger:        observability.Logger().Named("credential-service"),
    }
}

// encrypt/decrypt use crypto/aes + cipher.NewGCM with random 12-byte nonce
// prepended to ciphertext: nonce(12) || ciphertext || tag(16)
// func (s *credentialService) encrypt(plaintext []byte) ([]byte, error)
// func (s *credentialService) decrypt(ciphertext []byte) ([]byte, error)
```

File: `services/agent-engine/internal/service/interfaces.go`

```go
package service

import (
    "context"

    agentv1 "github.com/unifiedvoice/proto/gen/agent/v1"
)

type LifecycleProducer interface {
    PublishSessionEvent(ctx context.Context, event *agentv1.AgentSessionLifecycleEvent) error
}

type RedisCache interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key string, value interface{}, ttl int) error
    Del(ctx context.Context, keys ...string) error
    HSet(ctx context.Context, key string, values map[string]interface{}) error
    HGetAll(ctx context.Context, key string) (map[string]string, error)
    RPush(ctx context.Context, key string, values ...interface{}) error
    LRange(ctx context.Context, key string, start, stop int64) ([]string, error)
    Expire(ctx context.Context, key string, seconds int) error
}
```

---

# 3. Backend Repository Layer

All repositories follow the `PostgresPipelineRepo` pattern: `pgxpool`, JSONB marshal/unmarshal, `([]T, int, error)` for paginated lists.

File: `services/agent-engine/internal/repository/repository.go`

```go
package repository

import (
    "context"

    "github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type AgentRepo interface {
    Create(ctx context.Context, agent *domain.Agent) error
    GetByID(ctx context.Context, tenantID, agentID string) (*domain.Agent, error)
    Update(ctx context.Context, agent *domain.Agent) error
    Delete(ctx context.Context, tenantID, agentID string) error
    ListByTenant(ctx context.Context, tenantID string, filter AgentFilter) ([]domain.Agent, int, error)
}

type AgentFilter struct {
    Status    *string
    Search    *string
    Page      int
    PageSize  int
    SortBy    string
    SortOrder string
}

type VersionRepo interface {
    Create(ctx context.Context, version *domain.AgentVersion) error
    GetByAgentAndVersion(ctx context.Context, agentID string, version int) (*domain.AgentVersion, error)
    ListByAgent(ctx context.Context, agentID string) ([]domain.AgentVersion, error)
    CountByAgent(ctx context.Context, agentID string) (int, error)
    GetLatestVersion(ctx context.Context, agentID string) (*domain.AgentVersion, error)
}

type SessionRepo interface {
    Create(ctx context.Context, session *domain.AgentSession) error
    Update(ctx context.Context, session *domain.AgentSession) error
    GetByID(ctx context.Context, sessionID string) (*domain.AgentSession, error)
    ListByAgent(ctx context.Context, agentID string, filter SessionFilter) ([]domain.AgentSession, int, error)
    BulkInsertTurns(ctx context.Context, turns []domain.SessionTurn) error
    FindActiveSessions(ctx context.Context) ([]domain.AgentSession, error)
}

type SessionFilter struct {
    Status    *string
    Page      int
    PageSize  int
    SortBy    string
    SortOrder string
}

type CredentialRepo interface {
    Create(ctx context.Context, cred *domain.AgentCredential) error
    GetByID(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, error)
    ListByTenant(ctx context.Context, tenantID string) ([]domain.AgentCredential, error)
    Update(ctx context.Context, cred *domain.AgentCredential) error
    Delete(ctx context.Context, tenantID, credentialID string) error
}

type TemplateRepo interface {
    ListActive(ctx context.Context) ([]domain.AgentTemplate, error)
    GetByID(ctx context.Context, templateID string) (*domain.AgentTemplate, error)
}
```

File: `services/agent-engine/internal/repository/agent_repo.go`

Key SQL queries:

```go
// Create
const createAgentSQL = `
    INSERT INTO agents (agent_id, tenant_id, created_by, name, description, status, tags, settings)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

// GetByID
const getAgentSQL = `
    SELECT agent_id, tenant_id, created_by, name, description, status,
           deployed_version, endpoint_slug, tags, settings, created_at, updated_at
    FROM agents
    WHERE agent_id = $1 AND tenant_id = $2`

// Update
const updateAgentSQL = `
    UPDATE agents
    SET name = $1, description = $2, status = $3, deployed_version = $4,
        endpoint_slug = $5, tags = $6, settings = $7
    WHERE agent_id = $8 AND tenant_id = $9`

// Delete (soft: set status=archived; or hard: DELETE)
const deleteAgentSQL = `DELETE FROM agents WHERE agent_id = $1 AND tenant_id = $2`

// ListByTenant (dynamic filter + pagination)
// Pattern: separate COUNT query, then SELECT with ORDER BY + LIMIT/OFFSET
// Settings JSONB is scanned as []byte, then json.Unmarshal'd
```

JSONB marshal/unmarshal pattern for `settings` field:

```go
func (r *PostgresAgentRepo) Create(ctx context.Context, agent *domain.Agent) error {
    settingsJSON, err := json.Marshal(agent.Settings)
    if err != nil {
        return fmt.Errorf("marshaling settings: %w", err)
    }

    _, err = r.pool.Exec(ctx, createAgentSQL,
        agent.AgentID, agent.TenantID, agent.CreatedBy,
        agent.Name, agent.Description, agent.Status,
        agent.Tags, settingsJSON,
    )
    if err != nil {
        return fmt.Errorf("inserting agent: %w", err)
    }
    return nil
}

func (r *PostgresAgentRepo) GetByID(ctx context.Context, tenantID, agentID string) (*domain.Agent, error) {
    var a domain.Agent
    var settingsJSON []byte

    err := r.pool.QueryRow(ctx, getAgentSQL, agentID, tenantID).Scan(
        &a.AgentID, &a.TenantID, &a.CreatedBy, &a.Name, &a.Description, &a.Status,
        &a.DeployedVersion, &a.EndpointSlug, &a.Tags, &settingsJSON, &a.CreatedAt, &a.UpdatedAt,
    )
    if err != nil {
        return nil, fmt.Errorf("querying agent: %w", err)
    }

    if err := json.Unmarshal(settingsJSON, &a.Settings); err != nil {
        return nil, fmt.Errorf("unmarshaling settings: %w", err)
    }

    return &a, nil
}
```

File: `services/agent-engine/internal/repository/version_repo.go`

Key SQL queries:

```go
const createVersionSQL = `
    INSERT INTO agent_versions (version_id, agent_id, tenant_id, version, graph_data,
                                node_count, edge_count, is_valid, validation_errors,
                                change_summary, created_by)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

const getVersionSQL = `
    SELECT version_id, agent_id, tenant_id, version, graph_data,
           node_count, edge_count, is_valid, validation_errors, change_summary,
           created_by, created_at
    FROM agent_versions
    WHERE agent_id = $1 AND version = $2`

const listVersionsSQL = `
    SELECT version_id, agent_id, tenant_id, version, graph_data,
           node_count, edge_count, is_valid, validation_errors, change_summary,
           created_by, created_at
    FROM agent_versions
    WHERE agent_id = $1
    ORDER BY version DESC`

const countVersionsSQL = `
    SELECT COUNT(*) FROM agent_versions WHERE agent_id = $1`

const latestVersionSQL = `
    SELECT version_id, agent_id, tenant_id, version, graph_data,
           node_count, edge_count, is_valid, validation_errors, change_summary,
           created_by, created_at
    FROM agent_versions
    WHERE agent_id = $1
    ORDER BY version DESC
    LIMIT 1`
```

JSONB pattern: `graph_data` is scanned as `[]byte`, then `json.Unmarshal` into `domain.GraphDefinition`. Similarly `validation_errors` into `[]domain.ValidationError`.

File: `services/agent-engine/internal/repository/session_repo.go`

Key SQL queries:

```go
const createSessionSQL = `
    INSERT INTO agent_sessions (session_id, agent_id, agent_version, tenant_id,
                                user_id, caller_identity, status, client_info, pod_id)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

const updateSessionSQL = `
    UPDATE agent_sessions
    SET status = $1, end_reason = $2, turn_count = $3, total_duration_ms = $4,
        stt_duration_ms = $5, llm_tokens_used = $6, tts_characters = $7,
        tool_calls_count = $8, avg_turn_latency_ms = $9, error_message = $10, ended_at = $11
    WHERE session_id = $12`

const bulkInsertTurnsSQL = `
    INSERT INTO agent_session_turns (turn_id, session_id, tenant_id, turn_number,
        user_text, agent_text, was_interrupted, interrupted_at_char, tool_calls,
        stt_latency_ms, llm_latency_ms, tts_latency_ms, total_latency_ms,
        llm_tokens_in, llm_tokens_out, tts_characters, started_at, completed_at)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`
```

`BulkInsertTurns` uses `pgx.Batch` for efficient multi-row insert:

```go
func (r *PostgresSessionRepo) BulkInsertTurns(ctx context.Context, turns []domain.SessionTurn) error {
    batch := &pgx.Batch{}
    for _, t := range turns {
        toolCallsJSON, err := json.Marshal(t.ToolCalls)
        if err != nil {
            return fmt.Errorf("marshaling tool_calls: %w", err)
        }
        batch.Queue(bulkInsertTurnsSQL,
            t.TurnID, t.SessionID, t.TenantID, t.TurnNumber,
            t.UserText, t.AgentText, t.WasInterrupted, t.InterruptedAtChar, toolCallsJSON,
            t.STTLatencyMs, t.LLMLatencyMs, t.TTSLatencyMs, t.TotalLatencyMs,
            t.LLMTokensIn, t.LLMTokensOut, t.TTSCharacters, t.StartedAt, t.CompletedAt,
        )
    }
    br := r.pool.SendBatch(ctx, batch)
    defer br.Close()
    for range turns {
        if _, err := br.Exec(); err != nil {
            return fmt.Errorf("inserting turn: %w", err)
        }
    }
    return nil
}
```

File: `services/agent-engine/internal/repository/credential_repo.go`

BYTEA handling for `encrypted_data`:

```go
func (r *PostgresCredentialRepo) Create(ctx context.Context, cred *domain.AgentCredential) error {
    connConfigJSON, err := json.Marshal(cred.ConnectionConfig)
    if err != nil {
        return fmt.Errorf("marshaling connection_config: %w", err)
    }

    _, err = r.pool.Exec(ctx, `
        INSERT INTO agent_credentials (credential_id, tenant_id, name, credential_type,
            provider, encrypted_data, connection_config, status, created_by)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
        cred.CredentialID, cred.TenantID, cred.Name, cred.CredentialType,
        cred.Provider, cred.EncryptedData, connConfigJSON, cred.Status, cred.CreatedBy,
    )
    // ...
}

func (r *PostgresCredentialRepo) GetByID(ctx context.Context, tenantID, credID string) (*domain.AgentCredential, error) {
    var c domain.AgentCredential
    var connConfigJSON []byte

    err := r.pool.QueryRow(ctx, `
        SELECT credential_id, tenant_id, name, credential_type, provider,
               encrypted_data, connection_config, status, last_verified_at,
               created_by, created_at, updated_at
        FROM agent_credentials
        WHERE credential_id = $1 AND tenant_id = $2`, credID, tenantID,
    ).Scan(
        &c.CredentialID, &c.TenantID, &c.Name, &c.CredentialType, &c.Provider,
        &c.EncryptedData, &connConfigJSON, &c.Status, &c.LastVerifiedAt,
        &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
    )
    // json.Unmarshal(connConfigJSON, &c.ConnectionConfig)
    // ...
}
```

---

# 4. Backend HTTP Handler

File: `services/agent-engine/internal/handler/http_handler.go`

## Complete Route Table

| Method | Path | Handler | Request Type | Response Type |
|--------|------|---------|--------------|---------------|
| POST | `/v1/agents` | CreateAgent | `CreateAgentRequest` | `Agent` (201) |
| GET | `/v1/agents` | ListAgents | query params | `[]Agent` + pagination |
| GET | `/v1/agents/:agent_id` | GetAgent | - | `Agent` |
| PUT | `/v1/agents/:agent_id` | UpdateAgent | `UpdateAgentRequest` | `Agent` |
| DELETE | `/v1/agents/:agent_id` | DeleteAgent | - | 204 |
| POST | `/v1/agents/:agent_id/deploy` | DeployAgent | `DeployRequest` | `Agent` |
| POST | `/v1/agents/:agent_id/pause` | PauseAgent | - | `Agent` |
| POST | `/v1/agents/:agent_id/versions` | SaveVersion | `SaveVersionRequest` | `AgentVersion` (201) |
| GET | `/v1/agents/:agent_id/versions` | ListVersions | - | `[]AgentVersion` |
| POST | `/v1/agents/:agent_id/rollback` | RollbackVersion | `RollbackRequest` | `Agent` |
| POST | `/v1/agents/:agent_id/clone` | CloneAgent | - | `Agent` (201) |
| POST | `/v1/agents/:agent_id/validate` | ValidateGraph | `ValidateRequest` | `ValidationResult` |
| GET | `/v1/agents/:agent_id/sessions` | ListSessions | query params | `[]AgentSession` + pagination |
| GET | `/v1/sessions/:session_id` | GetSession | - | `AgentSession` |
| GET | `/v1/sessions/:session_id/turns` | GetSessionTurns | - | `[]SessionTurn` |
| POST | `/v1/credentials` | CreateCredential | `CreateCredentialRequest` | `AgentCredential` (201) |
| GET | `/v1/credentials` | ListCredentials | - | `[]AgentCredential` |
| GET | `/v1/credentials/:credential_id` | GetCredential | - | `AgentCredential` |
| PUT | `/v1/credentials/:credential_id` | UpdateCredential | `UpdateCredentialRequest` | `AgentCredential` |
| DELETE | `/v1/credentials/:credential_id` | DeleteCredential | - | 204 |
| POST | `/v1/credentials/:credential_id/test` | TestConnection | - | `ConnectionTestResult` |
| GET | `/v1/templates` | ListTemplates | - | `[]AgentTemplate` |
| GET | `/v1/agents/:agent_id/connect` | (WS upgrade) | query params | WebSocket |

```go
type HTTPHandler struct {
    agentSvc    service.AgentService
    credSvc     service.CredentialService
    sessionMgr  service.SessionManager
    templateRepo repository.TemplateRepo
}

func NewHTTPHandler(
    agentSvc service.AgentService,
    credSvc service.CredentialService,
    sessionMgr service.SessionManager,
    templateRepo repository.TemplateRepo,
) *HTTPHandler {
    return &HTTPHandler{
        agentSvc:     agentSvc,
        credSvc:      credSvc,
        sessionMgr:   sessionMgr,
        templateRepo: templateRepo,
    }
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator, middlewares ...gin.HandlerFunc) {
    v1 := r.Group("/v1")
    v1.Use(auth.GinMiddleware(validator))
    v1.Use(middlewares...)
    {
        // Agent CRUD
        v1.POST("/agents", h.CreateAgent)
        v1.GET("/agents", h.ListAgents)
        v1.GET("/agents/:agent_id", h.GetAgent)
        v1.PUT("/agents/:agent_id", h.UpdateAgent)
        v1.DELETE("/agents/:agent_id", h.DeleteAgent)

        // Agent lifecycle
        v1.POST("/agents/:agent_id/deploy", h.DeployAgent)
        v1.POST("/agents/:agent_id/pause", h.PauseAgent)
        v1.POST("/agents/:agent_id/clone", h.CloneAgent)
        v1.POST("/agents/:agent_id/validate", h.ValidateGraph)

        // Versions
        v1.POST("/agents/:agent_id/versions", h.SaveVersion)
        v1.GET("/agents/:agent_id/versions", h.ListVersions)
        v1.POST("/agents/:agent_id/rollback", h.RollbackVersion)

        // Sessions
        v1.GET("/agents/:agent_id/sessions", h.ListSessions)
        v1.GET("/sessions/:session_id", h.GetSession)
        v1.GET("/sessions/:session_id/turns", h.GetSessionTurns)

        // Credentials
        v1.POST("/credentials", h.CreateCredential)
        v1.GET("/credentials", h.ListCredentials)
        v1.GET("/credentials/:credential_id", h.GetCredential)
        v1.PUT("/credentials/:credential_id", h.UpdateCredential)
        v1.DELETE("/credentials/:credential_id", h.DeleteCredential)
        v1.POST("/credentials/:credential_id/test", h.TestConnection)

        // Templates
        v1.GET("/templates", h.ListTemplates)
    }
}
```

Request/response binding follows the established pattern:

```go
func (h *HTTPHandler) CreateAgent(c *gin.Context) {
    uc, ok := auth.FromGinContext(c)
    if !ok {
        httputil.Error(c, apperrors.Unauthorized("authentication required"))
        return
    }

    req, err := httputil.BindAndValidate[service.CreateAgentRequest](c)
    if err != nil {
        httputil.Error(c, err)
        return
    }

    agent, err := h.agentSvc.Create(c.Request.Context(), uc.TenantID, uc.UserID, req)
    if err != nil {
        httputil.Error(c, apperrors.Wrap(err, "creating agent"))
        return
    }

    httputil.Created(c, agent)
}

type DeployRequest struct {
    Version int `json:"version" binding:"required,min=1"`
}

type RollbackRequest struct {
    Version int `json:"version" binding:"required,min=1"`
}

type ValidateRequest struct {
    GraphData domain.GraphDefinition `json:"graph_data" binding:"required"`
}

type ValidationResult struct {
    IsValid bool                    `json:"is_valid"`
    Errors  []domain.ValidationError `json:"errors"`
}
```

---

# 5. Backend WebSocket Handler

File: `services/agent-engine/internal/handler/ws_handler.go`

Follows the `streaming-stt/internal/handler/ws_handler.go` pattern exactly: JWT from query param, gorilla/websocket upgrader with `CheckOrigin: true`, message type switch loop.

```go
package handler

import (
    "context"
    "encoding/json"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
    "go.uber.org/zap"

    "github.com/unifiedvoice/pkg/auth"
    "github.com/unifiedvoice/pkg/observability"
    "github.com/unifiedvoice/services/agent-engine/internal/domain"
    "github.com/unifiedvoice/services/agent-engine/internal/service"
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  8192,  // larger than streaming-stt due to bidirectional audio
    WriteBufferSize: 8192,
    CheckOrigin: func(r *http.Request) bool {
        return true
    },
}

type WSHandler struct {
    agentSvc    service.AgentService
    graphEngine service.GraphExecutionEngine
    sessionMgr  service.SessionManager
    credSvc     service.CredentialService
    logger      *zap.Logger
}

func NewWSHandler(
    agentSvc service.AgentService,
    graphEngine service.GraphExecutionEngine,
    sessionMgr service.SessionManager,
    credSvc service.CredentialService,
) *WSHandler {
    return &WSHandler{
        agentSvc:    agentSvc,
        graphEngine: graphEngine,
        sessionMgr:  sessionMgr,
        credSvc:     credSvc,
        logger:      observability.Logger().Named("ws-handler"),
    }
}

func (h *WSHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
    r.GET("/v1/agents/:agent_id/connect", h.handleConnect(validator))
}
```

## Connection Lifecycle

```
1. Extract JWT from query param: token := c.Query("token")
2. Validate JWT -> UserContext{UserID, TenantID, OrgID, Roles}
3. Extract agent_id from path, version from query (optional, default=deployed)
4. Load agent: agentSvc.Get(tenantID, agentID)
   - Verify status == "deployed" (or allow "draft" for test panel)
5. Check concurrent session limit: sessionMgr.SessionCount() < maxConcurrent
6. Load graph version: agentSvc.GetVersion(agentID, version)
7. Compile graph: graphEngine.LoadGraph(graphData, credResolver)
8. Create session: sessionMgr.CreateSession(agentID, version, tenantID, userID, clientInfo)
9. Upgrade to WebSocket: upgrader.Upgrade(...)
10. Pre-warm providers: create ExecutionSession with STT/LLM/TTS connections
11. Send session_started JSON to client
12. Enter main message loop
13. On disconnect or end: cleanup
```

## Main Message Loop

```go
func (h *WSHandler) handleConnect(validator auth.TokenValidator) gin.HandlerFunc {
    return func(c *gin.Context) {
        // ... (steps 1-9 above) ...

        conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
        if err != nil {
            h.logger.Error("websocket upgrade failed", zap.Error(err))
            return
        }
        defer conn.Close()

        // Create execution session (pre-warm providers)
        execSession, err := h.graphEngine.LoadGraph(ctx, version.GraphData, h.credSvc)
        // ...

        // Send session_started
        _ = conn.WriteJSON(domain.OutSessionStarted{
            Type:      "session_started",
            SessionID: session.SessionID,
            AgentName: agent.Name,
            Version:   version.Version,
        })

        // Output channels
        audioOut := make(chan []byte, 100)   // TTS audio to send to client
        traceOut := make(chan domain.OutTraceEvent, 50)

        // Writer goroutine: sends audio chunks and JSON messages to client
        go h.writeLoop(conn, audioOut, traceOut, session.SessionID)

        // Idle timeout ticker
        idleTimer := time.NewTimer(time.Duration(agent.Settings.IdleTimeoutS) * time.Second)

        // Main read loop
        for {
            messageType, message, err := conn.ReadMessage()
            if err != nil {
                if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                    h.logger.Error("websocket error", zap.Error(err))
                }
                break
            }

            // Reset idle timer on any message
            idleTimer.Reset(time.Duration(agent.Settings.IdleTimeoutS) * time.Second)

            if messageType == websocket.BinaryMessage {
                // Audio data -> route to STT
                partial, final, err := h.graphEngine.RouteAudioChunk(ctx, execSession, message)
                if err != nil {
                    h.logger.Error("audio processing error", zap.Error(err))
                    _ = conn.WriteJSON(domain.OutError{Type: "error", Code: "PROCESSING_ERROR", Message: err.Error()})
                    continue
                }

                // VAD / barge-in detection: if we receive audio while TTS is playing
                if execSession.AudioBuffer != nil && !execSession.AudioBuffer.IsEmpty() && partial != nil {
                    // Barge-in detected
                    h.graphEngine.HandleBargeIn(ctx, execSession)
                    _ = conn.WriteJSON(domain.OutTTSStop{Type: "tts_stop"})
                }

                if partial != nil {
                    _ = conn.WriteJSON(partial)
                }

                if final != nil {
                    _ = conn.WriteJSON(final)
                    // Trigger LLM turn
                    go func(text string) {
                        _ = conn.WriteJSON(domain.OutTTSStart{Type: "tts_start"})
                        if err := h.graphEngine.ExecuteTurn(ctx, execSession, text, audioOut, traceOut); err != nil {
                            h.logger.Error("turn execution error", zap.Error(err))
                            _ = conn.WriteJSON(domain.OutError{Type: "error", Code: "TURN_ERROR", Message: err.Error()})
                        }
                        _ = conn.WriteJSON(domain.OutTTSEnd{Type: "tts_end"})
                    }(final.Text)
                }

            } else if messageType == websocket.TextMessage {
                var inbound domain.InboundMessage
                if err := json.Unmarshal(message, &inbound); err != nil {
                    continue
                }

                switch inbound.Type {
                case "end_session":
                    // Graceful shutdown
                    goto cleanup
                case "pause_audio":
                    // Pause STT processing (but keep WS alive)
                case "resume_audio":
                    // Resume STT processing
                case "update_variables":
                    var msg domain.ControlUpdateVars
                    json.Unmarshal(message, &msg)
                    for k, v := range msg.Variables {
                        execSession.Variables[k] = v
                    }
                }
            }
        }

    cleanup:
        h.graphEngine.Shutdown(ctx, execSession)
        h.sessionMgr.EndSession(ctx, session.SessionID, domain.EndReasonUserHangup)
        close(audioOut)
        close(traceOut)
    }
}

func (h *WSHandler) writeLoop(conn *websocket.Conn, audioOut <-chan []byte, traceOut <-chan domain.OutTraceEvent, sessionID string) {
    for {
        select {
        case chunk, ok := <-audioOut:
            if !ok {
                return
            }
            if err := conn.WriteMessage(websocket.BinaryMessage, chunk); err != nil {
                h.logger.Error("failed to write audio", zap.String("session_id", sessionID), zap.Error(err))
                return
            }
        case trace, ok := <-traceOut:
            if !ok {
                return
            }
            if err := conn.WriteJSON(trace); err != nil {
                h.logger.Error("failed to write trace", zap.String("session_id", sessionID), zap.Error(err))
                return
            }
        }
    }
}
```

## Barge-In Algorithm

```
1. User audio chunks arrive while TTS audio is being sent (audioBuffer non-empty).
2. STT provider detects speech onset (partial result with text).
3. HandleBargeIn():
   a. Call BargeInCancel() to cancel active TTS context -> stops TTS generation goroutine.
   b. Drain audioBuffer (discard unsent TTS chunks).
   c. Record interrupted agent text in conversation history:
      "[assistant (interrupted)]: partial text up to interruption point..."
   d. STT continues processing new user speech normally.
   e. Send tts_stop JSON to client so it stops playback.
4. On next STT final result, ExecuteTurn is called with new user text +
   the interrupted context already in conversation history.
```

## Backpressure Algorithm

```
AudioBuffer tracks totalDurationMs of buffered audio.
On TTS chunk produced:
    if buffer.totalDurationMs >= 2000ms (2s):
        buffer.paused = true
        signal TTS provider to pause generation (block on channel send)
    else:
        append chunk to buffer
        send to audioOut channel

writeLoop drains audioOut -> WebSocket:
    after successful write:
        buffer.totalDurationMs -= chunk_duration
        if buffer.paused && buffer.totalDurationMs < 1000ms:
            buffer.paused = false
            signal TTS provider to resume
```

---

# 6. Integration Layer

## MCP Client

File: `services/agent-engine/internal/integration/mcp_client.go`

```go
package integration

import "context"

// Transport is the abstraction over MCP communication channels.
type Transport interface {
    Send(ctx context.Context, msg []byte) error
    Receive(ctx context.Context) ([]byte, error)
    Close() error
}

// MCPClient implements the MCP protocol (JSON-RPC 2.0) over any Transport.
type MCPClient struct {
    transport    Transport
    serverURI    string
    tools        []ToolDefinition
    initialized  bool
    nextID       int64
}

type ToolDefinition struct {
    Name        string      `json:"name"`
    Description string      `json:"description"`
    InputSchema interface{} `json:"inputSchema"` // JSON Schema object
}

type ToolResult struct {
    Content []ToolResultContent `json:"content"`
    IsError bool                `json:"isError"`
}

type ToolResultContent struct {
    Type string `json:"type"` // "text" | "image" | "resource"
    Text string `json:"text,omitempty"`
}

// JSON-RPC 2.0 envelope
type jsonRPCRequest struct {
    JSONRPC string      `json:"jsonrpc"` // "2.0"
    ID      int64       `json:"id"`
    Method  string      `json:"method"`
    Params  interface{} `json:"params,omitempty"`
}

type jsonRPCResponse struct {
    JSONRPC string          `json:"jsonrpc"`
    ID      int64           `json:"id"`
    Result  json.RawMessage `json:"result,omitempty"`
    Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}

func NewMCPClient(transport Transport, serverURI string) *MCPClient {
    return &MCPClient{transport: transport, serverURI: serverURI}
}

func (c *MCPClient) Initialize(ctx context.Context) error
    // Send: {"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"unifiedvoice-agent-engine","version":"1.0"}}}
    // Receive: {"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05","capabilities":{"tools":{}},"serverInfo":{...}}}
    // Send: {"jsonrpc":"2.0","method":"notifications/initialized"}

func (c *MCPClient) ListTools(ctx context.Context) ([]ToolDefinition, error)
    // Send: {"jsonrpc":"2.0","id":2,"method":"tools/list"}
    // Receive: {"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"...","description":"...","inputSchema":{...}}]}}

func (c *MCPClient) CallTool(ctx context.Context, name string, arguments interface{}) (*ToolResult, error)
    // Send: {"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"lookup_order","arguments":{"order_id":"ORD-123"}}}
    // Receive: {"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"Order shipped"}],"isError":false}}
    // Enforce max result size: 10KB. Truncate with warning if exceeded.

func (c *MCPClient) Close() error
```

### Transport Implementations

File: `services/agent-engine/internal/integration/transport_stdio.go`

```go
// StdioTransport executes a command (e.g., "npx -y @mcp/server") and communicates
// via stdin (JSON-RPC requests) and stdout (JSON-RPC responses).
type StdioTransport struct {
    cmd    *exec.Cmd
    stdin  io.WriteCloser
    stdout *bufio.Scanner
    stderr io.ReadCloser
    mu     sync.Mutex
}

func NewStdioTransport(command string, args []string, env []string) (*StdioTransport, error)
    // exec.Command(command, args...)
    // Set cmd.Env, capture stdin/stdout/stderr pipes
    // Start process

func (t *StdioTransport) Send(ctx context.Context, msg []byte) error
    // Write msg + "\n" to stdin

func (t *StdioTransport) Receive(ctx context.Context) ([]byte, error)
    // Read line from stdout via scanner
    // Detect process exit via scanner.Err()

func (t *StdioTransport) Close() error
    // Close stdin, kill process, wait
```

File: `services/agent-engine/internal/integration/transport_sse.go`

```go
// SSETransport connects to an MCP server via HTTP SSE.
type SSETransport struct {
    baseURL    string
    httpClient *http.Client
    eventCh    chan []byte
    sendURL    string // discovered from SSE endpoint event
}

func NewSSETransport(baseURL string) (*SSETransport, error)
    // GET {baseURL}/sse -> SSE stream
    // First event provides the POST endpoint URL for sending messages

func (t *SSETransport) Send(ctx context.Context, msg []byte) error
    // POST to sendURL with msg as body

func (t *SSETransport) Receive(ctx context.Context) ([]byte, error)
    // Read from eventCh (populated by SSE reader goroutine)
```

File: `services/agent-engine/internal/integration/transport_http.go`

```go
// StreamableHTTPTransport uses HTTP POST with streaming response.
type StreamableHTTPTransport struct {
    baseURL    string
    httpClient *http.Client
    sessionID  string // Mcp-Session-Id header
}

func NewStreamableHTTPTransport(baseURL string) *StreamableHTTPTransport

func (t *StreamableHTTPTransport) Send(ctx context.Context, msg []byte) error
    // POST to baseURL with JSON-RPC body
    // Include Mcp-Session-Id header if established

func (t *StreamableHTTPTransport) Receive(ctx context.Context) ([]byte, error)
    // Read response body (may be SSE or direct JSON)
```

### MCP Connection Pool

File: `services/agent-engine/internal/integration/mcp_pool.go`

```go
// MCPConnectionPool manages reusable MCP client connections.
type MCPConnectionPool struct {
    clients map[string]*pooledClient // keyed by serverURI
    mu      sync.RWMutex
    maxIdle time.Duration // 5 minutes
}

type pooledClient struct {
    client   *MCPClient
    refCount int32
    lastUsed time.Time
    breaker  *CircuitBreaker
}

func NewMCPConnectionPool() *MCPConnectionPool

func (p *MCPConnectionPool) Get(ctx context.Context, serverURI string, config domain.ConnectionConfig, cred *domain.DecryptedCredential) (*MCPClient, error)
    // If existing client for serverURI and it's healthy: increment refCount, return
    // Otherwise: create transport based on config.Transport, create MCPClient, Initialize, ListTools, cache

func (p *MCPConnectionPool) Release(serverURI string)
    // Decrement refCount

func (p *MCPConnectionPool) CloseAll()
    // Close all clients

// CircuitBreaker: after 3 consecutive failures, open for 60s.
type CircuitBreaker struct {
    failures    int
    lastFailure time.Time
    state       string // "closed" | "open" | "half-open"
    threshold   int    // 3
    resetAfter  time.Duration // 60s
}
```

### RAGFlow Client

File: `services/agent-engine/internal/integration/ragflow_client.go`

```go
type RAGFlowClient struct {
    baseURL    string
    apiKey     string
    httpClient *http.Client
    breaker    *CircuitBreaker
    logger     *zap.Logger
}

func NewRAGFlowClient(baseURL, apiKey string) *RAGFlowClient {
    return &RAGFlowClient{
        baseURL:    baseURL,
        apiKey:     apiKey,
        httpClient: &http.Client{Timeout: 10 * time.Second},
        breaker:    NewCircuitBreaker(3, 60*time.Second),
        logger:     observability.Logger().Named("ragflow-client"),
    }
}

type RetrievalRequest struct {
    DatasetID           string  `json:"dataset_id"`
    Question            string  `json:"question"`
    TopK                int     `json:"top_k"`
    SimilarityThreshold float64 `json:"similarity_threshold"`
    Reranking           bool    `json:"reranking"`
}

type RetrievalResult struct {
    Chunks []RetrievedChunk `json:"chunks"`
}

type RetrievedChunk struct {
    Content    string  `json:"content"`
    DocName    string  `json:"doc_name"`
    Page       int     `json:"page"`
    Score      float64 `json:"score"`
}

func (c *RAGFlowClient) Retrieve(ctx context.Context, req RetrievalRequest) (*RetrievalResult, error)
    // POST {baseURL}/api/v1/retrieval
    // Headers: Authorization: Bearer {apiKey}
    // Body: JSON req
    // Circuit breaker check before call
    // On success: reset breaker
    // On failure: record failure in breaker

func (c *RAGFlowClient) ListDatasets(ctx context.Context) ([]Dataset, error)
    // GET {baseURL}/api/v1/datasets
    // Returns list of datasets for UI configuration dropdown

func (c *RAGFlowClient) CreateSession(ctx context.Context, chatID, name string) (string, error)
    // POST {baseURL}/api/v1/chats/{chatID}/sessions
    // Body: {"name": name}
    // Returns session ID for multi-turn conversation
    // Circuit breaker check before call

func (c *RAGFlowClient) Converse(ctx context.Context, req ConversationRequest) (*ConversationResponse, error)
    // POST {baseURL}/api/v1/chat/completions
    // Body: {"chat_id", "session_id", "question", "stream": false}
    // Returns answer from RAGFlow chat assistant with RAG context
    // Circuit breaker check before call

func (c *RAGFlowClient) DeleteSession(ctx context.Context, chatID, sessionID string) error
    // DELETE {baseURL}/api/v1/chats/{chatID}/sessions
    // Body: {"ids": [sessionID]}
    // Cleans up RAGFlow session on agent session end

func (c *RAGFlowClient) HealthCheck(ctx context.Context) error
    // GET {baseURL}/api/v1/health (or similar)
    // Used during agent deploy validation

func (c *RAGFlowClient) Close()
    // Close httpClient idle connections

// Multi-turn conversation types:

type ConversationRequest struct {
    ChatID    string `json:"chat_id"`
    SessionID string `json:"session_id,omitempty"`
    Question  string `json:"question"`
    Stream    bool   `json:"stream"`
}

type ConversationResponse struct {
    SessionID string `json:"session_id"`
    Answer    string `json:"answer"`
}
```

---

# 7. Provider Layer

File: `services/agent-engine/internal/provider/provider.go`

```go
package provider

import "context"

// ─── STT Streaming Provider ──────────────────────────────

type STTStreamHandle interface {
    ID() string
}

type STTPartialResult struct {
    Text       string
    Confidence float64
}

type STTFinalResult struct {
    Text       string
    Confidence float64
    DurationMs int64
}

type STTStreamingProvider interface {
    StartStream(ctx context.Context, language string, sampleRate int) (STTStreamHandle, error)
    SendAudio(ctx context.Context, handle STTStreamHandle, chunk []byte) (*STTPartialResult, *STTFinalResult, error)
    EndStream(ctx context.Context, handle STTStreamHandle) (*STTFinalResult, error)
    Close(handle STTStreamHandle) error
}

// ─── LLM Streaming Provider ─────────────────────────────

type LLMChunkType int

const (
    LLMChunkTextDelta    LLMChunkType = iota
    LLMChunkToolCallDelta
    LLMChunkDone
    LLMChunkError
)

type LLMChunk struct {
    Type              LLMChunkType
    Text              string // for TextDelta
    ToolCallID        string // for ToolCallDelta
    ToolCallName      string // for ToolCallDelta (first chunk only)
    ToolCallArgFragment string // for ToolCallDelta
    Error             error  // for Error
    Usage             *LLMUsage // for Done
}

type LLMUsage struct {
    PromptTokens     int `json:"prompt_tokens"`
    CompletionTokens int `json:"completion_tokens"`
    TotalTokens      int `json:"total_tokens"`
}

type LLMMessage struct {
    Role       string         `json:"role"`
    Content    string         `json:"content,omitempty"`
    ToolCalls  []LLMToolCall  `json:"tool_calls,omitempty"`
    ToolCallID string         `json:"tool_call_id,omitempty"`
}

type LLMToolCall struct {
    ID       string          `json:"id"`
    Type     string          `json:"type"`
    Function LLMFunctionCall `json:"function"`
}

type LLMFunctionCall struct {
    Name      string `json:"name"`
    Arguments string `json:"arguments"`
}

type LLMStreamingProvider interface {
    StreamCompletion(ctx context.Context, messages []LLMMessage, tools []LLMToolDefinition, config LLMConfig) (<-chan LLMChunk, error)
}

type LLMConfig struct {
    Model       string
    Temperature float64
    MaxTokens   int
}

type LLMToolDefinition struct {
    Type     string          `json:"type"` // "function"
    Function LLMFunctionDef  `json:"function"`
}

type LLMFunctionDef struct {
    Name        string      `json:"name"`
    Description string      `json:"description"`
    Parameters  interface{} `json:"parameters"`
}

// ─── TTS Streaming Provider ──────────────────────────────

type TTSStreamingProvider interface {
    Synthesize(ctx context.Context, text string, config TTSConfig) (<-chan []byte, error)
}

type TTSConfig struct {
    Voice      string
    Speed      float64
    Format     string // "pcm_s16le"
    SampleRate int    // 16000
}
```

### OpenAI STT Implementation

File: `services/agent-engine/internal/provider/stt_openai.go`

```go
type OpenAISTTProvider struct {
    apiKey  string
    baseURL string
    model   string
    client  *http.Client
    logger  *zap.Logger
}

func NewOpenAISTTProvider(apiKey, baseURL, model string) STTStreamingProvider

// StartStream: Opens a WebSocket or HTTP/2 streaming connection to OpenAI Whisper API.
// SendAudio: Sends PCM audio chunks. Returns partial/final transcripts from the streaming response.
// EndStream: Sends end-of-audio signal, collects final transcript.
// Close: Closes the connection.
```

### OpenAI LLM Implementation

File: `services/agent-engine/internal/provider/llm_openai.go`

```go
type OpenAILLMProvider struct {
    apiKey  string
    baseURL string
    client  *http.Client
    logger  *zap.Logger
}

func NewOpenAILLMProvider(apiKey, baseURL string) LLMStreamingProvider

func (p *OpenAILLMProvider) StreamCompletion(ctx context.Context, messages []LLMMessage, tools []LLMToolDefinition, config LLMConfig) (<-chan LLMChunk, error) {
    // POST {baseURL}/v1/chat/completions
    // Body: {model, messages, tools, stream: true, stream_options: {include_usage: true}}
    // Read SSE response line by line:
    //   data: {"choices":[{"delta":{"content":"Hello"}}]}  -> LLMChunkTextDelta
    //   data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"search","arguments":"{\"q\":"}}]}}]}  -> LLMChunkToolCallDelta
    //   data: {"usage":{"prompt_tokens":100,"completion_tokens":50}}  -> attach to Done chunk
    //   data: [DONE]  -> LLMChunkDone
}
```

### OpenAI TTS Streaming Implementation

File: `services/agent-engine/internal/provider/tts_openai.go`

```go
type OpenAITTSProvider struct {
    apiKey  string
    baseURL string
    model   string
    client  *http.Client
    logger  *zap.Logger
}

func NewOpenAITTSProvider(apiKey, baseURL, model string) TTSStreamingProvider

func (p *OpenAITTSProvider) Synthesize(ctx context.Context, text string, config TTSConfig) (<-chan []byte, error) {
    // POST {baseURL}/v1/audio/speech
    // Body: {model, input: text, voice: config.Voice, response_format: "pcm", speed: config.Speed}
    // Stream response body: read in 4096-byte chunks, send to output channel
    // Each chunk is raw PCM audio (Int16, 24kHz from OpenAI, may need resampling to 16kHz)
}
```

### Provider Factory

File: `services/agent-engine/internal/provider/factory.go`

```go
type ProviderFactory interface {
    CreateSTTProvider(providerName string, cred *domain.DecryptedCredential) (STTStreamingProvider, error)
    CreateLLMProvider(providerName string, cred *domain.DecryptedCredential) (LLMStreamingProvider, error)
    CreateTTSProvider(providerName string, cred *domain.DecryptedCredential) (TTSStreamingProvider, error)
}

type providerFactory struct {
    defaults map[string]string // default provider configs from config.yaml
}

func NewProviderFactory(defaults map[string]string) ProviderFactory {
    return &providerFactory{defaults: defaults}
}

func (f *providerFactory) CreateSTTProvider(name string, cred *domain.DecryptedCredential) (STTStreamingProvider, error) {
    switch name {
    case "openai":
        return NewOpenAISTTProvider(cred.APIKey, cred.BaseURL, "whisper-1"), nil
    case "local":
        return NewLocalWhisperSTTProvider(cred.BaseURL), nil
    default:
        return nil, fmt.Errorf("unknown STT provider: %s", name)
    }
}
// Similar for LLM and TTS
```

---

# 8. Frontend Component Specifications

## New Dependency

Add to `web/package.json`:
```json
"@xyflow/react": "^12.x.x"
```

## Sidebar Update

In `web/src/components/layout/sidebar.tsx`, add to `navItems` array (between TTS and Analytics):

```typescript
import { Bot } from "lucide-react";
// ...
{ label: "Agents", href: "/agents", icon: Bot },
```

## React Flow Canvas Component Tree

```
<AgentCanvasPage>                    // web/src/app/(portal)/agents/[id]/page.tsx
  <ReactFlowProvider>
    <div className="flex h-screen">
      <NodePalette />                // Left sidebar (200px)
      <div className="flex-1 relative">
        <CanvasToolbar />            // Top bar (absolute)
        <CanvasWorkspace />          // React Flow canvas (fills remaining)
          <ReactFlow
            nodes={nodes}
            edges={edges}
            nodeTypes={customNodeTypes}
            edgeTypes={customEdgeTypes}
            onNodesChange={...}
            onEdgesChange={...}
            onConnect={...}
          >
            <Background />
            <Controls />
            <MiniMap />
          </ReactFlow>
        </CanvasWorkspace>
      </div>
      <NodeConfigPanel />            // Right slide-out (320px, conditional)
      <TestPanel />                  // Right drawer (400px, conditional)
    </div>
  </ReactFlowProvider>
</AgentCanvasPage>
```

## Custom Node Components

Each node uses `BaseAgentNode` as a wrapper that provides consistent styling, selection highlight, status indicator, and port handles.

File: `web/src/components/agents/nodes/base-agent-node.tsx`

```typescript
interface BaseAgentNodeProps {
  id: string;
  label: string;
  icon: LucideIcon;
  color: string;        // tailwind border color class
  selected: boolean;
  children?: ReactNode; // node-specific content
  inputs: HandleDef[];  // left-side ports
  outputs: HandleDef[];  // right-side ports
}

interface HandleDef {
  id: string;
  type: "audio" | "text" | "tool";
  label: string;
  position: Position; // top offset %
}
```

### Port Definitions per Node Type

| Node Type | Input Handles | Output Handles |
|-----------|--------------|----------------|
| Voice Trigger | `audio-in` (audio) | `audio-out` (audio) |
| STT | `audio-in` (audio) | `text-out` (text) |
| LLM Brain | `text-in` (text), `tool-result` (tool) | `text-out` (text), `tool-call` (tool) |
| TTS | `text-in` (text) | `audio-out` (audio) |
| RAGFlow | `tool-call` (tool) | `tool-result` (tool) |
| MCP Tool | `tool-call` (tool) | `tool-result` (tool) |
| Conditional | `data-in` (text) | `branch-1` (text), `branch-2` (text), ... |
| Variable | `data-in` (text) | `data-out` (text) |
| Conv. Memory | `text-in` (text) | `context-out` (text) |
| Human Handoff | `trigger-in` (text) | (none) |
| Function | `data-in` (tool) | `data-out` (tool) |

## Custom Edge Types

```typescript
// web/src/components/agents/edges/audio-edge.tsx
// Animated pulsing edge in blue/teal. Uses ReactFlow's getBezierPath.
// Renders a <path> with CSS animation for "flowing audio" visual.

// web/src/components/agents/edges/text-edge.tsx
// Dotted gray edge for text connections.

// web/src/components/agents/edges/tool-edge.tsx
// Dashed orange edge for tool connections.
```

## Zustand Store

File: `web/src/stores/agent-canvas-store.ts`

```typescript
import { create } from "zustand";
import type { Node, Edge, OnNodesChange, OnEdgesChange, Connection } from "@xyflow/react";

interface UndoableState {
  nodes: Node[];
  edges: Edge[];
}

interface AgentCanvasState {
  // Graph state
  nodes: Node[];
  edges: Edge[];
  selectedNodeId: string | null;

  // Undo/redo
  undoStack: UndoableState[];
  redoStack: UndoableState[];
  canUndo: boolean;
  canRedo: boolean;

  // Metadata
  isDirty: boolean;
  validationErrors: ValidationError[];
  deployedVersion: number | null;

  // Node/edge mutation
  setNodes: (nodes: Node[]) => void;
  setEdges: (edges: Edge[]) => void;
  onNodesChange: OnNodesChange;
  onEdgesChange: OnEdgesChange;
  onConnect: (connection: Connection) => void;
  addNode: (type: string, position: { x: number; y: number }) => void;
  removeNode: (nodeId: string) => void;
  updateNodeConfig: (nodeId: string, config: Record<string, unknown>) => void;

  // Selection
  selectNode: (nodeId: string | null) => void;

  // Undo/redo
  pushUndo: () => void;
  undo: () => void;
  redo: () => void;

  // Persistence
  markClean: () => void;
  validate: () => ValidationError[];
  loadFromVersion: (graphData: GraphData) => void;
  serializeForSave: () => GraphData;
}

export const useAgentCanvasStore = create<AgentCanvasState>((set, get) => ({
  nodes: [],
  edges: [],
  selectedNodeId: null,
  undoStack: [],
  redoStack: [],
  canUndo: false,
  canRedo: false,
  isDirty: false,
  validationErrors: [],
  deployedVersion: null,

  setNodes: (nodes) => set({ nodes, isDirty: true }),
  setEdges: (edges) => set({ edges, isDirty: true }),

  onNodesChange: (changes) => {
    // Apply applyNodeChanges from @xyflow/react
    // set isDirty: true
  },

  addNode: (type, position) => {
    const state = get();
    state.pushUndo();
    const id = `node-${Date.now()}`;
    const newNode = { id, type, position, data: { label: defaultLabel(type), config: defaultConfig(type) } };
    set({ nodes: [...state.nodes, newNode], isDirty: true });
  },

  pushUndo: () => {
    const { nodes, edges, undoStack } = get();
    const snapshot = { nodes: structuredClone(nodes), edges: structuredClone(edges) };
    const newStack = [...undoStack, snapshot].slice(-50); // max 50 undo levels
    set({ undoStack: newStack, redoStack: [], canUndo: true, canRedo: false });
  },

  undo: () => {
    const { undoStack, redoStack, nodes, edges } = get();
    if (undoStack.length === 0) return;
    const prev = undoStack[undoStack.length - 1];
    set({
      nodes: prev.nodes,
      edges: prev.edges,
      undoStack: undoStack.slice(0, -1),
      redoStack: [...redoStack, { nodes, edges }],
      canUndo: undoStack.length > 1,
      canRedo: true,
      isDirty: true,
    });
  },

  // ... redo, validate, loadFromVersion, serializeForSave similarly
}));
```

## Hook Interfaces

File: `web/src/hooks/use-agents.ts`

```typescript
export function useAgents(filters: AgentFilters = {}) {
  return useQuery({
    queryKey: ["agents", filters],
    queryFn: () => fetchAgents(filters),
    staleTime: 30_000,
  });
}

export function useAgent(id: string) {
  return useQuery({
    queryKey: ["agents", id],
    queryFn: () => fetchAgent(id),
    enabled: !!id,
    staleTime: 10_000,
  });
}

export function useCreateAgent() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (req: CreateAgentRequest) => createAgent(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agents"] });
      toast.success("Agent created");
    },
    onError: (err: Error) => toast.error(err.message || "Failed to create agent"),
  });
}

export function useUpdateAgent() { /* same pattern */ }
export function useDeleteAgent() { /* same pattern */ }
export function useDeployAgent() { /* same pattern, invalidates ["agents", id] */ }
export function usePauseAgent() { /* same pattern */ }
export function useCloneAgent() { /* same pattern */ }
```

File: `web/src/hooks/use-agent-canvas.ts`

```typescript
export function useAgentCanvas(agentId: string) {
  // Wraps the Zustand store + TanStack Query for version load/save
  const store = useAgentCanvasStore();

  const { data: versions } = useQuery({
    queryKey: ["agents", agentId, "versions"],
    queryFn: () => fetchVersions(agentId),
  });

  const saveVersionMutation = useMutation({
    mutationFn: (req: SaveVersionRequest) => saveVersion(agentId, req),
    onSuccess: (version) => {
      store.markClean();
      queryClient.invalidateQueries({ queryKey: ["agents", agentId, "versions"] });
      toast.success(`Version ${version.version} saved`);
    },
  });

  return { ...store, versions, saveVersion: saveVersionMutation.mutateAsync };
}
```

File: `web/src/hooks/use-agent-sessions.ts`

```typescript
export function useAgentSessions(agentId: string, filters: SessionFilters = {}) {
  return useQuery({
    queryKey: ["agents", agentId, "sessions", filters],
    queryFn: () => fetchSessions(agentId, filters),
    staleTime: 15_000,
  });
}

export function useAgentSession(sessionId: string) {
  return useQuery({
    queryKey: ["sessions", sessionId],
    queryFn: () => fetchSession(sessionId),
    enabled: !!sessionId,
  });
}

export function useSessionTurns(sessionId: string) {
  return useQuery({
    queryKey: ["sessions", sessionId, "turns"],
    queryFn: () => fetchSessionTurns(sessionId),
    enabled: !!sessionId,
  });
}
```

File: `web/src/hooks/use-agent-credentials.ts`

```typescript
export function useCredentials() {
  return useQuery({
    queryKey: ["credentials"],
    queryFn: () => fetchCredentials(),
    staleTime: 60_000,
  });
}

export function useCreateCredential() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (req: CreateCredentialRequest) => createCredential(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["credentials"] });
      toast.success("Credential created");
    },
  });
}

export function useTestCredential() {
  return useMutation({
    mutationFn: (id: string) => testCredential(id),
  });
}
```

---

# 9. Frontend WebSocket Hook

File: `web/src/hooks/use-agent-test.ts`

This extends the `useStreamingSTT` pattern with bidirectional audio (send microphone PCM, receive and play TTS PCM).

```typescript
"use client";

import { useCallback, useRef, useState } from "react";
import { getAccessToken } from "@/lib/api/client";

interface ConversationTurn {
  role: "user" | "agent";
  text: string;
  was_interrupted?: boolean;
  latency_ms?: number;
}

interface TraceEvent {
  node_id: string;
  node_type: string;
  event: "enter" | "exit";
  duration_ms?: number;
  timestamp: number;
}

interface AgentTestState {
  isConnected: boolean;
  isRecording: boolean;
  sessionId: string;
  partial: string;           // current partial STT text
  transcript: ConversationTurn[];
  traceEvents: TraceEvent[];
  error: string | null;
  latencyMs: number | null;  // last turn latency
  isAgentSpeaking: boolean;
}

export function useAgentTest(agentId: string) {
  const [state, setState] = useState<AgentTestState>({
    isConnected: false,
    isRecording: false,
    sessionId: "",
    partial: "",
    transcript: [],
    traceEvents: [],
    error: null,
    latencyMs: null,
    isAgentSpeaking: false,
  });

  const wsRef = useRef<WebSocket | null>(null);
  const mediaStreamRef = useRef<MediaStream | null>(null);
  const processorRef = useRef<ScriptProcessorNode | null>(null);
  const captureContextRef = useRef<AudioContext | null>(null);

  // Playback: separate AudioContext for playing received TTS audio
  const playbackContextRef = useRef<AudioContext | null>(null);
  const audioQueueRef = useRef<Float32Array[]>([]);
  const isPlayingRef = useRef(false);
  const nextPlayTimeRef = useRef(0);

  // ─── Audio Capture (same as useStreamingSTT) ───────────

  const startAudioCapture = useCallback((stream: MediaStream, ws: WebSocket, audioContext: AudioContext) => {
    const source = audioContext.createMediaStreamSource(stream);
    const processor = audioContext.createScriptProcessor(4096, 1, 1);
    processorRef.current = processor;

    processor.onaudioprocess = (e) => {
      if (ws.readyState !== WebSocket.OPEN) return;
      const float32 = e.inputBuffer.getChannelData(0);
      const int16 = new Int16Array(float32.length);
      for (let i = 0; i < float32.length; i++) {
        const s = Math.max(-1, Math.min(1, float32[i]));
        int16[i] = s < 0 ? s * 0x8000 : s * 0x7fff;
      }
      ws.send(int16.buffer);
    };

    source.connect(processor);
    processor.connect(audioContext.destination);
  }, []);

  // ─── Audio Playback (decodes PCM from server, queues for playback) ─

  const initPlayback = useCallback(() => {
    if (!playbackContextRef.current) {
      playbackContextRef.current = new AudioContext({ sampleRate: 16000 });
    }
  }, []);

  const enqueueAudio = useCallback((pcmData: ArrayBuffer) => {
    const ctx = playbackContextRef.current;
    if (!ctx) return;

    // Decode Int16 PCM to Float32
    const int16 = new Int16Array(pcmData);
    const float32 = new Float32Array(int16.length);
    for (let i = 0; i < int16.length; i++) {
      float32[i] = int16[i] / 32768;
    }

    audioQueueRef.current.push(float32);
    if (!isPlayingRef.current) {
      drainAudioQueue();
    }
  }, []);

  const drainAudioQueue = useCallback(() => {
    const ctx = playbackContextRef.current;
    if (!ctx) return;

    isPlayingRef.current = true;
    const currentTime = ctx.currentTime;
    if (nextPlayTimeRef.current < currentTime) {
      nextPlayTimeRef.current = currentTime;
    }

    while (audioQueueRef.current.length > 0) {
      const samples = audioQueueRef.current.shift()!;
      const buffer = ctx.createBuffer(1, samples.length, 16000);
      buffer.copyToChannel(samples, 0);
      const source = ctx.createBufferSource();
      source.buffer = buffer;
      source.connect(ctx.destination);
      source.start(nextPlayTimeRef.current);
      nextPlayTimeRef.current += buffer.duration;
    }

    isPlayingRef.current = false;
  }, []);

  const stopPlayback = useCallback(() => {
    audioQueueRef.current = [];
    nextPlayTimeRef.current = 0;
    // Note: cannot easily stop already-scheduled AudioBufferSourceNodes;
    // the tts_stop message prevents queueing more chunks.
  }, []);

  // ─── Connect ───────────────────────────────────────────

  const connect = useCallback(async (version?: number) => {
    try {
      setState((prev) => ({ ...prev, error: null, transcript: [], partial: "", traceEvents: [] }));

      const stream = await navigator.mediaDevices.getUserMedia({
        audio: { sampleRate: 16000, channelCount: 1, echoCancellation: true },
      });
      mediaStreamRef.current = stream;

      const captureCtx = new AudioContext({ sampleRate: 16000 });
      captureContextRef.current = captureCtx;
      if (captureCtx.state === "suspended") await captureCtx.resume();

      initPlayback();

      const token = getAccessToken();
      if (!token) {
        setState((prev) => ({ ...prev, error: "Not authenticated" }));
        return;
      }

      const baseUrl = process.env.NEXT_PUBLIC_AGENT_ENGINE_WS_URL || "ws://localhost";
      const versionParam = version ? `&version=${version}` : "";
      const wsUrl = `${baseUrl}/v1/agents/${agentId}/connect?token=${token}${versionParam}`;

      const ws = new WebSocket(wsUrl);
      wsRef.current = ws;

      ws.binaryType = "arraybuffer";

      ws.onopen = () => {
        setState((prev) => ({ ...prev, isConnected: true }));
      };

      ws.onmessage = (event) => {
        if (event.data instanceof ArrayBuffer) {
          // Binary: TTS audio chunk
          enqueueAudio(event.data);
          return;
        }

        const msg = JSON.parse(event.data as string);

        switch (msg.type) {
          case "session_started":
            setState((prev) => ({ ...prev, sessionId: msg.session_id, isRecording: true }));
            startAudioCapture(stream, ws, captureCtx);
            break;

          case "partial":
            setState((prev) => ({ ...prev, partial: msg.text || "" }));
            break;

          case "stt_final":
            setState((prev) => ({
              ...prev,
              partial: "",
              transcript: [...prev.transcript, { role: "user", text: msg.text }],
            }));
            break;

          case "tts_start":
            setState((prev) => ({ ...prev, isAgentSpeaking: true }));
            break;

          case "tts_end":
            setState((prev) => ({ ...prev, isAgentSpeaking: false }));
            break;

          case "tts_stop":
            stopPlayback();
            setState((prev) => ({ ...prev, isAgentSpeaking: false }));
            break;

          case "llm_token":
            // Accumulate agent response text for transcript
            setState((prev) => {
              const last = prev.transcript[prev.transcript.length - 1];
              if (last && last.role === "agent") {
                const updated = [...prev.transcript];
                updated[updated.length - 1] = { ...last, text: last.text + msg.token };
                return { ...prev, transcript: updated };
              }
              return { ...prev, transcript: [...prev.transcript, { role: "agent", text: msg.token }] };
            });
            break;

          case "tool_call_start":
          case "tool_call_end":
            // Could display in UI trace
            break;

          case "trace":
            setState((prev) => ({
              ...prev,
              traceEvents: [...prev.traceEvents, msg as TraceEvent],
            }));
            break;

          case "session_end":
            setState((prev) => ({
              ...prev,
              isConnected: false,
              isRecording: false,
              isAgentSpeaking: false,
              latencyMs: null,
            }));
            break;

          case "error":
            setState((prev) => ({ ...prev, error: msg.message }));
            break;
        }
      };

      ws.onerror = () => {
        setState((prev) => ({ ...prev, error: "WebSocket connection failed", isConnected: false }));
      };

      ws.onclose = () => {
        setState((prev) => ({ ...prev, isConnected: false, isRecording: false }));
      };
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to access microphone";
      setState((prev) => ({ ...prev, error: message }));
    }
  }, [agentId, startAudioCapture, initPlayback, enqueueAudio, stopPlayback]);

  // ─── Disconnect ────────────────────────────────────────

  const disconnect = useCallback(() => {
    if (processorRef.current) { processorRef.current.disconnect(); processorRef.current = null; }
    if (captureContextRef.current) { captureContextRef.current.close(); captureContextRef.current = null; }
    if (playbackContextRef.current) { playbackContextRef.current.close(); playbackContextRef.current = null; }
    if (mediaStreamRef.current) { mediaStreamRef.current.getTracks().forEach((t) => t.stop()); mediaStreamRef.current = null; }
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: "end_session" }));
      wsRef.current.close();
      wsRef.current = null;
    }
    stopPlayback();
    setState((prev) => ({ ...prev, isConnected: false, isRecording: false, isAgentSpeaking: false }));
  }, [stopPlayback]);

  return { ...state, connect, disconnect };
}
```

---

# 10. Infrastructure

## Dockerfile

File: `services/agent-engine/Dockerfile`

```dockerfile
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/agent-engine/go.mod services/agent-engine/go.sum ./services/agent-engine/

RUN cd services/agent-engine && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/agent-engine/ ./services/agent-engine/

RUN cd services/agent-engine && CGO_ENABLED=0 GOOS=linux go build -o /agent-engine-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

COPY --from=builder /agent-engine-server /agent-engine-server
COPY services/agent-engine/config.yaml /config.yaml
COPY migrations/agent-engine/ /migrations/agent-engine/

ENV AGENT_ENGINE_CONFIG_PATH=/config.yaml
ENV AGENT_ENGINE_MIGRATIONS_PATH=/migrations/agent-engine

EXPOSE 8097

ENTRYPOINT ["/agent-engine-server"]
```

Note: `debian:bookworm-slim` is used instead of `distroless` because the MCP stdio transport requires `exec.Command` to launch child processes, which needs a shell and libc. The HLD specifies distroless, but for services making external HTTP calls and executing subprocesses, bookworm-slim is the correct choice (matching services like `ingestion` and `llm-enrichment`).

## Kubernetes Deployment + Service

Append to `deployments/k8s/base/services.yaml`:

```yaml
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: agent-engine
  namespace: unifiedvoice
spec:
  replicas: 1
  selector:
    matchLabels:
      app: agent-engine
  template:
    metadata:
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8097"
        prometheus.io/path: "/metrics"
      labels:
        app: agent-engine
    spec:
      initContainers:
        - name: wait-postgres
          image: postgres:16-alpine
          command: ['sh', '-c', 'until pg_isready -h postgres -U unifiedvoice; do sleep 2; done']
        - name: wait-kafka
          image: busybox:1.36
          command: ['sh', '-c', 'until nc -z kafka-0.kafka.unifiedvoice.svc.cluster.local 9092; do sleep 2; done']
      containers:
        - name: agent-engine
          image: unifiedvoice/agent-engine:latest
          imagePullPolicy: Never
          ports:
            - containerPort: 8097
          env:
            - name: AGENT_ENGINE_CONFIG_PATH
              value: /etc/config/config.yaml
            - name: AGENT_ENGINE_MIGRATIONS_PATH
              value: /migrations/agent-engine
          volumeMounts:
            - name: config
              mountPath: /etc/config
            - name: jwt-keys
              mountPath: /keys
              readOnly: true
            - name: encryption-key
              mountPath: /encryption
              readOnly: true
          resources:
            requests:
              memory: "256Mi"
              cpu: "200m"
            limits:
              memory: "1Gi"
              cpu: "1000m"
          readinessProbe:
            httpGet:
              path: /healthz
              port: 8097
            initialDelaySeconds: 5
            periodSeconds: 5
      volumes:
        - name: config
          configMap:
            name: agent-engine-config
        - name: jwt-keys
          secret:
            secretName: jwt-keys
        - name: encryption-key
          secret:
            secretName: agent-encryption-key
---
apiVersion: v1
kind: Service
metadata:
  name: agent-engine
  namespace: unifiedvoice
spec:
  selector:
    app: agent-engine
  ports:
    - port: 8097
      targetPort: 8097
  type: ClusterIP
```

## ConfigMap

Append to `deployments/k8s/base/configmaps.yaml`:

```yaml
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: agent-engine-config
  namespace: unifiedvoice
data:
  config.yaml: |
    server:
      port: 8097
      mode: release
    database:
      host: postgres
      port: 5432
      database: unifiedvoice_agent_engine
      user: unifiedvoice
      password: dev_password
      max_conns: 30
      min_conns: 10
    obs:
      service_name: agent-engine
      environment: kind
      log_level: info
      otlp_endpoint: otel-collector:4317
    redis:
      addrs:
        - redis:6379
    kafka:
      brokers:
        - kafka-0.kafka.unifiedvoice.svc.cluster.local:9092
      lifecycle_topic: agent.sessions.lifecycle
      group_id: agent-engine
    jwt:
      public_key_path: /keys/jwt-public.pem
      issuer: unifiedvoice
      audience: unifiedvoice-api
    encryption:
      key_path: /encryption/agent-encryption.key
    session:
      max_concurrent: 50
      max_duration_s: 7200
      idle_timeout_s: 300
      cleanup_interval_s: 30
    providers:
      stt:
        default: openai
      llm:
        default: openai
      tts:
        default: openai
```

## HPA

Append to `deployments/k8s/base/hpa.yaml`:

```yaml
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: agent-engine-hpa
  namespace: unifiedvoice
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: agent-engine
  minReplicas: 2
  maxReplicas: 8
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
```

## PDB

Append to `deployments/k8s/base/pdb.yaml`:

```yaml
---
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: agent-engine-pdb
  namespace: unifiedvoice
spec:
  minAvailable: 1
  selector:
    matchLabels:
      app: agent-engine
```

## Ingress

New file: `deployments/k8s/ingress/ingress-agent-engine.yaml`

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: ingress-agent-engine
  namespace: unifiedvoice
  annotations:
    nginx.ingress.kubernetes.io/proxy-body-size: "0"
    nginx.ingress.kubernetes.io/proxy-read-timeout: "14400"
    nginx.ingress.kubernetes.io/proxy-send-timeout: "14400"
    nginx.ingress.kubernetes.io/proxy-connect-timeout: "30"
    nginx.ingress.kubernetes.io/websocket-services: "agent-engine"
    nginx.ingress.kubernetes.io/upstream-hash-by: "$request_uri"
    nginx.ingress.kubernetes.io/limit-connections: "100"
    nginx.ingress.kubernetes.io/enable-cors: "true"
    nginx.ingress.kubernetes.io/cors-allow-origin: "*"
    nginx.ingress.kubernetes.io/cors-allow-methods: "GET, POST, PUT, DELETE, OPTIONS"
    nginx.ingress.kubernetes.io/cors-allow-headers: "Authorization, Content-Type, X-API-Key, X-Request-Id"
    nginx.ingress.kubernetes.io/cors-expose-headers: "X-Request-Id"
    nginx.ingress.kubernetes.io/cors-max-age: "86400"
spec:
  ingressClassName: nginx
  rules:
    - http:
        paths:
          - path: /v1/agents
            pathType: Prefix
            backend:
              service:
                name: agent-engine
                port:
                  number: 8097
          - path: /v1/sessions
            pathType: Prefix
            backend:
              service:
                name: agent-engine
                port:
                  number: 8097
          - path: /v1/credentials
            pathType: Prefix
            backend:
              service:
                name: agent-engine
                port:
                  number: 8097
          - path: /v1/templates
            pathType: Prefix
            backend:
              service:
                name: agent-engine
                port:
                  number: 8097
```

## init-databases.sql Addition

Append to `scripts/init-databases.sql`:

```sql
CREATE DATABASE unifiedvoice_agent_engine;

\c unifiedvoice_agent_engine
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
```

## go.work Update

Add to `go.work`:

```
use ./services/agent-engine
```

## Makefile Updates

Add `agent-engine` to:
- `SERVICES` list
- `ALL_SERVICES` list
- New `run-agent-engine` target:
  ```makefile
  run-agent-engine:
  	go run ./services/agent-engine/cmd/server
  ```
- `test` target: add `./services/agent-engine/...`
- `kind-test`: add port-forward for agent-engine:
  ```makefile
  @kubectl port-forward svc/agent-engine 8097:8097 -n unifiedvoice &>/dev/null &
  ```
- `docker-build-all`: agent-engine is covered by the `ALL_SERVICES` loop

## kind-deploy.sh Updates

Add `agent-engine` to the `SERVICES` array:

```bash
SERVICES=(auth storage-svc ingestion orchestrator preprocessing stt-engine transcript langdetect diarization translation notification streaming-stt billing analytics admin tts agent-engine)
```

Add encryption key generation in `create_secrets`:

```bash
echo "    Creating agent-encryption-key Secret..."
openssl rand 32 > "$ROOT_DIR/.keys/agent-encryption.key" 2>/dev/null || true
kubectl create secret generic agent-encryption-key \
    --namespace "$NAMESPACE" \
    --from-file=agent-encryption.key="$ROOT_DIR/.keys/agent-encryption.key" \
    --dry-run=client -o yaml | kubectl apply -f -
```

## Migration Files

Create directory: `migrations/agent-engine/`

File: `migrations/agent-engine/001_create_agent_engine_tables.up.sql` -- contains the full DDL from the HLD section 2.1.

File: `migrations/agent-engine/001_create_agent_engine_tables.down.sql` -- contains the down migration from HLD section 2.2.

## Frontend API Client

File: `web/src/lib/api/agents.ts`

```typescript
"use client";

import apiClient from "./client";
import type { ApiResponse, Agent, AgentVersion, AgentSession, SessionTurn, AgentCredential, AgentTemplate } from "./types";

export async function createAgent(req: CreateAgentRequest): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>("/agents", req);
  return res.data.data;
}

export async function fetchAgents(filters: AgentFilters = {}): Promise<{ agents: Agent[]; total: number }> {
  const res = await apiClient.get<ApiResponse<Agent[]>>("/agents", { params: filters });
  return { agents: res.data.data, total: res.data.pagination?.total ?? 0 };
}

export async function fetchAgent(id: string): Promise<Agent> {
  const res = await apiClient.get<ApiResponse<Agent>>(`/agents/${id}`);
  return res.data.data;
}

export async function updateAgent(id: string, req: UpdateAgentRequest): Promise<Agent> {
  const res = await apiClient.put<ApiResponse<Agent>>(`/agents/${id}`, req);
  return res.data.data;
}

export async function deleteAgent(id: string): Promise<void> {
  await apiClient.delete(`/agents/${id}`);
}

export async function deployAgent(id: string, version: number): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>(`/agents/${id}/deploy`, { version });
  return res.data.data;
}

export async function pauseAgent(id: string): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>(`/agents/${id}/pause`);
  return res.data.data;
}

export async function saveVersion(id: string, req: SaveVersionRequest): Promise<AgentVersion> {
  const res = await apiClient.post<ApiResponse<AgentVersion>>(`/agents/${id}/versions`, req);
  return res.data.data;
}

export async function fetchVersions(id: string): Promise<AgentVersion[]> {
  const res = await apiClient.get<ApiResponse<AgentVersion[]>>(`/agents/${id}/versions`);
  return res.data.data;
}

export async function rollbackVersion(id: string, version: number): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>(`/agents/${id}/rollback`, { version });
  return res.data.data;
}

export async function cloneAgent(id: string): Promise<Agent> {
  const res = await apiClient.post<ApiResponse<Agent>>(`/agents/${id}/clone`);
  return res.data.data;
}

export async function fetchSessions(agentId: string, filters: SessionFilters = {}): Promise<{ sessions: AgentSession[]; total: number }> {
  const res = await apiClient.get<ApiResponse<AgentSession[]>>(`/agents/${agentId}/sessions`, { params: filters });
  return { sessions: res.data.data, total: res.data.pagination?.total ?? 0 };
}

export async function fetchSession(sessionId: string): Promise<AgentSession> {
  const res = await apiClient.get<ApiResponse<AgentSession>>(`/sessions/${sessionId}`);
  return res.data.data;
}

export async function fetchSessionTurns(sessionId: string): Promise<SessionTurn[]> {
  const res = await apiClient.get<ApiResponse<SessionTurn[]>>(`/sessions/${sessionId}/turns`);
  return res.data.data;
}

export async function fetchTemplates(): Promise<AgentTemplate[]> {
  const res = await apiClient.get<ApiResponse<AgentTemplate[]>>("/templates");
  return res.data.data;
}

// Credentials
export async function createCredential(req: CreateCredentialRequest): Promise<AgentCredential> {
  const res = await apiClient.post<ApiResponse<AgentCredential>>("/credentials", req);
  return res.data.data;
}

export async function fetchCredentials(): Promise<AgentCredential[]> {
  const res = await apiClient.get<ApiResponse<AgentCredential[]>>("/credentials");
  return res.data.data;
}

export async function updateCredential(id: string, req: UpdateCredentialRequest): Promise<AgentCredential> {
  const res = await apiClient.put<ApiResponse<AgentCredential>>(`/credentials/${id}`, req);
  return res.data.data;
}

export async function deleteCredential(id: string): Promise<void> {
  await apiClient.delete(`/credentials/${id}`);
}

export async function testCredential(id: string): Promise<ConnectionTestResult> {
  const res = await apiClient.post<ApiResponse<ConnectionTestResult>>(`/credentials/${id}/test`);
  return res.data.data;
}
```

## Frontend Type Additions

Append to `web/src/lib/api/types.ts`:

```typescript
// Agent domain types
export interface Agent {
  agent_id: string;
  tenant_id: string;
  created_by: string;
  name: string;
  description: string;
  status: AgentStatus;
  deployed_version: number | null;
  endpoint_slug: string | null;
  tags: string[];
  settings: AgentSettings;
  created_at: string;
  updated_at: string;
}

export type AgentStatus = "draft" | "deployed" | "paused" | "archived";

export interface AgentSettings {
  max_session_duration_s: number;
  max_turns_per_session: number;
  max_concurrent_sessions: number;
  greeting_text: string;
  idle_timeout_s: number;
  audio_format: string;
  sample_rate: number;
}

export interface AgentVersion {
  version_id: string;
  agent_id: string;
  version: number;
  graph_data: GraphData;
  node_count: number;
  edge_count: number;
  is_valid: boolean;
  validation_errors: ValidationError[];
  change_summary: string;
  created_by: string;
  created_at: string;
}

export interface GraphData {
  nodes: GraphNode[];
  edges: GraphEdge[];
  viewport: { x: number; y: number; zoom: number };
}

export interface GraphNode {
  id: string;
  type: string;
  position: { x: number; y: number };
  data: { label: string; config: Record<string, unknown> };
}

export interface GraphEdge {
  id: string;
  source: string;
  target: string;
  sourceHandle?: string;
  targetHandle?: string;
  type: string;
}

export interface ValidationError {
  node_id: string;
  message: string;
}

export interface AgentSession {
  session_id: string;
  agent_id: string;
  agent_version: number;
  tenant_id: string;
  user_id: string | null;
  caller_identity: string | null;
  status: SessionStatus;
  end_reason: string | null;
  turn_count: number;
  total_duration_ms: number;
  stt_duration_ms: number;
  llm_tokens_used: number;
  tts_characters: number;
  tool_calls_count: number;
  avg_turn_latency_ms: number | null;
  client_info: Record<string, unknown>;
  error_message: string | null;
  pod_id: string | null;
  started_at: string;
  ended_at: string | null;
  updated_at: string;
}

export type SessionStatus = "connecting" | "active" | "ended" | "error" | "recovered";

export interface SessionTurn {
  turn_id: string;
  session_id: string;
  turn_number: number;
  user_text: string | null;
  agent_text: string | null;
  was_interrupted: boolean;
  interrupted_at_char: number | null;
  tool_calls: TurnToolCall[];
  stt_latency_ms: number | null;
  llm_latency_ms: number | null;
  tts_latency_ms: number | null;
  total_latency_ms: number | null;
  llm_tokens_in: number | null;
  llm_tokens_out: number | null;
  tts_characters: number | null;
  started_at: string;
  completed_at: string | null;
}

export interface TurnToolCall {
  tool_name: string;
  arguments: string;
  result: string;
  duration_ms: number;
  status: string;
}

export interface AgentCredential {
  credential_id: string;
  tenant_id: string;
  name: string;
  credential_type: string;
  provider: string;
  connection_config: Record<string, unknown>;
  status: string;
  last_verified_at: string | null;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface AgentTemplate {
  template_id: string;
  name: string;
  description: string;
  category: string;
  graph_data: GraphData;
  thumbnail_url: string | null;
  is_active: boolean;
  sort_order: number;
  created_at: string;
}

export interface AgentFilters {
  page?: number;
  page_size?: number;
  status?: AgentStatus;
  search?: string;
  sort_by?: string;
  sort_order?: "asc" | "desc";
}

export interface SessionFilters {
  page?: number;
  page_size?: number;
  status?: SessionStatus;
  sort_by?: string;
  sort_order?: "asc" | "desc";
}

export interface CreateAgentRequest {
  name: string;
  description?: string;
  tags?: string[];
  template_id?: string;
}

export interface UpdateAgentRequest {
  name?: string;
  description?: string;
  tags?: string[];
  settings?: Partial<AgentSettings>;
  endpoint_slug?: string;
}

export interface SaveVersionRequest {
  graph_data: GraphData;
  change_summary?: string;
}

export interface CreateCredentialRequest {
  name: string;
  credential_type: string;
  provider: string;
  secret_data: { api_key: string; base_url: string; extra?: Record<string, string> };
  connection_config?: Record<string, unknown>;
}

export interface UpdateCredentialRequest {
  name?: string;
  secret_data?: { api_key: string; base_url: string; extra?: Record<string, string> };
  connection_config?: Record<string, unknown>;
  status?: string;
}

export interface ConnectionTestResult {
  success: boolean;
  latency_ms: number;
  message: string;
  tool_count?: number;
}
```

---

# 11. Testing Strategy

## Unit Tests -- Backend

### Repository Layer
- Test each repo method with a test PostgreSQL instance (pgx testcontainer or embedded).
- Verify JSONB marshal/unmarshal round-trips for `settings`, `graph_data`, `tool_calls`, `connection_config`.
- Test pagination math: total count, offset/limit, sort ordering.
- Test `BulkInsertTurns` with 0, 1, and 100 turns.
- Test credential BYTEA storage: verify `encrypted_data` is not plaintext.

### Service Layer
- Mock repository interfaces with generated mocks.
- `AgentService`: Test Create/Update/Delete with validation; test Deploy rejects invalid graphs; test version increment monotonicity; test Clone creates new ID with copied graph.
- `CredentialService`: Test AES-256-GCM encrypt/decrypt round-trip; test `TestConnection` with mock HTTP server.
- `SessionManager`: Test concurrent session counting with goroutines; test `CleanupStale` finds sessions older than idle timeout; test Redis session state round-trip (mock Redis or use miniredis).
- `GraphExecutionEngine`: Test `Validate` catches missing VoiceTrigger, STT, LLM, TTS; test ExecuteTurn with mock providers (text-only response, single tool call, parallel tool calls, tool call loop limit).

### Provider Layer
- Test OpenAI LLM SSE parsing: build fake SSE stream with text deltas, tool call deltas, and [DONE].
- Test OpenAI TTS streaming: build fake HTTP response body, verify PCM chunks are forwarded.
- Test provider factory creates correct provider type.

### Integration Layer
- MCP Client: test JSON-RPC 2.0 serialization/deserialization; test `Initialize` -> `ListTools` -> `CallTool` sequence against a mock transport.
- StdioTransport: test with a simple echo command (`cat`).
- RAGFlow Client: test against httptest.Server returning mock retrieval results.
- Circuit breaker: test state transitions (closed -> open after 3 failures, open -> half-open after 60s, half-open -> closed on success).

### Handler Layer
- HTTP handler: test route registration, auth middleware extraction, request binding validation errors, pagination response format.
- WS handler: use `gorilla/websocket` test helpers to verify upgrade, session_started message, binary audio routing, text control messages, session cleanup on disconnect.

## Integration Tests -- WebSocket

File: `services/agent-engine/internal/handler/ws_handler_test.go`

- Spin up test server with mock providers.
- Connect via WebSocket with valid JWT.
- Send audio binary frames, verify partial/final STT messages.
- Verify LLM turn execution produces tts_start, binary TTS audio, tts_end.
- Test barge-in: send audio during TTS playback, verify tts_stop message.
- Test end_session control message, verify session_end response.
- Test auth failure: connect without JWT, verify 401.
- Test connection to non-deployed agent, verify error.

## E2E Test Additions

File: `tests/e2e/agent_test.go`

- `TestAgentHealth`: GET /healthz on agent-engine.
- `TestAgentCRUD`: Create agent, get, update, delete. Verify list pagination.
- `TestAgentVersioning`: Save multiple versions, list versions, rollback.
- `TestCredentialCRUD`: Create credential, list, test connection (mock), delete.
- `TestAgentDeploy`: Create agent, save version with valid graph, deploy, verify status=deployed.
- `TestTemplateList`: Verify templates endpoint returns seeded templates.

Add to `e2e-test-kind` target:
```makefile
AGENT_ENGINE_URL=http://localhost \
# ...
-run 'Test(Health|Auth|Full|...|Agent)' ./tests/e2e/...
```

Add to `kind-test` port-forward:
```makefile
@kubectl port-forward svc/agent-engine 8097:8097 -n unifiedvoice &>/dev/null &
```

## Frontend Tests

- Component tests for each custom node: verify renders with correct handles, responds to selection.
- Canvas store tests: verify addNode, removeNode, undo/redo, isDirty tracking, validation.
- Hook tests with MSW (Mock Service Worker): verify useAgents, useCreateAgent, useDeployAgent.
- WebSocket hook test: mock WebSocket, verify message handling (session_started, partial, stt_final, tts_start/end, error).

---

### Critical Files for Implementation
- `services/streaming-stt/internal/handler/ws_handler.go`
- `services/orchestrator/internal/repository/postgres_pipeline.go`
- `services/orchestrator/cmd/server/main.go`
- `web/src/hooks/use-streaming-stt.ts`
- `web/src/lib/api/types.ts`