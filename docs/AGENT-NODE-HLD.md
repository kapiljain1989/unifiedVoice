# Advanced Agent Node -- High-Level Design (HLD) Document

## UnifiedVoice -- Visual Voice Agent Builder

**Status:** Implemented
**Date:** 2026-06-29
**Version:** 1.0
**Implementation Completed:** 2026-06-29 — Full backend + frontend + infrastructure deployed and validated
**Depends On:** [Agent Node Requirements](./AGENT-NODE-REQUIREMENTS.md), [Platform HLD](./PHASE-5-HIGH-LEVEL-DESIGN.md) *(existing document)*

---

## Table of Contents

1. Complete Data Flow Diagram
2. Database Schema
3. Component Architecture

---

# 1. Complete Data Flow Diagram

This section maps the full lifecycle of a real-time voice agent session, from WebSocket connection establishment through streaming audio processing, LLM reasoning, tool execution, TTS response, and barge-in handling.

## 1.1 System Context -- Agent Engine in the Platform

```
                         EXTERNAL ACTORS
  +------------------+  +-----------------+  +------------------+
  | Web Browser      |  | Twilio/SIP (P1) |  | API Client (SDK) |
  | (Canvas + Test)  |  | (Future)        |  | (Go/Python)      |
  +--------+---------+  +--------+--------+  +--------+---------+
           |                     |                     |
           | WSS + HTTPS         | WSS                 | WSS + HTTPS
           |                     |                     |
  +--------v---------------------v---------------------v---------+
  |                     NGINX INGRESS                             |
  |  /v1/agents/*      -> agent-engine:8097 (REST)                |
  |  /v1/agents/*/connect -> agent-engine:8097 (WebSocket)        |
  +------+---------------------------------------------------+---+
         |                                                    |
  +------v----------------------------------------------------v---+
  |                    AGENT ENGINE SERVICE (port 8097)            |
  |                                                                |
  |  +------------------+  +---------------------+                 |
  |  | REST Handler     |  | WebSocket Handler   |                 |
  |  | (Agent CRUD,     |  | (Session lifecycle, |                 |
  |  |  version mgmt,   |  |  audio streaming,   |                 |
  |  |  session list)   |  |  control messages)  |                 |
  |  +--------+---------+  +---------+-----------+                 |
  |           |                      |                             |
  |  +--------v----------------------v-----------+                 |
  |  |        GRAPH EXECUTION ENGINE              |                |
  |  |  Per-session goroutine holding:            |                |
  |  |  - Audio pipeline (STT -> LLM -> TTS)     |                |
  |  |  - Conversation state + variables          |                |
  |  |  - Tool connections (RAGFlow, MCP)         |                |
  |  +----+-------+-------+-------+--------------+                |
  |       |       |       |       |                                |
  |  +----v--+ +--v---+ +-v---+ +-v----------+                    |
  |  | STT   | | LLM  | | TTS | | Tool Layer |                    |
  |  | Prov.  | | Prov.| | Prov| | MCP+RAG    |                    |
  |  +-------+ +------+ +-----+ +------------+                    |
  +----------------------------------------------------------------+
         |             |              |               |
         v             v              v               v
  +-----------+  +-----------+  +-----------+  +-------------+
  | Whisper / |  | OpenAI /  |  | OpenAI /  |  | RAGFlow     |
  | OpenAI    |  | Vertex /  |  | Piper /   |  | Instance(s) |
  | STT API   |  | Local LLM |  | ElevenLabs|  +-------------+
  +-----------+  +-----------+  +-----------+  | MCP Server  |
                                               | (stdio/SSE/ |
                                               |  HTTP)       |
                                               +-------------+

  Shared Infrastructure (unchanged):
  +------------+  +--------+  +---------+  +---------+
  | PostgreSQL |  | Redis  |  | Kafka   |  | pkg/*   |
  | (agent DB) |  |(session|  |(lifecycle| | (auth,  |
  |            |  | state) |  | events) |  | config, |
  +------------+  +--------+  +---------+  | obs...) |
                                            +---------+
```

## 1.2 WebSocket Connection Establishment and Authentication

```
 Client (Browser/SDK)        NGINX Ingress          Agent Engine (8097)
   |                              |                        |
   |-- WSS Upgrade ------------->|                        |
   |   GET /v1/agents/{id}/connect                        |
   |   ?token=jwt_xxx            |                        |
   |   &version=3                |-- Forward (WSS) ----->|
   |   &format=pcm_s16le        |   (proxy-read-timeout  |
   |   &sample_rate=16000       |    = 14400s)           |
   |                              |                        |
   |                              |                  +-----v------+
   |                              |                  | WS Handler  |
   |                              |                  |             |
   |                              |                  | 1. Extract JWT from
   |                              |                  |    query param
   |                              |                  |             |
   |                              |                  | 2. pkg/auth.ValidateJWT()
   |                              |                  |    -> UserContext{
   |                              |                  |       UserID, TenantID,
   |                              |                  |       OrgID, Roles}
   |                              |                  |             |
   |                              |                  | 3. Load agent graph:
   |                              |                  |    a. Redis cache lookup
   |                              |                  |       key: agent:{id}:v{N}
   |                              |                  |    b. Cache miss -> DB:
   |                              |                  |       agent_versions
   |                              |                  |       WHERE agent_id=$1
   |                              |                  |       AND version=$2
   |                              |                  |    c. Populate cache
   |                              |                  |             |
   |                              |                  | 4. Validate agent status
   |                              |                  |    == 'deployed'
   |                              |                  |             |
   |                              |                  | 5. Check concurrent
   |                              |                  |    session limit (50/pod)
   |                              |                  |             |
   |                              |                  | 6. Create session:
   |                              |                  |    a. Generate ULID
   |                              |                  |    b. INSERT agent_sessions
   |                              |                  |    c. Init Redis session
   |                              |                  |       state hash
   |                              |                  |             |
   |                              |                  | 7. Create
   |                              |                  |    GraphExecutionContext
   |                              |                  |    (isolated per session)
   |                              |                  |             |
   |                              |                  | 8. Pre-warm provider
   |                              |                  |    connections:
   |                              |                  |    - STT streaming conn
   |                              |                  |    - LLM streaming conn
   |                              |                  |    - TTS streaming conn
   |                              |                  |    - MCP server conn(s)
   |                              |                  |    - RAGFlow health check
   |                              |                  +------+------+
   |                              |                         |
   |<-- WSS 101 Switching -------|<------------------------+
   |                              |                         |
   |<-- JSON: session_started ---|<------------------------+
   |   {type: "session_started",  |                         |
   |    session_id: "01J...",     |                         |
   |    agent_name: "Support Bot",|                         |
   |    version: 3}               |                         |
   |                              |                         |
   |   SESSION IS NOW ACTIVE      |                         |
```

## 1.3 Complete Audio Processing Pipeline -- Single Conversational Turn

```
 Client              WS Handler       Graph Engine        STT Provider
   |                     |                 |                    |
   |== AUDIO FRAME 1 ==>|                 |                    |
   |  (binary: 100ms     |-- route to --->|                    |
   |   PCM 16kHz chunk)  |   Voice        |-- audio chunk --->|
   |                     |   Trigger      |   (streaming)      |
   |                     |   node         |                    |
   |== AUDIO FRAME 2 ==>|                 |                    |
   |                     |-- route ------>|-- audio chunk --->|
   |                     |                 |                    |
   |                     |                 |<-- partial -------| (Silero VAD:
   |<-- JSON: partial --|<----------------|   "Hello"          |  speech=true)
   |  {type:"partial",   |                 |                    |
   |   text:"Hello"}     |                 |                    |
   |                     |                 |                    |
   |== AUDIO FRAME N ==>|-- route ------>|-- audio chunk --->|
   |                     |                 |                    |
   |                     |                 |<-- partial -------|
   |<-- JSON: partial --|<----------------|   "Hello how are"  |
   |                     |                 |                    |
   |   (user stops       |                 |                    |
   |    speaking --       |                 |   [VAD endpoint   |
   |    silence >1s)     |                 |    detection      |
   |                     |                 |    ~100ms]         |
   |                     |                 |                    |
   |                     |                 |<-- FINAL ---------| ~100ms
   |<-- JSON: stt_final -|<----------------|   "Hello, how are |
   |  {type:"stt_final",  |                 |    you today?"    |
   |   text:"Hello, how  |                 |                    |
   |    are you today?"} |                 |                    |
```

```
 Graph Engine          Conv. Memory       LLM Provider       Tool Layer
   |                       |                  |                   |
   |-- get context ------->|                  |                   |
   |   (sliding window     |                  |                   |
   |    or summary)        |                  |                   |
   |<-- messages[] --------|                  |                   |
   |   [{role:"system",    |                  |                   |
   |     content:"..."},   |                  |                   |
   |    {role:"user",      |                  |                   |
   |     content:"Hello,   |                  |                   |
   |      how are you?"}]  |                  |                   |
   |                       |                  |                   |
   |-- streaming request ->|                  |                   |
   |   {messages, tools,   |----------------->|                   |
   |    stream: true}      |                  |                   |
   |                       |                  |                   |
   |   CASE 1: DIRECT TEXT RESPONSE (no tool calls)               |
   |   ============================================               |
   |                       |                  |                   |
   |<-- token: "I'm" -----|<-----------------| ~150ms first token|
   |<-- token: " doing" --|<-----------------|                   |
   |<-- token: " great" --|<-----------------|                   |
   |<-- token: "," -------|<-----------------|                   |
   |                       |                  |                   |
   |   [Sentence boundary detected: "I'm doing great,"]          |
   |   |                                                          |
   |   +-- START speculative TTS (see TTS flow below)             |
   |                       |                  |                   |
   |<-- token: " thanks" -|<-----------------|                   |
   |<-- token: "!" -------|<-----------------|                   |
   |<-- token: " How" ----|<-----------------|                   |
   |<-- [DONE] -----------|<-----------------|                   |
   |                       |                  |                   |
   |-- append to memory -->|                  |                   |
   |   {role:"assistant",  |                  |                   |
   |    content:"I'm doing |                  |                   |
   |    great, thanks!     |                  |                   |
   |    How can I help?"}  |                  |                   |
```

```
   CASE 2: SINGLE TOOL CALL
   =========================

 Graph Engine          LLM Provider       Tool Layer (MCP/RAGFlow)
   |                       |                   |
   |<-- tool_call ---------|                   |
   |   {id:"call_1",       |                   |
   |    name:"search_kb",  |                   |
   |    arguments:{         |                   |
   |      query:"refund    |                   |
   |       policy"}}       |                   |
   |                       |                   |
   |   [LLM text streaming PAUSED]             |
   |                       |                   |
   |-- dispatch tool call ------------------>|
   |   (determine target:                      |
   |    "search_kb" registered                 |
   |    by RAGFlow node)                       |
   |                       |                   |
   |                       |           +-------v--------+
   |                       |           | RAGFlow Client  |
   |                       |           | IF chat_id set: |
   |                       |           |   POST /api/v1/ |
   |                       |           |   chat/         |
   |                       |           |   completions   |
   |                       |           |   (multi-turn)  |
   |                       |           | ELSE:           |
   |                       |           |   POST /api/v1/ |
   |                       |           |   retrieval     |
   |                       |           |   (stateless)   |
   |                       |           +-------+--------+
   |                       |                   |
   |<-- tool result -------------------------| ~100-200ms
   |   {tool_call_id:       |                   |
   |    "call_1",           |                   |
   |    content:            |                   |
   |    "[Doc1] Our refund  |                   |
   |     policy allows...   |                   |
   |     [Source: refund.pdf|                   |
   |      p.3, score:0.92]"}|                   |
   |                       |                   |
   |-- resume LLM with --->|                   |
   |   tool result          |                   |
   |   (continue streaming) |                   |
   |                       |                   |
   |<-- token: "Based" ----|                   |
   |<-- token: " on" ------|                   |
   |<-- token: " our" -----|                   |
   |   ... (streams to TTS)|                   |
```

```
   CASE 3: PARALLEL TOOL CALLS
   ============================

 Graph Engine          LLM Provider       Tool Layer
   |                       |                   |
   |<-- tool_calls[] ------|                   |
   |   [{id:"call_1",      |                   |
   |     name:"lookup_order",                  |
   |     args:{order_id:    |                   |
   |       "ORD-123"}},     |                   |
   |    {id:"call_2",      |                   |
   |     name:"search_kb", |                   |
   |     args:{query:       |                   |
   |       "return policy"}}]                  |
   |                       |                   |
   |   [PARALLEL DISPATCH]  |                   |
   |                       |                   |
   |-- goroutine 1: ------+------------------>|
   |   MCP tools/call       |                  | MCP Server
   |   lookup_order         |                  | (Streamable HTTP)
   |   (timeout: 5s)        |                  |
   |                       |                   |
   |-- goroutine 2: ------+------------------>|
   |   RAGFlow retrieval    |                  | RAGFlow
   |   search_kb            |                  | REST API
   |   (timeout: 5s)        |                  |
   |                       |                   |
   |<-- result 1 (150ms) --+                   |
   |   {status: "shipped"}  |                   |
   |                       |                   |
   |<-- result 2 (180ms) --+                   |
   |   {chunks: [...]}      |                   |
   |                       |                   |
   |   [ALL results collected -- inject together]
   |                       |                   |
   |-- resume LLM -------->|                   |
   |   [{tool_call_id:      |                   |
   |     "call_1", ...},    |                   |
   |    {tool_call_id:      |                   |
   |     "call_2", ...}]    |                   |
   |                       |                   |
   |<-- streaming response -|  (-> TTS)         |
```

## 1.4 LLM Response to TTS Streaming and Audio Delivery

```
 Graph Engine          TTS Provider          WS Handler          Client
   |                       |                     |                  |
   |   [Sentence boundary  |                     |                  |
   |    detected from LLM  |                     |                  |
   |    token stream:       |                     |                  |
   |    "I'm doing great,"] |                     |                  |
   |                       |                     |                  |
   |-- TTS request ------->|                     |                  |
   |   {text: "I'm doing   |                     |                  |
   |    great,",            |                     |                  |
   |    voice: "alloy",     |                     |                  |
   |    format: "pcm_s16le",|                     |                  |
   |    stream: true}       |                     |                  |
   |                       |                     |                  |
   |<-- audio chunk 1 -----|  ~100-200ms          |                  |
   |   (PCM bytes,          |  first byte         |                  |
   |    ~100ms of audio)    |                     |                  |
   |                       |                     |                  |
   |-- forward audio ------+-------------------->|                  |
   |                       |                     |-- binary frame ->|
   |                       |                     |   (audio chunk)  |
   |                       |                     |                  |
   |<-- audio chunk 2 -----|                     |                  |
   |-- forward audio ------+-------------------->|-- binary frame ->|
   |                       |                     |                  |
   |   [Meanwhile: next sentence from LLM       |                  |
   |    "thanks! How can I help you today?"]     |                  |
   |                       |                     |                  |
   |-- TTS request 2 ----->|                     |                  |
   |   {text: "thanks!     |                     |                  |
   |    How can I help      |                     |                  |
   |    you today?"}        |                     |                  |
   |                       |                     |                  |
   |<-- audio chunks ------|                     |                  |
   |-- forward audio ------+-------------------->|-- binary frames->|
   |                       |                     |                  |
   |   [All TTS complete]   |                     |                  |
   |                       |                     |                  |
   |-- JSON: tts_done -----+-------------------->|-- JSON frame --->|
   |                       |                     |  {type:"tts_end"}|
   |                       |                     |                  |
   |   [Ready for next user utterance]            |                  |
```

## 1.5 Backpressure Control

```
 TTS Provider       Audio Buffer (per session)      WebSocket
   |                     |                              |
   |-- chunk (200ms) --->| [buffer: 200ms]              |
   |                     |-- send ---------------------->| OK
   |-- chunk (200ms) --->| [buffer: 0ms -> 200ms]       |
   |                     |-- send ---------------------->| OK
   |                     |                              |
   |   [Client on slow   |                              |
   |    connection --     |                              |
   |    WS send blocks]  |                              |
   |                     |                              |
   |-- chunk (200ms) --->| [buffer: 200ms]              |
   |-- chunk (200ms) --->| [buffer: 400ms]              |
   |-- chunk (200ms) --->| [buffer: 600ms]              |
   |   ...                | ...                          |
   |-- chunk (200ms) --->| [buffer: 2000ms]             |
   |                     |                              |
   |   [BACKPRESSURE: buffer >= 2s]                     |
   |   [Pause TTS generation]                           |
   |                     |                              |
   |   (waiting...)       |-- drain ------------------>| (client catches up)
   |                     | [buffer: 800ms]              |
   |                     |                              |
   |   [buffer < 1s: RESUME TTS]                        |
   |-- chunk (200ms) --->| [buffer: 1000ms]             |
   |                     |-- send --------------------->| OK
```

## 1.6 Barge-In Interruption Flow

```
 Client             WS Handler        Graph Engine          TTS/STT
   |                    |                  |                     |
   |   [Agent speaking: TTS audio streaming to client]          |
   |<== audio chunk ===|<-----------------|<-------- TTS ------| (playing)
   |<== audio chunk ===|<-----------------|<-------- TTS ------|
   |                    |                  |                     |
   |== AUDIO FRAME ===>|                  |                     |
   |  (user speaks      |                  |                     |
   |   during playback) |                  |                     |
   |                    |-- VAD detects -->|                     |
   |                    |   speech onset   |                     |
   |                    |                  |                     |
   |                    |                  |-- BARGE-IN SIGNAL: |
   |                    |                  |   1. Cancel pending |
   |                    |                  |      TTS generation |
   |                    |                  |      (ctx.Cancel()) |
   |                    |                  |                     |
   |<-- JSON: ---------|-<----------------|   2. Flush audio    |
   |  {type:"tts_stop"} |                  |      buffer         |
   |                    |                  |                     |
   |                    |                  |   3. Log interrupt  |
   |                    |                  |      point in conv. |
   |                    |                  |      memory:        |
   |                    |                  |      "[assistant    |
   |                    |                  |       (interrupted)]|
   |                    |                  |       Based on our  |
   |                    |                  |       refund--"     |
   |                    |                  |                     |
   |                    |                  |   4. Start new STT  |
   |                    |                  |      processing for |
   |                    |                  |      user speech    |
   |                    |                  |                     |
   |== AUDIO FRAME ===>|-- forward ------>|-- STT chunk ------->|
   |== AUDIO FRAME ===>|-- forward ------>|-- STT chunk ------->|
   |                    |                  |                     |
   |                    |                  |<-- FINAL: ---------|
   |                    |                  |   "Actually, what   |
   |                    |                  |    about tomorrow?" |
   |                    |                  |                     |
   |                    |                  |-- LLM request with  |
   |                    |                  |   interrupted context|
   |                    |                  |   + new user text    |
   |                    |                  |                     |
   |   [Normal flow resumes: LLM -> TTS -> audio out]           |
```

## 1.7 Session State Management (Redis)

```
 Graph Engine                         Redis
   |                                     |
   |  ON SESSION START:                  |
   |-- HSET session:{sid} ------------->|
   |   agent_id     01JXYZ...           |
   |   version      3                    |
   |   tenant_id    tenant_abc           |
   |   user_id      user_123             |
   |   status       active               |
   |   started_at   2026-06-29T...       |
   |   turn_count   0                    |
   |   variables    {}                   |
   |-- EXPIRE session:{sid} 7200 ------>| (2hr TTL, refreshed)
   |                                     |
   |  ON EACH TURN COMPLETE:             |
   |-- HSET session:{sid} ------------->|
   |   turn_count   N+1                 |
   |   variables    {updated vars}       |
   |   last_turn_at 2026-06-29T...       |
   |-- RPUSH session:{sid}:history ---->|
   |   {role:"user", content:"..."}      |
   |-- RPUSH session:{sid}:history ---->|
   |   {role:"assistant", content:"..."}|
   |-- EXPIRE session:{sid} 7200 ------>| (refresh TTL)
   |                                     |
   |  ON SESSION END:                    |
   |-- HGETALL session:{sid} ---------->|
   |-- LRANGE session:{sid}:history --->|
   |   (read full history for DB persist)|
   |-- DEL session:{sid} ------------->|
   |-- DEL session:{sid}:history ------>|
   |                                     |
   |  ON POD RESTART (recovery):         |
   |-- HGETALL session:{sid} ---------->|
   |   (if exists -> session recoverable)|
   |-- LRANGE session:{sid}:history --->|
   |   (reload conversation state)       |
```

## 1.8 Full Turn Latency Budget

```
 TURN WITHOUT TOOLS (target: <500ms P95)
 =========================================

 Event                              Duration    Cumulative
 ------                             --------    ----------
 VAD endpoint detection             ~100ms      100ms
 STT finalization (last chunk)      ~100ms      200ms
 LLM first token                    ~150ms      350ms
 Sentence boundary accumulation     ~50ms       400ms
 TTS first audio chunk              ~100ms      500ms
 WebSocket send                     ~5ms        505ms
                                               --------
                                    TOTAL:      ~500ms


 TURN WITH ONE TOOL CALL (target: <800ms P95)
 ==============================================

 Event                              Duration    Cumulative
 ------                             --------    ----------
 VAD endpoint detection             ~100ms      100ms
 STT finalization                   ~100ms      200ms
 LLM to tool_call decision          ~200ms      400ms
 Tool execution (RAGFlow/MCP)       ~150ms      550ms
 LLM resume + first token           ~150ms      700ms
 TTS first audio chunk              ~100ms      800ms
 WebSocket send                     ~5ms        805ms
                                               --------
                                    TOTAL:      ~800ms


 TURN WITH PARALLEL TOOLS (target: <900ms P95)
 ===============================================

 Event                              Duration    Cumulative
 ------                             --------    ----------
 VAD + STT finalization              ~200ms      200ms
 LLM to tool_calls decision          ~200ms      400ms
 Parallel tool execution             ~200ms      600ms
   (max of concurrent tools)
 LLM resume + first token            ~150ms      750ms
 TTS first audio chunk               ~100ms      850ms
 WebSocket send                      ~5ms        855ms
                                                --------
                                     TOTAL:      ~855ms
```

## 1.9 Kafka Integration -- Lifecycle Events

```
 Agent Engine                    Kafka                     Consumers
   |                               |                          |
   |  ON session.started:          |                          |
   |-- PRODUCE ------------------>|                          |
   |   topic: agent.sessions       |                          |
   |          .lifecycle           |                          |
   |   {event: "started",          |                          |
   |    session_id, agent_id,      |--- billing consumer ---->|
   |    tenant_id, version,        |   (start usage meter)    |
   |    started_at}                |                          |
   |                               |--- analytics consumer -->|
   |                               |   (session count metric) |
   |                               |                          |
   |  ON session.turn_completed:   |                          |
   |-- PRODUCE ------------------>|                          |
   |   {event: "turn_completed",   |--- billing consumer ---->|
   |    session_id, turn_number,   |   (track STT/LLM/TTS    |
   |    stt_ms, llm_tokens,        |    usage per turn)       |
   |    tts_chars, tools_used,     |                          |
   |    latency_ms}                |--- analytics consumer -->|
   |                               |   (latency histogram)    |
   |                               |                          |
   |  ON session.ended:            |                          |
   |-- PRODUCE ------------------>|                          |
   |   {event: "ended",            |--- billing consumer ---->|
   |    session_id, total_turns,   |   (finalize usage)       |
   |    total_duration_ms,         |                          |
   |    total_llm_tokens,          |--- notification -------->|
   |    end_reason}                |   consumer               |
   |                               |   (webhook if configured)|
   |                               |                          |
   |  ON session.error:            |                          |
   |-- PRODUCE ------------------>|                          |
   |   {event: "error",            |--- notification -------->|
   |    session_id, error_code,    |   consumer               |
   |    error_message}             |   (alert if configured)  |
```

---

# 2. Database Schema

Database: `unifiedvoice_agent_engine`

All tables follow established conventions: VARCHAR(26) ULIDs for primary keys, VARCHAR(64) for tenant_id, TIMESTAMPTZ for all timestamps, JSONB for complex nested data, and the shared `update_updated_at()` trigger function.

## 2.1 Full DDL

```sql
-- =============================================================
-- Database: unifiedvoice_agent_engine
-- Migration: 001_create_agent_engine_tables.up.sql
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
-- Table: agents
-- Purpose: Core agent metadata. One row per agent.
-- =============================================================
CREATE TABLE IF NOT EXISTS agents (
    agent_id        VARCHAR(26) PRIMARY KEY,           -- ULID
    tenant_id       VARCHAR(64) NOT NULL,              -- tenant isolation
    created_by      VARCHAR(26) NOT NULL,              -- user_id who created
    name            VARCHAR(200) NOT NULL,
    description     TEXT DEFAULT '',
    status          VARCHAR(20) NOT NULL DEFAULT 'draft',
                    -- draft | deployed | paused | archived
    deployed_version INTEGER,                          -- currently live version number
    endpoint_slug   VARCHAR(100),                      -- unique per tenant for URL
    tags            TEXT[] DEFAULT '{}',                -- searchable tags
    settings        JSONB NOT NULL DEFAULT '{}',       -- agent-level settings:
                    -- {
                    --   "max_session_duration_s": 3600,
                    --   "max_turns_per_session": 100,
                    --   "max_concurrent_sessions": 10,
                    --   "greeting_text": "Hello! How can I help?",
                    --   "idle_timeout_s": 300,
                    --   "audio_format": "pcm_s16le",
                    --   "sample_rate": 16000
                    -- }
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agents_tenant ON agents(tenant_id);
CREATE INDEX idx_agents_tenant_status ON agents(tenant_id, status);
CREATE INDEX idx_agents_tenant_name ON agents(tenant_id, name);
CREATE UNIQUE INDEX idx_agents_tenant_slug ON agents(tenant_id, endpoint_slug)
    WHERE endpoint_slug IS NOT NULL;
CREATE INDEX idx_agents_created ON agents(created_at DESC);

CREATE TRIGGER trg_agents_updated_at
    BEFORE UPDATE ON agents
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();


-- =============================================================
-- Table: agent_versions
-- Purpose: Immutable versioned snapshots of agent graphs.
--          Each save creates a new version. The graph_data JSONB
--          holds the complete React Flow serialization.
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_versions (
    version_id      VARCHAR(26) PRIMARY KEY,           -- ULID
    agent_id        VARCHAR(26) NOT NULL REFERENCES agents(agent_id)
                        ON DELETE CASCADE,
    tenant_id       VARCHAR(64) NOT NULL,
    version         INTEGER NOT NULL,                  -- monotonic: 1, 2, 3...
    graph_data      JSONB NOT NULL,                    -- Full React Flow graph:
                    -- {
                    --   "nodes": [
                    --     {
                    --       "id": "node-1",
                    --       "type": "voiceTrigger",
                    --       "position": {"x": 100, "y": 200},
                    --       "data": {
                    --         "label": "Inbound Call",
                    --         "config": {
                    --           "protocol": "websocket",
                    --           "auth": "jwt"
                    --         }
                    --       }
                    --     },
                    --     {
                    --       "id": "node-2",
                    --       "type": "stt",
                    --       "position": {"x": 300, "y": 200},
                    --       "data": {
                    --         "label": "Speech to Text",
                    --         "config": {
                    --           "provider": "openai",
                    --           "model": "whisper-1",
                    --           "language": "auto",
                    --           "vad_sensitivity": 0.5,
                    --           "credential_id": "01JXYZ..."
                    --         }
                    --       }
                    --     }
                    --   ],
                    --   "edges": [
                    --     {
                    --       "id": "e1-2",
                    --       "source": "node-1",
                    --       "target": "node-2",
                    --       "type": "audio"
                    --     }
                    --   ],
                    --   "viewport": {"x": 0, "y": 0, "zoom": 1}
                    -- }
    node_count      INTEGER NOT NULL DEFAULT 0,
    edge_count      INTEGER NOT NULL DEFAULT 0,
    is_valid        BOOLEAN NOT NULL DEFAULT false,     -- set by validation
    validation_errors JSONB DEFAULT '[]',              -- [{node_id, message}]
    change_summary  TEXT DEFAULT '',                    -- human-readable diff
    created_by      VARCHAR(26) NOT NULL,              -- user_id who saved
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
    -- Note: no updated_at -- versions are immutable
);

CREATE UNIQUE INDEX idx_agent_versions_agent_version
    ON agent_versions(agent_id, version);
CREATE INDEX idx_agent_versions_tenant ON agent_versions(tenant_id);
CREATE INDEX idx_agent_versions_agent ON agent_versions(agent_id, created_at DESC);


-- =============================================================
-- Table: agent_sessions
-- Purpose: Track every voice session, active or historical.
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_sessions (
    session_id      VARCHAR(26) PRIMARY KEY,           -- ULID
    agent_id        VARCHAR(26) NOT NULL REFERENCES agents(agent_id),
    agent_version   INTEGER NOT NULL,                  -- snapshot version used
    tenant_id       VARCHAR(64) NOT NULL,
    user_id         VARCHAR(26),                       -- may be null for API-key auth
    caller_identity VARCHAR(200),                      -- external caller ID (phone, email, etc.)
    status          VARCHAR(20) NOT NULL DEFAULT 'connecting',
                    -- connecting | active | ended | error | recovered
    end_reason      VARCHAR(30),
                    -- user_hangup | idle_timeout | max_duration |
                    -- agent_hangup | error | pod_restart
    turn_count      INTEGER NOT NULL DEFAULT 0,
    total_duration_ms BIGINT NOT NULL DEFAULT 0,
    stt_duration_ms  BIGINT NOT NULL DEFAULT 0,        -- total STT processing time
    llm_tokens_used  INTEGER NOT NULL DEFAULT 0,       -- total LLM tokens (in+out)
    tts_characters   INTEGER NOT NULL DEFAULT 0,       -- total TTS characters
    tool_calls_count INTEGER NOT NULL DEFAULT 0,       -- total tool invocations
    avg_turn_latency_ms INTEGER,                       -- average turn latency
    client_info     JSONB DEFAULT '{}',                -- {ip, user_agent, sdk_version}
    error_message   TEXT,
    pod_id          VARCHAR(100),                      -- K8s pod name for debugging
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at        TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sessions_tenant ON agent_sessions(tenant_id);
CREATE INDEX idx_sessions_agent ON agent_sessions(agent_id, started_at DESC);
CREATE INDEX idx_sessions_tenant_status ON agent_sessions(tenant_id, status);
CREATE INDEX idx_sessions_status ON agent_sessions(status)
    WHERE status IN ('connecting', 'active');
CREATE INDEX idx_sessions_started ON agent_sessions(started_at DESC);
CREATE INDEX idx_sessions_agent_version ON agent_sessions(agent_id, agent_version);

CREATE TRIGGER trg_sessions_updated_at
    BEFORE UPDATE ON agent_sessions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();


-- =============================================================
-- Table: agent_session_turns
-- Purpose: Per-turn conversation history within a session.
--          Persisted on session end (bulk insert from Redis).
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_session_turns (
    turn_id         VARCHAR(26) PRIMARY KEY,           -- ULID
    session_id      VARCHAR(26) NOT NULL REFERENCES agent_sessions(session_id)
                        ON DELETE CASCADE,
    tenant_id       VARCHAR(64) NOT NULL,
    turn_number     INTEGER NOT NULL,                  -- 1, 2, 3...
    user_text       TEXT,                              -- user utterance (STT result)
    agent_text      TEXT,                              -- agent response (LLM output)
    was_interrupted BOOLEAN NOT NULL DEFAULT false,     -- barge-in occurred
    interrupted_at_char INTEGER,                       -- char position of interruption
    tool_calls      JSONB DEFAULT '[]',                -- [{tool_name, args, result,
                    --                                     duration_ms, status}]
    stt_latency_ms  INTEGER,                           -- VAD-end to final transcript
    llm_latency_ms  INTEGER,                           -- request to first token
    tts_latency_ms  INTEGER,                           -- text to first audio byte
    total_latency_ms INTEGER,                          -- VAD-end to first audio byte
    llm_tokens_in   INTEGER,                           -- tokens sent to LLM
    llm_tokens_out  INTEGER,                           -- tokens received from LLM
    tts_characters  INTEGER,                           -- characters sent to TTS
    started_at      TIMESTAMPTZ NOT NULL,
    completed_at    TIMESTAMPTZ
);

CREATE INDEX idx_turns_session ON agent_session_turns(session_id, turn_number);
CREATE INDEX idx_turns_tenant ON agent_session_turns(tenant_id);
CREATE INDEX idx_turns_started ON agent_session_turns(started_at DESC);


-- =============================================================
-- Table: agent_credentials
-- Purpose: Encrypted credentials for external services.
--          Referenced by ID in graph_data config, never
--          stored in the graph JSON itself.
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_credentials (
    credential_id   VARCHAR(26) PRIMARY KEY,           -- ULID
    tenant_id       VARCHAR(64) NOT NULL,
    name            VARCHAR(200) NOT NULL,             -- human-readable label
    credential_type VARCHAR(30) NOT NULL,
                    -- mcp_server | ragflow | llm_provider |
                    -- stt_provider | tts_provider
    provider        VARCHAR(50) NOT NULL,              -- "openai", "ragflow",
                    --                                    "custom-mcp", etc.
    encrypted_data  BYTEA NOT NULL,                    -- AES-256-GCM encrypted:
                    -- {
                    --   "api_key": "sk-...",
                    --   "base_url": "https://...",
                    --   "extra": {}
                    -- }
    connection_config JSONB DEFAULT '{}',              -- Non-secret config:
                    -- {
                    --   "transport": "stdio|sse|streamable_http",
                    --   "command": "npx",
                    --   "args": ["-y", "@mcp/server"],
                    --   "timeout_s": 5,
                    --   "max_retries": 3,
                    --   "health_check_url": "..."
                    -- }
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
                    -- active | revoked | expired
    last_verified_at TIMESTAMPTZ,                     -- last successful health check
    created_by      VARCHAR(26) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_credentials_tenant ON agent_credentials(tenant_id);
CREATE INDEX idx_credentials_tenant_type ON agent_credentials(tenant_id, credential_type);
CREATE INDEX idx_credentials_tenant_provider ON agent_credentials(tenant_id, provider);

CREATE TRIGGER trg_credentials_updated_at
    BEFORE UPDATE ON agent_credentials
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();


-- =============================================================
-- Table: agent_templates
-- Purpose: Pre-built agent templates that users can clone.
--          Seeded by migration, editable by admins.
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_templates (
    template_id     VARCHAR(26) PRIMARY KEY,           -- ULID
    name            VARCHAR(200) NOT NULL,
    description     TEXT DEFAULT '',
    category        VARCHAR(50) NOT NULL,              -- blank | customer_support |
                    --                                    survey | sales
    graph_data      JSONB NOT NULL,                    -- Same format as agent_versions
    thumbnail_url   TEXT,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    sort_order      INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_templates_active ON agent_templates(is_active, sort_order);
```

## 2.2 Down Migration

```sql
-- =============================================================
-- Migration: 001_create_agent_engine_tables.down.sql
-- =============================================================

DROP TABLE IF EXISTS agent_session_turns CASCADE;
DROP TABLE IF EXISTS agent_sessions CASCADE;
DROP TABLE IF EXISTS agent_versions CASCADE;
DROP TABLE IF EXISTS agent_credentials CASCADE;
DROP TABLE IF EXISTS agent_templates CASCADE;
DROP TABLE IF EXISTS agents CASCADE;
```

## 2.3 Entity Relationship Summary

```
 agents (1) ----< agent_versions (N)
   |                    (immutable snapshots)
   |
   +----< agent_sessions (N)
              |
              +----< agent_session_turns (N)
                         (bulk-inserted on session end)

 agent_credentials (referenced by ID in graph_data.nodes[].data.config.credential_id)
    |
    +-- Not a foreign key in agent_versions -- graph references credential_id
        as a string. Validation at deploy time ensures credentials exist.

 agent_templates (standalone -- cloned into agents on use)
```

## 2.4 init-databases.sql Addition

The following line must be added to `scripts/init-databases.sql`:

```sql
CREATE DATABASE unifiedvoice_agent_engine;
```

Followed by the `update_updated_at()` function creation pattern for that database, identical to all existing databases.

---

# 3. Component Architecture

## 3.1 Backend -- Agent Engine Service Directory Structure

Following the established pattern from `services/orchestrator/` and `services/streaming-stt/`:

```
services/agent-engine/
    cmd/server/
        main.go                          -- Entry point (follows orchestrator pattern)
    internal/
        domain/
            models.go                    -- Agent, AgentVersion, Session, Turn,
                                         -- Credential, NodeType, EdgeType
            graph.go                     -- GraphDefinition, Node, Edge,
                                         -- NodeConfig, validation types
            session.go                   -- SessionState, ConversationMemory,
                                         -- SessionVariables
            messages.go                  -- WebSocket message types:
                                         -- SessionStarted, AudioChunk,
                                         -- PartialSTT, FinalSTT, TTSChunk,
                                         -- BargeIn, SessionEnd, ErrorMessage,
                                         -- TraceEvent
        handler/
            http_handler.go              -- REST: Agent CRUD, version mgmt,
                                         -- session list, credential CRUD,
                                         -- template list, analytics endpoints
            ws_handler.go                -- WebSocket: connection upgrade,
                                         -- auth, session lifecycle,
                                         -- binary audio frame routing,
                                         -- JSON control message routing
                                         -- (follows streaming-stt/ws_handler.go)
        service/
            agent_service.go             -- AgentService: Create, Get, Update,
                                         -- Delete, List, Deploy, Pause,
                                         -- SaveVersion, ListVersions, Clone
            session_manager.go           -- SessionManager: CreateSession,
                                         -- EndSession, RecoverSession,
                                         -- ListActive, cleanup goroutine
            graph_engine.go              -- GraphExecutionEngine:
                                         -- LoadGraph, ExecuteTurn,
                                         -- RouteAudioChunk, HandleBargeIn,
                                         -- EvaluateConditional
            credential_service.go        -- CredentialService: CRUD with
                                         -- encrypt/decrypt, health check,
                                         -- rotation
        provider/
            provider.go                  -- Provider interfaces:
                                         -- STTStreamingProvider,
                                         -- LLMStreamingProvider,
                                         -- TTSStreamingProvider
            stt_openai.go                -- OpenAI Whisper streaming impl
            stt_local.go                 -- Local faster-whisper via gRPC
            llm_openai.go                -- OpenAI Chat Completions streaming
            llm_vertex.go                -- Vertex AI streaming
            llm_local.go                 -- Local vLLM/Ollama streaming
            tts_openai.go                -- OpenAI TTS streaming
            tts_piper.go                 -- Piper TTS (local)
            tts_elevenlabs.go            -- ElevenLabs streaming
            factory.go                   -- ProviderFactory: create provider
                                         -- from graph node config
        integration/
            mcp_client.go                -- Custom Go MCP client:
                                         -- Transport interface,
                                         -- StdioTransport (exec + stdin/stdout),
                                         -- SSETransport (HTTP SSE),
                                         -- StreamableHTTPTransport
                                         -- Methods: Initialize, ListTools,
                                         -- CallTool, ListResources,
                                         -- ReadResource, Close
            mcp_pool.go                  -- MCPConnectionPool:
                                         -- per-agent connection reuse,
                                         -- lifecycle management,
                                         -- circuit breaker
            ragflow_client.go            -- RAGFlowClient:
                                         -- ListDatasets, Retrieve,
                                         -- CreateSession, Converse,
                                         -- DeleteSession, HealthCheck,
                                         -- circuit breaker
        repository/
            agent_repo.go                -- PostgresPipelineRepo pattern:
                                         -- pgxpool-based, JSONB marshal/
                                         -- unmarshal for graph_data
            session_repo.go              -- Session persistence (PostgreSQL)
            credential_repo.go           -- Credential CRUD with BYTEA
            template_repo.go             -- Template listing
            repository.go                -- Interface definitions
        consumer/
            lifecycle_producer.go        -- Kafka producer for
                                         -- agent.sessions.lifecycle topic
                                         -- (follows orchestrator pattern)
    config.yaml                          -- Service configuration
    Dockerfile                           -- Multi-stage build (follows orchestrator)
    go.mod
    go.sum
```

## 3.2 Backend -- Key Interface Definitions

```
 +------------------------------------------------------------------+
 |                    HANDLER LAYER                                   |
 |                                                                    |
 |  HTTPHandler                          WSHandler                    |
 |  - RegisterRoutes(router, jwt, rl)    - handleConnect()            |
 |  - listAgents()      POST /agents     - auth via query param JWT   |
 |  - getAgent()         GET /agents/:id - upgrade to WebSocket       |
 |  - createAgent()      PUT /agents/:id - binary frame -> audio pipe |
 |  - updateAgent()      DEL /agents/:id - JSON frame -> control msg  |
 |  - deleteAgent()                      - session cleanup on close   |
 |  - deployAgent()      POST /agents/:id/deploy                     |
 |  - pauseAgent()       POST /agents/:id/pause                     |
 |  - saveVersion()      POST /agents/:id/versions                  |
 |  - listVersions()     GET  /agents/:id/versions                  |
 |  - rollbackVersion()  POST /agents/:id/rollback                  |
 |  - listSessions()     GET  /agents/:id/sessions                  |
 |  - getSession()       GET  /sessions/:sid                        |
 |  - getSessionTurns()  GET  /sessions/:sid/turns                  |
 |  - crudCredentials()  /credentials/*                              |
 |  - listTemplates()    GET  /templates                             |
 |  - testConnection()   POST /credentials/:id/test                 |
 |                                                                    |
 |  WebSocket endpoint:                                               |
 |    GET /v1/agents/:agent_id/connect?token=jwt&version=N           |
 +-----+--------------------------------------------+---------------+
       |                                            |
       v                                            v
 +------------------------------------------------------------------+
 |                    SERVICE LAYER                                   |
 |                                                                    |
 |  AgentService                SessionManager                       |
 |  - Create(ctx, req)          - CreateSession(ctx, agentID, user)  |
 |  - Get(ctx, tenantID, id)    - EndSession(ctx, sessionID, reason) |
 |  - Update(ctx, req)          - RecoverSession(ctx, sessionID)     |
 |  - Delete(ctx, tenantID, id) - GetActive(ctx, agentID)            |
 |  - List(ctx, tenantID, f)    - CleanupStale(ctx)                  |
 |  - Deploy(ctx, id, ver)      - SessionCount() int                 |
 |  - Pause(ctx, id)                                                 |
 |  - SaveVersion(ctx, req)     GraphExecutionEngine                 |
 |  - ListVersions(ctx, id)     - LoadGraph(ctx, graphData)          |
 |  - Clone(ctx, id)            - ExecuteTurn(ctx, session, text)    |
 |                               - RouteAudioChunk(ctx, sess, data)  |
 |  CredentialService            - HandleBargeIn(ctx, session)        |
 |  - Create(ctx, req)          - Shutdown(ctx, session)             |
 |  - Get(ctx, id) (decrypted)                                       |
 |  - List(ctx, tenantID)                                            |
 |  - Update(ctx, req)                                               |
 |  - Delete(ctx, id)                                                |
 |  - TestConnection(ctx, id)                                        |
 +-----+----------+---+---+-----+-----------+-----------------------+
       |          |   |   |     |           |
       v          v   v   v     v           v
 +------------------------------------------------------------------+
 |                    PROVIDER LAYER                                  |
 |                                                                    |
 |  STTStreamingProvider (interface)                                  |
 |  - StartStream(ctx, cfg) (StreamHandle, error)                    |
 |  - SendAudio(handle, chunk) (*PartialResult, *FinalResult, error) |
 |  - EndStream(handle) (*FinalResult, error)                        |
 |  - Close(handle)                                                  |
 |                                                                    |
 |  Implementations: OpenAISTT, LocalWhisperSTT                     |
 |                                                                    |
 |  LLMStreamingProvider (interface)                                  |
 |  - StreamCompletion(ctx, messages, tools) (<-chan LLMChunk, error) |
 |    LLMChunk = TextDelta | ToolCallDelta | Done | Error            |
 |                                                                    |
 |  Implementations: OpenAILLM, VertexLLM, LocalLLM                 |
 |                                                                    |
 |  TTSStreamingProvider (interface)                                  |
 |  - Synthesize(ctx, text, cfg) (<-chan []byte, error)               |
 |    (returns channel of PCM audio chunks)                           |
 |                                                                    |
 |  Implementations: OpenAITTS, PiperTTS, ElevenLabsTTS             |
 +------------------------------------------------------------------+
       |          |
       v          v
 +------------------------------------------------------------------+
 |                    INTEGRATION LAYER                               |
 |                                                                    |
 |  MCPClient                              RAGFlowClient             |
 |  - Initialize(ctx, serverURI,           - ListDatasets(ctx)       |
 |    transport) error                     - Retrieve(ctx, req)      |
 |  - ListTools(ctx)                         RetrievalResult          |
 |    []ToolDefinition                     - HealthCheck(ctx) error   |
 |  - CallTool(ctx, name,                 - Close()                  |
 |    args) (ToolResult, error)                                      |
 |  - Close()                                                        |
 |                                         MCPConnectionPool         |
 |  Transport interface:                   - Get(serverURI)          |
 |  - Send(msg) error                       MCPClient                |
 |  - Receive() (msg, error)              - Release(client)          |
 |  - Close() error                       - CloseAll()               |
 |                                                                    |
 |  StdioTransport: exec.Cmd + stdin/stdout pipes                   |
 |  SSETransport: HTTP client + SSE reader                           |
 |  StreamableHTTPTransport: HTTP POST + streaming response          |
 +------------------------------------------------------------------+
       |
       v
 +------------------------------------------------------------------+
 |                    REPOSITORY LAYER                                |
 |                                                                    |
 |  AgentRepo (interface)                                            |
 |  - Create(ctx, agent) error                                       |
 |  - GetByID(ctx, tenantID, agentID) (*Agent, error)                |
 |  - Update(ctx, agent) error                                       |
 |  - Delete(ctx, tenantID, agentID) error                           |
 |  - ListByTenant(ctx, tenantID, filter) ([]Agent, int, error)      |
 |                                                                    |
 |  VersionRepo (interface)                                          |
 |  - Create(ctx, version) error                                     |
 |  - GetByAgentAndVersion(ctx, agentID, ver) (*AgentVersion, error) |
 |  - ListByAgent(ctx, agentID) ([]AgentVersion, error)              |
 |  - CountByAgent(ctx, agentID) (int, error)                        |
 |                                                                    |
 |  SessionRepo (interface)                                          |
 |  - Create(ctx, session) error                                     |
 |  - Update(ctx, session) error                                     |
 |  - GetByID(ctx, sessionID) (*AgentSession, error)                 |
 |  - ListByAgent(ctx, agentID, filter) ([]AgentSession, int, error) |
 |  - BulkInsertTurns(ctx, turns []SessionTurn) error                |
 |                                                                    |
 |  CredentialRepo (interface)                                       |
 |  - Create(ctx, cred) error                                        |
 |  - GetByID(ctx, tenantID, credID) (*Credential, error)            |
 |  - ListByTenant(ctx, tenantID) ([]Credential, error)              |
 |  - Update(ctx, cred) error                                        |
 |  - Delete(ctx, tenantID, credID) error                            |
 |                                                                    |
 |  All implementations: pgxpool + JSONB marshal (same pattern       |
 |  as services/orchestrator/internal/repository/postgres_pipeline.go)|
 +------------------------------------------------------------------+
```

## 3.3 Backend -- main.go Startup Sequence

Following the exact pattern from `services/orchestrator/cmd/server/main.go`:

```
main()
  |
  +-- pkgconfig.MustLoad[Config]("AGENT_ENGINE", configPath)
  |
  +-- observability.Init(cfg.Obs)  // service_name: "agent-engine"
  |
  +-- database.NewPool(ctx, cfg.Database)
  |     // connects to unifiedvoice_agent_engine
  |
  +-- database.Migrate(cfg.Database.DSN(), "migrations/agent-engine")
  |
  +-- Load JWT public key -> pkgauth.NewLocalJWTValidator(...)
  |
  +-- cache.New(cfg.Redis)
  |     // Redis for session state
  |
  +-- DI wiring:
  |     agentRepo     := repository.NewPostgresAgentRepo(pool)
  |     versionRepo   := repository.NewPostgresVersionRepo(pool)
  |     sessionRepo   := repository.NewPostgresSessionRepo(pool)
  |     credentialRepo := repository.NewPostgresCredentialRepo(pool)
  |     templateRepo  := repository.NewPostgresTemplateRepo(pool)
  |
  |     lifecycleProducer := NewKafkaLifecycleProducer(cfg.Kafka.Brokers)
  |
  |     agentSvc    := service.NewAgentService(agentRepo, versionRepo, redisCache)
  |     credSvc     := service.NewCredentialService(credentialRepo, cfg.EncryptionKey)
  |     sessionMgr  := service.NewSessionManager(sessionRepo, redisCache,
  |                        lifecycleProducer, cfg.MaxConcurrentSessions)
  |     graphEngine := service.NewGraphExecutionEngine(credSvc, sessionMgr)
  |
  +-- HTTP handler (Agent CRUD, sessions, credentials, templates)
  |     httpHandler := handler.NewHTTPHandler(agentSvc, credSvc, sessionMgr, templateRepo)
  |
  +-- WebSocket handler (live voice sessions)
  |     wsHandler := handler.NewWSHandler(agentSvc, graphEngine, sessionMgr)
  |
  +-- Session cleanup goroutine (auto-close stale sessions, like step_reaper.go)
  |     go sessionMgr.RunCleanup(ctx, 30*time.Second)
  |
  +-- gin.New() + routes + health + metrics
  |     httpHandler.RegisterRoutes(router, jwtValidator, rateLimiter)
  |     wsHandler.RegisterRoutes(router, jwtValidator)
  |
  +-- http.Server{Addr: ":8097", ReadTimeout: 0 (WebSocket)}
  |     // ReadTimeout: 0 follows streaming-stt pattern for long-lived WS
  |
  +-- Graceful shutdown: cancel ctx -> close WS connections ->
       flush sessions to DB -> close Redis -> close Kafka -> srv.Shutdown()
```

## 3.4 Backend -- config.yaml

```yaml
server:
  port: 8097
  mode: debug

database:
  host: localhost
  port: 5433
  database: unifiedvoice_agent_engine
  user: unifiedvoice
  password: dev_password
  max_conns: 30        # higher than other services (long-lived sessions)
  min_conns: 10

obs:
  service_name: agent-engine
  environment: dev
  log_level: info

redis:
  addrs:
    - localhost:6380

kafka:
  brokers:
    - localhost:9094
  lifecycle_topic: agent.sessions.lifecycle
  group_id: agent-engine

jwt:
  public_key_path: .keys/jwt-public.pem
  issuer: unifiedvoice
  audience: unifiedvoice-api

encryption:
  key_path: .keys/agent-encryption.key   # AES-256 key for credentials

session:
  max_concurrent: 50                     # per pod
  max_duration_s: 7200                   # 2 hours hard limit
  idle_timeout_s: 300                    # 5 min inactivity
  cleanup_interval_s: 30

providers:
  stt:
    default: openai
    openai:
      api_key_env: OPENAI_API_KEY        # from Vault
    local:
      base_url: http://faster-whisper:8080
  llm:
    default: openai
    openai:
      api_key_env: OPENAI_API_KEY
    local:
      base_url: http://vllm:8000
  tts:
    default: openai
    openai:
      api_key_env: OPENAI_API_KEY
    piper:
      base_url: http://piper:5000
```

## 3.5 Frontend -- Route and Component Architecture

```
web/src/app/(portal)/
    agents/
        page.tsx                         -- Agent list page (grid/table view)
        [id]/
            page.tsx                     -- Canvas editor (React Flow workspace)
            sessions/
                page.tsx                 -- Session history for this agent
```

```
web/src/components/agents/
    agent-list.tsx                    -- Grid of agent cards with status badges
    agent-card.tsx                    -- Single agent card (name, status, sessions)
    create-agent-dialog.tsx          -- New agent dialog (name, description, template)

    canvas/
        canvas-workspace.tsx         -- Main React Flow canvas container
                                     -- Wraps ReactFlowProvider, handles
                                     -- save/load, undo/redo
        node-palette.tsx             -- Left sidebar: draggable node types
                                     -- grouped by category
        node-config-panel.tsx        -- Right slide-out panel for selected
                                     -- node configuration (not modal)
        canvas-toolbar.tsx           -- Top bar: save, deploy, undo, redo,
                                     -- zoom controls, validation status
        minimap-panel.tsx            -- React Flow MiniMap wrapper

    nodes/
        voice-trigger-node.tsx       -- Custom RF node: Voice Trigger
        stt-node.tsx                 -- Custom RF node: STT
        llm-brain-node.tsx           -- Custom RF node: LLM Brain
        tts-node.tsx                 -- Custom RF node: TTS
        ragflow-node.tsx             -- Custom RF node: RAGFlow
        mcp-tool-node.tsx            -- Custom RF node: MCP Tool
        conditional-node.tsx         -- Custom RF node: Conditional
        variable-node.tsx            -- Custom RF node: Variable
        conversation-memory-node.tsx -- Custom RF node: Conversation Memory
        human-handoff-node.tsx       -- Custom RF node: Human Handoff
        function-node.tsx            -- Custom RF node: Function
        base-agent-node.tsx          -- Shared node wrapper (status indicator,
                                     -- port definitions, selection highlight)

    edges/
        audio-edge.tsx               -- Custom edge: animated waveform
        text-edge.tsx                -- Custom edge: dotted text flow
        tool-edge.tsx                -- Custom edge: dashed tool connection

    test-panel/
        test-panel.tsx               -- Inline test panel (right drawer)
        test-audio-controls.tsx      -- Mic button, volume meter
        test-transcript.tsx          -- Live transcript display
        test-trace-overlay.tsx       -- Execution trace: highlights active
                                     -- nodes, shows latencies

    sessions/
        session-list.tsx             -- Session history table
        session-detail.tsx           -- Single session: turns, latencies
        session-player.tsx           -- Replay conversation turns

    credentials/
        credential-manager.tsx       -- List/create/edit credentials
        credential-form.tsx          -- Credential creation form
```

## 3.6 Frontend -- Hooks

Following the established pattern from `web/src/hooks/use-*.ts`:

```
web/src/hooks/
    use-agents.ts                    -- useAgents(filters): list agents
                                     -- useAgent(id): single agent
                                     -- useCreateAgent(): mutation
                                     -- useUpdateAgent(): mutation
                                     -- useDeleteAgent(): mutation
                                     -- useDeployAgent(): mutation
                                     -- usePauseAgent(): mutation
                                     -- useCloneAgent(): mutation
                                     -- (TanStack Query, same pattern as use-jobs.ts)

    use-agent-canvas.ts              -- useAgentCanvas(agentId):
                                     -- nodes, edges, onNodesChange,
                                     -- onEdgesChange, onConnect,
                                     -- addNode, removeNode,
                                     -- selectedNode, setSelectedNode,
                                     -- saveVersion(), loadVersion(),
                                     -- undo(), redo(), canUndo, canRedo,
                                     -- isDirty, validationErrors,
                                     -- deployedVersion
                                     -- (Zustand store for canvas state)

    use-agent-test.ts                -- useAgentTest(agentId):
                                     -- Similar to use-streaming-stt.ts but
                                     -- bidirectional: sends audio, receives
                                     -- audio + JSON control messages.
                                     -- connect(), disconnect(),
                                     -- isConnected, isRecording,
                                     -- sessionId, transcript (turns),
                                     -- partial, agentAudio (playback),
                                     -- traceEvents (for overlay),
                                     -- latencyMs

    use-agent-sessions.ts            -- useAgentSessions(agentId, filters):
                                     -- list sessions
                                     -- useAgentSession(sessionId):
                                     -- single session detail
                                     -- useSessionTurns(sessionId):
                                     -- conversation turns

    use-agent-credentials.ts         -- useCredentials(): list
                                     -- useCreateCredential(): mutation
                                     -- useUpdateCredential(): mutation
                                     -- useDeleteCredential(): mutation
                                     -- useTestCredential(): mutation
```

## 3.7 Frontend -- API Client

Following the pattern from `web/src/lib/api/tts.ts`:

```
web/src/lib/api/
    agents.ts                        -- fetchAgents(filters): GET /agents
                                     -- fetchAgent(id): GET /agents/:id
                                     -- createAgent(req): POST /agents
                                     -- updateAgent(id, req): PUT /agents/:id
                                     -- deleteAgent(id): DELETE /agents/:id
                                     -- deployAgent(id, version): POST /agents/:id/deploy
                                     -- pauseAgent(id): POST /agents/:id/pause
                                     -- saveVersion(id, graphData): POST /agents/:id/versions
                                     -- fetchVersions(id): GET /agents/:id/versions
                                     -- rollbackVersion(id, version): POST /agents/:id/rollback
                                     -- cloneAgent(id): POST /agents/:id/clone
                                     -- fetchSessions(agentId, filters): GET /agents/:id/sessions
                                     -- fetchSession(sessionId): GET /sessions/:id
                                     -- fetchSessionTurns(sessionId): GET /sessions/:id/turns
                                     -- fetchTemplates(): GET /templates
                                     -- All use apiClient from client.ts
```

New types in `web/src/lib/api/types.ts`:

```typescript
// Agent domain types
export interface Agent {
  agent_id: string;
  tenant_id: string;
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

export interface AgentSession { ... }
export interface SessionTurn { ... }
export interface AgentCredential { ... }
export interface AgentTemplate { ... }
```

## 3.8 Frontend -- Canvas State Management (Zustand)

```
web/src/stores/
    agent-canvas-store.ts            -- Zustand store for canvas state
                                     -- Manages: nodes, edges, selectedNodeId,
                                     -- undoStack, redoStack, isDirty,
                                     -- validationErrors
                                     --
                                     -- Actions:
                                     -- setNodes, setEdges,
                                     -- addNode, removeNode, updateNodeConfig,
                                     -- addEdge, removeEdge,
                                     -- selectNode, deselectNode,
                                     -- pushUndo, undo, redo,
                                     -- markClean, validate,
                                     -- loadFromVersion, serializeForSave
```

## 3.9 Frontend -- Sidebar Update

A new nav item must be added to `web/src/components/layout/sidebar.tsx`:

```typescript
// Add to navItems array (between "TTS" and "Analytics"):
{ label: "Agents", href: "/agents", icon: Bot }
// Import: Bot from "lucide-react"
```

## 3.10 Proto Definitions

Following the pattern from `proto/orchestrator/v1/orchestrator.proto`:

```
proto/agent/v1/agent.proto

    Package: unifiedvoice.agent.v1
    Go package: github.com/unifiedvoice/proto/gen/agent/v1;agentv1

    Messages:
    - AgentSessionLifecycleEvent  (published to agent.sessions.lifecycle)
      Fields: event_type, session_id, agent_id, tenant_id,
              agent_version, turn_count, total_duration_ms,
              stt_duration_ms, llm_tokens_used, tts_characters,
              tool_calls_count, end_reason, error_message, timestamp

    - AgentSessionTurnEvent       (published per turn for billing)
      Fields: session_id, agent_id, tenant_id, turn_number,
              stt_latency_ms, llm_latency_ms, tts_latency_ms,
              llm_tokens_in, llm_tokens_out, tts_characters,
              tools_used (repeated string), timestamp
```

## 3.11 Infrastructure -- Kubernetes Manifests

New files following existing patterns:

```
deployments/k8s/base/services.yaml
    -- Append agent-engine Deployment + Service:
    -- Deployment: agent-engine
    --   initContainers: wait-postgres, wait-kafka
    --   containers:
    --     image: unifiedvoice/agent-engine:latest
    --     port: 8097
    --     env: AGENT_ENGINE_CONFIG_PATH, AGENT_ENGINE_MIGRATIONS_PATH
    --     volumeMounts: config (ConfigMap), jwt-keys (Secret),
    --                   encryption-key (Secret)
    --     resources:
    --       requests: 256Mi / 200m
    --       limits: 1Gi / 1000m    (higher than others -- long-lived sessions)
    --     readinessProbe: /healthz
    --   volumes: agent-engine-config ConfigMap, jwt-keys Secret,
    --            agent-encryption-key Secret
    -- Service: agent-engine, port 8097, ClusterIP

deployments/k8s/base/configmaps.yaml
    -- Append: agent-engine-config ConfigMap with config.yaml

deployments/k8s/base/hpa.yaml
    -- Append: agent-engine-hpa
    --   minReplicas: 2
    --   maxReplicas: 8
    --   metrics: CPU 70% (matches streaming-stt pattern)
    --   Note: future custom metric on active WebSocket connections

deployments/k8s/base/pdb.yaml
    -- Append: agent-engine-pdb
    --   minAvailable: 1

deployments/k8s/ingress/ingress-agent-engine.yaml
    -- New file following ingress-streaming-stt.yaml pattern:
    --   annotations:
    --     proxy-read-timeout: "14400"    (4h for long WS sessions)
    --     proxy-send-timeout: "14400"
    --     websocket-services: "agent-engine"
    --     limit-connections: "100"
    --     CORS headers (same as streaming-stt)
    --   rules:
    --     /v1/agents -> agent-engine:8097
```

## 3.12 Infrastructure -- Dockerfile

Following `services/orchestrator/Dockerfile`:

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

FROM gcr.io/distroless/static-debian12

COPY --from=builder /agent-engine-server /agent-engine-server
COPY services/agent-engine/config.yaml /config.yaml
COPY migrations/agent-engine/ /migrations/agent-engine/

ENV AGENT_ENGINE_CONFIG_PATH=/config.yaml
ENV AGENT_ENGINE_MIGRATIONS_PATH=/migrations/agent-engine

EXPOSE 8097

ENTRYPOINT ["/agent-engine-server"]
```

## 3.13 Infrastructure -- Kafka Topics

New topic to be created:

```
agent.sessions.lifecycle
  - Partitions: 6
  - Replication factor: 3
  - Retention: 7 days
  - Consumer groups: billing, analytics, notification
```

This follows the same pattern as `jobs.lifecycle` in the existing orchestrator.

## 3.14 Shared Package -- pkg/agent/

Extracted from `services/orchestrator/internal/agent/` to allow both services to share routing/quality/recovery logic:

```
pkg/agent/
    agent.go          -- Agent interface, Decision struct, Action constants
                      -- (moved from services/orchestrator/internal/agent/agent.go)
    routing.go        -- RoutingAgent implementation
    quality.go        -- QualityAgent implementation
    recovery.go       -- RecoveryAgent implementation
    manager.go        -- AgentManager (registry of agents)
```

The orchestrator's `internal/agent/` imports would change to `pkg/agent/`. The agent-engine service imports the same package for consistent routing and recovery logic when selecting STT/LLM/TTS providers.

## 3.15 go.work Update

Add to the existing `go.work`:

```
use ./services/agent-engine
```

---

## Implementation Sequencing

The work should proceed in this order of dependencies:

1. **Database and infrastructure**: Create migration files, update init-databases.sql, add Dockerfile, update docker-compose if needed, add K8s manifests. This unblocks all backend work.

2. **Repository layer**: Implement AgentRepo, VersionRepo, SessionRepo, CredentialRepo following the postgres_pipeline.go pattern. This is pure data access with no domain logic.

3. **Domain models and proto**: Define all structs in domain/, create proto/agent/v1/agent.proto, generate Go code. This unblocks service layer.

4. **Service layer -- Agent CRUD**: AgentService, CredentialService, template listing. This enables the frontend to start building the agent list and canvas pages.

5. **Integration layer -- MCP Client**: Custom Go MCP client with stdio/SSE/StreamableHTTP transports, connection pooling, circuit breaker. This is the highest-risk component (no existing Go SDK) and should start early.

6. **Integration layer -- RAGFlow Client**: REST API client for RAGFlow retrieval. Lower risk (standard HTTP client).

7. **Provider layer**: STTStreamingProvider, LLMStreamingProvider, TTSStreamingProvider interfaces and at least one implementation each (OpenAI). This unblocks the graph engine.

8. **Graph Execution Engine**: The core orchestration logic -- audio routing, LLM streaming with tool calls, barge-in handling, conversation memory, session state in Redis. This is the most complex component.

9. **WebSocket handler**: Connection upgrade, authentication, audio frame routing, control messages. Follows the streaming-stt ws_handler.go pattern closely.

10. **Kafka lifecycle producer**: Session events to billing/analytics/notification. Simple producer following existing patterns.

11. **Frontend -- API client and types**: agents.ts, types additions. Unblocks all frontend hooks and components.

12. **Frontend -- Agent list page**: /agents route, agent cards, create dialog.

13. **Frontend -- Canvas workspace**: React Flow integration, node palette, node config panel, custom node components, edge components. This is the largest frontend component.

14. **Frontend -- Canvas state management**: Zustand store, undo/redo, dirty tracking, validation.

15. **Frontend -- Test panel**: Bidirectional WebSocket (extends use-streaming-stt.ts pattern), audio playback, transcript display, execution trace overlay.

16. **Frontend -- Session history**: Session list and detail pages.

17. **pkg/agent/ extraction**: Extract shared agent logic from orchestrator. Lower priority since agent-engine can initially have its own provider selection logic.

---

## Critical Reference Files

| File | Purpose |
|------|---------|
| `services/streaming-stt/internal/handler/ws_handler.go` | WebSocket handler pattern (auth, upgrade, binary/text loop, cleanup) |
| `services/orchestrator/cmd/server/main.go` | Service bootstrap template (DI, config, JWT, graceful shutdown) |
| `migrations/orchestrator/001_create_orchestrator_tables.up.sql` | DDL conventions (ULIDs, JSONB, triggers, index naming) |
| `web/src/hooks/use-streaming-stt.ts` | Bidirectional WebSocket hook (AudioContext, PCM, WS messages) |
| `web/src/lib/api/types.ts` | TypeScript domain type conventions |
| `services/orchestrator/internal/repository/postgres_pipeline.go` | Repository pattern (pgxpool, JSONB marshal) |
| `deployments/k8s/ingress/ingress-streaming-stt.yaml` | WebSocket ingress configuration |
| `services/orchestrator/Dockerfile` | Multi-stage distroless Dockerfile pattern |
