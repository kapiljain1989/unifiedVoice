# SIP Calling Nodes Plan

## Context

UnifiedVoice currently handles voice interactions only via WebSocket (browser-based). Users need to connect real phone calls — both inbound (customer calls a number, agent answers) and outbound (agent dials a customer). This adds 6 new canvas node types for full telephony: SIP Gateway (trigger), DTMF input, Call Transfer, Call Control (hold/resume/mute), Outbound Dial, and Conference. The backend uses a pluggable `TelephonyProvider` interface supporting both CPaaS (Twilio Media Streams) and direct SIP (Asterisk ARI / FreeSWITCH ESL / AudioSocket).

**Scope**: Full telephony — DTMF, transfer, hold/resume, recording, conference, caller ID. Inbound + outbound. Pluggable backends. SIPREC passive recording (RFC 7865/7866) for compliance.

---

## Milestone 1: Domain Layer

### Credential type

Add to `services/agent-engine/internal/domain/models.go`:
```go
CredTypeTelephony CredentialType = "telephony"
```

`DecryptedCredential` fields for telephony:
- `APIKey` = Twilio auth token (or SIP password)
- `BaseURL` = Twilio API base / Asterisk ARI URL / FreeSWITCH ESL host
- `Extra["provider_type"]` = `"twilio"` | `"asterisk"` | `"freeswitch"`
- `Extra["account_sid"]` = Twilio account SID (Twilio only)
- `Extra["sip_domain"]` = SIP domain for direct SIP
- `Extra["transport"]` = `"tcp"` | `"udp"` | `"tls"` | `"wss"`

### Node types

Add to `services/agent-engine/internal/domain/graph.go`:
```go
NodeSIPGateway    NodeType = "sipGateway"
NodeDTMF          NodeType = "dtmf"
NodeCallTransfer  NodeType = "callTransfer"
NodeCallControl   NodeType = "callControl"
NodeOutboundDial  NodeType = "outboundDial"
NodeConference    NodeType = "conference"
```

### Config structs

Add to `graph.go`:

```go
type SIPGatewayConfig struct {
    CredentialID    string `json:"credential_id"`
    PhoneNumber     string `json:"phone_number"`
    WelcomeMessage  string `json:"welcome_message,omitempty"`
    MaxCallDuration int    `json:"max_call_duration_s,omitempty"`
    RecordCalls     bool   `json:"record_calls"`
    CallerIDMode    string `json:"caller_id_mode,omitempty"` // "pass_through" | "mask"
}

type DTMFConfig struct {
    MaxDigits    int    `json:"max_digits"`
    Timeout      int    `json:"timeout_s"`
    FinishOnKey  string `json:"finish_on_key,omitempty"` // "#" default
    Prompt       string `json:"prompt,omitempty"`
    VariableName string `json:"variable_name"`
}

type CallTransferConfig struct {
    CredentialID string `json:"credential_id"`
    Mode         string `json:"mode"` // "blind" | "attended" | "queue"
    Target       string `json:"target,omitempty"`
    CallerID     string `json:"caller_id,omitempty"`
    RingTimeout  int    `json:"ring_timeout_s,omitempty"`
    Announcement string `json:"announcement,omitempty"`
}

type CallControlConfig struct {
    Action string `json:"action"` // "hold" | "resume" | "mute" | "unmute" | "hangup"
    HoldMusic string `json:"hold_music_url,omitempty"`
}

type OutboundDialConfig struct {
    CredentialID string `json:"credential_id"`
    CallerID     string `json:"caller_id"`
    DialTimeout  int    `json:"dial_timeout_s,omitempty"`
    Retries      int    `json:"retries,omitempty"`
    MachineDetect bool  `json:"machine_detection"`
}

type ConferenceConfig struct {
    CredentialID  string `json:"credential_id"`
    MaxParticipants int  `json:"max_participants,omitempty"`
    MuteOnJoin    bool   `json:"mute_on_join"`
    RecordConf    bool   `json:"record_conference"`
}

type SIPRecConfig struct {
    Enabled       bool   `json:"enabled"`
    StoragePath   string `json:"storage_path,omitempty"`
    MetadataMode  string `json:"metadata_mode,omitempty"` // "full" | "basic"
    RetentionDays int    `json:"retention_days,omitempty"`
}
```

---

## Milestone 2: TelephonyProvider Interface

**Create**: `services/agent-engine/internal/provider/telephony.go`

```go
type TelephonyProvider interface {
    // Call lifecycle
    AnswerCall(ctx context.Context, callID string) error
    RejectCall(ctx context.Context, callID string, reason string) error
    EndCall(ctx context.Context, callID string) error

    // Audio bridge
    AudioStream(ctx context.Context, callID string) (AudioSource, error)

    // Call control
    HoldCall(ctx context.Context, callID string, musicURL string) error
    ResumeCall(ctx context.Context, callID string) error
    MuteCall(ctx context.Context, callID string) error
    UnmuteCall(ctx context.Context, callID string) error

    // DTMF
    CollectDTMF(ctx context.Context, callID string, maxDigits int, timeout time.Duration, finishKey string) (string, error)
    SendDTMF(ctx context.Context, callID string, digits string) error

    // Transfer
    BlindTransfer(ctx context.Context, callID, target, callerID string) error
    AttendedTransfer(ctx context.Context, callID, target, callerID, announcement string) error

    // Outbound
    MakeCall(ctx context.Context, from, to string, opts OutboundOpts) (callID string, err error)

    // Conference
    CreateConference(ctx context.Context, opts ConferenceOpts) (confID string, err error)
    AddToConference(ctx context.Context, confID, callID string) error
    RemoveFromConference(ctx context.Context, confID, callID string) error

    // Recording
    StartRecording(ctx context.Context, callID string) (recordingID string, err error)
    StopRecording(ctx context.Context, callID, recordingID string) error
}

// SIPREC Session Recording Server (RFC 7865/7866)
type SIPRecServer interface {
    // HandleInvite processes an incoming SIPREC INVITE from an SBC/PBX
    // The INVITE contains SDP with forked media streams + RS metadata XML
    HandleInvite(ctx context.Context, invite *SIPRecInvite) (*SIPRecSession, error)
    // GetSession returns an active SIPREC session
    GetSession(ctx context.Context, sessionID string) (*SIPRecSession, error)
    // ListSessions returns active SIPREC recording sessions
    ListSessions(ctx context.Context, tenantID string) ([]SIPRecSession, error)
    // StopSession ends a SIPREC session (sends BYE)
    StopSession(ctx context.Context, sessionID string) error
}

type SIPRecInvite struct {
    CallID         string
    FromURI        string
    ToURI          string
    SDPOffer       string            // SDP with media streams to record
    RSMetadata     string            // XML recording session metadata (RFC 7865)
    CallerLabel    string            // participant label from metadata
    CalleeLabel    string            // participant label from metadata
}

type SIPRecSession struct {
    SessionID      string
    TenantID       string
    CallID         string
    CallerURI      string
    CalleeURI      string
    CallerStream   <-chan []byte     // RTP audio from caller leg
    CalleeStream   <-chan []byte     // RTP audio from callee leg
    RecordingID    string
    StoragePath    string
    StartedAt      time.Time
    Status         string            // "recording" | "paused" | "completed"
}

type AudioSource interface {
    ReadAudio() <-chan []byte   // PCM chunks from caller
    WriteAudio(data []byte) error // PCM to caller
    SampleRate() int
    Close() error
}

type OutboundOpts struct {
    DialTimeout    time.Duration
    MachineDetect  bool
    Retries        int
    StatusCallback string
}

type ConferenceOpts struct {
    MaxParticipants int
    MuteOnJoin      bool
    Record          bool
}
```

### Twilio Implementation

**Create**: `services/agent-engine/internal/provider/telephony_twilio.go`

- Uses Twilio Media Streams (WebSocket) for real-time audio
- TwiML webhooks for call control (answer, DTMF gather, transfer, conference)
- Twilio REST API for outbound calls
- `AudioSource` wraps the Twilio Media Stream WebSocket: inbound mulaw → PCM decode, outbound PCM → mulaw encode
- Implements `TelephonyProvider` interface fully

### Direct SIP Implementation (Asterisk)

**Create**: `services/agent-engine/internal/provider/telephony_asterisk.go`

- Uses Asterisk ARI (REST + WebSocket events) for call control
- AudioSocket or ExternalMedia for audio bridge
- ARI channels API for hold/resume/transfer/conference
- `AudioSource` wraps AudioSocket TCP connection: raw PCM bidirectional
- Bridge API for conference

### Provider Factory

Add to `services/agent-engine/internal/provider/factory.go`:
```go
func (f *ProviderFactory) CreateTelephonyProvider(
    providerType string, cred *domain.DecryptedCredential, config *domain.ConnectionConfig,
) (TelephonyProvider, error)
```

Switch on `providerType`: `"twilio"` → `NewTwilioProvider`, `"asterisk"` → `NewAsteriskProvider`, `"freeswitch"` → `NewFreeSwitchProvider` (stub initially).

---

## Milestone 3: Graph Engine Integration

### CompiledGraph extensions

In `services/agent-engine/internal/service/graph_engine.go`, add to `CompiledGraph`:
```go
SIPGateway     *domain.GraphNode    // sipGateway node (like VoiceTrigger but for phone)
TelephonyConfig domain.SIPGatewayConfig
```

### LoadGraph changes

Add cases in the node classification switch:
- `NodeSIPGateway` → set `compiled.SIPGateway`, parse `SIPGatewayConfig`
- `NodeDTMF`, `NodeCallTransfer`, `NodeOutboundDial`, `NodeConference` → add to `compiled.ToolNodes` + generate `LLMToolDefinition` entries
- `NodeCallControl` → add to `compiled.ToolNodes` + generate tool def

### Auto-resolve credentials

In `autoResolveCredentials`, add:
```go
resolve(&compiled.TelephonyConfig.CredentialID, domain.CredTypeTelephony)
```

And for tool nodes with telephony credential references.

### Tool definitions for LLM

The LLM needs to know when to use telephony tools. Add tool definitions:

- **`dtmf_collect`**: `{max_digits, timeout_s, prompt}` — collect DTMF input from caller
- **`call_transfer`**: `{target_number, mode, announcement}` — transfer the call
- **`call_control`**: `{action}` — hold/resume/mute/unmute/hangup
- **`outbound_dial`**: `{phone_number, caller_id}` — make an outbound call
- **`conference`**: `{action, participant_number}` — create/add/remove conference

### dispatchToolCall additions

Add cases in `dispatchToolCall()` for each telephony node type:
```go
case domain.NodeDTMF:
    // Parse args, call provider.CollectDTMF(), store in session.Variables
case domain.NodeCallTransfer:
    // Parse args, call provider.BlindTransfer() or AttendedTransfer()
case domain.NodeCallControl:
    // Parse args, call provider.HoldCall()/ResumeCall()/etc.
case domain.NodeOutboundDial:
    // Parse args, call provider.MakeCall()
case domain.NodeConference:
    // Parse args, call provider.CreateConference()/AddToConference()
```

### ExecutionSession extensions

Add to `ExecutionSession`:
```go
TelephonyProvider provider.TelephonyProvider
AudioSource       provider.AudioSource
CallID            string
CallMetadata      map[string]string // caller_id, called_number, etc.
```

---

## Milestone 4: SIP/Telephony Handler

**Create**: `services/agent-engine/internal/handler/sip_handler.go`

This handles incoming call webhooks and audio streaming — the SIP equivalent of `ws_handler.go`.

### Twilio webhook endpoints

```
POST /v1/sip/twilio/voice       — TwiML webhook for inbound calls
POST /v1/sip/twilio/status      — Call status callbacks
POST /v1/sip/twilio/dtmf        — DTMF gather results
POST /v1/sip/twilio/recording   — Recording status
WS   /v1/sip/twilio/media-stream — Twilio Media Stream WebSocket
```

### Inbound call flow

1. Twilio sends POST to `/v1/sip/twilio/voice` with `CallSid`, `From`, `To`
2. Handler looks up `sip_routes` table — match `To` number → `agent_id`
3. Returns TwiML: `<Connect><Stream url="wss://host/v1/sip/twilio/media-stream?call_sid=..." /></Connect>`
4. Twilio opens WebSocket → handler creates `ExecutionSession` (same as ws_handler)
5. Audio flows: Twilio → mulaw decode → PCM → `RouteAudioChunk()` → STT → LLM → TTS → PCM → mulaw encode → Twilio
6. Session variables populated with `caller_id`, `called_number`, `call_sid`

### AudioSource bridge

**Shared session loop**: Extract the core session loop from `ws_handler.go` into a reusable function:

```go
func runSessionLoop(ctx context.Context, session *ExecutionSession, audio AudioSource, engine *graphExecutionEngine) error
```

Both `ws_handler.go` and `sip_handler.go` call this — ws_handler wraps the WebSocket as an AudioSource, sip_handler wraps the Twilio/Asterisk stream as an AudioSource.

### Direct SIP (Asterisk ARI)

For Asterisk, a separate webhook listener:
```
POST /v1/sip/ari/stasis-start   — ARI StasisStart event (call arrives)
WS   /v1/sip/ari/events         — ARI event WebSocket
```

Audio routed via AudioSocket (TCP connection between Asterisk and agent-engine).

### SIPREC Receiver

**Create**: `services/agent-engine/internal/handler/siprec_handler.go`

SIPREC (RFC 7865/7866) allows enterprise SBCs (Session Border Controllers) to fork call media to a recording server. UnifiedVoice acts as the SRS (Session Recording Server).

**SIP listener** (UDP/TCP/TLS on configurable port, default 5060):
- Receives INVITE with `Require: siprec` header from SBC
- Parses RS (Recording Session) metadata XML — extracts participant URIs, labels, call direction
- Accepts media streams via SDP — typically two RTP streams (caller + callee)
- Responds with 200 OK + SDP answer

**Recording flow**:
1. SBC sends SIPREC INVITE → handler parses metadata + SDP
2. Match `To` URI or metadata to tenant via `sip_routes` table
3. Create `SIPRecSession` — open two RTP receivers (caller + callee audio)
4. Fork audio: write both streams to storage (MinIO) as separate channels or mixed WAV
5. Optionally feed audio into STT pipeline for real-time transcription
6. On BYE from SBC → finalize recording, update `call_recordings` table

**Endpoints** (REST, for managing SIPREC sessions):
```
GET  /v1/siprec/sessions           — list active recording sessions
GET  /v1/siprec/sessions/:id       — get session details
POST /v1/siprec/sessions/:id/stop  — stop recording (sends BYE to SBC)
GET  /v1/siprec/recordings         — list completed recordings
GET  /v1/siprec/recordings/:id     — get recording metadata + download URL
```

**SIP stack**: Use `github.com/emiago/sipgo` for SIP protocol handling (lightweight Go SIP library) or `github.com/pion/sdp` for SDP parsing + `github.com/pion/rtp` for RTP media reception.

**Storage**: Recordings stored in MinIO under `recordings/{tenant_id}/{call_id}/` with metadata JSON sidecar. Two formats:
- Dual-channel WAV (caller L, callee R) for quality review
- Mixed mono WAV for STT processing

---

## Milestone 5: Database Migration

**Create**: `migrations/agent-engine/006_sip_routes.up.sql`

```sql
CREATE TABLE sip_routes (
    id              VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    credential_id   VARCHAR(26) NOT NULL REFERENCES credentials(id),
    agent_id        VARCHAR(26) NOT NULL REFERENCES agents(id),
    phone_number    VARCHAR(20) NOT NULL,
    description     TEXT,
    active          BOOLEAN NOT NULL DEFAULT true,
    max_concurrent  INT DEFAULT 10,
    created_by      VARCHAR(64) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(phone_number)
);
CREATE INDEX idx_sip_routes_tenant ON sip_routes(tenant_id);
CREATE INDEX idx_sip_routes_phone ON sip_routes(phone_number);
CREATE TRIGGER update_sip_routes_updated_at BEFORE UPDATE ON sip_routes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE call_recordings (
    id              VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    call_sid        VARCHAR(64) NOT NULL,
    agent_id        VARCHAR(26),
    source          VARCHAR(20) NOT NULL DEFAULT 'provider', -- provider | siprec | local
    caller_uri      TEXT,
    callee_uri      TEXT,
    recording_url   TEXT,
    duration_s      INT DEFAULT 0,
    storage_path    TEXT,
    channels        INT DEFAULT 1,        -- 1=mono mixed, 2=dual-channel
    sample_rate     INT DEFAULT 8000,
    metadata        JSONB DEFAULT '{}',   -- SIPREC RS metadata, caller info, etc.
    status          VARCHAR(20) NOT NULL DEFAULT 'recording', -- recording | completed | failed
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);
CREATE INDEX idx_call_recordings_tenant ON call_recordings(tenant_id);
CREATE INDEX idx_call_recordings_call ON call_recordings(call_sid);
CREATE INDEX idx_call_recordings_source ON call_recordings(source);
CREATE INDEX idx_call_recordings_status ON call_recordings(status);
```

Down migration drops both tables.

### Repository

**Create**: `services/agent-engine/internal/repository/sip_route_repo.go`

```go
type SIPRouteRepo interface {
    Create(ctx context.Context, r *domain.SIPRoute) error
    GetByID(ctx context.Context, tenantID, id string) (*domain.SIPRoute, error)
    GetByPhoneNumber(ctx context.Context, phoneNumber string) (*domain.SIPRoute, error)
    List(ctx context.Context, tenantID string) ([]domain.SIPRoute, error)
    Update(ctx context.Context, r *domain.SIPRoute) error
    Delete(ctx context.Context, tenantID, id string) error
}
```

### Domain models

Add to `models.go`:
```go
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
```

---

## Milestone 6: SIP Route Management API

### Service

**Create**: `services/agent-engine/internal/service/sip_service.go`

```go
type SIPService interface {
    CreateRoute(ctx context.Context, tenantID, userID string, req CreateRouteRequest) (*domain.SIPRoute, error)
    ListRoutes(ctx context.Context, tenantID string) ([]domain.SIPRoute, error)
    UpdateRoute(ctx context.Context, tenantID, routeID string, req UpdateRouteRequest) (*domain.SIPRoute, error)
    DeleteRoute(ctx context.Context, tenantID, routeID string) error
    // Provisioning
    ProvisionNumber(ctx context.Context, tenantID, credentialID, phoneNumber string) error
    ListAvailableNumbers(ctx context.Context, tenantID, credentialID, areaCode string) ([]AvailableNumber, error)
}
```

### Handler

**Create**: `services/agent-engine/internal/handler/sip_route_handler.go`

Routes under `/v1/sip` (with JWT auth):
```
POST   /v1/sip/routes                — create route (phone → agent mapping)
GET    /v1/sip/routes                — list routes
PUT    /v1/sip/routes/:id            — update route
DELETE /v1/sip/routes/:id            — delete route
GET    /v1/sip/numbers/available     — list available phone numbers
POST   /v1/sip/numbers/provision     — provision a number from provider
```

### Wire up in main.go

Construct `SIPRouteRepo`, `SIPService`, `SIPRouteHandler`, `SIPCallHandler`. Register routes.

---

## Milestone 7: Frontend — Canvas Nodes

### Node type additions

Add to `web/src/lib/api/types.ts`:
```typescript
export type NodeType = ... | "sipGateway" | "dtmf" | "callTransfer" | "callControl" | "outboundDial" | "conference";
```

### Node palette

Add to `web/src/components/agents/canvas/node-palette.tsx` — new "Telephony" category:
```typescript
{
  category: "Telephony",
  items: [
    { type: "sipGateway", label: "SIP Gateway", icon: Phone },
    { type: "dtmf", label: "DTMF Input", icon: Hash },
    { type: "callTransfer", label: "Transfer", icon: PhoneForwarded },
    { type: "callControl", label: "Call Control", icon: PhoneOff },
    { type: "outboundDial", label: "Outbound Dial", icon: PhoneOutgoing },
    { type: "conference", label: "Conference", icon: Users },
  ],
}
```

### Config panels

Create 6 config components in `web/src/components/agents/canvas/configs/`:

- **`sip-gateway-config.tsx`**: Phone number input, welcome message, max duration, recording toggle, caller ID mode
- **`dtmf-config.tsx`**: Max digits, timeout, finish key, prompt text, variable name
- **`call-transfer-config.tsx`**: Mode select (blind/attended/queue), target number, caller ID, ring timeout, announcement
- **`call-control-config.tsx`**: Action select (hold/resume/mute/unmute/hangup), hold music URL
- **`outbound-dial-config.tsx`**: Caller ID, dial timeout, retries, machine detection toggle
- **`conference-config.tsx`**: Max participants, mute on join, record toggle

All use existing `ConfigInput`, `ConfigSelect` from `shared.tsx`. Credential auto-resolved (no picker shown).

### Node config panel

Add cases to `web/src/components/agents/canvas/node-config-panel.tsx`:
```typescript
case "sipGateway": return <SIPGatewayConfig config={config} onChange={handleConfigChange} />;
case "dtmf": return <DTMFConfig config={config} onChange={handleConfigChange} />;
// ... etc
```

Add labels to `nodeTypeLabels` map.

### SIP Route Management UI

**Create**: `web/src/app/(portal)/agents/[id]/telephony/page.tsx`

Or add a "Telephony" tab on the agent detail page:
- List SIP routes for this agent
- Add/remove phone number mappings
- Show call status (active calls count)
- Provision new numbers from provider

**Create**: `web/src/hooks/use-sip.ts` — TanStack Query hooks:
- `useSIPRoutes(agentId)`
- `useCreateSIPRoute()`, `useDeleteSIPRoute()` mutations
- `useAvailableNumbers(credentialId, areaCode)`
- `useProvisionNumber()` mutation

**Create**: `web/src/lib/api/sip.ts` — Axios calls

### Frontend proxy

`web/next.config.ts`: add rewrite for `/api/sip/:path*` → `agent-engine:8097/v1/sip/:path*`

---

## Milestone 8: Refactor WSHandler for Shared Session Loop

Extract common session execution logic from `ws_handler.go` so both WebSocket and SIP call handlers share it.

### Shared types

**Create**: `services/agent-engine/internal/service/session.go`

```go
type AudioTransport interface {
    ReadAudio() <-chan []byte
    WriteAudio(data []byte) error
    SendJSON(msg interface{}) error
    Close() error
}
```

### Refactor

- Extract `ws_handler.go` session loop into `runAgentSession(ctx, engine, session, transport AudioTransport)`
- `ws_handler.go` wraps `*websocket.Conn` as `AudioTransport`
- `sip_handler.go` wraps `AudioSource` (from TelephonyProvider) as `AudioTransport`
- Both call `runAgentSession()` — single code path for STT → LLM → TTS → audio output

---

## Milestone 9: Testing

### Unit tests
- `telephony_twilio_test.go`: Mock HTTP for TwiML generation, media stream codec conversion
- `sip_route_repo_test.go`: CRUD operations
- `graph_engine_test.go`: Add test for telephony node compilation + tool dispatch

### Integration test
- `tests/e2e/sip_test.go`:
  1. Create telephony credential (type=telephony, provider=twilio)
  2. Create SIP route mapping phone number → agent
  3. Simulate inbound webhook → verify TwiML response
  4. Verify agent session created with call metadata
  5. Test DTMF collection, call transfer, call control via tool dispatch

---

## Files Summary

| Action | File |
|--------|------|
| Modify | `services/agent-engine/internal/domain/models.go` — `CredTypeTelephony`, `SIPRoute` |
| Modify | `services/agent-engine/internal/domain/graph.go` — 6 new node types + config structs |
| Create | `services/agent-engine/internal/provider/telephony.go` — interfaces |
| Create | `services/agent-engine/internal/provider/telephony_twilio.go` |
| Create | `services/agent-engine/internal/provider/telephony_asterisk.go` |
| Modify | `services/agent-engine/internal/provider/factory.go` — `CreateTelephonyProvider` |
| Modify | `services/agent-engine/internal/service/graph_engine.go` — node compilation + tool dispatch |
| Create | `services/agent-engine/internal/service/session.go` — shared session loop |
| Create | `services/agent-engine/internal/service/sip_service.go` |
| Create | `services/agent-engine/internal/handler/sip_handler.go` — webhooks + media stream |
| Create | `services/agent-engine/internal/handler/siprec_handler.go` — SIPREC SRS receiver |
| Create | `services/agent-engine/internal/handler/sip_route_handler.go` — route CRUD |
| Create | `services/agent-engine/internal/repository/sip_route_repo.go` |
| Modify | `services/agent-engine/cmd/server/main.go` — wire repos + services + handlers |
| Create | `migrations/agent-engine/006_sip_routes.up.sql` |
| Create | `migrations/agent-engine/006_sip_routes.down.sql` |
| Modify | `web/src/lib/api/types.ts` — 6 new node types |
| Modify | `web/src/components/agents/canvas/node-palette.tsx` — Telephony category |
| Modify | `web/src/components/agents/canvas/node-config-panel.tsx` — 6 new config cases |
| Create | `web/src/components/agents/canvas/configs/sip-gateway-config.tsx` |
| Create | `web/src/components/agents/canvas/configs/dtmf-config.tsx` |
| Create | `web/src/components/agents/canvas/configs/call-transfer-config.tsx` |
| Create | `web/src/components/agents/canvas/configs/call-control-config.tsx` |
| Create | `web/src/components/agents/canvas/configs/outbound-dial-config.tsx` |
| Create | `web/src/components/agents/canvas/configs/conference-config.tsx` |
| Create | `web/src/hooks/use-sip.ts` |
| Create | `web/src/lib/api/sip.ts` |
| Modify | `web/next.config.ts` — `/api/sip/*` rewrite |
| Modify | `services/agent-engine/internal/handler/ws_handler.go` — extract shared loop |

---

## Verification

1. `go build ./services/agent-engine/...` — compiles
2. `go test ./services/agent-engine/...` — unit tests pass
3. Create telephony credential (type=telephony, provider=twilio) via credentials UI
4. Create SIP route: map phone number → agent
5. Simulate Twilio inbound webhook → verify TwiML response starts media stream
6. Agent canvas: drag SIP Gateway + DTMF + Transfer nodes → save → verify graph compiles
7. Outbound dial tool: LLM invokes `outbound_dial` → verify call initiated via provider
8. DTMF: LLM invokes `dtmf_collect` → verify digits returned + stored in session variable
9. SIPREC: simulate SIPREC INVITE → verify session created, RTP received, recording stored in MinIO
10. SIPREC REST: list sessions, get recording metadata, verify download URL works
11. `make kind-deploy && make kind-test` — E2E tests pass
