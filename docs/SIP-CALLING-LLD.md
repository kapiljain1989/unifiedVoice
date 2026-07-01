# SIP Calling Nodes -- Low-Level Design (LLD) Document

## UnifiedVoice -- Real-Time Voice Agent with SIP Integration

**Status:** Planned
**Date:** 2026-07-01
**Version:** 1.0
**Depends On:** [SIP Calling HLD](./SIP-CALLING-HLD.md), [SIP Calling Requirements](./SIP-CALLING-REQUIREMENTS.md)

---

## Table of Contents

1. Backend Domain Models
2. Backend Service Layer
3. Backend Repository Layer
4. Backend HTTP Handlers
5. Backend SIP Handler
6. Backend SIPREC Handler
7. Graph Engine Changes
8. Provider Layer (Telephony)
9. Frontend Components
10. Provider Factory
11. Main.go Wiring
12. Testing Strategy

---

# 1. Backend Domain Models

All structs follow the established `json/db` tag pattern from `services/orchestrator/internal/domain/models.go`. ULIDs as `VARCHAR(26)` strings, pointer types for nullable fields, string-typed enums with const blocks.

File: `services/agent-engine/internal/domain/models.go` (additions)

```go
package domain

import "time"

// ─── Credential Type for Telephony ────────────────────────

type CredentialType string

const (
    CredTypeMCPServer   CredentialType = "mcp_server"
    CredTypeRAGFlow     CredentialType = "ragflow"
    CredTypeLLMProvider CredentialType = "llm_provider"
    CredTypeSTTProvider CredentialType = "stt_provider"
    CredTypeTTSProvider CredentialType = "tts_provider"
    CredTypeTelephony   CredentialType = "telephony"  // NEW
)

// ─── SIP Route (inbound DID routing) ──────────────────────

type SIPRoute struct {
    RouteID         string        `json:"route_id" db:"route_id"`
    TenantID        string        `json:"tenant_id" db:"tenant_id"`
    CredentialID    string        `json:"credential_id" db:"credential_id"`
    AgentID         string        `json:"agent_id" db:"agent_id"`
    PhoneNumber     string        `json:"phone_number" db:"phone_number"`     // E.164 format
    Description     string        `json:"description" db:"description"`
    Active          bool          `json:"active" db:"active"`
    MaxConcurrent   int           `json:"max_concurrent" db:"max_concurrent"` // calls per route
    GreetingURL     *string       `json:"greeting_url,omitempty" db:"greeting_url"`
    CallbackWebhook *string       `json:"callback_webhook,omitempty" db:"callback_webhook"`
    CreatedBy       string        `json:"created_by" db:"created_by"`
    CreatedAt       time.Time     `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time     `json:"updated_at" db:"updated_at"`
}

// ─── Call Recording ───────────────────────────────────────

type CallRecording struct {
    RecordingID     string        `json:"recording_id" db:"recording_id"`
    SessionID       string        `json:"session_id" db:"session_id"`
    TenantID        string        `json:"tenant_id" db:"tenant_id"`
    RouteID         string        `json:"route_id" db:"route_id"`
    CallID          string        `json:"call_id" db:"call_id"`
    CallerURI       string        `json:"caller_uri" db:"caller_uri"`
    CalleeURI       string        `json:"callee_uri" db:"callee_uri"`
    Direction       CallDirection `json:"direction" db:"direction"`
    AudioURL        string        `json:"audio_url" db:"audio_url"`
    DurationMs      int64         `json:"duration_ms" db:"duration_ms"`
    SIPRecSessions  []string      `json:"siprec_sessions" db:"siprec_sessions"` // JSONB array of SIPREC session IDs
    CreatedAt       time.Time     `json:"created_at" db:"created_at"`
}

// ─── Telephony Models ─────────────────────────────────────

type CallState string

const (
    CallStateRinging      CallState = "ringing"
    CallStateConnected    CallState = "connected"
    CallStateOnHold       CallState = "on_hold"
    CallStateTransferring CallState = "transferring"
    CallStateConferencing CallState = "conferencing"
    CallStateEnded        CallState = "ended"
)

type CallDirection string

const (
    CallDirectionInbound  CallDirection = "inbound"
    CallDirectionOutbound CallDirection = "outbound"
)

type CallMetadata struct {
    CallID        string        `json:"call_id"`
    CallerURI     string        `json:"caller_uri"`      // SIP URI of caller
    CalleeURI     string        `json:"callee_uri"`      // SIP URI of callee (route's phone)
    Direction     CallDirection `json:"direction"`
    StartedAt     time.Time     `json:"started_at"`
    ConnectedAt   *time.Time    `json:"connected_at,omitempty"`
    EndedAt       *time.Time    `json:"ended_at,omitempty"`
    EndReason     *string       `json:"end_reason,omitempty"`       // "user_hangup" | "agent_hangup" | "timeout" | "error"
    Provider      string        `json:"provider"`                    // "twilio" | "asterisk" | "opensips"
    ProviderCallID string       `json:"provider_call_id,omitempty"` // provider-specific ID
}
```

File: `services/agent-engine/internal/domain/graph.go` (additions)

```go
package domain

// ─── New SIP/Telephony Node Types ────────────────────────

type NodeType string

const (
    // ... existing node types ...
    NodeSIPGateway      NodeType = "sipGateway"       // NEW: entry point for inbound calls
    NodeDTMF            NodeType = "dtmf"             // NEW: collect DTMF tones
    NodeCallTransfer    NodeType = "callTransfer"     // NEW: blind/attended transfer
    NodeCallControl     NodeType = "callControl"      // NEW: hold/unhold/mute
    NodeOutboundDial    NodeType = "outboundDial"     // NEW: make outbound calls
    NodeConference      NodeType = "conference"       // NEW: multi-party conference
)

// ─── SIP Gateway Config ───────────────────────────────────

type SIPGatewayConfig struct {
    ProviderType    string  `json:"provider_type"`    // "twilio" | "asterisk" | "opensips"
    CredentialID    string  `json:"credential_id"`
    GreetingText    string  `json:"greeting_text"`    // optional initial greeting
    TimeoutS        int     `json:"timeout_s"`        // ringing timeout
}

// ─── DTMF Config (collect tones) ──────────────────────────

type DTMFConfig struct {
    MaxDigits       int     `json:"max_digits"`       // 1-20
    TimeoutS        int     `json:"timeout_s"`        // inter-digit timeout
    TerminatorChar  *string `json:"terminator_char,omitempty"` // "#" or "*"
    FeedbackTone    bool    `json:"feedback_tone"`    // play tone on each digit
}

// ─── Call Transfer Config ─────────────────────────────────

type CallTransferConfig struct {
    TransferType    string  `json:"transfer_type"`    // "blind" | "attended"
    Destination     string  `json:"destination"`      // SIP URI or phone number
    TimeoutS        int     `json:"timeout_s"`        // ring timeout for attended transfer
}

// ─── Call Control Config ──────────────────────────────────

type CallControlConfig struct {
    Action          string  `json:"action"`           // "hold" | "unhold" | "mute" | "unmute"
    DurationS       *int    `json:"duration_s,omitempty"` // for automatic hold duration
}

// ─── Outbound Dial Config ─────────────────────────────────

type OutboundDialConfig struct {
    Destination     string  `json:"destination"`      // SIP URI or E.164 phone
    CallerID        string  `json:"caller_id"`        // from address
    TimeoutS        int     `json:"timeout_s"`        // ringing timeout
}

// ─── Conference Config ────────────────────────────────────

type ConferenceConfig struct {
    ConferenceID    string  `json:"conference_id"`    // user-provided or auto-generated
    MaxParticipants int     `json:"max_participants"` // 2-100
    RecordAudio     bool    `json:"record_audio"`
    SIPRecEnabled   bool    `json:"siprec_enabled"`   // enable SIPREC recording
}

// ─── SIP Recording Config ─────────────────────────────────

type SIPRecConfig struct {
    SIPRecServerURL string  `json:"siprec_server_url"`    // SIP URI of SIPREC server
    RecordingName   string  `json:"recording_name"`
    Metadata        map[string]string `json:"metadata,omitempty"`
}
```

File: `services/agent-engine/internal/domain/telephony.go` (new)

```go
package domain

import "time"

// ─── Telephony-Specific Session State ─────────────────────

type TelephonySessionState struct {
    SessionID       string          `json:"session_id"`
    CallID          string          `json:"call_id"`
    RouteID         string          `json:"route_id"`
    CallMetadata    CallMetadata    `json:"call_metadata"`
    CurrentCallState CallState      `json:"current_call_state"`
    HoldState       *HoldState      `json:"hold_state,omitempty"`
    DTMFBuffer      string          `json:"dtmf_buffer"`       // accumulated DTMF tones
    Conference      *ConferenceState `json:"conference,omitempty"`
    RecordingActive bool            `json:"recording_active"`
    SIPRecSessions  []SIPRecSession `json:"siprec_sessions"`
}

type HoldState struct {
    IsOnHold        bool              `json:"is_on_hold"`
    HeldAt          time.Time         `json:"held_at"`
    HoldReason      string            `json:"hold_reason"`
}

type ConferenceState struct {
    ConferenceID    string            `json:"conference_id"`
    Participants    []string          `json:"participants"` // call IDs
    IsRecording     bool              `json:"is_recording"`
}

type SIPRecSession struct {
    SessionID       string            `json:"session_id"`
    SIPRecServerURL string            `json:"siprec_server_url"`
    RecordingID     string            `json:"recording_id"`
    StartedAt       time.Time         `json:"started_at"`
    EndedAt         *time.Time        `json:"ended_at,omitempty"`
}
```

---

# 2. Backend Service Layer

File: `services/agent-engine/internal/service/sip_service.go`

```go
package service

import (
    "context"

    "github.com/unifiedvoice/services/agent-engine/internal/domain"
    "github.com/unifiedvoice/services/agent-engine/internal/repository"
)

// ─── SIP Route Service ────────────────────────────────────

type SIPService interface {
    CreateRoute(ctx context.Context, tenantID, userID string, req CreateSIPRouteRequest) (*domain.SIPRoute, error)
    GetRoute(ctx context.Context, tenantID, routeID string) (*domain.SIPRoute, error)
    GetRouteByPhoneNumber(ctx context.Context, tenantID, phoneNumber string) (*domain.SIPRoute, error)
    ListRoutes(ctx context.Context, tenantID string, filter SIPRouteFilter) ([]domain.SIPRoute, int, error)
    UpdateRoute(ctx context.Context, tenantID, routeID string, req UpdateSIPRouteRequest) (*domain.SIPRoute, error)
    DeleteRoute(ctx context.Context, tenantID, routeID string) error
    ProvisionNumber(ctx context.Context, tenantID, credentialID string) (string, error) // returns E.164
    ListAvailableNumbers(ctx context.Context, tenantID, areaCode string) ([]string, error) // filtered by area code
}

type CreateSIPRouteRequest struct {
    AgentID         string  `json:"agent_id" binding:"required"`
    CredentialID    string  `json:"credential_id" binding:"required"`
    PhoneNumber     string  `json:"phone_number" binding:"required"`
    Description     string  `json:"description"`
    MaxConcurrent   int     `json:"max_concurrent" binding:"min=1,max=100"`
    GreetingURL     *string `json:"greeting_url,omitempty"`
    CallbackWebhook *string `json:"callback_webhook,omitempty"`
}

type UpdateSIPRouteRequest struct {
    Description     *string `json:"description,omitempty"`
    Active          *bool   `json:"active,omitempty"`
    MaxConcurrent   *int    `json:"max_concurrent,omitempty"`
    GreetingURL     *string `json:"greeting_url,omitempty"`
    CallbackWebhook *string `json:"callback_webhook,omitempty"`
}

type SIPRouteFilter struct {
    AgentID   *string
    Active    *bool
    Page      int
    PageSize  int
    SortBy    string
    SortOrder string
}

func NewSIPService(
    routeRepo repository.SIPRouteRepo,
    recordingRepo repository.RecordingRepo,
    credSvc CredentialService,
) SIPService {
    return &sipService{
        routeRepo:     routeRepo,
        recordingRepo: recordingRepo,
        credSvc:       credSvc,
        logger:        observability.Logger().Named("sip-service"),
    }
}

// CreateRoute algorithm pseudocode

func (s *sipService) CreateRoute(ctx context.Context, tenantID, userID string, req CreateSIPRouteRequest) (*domain.SIPRoute, error) {
    // 1. Validate credential exists and is telephony type
    cred, _, err := s.credSvc.GetDecrypted(ctx, tenantID, req.CredentialID)
    if err != nil || cred.CredentialType != domain.CredTypeTelephony {
        return nil, apperrors.Wrap(err, "invalid credential")
    }

    // 2. Validate agent exists and is deployed
    agent, err := s.agentSvc.Get(ctx, tenantID, req.AgentID)
    if err != nil || agent.Status != domain.AgentDeployed {
        return nil, apperrors.BadRequest("agent must be deployed")
    }

    // 3. Check phone number is not already in use
    existing, _ := s.routeRepo.GetByPhoneNumber(ctx, tenantID, req.PhoneNumber)
    if existing != nil {
        return nil, apperrors.BadRequest("phone number already in use")
    }

    // 4. Create route with new ULID
    route := &domain.SIPRoute{
        RouteID:       ulid.New().String(),
        TenantID:      tenantID,
        CredentialID:  req.CredentialID,
        AgentID:       req.AgentID,
        PhoneNumber:   req.PhoneNumber,
        Description:   req.Description,
        Active:        true,
        MaxConcurrent: req.MaxConcurrent,
        GreetingURL:   req.GreetingURL,
        CallbackWebhook: req.CallbackWebhook,
        CreatedBy:     userID,
        CreatedAt:     time.Now(),
        UpdatedAt:     time.Now(),
    }

    // 5. Insert into database
    if err := s.routeRepo.Create(ctx, route); err != nil {
        return nil, apperrors.Wrap(err, "creating route")
    }

    // 6. Optionally register with provider (Twilio, Asterisk, etc.)
    // This may involve calling provider APIs to configure webhooks, etc.

    return route, nil
}
```

File: `services/agent-engine/internal/service/session.go` (additions for telephony)

```go
package service

import (
    "context"
    "io"

    "github.com/unifiedvoice/services/agent-engine/internal/domain"
)

// ─── Audio Transport Abstraction ──────────────────────────

// AudioTransport is a bidirectional audio channel used by both WebSocket
// and SIP handlers. This abstraction allows the same ExecutionSession
// and runAgentSession loop to work with both connection types.

type AudioTransport interface {
    ReadAudio(ctx context.Context) ([]byte, error)   // read PCM audio chunk
    WriteAudio(ctx context.Context, chunk []byte) error // write TTS audio chunk
    SendJSON(ctx context.Context, msg interface{}) error
    Close() error
}

// wsAudioTransport wraps WebSocket bidirectional communication.
type wsAudioTransport struct {
    conn *websocket.Conn
}

func (t *wsAudioTransport) ReadAudio(ctx context.Context) ([]byte, error) {
    _, data, err := t.conn.ReadMessage()
    return data, err
}

func (t *wsAudioTransport) WriteAudio(ctx context.Context, chunk []byte) error {
    return t.conn.WriteMessage(websocket.BinaryMessage, chunk)
}

func (t *wsAudioTransport) SendJSON(ctx context.Context, msg interface{}) error {
    return t.conn.WriteJSON(msg)
}

func (t *wsAudioTransport) Close() error {
    return t.conn.Close()
}

// sipAudioTransport wraps SIP provider audio connection (RTP, WebSocket, etc.).
type sipAudioTransport struct {
    provider provider.TelephonyProvider
    callID   string
    audioSrc provider.AudioSource
    audioSink provider.AudioSink
}

func (t *sipAudioTransport) ReadAudio(ctx context.Context) ([]byte, error) {
    return t.audioSrc.Read(ctx)
}

func (t *sipAudioTransport) WriteAudio(ctx context.Context, chunk []byte) error {
    return t.audioSink.Write(ctx, chunk)
}

func (t *sipAudioTransport) SendJSON(ctx context.Context, msg interface{}) error {
    // SIP doesn't support JSON messages; encode as DTMF or log
    return nil
}

func (t *sipAudioTransport) Close() error {
    return t.audioSrc.Close()
}
```

---

# 3. Backend Repository Layer

File: `services/agent-engine/internal/repository/sip_route_repo.go`

```go
package repository

import (
    "context"
    "fmt"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type SIPRouteRepo interface {
    Create(ctx context.Context, route *domain.SIPRoute) error
    GetByID(ctx context.Context, tenantID, routeID string) (*domain.SIPRoute, error)
    GetByPhoneNumber(ctx context.Context, tenantID, phoneNumber string) (*domain.SIPRoute, error)
    ListByTenant(ctx context.Context, tenantID string, filter SIPRouteFilter) ([]domain.SIPRoute, int, error)
    Update(ctx context.Context, route *domain.SIPRoute) error
    Delete(ctx context.Context, tenantID, routeID string) error
}

type SIPRouteFilter struct {
    AgentID   *string
    Active    *bool
    Page      int
    PageSize  int
    SortBy    string
    SortOrder string
}

type PostgresSIPRouteRepo struct {
    pool *pgxpool.Pool
}

func NewPostgresSIPRouteRepo(pool *pgxpool.Pool) SIPRouteRepo {
    return &PostgresSIPRouteRepo{pool: pool}
}

// SQL Queries

const createSIPRouteSQL = `
    INSERT INTO sip_routes (route_id, tenant_id, credential_id, agent_id, phone_number,
                            description, active, max_concurrent, greeting_url, callback_webhook,
                            created_by, created_at, updated_at)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

const getSIPRouteSQL = `
    SELECT route_id, tenant_id, credential_id, agent_id, phone_number,
           description, active, max_concurrent, greeting_url, callback_webhook,
           created_by, created_at, updated_at
    FROM sip_routes
    WHERE route_id = $1 AND tenant_id = $2`

const getSIPRouteByPhoneSQL = `
    SELECT route_id, tenant_id, credential_id, agent_id, phone_number,
           description, active, max_concurrent, greeting_url, callback_webhook,
           created_by, created_at, updated_at
    FROM sip_routes
    WHERE tenant_id = $1 AND phone_number = $2`

const updateSIPRouteSQL = `
    UPDATE sip_routes
    SET description = $1, active = $2, max_concurrent = $3,
        greeting_url = $4, callback_webhook = $5, updated_at = $6
    WHERE route_id = $7 AND tenant_id = $8`

const deleteSIPRouteSQL = `DELETE FROM sip_routes WHERE route_id = $1 AND tenant_id = $2`

func (r *PostgresSIPRouteRepo) Create(ctx context.Context, route *domain.SIPRoute) error {
    _, err := r.pool.Exec(ctx, createSIPRouteSQL,
        route.RouteID, route.TenantID, route.CredentialID, route.AgentID,
        route.PhoneNumber, route.Description, route.Active, route.MaxConcurrent,
        route.GreetingURL, route.CallbackWebhook, route.CreatedBy, route.CreatedAt, route.UpdatedAt,
    )
    return err
}

func (r *PostgresSIPRouteRepo) GetByID(ctx context.Context, tenantID, routeID string) (*domain.SIPRoute, error) {
    var route domain.SIPRoute
    err := r.pool.QueryRow(ctx, getSIPRouteSQL, routeID, tenantID).Scan(
        &route.RouteID, &route.TenantID, &route.CredentialID, &route.AgentID,
        &route.PhoneNumber, &route.Description, &route.Active, &route.MaxConcurrent,
        &route.GreetingURL, &route.CallbackWebhook, &route.CreatedBy, &route.CreatedAt, &route.UpdatedAt,
    )
    if err != nil {
        return nil, fmt.Errorf("querying route: %w", err)
    }
    return &route, nil
}

func (r *PostgresSIPRouteRepo) GetByPhoneNumber(ctx context.Context, tenantID, phoneNumber string) (*domain.SIPRoute, error) {
    var route domain.SIPRoute
    err := r.pool.QueryRow(ctx, getSIPRouteByPhoneSQL, tenantID, phoneNumber).Scan(
        &route.RouteID, &route.TenantID, &route.CredentialID, &route.AgentID,
        &route.PhoneNumber, &route.Description, &route.Active, &route.MaxConcurrent,
        &route.GreetingURL, &route.CallbackWebhook, &route.CreatedBy, &route.CreatedAt, &route.UpdatedAt,
    )
    if err != nil {
        return nil, fmt.Errorf("querying route by phone: %w", err)
    }
    return &route, nil
}
```

File: `services/agent-engine/internal/repository/recording_repo.go`

```go
package repository

import (
    "context"
    "encoding/json"
    "fmt"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type RecordingRepo interface {
    CreateRecording(ctx context.Context, recording *domain.CallRecording) error
    GetRecording(ctx context.Context, recordingID string) (*domain.CallRecording, error)
    ListBySession(ctx context.Context, sessionID string) ([]domain.CallRecording, error)
    ListByRoute(ctx context.Context, routeID string) ([]domain.CallRecording, error)
    UpdateRecordingURL(ctx context.Context, recordingID, audioURL string) error
    AddSIPRecSession(ctx context.Context, recordingID, siprecSessionID string) error
}

type PostgresRecordingRepo struct {
    pool *pgxpool.Pool
}

const createRecordingSQL = `
    INSERT INTO call_recordings (recording_id, session_id, tenant_id, route_id, call_id,
                                 caller_uri, callee_uri, direction, audio_url, duration_ms,
                                 siprec_sessions, created_at)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

const updateRecordingURLSQL = `
    UPDATE call_recordings
    SET audio_url = $1
    WHERE recording_id = $2`

const addSIPRecSessionSQL = `
    UPDATE call_recordings
    SET siprec_sessions = array_append(siprec_sessions, $1)
    WHERE recording_id = $2`

func (r *PostgresRecordingRepo) CreateRecording(ctx context.Context, rec *domain.CallRecording) error {
    siprecJSON, _ := json.Marshal(rec.SIPRecSessions)
    _, err := r.pool.Exec(ctx, createRecordingSQL,
        rec.RecordingID, rec.SessionID, rec.TenantID, rec.RouteID, rec.CallID,
        rec.CallerURI, rec.CalleeURI, rec.Direction, rec.AudioURL, rec.DurationMs,
        siprecJSON, rec.CreatedAt,
    )
    return err
}

func (r *PostgresRecordingRepo) AddSIPRecSession(ctx context.Context, recordingID, siprecSessionID string) error {
    _, err := r.pool.Exec(ctx, addSIPRecSessionSQL, siprecSessionID, recordingID)
    return err
}
```

---

# 4. Backend HTTP Handlers

File: `services/agent-engine/internal/handler/sip_route_handler.go`

```go
package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/unifiedvoice/pkg/auth"
    "github.com/unifiedvoice/pkg/httputil"
    "github.com/unifiedvoice/services/agent-engine/internal/service"
)

type SIPRouteHandler struct {
    sipSvc service.SIPService
}

func NewSIPRouteHandler(sipSvc service.SIPService) *SIPRouteHandler {
    return &SIPRouteHandler{sipSvc: sipSvc}
}

func (h *SIPRouteHandler) RegisterRoutes(r *gin.Engine, middlewares ...gin.HandlerFunc) {
    v1 := r.Group("/v1")
    v1.Use(middlewares...)
    {
        v1.POST("/sip/routes", h.CreateRoute)
        v1.GET("/sip/routes", h.ListRoutes)
        v1.GET("/sip/routes/:route_id", h.GetRoute)
        v1.PUT("/sip/routes/:route_id", h.UpdateRoute)
        v1.DELETE("/sip/routes/:route_id", h.DeleteRoute)
        v1.POST("/sip/numbers/provision", h.ProvisionNumber)
        v1.GET("/sip/numbers/available", h.ListAvailableNumbers)
    }
}

func (h *SIPRouteHandler) CreateRoute(c *gin.Context) {
    uc, ok := auth.FromGinContext(c)
    if !ok {
        httputil.Error(c, apperrors.Unauthorized("authentication required"))
        return
    }

    req, err := httputil.BindAndValidate[service.CreateSIPRouteRequest](c)
    if err != nil {
        httputil.Error(c, err)
        return
    }

    route, err := h.sipSvc.CreateRoute(c.Request.Context(), uc.TenantID, uc.UserID, req)
    if err != nil {
        httputil.Error(c, apperrors.Wrap(err, "creating route"))
        return
    }

    httputil.Created(c, route)
}

func (h *SIPRouteHandler) ListRoutes(c *gin.Context) {
    uc, ok := auth.FromGinContext(c)
    if !ok {
        httputil.Error(c, apperrors.Unauthorized("authentication required"))
        return
    }

    var filter service.SIPRouteFilter
    c.ShouldBindQuery(&filter)
    if filter.Page <= 0 {
        filter.Page = 1
    }
    if filter.PageSize <= 0 {
        filter.PageSize = 20
    }

    routes, total, err := h.sipSvc.ListRoutes(c.Request.Context(), uc.TenantID, filter)
    if err != nil {
        httputil.Error(c, apperrors.Wrap(err, "listing routes"))
        return
    }

    httputil.SuccessWithPagination(c, routes, httputil.Pagination{
        Page:      filter.Page,
        PageSize:  filter.PageSize,
        Total:     total,
    })
}

func (h *SIPRouteHandler) GetRoute(c *gin.Context) {
    uc, ok := auth.FromGinContext(c)
    if !ok {
        httputil.Error(c, apperrors.Unauthorized("authentication required"))
        return
    }

    routeID := c.Param("route_id")
    route, err := h.sipSvc.GetRoute(c.Request.Context(), uc.TenantID, routeID)
    if err != nil {
        httputil.Error(c, apperrors.Wrap(err, "getting route"))
        return
    }

    httputil.OK(c, route)
}

func (h *SIPRouteHandler) UpdateRoute(c *gin.Context) {
    uc, ok := auth.FromGinContext(c)
    if !ok {
        httputil.Error(c, apperrors.Unauthorized("authentication required"))
        return
    }

    req, err := httputil.BindAndValidate[service.UpdateSIPRouteRequest](c)
    if err != nil {
        httputil.Error(c, err)
        return
    }

    routeID := c.Param("route_id")
    route, err := h.sipSvc.UpdateRoute(c.Request.Context(), uc.TenantID, routeID, req)
    if err != nil {
        httputil.Error(c, apperrors.Wrap(err, "updating route"))
        return
    }

    httputil.OK(c, route)
}

func (h *SIPRouteHandler) DeleteRoute(c *gin.Context) {
    uc, ok := auth.FromGinContext(c)
    if !ok {
        httputil.Error(c, apperrors.Unauthorized("authentication required"))
        return
    }

    routeID := c.Param("route_id")
    if err := h.sipSvc.DeleteRoute(c.Request.Context(), uc.TenantID, routeID); err != nil {
        httputil.Error(c, apperrors.Wrap(err, "deleting route"))
        return
    }

    c.Status(http.StatusNoContent)
}

func (h *SIPRouteHandler) ProvisionNumber(c *gin.Context) {
    uc, ok := auth.FromGinContext(c)
    if !ok {
        httputil.Error(c, apperrors.Unauthorized("authentication required"))
        return
    }

    type ProvisionRequest struct {
        CredentialID string `json:"credential_id" binding:"required"`
    }
    var req ProvisionRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        httputil.Error(c, apperrors.BadRequest("invalid request"))
        return
    }

    phoneNumber, err := h.sipSvc.ProvisionNumber(c.Request.Context(), uc.TenantID, req.CredentialID)
    if err != nil {
        httputil.Error(c, apperrors.Wrap(err, "provisioning number"))
        return
    }

    httputil.OK(c, gin.H{"phone_number": phoneNumber})
}

func (h *SIPRouteHandler) ListAvailableNumbers(c *gin.Context) {
    uc, ok := auth.FromGinContext(c)
    if !ok {
        httputil.Error(c, apperrors.Unauthorized("authentication required"))
        return
    }

    areaCode := c.Query("area_code")
    if areaCode == "" {
        areaCode = "415" // default
    }

    numbers, err := h.sipSvc.ListAvailableNumbers(c.Request.Context(), uc.TenantID, areaCode)
    if err != nil {
        httputil.Error(c, apperrors.Wrap(err, "listing numbers"))
        return
    }

    httputil.OK(c, gin.H{"numbers": numbers})
}
```

---

# 5. Backend SIP Handler

File: `services/agent-engine/internal/handler/sip_handler.go`

```go
package handler

import (
    "context"
    "net/http"
    "sync"

    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
    "go.uber.org/zap"

    "github.com/unifiedvoice/pkg/observability"
    "github.com/unifiedvoice/services/agent-engine/internal/domain"
    "github.com/unifiedvoice/services/agent-engine/internal/provider"
    "github.com/unifiedvoice/services/agent-engine/internal/service"
)

// ─── Webhook Handler for Twilio Voice Callbacks ──────────

type SIPHandler struct {
    engine           service.GraphExecutionEngine
    sipSvc           service.SIPService
    routeRepo        repository.SIPRouteRepo
    recordingRepo    repository.RecordingRepo
    providerFactory  provider.ProviderFactory
    sessionMgr       service.SessionManager
    logger           *zap.Logger
}

func NewSIPHandler(
    engine service.GraphExecutionEngine,
    sipSvc service.SIPService,
    routeRepo repository.SIPRouteRepo,
    recordingRepo repository.RecordingRepo,
    providerFactory provider.ProviderFactory,
    sessionMgr service.SessionManager,
) *SIPHandler {
    return &SIPHandler{
        engine:          engine,
        sipSvc:          sipSvc,
        routeRepo:       routeRepo,
        recordingRepo:   recordingRepo,
        providerFactory: providerFactory,
        sessionMgr:      sessionMgr,
        logger:          observability.Logger().Named("sip-handler"),
    }
}

func (h *SIPHandler) RegisterRoutes(r *gin.Engine) {
    // Webhook endpoints for SIP providers
    r.POST("/webhooks/twilio/voice", h.handleTwilioVoice)
    r.POST("/webhooks/twilio/media-stream", h.handleTwilioMediaStream)
    r.POST("/webhooks/asterisk/ari", h.handleAsteriskARI)
}

// ─── Twilio Voice Webhook: generate TwiML for inbound call ──

func (h *SIPHandler) handleTwilioVoice(c *gin.Context) {
    // Parse Twilio callback parameters
    calledNumber := c.PostForm("Called")
    callSID := c.PostForm("CallSid")
    callerID := c.PostForm("Caller")

    h.logger.Info("inbound call", zap.String("call_sid", callSID), zap.String("caller", callerID))

    // Look up SIP route by called phone number
    route, err := h.routeRepo.GetByPhoneNumber(c.Request.Context(), tenantIDFromContext(c), calledNumber)
    if err != nil || !route.Active {
        h.logger.Error("route not found", zap.String("number", calledNumber))
        c.XML(http.StatusNotFound, generateTwiML("Sorry, this number is not configured."))
        return
    }

    // Generate TwiML response with Media Stream connection to WebSocket
    twiml := h.generateTwiMLForMediaStream(callSID, callerID, calledNumber, route)
    c.XML(http.StatusOK, twiml)
}

func (h *SIPHandler) generateTwiMLForMediaStream(callSID, callerID, calledNumber string, route *domain.SIPRoute) string {
    wsURL := fmt.Sprintf("wss://%s/webhooks/twilio/media-stream?call_sid=%s&route_id=%s",
        os.Getenv("DOMAIN"), callSID, route.RouteID)

    return `<?xml version="1.0" encoding="UTF-8"?>
<Response>
    <Connect>
        <Stream url="` + wsURL + `" />
    </Connect>
</Response>`
}

// ─── Twilio Media Stream WebSocket: bidirectional audio ────

var upgrader = websocket.Upgrader{
    ReadBufferSize:  16384,
    WriteBufferSize: 16384,
    CheckOrigin:     func(r *http.Request) bool { return true },
}

func (h *SIPHandler) handleTwilioMediaStream(c *gin.Context) {
    callSID := c.Query("call_sid")
    routeID := c.Query("route_id")

    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        h.logger.Error("websocket upgrade failed", zap.Error(err))
        return
    }
    defer conn.Close()

    h.logger.Info("media stream connected", zap.String("call_sid", callSID))

    // Load route and agent
    route, err := h.routeRepo.GetByID(c.Request.Context(), tenantIDFromContext(c), routeID)
    if err != nil {
        h.logger.Error("route not found", zap.Error(err))
        return
    }

    // Create agent session
    agent, _ := h.agentSvc.Get(c.Request.Context(), route.TenantID, route.AgentID)
    version, _ := h.agentSvc.GetVersion(c.Request.Context(), route.AgentID, int(agent.DeployedVersion))

    session, _ := h.sessionMgr.CreateSession(c.Request.Context(),
        route.AgentID, version.Version, route.TenantID, "", domain.ClientInfo{})

    // Create credential resolver and load graph
    compiledGraph, _ := h.engine.LoadGraph(c.Request.Context(), version.GraphData, h.credSvc)

    // Create Twilio audio source and wrap in ExecutionSession
    audioSource, _ := h.providerFactory.CreateTelephonyAudioSource(
        c.Request.Context(), "twilio", callSID, route.CredentialID)

    // Wrap in audio transport
    audioTransport := &sipAudioTransport{
        provider:  nil, // will use audioSource directly
        callID:    callSID,
        audioSrc:  audioSource,
        audioSink: audioSource,
    }

    // Create execution session
    execSession := &service.ExecutionSession{
        SessionID: session.SessionID,
        Graph:     compiledGraph,
        Variables: make(domain.SessionVariables),
    }

    // Audio output channels
    audioOut := make(chan []byte, 100)
    traceOut := make(chan domain.OutTraceEvent, 50)

    // Writer goroutine: sends TTS audio via WebSocket
    go h.writeTwilioMediaStream(conn, audioOut, traceOut, callSID)

    // Main message loop: bidirectional audio processing
    for {
        // Read binary audio from Twilio
        messageType, data, err := conn.ReadMessage()
        if err != nil {
            break
        }

        if messageType == websocket.BinaryMessage {
            // Convert mulaw to PCM if needed
            pcmData := h.mulawToPCM(data)

            // Route to STT
            partial, final, _ := h.engine.RouteAudioChunk(c.Request.Context(), execSession, pcmData)

            if final != nil {
                // Trigger LLM turn
                h.engine.ExecuteTurn(c.Request.Context(), execSession, final.Text, audioOut, traceOut)
            }
        }
    }

    // Cleanup
    h.sessionMgr.EndSession(c.Request.Context(), session.SessionID, domain.EndReasonUserHangup)
}

func (h *SIPHandler) writeTwilioMediaStream(conn *websocket.Conn, audioOut <-chan []byte, traceOut <-chan domain.OutTraceEvent, callSID string) {
    for {
        select {
        case chunk, ok := <-audioOut:
            if !ok {
                return
            }
            // Convert PCM to mulaw
            mulawData := h.pcmToMulaw(chunk)
            if err := conn.WriteMessage(websocket.BinaryMessage, mulawData); err != nil {
                h.logger.Error("failed to write audio", zap.Error(err))
                return
            }
        case trace, ok := <-traceOut:
            if !ok {
                return
            }
            // Trace events may not apply to SIP, skip or log
        }
    }
}

// ─── Audio Codec Helpers ──────────────────────────────────

func (h *SIPHandler) mulawToPCM(mulawData []byte) []byte {
    // Twilio sends mulaw-encoded audio; convert to Int16 PCM
    pcm := make([]int16, len(mulawData))
    for i, b := range mulawData {
        pcm[i] = h.decodeUlaw(b)
    }
    // Convert int16 to byte array
    result := make([]byte, len(pcm)*2)
    for i, sample := range pcm {
        result[i*2] = byte(sample & 0xFF)
        result[i*2+1] = byte((sample >> 8) & 0xFF)
    }
    return result
}

func (h *SIPHandler) pcmToMulaw(pcmData []byte) []byte {
    // Convert PCM audio to mulaw for Twilio
    mulaw := make([]byte, len(pcmData)/2)
    for i := 0; i < len(pcmData); i += 2 {
        sample := int16(pcmData[i]) | (int16(pcmData[i+1]) << 8)
        mulaw[i/2] = h.encodeUlaw(sample)
    }
    return mulaw
}

func (h *SIPHandler) decodeUlaw(b byte) int16 {
    // Standard ITU G.711 ulaw decoding table
    ulawDecompressTable := [...]int16{
        -32124, -31100, -30076, -29052, /* ... 256 entries ... */
    }
    return ulawDecompressTable[b]
}

func (h *SIPHandler) encodeUlaw(sample int16) byte {
    // Standard ITU G.711 ulaw encoding
    // Simplified: quantize sample to ulaw byte
    mask := int16(0x80)
    if sample < 0 {
        sample = -sample
        mask = 0x00
    }
    // ... quantization logic ...
    return byte(mask)
}
```

---

# 6. Backend SIPREC Handler

File: `services/agent-engine/internal/handler/siprec_handler.go`

```go
package handler

import (
    "bytes"
    "encoding/xml"
    "fmt"
    "io"
    "net"
    "sync"
    "time"

    "go.uber.org/zap"

    "github.com/unifiedvoice/pkg/observability"
    "github.com/unifiedvoice/services/agent-engine/internal/domain"
    "github.com/unifiedvoice/services/agent-engine/internal/repository"
)

// ─── SIPREC (Session Recording Protocol) Server ─────────

type SIPRecHandler struct {
    recordingRepo repository.RecordingRepo
    listener      *net.UDPConn
    recordings    map[string]*SIPRecRecording // keyed by session ID
    mu            sync.RWMutex
    logger        *zap.Logger
}

type SIPRecRecording struct {
    SessionID       string
    RecordingID     string
    Participants    map[string]string // call ID -> URI
    RTPStreams      map[string]*RTPReceiver
    AudioBuffer     bytes.Buffer
    StartedAt       time.Time
    mu              sync.Mutex
}

type RTPReceiver struct {
    SSRC    uint32
    address *net.UDPAddr
    frames  chan *RTPFrame
}

type RTPFrame struct {
    PayloadType uint8
    Payload     []byte
    Timestamp   uint32
}

func NewSIPRecHandler(recordingRepo repository.RecordingRepo) *SIPRecHandler {
    return &SIPRecHandler{
        recordings: make(map[string]*SIPRecRecording),
        logger:     observability.Logger().Named("siprec-handler"),
    }
}

func (h *SIPRecHandler) Start(port int) error {
    addr := net.UDPAddr{Port: port, IP: net.ParseIP("0.0.0.0")}
    listener, err := net.ListenUDP("udp", &addr)
    if err != nil {
        return fmt.Errorf("listening on %d: %w", port, err)
    }
    h.listener = listener
    h.logger.Info("SIPREC listener started", zap.Int("port", port))

    // Main loop: accept SIP INVITE packets
    go h.listenForSIPInvite()
    return nil
}

func (h *SIPRecHandler) listenForSIPInvite() {
    buffer := make([]byte, 4096)
    for {
        n, remoteAddr, err := h.listener.ReadFromUDP(buffer)
        if err != nil {
            h.logger.Error("read error", zap.Error(err))
            continue
        }

        // Parse SIP INVITE
        sipMessage := string(buffer[:n])
        if bytes.Contains(buffer[:n], []byte("INVITE")) {
            h.handleSIPRecINVITE(sipMessage, remoteAddr)
        }
    }
}

func (h *SIPRecHandler) handleSIPRecINVITE(sipMessage string, from *net.UDPAddr) {
    // Parse SIPREC session ID and participants from SDP
    sessionID := h.extractSIPRecSessionID(sipMessage)
    sdp := h.extractSDP(sipMessage)

    participants, err := h.parseSIPRecParticipants(sdp)
    if err != nil {
        h.logger.Error("parsing participants", zap.Error(err))
        return
    }

    h.logger.Info("SIPREC session initiated", zap.String("session_id", sessionID))

    // Create recording entry
    recording := &SIPRecRecording{
        SessionID:    sessionID,
        Participants: participants,
        RTPStreams:   make(map[string]*RTPReceiver),
        StartedAt:    time.Now(),
    }

    h.mu.Lock()
    h.recordings[sessionID] = recording
    h.mu.Unlock()

    // Send 200 OK response with our SDP (RTP port, codec, etc.)
    responseSDP := h.generateSIPRecResponseSDP(from.Port)
    sipResponse := h.generateSIPResponse("200", sessionID, responseSDP)
    h.listener.WriteToUDP([]byte(sipResponse), from)

    // Start RTP receivers for each participant stream
    go h.receiveRTPStreams(recording)
}

func (h *SIPRecHandler) receiveRTPStreams(recording *SIPRecRecording) {
    // Listen on RTP port (e.g., 5040) for incoming RTP packets
    rtpAddr := net.UDPAddr{Port: 5040, IP: net.ParseIP("0.0.0.0")}
    rtpListener, err := net.ListenUDP("udp", &rtpAddr)
    if err != nil {
        h.logger.Error("RTP listen error", zap.Error(err))
        return
    }
    defer rtpListener.Close()

    buffer := make([]byte, 4096)
    for {
        n, addr, err := rtpListener.ReadFromUDP(buffer)
        if err != nil {
            break
        }

        // Parse RTP frame
        frame := h.parseRTPFrame(buffer[:n])

        // Write to WAV file (or buffer)
        recording.mu.Lock()
        h.decodeAudioAndWrite(recording, frame)
        recording.mu.Unlock()

        // Check for recording end condition
        if time.Since(recording.StartedAt) > 2*time.Hour {
            break
        }
    }

    // Upload final recording to MinIO
    h.uploadRecording(recording)
    h.mu.Lock()
    delete(h.recordings, recording.SessionID)
    h.mu.Unlock()
}

func (h *SIPRecHandler) decodeAudioAndWrite(recording *SIPRecRecording, frame *RTPFrame) {
    // Decode audio based on payload type
    // PCMU (111): convert from mulaw to PCM
    // VP8 (96): skip (video)
    if frame.PayloadType == 111 {
        for _, byte := range frame.Payload {
            sample := h.decodeUlaw(byte)
            recording.AudioBuffer.Write([]byte{byte(sample), byte(sample >> 8)})
        }
    }
}

func (h *SIPRecHandler) uploadRecording(recording *SIPRecRecording) {
    // Save AudioBuffer to WAV and upload to MinIO
    wavData := h.bufferToWAV(recording.AudioBuffer)
    key := fmt.Sprintf("recordings/%s/%d.wav", recording.SessionID, time.Now().Unix())
    // Upload to MinIO
    h.logger.Info("recording uploaded", zap.String("key", key))
}

// Parser helpers

func (h *SIPRecHandler) extractSIPRecSessionID(sipMessage string) string {
    // Parse Call-ID header
    // Example: Call-ID: siprec-abc123@example.com
    return "siprec-session-id"
}

func (h *SIPRecHandler) extractSDP(sipMessage string) string {
    // Extract SDP body from SIP message
    parts := bytes.Split([]byte(sipMessage), []byte("\r\n\r\n"))
    if len(parts) > 1 {
        return string(parts[1])
    }
    return ""
}

func (h *SIPRecHandler) parseSIPRecParticipants(sdp string) (map[string]string, error) {
    participants := make(map[string]string)
    // Parse SIPREC metadata from SDP
    // Look for "a=siprec-identity" attributes
    return participants, nil
}

func (h *SIPRecHandler) parseRTPFrame(data []byte) *RTPFrame {
    if len(data) < 12 {
        return nil
    }
    return &RTPFrame{
        PayloadType: data[1] & 0x7F,
        Payload:     data[12:],
        Timestamp:   uint32(data[4])<<24 | uint32(data[5])<<16 | uint32(data[6])<<8 | uint32(data[7]),
    }
}

func (h *SIPRecHandler) bufferToWAV(buf bytes.Buffer) []byte {
    // Convert raw PCM to WAV format with headers
    // Return WAV-formatted byte array
    return buf.Bytes() // simplified
}

func (h *SIPRecHandler) decodeUlaw(b byte) int16 {
    ulawDecompressTable := [...]int16{
        -32124, -31100, /* ... */ 32767,
    }
    return ulawDecompressTable[b]
}

func (h *SIPRecHandler) generateSIPRecResponseSDP(rtpPort int) string {
    return fmt.Sprintf(`v=0
o=siprec 0 0 IN IP4 0.0.0.0
s=-
t=0 0
m=audio %d RTP/AVP 111
a=rtpmap:111 PCMU/8000
`, rtpPort)
}

func (h *SIPRecHandler) generateSIPResponse(code, sessionID, sdp string) string {
    return fmt.Sprintf(`SIP/2.0 %s
Via: SIP/2.0/UDP localhost
From: <sip:unifiedvoice@localhost>
To: <sip:%s@localhost>
Call-ID: %s
CSeq: 1 INVITE
Content-Type: application/sdp
Content-Length: %d

%s`, code, sessionID, sessionID, len(sdp), sdp)
}
```

---

# 7. Graph Engine Changes

File: `services/agent-engine/internal/service/graph_engine.go` (modifications)

```go
// CompiledGraph additions for telephony

type CompiledGraph struct {
    // ... existing fields ...
    SIPGateway      *domain.GraphNode
    TelephonyConfig *domain.SIPGatewayConfig
    // Telephony tool nodes
    DTMFNodes       []domain.GraphNode
    TransferNodes   []domain.GraphNode
    CallControlNodes []domain.GraphNode
    OutboundNodes   []domain.GraphNode
    ConferenceNodes []domain.GraphNode
}

// ExecutionSession additions for telephony

type ExecutionSession struct {
    // ... existing fields ...
    TelephonyProvider provider.TelephonyProvider
    AudioSource       provider.AudioSource
    CallID            string
    CallMetadata      domain.CallMetadata
    CallState         domain.CallState
    DTMFBuffer        string
    Conference        *domain.ConferenceState
    RecordingActive   bool
    SIPRecSessions    []domain.SIPRecSession
}

// LoadGraph modifications pseudocode

func (e *graphExecutionEngine) LoadGraph(ctx context.Context, graphData domain.GraphDefinition, credentialResolver CredentialResolver) (*CompiledGraph, error) {
    // ... existing validation and compilation ...

    compiled := &CompiledGraph{
        // ... existing assignments ...
    }

    // NEW: Scan for telephony nodes
    for _, node := range graphData.Nodes {
        switch node.Type {
        case domain.NodeSIPGateway:
            compiled.SIPGateway = &node
            cfg := &domain.SIPGatewayConfig{}
            json.Unmarshal(node.Data.Config, cfg)
            compiled.TelephonyConfig = cfg
        case domain.NodeDTMF:
            compiled.DTMFNodes = append(compiled.DTMFNodes, node)
        case domain.NodeCallTransfer:
            compiled.TransferNodes = append(compiled.TransferNodes, node)
        case domain.NodeCallControl:
            compiled.CallControlNodes = append(compiled.CallControlNodes, node)
        case domain.NodeOutboundDial:
            compiled.OutboundNodes = append(compiled.OutboundNodes, node)
        case domain.NodeConference:
            compiled.ConferenceNodes = append(compiled.ConferenceNodes, node)
        }
    }

    // NEW: Generate tool definitions for telephony tools
    if len(compiled.DTMFNodes) > 0 || len(compiled.TransferNodes) > 0 {
        e.generateTelephonyToolDefs(compiled, graphData)
    }

    return compiled, nil
}

func (e *graphExecutionEngine) generateTelephonyToolDefs(compiled *CompiledGraph, graphData domain.GraphDefinition) {
    // Add tool definitions for telephony operations
    compiled.ToolDefs = append(compiled.ToolDefs,
        LLMToolDefinition{
            Type: "function",
            Function: LLMFunctionDef{
                Name:        "collect_dtmf",
                Description: "Collect DTMF tones from caller",
                Parameters: map[string]interface{}{
                    "type": "object",
                    "properties": map[string]interface{}{
                        "max_digits": map[string]interface{}{"type": "integer"},
                        "timeout_s": map[string]interface{}{"type": "integer"},
                    },
                },
            },
            SourceNodeID: compiled.DTMFNodes[0].ID,
        },
    )
}

// dispatchToolCall case additions for telephony

func (e *graphExecutionEngine) dispatchToolCall(ctx context.Context, session *ExecutionSession, call pendingToolCall) (string, error) {
    switch call.Name {
    case "collect_dtmf":
        // Parse arguments, call provider method
        var args struct {
            MaxDigits  int `json:"max_digits"`
            TimeoutS   int `json:"timeout_s"`
        }
        json.Unmarshal([]byte(call.ArgumentsBuffer), &args)
        dtmfTones, err := session.TelephonyProvider.CollectDTMF(ctx, session.CallID, args.MaxDigits, args.TimeoutS)
        return dtmfTones, err

    case "transfer_call":
        var args struct {
            Destination string `json:"destination"`
        }
        json.Unmarshal([]byte(call.ArgumentsBuffer), &args)
        err := session.TelephonyProvider.BlindTransfer(ctx, session.CallID, args.Destination)
        return "call transferred", err

    case "hold_call":
        err := session.TelephonyProvider.HoldCall(ctx, session.CallID)
        return "on hold", err

    case "outbound_dial":
        var args struct {
            Destination string `json:"destination"`
        }
        json.Unmarshal([]byte(call.ArgumentsBuffer), &args)
        conferenceID, err := session.TelephonyProvider.MakeCall(ctx, args.Destination, session.CallID)
        return conferenceID, err
    }
    return "", errors.New("unknown telephony tool")
}
```

---

# 8. Provider Layer (Telephony)

File: `services/agent-engine/internal/provider/telephony.go`

```go
package provider

import "context"

// ─── Audio Source/Sink Abstraction ────────────────────

type AudioSource interface {
    Read(ctx context.Context) ([]byte, error)
    Close() error
}

type AudioSink interface {
    Write(ctx context.Context, data []byte) error
    Close() error
}

// ─── Telephony Provider Interface ─────────────────────

type TelephonyProvider interface {
    // Call answer/hangup
    AnswerCall(ctx context.Context, callID string) error
    HangupCall(ctx context.Context, callID string) error

    // Audio streaming
    GetAudioSource(ctx context.Context, callID string) (AudioSource, error)
    GetAudioSink(ctx context.Context, callID string) (AudioSink, error)

    // DTMF
    CollectDTMF(ctx context.Context, callID string, maxDigits, timeoutS int) (string, error)

    // Transfer
    BlindTransfer(ctx context.Context, callID, destination string) error
    AttendedTransfer(ctx context.Context, callID, destination string) (string, error)

    // Call control
    HoldCall(ctx context.Context, callID string) error
    UnholdCall(ctx context.Context, callID string) error
    MuteCall(ctx context.Context, callID string) error
    UnmuteCall(ctx context.Context, callID string) error

    // Outbound calls
    MakeCall(ctx context.Context, destination, conferenceID string) (string, error)

    // Conference
    CreateConference(ctx context.Context, conferenceID string) error
    AddToConference(ctx context.Context, callID, conferenceID string) error
    RemoveFromConference(ctx context.Context, callID, conferenceID string) error

    // SIPREC
    StartRecording(ctx context.Context, callID string, config domain.SIPRecConfig) (string, error)
    StopRecording(ctx context.Context, recordingID string) error
}
```

File: `services/agent-engine/internal/provider/telephony_twilio.go`

```go
package provider

import (
    "context"
    "fmt"
    "net/http"
    "net/url"

    "github.com/twilio/twilio-go"
    "github.com/twilio/twilio-go/rest/api/v2010/account/call"
    "github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type twilioProvider struct {
    client     *twilio.RestClient
    accountSID string
    authToken  string
}

func NewTwilioProvider(accountSID, authToken string) TelephonyProvider {
    client := twilio.NewRestClientWithParams(twilio.ClientParams{
        Username: accountSID,
        Password: authToken,
    })
    return &twilioProvider{
        client:     client,
        accountSID: accountSID,
        authToken:  authToken,
    }
}

func (p *twilioProvider) AnswerCall(ctx context.Context, callID string) error {
    // Twilio automatically answers on connect callback; noop
    return nil
}

func (p *twilioProvider) HangupCall(ctx context.Context, callID string) error {
    params := &call.UpdateCallParams{}
    params.SetStatus(call.UpdateCallParamsStatusCompleted)
    _, err := p.client.Api.UpdateCall(p.accountSID, callID, params)
    return err
}

func (p *twilioProvider) BlindTransfer(ctx context.Context, callID, destination string) error {
    // Update call with new TwiML to transfer to destination
    twiml := fmt.Sprintf(`<?xml version="1.0"?>
<Response>
    <Dial>
        <SipUri>%s</SipUri>
    </Dial>
</Response>`, destination)

    params := &call.UpdateCallParams{}
    params.SetTwiml(twiml)
    _, err := p.client.Api.UpdateCall(p.accountSID, callID, params)
    return err
}

func (p *twilioProvider) MakeCall(ctx context.Context, destination, conferenceID string) (string, error) {
    params := &call.CreateCallParams{}
    params.SetTo(destination)
    params.SetFrom("+1234567890") // configured number
    params.SetUrl("https://handler.example.com/webhook/outbound")

    resp, err := p.client.Api.CreateCall(p.accountSID, params)
    if err != nil {
        return "", err
    }
    return *resp.Sid, nil
}

func (p *twilioProvider) CollectDTMF(ctx context.Context, callID string, maxDigits, timeoutS int) (string, error) {
    // Use TwiML Gather to collect DTMF; implemented via webhook callback
    // For now, return placeholder
    return "", nil
}

// ... other methods (HoldCall, UnholdCall, Mute, etc.) similarly using Twilio REST API ...
```

File: `services/agent-engine/internal/provider/telephony_asterisk.go`

```go
package provider

import (
    "context"
    "fmt"
    "io"
    "net"
    "sync"

    "github.com/gorilla/websocket"
    "github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type asteriskProvider struct {
    ariBaseURL string
    wsBaseURL  string
    appName    string
    mu         sync.Mutex
}

func NewAsteriskProvider(ariBaseURL, wsBaseURL, appName string) TelephonyProvider {
    return &asteriskProvider{
        ariBaseURL: ariBaseURL,
        wsBaseURL:  wsBaseURL,
        appName:    appName,
    }
}

func (p *asteriskProvider) AnswerCall(ctx context.Context, callID string) error {
    // ARI POST /channels/{id}/answer
    return p.ariRequest(ctx, "POST", fmt.Sprintf("/channels/%s/answer", callID), nil)
}

func (p *asteriskProvider) HangupCall(ctx context.Context, callID string) error {
    // ARI DELETE /channels/{id}
    return p.ariRequest(ctx, "DELETE", fmt.Sprintf("/channels/%s", callID), nil)
}

func (p *asteriskProvider) MakeCall(ctx context.Context, destination, conferenceID string) (string, error) {
    // ARI POST /channels with endpoint and other params
    endpoint := fmt.Sprintf("SIP/%s", destination)
    reqBody := fmt.Sprintf(`{"endpoint": "%s", "app": "%s"}`, endpoint, p.appName)
    // ... execute request ...
    return "new-channel-id", nil
}

func (p *asteriskProvider) CreateConference(ctx context.Context, conferenceID string) error {
    // ARI POST /bridges with type=mixing
    return p.ariRequest(ctx, "POST", "/bridges", map[string]string{"type": "mixing"})
}

func (p *asteriskProvider) AddToConference(ctx context.Context, callID, conferenceID string) error {
    // ARI POST /bridges/{bridgeId}/addChannel
    return p.ariRequest(ctx, "POST",
        fmt.Sprintf("/bridges/%s/addChannel", conferenceID),
        map[string]string{"channel": callID})
}

func (p *asteriskProvider) ariRequest(ctx context.Context, method, path string, body map[string]string) error {
    // HTTP request to Asterisk ARI endpoint
    return nil
}

// AudioSocket: connect to AudioSocket TCP for bidirectional PCM audio
func (p *asteriskProvider) getAudioSocketConnection(ctx context.Context, callID string) (net.Conn, error) {
    // Dial AudioSocket server (e.g., localhost:9060)
    conn, err := net.Dial("tcp", "localhost:9060")
    if err != nil {
        return nil, err
    }
    // Send AudioSocket protocol handshake
    return conn, nil
}
```

File: `services/agent-engine/internal/provider/factory.go` (additions)

```go
func (f *providerFactory) CreateTelephonyProvider(credentialType string, cred *domain.DecryptedCredential) (TelephonyProvider, error) {
    switch credentialType {
    case "twilio":
        return NewTwilioProvider(cred.Extra["account_sid"], cred.APIKey), nil
    case "asterisk":
        return NewAsteriskProvider(cred.BaseURL, cred.Extra["ws_url"], "unifiedvoice"), nil
    case "opensips":
        return NewOpenSIPSProvider(cred.BaseURL), nil
    default:
        return nil, fmt.Errorf("unknown telephony provider: %s", credentialType)
    }
}

func (f *providerFactory) CreateTelephonyAudioSource(ctx context.Context, providerType string, callID string, credentialID string) (provider.AudioSource, error) {
    // Return provider-specific audio source (e.g., Twilio Media Stream wrapper)
    return nil, nil
}
```

---

# 9. Frontend Components

File: `web/src/stores/sip-store.ts`

```typescript
import { create } from "zustand";

interface SIPRoute {
  route_id: string;
  phone_number: string;
  agent_id: string;
  active: boolean;
  max_concurrent: number;
  created_at: string;
}

interface SIPStoreState {
  routes: SIPRoute[];
  selectedRoute: SIPRoute | null;
  loading: boolean;
  error: string | null;

  setRoutes: (routes: SIPRoute[]) => void;
  selectRoute: (route: SIPRoute) => void;
  addRoute: (route: SIPRoute) => void;
  removeRoute: (routeID: string) => void;
  updateRoute: (routeID: string, updates: Partial<SIPRoute>) => void;
}

export const useSIPStore = create<SIPStoreState>((set) => ({
  routes: [],
  selectedRoute: null,
  loading: false,
  error: null,

  setRoutes: (routes) => set({ routes }),
  selectRoute: (route) => set({ selectedRoute: route }),
  addRoute: (route) => set((state) => ({ routes: [...state.routes, route] })),
  removeRoute: (routeID) =>
    set((state) => ({
      routes: state.routes.filter((r) => r.route_id !== routeID),
    })),
  updateRoute: (routeID, updates) =>
    set((state) => ({
      routes: state.routes.map((r) =>
        r.route_id === routeID ? { ...r, ...updates } : r
      ),
    })),
}));
```

File: `web/src/hooks/use-sip.ts`

```typescript
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import * as sipAPI from "@/lib/api/sip";

export function useSIPRoutes(agentID?: string) {
  return useQuery({
    queryKey: ["sip-routes", agentID],
    queryFn: () => sipAPI.fetchRoutes({ agent_id: agentID }),
    staleTime: 30_000,
  });
}

export function useCreateSIPRoute() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (req: any) => sipAPI.createRoute(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["sip-routes"] });
    },
  });
}

export function useDeleteSIPRoute() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (routeID: string) => sipAPI.deleteRoute(routeID),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["sip-routes"] });
    },
  });
}

export function useProvisionNumber() {
  return useMutation({
    mutationFn: (credentialID: string) => sipAPI.provisionNumber(credentialID),
  });
}
```

File: `web/src/lib/api/sip.ts`

```typescript
import apiClient from "./client";

export async function fetchRoutes(filters: any = {}): Promise<any[]> {
  const res = await apiClient.get("/sip/routes", { params: filters });
  return res.data.data;
}

export async function createRoute(req: any) {
  const res = await apiClient.post("/sip/routes", req);
  return res.data.data;
}

export async function deleteRoute(routeID: string) {
  await apiClient.delete(`/sip/routes/${routeID}`);
}

export async function provisionNumber(credentialID: string) {
  const res = await apiClient.post("/sip/numbers/provision", {
    credential_id: credentialID,
  });
  return res.data.data;
}

export async function listAvailableNumbers(areaCode: string) {
  const res = await apiClient.get("/sip/numbers/available", {
    params: { area_code: areaCode },
  });
  return res.data.data.numbers;
}
```

---

# 10. Provider Factory Changes

File: `services/agent-engine/internal/provider/factory.go`

```go
package provider

import (
    "context"
    "fmt"

    "github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type ProviderFactory interface {
    CreateSTTProvider(providerName string, cred *domain.DecryptedCredential) (STTStreamingProvider, error)
    CreateLLMProvider(providerName string, cred *domain.DecryptedCredential) (LLMStreamingProvider, error)
    CreateTTSProvider(providerName string, cred *domain.DecryptedCredential) (TTSStreamingProvider, error)
    CreateTelephonyProvider(providerType string, cred *domain.DecryptedCredential) (TelephonyProvider, error)
}

type providerFactory struct {
    defaults map[string]string
}

func NewProviderFactory(defaults map[string]string) ProviderFactory {
    return &providerFactory{defaults: defaults}
}

func (f *providerFactory) CreateTelephonyProvider(providerType string, cred *domain.DecryptedCredential) (TelephonyProvider, error) {
    switch providerType {
    case "twilio":
        return NewTwilioProvider(cred.Extra["account_sid"], cred.APIKey), nil
    case "asterisk":
        return NewAsteriskProvider(cred.BaseURL, cred.Extra["ws_url"], "unifiedvoice"), nil
    case "opensips":
        return NewOpenSIPSProvider(cred.BaseURL), nil
    default:
        return nil, fmt.Errorf("unknown telephony provider: %s", providerType)
    }
}
```

---

# 11. Main.go Wiring

File: `services/agent-engine/cmd/server/main.go` (additions)

```go
package main

import (
    // ... existing imports ...
    "github.com/unifiedvoice/services/agent-engine/internal/handler"
    "github.com/unifiedvoice/services/agent-engine/internal/provider"
    "github.com/unifiedvoice/services/agent-engine/internal/repository"
    "github.com/unifiedvoice/services/agent-engine/internal/service"
)

func main() {
    // ... config load, db setup, cache setup ...

    // ─── Repository Layer ────────────────────
    sipRouteRepo := repository.NewPostgresSIPRouteRepo(dbPool)
    recordingRepo := repository.NewPostgresRecordingRepo(dbPool)

    // ─── Service Layer ───────────────────────
    sipService := service.NewSIPService(sipRouteRepo, recordingRepo, credentialSvc)

    // ─── Provider Layer ──────────────────────
    providerFactory := provider.NewProviderFactory(cfg.Providers)

    // ─── Handlers ────────────────────────────
    sipRouteHandler := handler.NewSIPRouteHandler(sipService)
    sipVoiceHandler := handler.NewSIPHandler(graphEngine, sipService, sipRouteRepo, recordingRepo, providerFactory, sessionMgr)
    siprecHandler := handler.NewSIPRecHandler(recordingRepo)

    // ─── HTTP Server ────────────────────────
    r := gin.New()
    r.Use(middleware.CORSMiddleware())

    // Register routes
    sipRouteHandler.RegisterRoutes(r, middleware.AuthMiddleware(validator))
    sipVoiceHandler.RegisterRoutes(r)
    httpHandler.RegisterRoutes(r, validator)
    wsHandler.RegisterRoutes(r, validator)

    // ─── Start SIPREC Listener ──────────────
    go siprecHandler.Start(5060)

    // ─── Graceful Shutdown ──────────────────
    server := &http.Server{Addr: ":" + cfg.Server.Port, Handler: r}
    go func() {
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("server error: %v", err)
        }
    }()

    // ... signal handling, shutdown, cleanup ...
}
```

---

# 12. Testing Strategy

## Unit Tests

### Repository Tests
- Test SIPRoute CRUD operations with test PostgreSQL instance.
- Verify phone number uniqueness constraint.
- Test pagination for ListByTenant.

### Service Tests
- SIPService.CreateRoute: verify credential validation, agent deployment check, route insertion.
- SIPService.GetRouteByPhoneNumber: verify lookup returns correct route.
- ProvisionNumber: mock provider API, verify phone number returned.

### Provider Tests
- TwilioProvider: mock Twilio REST API, verify AnswerCall generates correct TwiML.
- AsteriskProvider: mock ARI endpoints, verify MakeCall sends correct request.
- TelephonyProvider factory: verify correct provider instantiated by type.

### Handler Tests
- SIPRouteHandler: verify CRUD endpoints return correct status codes and response format.
- SIPHandler.handleTwilioVoice: parse callback form, verify TwiML response generated.

## Integration Tests

File: `services/agent-engine/internal/handler/sip_handler_test.go`

- Twilio Media Stream: upgrade WebSocket, send binary audio, verify STT/LLM execution.
- SIPREC: UDP listen on port 5060, parse SIP INVITE, verify RTP receiver starts.
- End-to-end: inbound call → agent session → TTS audio → HTTP 200 hangup.

## E2E Tests

File: `tests/e2e/sip_test.go`

- `TestSIPRouteHealth`: GET /healthz on agent-engine.
- `TestSIPRouteCRUD`: Create route, get, list, delete.
- `TestProvisionNumber`: Provision phone number (mock provider).
- `TestInboundCallFlow`: Simulate inbound call via webhook, verify session created.

Add to Makefile:
```makefile
run-agent-engine:
	go run ./services/agent-engine/cmd/server
```

---

## Critical Files for Implementation

- `services/agent-engine/internal/handler/sip_handler.go` — Twilio/Asterisk webhook handlers, TwiML generation
- `services/agent-engine/internal/provider/telephony.go` — TelephonyProvider interface
- `services/agent-engine/internal/handler/siprec_handler.go` — SIPREC server and RTP receiver
- `services/agent-engine/internal/service/sip_service.go` — Route CRUD and provisioning
- `services/agent-engine/internal/repository/sip_route_repo.go` — Database operations
