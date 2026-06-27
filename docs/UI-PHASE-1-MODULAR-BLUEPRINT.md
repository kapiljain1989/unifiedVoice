# UnifiedVoice — UI Phase 1: Modular Blueprint

| Field | Value |
|-------|-------|
| **Status** | Draft — Awaiting Approval |
| **Date** | 2026-06-27 |
| **Version** | 1.0 |
| **Depends On** | `PHASE-1-MODULAR-BLUEPRINT.md` (Backend), `PHASE-6-LLD-PART1-CORE-SERVICES.md`, `PHASE-6-LLD-PART2-PLATFORM-SERVICES.md` |

---

## Table of Contents

1. [Technology Constraints](#1-technology-constraints)
2. [System Overview](#2-system-overview)
3. [UI Module Decomposition](#3-ui-module-decomposition)
4. [Page Hierarchy & Routing Map](#4-page-hierarchy--routing-map)
5. [Module-to-Backend Service Mapping](#5-module-to-backend-service-mapping)
6. [Shared Component Strategy](#6-shared-component-strategy)
7. [Key Design Decisions](#7-key-design-decisions)

---

# 1. Technology Constraints

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Framework | Next.js 14+ (App Router) | SSR/SSG, file-based routing, React Server Components, layouts |
| Language | TypeScript 5+ | Type safety across API boundaries |
| UI Library | Shadcn/ui | Copy-paste components, full control, Tailwind-native |
| Styling | Tailwind CSS 3.4+ | Utility-first, design-token alignment, dark mode support |
| Server State | TanStack React Query v5 | Caching, deduplication, optimistic updates, infinite scroll |
| Client State | Zustand | Minimal boilerplate, persist middleware, devtools |
| Charts | Recharts | React-native, composable, Tailwind-compatible |
| Testing | Vitest + Testing Library + Playwright | Unit / component / E2E |
| API Mocking | MSW (Mock Service Worker) | Tests and Storybook |
| Deployment | Docker (standalone Next.js) | Behind Istio Ingress Gateway alongside backend |

---

# 2. System Overview

The UnifiedVoice UI is a single Next.js application serving two audiences through a unified codebase:

- **User Portal** — End-users upload audio, monitor transcription pipelines, view/edit transcripts, use TTS, manage billing and webhooks.
- **Admin Dashboard** — Platform administrators monitor system health, manage tenants, toggle feature flags, deploy ML models, and resolve failed jobs.

The application consumes **45+ REST endpoints** and **1 WebSocket endpoint** from the 21 backend microservices, all routed through the Istio API Gateway. Authentication uses JWT (RS256) with role-based access control (Owner, Admin, Member, Viewer).

---

# 3. UI Module Decomposition

## Tier 1 — Core User Modules

| Module | Name | Responsibility |
|--------|------|----------------|
| U1 | **Auth** | Login, registration, org invites, password management, API key management, org member RBAC |
| U2 | **Dashboard** | Overview stats (jobs, hours, accuracy), recent jobs list, usage summary chart, quick actions |
| U3 | **Audio Upload** | Single/batch file upload (drag-and-drop), pipeline config (language, provider, diarization, priority), upload progress |
| U4 | **Real-Time STT** | WebSocket streaming, live transcript with partial/final results, audio capture from microphone, session config |
| U5 | **Job Management** | Job list with filters/pagination, job detail with step-by-step pipeline viewer, agent decision display, cancel/retry |
| U6 | **Transcript Viewer** | Segment-based transcript with speakers, timestamps, confidence; inline editing with versioning; audio-synced playback |
| U7 | **Transcript Search** | Full-text search across all transcripts, filter by language/date/speaker/tag, result highlighting |
| U8 | **Export** | Multi-format export (SRT, VTT, TXT, DOCX, PDF, JSON, CSV), configurable options (timestamps, speakers) |
| U9 | **TTS Playground** | Text input with SSML toggle, voice browser with preview, speed/pitch controls, audio playback and download |

## Tier 2 — Platform Configuration Modules

| Module | Name | Responsibility |
|--------|------|----------------|
| U10 | **Billing & Usage** | Current/historical usage charts, quota bars, daily breakdown, plan details with limits |
| U11 | **Webhook Management** | Webhook CRUD, event type selection, delivery history with status/response, test webhook |
| U12 | **Notification Center** | Bell icon with unread count, notification dropdown, in-app notification list, mark read |
| U13 | **Settings** | STT config (provider, language, model), pipeline config (steps, enrichments), vocabulary/glossary editor |

## Tier 3 — Admin Dashboard Modules

| Module | Name | Responsibility | Required Role |
|--------|------|----------------|---------------|
| U14 | **System Health** | Service status grid (21 services), infrastructure health (PG, Redis, Kafka, MinIO, ES), GPU utilization cards | admin |
| U15 | **Tenant Management** | Tenant list with search/filter, tenant detail (usage, plan, members), feature overrides per tenant | admin |
| U16 | **Feature Flags** | Flag list with global toggle, per-tenant override management, rollout percentage | admin |
| U17 | **Model Management** | Model catalog (STT, TTS, LLM, diarization, translation), version deployment (canary/blue-green), metrics, training runs | admin |
| U18 | **Dead Letter Queue** | Failed job list, inspect job detail with error + pipeline state, retry/skip/escalate actions | admin |
| U19 | **Admin Analytics** | Usage trends (line charts), latency percentiles (P50/P90/P99), provider distribution, agent decision stats | admin |

---

# 4. Page Hierarchy & Routing Map

```
/                                   → Redirect to /dashboard
│
├── (auth)/                         [Auth layout — centered card, no sidebar]
│   ├── login                       U1 — Login page
│   └── register                    U1 — Registration page
│
├── (portal)/                       [Portal layout — sidebar + top bar]
│   ├── dashboard                   U2 — Overview dashboard
│   ├── upload                      U3 — Audio upload page
│   ├── stream                      U4 — Real-time streaming STT
│   ├── jobs                        U5 — Job list
│   │   └── [id]                    U5 — Job detail / pipeline viewer
│   ├── transcripts                 U6, U7 — Transcript list + search
│   │   └── [id]                    U6, U8 — Transcript viewer/editor + export
│   ├── tts                         U9 — TTS playground
│   ├── billing                     U10 — Billing & usage
│   └── settings/                   U13 — Settings root
│       ├── stt                     U13 — STT configuration
│       ├── pipeline                U13 — Pipeline configuration
│       ├── vocabularies            U13 — Vocabulary editor
│       ├── webhooks                U11 — Webhook management
│       ├── api-keys                U1 — API key management
│       └── members                 U1 — Organization members
│
├── (admin)/                        [Admin layout — admin sidebar + top bar]
│   └── admin/
│       ├── health                  U14 — System health dashboard
│       ├── tenants                 U15 — Tenant management
│       │   └── [id]               U15 — Tenant detail
│       ├── feature-flags           U16 — Feature flag management
│       ├── models                  U17 — Model management
│       │   └── [id]               U17 — Model detail / metrics
│       ├── dlq                     U18 — Dead letter queue
│       └── analytics               U19 — Admin analytics
│
└── api/                            [Next.js API routes — BFF proxy if needed]
    └── auth/                       Token refresh endpoint (httpOnly cookie)
```

**Route Groups:**
- `(auth)` — No sidebar, centered card layout. Unauthenticated access only.
- `(portal)` — Main sidebar with user navigation. Requires authentication.
- `(admin)` — Admin sidebar with system navigation. Requires `admin` or `owner` role.

---

# 5. Module-to-Backend Service Mapping

| UI Module | Backend REST Endpoints Consumed | Backend Service(s) |
|-----------|--------------------------------|---------------------|
| U1 Auth | `POST /v1/auth/{register,login,refresh,logout}`, `GET/PUT /v1/users/me`, `POST/GET/DELETE /v1/api-keys/*`, `POST/GET/PUT /v1/organizations/*/members` | Auth & User (Module 14) |
| U2 Dashboard | `GET /v1/jobs` (recent), `GET /v1/billing/usage` (summary), `GET /v1/analytics/overview` | Orchestrator (12), Billing (15), Analytics (17) |
| U3 Upload | `POST /v1/audio/upload`, `POST /v1/audio/upload-batch` | Ingestion (1) |
| U4 Streaming | `WSS /v1/stream/stt` | Streaming STT (4) |
| U5 Jobs | `GET /v1/jobs`, `GET /v1/jobs/{id}`, `DELETE /v1/jobs/{id}` | Orchestrator (12), Ingestion (1) |
| U6 Transcript | `GET /v1/transcripts/{id}`, `PATCH /v1/transcripts/{id}` | Transcript (9) |
| U7 Search | `GET /v1/transcripts`, `GET /v1/transcripts/search` | Transcript (9) |
| U8 Export | `GET /v1/transcripts/{id}/export?format=` | Transcript (9) |
| U9 TTS | `POST /v1/tts/synthesize`, `GET /v1/tts/voices` | TTS (5) |
| U10 Billing | `GET /v1/billing/usage`, `GET /v1/billing/usage/daily`, `GET /v1/billing/plan` | Billing (15) |
| U11 Webhooks | `POST/GET/PUT/DELETE /v1/webhooks/*`, `GET /v1/webhooks/*/deliveries` | Notification (16) |
| U12 Notifications | `GET /v1/notifications`, `PUT /v1/notifications/*/read` | Notification (16) |
| U13 Settings | `GET /v1/config/stt`, `PUT /v1/config/pipeline`, `POST/GET /v1/vocabularies` | Vocab & Config (11) |
| U14 Health | `GET /v1/admin/system/health` | Admin (18) |
| U15 Tenants | `GET /v1/admin/tenants` | Admin (18) |
| U16 Flags | `GET/PUT /v1/admin/feature-flags/*` | Admin (18) |
| U17 Models | `GET /v1/admin/models`, `POST /v1/admin/models/*/versions`, `GET /v1/admin/models/*/metrics`, `POST/GET /v1/admin/training/runs`, `GET /v1/admin/gpu/status` | ML Pipeline (21) |
| U18 DLQ | `GET /v1/admin/dead-letter-queue`, `POST /v1/admin/dead-letter-queue/*/resolve` | Admin (18) |
| U19 Analytics | `GET /v1/analytics/overview`, `GET /v1/analytics/latency`, `GET /v1/analytics/agent-decisions` | Analytics (17) |

---

# 6. Shared Component Strategy

### Layout Components
| Component | Purpose |
|-----------|---------|
| `AppSidebar` | Collapsible sidebar with role-filtered navigation links |
| `AdminSidebar` | Admin-specific sidebar with system navigation |
| `TopBar` | Logo, global search, notification bell (U12), user menu |
| `Breadcrumbs` | Auto-generated from route segments |
| `PageHeader` | Page title, description, action buttons |

### Data Display Components
| Component | Purpose |
|-----------|---------|
| `DataTable` | Sortable, filterable, paginated table (built on Shadcn `Table` + TanStack Table) |
| `StatusBadge` | Color-coded status indicator (queued, processing, completed, failed) |
| `StatCard` | Metric card with label, value, trend indicator |
| `EmptyState` | Placeholder for empty lists with action CTA |

### Media Components
| Component | Purpose |
|-----------|---------|
| `AudioPlayer` | Waveform-based audio playback with seek, speed, timestamp display |
| `FileDropzone` | Drag-and-drop upload area with file type validation |
| `UploadProgress` | Per-file progress bar with speed/ETA |

### Feedback Components
| Component | Purpose |
|-----------|---------|
| `Toast` | Success/error/info notifications (Shadcn Sonner) |
| `ConfirmDialog` | Destructive action confirmation modal |
| `LoadingSkeleton` | Per-page skeleton screens for loading states |

### Chart Components
| Component | Purpose |
|-----------|---------|
| `TrendChart` | Line chart for time-series data (usage, latency) |
| `BarChart` | Daily/monthly breakdown |
| `QuotaGauge` | Circular/bar gauge for quota usage percentage |
| `HealthGrid` | Color-coded grid of service/infra statuses |

---

# 7. Key Design Decisions

1. **App Router over Pages Router** — Enables React Server Components, nested layouts, streaming, and parallel routes. The admin and portal sections use separate layout groups with different sidebar configurations.

2. **Single codebase, route-based separation** — User portal (`/`) and admin dashboard (`/admin`) share the same Next.js app. No separate admin SPA. Role-based middleware gates admin routes.

3. **Shadcn/ui primitives, custom composites** — Use Shadcn's copy-paste primitives (`Button`, `Input`, `Dialog`, `Table`, `Select`, etc.) as building blocks. Build composite components (`DataTable`, `AudioPlayer`, `PipelineViewer`) on top. No external component library dependency at runtime.

4. **Server state via React Query, client state via Zustand** — React Query handles all API data (caching, refetch, optimistic updates). Zustand handles UI-local state (auth session, upload queue, streaming session, sidebar collapse, theme). Clear separation prevents state confusion.

5. **httpOnly cookie for JWT** — Access token stored in httpOnly cookie (set via Next.js API route BFF). Refresh token in memory only. Prevents XSS token theft. Next.js middleware reads the cookie for server-side route protection.

6. **Optimistic UI for edits** — Transcript edits (PATCH) and notification mark-read use optimistic updates via React Query mutations. Rollback on failure with toast notification.

7. **WebSocket singleton for streaming STT** — Single `WebSocketManager` instance per session. Auto-reconnect with exponential backoff. Audio captured via Web Audio API (MediaStream → AudioWorklet → PCM frames). Protocol matches backend Module 4 WebSocket spec exactly.

8. **Virtualized long lists** — Transcript segments (potentially 1000+ per document) and job lists use virtualized rendering (`@tanstack/react-virtual`) to maintain 60fps scroll performance.

---

**End of UI Phase 1.** Phase 2 covers Functional and Non-Functional Requirements per module.
