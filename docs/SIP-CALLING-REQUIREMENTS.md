# SIP Calling Nodes — Requirements & Scoping Document

## UnifiedVoice — Enterprise Telephony Integration

**Status:** Planned  
**Date:** 2026-07-01  
**Version:** 1.0  
**Depends On:** [Advanced Agent Node Requirements](./AGENT-NODE-REQUIREMENTS.md)

> **Legend:** Priority — **P0** = must-have for initial release, **P1** = important but can follow, **P2** = future enhancement.

---

## 1. Executive Summary

UnifiedVoice agents today accept inbound voice via WebSocket (browser-based, developer-initiated), and audio is uni-directional or loopback-only. Enterprise customers — contact centers, IVR replacement, outbound call campaigns, emergency dispatch — require **real phone call support**: inbound calls over PSTN/SIP networks, DTMF input collection, call transfers, conference handling, and call recording for compliance.

**SIP Calling Nodes** extend the Agent Engine (`agent-engine`, port 8097) with a pluggable telephony abstraction layer. Instead of extending the existing WebSocket voice trigger, we introduce a **TelephonyProvider interface** supporting multiple backends:

1. **CPaaS (Twilio)**: Managed SIP, TwiML webhooks, media streams, REST APIs — minimal infrastructure
2. **Direct SIP (Asterisk/FreeSWITCH)**: Full control, on-premise, ESL/ARI bridges, SIPREC recording — operational complexity

The graph execution engine does not change. New **node types** (sipGateway, dtmf, callTransfer, outboundDial, conference) integrate via tool calls, respecting the same streaming architecture and turn latency budgets. SIPREC recording support enables dual-channel (agent-side + call-side) capture for QA/compliance.

This is not an extension of the agent WebSocket handler — it is a **new call routing and telephony control subsystem** that wraps the existing graph engine.

---

## 2. Architectural Decision: Pluggable TelephonyProvider

The SIP calling system must support both CPaaS (Twilio) and direct SIP (Asterisk/FreeSWITCH/Kamailio) backends without requiring separate graph definitions. A single agent graph should work across multiple telephony providers through dependency injection.

| Dimension | Twilio CPaaS | Direct SIP (Asterisk/FreeSWITCH) |
|-----------|----------|--------|
| **Call signaling** | TwiML REST callbacks, Media Streams WebSocket | INVITE → SDP → RTP (ARI/ESL event-driven) |
| **Audio codec** | Defaults to mulaw; Streams WebSocket use linear PCM | Flexible (mulaw, alaw, opus, g729); RTP payload negotiation |
| **Media bridging** | Managed by Twilio; agent-engine receives audio stream | Direct RTP media via SBC or agent-engine on media path |
| **DTMF handling** | In-band or out-of-band; reported via events | DTMF detection via RTP or signaling; forwarded to agent |
| **Call transfer** | TwiML `<Dial>`, REST transfer API | REFER method (blind/attended) or bridge swap |
| **Conference** | Twilio Conferences (managed rooms) | Local bridge or external conference server |
| **SIPREC support** | Not natively; record via Twilio Recordings API | Native SIP SIPREC (RFC 7865/7866) if SBC supports |
| **Infrastructure** | Third-party (SLA-backed) | On-premise SIP stack; requires operational expertise |
| **Credential management** | Account SID + auth token | Asterisk/FreeSWITCH credentials (realm, secret, user) |
| **Cost model** | Per-minute + features | CAPEX (hardware) + OPEX (maintenance) |
| **Scale-out** | Automatic (Twilio) | Manual load balancing, clustering |

**Design**: A `TelephonyProvider` interface abstracts these differences. Agent graphs reference a provider by ID (e.g., `provider: "twilio-prod"` or `provider: "asterisk-us1"`). At deploy time or runtime, the engine resolves the provider configuration and initializes the appropriate backend. This allows:
- Switching backends per environment (dev → Twilio, prod → self-hosted)
- Multi-cloud deployments (Twilio in US, Asterisk in APAC)
- Gradual migration from one provider to another
- Testing on mock provider

---

## 3. Core User Flows

### 3.1 Flow A: Canvas Design — SIP Gateway Configuration

```
User opens /agents -> clicks "New Agent" -> Canvas loads
  |
  +-- Drags a "SIP Gateway" node onto canvas
  |    +-- Configures:
  |       - Telephony provider (dropdown: "Twilio", "Asterisk", "FreeSWITCH")
  |       - Inbound (inbound phone number) or outbound (dial prefix, routing rules)
  |       - Phone number(s) to provision or allocate
  |       - Callback webhook URL (for webhooks-based providers)
  |       - Optional: SIPREC recorder endpoint (RFC 7865)
  |
  +-- Drags an "STT" node, connects SIP Gateway -> STT
  |    +-- STT adapts audio codec automatically
  |       (Twilio: expects mulaw/PCM; direct SIP: negotiated on SDP)
  |
  +-- Drags an "LLM Brain" node, connects STT -> LLM
  |    +-- System prompt configured
  |
  +-- Drags a "TTS" node, connects LLM -> TTS
  |    +-- TTS output sent back via SIP Gateway (audio bridged to call)
  |
  +-- (Optional) Drags "DTMF" node as tool available to LLM
  |    +-- Configures: digit timeout (5s), max digits (10), prompt before digit entry
  |
  +-- (Optional) Drags "Call Transfer" node as tool available to LLM
  |    +-- Configures: transfer number, timeout, fail-over prompt
  |
  +-- (Optional) Drags "Conference" node as tool available to LLM
  |    +-- Configures: room name, max participants, recording enabled
  |
  +-- Clicks "Save Draft" -> graph serialized to DB as JSONB (provider reference stored)
     Clicks "Deploy" -> graph validated, SIP provider initialized,
     phone number allocated/registered if applicable
     Clicks "Test" -> opens inline test panel (cannot test live calls in canvas; 
     instead shows debug mode with call simulation)
```

### 3.2 Flow B: Inbound Call — Agent Answers & Converses

```
Phone call arrives at SIP provider (Twilio or direct SIP endpoint)
  |
  v
[Twilio flow]              OR         [Direct SIP flow]
TwiML webhook triggers        SIP INVITE received by agent-engine
agent-engine inbound handler  SBC forwards to agent-engine media
  |                            |
  v                            v
Authenticate call (caller ID, ACL)  Auth via SIP credentials + ACL
  |
  v
Load agent graph (from cache)
  |
  v
SIP Gateway node activates
  +-- Twilio: Media Streams WebSocket begins (audio chunks in PCM)
  +-- Direct SIP: SDP answer sent, RTP stream begins (codec negotiated)
  |
  v
Audio chunks flow to STT node (streaming)
  +-- Partial transcripts: caller hears silence (or optional comfort noise)
  +-- Final transcript: "What's the nature of your call?"
       |
       v
  Final transcript -> LLM Brain node
  +-- System prompt injected (context from call metadata)
  +-- Tools available: DTMF (to gather account number), Transfer (to route), Conference
  |
  +-- LLM decides: "Gather account number via DTMF"
  |    +-- DTMF node executes: plays prompt, waits for digits
  |    +-- User enters 5 digits
  |    +-- Digits returned to LLM context
  |
  +-- LLM continues: "Thank you. Your balance is..."
       |
       v
  LLM response text streams to TTS node
  +-- TTS generates audio chunks
  +-- Audio routed back to caller via SIP Gateway (bidirectional audio bridge)
       |
       v
  (CASE 1) Caller says nothing after agent finishes
  +-- VAD detects silence; agent waits (or repeats)
  |
  (CASE 2) Caller speaks while agent is speaking
  +-- Barge-in detected; agent stops, new STT begins
  |
  (CASE 3) LLM generates a transfer request
  +-- Transfer tool called: target number dialed
  +-- Call bridged to target (warm transfer or blind)
  +-- Agent may disconnect or monitor
  |
  (CASE 4) Caller requests conference
  +-- Conference tool called: new participant added
  +-- Three-way call established
       |
       v
  [Call ends]
  |
  v
Session transcript persisted to DB
Call recording (if SIPREC enabled) stored in MinIO
Lifecycle event published: job.completed -> billing, analytics, notification
```

### 3.3 Flow C: Outbound Call — Agent Initiates & Dials

```
LLM tool call: "dial_number" with phone number
  |
  v
Outbound Dial node executes
  +-- Twilio: REST API call to initiate call
       URL callback given; when call answered, Media Streams begins
  +-- Direct SIP: agent-engine sends INVITE to SBC/endpoint
       Waits for 200 OK; RTP begins
  |
  v
Call ringing (progress tone or early media)
  |
  v
Call answered (200 OK received)
  |
  v
Audio bridge established
  +-- Agent speaks greeting via TTS
  +-- Recipient hears agent
  +-- Recipient speaks; agent hears via STT
  |
  v
[Conversational loop]
STT -> LLM -> TTS -> audio back to call
  +-- Tools available: Transfer, Conference, Hang Up
  |
  v
(CASE 1) Recipient does not answer
  +-- Timeout (30s default) reached
  +-- LLM receives: "call_no_answer" event
  +-- LLM can leave voicemail or terminate
  |
  (CASE 2) Recipient's voicemail answers (detected by silence + machine greeting)
  +-- LLM can detect and respond accordingly or hang up
  |
  (CASE 3) Busy signal / network error
  +-- LLM receives: "call_failed" event
  +-- LLM can retry or escalate
       |
       v
  [Call ends]
  |
  v
Call recording + transcript persisted
Lifecycle event published: outbound_call.completed
```

### 3.4 Flow D: SIPREC Recording — Compliance & QA

```
[Concurrent with inbound or outbound call]

When SIP Gateway configured with SIPREC enabled:
  |
  v
Agent-engine starts dual-channel RTP capture (RFC 7866):
  +-- Channel A: Agent side (TTS output + agent's synthesized speech)
  +-- Channel B: Caller side (incoming audio from call)
  |
  v
Both channels streamed to SIPREC Recording Session (RS):
  +-- RS endpoint (SBC or external recorder) specified in config
  +-- RS metadata XML sent (participants, timestamps, call ID)
  |
  v
[Streams for duration of call]
  |
  v
[Call ends]
  |
  v
SIPREC streams stop
  +-- Both channels mixed or kept separate
  +-- Stored in MinIO as WAV or MP3
  |
  v
(Optional) Stored recording sent to STT for transcription
  +-- Full conversation with speaker identification (channel-aware)
  +-- Transcript stored alongside call metadata
  |
  v
Recording + transcript available in admin dashboard for QA/compliance playback
```

---

## 4. Functional Requirements

### 4.1 Telephony Provider Interface

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-T.1 | Pluggable `TelephonyProvider` interface supporting inbound, outbound, DTMF, transfer, conference | P0 |
| FR-T.2 | Provider registry: runtime lookup by ID (`"twilio-prod"`, `"asterisk-us1"`) | P0 |
| FR-T.3 | Provider credentials stored securely (encrypted in DB, not in graph JSON) | P0 |
| FR-T.4 | Audio codec negotiation/conversion: auto-adapt mulaw ↔ PCM ↔ opus based on provider | P0 |
| FR-T.5 | Call lifecycle events: `call.initiated`, `call.answered`, `call.ringing`, `call.failed`, `call.ended` | P0 |
| FR-T.6 | Health check / connection test per provider on admin panel | P1 |
| FR-T.7 | Provider-agnostic call metadata (caller ID, duration, status, error reason) | P0 |

### 4.2 SIP Gateway Node (Canvas)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-SG.1 | Node type: "SIP Gateway" — accepts inbound calls and routes to agent graph | P0 |
| FR-SG.2 | Configuration: select provider, phone number (provision new or map existing), call timeout | P0 |
| FR-SG.3 | Inbound: webhook-based (Twilio) or direct SIP (Asterisk/FreeSWITCH) event handler | P0 |
| FR-SG.4 | Outbound: optional outbound number (CLI), outbound routing rules (prefix, pattern) | P1 |
| FR-SG.5 | Audio bridge: stream audio chunks to STT and TTS back to call in real-time | P0 |
| FR-SG.6 | Call hold / mute controls (if LLM requests) | P1 |
| FR-SG.7 | Recording mode: local recording, SIPREC, provider-native, or none | P0 |
| FR-SG.8 | Metadata passthrough: call ID, caller ID, called number, timestamp, duration | P0 |

### 4.3 DTMF Node (Canvas)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-DT.1 | Node type: "DTMF Collector" — gathers digit input from call | P0 |
| FR-DT.2 | Configuration: prompt text, timeout (5-30s), max digits (1-20), accepted digits (0-9, *, #) | P0 |
| FR-DT.3 | As LLM tool: callable with prompt parameter; returns collected digits or timeout | P0 |
| FR-DT.4 | TTS-plays prompt before listening; digit feedback tone (optional) | P0 |
| FR-DT.5 | Barge-in: caller can speak to skip waiting for digits (if configured) | P1 |
| FR-DT.6 | Timeout handling: return partial digits or "timeout" error to LLM | P0 |
| FR-DT.7 | Digit validation: regex pattern matching (e.g., `^\d{5}$` for ZIP code) | P1 |

### 4.4 Call Transfer Node (Canvas)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-CT.1 | Node type: "Call Transfer" — redirects call to another number | P0 |
| FR-CT.2 | Configuration: transfer number, timeout (30-300s), transfer type (blind/attended/consultative) | P0 |
| FR-CT.3 | As LLM tool: callable with target number; initiates transfer | P0 |
| FR-CT.4 | Blind transfer: disconnect agent, bridge call to target immediately | P0 |
| FR-CT.5 | Attended transfer: agent stays on call, announces caller, then disconnects (optional) | P1 |
| FR-CT.6 | Failure handling: if target busy/unavailable, return error to LLM; optionally leave voicemail | P1 |
| FR-CT.7 | Transfer tracking: log target number, status, participant count | P0 |

### 4.5 Call Control Node (Canvas)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-CC.1 | Node type: "Call Control" — manage call state (hold, mute, resume, hangup) | P1 |
| FR-CC.2 | As LLM tool: methods for hold, mute_agent, resume, disconnect_call | P1 |
| FR-CC.3 | Hold music / comfort noise during hold | P1 |
| FR-CC.4 | Graceful hangup: play closing message before disconnecting | P0 |

### 4.6 Outbound Dial Node (Canvas)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-OD.1 | Node type: "Outbound Dial" — initiates outbound calls from agent | P0 |
| FR-OD.2 | Configuration: caller ID (CLI), retry logic, ringback timeout, dialplan routing | P0 |
| FR-OD.3 | As LLM tool: callable with target number; returns call status + audio stream | P0 |
| FR-OD.4 | Callback mode (for Twilio): provision callback URL; when target answers, media begins | P1 |
| FR-OD.5 | Direct SIP mode: agent-engine sends INVITE, waits for 200 OK, begins RTP | P1 |
| FR-OD.6 | No-answer detection: timeout or voicemail heuristics (silence + greeting) | P1 |
| FR-OD.7 | Call disposition tracking: answered, no-answer, busy, failed, voicemail | P0 |

### 4.7 Conference Node (Canvas)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-CF.1 | Node type: "Conference" — adds participants to multi-party call | P1 |
| FR-CF.2 | Configuration: max participants (2-20), room name, recording per-conference | P1 |
| FR-CF.3 | As LLM tool: methods to add_participant, remove_participant, mute, unmute, list_participants | P1 |
| FR-CF.4 | Provider-based: Twilio Conferences or direct SIP bridge (Asterisk/FreeSWITCH) | P1 |
| FR-CF.5 | Participant metadata: name, phone number, mute status, join time | P1 |
| FR-CF.6 | Limit enforcement: return error if max_participants reached | P1 |

### 4.8 Twilio Integration

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-TW.1 | Inbound: TwiML webhook handler accepting POST from Twilio | P0 |
| FR-TW.2 | Media Streams: WebSocket stream for bidirectional audio (PCM format) | P0 |
| FR-TW.3 | Outbound: REST API call to initiate call (voice.calls.create) | P0 |
| FR-TW.4 | DTMF: in-band detection via Media Streams or TwiML `<Gather>` | P0 |
| FR-TW.5 | Transfer: TwiML `<Dial>` with timeout, or REST transfer API | P0 |
| FR-TW.6 | Conferences: Twilio Conference (managed room), REST API for participant management | P1 |
| FR-TW.7 | Call recording: REST API to initiate/stop recording; MP3 stored in S3/MinIO | P1 |
| FR-TW.8 | Webhook signature verification: HMAC-SHA1 validation on all incoming requests | P0 |
| FR-TW.9 | Account SID + auth token stored encrypted; refreshable via UI | P0 |
| FR-TW.10 | Error handling: invalid account, rate limits, API failures mapped to agent errors | P0 |

### 4.9 Direct SIP Integration (Asterisk/FreeSWITCH)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-SIP.1 | Inbound: SIP INVITE listener on configured port (5060/5061 TLS) | P1 |
| FR-SIP.2 | SDP negotiation: offer/answer for audio codecs (mulaw, alaw, pcm, opus) | P1 |
| FR-SIP.3 | RTP media: receive/send via configured IP:port (direct media path or via agent-engine) | P1 |
| FR-SIP.4 | ARI (Asterisk REST Interface) or ESL (Event Socket Layer) for call control | P1 |
| FR-SIP.5 | Bridge API: create bridges, add channels, move channels (for conference/transfer) | P1 |
| FR-SIP.6 | DTMF: INBAND (RFC 4733) RTP payload type detection | P1 |
| FR-SIP.7 | Transfer: REFER method (blind transfer) or bridge swap (attended) | P1 |
| FR-SIP.8 | SIP URI: generate unique Call-IDs, handle retransmissions, respect Expires | P1 |
| FR-SIP.9 | Auth: credentials (username, password, realm) stored encrypted; SIP authentication (Digest) | P1 |
| FR-SIP.10 | Graceful shutdown: BYE all active calls on service stop | P1 |

### 4.10 SIP Route Management API

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-SR.1 | Admin API: CRUD routes (phone number → agent mapping) | P0 |
| FR-SR.2 | Provisioning: allocate phone number from provider (if provider supports) | P1 |
| FR-SR.3 | Webhook URL management: register/update inbound webhook URLs per route | P1 |
| FR-SR.4 | Route patterns: DID matching (exact, prefix, regex) | P1 |
| FR-SR.5 | Tenant isolation: routes scoped to tenant; no cross-tenant access | P0 |
| FR-SR.6 | ACL filtering: allow/deny caller IDs or ranges per route | P1 |
| FR-SR.7 | Rate limiting: calls per minute per route, concurrent call limits | P0 |
| FR-SR.8 | Route analytics: call count, duration, success rate per route | P1 |

### 4.11 SIPREC Recording (RFC 7865/7866)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-SR.1 | SIPREC Recording Session (RS) receiver: listen on UDP port for RS connections | P1 |
| FR-SR.2 | Metadata XML parsing: extract call participants, session ID, timestamp from SDP | P1 |
| FR-SR.3 | Dual-channel RTP reception: channel A (agent) + channel B (caller) separate streams | P1 |
| FR-SR.4 | RTP payload handling: reassemble packets, detect codec from payload type | P1 |
| FR-SR.5 | Recording storage: merge dual channels or keep separate; store in MinIO as WAV/MP3 | P1 |
| FR-SR.6 | Metadata storage: call ID, participants, timestamps, duration linked to transcript | P1 |
| FR-SR.7 | Session cleanup: close streams after call ends; persist incomplete streams with warning | P1 |
| FR-SR.8 | Optional transcription: recorded audio sent to STT; speaker ID linked to channel | P2 |

### 4.12 Call Recording (Multi-Method)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-REC.1 | Recording strategies: provider-native (Twilio) OR agent-local (PCM → WAV) OR SIPREC | P0 |
| FR-REC.2 | Per-call configuration: SIP Gateway node specifies recording method | P0 |
| FR-REC.3 | Storage: all recordings in MinIO with call metadata as attributes | P0 |
| FR-REC.4 | Retention: configurable TTL (default 90 days) | P1 |
| FR-REC.5 | Metadata: call ID, participants, duration, start/end timestamps, agent ID | P0 |
| FR-REC.6 | Playback URL: public URL generation (with expiry) for admin/compliance review | P1 |
| FR-REC.7 | Encryption: TLS in-transit; optional AES-256 at-rest in MinIO | P1 |

### 4.13 Graph Engine Integration

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-GE.1 | Node compilation: validate SIP nodes at agent deploy time | P0 |
| FR-GE.2 | Tool dispatch: LLM tool calls (dtmf, transfer, dial, etc.) routed to correct node handler | P0 |
| FR-GE.3 | Credential resolution: SIP provider credentials auto-loaded at runtime; not in graph JSON | P0 |
| FR-GE.4 | Session context: call metadata (caller ID, duration, etc.) injected into LLM system prompt | P0 |
| FR-GE.5 | Streaming: audio chunks streamed end-to-end (SIP → STT → LLM → TTS → SIP) in real-time | P0 |
| FR-GE.6 | Tool timeouts: per-tool timeout enforcement (DTMF: 30s, Transfer: 60s, etc.) | P0 |
| FR-GE.7 | Error injection: tool failures (transfer failed, no answer) converted to LLM-friendly errors | P0 |
| FR-GE.8 | Call state visibility: current call status queryable by LLM or external dashboards | P1 |

---

## 5. Non-Functional Requirements

### 5.1 Latency Budget

End-to-end latency for a **live phone call** is different from WebSocket streaming — no barge-in or multi-turn turns within a single call's perspective, but *per-exchange latency* still matters:

```
Caller asks a question (speaks)
  |
  +-- [VAD endpoint detection]     ~100ms    (silence detection on call audio)
  |
  +-- [STT finalization]           ~100-200ms (phone audio quality → text)
  |
  +-- [LLM first token]           ~150-300ms 
  |
  +-- [TTS first audio chunk]     ~100-200ms (streaming synthesis)
  |
  +-- [Audio delivery to caller]   ~50-100ms (SIP + RTP transmission)
  |
  +-- [Caller perceives response]  ~500-900ms total

  TWILIO PATH: call → TwiML → Media Streams WS → agent-engine → (STT/LLM/TTS)
               Total add: ~200-400ms (Twilio + internet hop)

  DIRECT SIP PATH: call → SBC → agent-engine (direct RTP)
                   Total add: ~50-100ms (local network)
```

**Targets:**
- **No-tool response** (simple Q&A): P95 < 1000ms (caller to agent first speech)
- **DTMF collection**: P95 < 2000ms (prompt played + digit collected + responded)
- **Transfer initiation**: < 3s (agent decision → call transferred)

### 5.2 Throughput & Scale

| NFR-ID | Requirement | Target |
|--------|------------|--------|
| NFR-C.1 | Concurrent inbound calls per pod (agent-engine) | 50 calls |
| NFR-C.2 | Concurrent outbound call initiations per minute | 100 calls/min |
| NFR-C.3 | SIP routes per tenant | 50 routes |
| NFR-C.4 | Conference participants per room | 10 participants |
| NFR-C.5 | Call duration (typical) | 5-30 minutes |
| NFR-C.6 | Recording storage per call | 2-10 MB (depending on duration + codec) |
| NFR-C.7 | Transcription latency (post-call, optional) | < 5 minutes for 30-min call |

### 5.3 Reliability

| NFR-ID | Requirement | Target |
|--------|------------|--------|
| NFR-R.1 | Call completion rate (inbound) | > 99% (no drops due to agent) |
| NFR-R.2 | DTMF accuracy | > 99% (correct digit detection) |
| NFR-R.3 | Call recovery on pod restart | Ongoing calls dropped; new calls routed correctly |
| NFR-R.4 | Provider failover (Twilio down) | Fallback to Direct SIP within 5s; alert admin |
| NFR-R.5 | Recording completion | 100% (no partial/missing recordings) |
| NFR-R.6 | Graceful call hang-up on errors | Always send BYE; no hung-up calls |

### 5.4 Security

| NFR-ID | Requirement | Target |
|--------|------------|--------|
| NFR-X.1 | SIP credentials stored encrypted (AES-256) | P0 |
| NFR-X.2 | Twilio/SIP provider API tokens not in graph JSON; stored separately | P0 |
| NFR-X.3 | Tenant isolation: calls/routes/recordings scoped to tenant | P0 |
| NFR-X.4 | Webhook signature verification: HMAC-SHA1 for Twilio TwiML callbacks | P0 |
| NFR-X.5 | SRTP (Secure RTP) for direct SIP calls (if on untrusted network) | P1 |
| NFR-X.6 | TLS for SIP signaling (TLS on port 5061) | P1 |
| NFR-X.7 | Recording encryption at rest (optional): MinIO SSE-C or AES-256 | P1 |
| NFR-X.8 | No sensitive data in call metadata (agent transcripts logged separately, encrypted) | P0 |

---

## 6. Edge Cases & Failure Modes

### 6.1 Inbound Call Arrives; Agent Graph Not Deployed

**Scenario:** Phone rings, but agent is in draft mode or deleted.

**Handling:**
- Route handler receives INVITE but cannot load graph
- Return SIP 404 (not found) or 503 (service unavailable) with reason
- Twilio: return TwiML `<Reject/>`
- Call fails at provider level; caller hears "This call cannot be completed"
- Log incident for admin alert

### 6.2 DTMF Timeout (No Digits Entered)

**Scenario:** Agent plays prompt: "Please enter your account number (5 digits)", caller silent for 30s.

**Handling:**
- DTMF node timeout fires
- Return result to LLM: `{"result": "timeout", "partial_digits": "", "message": "Caller did not enter digits"}`
- LLM can: retry prompt, ask verbally, or escalate
- Graceful continuation; call does not drop

### 6.3 Transfer Target Busy or Does Not Answer

**Scenario:** Agent requests transfer to support queue; target is busy or rings 60s without answer.

**Handling:**
- Transfer node timeout reached
- Return to LLM: `{"status": "failed", "reason": "target_busy", "target": "+1234567890"}`
- LLM can: offer alternative, take message, or return to normal conversation
- Call with original caller continues (not bridged to busy target)

### 6.4 Conference Participant Limit Exceeded

**Scenario:** 10-participant conference is full; LLM tries to add 11th participant.

**Handling:**
- Conference node rejects add_participant call
- Return: `{"error": "max_participants_exceeded", "current": 10, "max": 10}`
- LLM responds: "I'm sorry, we've reached the maximum number of participants. Please try again later."
- Call continues; original participant not dropped

### 6.5 Twilio Media Streams WebSocket Timeout

**Scenario:** Twilio sends Media Streams audio; agent-engine does not receive packets for 15s.

**Handling:**
- WebSocket read timeout fires
- Log warning; attempt reconnect (1 retry with exponential backoff)
- If reconnect fails: graceful hangup
- LLM error: `{"type": "call_interrupted", "reason": "audio_stream_lost"}`
- TwiML sends `<Hangup/>`; call ends

### 6.6 Codec Mismatch (Expected PCM, Received mulaw)

**Scenario:** Misconfigured SIP provider sends mulaw audio; agent expects PCM.

**Handling:**
- Audio received; header/first chunk validated
- If codec mismatch: attempt real-time transcoding (mulaw → PCM)
- If transcoding unavailable: log error; graceful hangup with error message to caller
- Alert admin: "Codec mismatch on route X; please check SIP provider config"

### 6.7 SBC Disconnects During SIPREC

**Scenario:** SBC (Session Border Controller) recording endpoint goes down; SIPREC stream interrupted.

**Handling:**
- RTP stream closes; recording session cleanup triggered
- Dual-channel recording (up to that point) persisted to MinIO
- Main call (inbound/outbound) continues unaffected (SIPREC is auxiliary)
- Log warning: "SIPREC session ended abruptly for call X; partial recording stored"
- Compliance note: recording is incomplete; flagged for review

### 6.8 Concurrent Call Limit Exceeded

**Scenario:** 50th call already active on agent-engine pod; 51st inbound call arrives.

**Handling:**
- SIP handler rejects INVITE with 486 Busy Here
- Twilio: returns 503 Service Unavailable
- Call fails to establish; caller hears busy/unavailable tone
- Admin alert: scale up agent-engine pods
- No call is dropped (graceful rejection before routing to graph)

### 6.9 Outbound Call Answered by Voicemail

**Scenario:** Agent initiates outbound call to customer; customer's voicemail system answers.

**Handling:**
- Heuristic detection: silence + pre-recorded greeting (if available from provider)
- LLM receives: `{"event": "call_answered_by_voicemail", "confidence": 0.85}`
- LLM can: leave recorded message, hang up, or ask the system a question
- No automatic answer; LLM decides next step

### 6.10 Network Jitter Causes Audio Gaps

**Scenario:** RTP packets arrive out-of-order or with gaps on direct SIP path.

**Handling:**
- Agent-engine RTP buffer (100ms) absorbs minor jitter
- If gaps exceed buffer: log warning; synthesize brief comfort noise or silence
- STT may produce incomplete transcript; LLM receives partial text with confidence < 1.0
- Call continues; no drop; transcript tagged with "audio_gaps"

---

## 7. Integration Boundaries

### 7.1 What Changes

| Component | Change |
|-----------|--------|
| **Agent Engine (port 8097)** | Add SIP calling service module; implement TelephonyProvider interface |
| **New DB tables** | `sip_routes`, `sip_providers`, `sip_calls`, `call_recordings`, `siprec_sessions` |
| **New API endpoints** | POST/GET `/v1/agents/{id}/routes`, `/v1/agents/{id}/calls`, `/v1/calls/{id}/recording` |
| **Frontend pages** | `/agents/{id}/calling` (SIP config), `/admin/routes` (route management) |
| **New Kafka topics** | `sip.calls.lifecycle` (inbound/outbound call events for billing/analytics) |
| **New proto** | `sip/v1/calling.proto` — route, call, recording definitions |
| **Shared package** | `pkg/sip/` — SIP stack helpers, RTP parsing, credential management |

### 7.2 What Does NOT Change

| Component | Status |
|-----------|--------|
| Existing batch pipeline (upload → orchestrator) | Untouched |
| Existing WebSocket streaming-stt (port 8091) | Untouched |
| Existing TTS service (port 8095) | Untouched |
| All existing database schemas | Untouched |
| All existing Kafka topics | Untouched |
| Frontend pages (/dashboard, /upload, /jobs) | Untouched |
| Agent graph execution engine (core) | Untouched (only extended with new node types) |

### 7.3 Shared Components (Reuse)

| Component | How Reused |
|-----------|-----------|
| `pkg/auth` | JWT validation for SIP routes API; tenant isolation |
| `pkg/kafka` | Publishing call lifecycle events to `sip.calls.lifecycle` |
| `pkg/database` | PostgreSQL for routes, calls, recording metadata |
| `pkg/observability` | Tracing and metrics for call latency, DTMF accuracy |
| `pkg/cache` | Redis for call state during active calls (backup to DB on end) |
| Agent Engine graph execution | New SIP nodes use existing tool dispatch mechanism |

---

## 8. Technology Choices

| Concern | Choice | Rationale |
|---------|--------|-----------|
| **Twilio SDK** | `twilio-go` (official Go SDK) | Maintained by Twilio; supports all required APIs (voice, media streams, calls, recordings) |
| **SIP Stack (Direct SIP)** | `sipgo` (pure Go) or `pjsip` (C binding) | `sipgo` is simpler, pure Go; `pjsip` more mature but adds C dependency. Start with `sipgo`. |
| **RTP/Media** | `gortc/rtp` or `pion/webrtc` (extract RTP) | Pion is WebRTC-focused; gortc is lightweight RTP-only. Use gortc. |
| **Audio Codec** | `libopus`, `libspeex` (cgo) or pure-Go `opus` | Pure-Go preferred; cgo adds complexity. Evaluate pure-Go opus encoder/decoder. |
| **SIPREC Receiver** | Custom RTP listener + SIPREC parsing (RFC 7865) | No mature Go SIPREC library; implement minimal RFC 7865 XML parser + dual-channel RTP capture |
| **Call State** | Redis + PostgreSQL (async persist) | Redis for fast state access during call; async write to DB on call end |
| **Webhooks** | Go http.Server + signing verification | Native Go; validate Twilio signatures via crypto/hmac |
| **Recording Storage** | MinIO (existing) | Leverage existing MinIO deployment; all recordings as audio files + metadata in DB |

---

## 9. Out of Scope (Initial Release)

- **International number provisioning** — US/Canada only; international support in v2
- **Advanced SIP features** — REFER (transfer), attended transfer, hold/mute via direct SIP; blind transfer only in v1
- **Asterisk/FreeSWITCH cluster HA** — single-instance direct SIP; clustering in v2
- **Voice biometrics / caller verification** — no speaker ID or anti-fraud integration in v1
- **Interactive Voice Response (IVR) state machine** — agent handles IVR via LLM/DTMF nodes
- **Visual call flow builder for non-developers** — SIP nodes are drag-and-drop but require technical understanding
- **Multi-language prompts** — prompts in single language per agent
- **Call screening / do-not-call list integration** — no built-in compliance list; filtering via LLM logic

---

## 10. Success Metrics

| Metric | Target |
|--------|--------|
| Inbound call setup time (Twilio) | < 2s (INVITE → Media Streams ready) |
| Inbound call setup time (direct SIP) | < 1s (INVITE → 200 OK → RTP) |
| Agent first response latency (inbound) | P95 < 1000ms (caller → STT → LLM → TTS → audio) |
| DTMF accuracy | > 99% digit detection rate |
| Call completion rate | > 99% (no drops due to agent-engine) |
| Recording success rate | 100% (no missing recordings) |
| SIPREC session completion (if enabled) | > 95% (partial recordings logged) |
| Concurrent calls per pod | ≥ 50 active calls |
| Outbound call answer rate | Depends on target; tracked as metric |
| Transfer success rate | > 95% (excluding target unavailable) |
| Conference max participants | ≥ 10 simultaneous |
