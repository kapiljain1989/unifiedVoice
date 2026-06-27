# UnifiedVoice — UI Phase 3: Task Decomposition

| Field | Value |
|-------|-------|
| **Status** | Draft — Awaiting Approval |
| **Date** | 2026-06-27 |
| **Version** | 1.0 |
| **Depends On** | `UI-PHASE-2-REQUIREMENTS-GATHERING.md` |

---

## Legend

| Category | Tag | Description |
|----------|-----|-------------|
| Components & UI | `[UI]` | React components, layouts, styling, animations |
| State & Data | `[DATA]` | API client functions, React Query hooks, Zustand stores, data transforms |
| Infrastructure | `[INFRA]` | Project setup, routing, middleware, testing, build config, CI/CD |

| Priority | Meaning |
|----------|---------|
| P0 | MVP — required for first usable release |
| P1 | Post-MVP — important but can ship without |
| P2 | Future — nice to have |

| Effort | Meaning |
|--------|---------|
| S | < 1 day |
| M | 1-3 days |
| L | 3-5 days |
| XL | 5-10 days |

---

## Table of Contents

1. [Shared Infrastructure (Foundation)](#1-shared-infrastructure-foundation)
2. [Module U1: Auth](#2-module-u1-auth)
3. [Module U2: Dashboard](#3-module-u2-dashboard)
4. [Module U3: Audio Upload](#4-module-u3-audio-upload)
5. [Module U4: Real-Time STT](#5-module-u4-real-time-stt)
6. [Module U5: Job Management](#6-module-u5-job-management)
7. [Module U6: Transcript Viewer](#7-module-u6-transcript-viewer)
8. [Module U7: Transcript Search](#8-module-u7-transcript-search)
9. [Module U8: Export](#9-module-u8-export)
10. [Module U9: TTS Playground](#10-module-u9-tts-playground)
11. [Module U10: Billing & Usage](#11-module-u10-billing--usage)
12. [Module U11: Webhook Management](#12-module-u11-webhook-management)
13. [Module U12: Notification Center](#13-module-u12-notification-center)
14. [Module U13: Settings](#14-module-u13-settings)
15. [Module U14: Admin System Health](#15-module-u14-admin-system-health)
16. [Module U15: Admin Tenant Management](#16-module-u15-admin-tenant-management)
17. [Module U16: Admin Feature Flags](#17-module-u16-admin-feature-flags)
18. [Module U17: Admin Model Management](#18-module-u17-admin-model-management)
19. [Module U18: Admin Dead Letter Queue](#19-module-u18-admin-dead-letter-queue)
20. [Module U19: Admin Analytics](#20-module-u19-admin-analytics)
21. [Dependency Graph & Build Order](#21-dependency-graph--build-order)
22. [Summary](#22-summary)

---

# 1. Shared Infrastructure (Foundation)

All modules depend on this foundation layer.

## 1.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| S-A.1 | Install and configure Shadcn/ui: Button, Input, Label, Card, Dialog, Sheet, Dropdown, Table, Select, Tabs, Badge, Tooltip, Separator, Switch, Slider, Textarea, Avatar, Popover, Command, Skeleton, Sonner (toast) | P0 | M | — |
| S-A.2 | Build `AppSidebar` — collapsible sidebar with navigation links, role-based filtering, active link highlight | P0 | L | S-A.1 |
| S-A.3 | Build `AdminSidebar` — admin navigation sidebar variant | P0 | M | S-A.2 |
| S-A.4 | Build `TopBar` — logo, global search trigger, notification bell slot, user menu dropdown | P0 | M | S-A.1 |
| S-A.5 | Build `PageHeader` — title, description, action buttons slot | P0 | S | S-A.1 |
| S-A.6 | Build `Breadcrumbs` — auto-generated from route segments | P0 | S | — |
| S-A.7 | Build `DataTable` — generic sortable, filterable, paginated table using TanStack Table + Shadcn Table | P0 | L | S-A.1 |
| S-A.8 | Build `StatusBadge` — color-coded badge for job/service statuses | P0 | S | S-A.1 |
| S-A.9 | Build `StatCard` — metric value, label, trend arrow, loading skeleton | P0 | S | S-A.1 |
| S-A.10 | Build `EmptyState` — icon, message, CTA button for empty lists | P0 | S | S-A.1 |
| S-A.11 | Build `ConfirmDialog` — destructive action confirmation modal | P0 | S | S-A.1 |
| S-A.12 | Build `LoadingSkeleton` — page-level skeleton patterns for each layout | P0 | M | S-A.1 |
| S-A.13 | Configure Tailwind theme: brand colors, semantic status colors, dark mode, spacing scale, typography | P0 | M | — |
| S-A.14 | Build dark/light mode toggle with `next-themes` provider | P1 | S | S-A.13 |

## 1.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| S-B.1 | Build API client (`lib/api/client.ts`): Axios instance with base URL, JWT header injection, 401 refresh interceptor, error normalization | P0 | L | — |
| S-B.2 | Define shared TypeScript types (`types/api.ts`): ApiResponse, ApiError, PaginatedResponse, SortOrder | P0 | S | — |
| S-B.3 | Configure React Query provider: default stale/cache times, retry logic, devtools | P0 | S | S-B.1 |
| S-B.4 | Build query key factory (`lib/api/queryKeys.ts`) | P0 | S | S-B.3 |
| S-B.5 | Build `uiStore` (Zustand): sidebar collapsed, theme preference, with `persist` middleware | P0 | S | — |

## 1.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| S-C.1 | Initialize Next.js 14 project with App Router, TypeScript, Tailwind, ESLint, Prettier | P0 | M | — |
| S-C.2 | Create route group layouts: `(auth)/layout.tsx` (centered card), `(portal)/layout.tsx` (sidebar), `(admin)/layout.tsx` (admin sidebar) | P0 | M | S-A.2, S-A.3, S-A.4 |
| S-C.3 | Build `middleware.ts`: auth check (redirect to /login if no cookie), admin role check for /admin routes | P0 | M | S-B.1 |
| S-C.4 | Create per-route `loading.tsx` files with skeleton screens | P0 | M | S-A.12 |
| S-C.5 | Create per-route `error.tsx` files with error boundary | P0 | S | — |
| S-C.6 | Configure MSW for API mocking (dev server + tests) | P0 | M | S-B.1 |
| S-C.7 | Configure Vitest + Testing Library | P0 | M | S-C.1 |
| S-C.8 | Configure Playwright for E2E tests | P1 | M | S-C.1 |
| S-C.9 | Dockerfile: multi-stage build, standalone Next.js output | P0 | M | S-C.1 |
| S-C.10 | Environment variable config: `NEXT_PUBLIC_API_URL`, `NEXT_PUBLIC_WS_URL` | P0 | S | S-C.1 |
| S-C.11 | CI pipeline config: lint → type-check → test → build | P1 | M | S-C.7 |

---

# 2. Module U1: Auth

## U1.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U1A.1 | Build `LoginForm` — email/password inputs, submit button, register link, validation | P0 | M | S-A.1 |
| U1A.2 | Build `RegisterForm` — name, email, password, org name, validation | P0 | M | S-A.1 |
| U1A.3 | Build `UserMenu` — dropdown with name, role badge, settings link, logout | P0 | S | S-A.1 |
| U1A.4 | Build `ApiKeyTable` — list keys (masked), create button, revoke button | P0 | M | S-A.7 |
| U1A.5 | Build `ApiKeyCreateDialog` — show generated key once with copy button | P0 | S | S-A.1 |
| U1A.6 | Build `MemberTable` — list org members with role dropdown, invite button | P1 | M | S-A.7 |
| U1A.7 | Build `InviteMemberDialog` — email input, role selector | P1 | S | S-A.1 |

## U1.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U1B.1 | Build `authStore` (Zustand): user, isAuthenticated, login/logout/refresh actions, `persist` middleware | P0 | M | S-B.5 |
| U1B.2 | Build auth API client (`lib/api/auth.ts`): register, login, refresh, logout | P0 | M | S-B.1 |
| U1B.3 | Build `useLogin`, `useRegister`, `useLogout` mutation hooks | P0 | S | U1B.2, S-B.3 |
| U1B.4 | Build `useCurrentUser` query hook | P0 | S | U1B.2 |
| U1B.5 | Build API key API client + `useApiKeys`, `useCreateApiKey`, `useRevokeApiKey` hooks | P0 | M | S-B.1 |
| U1B.6 | Build member API client + `useOrgMembers`, `useInviteMember`, `useUpdateMemberRole` hooks | P1 | M | S-B.1 |

## U1.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U1C.1 | Create `/login` and `/register` pages with auth layout | P0 | S | U1A.1, U1A.2 |
| U1C.2 | Create Next.js API route `/api/auth/refresh` for httpOnly cookie management | P0 | M | U1B.2 |
| U1C.3 | Build `RequireRole` and `RequirePermission` wrapper components | P0 | S | U1B.1 |
| U1C.4 | E2E test: full login flow (form → API → redirect → dashboard) | P0 | M | U1C.1 |

---

# 3. Module U2: Dashboard

## U2.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U2A.1 | Build dashboard stat cards row (total jobs, audio hours, accuracy, active streams) using `StatCard` | P0 | S | S-A.9 |
| U2A.2 | Build `RecentJobsTable` — last 10 jobs with status badge, clickable rows | P0 | M | S-A.7, S-A.8 |
| U2A.3 | Build `UsageTrendChart` — line chart (daily STT minutes, 30 days) using Recharts | P0 | M | — |
| U2A.4 | Build `QuotaBar` — horizontal bar with used/limit labels and percentage | P0 | S | S-A.1 |
| U2A.5 | Build quick action buttons row (Upload, Stream, TTS) | P1 | S | S-A.1 |
| U2A.6 | Build `ProviderDonutChart` — local vs API distribution | P1 | S | — |

## U2.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U2B.1 | Build analytics API client + `useAnalyticsOverview` hook | P0 | S | S-B.1 |
| U2B.2 | Build `useRecentJobs` hook (page_size=10, sort=created_at desc) | P0 | S | S-B.1 |
| U2B.3 | Build `useUsageSummary` hook | P0 | S | S-B.1 |

## U2.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U2C.1 | Create `/dashboard` page composing all dashboard components | P0 | M | U2A.1-4 |
| U2C.2 | E2E test: dashboard loads, stat cards show data, chart renders | P0 | M | U2C.1 |

---

# 4. Module U3: Audio Upload

## U3.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U3A.1 | Build `FileDropzone` — drag-and-drop area with format/size validation, file picker trigger | P0 | L | S-A.1 |
| U3A.2 | Build `UploadFileList` — selected files with name, size, status, individual progress bar, remove button | P0 | M | S-A.1 |
| U3A.3 | Build `PipelineConfigForm` — language dropdown, provider selector, diarization toggle, speakers input, priority selector | P0 | M | S-A.1 |
| U3A.4 | Build `UploadProgress` — overall progress bar with speed and ETA | P0 | S | S-A.1 |
| U3A.5 | Build `UploadSuccess` — job ID, estimated wait, "View Job" link | P0 | S | S-A.1 |

## U3.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U3B.1 | Build `uploadStore` (Zustand): file queue, upload progress, pipeline config, `persist` middleware | P0 | M | S-B.5 |
| U3B.2 | Build upload API client: single upload (XHR with progress), batch upload | P0 | L | S-B.1 |
| U3B.3 | Build `useUpload` mutation hook with progress tracking | P0 | M | U3B.2 |
| U3B.4 | Build client-side file validator (size, type, duration via AudioContext) | P0 | M | — |

## U3.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U3C.1 | Create `/upload` page composing dropzone, file list, config form | P0 | M | U3A.1-5 |
| U3C.2 | E2E test: select file, configure pipeline, upload, see success | P0 | M | U3C.1 |

---

# 5. Module U4: Real-Time STT

## U4.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U4A.1 | Build `SessionConfigPanel` — language, provider, vocabulary, sample rate, interim toggle | P0 | M | S-A.1 |
| U4A.2 | Build `MicrophoneSelector` — dropdown of available audio input devices | P0 | M | — |
| U4A.3 | Build `RecordControls` — start/stop/pause buttons with recording indicator | P0 | M | S-A.1 |
| U4A.4 | Build `ConnectionIndicator` — status dot (connected/connecting/reconnecting/disconnected) | P0 | S | S-A.8 |
| U4A.5 | Build `StreamingTranscript` — live text display with partial (gray) and final (black) segments | P0 | L | S-A.1 |
| U4A.6 | Build `SessionStats` — duration timer, word count, segment count | P0 | S | — |
| U4A.7 | Build `AudioLevelMeter` — VU meter showing input volume | P1 | M | — |
| U4A.8 | Build `SessionSummary` — end-of-session summary with save option | P0 | M | S-A.1 |

## U4.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U4B.1 | Build `WebSocketManager` class: connect, authenticate, send frames, receive messages, auto-reconnect | P0 | XL | S-B.1 |
| U4B.2 | Build `AudioCaptureManager`: MediaStream → AudioWorklet → PCM frames | P0 | L | — |
| U4B.3 | Build `streamingStore` (Zustand): session state, connection status, transcript segments, session stats | P0 | M | S-B.5 |
| U4B.4 | Build `useStreamingSTT` hook: orchestrates WebSocketManager + AudioCaptureManager + store | P0 | L | U4B.1, U4B.2, U4B.3 |

## U4.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U4C.1 | Create `/stream` page composing all streaming components | P0 | M | U4A.1-8 |
| U4C.2 | WebSocket mock for tests (MSW or custom) | P1 | M | U4B.1 |
| U4C.3 | E2E test: start session, verify connection, stop session | P1 | L | U4C.1 |

---

# 6. Module U5: Job Management

## U5.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U5A.1 | Build `JobListPage` — DataTable with status filter, sort, pagination | P0 | M | S-A.7, S-A.8 |
| U5A.2 | Build `PipelineViewer` — visual step-by-step pipeline diagram with status per step | P0 | L | S-A.8 |
| U5A.3 | Build `StepDetail` — expandable step info: provider, model, duration, progress, error | P0 | M | S-A.1 |
| U5A.4 | Build `AgentDecisionBlock` — provider, model, confidence bar, reasoning text | P1 | M | S-A.1 |
| U5A.5 | Build `JobActions` — cancel button (with confirm), "View Transcript" link | P0 | S | S-A.11 |

## U5.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U5B.1 | Build jobs API client: list (paginated), get detail, cancel | P0 | M | S-B.1 |
| U5B.2 | Build `useJobs` infinite query hook with filters | P0 | M | U5B.1, S-B.3 |
| U5B.3 | Build `useJob(id)` query hook with 5s refetch for in-progress jobs | P0 | S | U5B.1 |
| U5B.4 | Build `useCancelJob` mutation hook | P0 | S | U5B.1 |

## U5.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U5C.1 | Create `/jobs` list page | P0 | S | U5A.1 |
| U5C.2 | Create `/jobs/[id]` detail page with pipeline viewer | P0 | M | U5A.2-5 |
| U5C.3 | E2E test: list jobs, click job, see pipeline, cancel job | P0 | M | U5C.1, U5C.2 |

---

# 7. Module U6: Transcript Viewer

## U6.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U6A.1 | Build `TranscriptViewer` — virtualized segment list with speaker colors, timestamps | P0 | L | S-A.1 |
| U6A.2 | Build `SegmentRow` — speaker avatar, text, timestamp badge, confidence dot, edit trigger | P0 | M | U6A.1 |
| U6A.3 | Build `SegmentEditor` — inline edit mode (click to edit, Enter to save, Esc to cancel) | P0 | M | U6A.2 |
| U6A.4 | Build `EnrichmentPanel` — tabs for summary, entities, action items, topics, sentiment | P0 | L | S-A.1 |
| U6A.5 | Build `VersionHistoryDrawer` — version list with timestamp, diff view | P0 | M | S-A.1 |
| U6A.6 | Build `SpeakerPanel` — sidebar with speaker list, speaking time, rename | P1 | M | S-A.1 |
| U6A.7 | Build `AudioSyncPlayer` — waveform player with seek, transcript highlight sync | P1 | L | — |
| U6A.8 | Build `TranscriptToolbar` — search within transcript, filter by speaker, jump to segment | P1 | M | S-A.1 |
| U6A.9 | Build `PIIHighlight` — detected PII entities highlighted with redact option | P1 | M | U6A.2 |

## U6.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U6B.1 | Build transcript API client: get, edit, list versions | P0 | M | S-B.1 |
| U6B.2 | Build `useTranscript(id)` query hook | P0 | S | U6B.1 |
| U6B.3 | Build `useEditTranscript` mutation hook with optimistic update | P0 | M | U6B.1 |
| U6B.4 | Build `useTranscriptVersions(id)` query hook | P0 | S | U6B.1 |
| U6B.5 | Build client-side diff utility for version comparison | P0 | M | — |

## U6.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U6C.1 | Create `/transcripts/[id]` page composing viewer, enrichment panel, toolbar | P0 | M | U6A.1-5 |
| U6C.2 | Add keyboard shortcuts (J/K nav, E edit, Space play/pause) | P1 | M | U6C.1 |
| U6C.3 | E2E test: load transcript, edit segment, verify version created | P0 | M | U6C.1 |

---

# 8. Module U7: Transcript Search

## U7.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U7A.1 | Build `TranscriptSearchBar` — search input with debounce, clear button | P0 | S | S-A.1 |
| U7A.2 | Build `SearchFilters` — date range, language, tags, folder, status selectors | P0 | M | S-A.1 |
| U7A.3 | Build `SearchResultCard` — title, date, duration, language, highlighted snippet | P0 | M | S-A.1 |
| U7A.4 | Build `TranscriptListView` — DataTable view of transcripts (alternative to search results) | P0 | M | S-A.7 |

## U7.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U7B.1 | Build search API client: list transcripts, full-text search | P0 | S | S-B.1 |
| U7B.2 | Build `useTranscripts` infinite query hook with filters | P0 | M | U7B.1 |
| U7B.3 | Build `useTranscriptSearch(query)` query hook with debounce | P0 | M | U7B.1 |

## U7.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U7C.1 | Create `/transcripts` list page with search and filters | P0 | M | U7A.1-4 |
| U7C.2 | E2E test: search for term, verify results, click through to transcript | P0 | M | U7C.1 |

---

# 9. Module U8: Export

## U8.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U8A.1 | Build `ExportDialog` — format selector (SRT/VTT/TXT/DOCX/PDF/JSON/CSV), options (timestamps, speakers) | P0 | M | S-A.1 |
| U8A.2 | Build `FormatPreview` — preview first few lines in selected format | P1 | M | U8A.1 |

## U8.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U8B.1 | Build export API client: download as blob, trigger browser download | P0 | M | S-B.1 |
| U8B.2 | Build `useExportTranscript` mutation hook | P0 | S | U8B.1 |

## U8.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U8C.1 | Integrate export dialog into transcript viewer page (`/transcripts/[id]`) | P0 | S | U8A.1, U6C.1 |
| U8C.2 | E2E test: open export dialog, select format, download file | P0 | M | U8C.1 |

---

# 10. Module U9: TTS Playground

## U9.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U9A.1 | Build `TTSTextInput` — textarea with character count, limit indicator | P0 | S | S-A.1 |
| U9A.2 | Build `VoiceBrowser` — voice list with language, gender, preview play button | P0 | M | S-A.1 |
| U9A.3 | Build `TTSControls` — speed slider, pitch slider, format selector | P0 | M | S-A.1 |
| U9A.4 | Build `TTSAudioPlayer` — play synthesized audio, download button | P0 | M | — |
| U9A.5 | Build `SSMLEditor` — textarea with SSML syntax highlighting | P1 | L | S-A.1 |

## U9.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U9B.1 | Build TTS API client: synthesize, list voices | P0 | S | S-B.1 |
| U9B.2 | Build `useVoices` query hook | P0 | S | U9B.1 |
| U9B.3 | Build `useSynthesize` mutation hook | P0 | S | U9B.1 |

## U9.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U9C.1 | Create `/tts` page composing text input, voice browser, controls, player | P0 | M | U9A.1-4 |
| U9C.2 | E2E test: enter text, select voice, generate, play audio | P0 | M | U9C.1 |

---

# 11. Module U10: Billing & Usage

## U10.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U10A.1 | Build `UsageOverview` — stat cards for STT minutes, streaming, TTS chars, storage, API calls | P0 | M | S-A.9 |
| U10A.2 | Build `QuotaSection` — quota bars for each resource (used/limit) | P0 | M | S-A.1 |
| U10A.3 | Build `DailyUsageChart` — bar chart with date range selector | P0 | M | — |
| U10A.4 | Build `CostBreakdownTable` — per-resource costs | P0 | M | S-A.7 |
| U10A.5 | Build `PlanCard` — plan name, limits, upgrade CTA | P0 | S | S-A.1 |
| U10A.6 | Build `QuotaWarningBanner` — alert when approaching 80%/90% limit | P1 | S | S-A.1 |

## U10.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U10B.1 | Build billing API client: usage, daily, plan | P0 | S | S-B.1 |
| U10B.2 | Build `useUsage`, `useDailyUsage`, `usePlan` query hooks | P0 | M | U10B.1 |

## U10.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U10C.1 | Create `/billing` page composing all billing components | P0 | M | U10A.1-5 |
| U10C.2 | E2E test: billing page loads, charts render, period selector works | P0 | M | U10C.1 |

---

# 12. Module U11: Webhook Management

## U11.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U11A.1 | Build `WebhookTable` — URL, events, enabled toggle, actions | P0 | M | S-A.7 |
| U11A.2 | Build `WebhookCreateDialog` — URL input, event checkboxes, secret input | P0 | M | S-A.1 |
| U11A.3 | Build `WebhookEditDialog` — pre-filled edit form | P0 | S | U11A.2 |
| U11A.4 | Build `DeliveryLog` — expandable table of delivery attempts with status, timestamp, response | P0 | M | S-A.7 |

## U11.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U11B.1 | Build webhook API client: CRUD + deliveries | P0 | M | S-B.1 |
| U11B.2 | Build `useWebhooks`, `useCreateWebhook`, `useUpdateWebhook`, `useDeleteWebhook` hooks | P0 | M | U11B.1 |
| U11B.3 | Build `useWebhookDeliveries(id)` hook | P0 | S | U11B.1 |

## U11.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U11C.1 | Create `/settings/webhooks` page | P0 | M | U11A.1-4 |
| U11C.2 | E2E test: create webhook, verify in list, view deliveries | P0 | M | U11C.1 |

---

# 13. Module U12: Notification Center

## U12.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U12A.1 | Build `NotificationBell` — bell icon with unread count badge | P0 | S | S-A.1 |
| U12A.2 | Build `NotificationDropdown` — popover with latest 10 notifications, clickable rows | P0 | M | S-A.1 |
| U12A.3 | Build `NotificationItem` — type icon, title, message, timestamp, read/unread styling | P0 | S | S-A.1 |
| U12A.4 | Build `NotificationListPage` — full list with pagination and type filter | P1 | M | S-A.7 |

## U12.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U12B.1 | Build notification API client: list, mark read | P0 | S | S-B.1 |
| U12B.2 | Build `useNotifications` query hook (poll every 30s for unread count) | P0 | M | U12B.1 |
| U12B.3 | Build `useMarkRead` mutation hook with optimistic update | P0 | S | U12B.1 |
| U12B.4 | Build `notificationStore` (Zustand): unread count cache for instant badge updates | P0 | S | S-B.5 |

## U12.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U12C.1 | Integrate `NotificationBell` into `TopBar` | P0 | S | U12A.1, S-A.4 |
| U12C.2 | Create `/settings/notifications` full list page (optional) | P1 | S | U12A.4 |

---

# 14. Module U13: Settings

## U13.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U13A.1 | Build `STTConfigForm` — provider dropdown, strategy selector, language, diarization toggle | P0 | M | S-A.1 |
| U13A.2 | Build `PipelineConfigForm` — enrichment step toggles (summary, entities, actions, topics, sentiment, PII, translation) | P0 | M | S-A.1 |
| U13A.3 | Build `VocabularyEditor` — add vocabulary name, word list with boost factor, delete | P0 | L | S-A.1 |
| U13A.4 | Build `GlossaryEditor` — source/target word pair list | P1 | M | S-A.1 |

## U13.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U13B.1 | Build config API client: get STT config, update pipeline, CRUD vocabularies | P0 | M | S-B.1 |
| U13B.2 | Build `useSTTConfig`, `useUpdatePipeline`, `useVocabularies`, `useCreateVocabulary` hooks | P0 | M | U13B.1 |

## U13.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U13C.1 | Create `/settings` page with tab navigation (STT, Pipeline, Vocabularies) | P0 | M | U13A.1-3 |
| U13C.2 | Create `/settings/api-keys` page | P0 | S | U1A.4 |
| U13C.3 | Create `/settings/members` page | P1 | S | U1A.6 |
| U13C.4 | E2E test: update STT config, save, verify persisted | P0 | M | U13C.1 |

---

# 15. Module U14: Admin System Health

## U14.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U14A.1 | Build `ServiceHealthGrid` — card grid of 21 services with status color, name, last check | P0 | L | S-A.8 |
| U14A.2 | Build `InfraStatusPanel` — PostgreSQL, Redis, Kafka, MinIO, ES status bars | P0 | M | S-A.1 |
| U14A.3 | Build `GPUUtilizationCards` — per-GPU: memory bar, model name, temperature | P0 | M | S-A.1 |
| U14A.4 | Build `SystemStatusBanner` — "All systems operational" or "N services degraded" | P0 | S | S-A.1 |

## U14.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U14B.1 | Build admin API client: system health | P0 | S | S-B.1 |
| U14B.2 | Build `useSystemHealth` query hook (refetch every 30s) | P0 | S | U14B.1 |

## U14.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U14C.1 | Create `/admin/health` page composing health components | P0 | M | U14A.1-4 |
| U14C.2 | E2E test: health page loads, shows service statuses | P0 | M | U14C.1 |

---

# 16. Module U15: Admin Tenant Management

## U15.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U15A.1 | Build `TenantTable` — DataTable with search, columns: name, plan, members, usage | P0 | M | S-A.7 |
| U15A.2 | Build `TenantDetailDrawer` — full tenant info, usage, members, feature overrides | P0 | L | S-A.1 |
| U15A.3 | Build `TenantFeatureOverrides` — toggle list within tenant detail | P1 | M | S-A.1 |

## U15.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U15B.1 | Build admin tenant API client + `useTenants` hook | P0 | M | S-B.1 |

## U15.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U15C.1 | Create `/admin/tenants` page with tenant table and detail drawer | P0 | M | U15A.1-2 |

---

# 17. Module U16: Admin Feature Flags

## U16.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U16A.1 | Build `FeatureFlagTable` — name, description, global toggle switch, override count | P0 | M | S-A.7 |
| U16A.2 | Build `FlagOverrideDialog` — manage per-tenant overrides for a flag | P0 | M | S-A.1 |

## U16.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U16B.1 | Build feature flag API client + `useFeatureFlags`, `useToggleFlag` hooks | P0 | M | S-B.1 |

## U16.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U16C.1 | Create `/admin/feature-flags` page | P0 | M | U16A.1-2 |

---

# 18. Module U17: Admin Model Management

## U17.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U17A.1 | Build `ModelCatalog` — card grid with model type icon, name, version, status badge | P0 | L | S-A.1 |
| U17A.2 | Build `DeployVersionDialog` — version tag, strategy selector, canary % slider | P0 | M | S-A.1 |
| U17A.3 | Build `ModelMetricsPage` — accuracy, latency, throughput, error rate charts | P0 | L | — |
| U17A.4 | Build `TrainingRunTable` — DataTable with status, progress bar, GPU usage, duration | P0 | M | S-A.7 |
| U17A.5 | Build `TriggerTrainingDialog` — model selector, hyperparams form, GPU count, dataset path | P0 | M | S-A.1 |
| U17A.6 | Build `GPUStatusPage` — node cards with GPU bars, model allocation | P0 | M | S-A.1 |
| U17A.7 | Build `CanaryProgress` — step indicator (10%→25%→50%→100%) with promote/rollback | P1 | M | S-A.1 |

## U17.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U17B.1 | Build model API client: list, deploy, metrics, training, GPU status | P0 | L | S-B.1 |
| U17B.2 | Build `useModels`, `useModelMetrics`, `useDeployVersion` hooks | P0 | M | U17B.1 |
| U17B.3 | Build `useTrainingRuns`, `useTriggerTraining` hooks (with 10s refetch for active runs) | P0 | M | U17B.1 |
| U17B.4 | Build `useGPUStatus` hook (with 30s refetch) | P0 | S | U17B.1 |

## U17.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U17C.1 | Create `/admin/models` page with model catalog | P0 | M | U17A.1 |
| U17C.2 | Create `/admin/models/[id]` page with metrics and training | P0 | M | U17A.3-5 |
| U17C.3 | Integrate GPU status as sub-page or tab | P0 | S | U17A.6 |

---

# 19. Module U18: Admin Dead Letter Queue

## U18.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U18A.1 | Build `DLQTable` — DataTable with job ID, failure reason, failed step, attempts, last attempt | P0 | M | S-A.7 |
| U18A.2 | Build `DLQInspectDrawer` — full job detail, pipeline state, error trace | P0 | M | S-A.1 |
| U18A.3 | Build `ResolveActions` — retry, skip step, escalate buttons | P0 | S | S-A.1, S-A.11 |

## U18.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U18B.1 | Build DLQ API client + `useDLQEntries`, `useResolveDLQ` hooks | P0 | M | S-B.1 |

## U18.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U18C.1 | Create `/admin/dlq` page | P0 | M | U18A.1-3 |

---

# 20. Module U19: Admin Analytics

## U19.A — Components & UI [UI]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U19A.1 | Build `AnalyticsDateRange` — 7d/30d/90d/custom selector | P0 | S | S-A.1 |
| U19A.2 | Build `UsageTrendChart` — line chart for jobs, audio hours, users over time | P0 | M | — |
| U19A.3 | Build `LatencyPercentileChart` — multi-line chart (P50/P90/P95/P99) per step | P0 | M | — |
| U19A.4 | Build `ProviderBreakdownChart` — stacked bar (local vs API by day) | P0 | M | — |
| U19A.5 | Build `AgentDecisionStats` — stat cards (decisions, avg confidence, escalation rate) | P1 | M | S-A.9 |
| U19A.6 | Build `LanguageDistribution` — donut chart | P1 | S | — |

## U19.B — State & Data [DATA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U19B.1 | Build analytics API client (reuse from U2B.1) + `useLatency`, `useAgentDecisions` hooks | P0 | M | S-B.1 |

## U19.C — Infrastructure [INFRA]

| Task ID | Sub-Task | Priority | Effort | Depends On |
|---------|----------|----------|--------|------------|
| U19C.1 | Create `/admin/analytics` page composing all chart components | P0 | M | U19A.1-4 |
| U19C.2 | E2E test: analytics page loads, date range changes update charts | P1 | M | U19C.1 |

---

# 21. Dependency Graph & Build Order

```
Phase 1: Foundation
  └── Shared Infrastructure (S-A, S-B, S-C)
       ├── Shadcn/ui setup, Tailwind config, API client
       ├── Layouts, sidebar, top bar, DataTable
       └── Middleware, routes, error boundaries, Docker

Phase 2: Auth (blocks everything else)
  └── U1 Auth (login, register, session, route guards)

Phase 3: Core Workflow (parallel)
  ├── U2 Dashboard
  ├── U3 Audio Upload
  └── U12 Notification Center (bell icon in top bar)

Phase 4: Job + Transcript Pipeline (sequential)
  ├── U5 Job Management (depends on upload workflow)
  ├── U6 Transcript Viewer (depends on completed jobs)
  ├── U7 Transcript Search
  └── U8 Export (depends on transcript viewer)

Phase 5: Additional Features (parallel)
  ├── U4 Real-Time STT (WebSocket, independent)
  ├── U9 TTS Playground (independent)
  ├── U10 Billing & Usage
  ├── U11 Webhook Management
  └── U13 Settings

Phase 6: Admin Dashboard (parallel, after shared infra)
  ├── U14 System Health
  ├── U15 Tenant Management
  ├── U16 Feature Flags
  ├── U17 Model Management
  ├── U18 Dead Letter Queue
  └── U19 Admin Analytics
```

---

# 22. Summary

| Category | Task Count | P0 | P1 | P2 |
|----------|------------|----|----|-----|
| Shared Infrastructure | 30 | 25 | 4 | 1 |
| Core User (U1-U9) | 107 | 85 | 18 | 4 |
| Platform Config (U10-U13) | 36 | 30 | 5 | 1 |
| Admin (U14-U19) | 42 | 37 | 4 | 1 |
| **Total** | **215** | **177** | **31** | **7** |

| Effort | Count |
|--------|-------|
| S (< 1 day) | 68 |
| M (1-3 days) | 114 |
| L (3-5 days) | 25 |
| XL (5-10 days) | 8 |

**Estimated total effort (P0 only): ~45-55 person-weeks**

---

**End of UI Phase 3.** Phase 4 covers the Shared Architecture with detailed code-level patterns.
