# SIP Calling Nodes -- High-Level Design (HLD) Document

## UnifiedVoice -- Real-Time Telephony Integration

**Status:** Planned
**Date:** 2026-07-01
**Version:** 1.0
**Depends On:** [SIP Calling Requirements](./SIP-CALLING-REQUIREMENTS.md), [Agent Node HLD](./AGENT-NODE-HLD.md)

---

## Table of Contents

1. Complete Data Flow Diagrams
2. Database Schema
3. Component Architecture

---

# 1. Complete Data Flow Diagram

This section maps the full lifecycle of SIP calling in UnifiedVoice, from inbound/outbound calls through real-time audio processing, DTMF handling, transfers, conferencing, and SIPREC recording.

## 1.1 System Context -- Telephony in the Platform

```
                         EXTERNAL ACTORS
  +------------------+  +-----------------+  +------------------+
  | Phone Network    |  | SIP Trunk/      |  | Direct SIP       |
  | (PSTN)           |  | Twilio/VoIP     |  | Asterisk Server  |
  +--------+---------+  +--------+--------+  +--------+---------+
           |                     |                     |
           |    SIP INVITE       |    REST Webhook     | ARI StasisStart
           |                     |    Media Stream WS   | WebSocket URI
           |                     |                     |
  +--------+---------------------v---------------------v---------+
  |                  NGINX INGRESS + SIP LISTENER                |
  |  SIP:5060 (UDP)  <-- Port exposure for SIP trunks            |
  |  /v1/calling/*   <-- REST endpoints for Twilio webhooks      |
  +------+----------------------------------+--------------------+
         |                                  |
  +------v-------------------+     +-------v----------+
  | SIP Handler              |     | Twilio Handler   |
  | (INVITE, ACK, BYE, etc)  |     | (Webhooks)       |
  +------+-------------------+     +-------+----------+
         |                                  |
  +------+----------------------------------+----+
  |                                             |
  |    AGENT ENGINE + AUDIO BRIDGE              |
  |    (runAgentSession with SIP/Twilio         |
  |     AudioTransport abstraction)             |
  |                                             |
  |  +------------------+  +-----+         |    |
  |  | Audio Bridge     |  | Conf|         |    |
  |  | (RTP recv/send)  |  | Mux |         |    |
  |  +------------------+  +-----+         |    |
  +----+-------+----------+-------+---------+
       |       |          |       |
  +----v---+---v----+----v---+---v----+
  | STT    | LLM    | TTS    | Tools  |
  | Prov.  | Prov.  | Prov.  | Layer  |
  +--------+--------+--------+--------+
       |
       v
  +-----------+  +----------+  +---------+  +-----------+
  | Whisper   |  | OpenAI/  |  | OpenAI/ |  | RAGFlow   |
  | OpenAI    |  | Vertex   |  | Piper   |  | Instance  |
  | STT API   |  | LLM      |  | ElevenL |  | + MCP     |
  +-----------+  +----------+  +---------+  +-----------+

  SIPREC Recording Path (parallel):
  +----+
  |    | SIPREC INVITE from SBC
  |    v
  +---------+
  | SRS     |
  | Handler | --> RTP receive --> WAV write --> MinIO
  +---------+

  Shared Infrastructure (unchanged):
  +------------+  +--------+  +---------+  +---------+
  | PostgreSQL |  | Redis  |  | Kafka   |  | pkg/*   |
  | (agents,   |  |(session|  |(lifecycle| | (auth,  |
  | calls)     |  | state) |  | events) |  | config) |
  +------------+  +--------+  +---------+  +---------+
```

## 1.2 Inbound Call Flow -- Twilio

```
 Phone         Twilio              NGINX           Agent Engine
   |              |                  |                   |
   |-- CALL ----->|                  |                   |
   |              |                  |                   |
   |              |-- HTTP Webhook ->|                   |
   |              |   POST /v1/       |                   |
   |              |   calling/        |                   |
   |              |   inbound         |                   |
   |              |                  |-- Twilio Handler |
   |              |                  |   processInbound()|
   |              |                  |                   |
   |              |                  |-- Lookup route  |
   |              |                  |   (sip_routes)   |
   |              |                  |   phone -> agent |
   |              |                  |                   |
   |              |                  |   Load graph,    |
   |              |                  |   create session |
   |              |<-- TwiML --------|<-- Audio URL     |
   |              |   <Connect>      |   (media stream) |
   |              |                  |                   |
   |-- Stream audio over WebSocket ->|-- Media Stream WS|
   |   (mulaw codec, 8kHz)           |                   |
   |                                 |-- Audio bridge  |
   |                                 |-- STT stream    |
   |                                 |-- LLM decision  |
   |                                 |-- TTS stream    |
   |                                 |                   |
   |<-- Audio back (mulaw, 8kHz) ----<-- TTS encoded   |
   |                                 |                   |
   |   [Conversation turns...]                          |
   |                                 |                   |
   |-- User hangs up                 |                   |
   |                                 |-- End session    |
   |                                 |   flush to DB    |
```

## 1.3 Inbound Call Flow -- Direct SIP/Asterisk

```
 Phone         SIP Trunk           NGINX           Agent Engine (ARI)
   |              |                  |                   |
   |-- INVITE --->|                  |                   |
   |   SIP/2.0    |                  |                   |
   |              |-- ARI Webhook -->|                   |
   |              |   POST /v1/      |                   |
   |              |   calling/       |                   |
   |              |   sip/events     |                   |
   |              |                  |-- SIP Handler   |
   |              |                  |   processEvent()  |
   |              |                  |                   |
   |              |                  |-- Extract URI   |
   |              |                  |   (sip:...)      |
   |              |                  |   Lookup route   |
   |              |                  |                   |
   |              |                  |-- Create session |
   |              |                  |   Load graph     |
   |              |                  |                   |
   |<-- 100 Trying ---|<-------- (ACK from PBX)         |
   |                                                     |
   |              |-- ARI: Enter                        |
   |              |   Stasis Appl. ->|                   |
   |              |                  |-- AudioSocket    |
   |              |<-- 200 OK -------|   connect (WebS) |
   |              |   (with URI)     |                   |
   |              |                  |                   |
   |<-- Establish                    |-- Audio bridge  |
   |    RTP stream ->|                |   Stasis ch.    |
   |              |-- Forward RTP --+->|                   |
   |              |   via bridge     |  STT stream      |
   |              |                  |  LLM decision    |
   |              |                  |  TTS stream      |
   |<-- RTP audio back <--bridge ---|<--                |
   |   (negotiated codec)            |                   |
   |                                 |                   |
   |   [Conversation turns...]       |                   |
   |                                 |                   |
   |-- BYE ----->|                   |                   |
   |              |                  |-- End session    |
   |<-- 200 OK ---|                  |   flush to DB    |
```

## 1.4 Outbound Call Flow

```
 LLM            Graph Engine       TelephonyProvider  Twilio/SIP
   |                 |                  |                 |
   |-- tool call:    |                  |                 |
   |   {name:        |                  |                 |
   |    "make_call"  |                  |                 |
   |    args: {      |                  |                 |
   |     to: "+1..." |                  |                 |
   |    }}           |                  |                 |
   |                 |                  |                 |
   |                 |-- dispatch ------+--+               |
   |                 |   tool call      |  | Determine    |
   |                 |                  |  | provider     |
   |                 |                  |  | from config  |
   |                 |                  |  |              |
   |<-- tool result :|-- makeCall() ---->|  Twilio:       |
   |   {call_id:     |   (creates new    |  POST /Calls   |
   |    "ACxxxxxx",  |    session)       |  <To>, <From>  |
   |    status:      |                  |                 |
   |    "ringing"}   |                  |-- INVITE ------->
   |                 |                  |   (SIP trunk)   |
   |                 |                  |                 |
   |                 |                  |                 |
   |                 |   [Waiting for callee to answer]   |
   |                 |                  |                 |
   |<-- tool result :|<-- onCallAnswer() |<-- 200 OK ----|
   |   {call_id,     |   (event)        |                 |
   |    status:      |                  |-- Establish    |
   |    "answered"}  |                  |   audio bridge  |
   |                 |                  |                 |
   |                 |-- Audio bridge  |                 |
   |                 |   established    |                 |
   |                 |                  |                 |
   |   [LLM speaks via agent]           |                 |
   |                 |-- TTS + RTP --->+-->              |
   |                 |                  |                 |
   |<-- User speech via audio bridge    |                 |
   |                 |<-- STT stream --|                 |
```

## 1.5 DTMF Collection Flow

```
 LLM            Graph Engine       TelephonyProvider
   |                 |                  |
   |-- tool call:    |                  |
   |   {name:        |                  |
   |    "collect_    |                  |
   |     dtmf"       |                  |
   |    args: {      |                  |
   |     prompt:     |                  |
   |     "Press 1.." |                  |
   |     timeout: 10 |                  |
   |    }}           |                  |
   |                 |                  |
   |                 |-- dispatch ------+--+
   |                 |   tool call      |  | Get TTS prov|
   |                 |                  |  | Play prompt |
   |                 |                  |  |
   |                 |-- Synthesize  -->|  (TTS stream) |
   |                 |   (prompt text)  |                 |
   |                 |                  |                 |
   |                 |<-- audio chunks -|                 |
   |                 |                  |-- Send TTS RTP |
   |                 |                  |   to call      |
   |                 |                  |                 |
   |                 |-- collectDTMF() ->|-- Twilio:      |
   |                 |   (provider-      |   /Calls/:id/  |
   |                 |    native method) |   Events?      |
   |                 |                  |                 |
   |                 |   [Waiting for   |   [RTP/media   |
   |                 |    digit input]  |    listening]   |
   |                 |                  |                 |
   |                 |<-- onDTMFReceived |<-- dtmf event  |
   |                 |   (callback)     |   digit="3"    |
   |                 |                  |                 |
   |<-- tool result :|                  |                 |
   |   {digits:      |                  |                 |
   |    "3"}         |                  |                 |
```

## 1.6 Call Transfer Flow

```
 Agent           Graph Engine       TelephonyProvider  Twilio/SIP
   |                 |                  |                 |
   |   [Executing    |                  |                 |
   |    transfer     |                  |                 |
   |    node]        |                  |                 |
   |                 |                  |                 |
   |                 |-- transfer() --->|-- REFER         |
   |                 |   (to: number,   |   (or Twilio    |
   |                 |    attended:F)   |    .modifyCall) |
   |                 |                  |                 |
   |                 |                  |-- INVITE ----->
   |                 |                  |   (transfer to) |
   |                 |                  |                 |
   |                 |                  |                 |
   |                 |   [Callee answers|                 |
   |                 |    transfer dest]|                 |
   |                 |                  |                 |
   |                 |<-- onTransferred  |<-- 200 OK ----|
   |                 |   (callback)     |                 |
   |                 |                  |-- BYE -------->|
   |                 |                  |   (orig call)  |
   |                 |-- End session ---+                 |
   |                 |                  |                 |
   |                 |   [Agent exits   |                 |
   |                 |    call]         |                 |
```

## 1.7 Conference Bridge Flow

```
 Graph Engine       TelephonyProvider  (Twilio Conf)
   |                  |
   |-- createConf(  ->| POST /Calls
   |    conf_name:    | with
   |    "sales_team") | <Dial>
   |                  |   <Conference>
   |                  |
   |<-- conf_id ------|
   |
   |-- addToConf(  -->| Add participant 1
   |    conf_id,      | (SIP REFER or reinvite)
   |    participant:  |
   |    "call_id_1")  |
   |                  |
   |-- addToConf(  -->| Add participant 2
   |    conf_id,      |
   |    participant:  |
   |    "call_id_2")  |
   |                  |
   |   [3-way conf: Agent + P1 + P2]
   |                  | (mixed audio)
   |                  |
   |-- removeFromConf | Remove participant 1
   |    (participant) |
   |                  |
   |-- holdParticipant|-- Send hold music
   |    (on music)    |
```

## 1.8 SIPREC Recording Flow

```
 SBC              SRS Handler          RTP Receiver       Storage
  |                    |                     |                |
  |-- SIPREC INVITE -->|                     |                |
  |   (SDP w/ tag)     |                     |                |
  |                    |-- 200 OK ---------->|                |
  |                    |   (SDP response)    |                |
  |<-- ACK ------------|                     |                |
  |                    |                     |                |
  |-- RTP stream 1 --->|                     |-- recv ------->|
  |   (caller audio)   |                     |   stream 1     |
  |                    |                     |                |
  |-- RTP stream 2 --->|                     |-- recv ------->|
  |   (callee audio)   |                     |   stream 2     |
  |                    |                     |                |
  |   [Call continues] |                     |                |
  |                    |                     |-- mux streams  |
  |                    |                     |   into stereo  |
  |                    |                     |   WAV (16-bit, |
  |                    |                     |   48kHz)       |
  |                    |                     |                |
  |-- BYE ------------>|                     |-- flush ------>|
  |                    |-- 200 OK ---------->|   to MinIO     |
  |                    |                     |                |
  |                    |                     |-- return URL  |
  |                    |                     |   (storage_key)|
```

## 1.9 Audio Codec Pipeline

```
 INBOUND FROM TWILIO                    OUTBOUND TO TWILIO
 (Media Stream WebSocket)               (Media Stream WebSocket)
 
 Twilio sends mulaw                    Agent sends TTS
 (8kHz, 8-bit)                        PCM (16-bit, 16kHz)
 
   |                                      |
   v                                      v
 
 Receive mulaw chunk                  Buffer PCM chunks
 from WS frame                        (up to 160 samples)
   |                                      |
   v                                      v
 
 Decode mulaw -> PCM                  Downsample/resample
 16-bit, 16kHz                        16kHz -> 8kHz
   |                                      |
   v                                      v
 
 Pass to STT pipeline                  Encode PCM -> mulaw
 (per audio chunk)                      (8-bit per sample)
                                         |
                                         v
                                       Send mulaw chunk
                                       in WS frame


 INBOUND FROM DIRECT SIP               OUTBOUND TO DIRECT SIP
 (RTP, negotiated codec)               (RTP, negotiated codec)
 
 SIP INVITE includes codec            Reverse: decode TTS,
 negotiation (ulaw, alaw, opus)       encode to negotiated codec
   |                                      |
   v                                      v
 
 RTP payload decode                    Resample TTS PCM
 (codec-specific)                      to SIP sample rate
   |                                      |
   v                                      v
 
 Convert to common format             Encode to SDP codec
 (PCM 16-bit, sample rate)            
   |                                      |
   v                                      v
 
 STT pipeline                          RTP payload send
 (consistent format)
```

## 1.10 Call Latency Budget

```
 INBOUND CALL SETUP (target: <2000ms)
 ====================================

 Event                                Duration    Cumulative
 -----                                --------    ----------
 Twilio webhook HTTP delivery         ~200ms      200ms
 Route lookup (sip_routes query)      ~5ms        205ms
 Graph load (Redis cache or DB)       ~50ms       255ms
 Session creation + DB insert         ~20ms       275ms
 Audio bridge initialization          ~50ms       325ms
 Provider pre-warming (STT/LLM/TTS)  ~300ms      625ms
 TwiML response back to Twilio        ~10ms       635ms
 Twilio Media Stream WebSocket        ~400ms      1035ms
 (connection establishment)
 Agent greeting TTS generation        ~200ms      1235ms
 First TTS audio chunk delivery       ~5ms        1240ms
                                                  ---------
                                      TOTAL:      ~1240ms


 OUTBOUND CALL SETUP (target: <3000ms)
 ======================================

 Event                                Duration    Cumulative
 -----                                --------    ----------
 Tool call dispatch (makeCall)        ~10ms       10ms
 Graph engine -> TelephonyProvider    ~5ms        15ms
 Twilio API request (POST /Calls)     ~300ms      315ms
 SIP INVITE -> SBC -> Callee          ~500ms      815ms
 (SIP routing + PBX processing)
 Callee answers (200 OK back)         ~300ms      1115ms
 Audio codec negotiation              ~100ms      1215ms
 Bridge establishment (RTP start)     ~200ms      1415ms
 Agent can speak (TTS ready)          ~200ms      1615ms
                                                  ---------
                                      TOTAL:      ~1615ms


 DTMF DETECTION LATENCY (target: <500ms)
 ========================================

 Event                                Duration    Cumulative
 -----                                --------    ----------
 LLM decision (send DTMF tool)        ~10ms       10ms
 TTS prompt generation                ~150ms      160ms
 Audio delivery to callee             ~200ms      360ms
 User presses digit                   ~0ms        360ms
 Twilio DTMF detection + webhook      ~100ms      460ms
 Agent engine receives digit callback ~20ms       480ms
                                                  ---------
                                      TOTAL:      ~480ms


 CALL TRANSFER LATENCY (target: <1500ms)
 ========================================

 Event                                Duration    Cumulative
 -----                                --------    ----------
 LLM tool call (transfer)             ~10ms       10ms
 Graph engine dispatches transfer     ~5ms        15ms
 TelephonyProvider sends REFER/mod    ~50ms       65ms
 SIP REFER -> SBC -> Transfer dest    ~400ms      465ms
 Transfer dest answers (200 OK)       ~300ms      765ms
 Bridge re-establishment (RTP)        ~100ms      865ms
 Agent session ends + cleanup         ~50ms       915ms
                                                  ---------
                                      TOTAL:      ~915ms
```

## 1.11 Shared Session Loop (WebSocket + SIP Audio Transport)

```
 runAgentSession(ctx, AudioTransport)
   |
   +-- AudioTransport interface:
   |   - SendAudio([]byte) error
   |   - ReceiveAudio() (<-chan []byte, error)
   |   - Close() error
   |   - IsActive() bool
   |
   +-- Implementations:
   |   - TwilioAudioTransport
   |     (WebSocket media stream, encode/decode mulaw)
   |   - AsteriskAudioTransport
   |     (RTP via AudioSocket, handle codec negotiation)
   |   - SIPRECAudioTransport
   |     (RTP for SIPREC, dual-channel recording)
   |
   +-- Graph execution loop:
   |   |
   |   +-- for each audio chunk received:
   |   |   |
   |   |   +-- Pass to STT provider
   |   |   +-- Accumulate transcript
   |   |   +-- Detect VAD endpoint
   |   |   +-- Send to LLM
   |   |   +-- Dispatch tools (makeCall, transfer, etc)
   |   |   +-- Get TTS
   |   |   +-- Send audio via AudioTransport.SendAudio()
   |   |
   |   +-- Handle control messages:
   |       - Call status events (answer, hangup)
   |       - DTMF received
   |       - Transfer complete
   |
   +-- Cleanup:
       - Call end (hang up via provider)
       - Close AudioTransport
       - Flush session to database
```

---

# 2. Database Schema

Database: `unifiedvoice_calling`

All tables follow established conventions: VARCHAR(26) ULIDs for primary keys, VARCHAR(64) for tenant_id, TIMESTAMPTZ for all timestamps, JSONB for complex nested data, and the shared `update_updated_at()` trigger function.

## 2.1 Full DDL

```sql
-- =============================================================
-- Database: unifiedvoice_calling
-- Migration: 001_create_calling_tables.up.sql
-- =============================================================

-- Shared trigger function (follows init-databases.sql pattern)
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


-- =============================================================
-- Table: sip_routes
-- Purpose: Phone number to agent mapping. Determines which
--          agent graph to execute when a call comes in.
-- =============================================================
CREATE TABLE IF NOT EXISTS sip_routes (
    route_id        VARCHAR(26) PRIMARY KEY,           -- ULID
    tenant_id       VARCHAR(64) NOT NULL,              -- tenant isolation
    phone_number    VARCHAR(20) NOT NULL,              -- E.164 format: +1234567890
    agent_id        VARCHAR(26) NOT NULL,              -- references agents table
    provider        VARCHAR(30) NOT NULL,              -- twilio | asterisk | direct_sip
    provider_config JSONB NOT NULL DEFAULT '{}',       -- provider-specific:
                    -- Twilio:
                    --   { "account_sid": "ACxx...",
                    --     "workspace_sid": "WSxx...",
                    --     "phone_number_sid": "PNxx..." }
                    -- Asterisk:
                    --   { "extension": "100",
                    --     "context": "from-external" }
                    -- Direct SIP:
                    --   { "sip_uri": "sip:100@pbx.example.com" }
    credential_id   VARCHAR(26),                       -- TelephonyProvider credentials
    max_concurrent  INTEGER NOT NULL DEFAULT 10,       -- concurrent calls allowed
    active          BOOLEAN NOT NULL DEFAULT true,
    created_by      VARCHAR(26) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_sip_routes_tenant_phone 
    ON sip_routes(tenant_id, phone_number);
CREATE INDEX idx_sip_routes_tenant ON sip_routes(tenant_id);
CREATE INDEX idx_sip_routes_agent ON sip_routes(agent_id);
CREATE INDEX idx_sip_routes_active ON sip_routes(active);

CREATE TRIGGER trg_sip_routes_updated_at
    BEFORE UPDATE ON sip_routes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();


-- =============================================================
-- Table: call_recordings
-- Purpose: Metadata for recorded calls (SIPREC, local WAV, etc.)
-- =============================================================
CREATE TABLE IF NOT EXISTS call_recordings (
    recording_id    VARCHAR(26) PRIMARY KEY,           -- ULID
    session_id      VARCHAR(26) NOT NULL,              -- agent_sessions.session_id
    tenant_id       VARCHAR(64) NOT NULL,
    route_id        VARCHAR(26),                       -- sip_routes.route_id
    call_sid        VARCHAR(50),                       -- Twilio call SID or SIP ID
    direction       VARCHAR(10) NOT NULL,              -- inbound | outbound
    caller_uri      VARCHAR(200),                      -- E.164 or SIP URI
    callee_uri      VARCHAR(200),
    source          VARCHAR(20) NOT NULL,              -- provider | siprec | local
                    -- provider: recording from Twilio/SIP provider
                    -- siprec: dual-channel SIP recording
                    -- local: agent engine local WAV
    channels        INTEGER NOT NULL DEFAULT 1,        -- 1 = mono, 2 = stereo (SIPREC)
    sample_rate     INTEGER NOT NULL DEFAULT 16000,    -- 8000, 16000, 48000
    codec           VARCHAR(20),                       -- ulaw, alaw, opus, pcm
    duration_seconds INTEGER,                          -- total call duration
    storage_path    TEXT,                              -- s3://bucket/path/call_*.wav
    file_size_bytes BIGINT,                            -- for billing/quota
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
                    -- pending | recording | completed | failed
    error_message   TEXT,
    metadata        JSONB DEFAULT '{}',                -- provider-specific metadata:
                    -- { "recording_url": "...",
                    --   "transcription_status": "pending" }
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_recordings_session ON call_recordings(session_id);
CREATE INDEX idx_recordings_tenant ON call_recordings(tenant_id);
CREATE INDEX idx_recordings_route ON call_recordings(route_id);
CREATE INDEX idx_recordings_status ON call_recordings(status);
CREATE INDEX idx_recordings_created ON call_recordings(created_at DESC);


-- =============================================================
-- Table: call_transfers
-- Purpose: Track call transfer events (blind and attended).
-- =============================================================
CREATE TABLE IF NOT EXISTS call_transfers (
    transfer_id     VARCHAR(26) PRIMARY KEY,           -- ULID
    session_id      VARCHAR(26) NOT NULL,              -- agent_sessions.session_id
    tenant_id       VARCHAR(64) NOT NULL,
    transfer_type   VARCHAR(20) NOT NULL,              -- blind | attended
    from_number     VARCHAR(20),                       -- caller
    to_number       VARCHAR(20) NOT NULL,              -- transfer destination
    transfer_status VARCHAR(20) NOT NULL DEFAULT 'initiated',
                    -- initiated | ringing | answered | failed
    failure_reason  VARCHAR(100),                      -- "timeout", "rejected", etc
    duration_seconds INTEGER,                          -- time to completion
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX idx_transfers_session ON call_transfers(session_id);
CREATE INDEX idx_transfers_tenant ON call_transfers(tenant_id);
CREATE INDEX idx_transfers_status ON call_transfers(transfer_status);


-- =============================================================
-- Table: call_dtmf_logs
-- Purpose: Track DTMF (digit) collection events.
-- =============================================================
CREATE TABLE IF NOT EXISTS call_dtmf_logs (
    dtmf_id         VARCHAR(26) PRIMARY KEY,           -- ULID
    session_id      VARCHAR(26) NOT NULL,
    tenant_id       VARCHAR(64) NOT NULL,
    digit_sequence  VARCHAR(50),                       -- collected digits "1234#"
    prompt_text     TEXT,                              -- what was played to user
    timeout_seconds INTEGER NOT NULL DEFAULT 10,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
                    -- pending | collected | timeout
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX idx_dtmf_session ON call_dtmf_logs(session_id);
CREATE INDEX idx_dtmf_tenant ON call_dtmf_logs(tenant_id);
```

## 2.2 Down Migration

```sql
-- =============================================================
-- Migration: 001_create_calling_tables.down.sql
-- =============================================================

DROP TABLE IF EXISTS call_dtmf_logs CASCADE;
DROP TABLE IF EXISTS call_transfers CASCADE;
DROP TABLE IF EXISTS call_recordings CASCADE;
DROP TABLE IF EXISTS sip_routes CASCADE;
```

## 2.3 Entity Relationship Summary

```
 sip_routes (N) ----< agent_sessions (1)
   |                  (inbound calls via routing)
   |
   +-- references: agents.agent_id
   +-- references: agent_credentials.credential_id (TelephonyProvider creds)
   |
   +----< call_recordings (N)
   |      (0 or more recordings per call)
   |
   +----< call_transfers (N)
   |      (0 or more transfers per session)
   |
   +----< call_dtmf_logs (N)
          (0 or more DTMF collections per session)
```

---

# 3. Component Architecture

## 3.1 Directory Structure

New service or integrated component under agent-engine:

```
services/agent-engine/
    internal/
        ...existing...
        calling/                         -- New calling package
            provider.go                  -- TelephonyProvider interface
            twilio_provider.go           -- Twilio implementation
            asterisk_provider.go         -- Asterisk ARI implementation
            sip_handler.go               -- SIP INVITE/BYE routing
            siprec_handler.go            -- SIPREC SRS receiver
            audio_transport.go           -- AudioTransport abstraction
            call_manager.go              -- Call state mgmt per session
    handler/
        calling_handler.go               -- HTTP routes for call operations
        sip_handler.go                   -- SIP endpoint (5060 listening)
        siprec_handler.go                -- SIPREC SRS REST handler
    repository/
        sip_route_repo.go                -- sip_routes CRUD
        recording_repo.go                -- call_recordings CRUD
        transfer_repo.go                 -- call_transfers CRUD
        dtmf_repo.go                     -- call_dtmf_logs CRUD
    domain/
        call_models.go                   -- Call, Transfer, Recording,
                                         -- DTMF domain types
```

## 3.2 TelephonyProvider Interface

```
 +-----------------------------------------------------------------+
 |                   TELEPHONY PROVIDER INTERFACE                  |
 |                                                                 |
 |  TelephonyProvider (interface)                                  |
 |  - GetType() string                  ("twilio" | "asterisk")    |
 |  - Initialize(ctx, config) error                               |
 |  - MakeCall(ctx, to, from) (*Call, error)                      |
 |  - AnswerCall(ctx, callID) error                               |
 |  - HangupCall(ctx, callID, reason) error                       |
 |  - TransferCall(ctx, callID, to, attended) error               |
 |  - CollectDTMF(ctx, callID, prompt, timeout) (string, error)   |
 |  - GetCallStatus(ctx, callID) (CallStatus, error)              |
 |  - GetAudioTransport(ctx, callID) (AudioTransport, error)      |
 |  - Close() error                                                |
 |                                                                 |
 |  AudioTransport (interface)                                     |
 |  - SendAudio([]byte) error                                      |
 |  - ReceiveAudio() (<-chan []byte, error)                        |
 |  - Close() error                                                |
 |  - IsActive() bool                                              |
 |                                                                 |
 |  Implementations:                                               |
 |  - TwilioProvider                                               |
 |    (Media Streams WebSocket, mulaw codec)                       |
 |  - AsteriskProvider                                             |
 |    (ARI REST API, AudioSocket WebSocket, RTP)                  |
 |  - SIPRECProvider                                               |
 |    (SIP listener, SDP parsing, RTP receiver)                    |
 +-----------------------------------------------------------------+
```

## 3.3 Twilio Provider Implementation

```
TwilioProvider
  - Holds Twilio account credentials
  - Maintains map of callID -> MediaStream WebSocket
  - On MakeCall: REST API POST /Calls with URL pointing to /v1/calling/twilio/callback
  - On AnswerCall: generate TwiML <Connect> response (Media Streams)
  - TwilioAudioTransport:
    - Connects WebSocket to media stream endpoint
    - Encodes outbound PCM 16-bit 16kHz -> mulaw 8-bit 8kHz
    - Decodes inbound mulaw -> PCM
    - Handles WebSocket frames
```

## 3.4 Asterisk Provider Implementation

```
AsteriskProvider
  - Holds ARI credentials (host:port, username, password)
  - Implements ARI application StasisStart handler
  - On StasisStart: creates bridge, adds channel
  - AudioSocket: WebSocket connection for audio
  - Handles SDP codec negotiation (ulaw, alaw, opus)
  - Codec conversion: common PCM format for STT/TTS
  - Methods:
    - handleStasisStart(channel, event) -> bridge + audio
    - handleDTMFReceived(channel, event) -> callback to GraphEngine
    - handleChannelHangup(channel, event) -> cleanup
```

## 3.5 SIPREC SRS Implementation

```
SIPRECSRSHandler
  - Listens on SIP port (5060 UDP)
  - Parses SIPREC INVITE (via SIPS-specific handling)
  - Responds with 200 OK (SDP for dual RTP streams)
  - RTPReceiver:
    - Receives 2 RTP streams (caller, callee)
    - Decodes RTP payload (ulaw, alaw, opus based on SDP)
    - Muxes into stereo WAV (left=caller, right=callee)
    - Writes to temporary file
  - On BYE: flushes WAV to MinIO, updates call_recordings
  - Returns recording URL in callback to orchestrator
```

## 3.6 AudioTransport Abstraction

```
AudioTransport interface
  - SendAudio(ctx, chunk []byte) error
  - ReceiveAudio() (<-chan []byte, error)
  - Close() error
  - IsActive() bool

Implementations:
  1. TwilioAudioTransport
     - WebSocket connection to Twilio Media Streams
     - Manages mulaw <-> PCM conversion
     - Handles WebSocket frame framing

  2. AsteriskAudioTransport
     - AudioSocket WebSocket + RTP bridge
     - Handles codec negotiation
     - Converts between PCM and negotiated codec

  3. SIPRECAudioTransport
     - RTP receiver (dual-channel for SIPREC)
     - Converts RTP payloads to PCM
     - Muxes stereo WAV

Shared by runAgentSession:
  - No need to know whether Twilio/Asterisk/SIP
  - Treats all as generic audio in/out
  - Codec handling encapsulated
```

## 3.7 HTTP Routes -- Calling Handler

```
Handler: CallingHandler
  - RegisterRoutes(router, jwtValidator, rateLimiter)

Routes:

  POST /v1/calling/routes
    - Create sip_route (phone -> agent)
    - Body: {phone_number, agent_id, provider, provider_config, credential_id}
    - Returns: route_id

  GET /v1/calling/routes
    - List sip_routes for tenant
    - Query: ?agent_id=..., ?active=true
    - Returns: []SIPRoute, pagination

  GET /v1/calling/routes/:route_id
    - Get single route

  PUT /v1/calling/routes/:route_id
    - Update route (enable/disable, change agent, etc)

  DELETE /v1/calling/routes/:route_id
    - Delete route

  POST /v1/calling/make-call
    - Outbound call initiation (from graph tool call)
    - Body: {to, from, agent_id, provider}
    - Returns: {call_id, status}

  POST /v1/calling/calls/:call_id/dtmf
    - Collect DTMF (from graph tool call)
    - Body: {prompt_text, timeout}
    - Returns: {digits}

  POST /v1/calling/calls/:call_id/transfer
    - Transfer call (from graph tool call)
    - Body: {to, attended}
    - Returns: {transfer_id, status}

  GET /v1/calling/recordings
    - List recordings for tenant
    - Query: ?session_id=..., ?status=completed
    - Returns: []CallRecording, pagination

  GET /v1/calling/recordings/:recording_id
    - Get recording metadata + download URL
```

## 3.8 HTTP Routes -- SIP Handler (Webhooks)

```
Handler: SIPHandler

Routes for Twilio webhook callbacks:

  POST /v1/calling/twilio/callback
    - Twilio sends inbound call webhook
    - Extract phone_number from request
    - Lookup sip_route
    - Load agent graph
    - Create session
    - Return TwiML <Connect> + media stream URL

  POST /v1/calling/twilio/events
    - Twilio sends status events (answer, hangup, DTMF, etc)
    - Route to appropriate handler (onAnswer, onHangup, etc)

Routes for Asterisk ARI callbacks:

  POST /v1/calling/asterisk/events
    - StasisStart: new incoming call
    - StasisEnd: call terminated
    - ChannelDtmfReceived: digit collected
    - Route to AsteriskProvider handlers
```

## 3.9 HTTP Routes -- SIPREC Handler

```
Handler: SIPRECHandler

Routes:

  SIP INVITE (native SIP protocol)
    - Listen on port 5060 UDP
    - Handle SIPREC INVITE
    - Parse SDP (2 RTP streams)
    - Respond 200 OK
    - Start RTP receivers

  SIP BYE (native SIP protocol)
    - End recording session
    - Flush WAV to MinIO
    - Update call_recordings status
    - Return 200 OK

  (Optional) POST /v1/calling/siprec/recordings/:recording_id
    - REST endpoint to query SIPREC recording status
    - Returns: {status, file_size, storage_path}
```

## 3.10 Frontend Nodes -- Telephony Palette

Six new node types for the agent canvas:

```
1. Make Call Node
   - Tool node: dispatches makeCall() to TelephonyProvider
   - Config:
     - to_number: phone number or variable
     - from_number: caller ID
     - provider: twilio | asterisk
   - Output port: onAnswered (call answered), onFailed (no answer)

2. Collect DTMF Node
   - Tool node: dispatches collectDTMF() to TelephonyProvider
   - Config:
     - prompt_text: what to play to user
     - timeout_seconds: wait duration
     - max_digits: stop after N digits
   - Output: onDigitsCollected, onTimeout

3. Transfer Call Node
   - Tool node: dispatches transfer() to TelephonyProvider
   - Config:
     - to_number: transfer destination
     - attended: boolean (attended vs blind)
   - Output: onTransferred, onFailed

4. Conference Bridge Node
   - Tool node: creates/manages conference
   - Config:
     - conference_name: unique identifier
     - max_participants: limit
   - Output: onParticipantAdded, onParticipantRemoved

5. DTMF Menu Node
   - Composite: Collect DTMF -> Conditional branching
   - Config:
     - menu_prompt: "Press 1 for sales..."
     - menu_items: [{digit: "1", label: "sales"}]
   - Output edges: one per menu choice + timeout

6. Call Recording Status Node
   - Info node: queries call_recordings table
   - Config: display last recording URL, status
   - No output (informational)

All nodes added to "Telephony" category in node palette.
```

## 3.11 Graph Engine Extensions

CompiledGraph additions:

```go
// Tool call handling in dispatchToolCall():
case "make_call":
    // Extract args, call TelephonyProvider.MakeCall()
    // Wait for onAnswer event
    // Return {call_id, status} to LLM

case "collect_dtmf":
    // Extract prompt, timeout from args
    // Call TelephonyProvider.CollectDTMF()
    // Return {digits} to LLM

case "transfer_call":
    // Extract to_number, attended from args
    // Call TelephonyProvider.Transfer()
    // Wait for completion or timeout
    // Return {status} to LLM

// New session field:
type GraphExecutionContext struct {
    ...existing...
    CurrentCall *Call        // active call metadata
    CallManager CallManager  // handles call state
}

// LoadGraph additions:
// - Detect if graph has Telephony nodes
// - Initialize TelephonyProvider based on agent config
// - Inject provider into GraphExecutionContext
```

## 3.12 Infrastructure -- Kubernetes

```
deployments/k8s/base/services.yaml
  - Agent Engine Deployment: add port 5060 UDP for SIP listener
    ports:
      - name: http
        containerPort: 8097
      - name: sip
        containerPort: 5060
        protocol: UDP

deployments/k8s/ingress/ingress-calling.yaml
  - New file for SIP routing (may require separate ingress controller
    or network policy for UDP 5060)
  - For Twilio/Asterisk webhooks: standard HTTPS ingress
    /v1/calling/twilio/* -> agent-engine:8097
    /v1/calling/asterisk/* -> agent-engine:8097

deployments/k8s/base/configmaps.yaml
  - agent-engine-config: add sections:
    calling:
      sip_port: 5060
      twilio:
        enabled: true
        account_sid_env: TWILIO_ACCOUNT_SID
        auth_token_env: TWILIO_AUTH_TOKEN
        workspace_sid_env: TWILIO_WORKSPACE_SID
        webhook_base_url: https://api.example.com/v1/calling
      asterisk:
        enabled: true
        host: ari.example.com
        port: 8088
        username: ari_user
        password: ari_password
      siprec:
        enabled: true
        sip_port: 5060
```

## 3.13 Database Migrations

New migration file:

```
migrations/calling/
  001_create_calling_tables.up.sql
  001_create_calling_tables.down.sql
```

Database creation in `scripts/init-databases.sql`:

```sql
CREATE DATABASE unifiedvoice_calling;
```

## 3.14 Config Extension

agent-engine/config.yaml additions:

```yaml
calling:
  sip_port: 5060
  twilio:
    account_sid_env: TWILIO_ACCOUNT_SID
    auth_token_env: TWILIO_AUTH_TOKEN
    workspace_sid_env: TWILIO_WORKSPACE_SID
    webhook_base_url: https://api.example.com/v1/calling/twilio
  asterisk:
    enabled: true
    host: localhost
    port: 8088
    username: ari_user
    password: ari_password
  siprec:
    enabled: true
    sip_port: 5060
    rtp_port_range: "20000-20100"
```

## 3.15 Critical Reference Files

| File | Purpose |
|------|---------|
| `services/agent-engine/internal/calling/provider.go` | TelephonyProvider interface (parallel to provider layer) |
| `services/agent-engine/internal/calling/audio_transport.go` | AudioTransport abstraction (shared by Twilio/SIP/SIPREC) |
| `services/agent-engine/internal/service/graph_engine.go` | dispatchToolCall additions for telephony tools |
| `services/agent-engine/handler/sip_handler.go` | SIP INVITE/BYE routing + webhook handling |
| `services/agent-engine/handler/siprec_handler.go` | SIPREC SRS receiver (RTP + WAV writer) |
| `services/agent-engine/cmd/server/main.go` | Startup: initialize SIP listener on 5060 |
| `web/src/components/nodes/` | Add 6 new node components for telephony |
| `web/src/stores/agent-canvas-store.ts` | Support for Telephony node palette category |

---

## Implementation Sequencing

The work should proceed in this order of dependencies:

1. **Database and infrastructure**: Create calling database, migration files, update init-databases.sql, add K8s manifests for SIP port exposure. This unblocks all backend work.

2. **Domain models**: Define Call, Recording, Transfer, DTMF domain types in domain/call_models.go.

3. **Repository layer**: CallRepository, RecordingRepository, TransferRepository, DTMFRepository following postgres pattern.

4. **TelephonyProvider interface and audio transport abstraction**: Define TelephonyProvider and AudioTransport interfaces -- highest-risk architectural decision.

5. **Twilio provider implementation**: REST API client for call operations, Media Streams WebSocket handler, codec conversion (mulaw <-> PCM).

6. **Asterisk provider implementation**: ARI client, AudioSocket WebSocket, RTP handling, codec negotiation.

7. **SIPREC SRS implementation**: SIP listener, RTP receivers, WAV muxing, MinIO upload.

8. **SIP/Twilio webhook handlers**: CallingHandler and SIPHandler for inbound call routing, event callbacks.

9. **Graph engine extensions**: Integrate TelephonyProvider, add tool call dispatching for make_call, collect_dtmf, transfer_call.

10. **Frontend nodes and canvas palette**: Add 6 telephony node types, update node palette category.

11. **Calling handler HTTP routes**: CRUD for sip_routes, recording queries, call operations.

12. **Infrastructure updates**: K8s manifests for SIP port, config updates, Kafka topics if needed.

---
