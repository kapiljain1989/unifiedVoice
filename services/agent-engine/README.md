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
| LLM | OpenAI | `api_key`, models: gpt-4o, gpt-4o-mini |
| LLM | Vertex Claude | `project_id`, `location`, models: claude-sonnet-4-5, claude-opus-4 |
| STT | OpenAI Whisper | Streaming with VAD, 16kHz PCM |
| TTS | OpenAI | HTTP streaming synthesis |
| TTS | Piper | Local/remote via HTTP |
| Telephony | Twilio | Calls, DTMF, transfers, recording, conferencing |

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
| 006 | IVR template seed data |

Run migrations:

```bash
make migrate
# or manually:
migrate -path migrations/agent-engine -database "postgres://unifiedvoice:dev_password@localhost:5433/unifiedvoice_agent_engine?sslmode=disable" up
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

## Project Layout

```
services/agent-engine/
├── cmd/server/main.go                 # Entry point
├── config.yaml                        # Default config
├── internal/
│   ├── domain/                        # Models, graph definition, node types
│   ├── handler/
│   │   ├── agent_handler.go           # Agent CRUD endpoints
│   │   ├── ws_handler.go              # WebSocket session handler
│   │   ├── credential_handler.go      # Credential management
│   │   ├── database_handler.go        # Database/text-to-SQL endpoints
│   │   ├── ragflow_handler.go         # RAGFlow management endpoints
│   │   ├── campaign_handler.go        # Campaign batch endpoints
│   │   ├── sip_handler.go             # SIP routes + Twilio webhooks
│   │   └── template_handler.go        # Template listing
│   ├── service/
│   │   ├── agent_service.go           # Agent lifecycle
│   │   ├── graph_engine.go            # Core graph execution engine
│   │   ├── session_manager.go         # Session state (Redis + Postgres)
│   │   ├── pipeline.go                # Node pipeline orchestration
│   │   ├── node_llm.go                # LLM streaming + tool calls
│   │   ├── node_tts.go                # TTS streaming
│   │   ├── node_tools.go              # Tool execution (MCP, functions)
│   │   ├── node_enrichment.go         # RAGFlow, DB, variable enrichment
│   │   ├── node_output.go             # Output node handling
│   │   ├── graph_utils.go             # Graph compilation utilities
│   │   ├── credential_service.go      # Credential encryption/CRUD
│   │   ├── database_service.go        # Text-to-SQL, query execution
│   │   ├── campaign_service.go        # Batch campaign execution
│   │   ├── sip_service.go             # SIP route management
│   │   └── ragflow_management_service.go
│   ├── provider/
│   │   ├── factory.go                 # Provider construction from credentials
│   │   ├── openai_llm.go             # OpenAI LLM provider
│   │   ├── vertex_claude_llm.go      # Vertex AI Claude provider
│   │   ├── openai_stt.go             # Whisper STT provider
│   │   ├── openai_tts.go             # OpenAI TTS provider
│   │   ├── piper_tts.go              # Piper TTS provider
│   │   └── twilio_telephony.go       # Twilio telephony provider
│   ├── integration/
│   │   ├── mcp_client.go             # MCP JSON-RPC client + connection pool
│   │   ├── ragflow_client.go         # RAGFlow API client
│   │   └── database_client.go        # External DB query client
│   └── repository/                    # PostgreSQL repositories
└── Dockerfile
```