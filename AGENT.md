# AGENT.md

This file provides guidance to Claude Code (claude.ai/code) when working on the Advanced Agent Node feature.

**Do NOT use the word "phase" in code or tests for this feature.**

## Overview

The Agent Node feature adds a visual drag-and-drop canvas for building real-time voice agents. It is a new vertical — a separate `agent-engine` service (port 8097) with its own database, Kafka topic, and React Flow frontend. It does NOT extend the existing orchestrator.

Design docs:
- Requirements: `docs/AGENT-NODE-REQUIREMENTS.md`
- High-Level Design: `docs/AGENT-NODE-HLD.md`
- Low-Level Design: `docs/AGENT-NODE-LLD.md`

## Service Details

| Property | Value |
|----------|-------|
| Service name | `agent-engine` |
| Port | 8097 |
| Database | `unifiedvoice_agent_engine` |
| Kafka topic | `agent.sessions.lifecycle` |
| Config env prefix | `AGENT_ENGINE` |
| Dockerfile base | `debian:bookworm-slim` (not distroless — MCP stdio needs shell) |
| Max concurrent sessions | 50 per pod |
| Session hard limit | 2 hours |
| Idle timeout | 5 minutes |

## Latency Budgets

These are P95 targets for time from user-stops-speaking to first audio byte returned:

| Scenario | Target | Breakdown |
|----------|--------|-----------|
| No tools | < 500ms | VAD ~100ms + STT ~100ms + LLM first token ~150ms + TTS first chunk ~100ms |
| 1 tool call | < 800ms | + tool execution ~150ms + LLM resume ~100ms |
| Parallel tools | < 900ms | tools execute concurrently, cost = max(tool latencies) |

## Architecture

### Why Not the Orchestrator

The existing orchestrator is stateless fire-and-forget Kafka dispatch (minutes per step, no provider connections, no streaming). The agent-engine needs:
- Persistent per-session goroutines holding WebSocket + provider connections
- Token-by-token streaming at every stage (STT → LLM → TTS)
- Sub-500ms turn latency (vs minutes)
- Bidirectional audio over WebSocket

### Core Data Flow

```
Client (WebSocket) → Voice Trigger → STT (streaming) → LLM Brain (token streaming)
    → [optional: tool calls via MCP/RAGFlow, parallel execution]
    → TTS (speculative, sentence-boundary) → audio chunks back to client
```

Key behaviors:
- **Speculative TTS**: Start TTS on first sentence boundary from LLM, don't wait for full response
- **Barge-in**: User speech during TTS cancels playback, starts new STT, logs interruption point
- **Backpressure**: Buffer up to 2s of TTS audio; pause generation if client can't keep up
- **Parallel tools**: Multiple tool calls execute concurrently (max 5/turn, 50/session, 5s timeout each)

### Session State

- **Redis**: Active session state (variables, conversation history, turn count) with 2hr TTL
- **PostgreSQL**: Session metadata persisted on create; turn history bulk-inserted on session end
- **One session = one goroutine**: No shared mutable state between sessions

## Database Schema

Six tables in `unifiedvoice_agent_engine`:

| Table | Purpose |
|-------|---------|
| `agents` | Agent metadata, status (draft/deployed/paused/archived), settings JSONB |
| `agent_versions` | Immutable graph snapshots (JSONB `graph_data` = full React Flow serialization) |
| `agent_sessions` | Session lifecycle tracking (latencies, token counts, tool call counts) |
| `agent_session_turns` | Per-turn conversation history (bulk-inserted from Redis on session end) |
| `agent_credentials` | Encrypted credentials (AES-256-GCM BYTEA), referenced by ID in graph nodes |
| `agent_templates` | Pre-built clonable templates |

Migrations: `migrations/agent-engine/001_create_agent_engine_tables.up.sql`

## Node Types

11 node types across 5 categories:

| Category | Nodes |
|----------|-------|
| Triggers | Voice Trigger (WebSocket, future: Twilio/SIP) |
| AI | STT, LLM Brain, TTS |
| Tools | RAGFlow, MCP Tool, Function |
| Logic | Conditional, Variable, Conversation Memory |
| Output | Human Handoff |

## Integrations

### MCP (Model Context Protocol)
Custom Go client (no official Go SDK). Three transports:
- **stdio**: exec subprocess, communicate via stdin/stdout (needs `debian:bookworm-slim`, not distroless)
- **SSE**: HTTP Server-Sent Events
- **Streamable HTTP**: HTTP POST with streaming response

JSON-RPC 2.0 protocol: `initialize` → `tools/list` → `tools/call`. Connection pooled per agent.

### RAGFlow
REST API client: `POST /api/v1/retrieval` with dataset_id, question, top_k. Circuit breaker on failures.

### Providers
- **STT**: OpenAI Whisper (streaming), local faster-whisper (gRPC)
- **LLM**: OpenAI Chat Completions (streaming with tool_calls), Vertex AI, local vLLM/Ollama
- **TTS**: OpenAI TTS (streaming), Piper (local), ElevenLabs

## Frontend

### Routes
- `/agents` — Agent list (grid/table view)
- `/agents/[id]` — React Flow canvas editor
- `/agents/[id]/sessions` — Session history

### Key Components
```
<AgentCanvasPage>
  <ReactFlowProvider>
    <NodePalette />           // Left: draggable node types
    <CanvasWorkspace />       // Center: React Flow canvas
    <NodeConfigPanel />       // Right slide-out: selected node config
    <TestPanel />             // Right drawer: live voice test
  </ReactFlowProvider>
</AgentCanvasPage>
```

### Dependencies
- `@xyflow/react` v12 — React Flow canvas (new dependency, not currently installed)
- Zustand store for canvas state (nodes, edges, undo/redo, dirty tracking, validation)
- Bidirectional WebSocket hook (`useAgentTest`) extending `useStreamingSTT` pattern with audio playback

### Sidebar
Add nav item in `web/src/components/layout/sidebar.tsx`:
```typescript
{ label: "Agents", href: "/agents", icon: Bot }  // from lucide-react
```

## WebSocket Protocol

Endpoint: `GET /v1/agents/:agent_id/connect?token=jwt&version=N&format=pcm_s16le&sample_rate=16000`

| Direction | Frame Type | Content |
|-----------|-----------|---------|
| Client → Server | Binary | PCM audio chunks (100ms intervals) |
| Client → Server | Text JSON | `{type: "end_session"}`, `{type: "barge_in"}` |
| Server → Client | Text JSON | `session_started`, `partial`, `stt_final`, `tts_start`, `tts_end`, `trace`, `error` |
| Server → Client | Binary | TTS PCM audio chunks |

## Critical Constraints

1. **Do NOT extend the orchestrator** — agent-engine is a separate service
2. **Do NOT store secrets in graph JSON** — reference `credential_id` only; credentials encrypted in DB
3. **Do NOT use distroless Docker base** — MCP stdio transport needs shell to exec subprocesses
4. **Do NOT wait for full LLM response before TTS** — stream on sentence boundaries
5. **Do NOT block on tool calls** — execute concurrently with timeout
6. **Do NOT share mutable session state** — one session = one goroutine + one Redis key
7. **Do NOT mutate deployed versions** — editing a draft creates a new version; live sessions use immutable snapshots

## Infrastructure Changes

When deploying, these files need updates:
- `scripts/init-databases.sql` — add `CREATE DATABASE unifiedvoice_agent_engine`
- `go.work` — add `./services/agent-engine`
- `Makefile` — add to SERVICES list, add `run-agent-engine` target
- `scripts/kind-deploy.sh` — add to SERVICES array, docker build, image load
- `deployments/k8s/base/` — Deployment, Service, ConfigMap, HPA (min 2, max 8), PDB
- `deployments/k8s/ingress/` — WebSocket ingress with 4-hour proxy timeout
- `proto/agent/v1/agent.proto` — Kafka lifecycle event messages

## Reference Files

| Pattern | Reference implementation |
|---------|------------------------|
| WebSocket handler | `services/streaming-stt/internal/handler/ws_handler.go` |
| Service bootstrap | `services/orchestrator/cmd/server/main.go` |
| Repository (pgxpool + JSONB) | `services/orchestrator/internal/repository/postgres_pipeline.go` |
| Bidirectional WS hook | `web/src/hooks/use-streaming-stt.ts` |
| API client pattern | `web/src/lib/api/tts.ts` |
| TypeScript types | `web/src/lib/api/types.ts` |
| K8s WebSocket ingress | `deployments/k8s/ingress/ingress-streaming-stt.yaml` |
| Dockerfile | `services/streaming-stt/Dockerfile` |
