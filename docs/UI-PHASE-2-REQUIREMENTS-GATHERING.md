# UnifiedVoice — UI Phase 2: Requirements Gathering Document (RGD)

| Field | Value |
|-------|-------|
| **Status** | Draft — Awaiting Approval |
| **Date** | 2026-06-27 |
| **Version** | 1.0 |
| **Depends On** | `UI-PHASE-1-MODULAR-BLUEPRINT.md` |

---

## Table of Contents

1. [Global UI Constraints](#1-global-ui-constraints)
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
21. [Global Non-Functional Requirements](#21-global-non-functional-requirements)
22. [Cross-Cutting Accessibility Requirements](#22-cross-cutting-accessibility-requirements)

---

# 1. Global UI Constraints

| Constraint | Value |
|------------|-------|
| Browser Support | Chrome 90+, Firefox 90+, Safari 15+, Edge 90+ |
| Responsive Breakpoints | Mobile (< 768px), Tablet (768-1024px), Desktop (> 1024px), Wide (> 1440px) |
| Accessibility Standard | WCAG 2.1 Level AA |
| Primary Language | English (i18n-ready architecture for future localization) |
| Auth Mechanism | JWT (RS256) via httpOnly cookie + in-memory refresh token |
| API Communication | REST (JSON) over HTTPS + WebSocket (WSS) for streaming |
| Max File Upload | 5GB single file, 10GB batch total (50 files max) |
| Max Streaming Session | 4 hours continuous |

---

# 2. Module U1: Auth

## 2.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U1.1 | Display login form with email and password fields | P0 |
| FR-U1.2 | Display registration form with name, email, password, and organization name | P0 |
| FR-U1.3 | Show inline validation errors on form fields (email format, password strength) | P0 |
| FR-U1.4 | Redirect to dashboard on successful login | P0 |
| FR-U1.5 | Redirect to login page when accessing protected routes while unauthenticated | P0 |
| FR-U1.6 | Persist authentication state across page refreshes (httpOnly cookie) | P0 |
| FR-U1.7 | Auto-refresh access token before expiry (silent refresh) | P0 |
| FR-U1.8 | Display user menu in top bar with name, role, and logout option | P0 |
| FR-U1.9 | API key management: list, create (show key once), revoke with confirmation | P0 |
| FR-U1.10 | Organization member management: list members, invite by email, change role, remove | P1 |
| FR-U1.11 | Display role badge next to member names (Owner, Admin, Member, Viewer) | P1 |
| FR-U1.12 | Show login attempt throttling message after 5 failed attempts | P1 |

## 2.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U1.1 | Login form submission to dashboard render | < 1.5s |
| NFR-U1.2 | Silent token refresh without visible UI interruption | 0 flicker |
| NFR-U1.3 | Password field must not be autofilled by default (autocomplete="new-password") | Security |

## 2.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Login credentials | User form input |
| Out | `POST /v1/auth/login` | Auth service |
| In | JWT access token + refresh token | Auth service response |
| Out | `POST /v1/auth/register` | Auth service |
| Out | `POST /v1/auth/refresh` | Auth service (automatic) |
| Out | `POST/GET/DELETE /v1/api-keys/*` | Auth service |
| Out | `POST/GET/PUT /v1/organizations/*/members` | Auth service |

---

# 3. Module U2: Dashboard

## 3.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U2.1 | Display stat cards: total jobs (today/week/month), audio hours processed, average accuracy, active streams | P0 |
| FR-U2.2 | Display recent jobs table (last 10) with status, file name, duration, created timestamp | P0 |
| FR-U2.3 | Display usage summary chart (line chart: daily STT minutes over last 30 days) | P0 |
| FR-U2.4 | Show quota usage bars (STT minutes, storage, concurrent streams) | P0 |
| FR-U2.5 | Quick action buttons: Upload Audio, Start Streaming, Open TTS | P1 |
| FR-U2.6 | Display provider distribution donut chart (local vs API usage) | P1 |
| FR-U2.7 | Click on recent job row navigates to `/jobs/{id}` | P0 |

## 3.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U2.1 | Dashboard page fully interactive after load | < 2s |
| NFR-U2.2 | Stat cards show skeleton loaders during data fetch | Instant feedback |
| NFR-U2.3 | Charts render without layout shift | CLS < 0.05 |

## 3.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Overview analytics | `GET /v1/analytics/overview?period=30d` |
| In | Recent jobs | `GET /v1/jobs?page=1&page_size=10&sort_by=created_at&sort_order=desc` |
| In | Usage summary | `GET /v1/billing/usage?period=current` |

---

# 4. Module U3: Audio Upload

## 4.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U3.1 | Drag-and-drop zone for single file upload | P0 |
| FR-U3.2 | File picker dialog with format filter (WAV, MP3, FLAC, M4A, OGG, WebM, MP4, MKV, AVI) | P0 |
| FR-U3.3 | Client-side file validation: size (< 5GB), format, minimum duration | P0 |
| FR-U3.4 | Display upload progress bar with percentage, upload speed, and ETA | P0 |
| FR-U3.5 | Pipeline configuration form: language (dropdown + auto), provider (local/API/auto), diarization toggle, expected speakers (1-20), priority level | P0 |
| FR-U3.6 | Show accepted response with job ID, estimated wait time, and "View Job" link | P0 |
| FR-U3.7 | Batch upload mode: select up to 50 files, individual progress per file, total progress bar | P1 |
| FR-U3.8 | Cancel in-progress upload | P0 |
| FR-U3.9 | Persist upload queue across page navigation (state survives route change) | P1 |
| FR-U3.10 | Optional metadata fields: title, tags, folder, callback URL | P1 |
| FR-U3.11 | URL-based upload: paste a URL instead of uploading a file | P2 |

## 4.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U3.1 | Upload progress updates | Every 500ms |
| NFR-U3.2 | Client-side validation feedback | < 200ms after file selection |
| NFR-U3.3 | No upload interruption on route change | State preserved in Zustand |
| NFR-U3.4 | Large file upload (5GB) must not crash browser tab | Chunked/streamed upload |

## 4.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Audio/video files | User's local filesystem |
| Out | `POST /v1/audio/upload` (multipart) | Ingestion service |
| Out | `POST /v1/audio/upload-batch` (multipart) | Ingestion service |
| In | Job ID, status, estimated wait | Ingestion service response (202) |

---

# 5. Module U4: Real-Time STT

## 5.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U4.1 | Microphone selection dropdown (list available audio input devices) | P0 |
| FR-U4.2 | Start/stop recording buttons with visual recording indicator | P0 |
| FR-U4.3 | Session configuration panel: language, provider, vocabulary, sample rate, interim results toggle | P0 |
| FR-U4.4 | Display live partial (interim) transcript text in gray/italic as speech is recognized | P0 |
| FR-U4.5 | Display finalized transcript segments with speaker labels (if diarization enabled), timestamps, and confidence | P0 |
| FR-U4.6 | Auto-scroll transcript to latest segment with scroll-lock toggle | P0 |
| FR-U4.7 | Show connection status indicator (connected, connecting, reconnecting, disconnected) | P0 |
| FR-U4.8 | Display session statistics: duration, word count, segment count | P0 |
| FR-U4.9 | End session and show summary with option to save transcript | P0 |
| FR-U4.10 | Audio level meter (VU meter) showing input volume | P1 |
| FR-U4.11 | Reconnect automatically on WebSocket drop with backoff | P0 |

## 5.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U4.1 | Partial transcript display latency from WebSocket message receipt | < 50ms |
| NFR-U4.2 | Stable WebSocket over 4-hour session | Zero intentional drops |
| NFR-U4.3 | Auto-reconnect on connection loss | < 5s |
| NFR-U4.4 | Smooth auto-scroll animation | 60fps |
| NFR-U4.5 | Audio capture latency (mic → WebSocket frame) | < 200ms |

## 5.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Microphone audio | Web Audio API (MediaStream) |
| Out | PCM audio frames (binary) | `WSS /v1/stream/stt` |
| Out | `session_config` JSON | WebSocket control message |
| Out | `end_of_stream` JSON | WebSocket control message |
| In | `session_started`, `partial`, `final`, `session_end`, `error` | WebSocket server messages |

---

# 6. Module U5: Job Management

## 6.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U5.1 | Job list table with columns: file name, status, created, duration, provider, progress | P0 |
| FR-U5.2 | Filter by status (queued, processing, completed, failed, cancelled) | P0 |
| FR-U5.3 | Sort by created date, status, duration | P0 |
| FR-U5.4 | Pagination (20 per page) | P0 |
| FR-U5.5 | Job detail page with step-by-step pipeline viewer (visual pipeline diagram) | P0 |
| FR-U5.6 | Each pipeline step shows: name, status, provider, model, duration, progress bar | P0 |
| FR-U5.7 | Display agent decision block: provider selected, model, confidence, reasoning text | P1 |
| FR-U5.8 | Cancel queued/in-progress job with confirmation dialog | P0 |
| FR-U5.9 | Auto-refresh job status every 5 seconds when job is in progress | P0 |
| FR-U5.10 | Click "View Transcript" when job is completed navigates to `/transcripts/{id}` | P0 |
| FR-U5.11 | Show error message and failed step detail for failed jobs | P0 |

## 6.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U5.1 | Job list page load with 20 rows | < 1s |
| NFR-U5.2 | Auto-refresh poll interval | 5s (configurable) |
| NFR-U5.3 | Pipeline viewer animation (step transitions) | Smooth, no jank |

## 6.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Job list | `GET /v1/jobs?page=&status=&sort_by=&sort_order=` |
| In | Job detail with pipeline steps | `GET /v1/jobs/{id}` |
| Out | Cancel job | `DELETE /v1/jobs/{id}` |

---

# 7. Module U6: Transcript Viewer

## 7.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U6.1 | Display transcript as a list of segments with speaker label, timestamp range, and text | P0 |
| FR-U6.2 | Color-code segments by speaker (consistent colors per speaker) | P0 |
| FR-U6.3 | Show confidence indicator per segment (green/yellow/red dot) | P1 |
| FR-U6.4 | Inline edit: click segment text to enter edit mode, save creates a new version | P0 |
| FR-U6.5 | Version history drawer: list versions with timestamps, show diff between versions | P0 |
| FR-U6.6 | Display enrichments panel: summary (brief + detailed), entities, action items, topics, sentiment | P0 |
| FR-U6.7 | Speaker panel sidebar: list speakers with speaking time, rename speakers | P1 |
| FR-U6.8 | Audio-synced playback: highlight current segment as audio plays, click segment to seek | P1 |
| FR-U6.9 | Word-level timestamps: hover a word to see exact timing | P2 |
| FR-U6.10 | PII indicator: highlight detected PII entities with option to redact | P1 |
| FR-U6.11 | Folder and tag management for transcript organization | P1 |
| FR-U6.12 | Keyboard shortcuts: J/K (next/prev segment), E (edit), Space (play/pause) | P1 |

## 7.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U6.1 | Render 1000+ segment transcript without scroll jank | 60fps (virtualized) |
| NFR-U6.2 | Optimistic update on segment edit | < 100ms perceived |
| NFR-U6.3 | Audio-segment sync accuracy | < 100ms drift |
| NFR-U6.4 | Version diff computation | Client-side, < 500ms |

## 7.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Full transcript with segments, speakers, enrichments | `GET /v1/transcripts/{id}` |
| Out | Segment edits | `PATCH /v1/transcripts/{id}` |
| In | Updated transcript (new version) | PATCH response |

---

# 8. Module U7: Transcript Search

## 8.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U7.1 | Search bar with full-text search across all tenant transcripts | P0 |
| FR-U7.2 | Filter panel: date range, language, tags, folder, status | P0 |
| FR-U7.3 | Search results with highlighted matching text snippets | P0 |
| FR-U7.4 | Result list with columns: title, date, duration, language, match count | P0 |
| FR-U7.5 | Click result navigates to transcript viewer with search term highlighted | P0 |
| FR-U7.6 | Sort results by relevance, date, duration | P1 |
| FR-U7.7 | Save search queries for quick re-execution | P2 |

## 8.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U7.1 | Search results render time | < 2s |
| NFR-U7.2 | Debounced search input (avoid excessive API calls) | 300ms debounce |

## 8.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Transcript list (filtered) | `GET /v1/transcripts?search=&language=&tag=&sort_by=` |
| In | Full-text search results | `GET /v1/transcripts/search?q=&page=` |

---

# 9. Module U8: Export

## 9.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U8.1 | Export dialog with format selector: SRT, VTT, TXT, DOCX, PDF, JSON, CSV | P0 |
| FR-U8.2 | Options: include timestamps, include speaker labels, include confidence scores | P0 |
| FR-U8.3 | Preview of first few lines in selected format | P1 |
| FR-U8.4 | Download button triggers file download | P0 |
| FR-U8.5 | Batch export: select multiple transcripts and export as ZIP | P2 |

## 9.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U8.1 | Export file generation and download start | < 5s for standard transcript |
| NFR-U8.2 | No page navigation required (dialog/modal workflow) | In-context |

## 9.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| Out | Export request | `GET /v1/transcripts/{id}/export?format=&include_speakers=&include_timestamps=` |
| In | File download (binary) | Transcript service response |

---

# 10. Module U9: TTS Playground

## 10.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U9.1 | Text input area with character count and limit indicator | P0 |
| FR-U9.2 | Voice browser: list available voices with language, gender, preview button | P0 |
| FR-U9.3 | Voice preview: play a short sample for each voice | P0 |
| FR-U9.4 | Controls: speed slider (0.5x-2.0x), pitch slider (-1.0 to +1.0) | P0 |
| FR-U9.5 | SSML toggle: switch to SSML input mode with syntax highlighting | P1 |
| FR-U9.6 | Generate button: synthesize and play audio inline | P0 |
| FR-U9.7 | Download generated audio file (MP3/WAV) | P0 |
| FR-U9.8 | Show usage info: characters consumed, cost estimate | P1 |
| FR-U9.9 | History: list of recent TTS generations with replay | P2 |

## 10.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U9.1 | TTS generation latency (submit to audio playback start) | < 3s for short text |
| NFR-U9.2 | Audio playback without buffering | Seamless |
| NFR-U9.3 | Voice list load time | < 1s |

## 10.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Voice list | `GET /v1/tts/voices?language=&gender=` |
| Out | TTS request | `POST /v1/tts/synthesize` |
| In | Audio URL, duration, file size, characters consumed | TTS response |
| In | Audio file (binary) | Presigned MinIO URL |

---

# 11. Module U10: Billing & Usage

## 11.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U10.1 | Usage overview: STT minutes, streaming minutes, TTS characters, storage GB, API calls | P0 |
| FR-U10.2 | Quota bars for each resource showing used/limit with percentage | P0 |
| FR-U10.3 | Daily usage breakdown chart (bar chart, selectable date range) | P0 |
| FR-U10.4 | Cost breakdown table: per-resource cost, total for period | P0 |
| FR-U10.5 | Period selector: current month, previous month, custom date range | P0 |
| FR-U10.6 | Plan details card: plan name, limits, pricing per unit | P0 |
| FR-U10.7 | Warning banner when approaching quota limit (80%, 90%) | P1 |
| FR-U10.8 | Export usage report as CSV | P2 |

## 11.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U10.1 | Billing page load time | < 2s |
| NFR-U10.2 | Charts render without layout shift | CLS < 0.05 |

## 11.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Usage summary | `GET /v1/billing/usage?period=` |
| In | Daily breakdown | `GET /v1/billing/usage/daily?from=&to=` |
| In | Plan details | `GET /v1/billing/plan` |

---

# 12. Module U11: Webhook Management

## 12.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U11.1 | List registered webhooks with URL, events, status (enabled/disabled) | P0 |
| FR-U11.2 | Create webhook form: URL, event type checkboxes, signing secret | P0 |
| FR-U11.3 | Edit webhook: update URL, events, toggle enabled | P0 |
| FR-U11.4 | Delete webhook with confirmation | P0 |
| FR-U11.5 | Delivery log per webhook: list attempts with status code, timestamp, response time | P0 |
| FR-U11.6 | Expand delivery row to see full request/response payload | P1 |
| FR-U11.7 | Test webhook button: send a test event to verify endpoint | P1 |
| FR-U11.8 | Show retry schedule info (30s, 5m, 30m, 2h, 12h) for failed deliveries | P1 |

## 12.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U11.1 | Webhook list load | < 1s |
| NFR-U11.2 | Signing secret shown only on creation (masked afterward) | Security |

## 12.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| Out | CRUD | `POST/GET/PUT/DELETE /v1/webhooks/*` |
| In | Delivery list | `GET /v1/webhooks/{id}/deliveries` |

---

# 13. Module U12: Notification Center

## 13.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U12.1 | Bell icon in top bar with unread count badge | P0 |
| FR-U12.2 | Dropdown panel showing latest 10 notifications with title, message, timestamp | P0 |
| FR-U12.3 | Click notification to navigate to relevant page (e.g., job detail, billing) | P0 |
| FR-U12.4 | Mark individual notification as read | P0 |
| FR-U12.5 | "Mark all as read" button | P0 |
| FR-U12.6 | Full notification list page with pagination and type filter | P1 |
| FR-U12.7 | Notification types: job.completed, job.failed, quota.warning, agent.escalation | P0 |

## 13.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U12.1 | Notification count update frequency (polling) | Every 30s |
| NFR-U12.2 | Dropdown open/close animation | < 200ms |

## 13.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Notifications | `GET /v1/notifications?read=false&page_size=10` |
| Out | Mark read | `PUT /v1/notifications/{id}/read` |

---

# 14. Module U13: Settings

## 14.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U13.1 | STT config form: default provider, provider strategy (dropdown), fallback chain, language, diarization default | P0 |
| FR-U13.2 | Pipeline config form: toggle enrichment steps (summary, entities, action items, topics, sentiment, PII, translation) | P0 |
| FR-U13.3 | Vocabulary editor: create vocabulary with name and word list (word + boost factor), delete vocabulary | P0 |
| FR-U13.4 | Glossary editor: create translation glossary with source/target word pairs | P1 |
| FR-U13.5 | Save settings with confirmation toast | P0 |
| FR-U13.6 | Reset to defaults button with confirmation | P1 |
| FR-U13.7 | Translation target languages: multi-select for default translation targets | P1 |

## 14.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U13.1 | Settings page load time | < 1.5s |
| NFR-U13.2 | Form save feedback | Immediate toast |

## 14.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | STT config | `GET /v1/config/stt` |
| Out | Pipeline update | `PUT /v1/config/pipeline` |
| Out | Create vocabulary | `POST /v1/vocabularies` |

---

# 15. Module U14: Admin System Health

## 15.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U14.1 | Service status grid: 21 services with name, status (UP/DOWN/DEGRADED), last check time | P0 |
| FR-U14.2 | Color-coded status: green (UP), yellow (DEGRADED), red (DOWN) | P0 |
| FR-U14.3 | Infrastructure status panel: PostgreSQL, Redis, Kafka, MinIO, Elasticsearch with health indicators | P0 |
| FR-U14.4 | GPU utilization cards: per-GPU memory used/total, loaded model, temperature | P0 |
| FR-U14.5 | Auto-refresh health data every 30 seconds | P0 |
| FR-U14.6 | Expandable service cards showing detailed health metrics (latency, error rate) | P1 |
| FR-U14.7 | Overall system status summary banner (all healthy / N services degraded) | P0 |

## 15.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U14.1 | Health dashboard load time | < 2s |
| NFR-U14.2 | Auto-refresh interval | 30s |
| NFR-U14.3 | Status transition animation (UP ↔ DOWN) | Smooth, attention-drawing |

## 15.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | System health | `GET /v1/admin/system/health` |

---

# 16. Module U15: Admin Tenant Management

## 16.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U15.1 | Tenant list table: name, ID, plan, member count, usage, created date | P0 |
| FR-U15.2 | Search tenants by name or ID | P0 |
| FR-U15.3 | Tenant detail drawer/page: full usage breakdown, member list, feature overrides | P0 |
| FR-U15.4 | Toggle feature flags per tenant (overrides) | P1 |
| FR-U15.5 | View tenant's billing/usage data | P0 |
| FR-U15.6 | Suspend/unsuspend tenant action with confirmation | P2 |

## 16.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U15.1 | Tenant list load time | < 2s |
| NFR-U15.2 | Search response time | < 500ms |

## 16.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Tenant list | `GET /v1/admin/tenants?search=&page=` |

---

# 17. Module U16: Admin Feature Flags

## 17.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U16.1 | Feature flag table: name, description, global status (on/off), override count | P0 |
| FR-U16.2 | Toggle global flag with confirmation | P0 |
| FR-U16.3 | Per-tenant override management: add/remove overrides via dialog | P0 |
| FR-U16.4 | Show which tenants have overrides for each flag | P1 |
| FR-U16.5 | Audit log of flag changes | P2 |

## 17.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U16.1 | Flag toggle feedback | < 500ms with optimistic update |

## 17.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Feature flags | `GET /v1/admin/feature-flags` |
| Out | Toggle flag | `PUT /v1/admin/feature-flags/{id}` |

---

# 18. Module U17: Admin Model Management

## 18.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U17.1 | Model catalog: list models with type (STT/TTS/LLM/diarization/translation), current version, status | P0 |
| FR-U17.2 | Deploy new version dialog: version tag, strategy (canary/blue-green), canary percentage | P0 |
| FR-U17.3 | Model metrics page: accuracy, latency (P50/P90/P99), throughput, error rate over time | P0 |
| FR-U17.4 | Training run management: trigger new run, list runs with status/progress, view run detail with live metrics | P0 |
| FR-U17.5 | GPU status page: node list with GPU allocation, memory utilization, loaded models | P0 |
| FR-U17.6 | Canary rollout progress indicator (10% → 25% → 50% → 100%) with promote/rollback buttons | P1 |
| FR-U17.7 | Version comparison table: side-by-side metrics for current vs new version | P1 |

## 18.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U17.1 | Model page load | < 2s |
| NFR-U17.2 | Training run metrics refresh | Every 10s during active run |

## 18.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Model list | `GET /v1/admin/models` |
| Out | Deploy version | `POST /v1/admin/models/{id}/versions` |
| In | Model metrics | `GET /v1/admin/models/{id}/metrics` |
| Out | Trigger training | `POST /v1/admin/training/runs` |
| In | Training runs | `GET /v1/admin/training/runs` |
| In | GPU status | `GET /v1/admin/gpu/status` |

---

# 19. Module U18: Admin Dead Letter Queue

## 19.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U18.1 | DLQ table: job ID, original failure reason, failed step, failure count, last attempt | P0 |
| FR-U18.2 | Inspect drawer: full job detail, pipeline state at failure, error stack trace | P0 |
| FR-U18.3 | Resolve actions: retry (with optional parameter overrides), skip step, escalate | P0 |
| FR-U18.4 | Batch resolve: select multiple DLQ entries and apply same action | P1 |
| FR-U18.5 | Filter by failure reason, step, date range | P1 |

## 19.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U18.1 | DLQ list load | < 2s |
| NFR-U18.2 | Resolve action feedback | Immediate toast + row removal |

## 19.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | DLQ entries | `GET /v1/admin/dead-letter-queue` |
| Out | Resolve entry | `POST /v1/admin/dead-letter-queue/{id}/resolve` |

---

# 20. Module U19: Admin Analytics

## 20.1 Functional Requirements

| FR-ID | Requirement | Priority |
|-------|-------------|----------|
| FR-U19.1 | Date range selector: 7d, 30d, 90d, custom | P0 |
| FR-U19.2 | Usage trends: line chart of jobs, audio hours, active users over time | P0 |
| FR-U19.3 | Latency percentile chart: P50, P90, P95, P99 per pipeline step | P0 |
| FR-U19.4 | Provider breakdown: bar chart comparing local vs API usage and costs | P0 |
| FR-U19.5 | Agent decision stats: decision count by agent type, average confidence, escalation rate | P1 |
| FR-U19.6 | Language distribution: donut chart of transcription by language | P1 |
| FR-U19.7 | Export analytics as CSV or PDF | P2 |

## 20.2 Non-Functional Requirements

| NFR-ID | Requirement | Target |
|--------|-------------|--------|
| NFR-U19.1 | Analytics page load with charts | < 3s |
| NFR-U19.2 | Chart interaction (hover, zoom) | 60fps |
| NFR-U19.3 | Date range change → chart re-render | < 1.5s |

## 20.3 Data I/O

| Direction | Data | Source / Destination |
|-----------|------|----------------------|
| In | Overview | `GET /v1/analytics/overview?period=&from=&to=` |
| In | Latency | `GET /v1/analytics/latency?period=&step=` |
| In | Agent decisions | `GET /v1/analytics/agent-decisions?period=` |

---

# 21. Global Non-Functional Requirements

## 21.1 Performance Budgets

| Metric | Target | Measurement |
|--------|--------|-------------|
| Largest Contentful Paint (LCP) | < 2.5s | Lighthouse on 4G throttle |
| First Input Delay (FID) | < 100ms | Core Web Vitals |
| Cumulative Layout Shift (CLS) | < 0.1 | Core Web Vitals |
| Time to Interactive (TTI) | < 3.5s | Lighthouse on 4G throttle |
| Initial JS bundle | < 200KB gzipped | Next.js bundle analyzer |
| Per-route chunk | < 50KB gzipped | Code splitting |
| API response render | < 500ms after response | React Query → DOM |

## 21.2 Responsive Design

| Breakpoint | Width | Layout Behavior |
|------------|-------|-----------------|
| Mobile | < 768px | Sidebar hidden (hamburger menu), single-column layout, stacked cards |
| Tablet | 768-1024px | Sidebar collapsed (icons only), two-column where appropriate |
| Desktop | 1024-1440px | Full sidebar, standard layout |
| Wide | > 1440px | Full sidebar, wider content area, side-by-side panels |

## 21.3 Browser Support

| Browser | Minimum Version | Notes |
|---------|----------------|-------|
| Chrome | 90+ | Primary target |
| Firefox | 90+ | Full support |
| Safari | 15+ | WebSocket, Web Audio API support required |
| Edge | 90+ | Chromium-based |

## 21.4 Offline Behavior

| Scenario | Behavior |
|----------|----------|
| Network loss during page view | Show cached data (stale-while-revalidate), disable mutations, show offline banner |
| Network loss during upload | Pause upload, resume on reconnection |
| Network loss during streaming STT | WebSocket auto-reconnect with backoff |

## 21.5 i18n Readiness

| Requirement | Approach |
|-------------|----------|
| String externalization | All user-facing strings in JSON locale files |
| Date/number formatting | `Intl` API with locale parameter |
| RTL support | Tailwind `rtl:` variants, logical properties (`ms-`, `me-`, `ps-`, `pe-`) |
| Currency | Formatted via `Intl.NumberFormat` with tenant's currency |

---

# 22. Cross-Cutting Accessibility Requirements

## 22.1 WCAG 2.1 AA Compliance

| Requirement | Standard | Notes |
|-------------|----------|-------|
| Color contrast (normal text) | 4.5:1 minimum | Verified via Tailwind semantic colors |
| Color contrast (large text) | 3:1 minimum | Headers, buttons |
| Keyboard navigation | All interactive elements focusable | Tab order follows visual order |
| Focus indicators | Visible focus ring on all interactive elements | Shadcn default focus styles |
| Screen reader | ARIA labels on all custom components | Audio player, dropzone, pipeline viewer, charts |
| Form errors | Programmatically associated with inputs | `aria-describedby` on error messages |
| Announcements | Live regions for async events | Job completion, upload progress, notifications |
| Reduced motion | Respect `prefers-reduced-motion` | Disable transitions/animations |
| Images/icons | Alt text or `aria-hidden` for decorative | Status icons, chart labels |

## 22.2 Per-Module Accessibility Notes

| Module | Key Accessibility Concern |
|--------|--------------------------|
| U3 Upload | Dropzone must be keyboard-activatable; screen reader must announce file selection and upload progress |
| U4 Streaming | Audio level meter must have text alternative; transcript updates announced via `aria-live="polite"` |
| U6 Transcript | Virtualized list must maintain focus management; inline edit must trap focus correctly |
| U9 TTS | Audio player must have keyboard controls; voice preview must be pausable |
| U14 Health | Status grid must convey status via text, not color alone (UP/DOWN labels) |
| U17 Models | Charts must have tabular data alternative |

---

**End of UI Phase 2.** Phase 3 covers Task Decomposition for building each module.
