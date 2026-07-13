# Agent Engine

Voice/conversational agent runtime for UnifiedVoice. Agents are defined as directed graphs of processing nodes (STT, LLM, TTS, tools, telephony) and executed in real time over WebSocket or SIP.

**Port:** 8097

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Clients                              │
│   Browser (WebSocket)  │  SIP/Twilio  │  Campaign API       │
└────────┬───────────────┴──────┬───────┴──────┬──────────────┘
         │                      │              │
┌────────▼──────────────────────▼──────────────▼──────────────┐
│                      HTTP / WS Layer                        │
│  AgentHandler  │  WSHandler  │  SIPHandler  │  CampaignAPI  │
└────────┬───────┴──────┬──────┴──────┬───────┴──────┬────────┘
         │              │             │              │
┌────────▼──────────────▼─────────────▼──────────────▼────────┐
│                     Service Layer                            │
│  AgentService   SessionManager   GraphExecutionEngine        │
│  CredentialSvc  DatabaseSvc      CampaignService             │
│  SIPService     RAGFlowMgmtSvc                               │
└────────┬──────────────┬─────────────┬──────────────┬────────┘
         │              │             │              │
┌────────▼────┐  ┌──────▼──────┐ ┌───▼────┐  ┌──────▼──────┐
│  Providers  │  │ Integrations│ │  Repo  │  │   Kafka     │
│ LLM (OpenAI,│  │ RAGFlow     │ │ Postgres│  │ Lifecycle   │
│  Vertex)    │  │ MCP Servers │ │ Redis  │  │ Events      │
│ STT (Whisper│  │ Database    │ │        │  │             │
│ TTS (OpenAI,│  │             │ │        │  │             │
│  Piper)     │  │             │ │        │  │             │
│ Telephony   │  │             │ │        │  │             │
│ (Twilio)    │  │             │ │        │  │             │
└─────────────┘  └─────────────┘ └────────┘  └─────────────┘
```

### Graph Execution Model

An agent is a directed graph of nodes connected by edges. When a session starts, the engine compiles the graph, resolves credentials, and walks nodes in topological order per turn:

1. **Trigger node** fires (voice or text entry point)
2. **STT** converts audio to text (streaming, with VAD)
3. **Enrichment nodes** gather context (RAGFlow retrieval, database queries, variables)
4. **LLM** generates a response (streaming tokens, tool calls)
5. **Tool nodes** execute (MCP servers, functions, database)
6. **TTS** synthesizes speech (streaming audio chunks)
7. **Output nodes** deliver the result

Barge-in is supported: if the user speaks while TTS is playing, TTS stops and a new turn begins.

### Streaming Pipeline (LLM → TTS)

The LLM-to-TTS pipeline uses clause-level chunking to minimize time-to-first-audio:

```
LLM tokens → SentenceSplitter → TTS synthesis → audio chunks → WebSocket/speaker
```

`SentenceSplitter` emits text at:
- **Sentence boundaries** (`.!?\n`) — always split
- **Clause boundaries** (`,;:`) — split when buffer >= 20 chars
- **Timeout flush** — after 1.5s with no boundary, flush if buffer >= 15 chars

This delivers first audio within ~0.5-1.5s instead of waiting 2-4s for a full sentence.

Barge-in: if the user speaks while TTS is playing, `BargeInCancel` cancels the current TTS context, stops audio, and starts a new turn.

### Node Types

| Category | Types |
|----------|-------|
| **Triggers** | `voiceTrigger`, `startTrigger` |
| **Speech** | `stt`, `tts` |
| **AI** | `llmBrain` |
| **Data** | `ragflow`, `database`, `variable`, `conversationMemory` |
| **Tools** | `mcpTool`, `function` |
| **Telephony** | `sipGateway`, `dtmf`, `callTransfer`, `callControl`, `outboundDial`, `conference` |
| **Control** | `conditional`, `wait`, `humanHandoff` |
| **Output** | `outputText`, `outputVoice`, `outputEnd`, `text`, `textTemplate` |

## API Reference

All endpoints require JWT auth via `Authorization: Bearer <token>` unless noted.

### Agents

```
POST   /v1/agents                         Create agent
GET    /v1/agents                         List agents (?status=deployed&page=1&page_size=20)
GET    /v1/agents/:agent_id               Get agent
PUT    /v1/agents/:agent_id               Update agent
DELETE /v1/agents/:agent_id               Delete agent
POST   /v1/agents/:agent_id/deploy        Deploy version (?version=N)
POST   /v1/agents/:agent_id/pause         Pause agent
POST   /v1/agents/:agent_id/clone         Clone agent
POST   /v1/agents/:agent_id/validate      Validate graph definition
```

### Versioning

```
POST   /v1/agents/:agent_id/versions      Save new version
GET    /v1/agents/:agent_id/versions      List versions
POST   /v1/agents/:agent_id/rollback      Rollback to version (?version=N)
```

### Sessions & Analytics

```
GET    /v1/agents/:agent_id/analytics     Analytics (?from=2024-01-01&to=2024-12-31)
GET    /v1/agents/:agent_id/sessions      List sessions (?status=active)
GET    /v1/sessions/:session_id           Session details
GET    /v1/sessions/:session_id/turns     Session turns
```

### Credentials

```
POST   /v1/credentials                    Create credential
GET    /v1/credentials                    List credentials
GET    /v1/credentials/:id                Get credential
PUT    /v1/credentials/:id                Update credential
DELETE /v1/credentials/:id                Delete credential
POST   /v1/credentials/:id/test           Test connection
```

Credential types: `llm`, `tts`, `stt`, `database`, `telephony`, `ragflow`, `mcp`

### Database

```
POST   /v1/database/test-connection       Test DB credential
GET    /v1/database/schema                Get schema (?credential_id=...)
POST   /v1/database/query                 Execute SQL
POST   /v1/database/text-to-sql           Natural language to SQL
POST   /v1/database/saved-queries         Create saved query
GET    /v1/database/saved-queries         List saved queries
PUT    /v1/database/saved-queries/:id     Update saved query
DELETE /v1/database/saved-queries/:id     Delete saved query
POST   /v1/database/saved-queries/:id/execute  Execute with params
GET    /v1/database/history               Query history
POST   /v1/database/history/:id/feedback  Submit feedback
GET    /v1/database/stats                 Feedback statistics
```

### RAGFlow

```
POST   /v1/ragflow/datasets                        Create dataset
GET    /v1/ragflow/datasets                         List datasets
PUT    /v1/ragflow/datasets/:id                     Update dataset
DELETE /v1/ragflow/datasets                         Delete datasets

POST   /v1/ragflow/datasets/:id/documents           Upload documents (multipart)
GET    /v1/ragflow/datasets/:id/documents            List documents
DELETE /v1/ragflow/datasets/:id/documents            Delete documents
POST   /v1/ragflow/datasets/:id/documents/parse      Start parsing
DELETE /v1/ragflow/datasets/:id/documents/parse      Stop parsing

GET    /v1/ragflow/datasets/:id/fields               Dataset fields
GET    /v1/ragflow/datasets/:id/documents/:doc_id/chunks   List chunks
POST   /v1/ragflow/datasets/:id/documents/:doc_id/chunks   Add chunk
PATCH  /v1/ragflow/datasets/:id/documents/:doc_id/chunks/:chunk_id  Update chunk
DELETE /v1/ragflow/datasets/:id/documents/:doc_id/chunks   Delete chunks

POST   /v1/ragflow/chats                             Create chat assistant
GET    /v1/ragflow/chats                              List chat assistants
PUT    /v1/ragflow/chats/:id                          Update chat
DELETE /v1/ragflow/chats                              Delete chats
```

### Campaigns

```
POST   /v1/campaigns/start                Start campaign (agent_id, concurrency)
POST   /v1/campaigns/stop                 Stop campaign
POST   /v1/campaigns/reset                Reset campaign
GET    /v1/campaigns/:agent_id/status     Campaign status
GET    /v1/campaigns/                     List campaigns
GET    /v1/campaigns/:agent_id/stream     Stream events (WebSocket)
```

### SIP Routes

```
POST   /v1/sip/routes                     Create route
GET    /v1/sip/routes                     List routes
GET    /v1/sip/routes/:id                 Get route
PUT    /v1/sip/routes/:id                 Update route
DELETE /v1/sip/routes/:id                 Delete route
```

### Twilio Webhooks (no auth)

```
POST   /v1/sip/twilio/voice              Inbound voice webhook
POST   /v1/sip/twilio/status             Call status callback
POST   /v1/sip/twilio/dtmf               DTMF input
GET    /v1/sip/twilio/media-stream        Media WebSocket
```

### Internal (no auth)

```
POST   /internal/v1/ragflow/provision-user   Provision RAGFlow user
POST   /internal/v1/database/context         Get DB context for LLM
```

### Templates

```
GET    /v1/templates                      List active templates
```

## WebSocket Protocol

### Connect

```
GET /v1/agents/:agent_id/connect?token=JWT&version=N
```

The connection upgrades to WebSocket. Audio is sent as binary frames (PCM 16-bit, 16kHz mono). Control messages are JSON text frames.

### Client Messages

```json
{"type": "text_input", "text": "Hello"}
{"type": "update_variables", "variables": {"key": "value"}}
{"type": "pause_audio"}
{"type": "resume_audio"}
{"type": "end_session"}
```

### Server Messages

```json
{"type": "session_started", "session_id": "...", "agent_name": "...", "version": 1}
{"type": "session_recovered", "last_turn": 5}

{"type": "transcript_partial", "text": "hel"}
{"type": "transcript_final", "text": "hello"}

{"type": "llm_token", "token": "Hi"}
{"type": "tool_call_start", "tool_name": "lookup", "call_id": "..."}
{"type": "tool_call_end", "call_id": "...", "duration_ms": 120, "status": "success"}

{"type": "tts_start"}
{"type": "tts_end"}
{"type": "tts_stop"}

{"type": "trace", "node_id": "...", "node_type": "llmBrain", "event": "enter", "duration_ms": 0}
{"type": "trace", "node_id": "...", "node_type": "llmBrain", "event": "exit", "duration_ms": 340}

{"type": "session_end", "turn_count": 5, "duration_ms": 45000, "end_reason": "flow_complete"}
{"type": "error", "code": "AGENT_NOT_DEPLOYED", "message": "..."}
```

Binary frames from the server are TTS audio (PCM 16-bit, 16kHz).

### Session Flow

```
Client                              Server
  │                                    │
  │──── WS connect ───────────────────>│
  │<─── session_started ──────────────│
  │<─── tts_start (greeting) ─────────│
  │<─── [audio chunks] ───────────────│
  │<─── tts_end ──────────────────────│
  │                                    │
  │──── [audio chunks] ──────────────>│  (user speaks)
  │<─── transcript_partial ───────────│
  │<─── transcript_final ─────────────│
  │<─── llm_token (streaming) ────────│
  │<─── tts_start ────────────────────│
  │<─── [audio chunks] ───────────────│
  │<─── tts_end ──────────────────────│
  │                                    │
  │──── end_session ─────────────────>│
  │<─── session_end ──────────────────│
```

## Providers

| Type | Provider | Config |
|------|----------|--------|
| LLM | OpenAI | `api_key`, models: gpt-4o, gpt-4o-mini. Env: `OPENAI_API_KEY`, `OPENAI_MODEL` |
| LLM | Anthropic (direct) | `api_key`, models: claude-sonnet-4-5. Env: `ANTHROPIC_API_KEY`, `ANTHROPIC_MODEL` |
| LLM | Vertex Claude | `project_id`, `location`, models: claude-sonnet-4-5. Env: `VERTEX_PROJECT_ID`, `VERTEX_LOCATION`, `VERTEX_MODEL` |
| STT | OpenAI Whisper | Streaming with VAD, 16kHz PCM. Env: `STT_BASE_URL`, `STT_MODEL` |
| STT | Google Speech | Cloud Speech-to-Text streaming |
| TTS | OpenAI | HTTP streaming synthesis |
| TTS | Piper | Local/remote via HTTP. Env: `PIPER_TTS_URL`, `PIPER_TTS_VOICE` |
| Telephony | Twilio | Calls, DTMF, transfers, recording, conferencing |
| Telephony | Asterisk | ARI-based call management |

Set the LLM backend with env `LLM_PROVIDER` (values: `openai`, `anthropic`, `vertex-claude`).

## MCP Tool Integration

MCP (Model Context Protocol) tools are external services the LLM can call during a conversation. The agent-engine includes a full MCP client with connection pooling and three transport modes:

- **stdio** — spawns a subprocess, communicates over stdin/stdout
- **HTTP** — POST requests to an HTTP endpoint
- **SSE** — server-sent events for streaming responses

MCP servers are defined per-agent in the graph with a `credential_id` reference. The connection pool (`MCPConnectionPool`) caches connections by URL to avoid reconnecting per turn.

## Configuration

Environment prefix: `AGENT_ENGINE_` (e.g., `AGENT_ENGINE_SERVER_PORT=8097`)

```yaml
server:
  port: 8097

database:
  host: localhost
  port: 5433
  database: unifiedvoice_agent_engine
  max_conns: 20

redis:
  addrs: [localhost:6380]

kafka:
  brokers: [localhost:9094]
  lifecycle_topic: agent.sessions.lifecycle
  group_id: agent-engine

jwt:
  public_key_path: .keys/jwt-public.pem

session:
  max_concurrent: 50       # Max simultaneous sessions
  max_duration_s: 7200     # 2 hour max session
  idle_timeout_s: 300      # 5 min idle timeout

encryption:
  key_path: .keys/agent-encryption.key  # AES-256 for credentials

llm:
  provider: vertex-claude  # or openai
  project_id: my-gcp-project
  location: us-east5
  model: claude-sonnet-4-5

ragflow_base_url: http://localhost:9380
```

## Database

PostgreSQL database: `unifiedvoice_agent_engine`

Migrations in `migrations/agent-engine/`:

| Migration | Tables |
|-----------|--------|
| 001 | `agents`, `agent_versions`, `agent_sessions`, `agent_session_turns`, `agent_credentials`, `agent_templates` |
| 002 | `database_queries`, `query_history`, `query_feedback` |
| 003 | `sip_routes`, `call_recordings` |
| 004 | Campaign template |
| 005 | Flow templates |
| 006 | IVR template seed data |
| 007 | Advanced analytics |

Run migrations:

```bash
make migrate
# or manually:
migrate -path migrations/agent-engine -database "postgres://unifiedvoice:dev_password@localhost:5433/unifiedvoice_agent_engine?sslmode=disable" up
```

## Building

```bash
# Build binary (from repo root)
make build
# Binary output: bin/agent-engine

# Build single service
cd services/agent-engine && CGO_ENABLED=0 go build -o ../../bin/agent-engine ./cmd/server

# Build Docker image
docker build -f services/agent-engine/Dockerfile -t unifiedvoice/agent-engine:latest .

# Build + load into Kind cluster
make kind-deploy
```

## Running

```bash
# Start infrastructure
make dev

# Run the service
make run-agent-engine

# Or directly
AGENT_ENGINE_CONFIG_PATH=services/agent-engine/config.yaml go run services/agent-engine/cmd/server/main.go
```

## Environment Variables

All config keys can be overridden with env prefix `AGENT_ENGINE_` (e.g., `AGENT_ENGINE_SERVER_PORT=9000`).

Additional env vars consumed directly:

| Variable | Default | Purpose |
|----------|---------|---------|
| `AGENT_ENGINE_CONFIG_PATH` | `services/agent-engine/config.yaml` | Path to YAML config |
| `AGENT_ENGINE_MIGRATIONS_PATH` | `migrations/agent-engine` | Path to SQL migrations |
| `AGENT_ENGINE_GATEWAY_URL` | `http://voice-gateway:8080` | Voice gateway URL |
| `LLM_PROVIDER` | `vertex-claude` | LLM backend: `openai`, `anthropic`, `vertex-claude` |
| `OPENAI_API_KEY` | — | OpenAI API key (when `LLM_PROVIDER=openai`) |
| `OPENAI_MODEL` | `gpt-4o-mini` | OpenAI model |
| `ANTHROPIC_API_KEY` | — | Anthropic API key (when `LLM_PROVIDER=anthropic`) |
| `ANTHROPIC_MODEL` | `claude-sonnet-4-5-20250514` | Anthropic model |
| `VERTEX_PROJECT_ID` | — | GCP project (when `LLM_PROVIDER=vertex-claude`) |
| `VERTEX_LOCATION` | `us-east5` | GCP region |
| `VERTEX_MODEL` | `claude-sonnet-4-5` | Vertex Claude model |
| `STT_BASE_URL` | `http://whisper:8000` | Whisper-compatible STT server |
| `STT_MODEL` | `Systran/faster-whisper-small` | STT model name |
| `PIPER_TTS_URL` | `http://piper-tts:5000` | Piper TTS server URL |
| `PIPER_TTS_VOICE` | — | Default Piper voice |
| `RERANKER_URL` | `http://tei-reranker:8080` | TEI reranker endpoint |

## Project Layout

```
services/agent-engine/
├── cmd/server/main.go                 # Entry point
├── config.yaml                        # Default config
├── internal/
│   ├── domain/                        # Models, graph definition, node types
│   │   ├── models.go                  # Agent, AgentVersion, Credential, Session structs
│   │   ├── graph.go                   # Graph definition, node types, edge model
│   │   ├── graph_test.go             # Graph model tests
│   │   ├── messages.go                # WebSocket message types
│   │   ├── session.go                 # Session and turn models
│   │   └── campaign.go               # Campaign models
│   ├── handler/
│   │   ├── http_handler.go            # Agent CRUD, credentials, sessions, templates
│   │   ├── ws_handler.go              # WebSocket session handler
│   │   ├── database_handler.go        # Database/text-to-SQL endpoints
│   │   ├── ragflow_handler.go         # RAGFlow management endpoints
│   │   ├── campaign_handler.go        # Campaign batch endpoints
│   │   ├── sip_handler.go             # Twilio voice/status/DTMF/media webhooks
│   │   ├── sip_route_handler.go       # SIP route CRUD
│   │   └── internal_handler.go        # Internal provisioning + DB context
│   ├── service/
│   │   ├── agent_service.go           # Agent lifecycle
│   │   ├── graph_engine.go            # Core graph execution engine
│   │   ├── session_manager.go         # Session state (Redis + Postgres)
│   │   ├── pipeline.go                # Sentence splitter with clause-level chunking
│   │   ├── node_llm.go                # LLM streaming + tool calls
│   │   ├── node_tts.go                # TTS streaming with barge-in
│   │   ├── node_tools.go              # Tool execution (MCP, functions)
│   │   ├── node_enrichment.go         # RAGFlow, DB, variable enrichment
│   │   ├── node_output.go             # Output node handling
│   │   ├── graph_utils.go             # Graph compilation, topological sort, trace helpers
│   │   ├── credential_service.go      # Credential encryption/CRUD (AES-256-GCM)
│   │   ├── database_service.go        # Text-to-SQL, query execution
│   │   ├── campaign_service.go        # Batch campaign execution
│   │   ├── sip_service.go             # SIP route management
│   │   ├── ragflow_management_service.go  # RAGFlow dataset/chat management
│   │   ├── ragflow_provisioning_service.go # RAGFlow user auto-provisioning
│   │   ├── backpressure.go            # Audio backpressure control
│   │   └── interfaces.go             # Service interface definitions
│   ├── consumer/
│   │   └── lifecycle_producer.go      # Kafka lifecycle event producer
│   ├── provider/
│   │   ├── provider.go                # STT/LLM/TTS/Telephony interfaces
│   │   ├── factory.go                 # Provider construction from credentials
│   │   ├── llm_openai.go             # OpenAI-compatible LLM provider
│   │   ├── llm_vertex_claude.go      # Vertex AI Claude provider
│   │   ├── stt_openai.go             # Whisper STT provider
│   │   ├── stt_google.go             # Google Cloud Speech STT
│   │   ├── tts_openai.go             # OpenAI TTS provider
│   │   ├── tts_piper.go              # Piper local TTS provider
│   │   ├── telephony.go              # Telephony interfaces + types
│   │   ├── telephony_twilio.go       # Twilio telephony provider
│   │   └── telephony_asterisk.go     # Asterisk ARI telephony provider
│   ├── integration/
│   │   ├── mcp_client.go             # MCP JSON-RPC client
│   │   ├── mcp_pool.go               # MCP connection pool
│   │   ├── transport_stdio.go        # MCP stdio transport
│   │   ├── transport_http.go         # MCP HTTP transport
│   │   ├── transport_sse.go          # MCP SSE transport
│   │   ├── ragflow_client.go         # RAGFlow API client
│   │   ├── ragflow_types.go          # RAGFlow request/response types
│   │   ├── reranker_client.go        # TEI reranker client
│   │   └── database_client.go        # External DB query client
│   └── repository/                    # PostgreSQL + MySQL repositories
│       ├── repository.go             # Repository interfaces
│       ├── agent_repo.go             # Agents + versions
│       ├── version_repo.go           # Agent versions
│       ├── session_repo.go           # Sessions + turns
│       ├── credential_repo.go        # Encrypted credentials
│       ├── template_repo.go          # Agent templates
│       ├── sip_route_repo.go         # SIP routes
│       ├── database_query_repo.go    # Saved queries
│       ├── query_history_repo.go     # Query history
│       ├── feedback_repo.go          # User feedback
│       └── ragflow_user_repo.go      # RAGFlow user provisioning (MySQL)
└── Dockerfile
```