# Advanced Agent Node — Requirements & Scoping Document

## UnifiedVoice — Visual Voice Agent Builder

**Status:** Implemented  
**Date:** 2026-06-29  
**Version:** 1.0  
**Implementation Completed:** 2026-06-29 — All 19 milestones delivered, 147/147 E2E tests passing on Kind cluster  
**Depends On:** [Modular Blueprint v1.1](./PHASE-1-MODULAR-BLUEPRINT.md), [Requirements Gathering](./PHASE-2-REQUIREMENTS-GATHERING.md)

> **Legend:** Priority — **P0** = must-have for initial release, **P1** = important but can follow, **P2** = future enhancement.

---

## 1. Executive Summary

UnifiedVoice today is a **batch audio processing platform**: users upload files, a Kafka-driven pipeline processes them through STT/diarization/translation/enrichment steps, and users view transcripts. The existing streaming STT (`/live`) is one-directional — audio in, text out — with no LLM reasoning, tool execution, or TTS response loop.

**Advanced Agent Node** introduces a fundamentally different paradigm: **real-time, bidirectional voice agents** that reason, retrieve knowledge, execute tools, and speak back — all within a single conversational turn. Users design these agents visually on a drag-and-drop canvas, then deploy them as live endpoints accepting inbound/outbound voice streams.

This is not an extension of the existing orchestrator pipeline. It requires a new **Graph Execution Engine** that operates in real-time with streaming at every stage, parallel execution where possible, and sub-500ms turn latency.

---

## 2. Architectural Decision: New Service vs. Extending Orchestrator

After detailed analysis of the existing orchestrator (`services/orchestrator/`), a **new `agent-engine` service (port 8097)** was chosen over extending the orchestrator. The reasons:

| Dimension | Existing Orchestrator | Agent Engine Needs |
|-----------|----------------------|-------------------|
| **Execution model** | Fire-and-forget: dispatch to Kafka, return immediately. Stateless between events. | Persistent: hold goroutine + WebSocket for entire session (minutes-hours). Stateful in-memory. |
| **Provider communication** | Never talks to providers. Dispatches to worker services via Kafka. | Must call STT/LLM/TTS providers directly with streaming connections. |
| **Latency requirement** | Minutes per step (batch processing). Step timeouts are 2-10 minutes. | Sub-500ms per conversational turn. |
| **Data flow** | Linear: step A -> step B -> step C via `NextPendingStep()`. | Graph with branches, conditionals, parallel tool calls, barge-in loops. |
| **Concurrency model** | One goroutine per Kafka event, exits immediately. | 50+ concurrent long-lived goroutines per pod, each holding WebSocket + audio buffers + conversation history. |

**Shared code** is extracted to `pkg/agent/` so both services can reuse routing/quality/recovery logic. Both publish to the same `jobs.lifecycle` Kafka topic for unified billing/analytics/notifications.

---

## 3. Core User Flows

### 3.1 Flow A: Canvas Editing (Design-Time)

```
User opens /agents -> clicks "New Agent" -> Canvas loads
  |
  +-- Drags a "Voice Trigger" node onto canvas
  |    +-- Configures: WebSocket inbound, Twilio SIP, or outbound dial
  |
  +-- Drags an "STT" node, connects Voice Trigger -> STT
  |    +-- Configures: provider (whisper/openai), language, model size
  |
  +-- Drags an "LLM Brain" node, connects STT -> LLM
  |    +-- Configures: provider (openai/vertex/local), system prompt,
  |       temperature, max_tokens, tool_use enabled
  |
  +-- Drags a "RAGFlow" node, connects as tool available to LLM
  |    +-- Configures: RAGFlow server URL, dataset ID, top_k, similarity threshold
  |
  +-- Drags an "MCP Tool" node, connects as tool available to LLM
  |    +-- Configures: MCP server URI (stdio/SSE/streamable HTTP),
  |       auto-discovered tools shown, user selects which to expose
  |
  +-- Drags a "TTS" node, connects LLM -> TTS
  |    +-- Configures: provider (openai/piper/elevenlabs), voice, speed
  |
  +-- Connects TTS -> Voice Trigger (return path)
  |
  +-- Optionally adds: Conditional nodes, Variable setter nodes,
  |   Conversation memory nodes, Handoff-to-human nodes
  |
  +-- Clicks "Save Draft" -> graph serialized to DB as JSONB
     Clicks "Deploy" -> graph validated -> agent becomes live endpoint
     Clicks "Test" -> opens inline test panel with mic input
```

**Key design-time operations:**
- Undo/redo on all canvas operations
- Node configuration via side panels (not modals — modals break flow)
- Real-time validation: red borders on misconfigured nodes, broken edges
- Graph templates: "Simple Q&A Bot", "RAG Customer Support", "Outbound Survey"
- Version history: each save creates an immutable version; rollback supported

### 3.2 Flow B: Live Execution (Run-Time)

```
External event arrives (WebSocket connection / Twilio webhook / API call)
  |
  v
GraphExecutionEngine loads agent graph from cache/DB
  |
  v
Voice Trigger node activates -> audio stream begins
  |
  v
Audio chunks flow to STT node (streaming)
  +-- Partial transcripts emitted in real-time
  +-- Final transcript emitted on speech endpoint detection
      |
      v
  Final transcript flows to LLM Brain node (streaming)
  +-- System prompt + conversation history injected
  +-- Available tools (RAGFlow + MCP) registered as function definitions
  |
  +-- CASE 1: LLM generates text response (no tool call)
  |    +-- Text chunks stream directly to TTS node
  |         +-- TTS generates audio chunks, streamed back via Voice Trigger
  |
  +-- CASE 2: LLM requests tool call
  |    +-- If RAGFlow tool: query sent to RAGFlow API, results returned
  |    +-- If MCP tool: call dispatched to MCP server, result returned
  |    +-- Tool results injected back into LLM context
  |         +-- LLM continues generating (may call more tools or respond)
  |              +-- Final text streams to TTS -> audio out
  |
  +-- CASE 3: LLM requests parallel tool calls
       +-- All tool calls dispatched concurrently
       +-- Results collected, injected together
       +-- LLM continues with all results
```

**Key run-time behaviors:**
- **Barge-in support**: If user speaks while TTS is playing, TTS stops, new STT begins
- **Conversation memory**: Multi-turn context maintained in-memory per session, persisted on session end
- **Graceful degradation**: If a tool times out, LLM receives a timeout error and can respond accordingly
- **Concurrent sessions**: Multiple callers can run the same agent simultaneously

### 3.3 Flow C: Legacy / Advanced Toggle

The existing upload/pipeline flow remains untouched. Users see a toggle or tab:

```
/upload page:
  +----------------------------------------------+
  |  [Standard Upload]  |  [Agent Builder]        |   <-- tab or toggle
  +----------------------------------------------+

Standard Upload: existing form (file upload, pipeline preset, language)
Agent Builder:   redirects to /agents canvas
```

No existing API endpoints, database schemas, or Kafka topics are modified. The agent system is an entirely new vertical.

---

## 4. Functional Requirements

### 4.1 Canvas UI (Frontend)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-C.1 | React Flow (xyflow v12) based canvas with drag-and-drop node placement | P0 |
| FR-C.2 | Node palette sidebar with categorized node types: Triggers, AI, Tools, Logic, Output | P0 |
| FR-C.3 | Edge connections with type validation (audio edges, text edges, tool edges) | P0 |
| FR-C.4 | Node configuration via slide-out side panel (not modal) | P0 |
| FR-C.5 | Graph serialization to JSON on save; deserialization on load | P0 |
| FR-C.6 | Undo/redo stack (minimum 50 operations) | P1 |
| FR-C.7 | Canvas zoom, pan, minimap, auto-layout | P0 |
| FR-C.8 | Real-time validation: highlight invalid nodes/edges with error messages | P0 |
| FR-C.9 | "Test Agent" inline panel — mic input, live transcript, TTS playback | P0 |
| FR-C.10 | Agent version history with diff view and rollback | P1 |
| FR-C.11 | Pre-built templates (blank, simple Q&A, RAG support, outbound survey) | P1 |
| FR-C.12 | Visual execution trace overlay during test: highlight active node, show latencies | P1 |
| FR-C.13 | Keyboard shortcuts for common operations (delete node, duplicate, connect) | P1 |
| FR-C.14 | Mobile-responsive: read-only view on mobile, full editing on desktop | P2 |

### 4.2 Node Types

| Node Type | Category | Inputs | Outputs | Configuration |
|-----------|----------|--------|---------|---------------|
| **Voice Trigger** | Trigger | External audio stream | Audio chunks | Protocol (WebSocket/Twilio/SIP), auth, inbound vs outbound, dial number |
| **STT** | AI | Audio chunks | Text stream (partial + final) | Provider, model, language, VAD sensitivity |
| **LLM Brain** | AI | Text (user utterance) + tool results | Text stream (response) + tool call requests | Provider, model, system prompt, temperature, max_tokens, tools enabled |
| **TTS** | Output | Text stream | Audio chunks | Provider, voice, speed, format, stability |
| **RAGFlow** | Tool | Query text | Retrieved context + sources | Server URL, API key, dataset ID, top_k, similarity threshold, reranking |
| **MCP Tool** | Tool | Tool call request | Tool call result | Server URI, transport (stdio/SSE/HTTP), tool filter, timeout |
| **Conditional** | Logic | Any data | Branched outputs | Condition expression (e.g., `sentiment == "negative"`, `intent == "transfer"`) |
| **Variable** | Logic | Any data | Passthrough | Set/get session variables for cross-node state |
| **Conversation Memory** | Logic | Text (user + assistant) | Context window | Strategy (sliding window / summary / full), max_tokens |
| **Human Handoff** | Output | Trigger | -- | Transfer protocol, agent queue, context passthrough |
| **Function** | Tool | Input data | Output data | Inline JavaScript/TypeScript function body, timeout |

### 4.3 RAGFlow Connector

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-R.1 | Connect to RAGFlow instance via REST API (configurable base URL + API key) | P0 |
| FR-R.2 | List available datasets from RAGFlow during node configuration | P0 |
| FR-R.3 | Submit retrieval queries with configurable top_k, similarity threshold | P0 |
| FR-R.4 | Return retrieved chunks with source metadata (document name, page, score) | P0 |
| FR-R.5 | Support RAGFlow's conversation API for multi-turn RAG sessions | P1 |
| FR-R.6 | Format retrieved context as LLM tool result (structured JSON to natural prompt injection) | P0 |
| FR-R.7 | Connection health check on agent deploy (fail deploy if RAGFlow unreachable) | P0 |
| FR-R.8 | Circuit breaker: if RAGFlow fails 3x consecutively, bypass with fallback response | P1 |
| FR-R.9 | Cache repeated identical queries within same session (TTL: 60s) | P1 |

### 4.4 MCP Client Framework

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-M.1 | Implement MCP client supporting all three transports: stdio, SSE, Streamable HTTP | P0 |
| FR-M.2 | Auto-discover available tools from MCP server via `tools/list` on node configuration | P0 |
| FR-M.3 | Present discovered tools with names, descriptions, and JSON Schema parameters in UI | P0 |
| FR-M.4 | Allow users to select which discovered tools to expose to the LLM | P0 |
| FR-M.5 | Translate MCP tool definitions to LLM-native function calling format (OpenAI tools schema) | P0 |
| FR-M.6 | Execute tool calls by forwarding `tools/call` to appropriate MCP server | P0 |
| FR-M.7 | Support parallel tool execution when LLM requests multiple tools in one turn | P0 |
| FR-M.8 | Support MCP resource access (`resources/read`) for context injection | P1 |
| FR-M.9 | Support MCP prompt templates (`prompts/get`) for dynamic system prompts | P2 |
| FR-M.10 | MCP server lifecycle management: start/stop stdio servers, maintain SSE connections | P0 |
| FR-M.11 | Per-tool timeout configuration (default: 5s, max: 30s) | P0 |
| FR-M.12 | Tool result size limit enforcement (max 10KB per result, truncate with warning) | P0 |
| FR-M.13 | MCP server connection pooling: reuse connections across concurrent agent sessions | P1 |

### 4.5 Graph Execution Engine (Backend)

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-G.1 | Load and validate agent graph definition from DB/cache | P0 |
| FR-G.2 | Create isolated execution context per session (conversation state, variables, memory) | P0 |
| FR-G.3 | Route audio chunks through graph nodes in real-time | P0 |
| FR-G.4 | Support streaming at every stage: STT->LLM and LLM->TTS must stream token-by-token | P0 |
| FR-G.5 | Handle LLM tool call requests: pause text streaming, execute tools, resume with results | P0 |
| FR-G.6 | Support parallel tool execution and result aggregation | P0 |
| FR-G.7 | Implement barge-in: detect user speech during TTS playback, cancel TTS, restart STT | P0 |
| FR-G.8 | Manage conversation memory per session (configurable strategy) | P0 |
| FR-G.9 | Evaluate conditional nodes and route data accordingly | P0 |
| FR-G.10 | Emit execution trace events for real-time UI visualization | P1 |
| FR-G.11 | Persist session transcripts (user + agent turns) on session end | P0 |
| FR-G.12 | Enforce per-node timeouts with graceful fallback | P0 |
| FR-G.13 | Support concurrent sessions on same agent (no shared mutable state) | P0 |
| FR-G.14 | Clean session teardown: close provider connections, flush buffers, persist state | P0 |

### 4.6 Agent Management API

| FR-ID | Requirement | Priority |
|-------|------------|----------|
| FR-A.1 | CRUD for agents: create, read, update (new version), delete, list | P0 |
| FR-A.2 | Agent status lifecycle: `draft -> deployed -> paused -> archived` | P0 |
| FR-A.3 | Deploy agent: validate graph, warm provider connections, create live endpoint | P0 |
| FR-A.4 | Agent endpoint URL generation: `wss://{host}/v1/agents/{agent_id}/connect` | P0 |
| FR-A.5 | Session listing and detail per agent (active + historical) | P0 |
| FR-A.6 | Agent analytics: total sessions, avg duration, avg latency, error rate | P1 |
| FR-A.7 | Agent cloning (duplicate an existing agent as new draft) | P1 |
| FR-A.8 | Webhook for agent events (session.started, session.ended, session.error) | P2 |

---

## 5. Non-Functional Requirements

### 5.1 Latency Budget

The target for a natural voice conversation is **sub-500ms perceived response time** from the end of user speech to the beginning of agent speech.

```
User stops speaking
  |
  +-- [VAD endpoint detection]     ~100ms    (Silero VAD)
  |
  +-- [STT finalization]           ~100ms    (final transcript after last audio chunk)
  |
  +-- [LLM first token]           ~150-300ms (depends on provider/model)
  |   +-- Tool call detected?
  |   |   +-- [RAGFlow query]      ~100-200ms (HTTP round-trip + retrieval)
  |   |   +-- [MCP tool call]      ~50-200ms  (depends on tool complexity)
  |   |   +-- [LLM resume]        ~100-200ms (continue generation with results)
  |   +-- Direct response -> continue
  |
  +-- [TTS first audio chunk]     ~100-200ms (streaming synthesis)
  |
  +-- [Audio playback begins]     ~10ms      (WebSocket send)

  TOTAL (no tools):    ~350-500ms   achievable
  TOTAL (with 1 tool): ~500-800ms   achievable with optimization
  TOTAL (with 2+ parallel tools): ~500-900ms   requires parallel execution
```

**Critical optimization strategies:**
1. **Speculative TTS**: Begin TTS on first LLM sentence boundary, don't wait for full response
2. **LLM streaming**: Token-level streaming from LLM, sentence-level batching to TTS
3. **Parallel tool execution**: When LLM requests multiple tools, execute all concurrently
4. **Connection pre-warming**: On agent deploy, establish persistent connections to LLM/TTS/RAGFlow/MCP
5. **Graph caching**: Cache compiled graph definition in Redis; avoid DB reads per session

### 5.2 Throughput & Scale

| NFR-ID | Requirement | Target |
|--------|------------|--------|
| NFR-S.1 | Concurrent active voice sessions per node | 50 sessions |
| NFR-S.2 | Max agents per tenant | 100 |
| NFR-S.3 | Max nodes per agent graph | 50 |
| NFR-S.4 | Max concurrent MCP server connections per agent | 5 |
| NFR-S.5 | Session transcript storage | Unlimited (MinIO) |
| NFR-S.6 | Agent graph version history | 100 versions per agent |
| NFR-S.7 | Session memory (conversation history) per session | 128K tokens max |

### 5.3 Reliability

| NFR-ID | Requirement | Target |
|--------|------------|--------|
| NFR-R.1 | Agent endpoint availability | 99.9% (when deployed) |
| NFR-R.2 | Session state durability | No data loss on pod restart (Redis persistence + session recovery) |
| NFR-R.3 | Provider failover | Automatic fallback within 2s if primary LLM/STT/TTS provider fails |
| NFR-R.4 | Graceful degradation | If RAGFlow/MCP unavailable, LLM responds without tool results |
| NFR-R.5 | Session cleanup on crash | Orphaned sessions auto-closed after 5 minutes of inactivity |

### 5.4 Security

| NFR-ID | Requirement | Target |
|--------|------------|--------|
| NFR-X.1 | Agent endpoints require JWT or API key authentication | P0 |
| NFR-X.2 | MCP server credentials stored encrypted (not in graph JSON) | P0 |
| NFR-X.3 | RAGFlow API keys stored in secrets, referenced by ID in graph | P0 |
| NFR-X.4 | Tenant isolation: agent sessions cannot access other tenants' data | P0 |
| NFR-X.5 | Function node sandboxing: inline JS runs in isolated VM with no FS/network access | P0 |
| NFR-X.6 | Audio stream encryption: WSS only (no plain WS) | P0 |

---

## 6. Edge Cases & Failure Modes

### 6.1 Streaming Interruption During Tool Call

**Scenario:** LLM requests a tool call, tool execution takes 3s (e.g., slow MCP server), user speaks again during wait.

**Handling:**
- Tool call continues executing (don't cancel -- results may be needed)
- New user speech triggers a barge-in flag
- When tool results return, they are appended to context but the LLM processes the *new* user utterance with the tool results as available context
- Agent says something like: "I found that information. You also asked about..." -- natural conversation flow

### 6.2 MCP Server Timeout

**Scenario:** MCP server (stdio process) hangs -- no response within configured timeout.

**Handling:**
- Per-tool timeout (default 5s) enforced by the engine
- On timeout: cancel the tool call, inject error result to LLM: `{"error": "tool_timeout", "tool": "calendar_lookup", "message": "The calendar service is temporarily unavailable"}`
- LLM can then respond naturally: "I'm having trouble accessing your calendar right now. Can I help with something else?"
- Log timeout event for observability
- If same MCP server times out 3x: trip circuit breaker, mark as unavailable for 60s

### 6.3 MCP Server Crash (stdio transport)

**Scenario:** Stdio-based MCP server process exits unexpectedly.

**Handling:**
- Detect process exit via stdout/stderr close
- Attempt restart once (with 2s backoff)
- If restart fails: mark MCP node as degraded, remove its tools from LLM's available tools
- LLM continues operating with reduced tool set
- Emit alert event for admin notification

### 6.4 RAGFlow Returns Empty Results

**Scenario:** RAGFlow query returns zero relevant chunks (similarity below threshold).

**Handling:**
- Return structured result to LLM: `{"results": [], "message": "No relevant documents found for this query"}`
- LLM can respond: "I don't have specific information about that in my knowledge base, but based on what I know..."
- Do NOT retry with lower threshold automatically (user configured threshold for a reason)

### 6.5 TTS Streaming Backpressure

**Scenario:** TTS generates audio faster than the WebSocket can deliver (slow client connection).

**Handling:**
- Buffer up to 2 seconds of TTS audio
- If buffer exceeds 2s: pause TTS generation (backpressure signal)
- Resume when buffer drains below 1s
- If buffer exceeds 5s: log warning, continue with best effort
- Never drop audio chunks -- this causes artifacts

### 6.6 Barge-In During Multi-Sentence Response

**Scenario:** Agent is speaking a long response (TTS streaming), user interrupts mid-sentence.

**Handling:**
- VAD detects user speech -> barge-in signal
- Immediately: stop TTS audio delivery, cancel pending TTS generation
- Log the point where agent was interrupted (for context)
- Start new STT processing for user's speech
- Add partial agent response to conversation memory (up to interruption point)
- LLM sees: `[assistant (interrupted)]: "The weather today is sunny and--" [user]: "Actually, what about tomorrow?"`

### 6.7 LLM Infinite Tool Loop

**Scenario:** LLM repeatedly calls the same tool or enters a cycle of tool calls.

**Handling:**
- Enforce maximum tool calls per turn: 5 (configurable)
- Enforce maximum total tool calls per session: 50
- If limit hit: inject system message "Tool call limit reached. Please respond to the user directly."
- Log the loop pattern for debugging

### 6.8 Session Recovery After Pod Restart

**Scenario:** Agent engine pod restarts mid-session.

**Handling:**
- Active session state (conversation history, variables) persisted to Redis every turn
- On pod restart: new connection attempt from client triggers session recovery
- Engine loads session state from Redis, reloads agent graph
- Client receives `{"type": "session_recovered", "last_turn": N}` message
- If session state not found in Redis (Redis also failed): respond with `{"type": "session_expired"}`, client must reconnect as new session

### 6.9 Concurrent Modifications to Agent Graph

**Scenario:** User A editing agent in canvas while User B deploys a new version.

**Handling:**
- Optimistic concurrency: each save includes a version counter
- If version conflict on save: return 409, show diff, user resolves
- Deployed agents run on a *specific version* -- editing does not affect live deployment
- Deploying a new version creates a new immutable snapshot; existing sessions continue on old version, new sessions get new version

### 6.10 Audio Format Mismatch

**Scenario:** Client sends audio in unexpected format (wrong sample rate, encoding).

**Handling:**
- Voice Trigger node validates first audio chunk header
- If mismatch: send `{"type": "error", "code": "AUDIO_FORMAT_MISMATCH", "expected": {"sample_rate": 16000, "encoding": "pcm_s16le"}}` and close connection
- If partial mismatch (e.g., 44.1kHz instead of 16kHz): attempt real-time resampling with quality warning

---

## 7. Integration Boundaries

### 7.1 What Changes

| Component | Change |
|-----------|--------|
| **New service:** `agent-engine` | New Go microservice (port 8097) -- graph execution, session management, MCP client, RAGFlow client |
| **New DB:** `unifiedvoice_agent` | New database for agents, agent_versions, agent_sessions, agent_credentials |
| **New frontend pages** | `/agents`, `/agents/[id]` (canvas), `/agents/[id]/sessions` |
| **New proto definitions** | `agent/v1/agent.proto` -- agent CRUD, session events |
| **New Kafka topics** | `agent.sessions.lifecycle` -- for billing/analytics integration |
| **Shared package extraction** | `pkg/agent/` -- routing/quality/recovery logic extracted from orchestrator |

### 7.2 What Does NOT Change

| Component | Status |
|-----------|--------|
| Existing batch pipeline (upload -> orchestrator -> workers) | Untouched |
| Existing streaming STT service (port 8091) | Untouched -- agent engine has its own STT integration |
| Existing TTS service (port 8095) | Untouched -- agent engine calls providers directly for streaming |
| All existing database schemas | Untouched |
| All existing Kafka topics | Untouched |
| All existing API endpoints | Untouched |
| Frontend pages (/dashboard, /upload, /jobs, /transcripts, /live, /tts, etc.) | Untouched |

### 7.3 Shared Components (Reuse)

| Component | How Reused |
|-----------|-----------|
| `pkg/auth` | JWT validation for agent WebSocket connections |
| `pkg/kafka` | Publishing session lifecycle events |
| `pkg/database` | PostgreSQL connection for agent DB |
| `pkg/observability` | Tracing and metrics for agent engine |
| `pkg/config` | Config loading |
| `pkg/health` | Health checks |
| Web: `useAuth`, auth store, layout components | Shared auth, sidebar nav updated to include "Agents" |

---

## 8. Technology Choices

| Concern | Choice | Rationale |
|---------|--------|-----------|
| Canvas library | **@xyflow/react** (React Flow v12) | Most mature React node graph editor; custom node rendering; MIT license; used by Langflow, n8n, FlowiseAI |
| MCP client | **Custom Go implementation** | MCP SDK is TypeScript-only; Go client built against the spec. Supports stdio, SSE, Streamable HTTP transports |
| RAGFlow integration | **REST API client** | RAGFlow exposes REST API for dataset listing, retrieval, conversation. No SDK needed |
| LLM streaming | **Provider-specific streaming APIs** | OpenAI SSE streaming, Vertex AI streaming, local vLLM/Ollama streaming |
| TTS streaming | **Provider-specific streaming** | OpenAI TTS streaming, Piper WebSocket (if supported), ElevenLabs streaming |
| Session state | **Redis** | Low-latency read/write for active session state; existing Redis infrastructure |
| Agent graph storage | **PostgreSQL JSONB** | Versioned graph definitions; queryable; existing PostgreSQL infrastructure |
| Real-time client protocol | **WebSocket** | Bidirectional binary audio + JSON control messages; consistent with existing streaming-stt |

---

## 9. Out of Scope (Initial Release)

- **Telephony integration** (Twilio SIP/PSTN) -- designed for but not implemented; WebSocket only in v1
- **Outbound calling** -- agent can only receive inbound connections in v1
- **Multi-agent collaboration** -- single agent per session; no agent-to-agent handoffs
- **Visual debugger with breakpoints** -- execution trace overlay is visual-only, no pause/step
- **Agent marketplace** -- no sharing agents across tenants
- **Voice cloning** -- uses pre-built voices only
- **Custom model fine-tuning integration** -- uses pre-trained models via API

---

## 10. Success Metrics

| Metric | Target |
|--------|--------|
| End-to-end turn latency (no tools) | P95 < 500ms |
| End-to-end turn latency (1 tool call) | P95 < 800ms |
| Canvas save/load time | < 1s for 30-node graph |
| Agent deploy time (cold) | < 5s |
| Session establishment time | < 500ms (WebSocket upgrade + graph load) |
| Concurrent sessions per pod | 50 |
| Session transcript persistence | 100% (no lost turns) |
| MCP tool discovery latency | < 2s (first connection) |
