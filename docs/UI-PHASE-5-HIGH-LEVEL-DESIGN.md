# UnifiedVoice — UI Phase 5: High-Level Design (HLD)

| Field | Value |
|-------|-------|
| **Status** | Draft — Awaiting Approval |
| **Date** | 2026-06-27 |
| **Version** | 1.0 |
| **Depends On** | `UI-PHASE-4-SHARED-ARCHITECTURE.md` |

---

## Table of Contents

1. [Application Shell Architecture](#1-application-shell-architecture)
2. [End-to-End User Flows](#2-end-to-end-user-flows)
3. [Page Wireframes](#3-page-wireframes)
4. [Component Hierarchy Diagrams](#4-component-hierarchy-diagrams)
5. [Data Flow Architecture](#5-data-flow-architecture)
6. [WebSocket Data Flow](#6-websocket-data-flow)
7. [Responsive Layout Strategy](#7-responsive-layout-strategy)
8. [Navigation & Information Architecture](#8-navigation--information-architecture)

---

# 1. Application Shell Architecture

## 1.1 Portal Layout (Authenticated Users)

```
┌──────────────────────────────────────────────────────────────────┐
│  ┌─────────┐  UnifiedVoice        [🔍 Search]  [🔔 3]  [KJ ▼] │
│  │  Logo   │                                                     │
├──┴─────────┴─┬───────────────────────────────────────────────────┤
│              │                                                   │
│  Dashboard   │   ┌─── Breadcrumbs: Dashboard ──────────────┐    │
│  Upload      │   │                                          │    │
│  Live Stream │   │  Page Header         [Action Button(s)]  │    │
│  Jobs        │   │                                          │    │
│  Transcripts │   ├──────────────────────────────────────────┤    │
│  TTS         │   │                                          │    │
│  Billing     │   │                                          │    │
│  Settings    │   │           Page Content Area              │    │
│              │   │                                          │    │
│  ─ Admin ──  │   │                                          │    │
│  Health      │   │                                          │    │
│  Tenants     │   │                                          │    │
│  Flags       │   │                                          │    │
│  Models      │   │                                          │    │
│  DLQ         │   │                                          │    │
│  Analytics   │   │                                          │    │
│              │   └──────────────────────────────────────────┘    │
│  [◀ Collapse]│                                                   │
└──────────────┴───────────────────────────────────────────────────┘
```

## 1.2 Auth Layout (Unauthenticated)

```
┌──────────────────────────────────────────────────────────────────┐
│                                                                  │
│                                                                  │
│                                                                  │
│                    ┌────────────────────┐                        │
│                    │   UnifiedVoice     │                        │
│                    │                    │                        │
│                    │  Email:  [______]  │                        │
│                    │  Pass:   [______]  │                        │
│                    │                    │                        │
│                    │     [ Log In ]     │                        │
│                    │                    │                        │
│                    │  Don't have an     │                        │
│                    │  account? Register │                        │
│                    └────────────────────┘                        │
│                                                                  │
│                                                                  │
└──────────────────────────────────────────────────────────────────┘
```

---

# 2. End-to-End User Flows

## 2.1 Batch Upload & Transcription Flow

```
  User                  Upload Page           API Client          Backend
   │                        │                     │                  │
   │── Drag file(s) ──────►│                     │                  │
   │                        │── Validate locally  │                  │
   │                        │   (size, format)    │                  │
   │                        │                     │                  │
   │── Configure pipeline ─►│                     │                  │
   │   (lang, provider,    │                     │                  │
   │    diarization)       │                     │                  │
   │                        │                     │                  │
   │── Click "Upload" ────►│                     │                  │
   │                        │── XHR POST ────────►│                  │
   │                        │   /v1/audio/upload  │──────────────────►
   │                        │                     │                  │
   │◄── Progress bar ──────│◄── onProgress ──────│                  │
   │    (45%, 2.3 MB/s)    │                     │                  │
   │                        │                     │                  │
   │                        │◄── 202 Accepted ───│◄─────────────────│
   │                        │   {job_id, est_wait}│                  │
   │                        │                     │                  │
   │◄── "Job Created" ─────│                     │                  │
   │    [View Job] link    │                     │                  │
   │                        │                     │                  │
   │── Click "View Job" ──►│  Navigate to        │                  │
   │                        │  /jobs/{job_id}     │                  │
   │                        │                     │                  │
   │                   Job Detail Page            │                  │
   │                        │── GET /v1/jobs/{id} ►│──────────────────►
   │                        │◄── Pipeline steps ──│◄─────────────────│
   │                        │                     │                  │
   │◄── Pipeline viewer ───│                     │                  │
   │    [ingestion ✓]      │                     │                  │
   │    [preprocessing ◉]  │  Poll every 5s      │                  │
   │    [stt_inference ○]  │────────────────────►│                  │
   │    [llm_enrichment ○] │                     │                  │
   │                        │                     │                  │
   │    ... minutes later   │                     │                  │
   │                        │◄── status:completed │◄─────────────────│
   │◄── All steps ✓ ───────│                     │                  │
   │    [View Transcript]  │                     │                  │
   │                        │                     │                  │
   │── Click Transcript ──►│  Navigate to        │                  │
   │                        │  /transcripts/{id}  │                  │
```

## 2.2 Real-Time Streaming STT Flow

```
  User              Stream Page          WebSocketManager     AudioCapture     Backend
   │                    │                      │                   │              │
   │── Select mic ─────►│                      │                   │              │
   │── Configure ──────►│                      │                   │              │
   │   (lang, provider) │                      │                   │              │
   │                    │                      │                   │              │
   │── Click "Start" ──►│                      │                   │              │
   │                    │── connect() ────────►│                   │              │
   │                    │                      │── WSS connect ───►│──────────────►
   │                    │                      │◄── connected ─────│◄─────────────│
   │                    │                      │                   │              │
   │                    │── sendConfig() ─────►│── session_config ─►              │
   │                    │                      │◄── session_started│◄─────────────│
   │                    │                      │                   │              │
   │                    │── start() ──────────►│──────────────────►│              │
   │                    │                      │                   │── getUserMedia
   │                    │                      │                   │   MediaStream
   │                    │                      │                   │              │
   │  [Speaking...]     │                      │◄── PCM frames ───│              │
   │                    │                      │── binary frame ──►│──────────────►
   │                    │                      │                   │              │
   │                    │◄── partial ──────────│◄──────────────────│◄─────────────│
   │◄── "Hello how" ───│   (gray, italic)     │                   │              │
   │                    │                      │                   │              │
   │                    │◄── final ────────────│◄──────────────────│◄─────────────│
   │◄── "Hello, how    │   (black, with       │                   │              │
   │     are you?" ────│    timestamp + conf)  │                   │              │
   │                    │                      │                   │              │
   │── Click "Stop" ──►│                      │                   │              │
   │                    │── endStream() ──────►│── end_of_stream ─►│──────────────►
   │                    │── stop() ───────────►│──────────────────►│ stop capture │
   │                    │                      │◄── session_end ───│◄─────────────│
   │                    │                      │                   │              │
   │◄── Session Summary─│                      │                   │              │
   │    Duration: 45s   │                      │                   │              │
   │    Words: 312      │                      │                   │              │
   │    [Save Transcript]                      │                   │              │
```

## 2.3 Transcript Edit Flow

```
  User               Transcript Page       React Query          Backend
   │                      │                    │                    │
   │── Click segment ────►│                    │                    │
   │   text to edit       │                    │                    │
   │                      │── Show inline      │                    │
   │                      │   text editor      │                    │
   │                      │                    │                    │
   │── Edit text ────────►│                    │                    │
   │── Press Enter ──────►│                    │                    │
   │                      │── Optimistic ─────►│                    │
   │                      │   update (instant) │                    │
   │◄── UI updates ──────│                    │                    │
   │    immediately       │── PATCH ──────────►│── /transcripts/{id}►
   │                      │                    │                    │
   │                      │                    │◄── 200 OK ─────────│
   │                      │                    │   (new version)    │
   │◄── Toast: "Saved" ──│◄── Confirm ────────│                    │
   │                      │                    │                    │
   │    ON ERROR:         │                    │                    │
   │                      │◄── Rollback ───────│                    │
   │◄── Toast: "Failed" ─│   (revert text)    │                    │
```

## 2.4 Admin System Health Dashboard Flow

```
  Admin               Health Page           React Query          Backend
   │                      │                    │                    │
   │── Navigate to ──────►│                    │                    │
   │   /admin/health      │                    │                    │
   │                      │── useSystemHealth()►│                    │
   │                      │                    │── GET /admin/      │
   │                      │                    │   system/health ──►│
   │                      │                    │                    │
   │                      │◄── Skeleton ───────│                    │
   │                      │   (loading)        │                    │
   │                      │                    │◄── Health data ────│
   │                      │◄── Render ─────────│                    │
   │                      │                    │                    │
   │◄── Service Grid ────│                    │                    │
   │    [Auth ●UP]        │                    │                    │
   │    [Ingest ●UP]      │                    │                    │
   │    [STT ●UP]         │                    │                    │
   │    [Stream ●DOWN]    │                    │                    │
   │    ...               │                    │                    │
   │                      │                    │                    │
   │◄── Infra Panel ─────│                    │                    │
   │    PG: ████░ 82%     │                    │                    │
   │    Redis: ██░░ 45%   │                    │                    │
   │    Kafka: ███░ 71%   │                    │                    │
   │                      │                    │                    │
   │◄── GPU Cards ───────│                    │                    │
   │    GPU-0: Whisper    │                    │                    │
   │    ████████░░ 78%    │  Refetch every 30s │                    │
   │    GPU-1: LLM        │────────────────────►                    │
   │    ██████████ 95%    │                    │                    │
```

## 2.5 TTS Playground Flow

```
  User                TTS Page             React Query          Backend
   │                      │                    │                    │
   │── Load page ────────►│                    │                    │
   │                      │── useVoices() ────►│── GET /v1/tts/     │
   │                      │                    │   voices ──────────►
   │                      │                    │◄── Voice list ─────│
   │                      │                    │                    │
   │◄── Voice browser ───│                    │                    │
   │    [en-US-female-1]  │                    │                    │
   │    [en-US-male-1]    │                    │                    │
   │                      │                    │                    │
   │── Type text ────────►│                    │                    │
   │   "Hello world"      │                    │                    │
   │                      │                    │                    │
   │── Select voice ─────►│                    │                    │
   │── Set speed 1.2x ──►│                    │                    │
   │                      │                    │                    │
   │── Click Generate ──►│                    │                    │
   │                      │── useSynthesize() ►│── POST /v1/tts/    │
   │                      │                    │   synthesize ─────►│
   │                      │◄── Loading... ────│                    │
   │                      │                    │◄── {audio_url,     │
   │                      │                    │     duration} ─────│
   │                      │                    │                    │
   │◄── Audio Player ────│                    │                    │
   │    ▶ 0:00 / 0:04    │                    │                    │
   │    [Download MP3]    │                    │                    │
```

---

# 3. Page Wireframes

## 3.1 Dashboard Page

```
┌──────────────────────────────────────────────────────────────┐
│  Dashboard                                                   │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │ 142      │  │ 45.2 hrs │  │ 94.3%    │  │ 3        │   │
│  │ Jobs     │  │ Audio    │  │ Accuracy │  │ Active   │   │
│  │ Today    │  │ Processed│  │          │  │ Streams  │   │
│  │ ▲ 12%   │  │ ▲ 8%    │  │ ▼ 0.2%  │  │ ─ 0%    │   │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘   │
│                                                              │
│  ┌─────────────────────────────────┐  ┌──────────────────┐  │
│  │  Usage Trend (30 days)          │  │  Quota Usage     │  │
│  │                                 │  │                  │  │
│  │    ╱╲    ╱╲                     │  │  STT Minutes     │  │
│  │   ╱  ╲  ╱  ╲   ╱╲              │  │  ████████░░ 74%  │  │
│  │  ╱    ╲╱    ╲ ╱  ╲             │  │                  │  │
│  │ ╱            ╲    ╲            │  │  Storage         │  │
│  │╱                   ╲           │  │  █████░░░░░ 45%  │  │
│  │                                 │  │                  │  │
│  │  Jun 1        Jun 15   Jun 27  │  │  Streams         │  │
│  └─────────────────────────────────┘  │  ███░░░░░░░ 30%  │  │
│                                       └──────────────────┘  │
│  Recent Jobs                              [View All Jobs →] │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ File Name          Status      Duration   Created    │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ meeting-q2.wav     ● Completed  1h 23m    2 min ago  │   │
│  │ interview-05.mp3   ◉ Processing 45m       5 min ago  │   │
│  │ podcast-ep12.flac  ○ Queued     2h 10m    8 min ago  │   │
│  │ call-recording.wav ● Completed  12m       15 min ago │   │
│  │ lecture-bio.mp4    ● Completed  52m       1 hr ago   │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
```

## 3.2 Upload Page

```
┌──────────────────────────────────────────────────────────────┐
│  Upload Audio                                                │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                      │   │
│  │         ╭──────────────────────────╮                 │   │
│  │         │    📁 Drop files here    │                 │   │
│  │         │    or click to browse    │                 │   │
│  │         │                          │                 │   │
│  │         │  WAV, MP3, FLAC, M4A,   │                 │   │
│  │         │  MP4, WebM — Max 5GB    │                 │   │
│  │         ╰──────────────────────────╯                 │   │
│  │                                                      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  Pipeline Configuration                                      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Language:   [Auto-detect     ▼]                      │   │
│  │ Provider:   [Auto (Smart)    ▼]                      │   │
│  │ Diarization: [✓] Enable   Speakers: [2     ▼]       │   │
│  │ Priority:   ○ Low  ● Normal  ○ High  ○ Critical     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  Selected Files                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ meeting.wav    245 MB    ████████████░░░░ 78%   [✕]  │   │
│  │ interview.mp3   52 MB    ● Pending                [✕]  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│                                    [ Upload All Files ]      │
└──────────────────────────────────────────────────────────────┘
```

## 3.3 Live Streaming STT Page

```
┌──────────────────────────────────────────────────────────────┐
│  Live Transcription                                          │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────────┐   │
│  │ Mic: [Built-in ▼]  │ Lang: [English ▼] │ Provider: [Local ▼] │
│  └──────────────┘  └──────────────┘  └─────────────────┘   │
│                                                              │
│  ┌────────────────────────────────────────┐  ┌───────────┐  │
│  │                                        │  │ Status    │  │
│  │  [🔴 REC]  [ ⏸ Pause ]  [ ⏹ Stop ]   │  │ ● Connected│ │
│  │                                        │  │           │  │
│  │  ▁▂▃▅▇▅▃▂▁▂▃▅▇▅▃  Audio Level        │  │ 02:34:15  │  │
│  │                                        │  │ 312 words │  │
│  └────────────────────────────────────────┘  │ 15 segs   │  │
│                                              └───────────┘  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Transcript                                 [🔒 Lock] │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ [0:00] Speaker 1:                                    │   │
│  │   Good morning everyone. Let's start with the        │   │
│  │   quarterly review.                                   │   │
│  │                                                      │   │
│  │ [0:12] Speaker 2:                                    │   │
│  │   Thanks. I'll begin with the revenue numbers        │   │
│  │   from last quarter.                                  │   │
│  │                                                      │   │
│  │ [0:25] Speaker 1:                                    │   │
│  │   That sounds great. Can you also cover the          │   │
│  │   customer acquisition metrics?                       │   │
│  │                                                      │   │
│  │ ░░ the new campaign we launched last week...  ░░     │   │
│  │   (partial — live)                                    │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
```

## 3.4 Job Detail / Pipeline Viewer

```
┌──────────────────────────────────────────────────────────────┐
│  Job: meeting-q2.wav                      [Cancel] [Retry]  │
│  Status: ◉ Processing — Step 4 of 7        Progress: 65%   │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  Pipeline                                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                      │   │
│  │  ✓ Ingestion    ✓ Preprocessing   ✓ Lang Detect     │   │
│  │  ── 2s ──────── ── 15s ────────── ── 3s ─────────   │   │
│  │                                                      │   │
│  │  ◉ STT Inference   ○ Diarization   ○ LLM Enrichment │   │
│  │  ── 45s (62%) ───── ── pending ──── ── pending ────  │   │
│  │                                                      │   │
│  │  ○ Notification                                      │   │
│  │  ── pending ─────                                    │   │
│  │                                                      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  Current Step: STT Inference                                 │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Provider:  Whisper (local)                           │   │
│  │ Model:     faster-whisper-large-v3                   │   │
│  │ Progress:  ████████████░░░░░░░░ 62%                  │   │
│  │ Duration:  45s (estimated: 72s remaining)            │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  Agent Decision                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Agent: Routing Agent                                 │   │
│  │ Provider: local_whisper  │  Confidence: ████░ 87%    │   │
│  │ Reasoning: "GPU-0 available (42% mem). Queue depth   │   │
│  │ is 2. Local inference estimated at 72s. API cost     │   │
│  │ would be $0.45. Choosing local for cost savings."    │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
```

## 3.5 Transcript Viewer / Editor

```
┌──────────────────────────────────────────────────────────────┐
│  Transcript: Q2 Meeting       [Export ▼] [Versions] [Share] │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌────────────────────────────────┐  ┌───────────────────┐  │
│  │ [🔍 Search within transcript] │  │ Enrichments       │  │
│  │ Filter: [All Speakers     ▼]  │  │ ┌─ Summary ─────┐ │  │
│  └────────────────────────────────┘  │ │ This meeting   │ │  │
│                                      │ │ covered Q2     │ │  │
│  ┌────────────────────────────────┐  │ │ revenue...     │ │  │
│  │                                │  │ └────────────────┘ │  │
│  │ ▶ ▁▂▃▅▇▅▃▂▁▂▃▅  0:45 / 1:23  │  │                   │  │
│  │ Speed: [1x ▼]                  │  │ ┌─ Entities ────┐ │  │
│  └────────────────────────────────┘  │ │ • John Smith   │ │  │
│                                      │ │   (PERSON)     │ │  │
│  ┌────────────────────────────────┐  │ │ • Acme Corp    │ │  │
│  │                                │  │ │   (ORG)        │ │  │
│  │ 🔵 Speaker 1 [0:00-0:11]      │  │ └────────────────┘ │  │
│  │ Good morning everyone. Let's  │  │                   │  │
│  │ start with the quarterly      │  │ ┌─ Action Items ─┐ │  │
│  │ review. ● 0.95                │  │ │ □ Follow up on │ │  │
│  │                                │  │ │   Q3 targets   │ │  │
│  │ 🟢 Speaker 2 [0:12-0:24]      │  │ │   @John       │ │  │
│  │ Thanks. I'll begin with the   │  │ │ □ Share deck   │ │  │
│  │ revenue numbers from last     │  │ │   @Sarah      │ │  │
│  │ quarter.  ● 0.92              │  │ └────────────────┘ │  │
│  │                                │  │                   │  │
│  │ 🔵 Speaker 1 [0:25-0:38]      │  │ ┌─ Topics ──────┐ │  │
│  │ That sounds great. Can you    │  │ │ Revenue, Q3,   │ │  │
│  │ also cover the customer       │  │ │ Acquisition,   │ │  │
│  │ acquisition metrics? ● 0.89   │  │ │ Campaign       │ │  │
│  │                    [✏️ Edit]   │  │ └────────────────┘ │  │
│  │                                │  │                   │  │
│  │ ... (virtualized — 150 more)  │  │ Sentiment: 😊 78% │  │
│  └────────────────────────────────┘  └───────────────────┘  │
└──────────────────────────────────────────────────────────────┘
```

## 3.6 TTS Playground

```
┌──────────────────────────────────────────────────────────────┐
│  Text to Speech                                              │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌───────────────────────────────┐  ┌────────────────────┐  │
│  │ Text Input           [SSML]  │  │ Voice Selection    │  │
│  │ ┌───────────────────────────┐│  │                    │  │
│  │ │                           ││  │ Language: [en-US ▼]│  │
│  │ │ Hello, welcome to the    ││  │ Gender:   [Any   ▼]│  │
│  │ │ UnifiedVoice platform.   ││  │                    │  │
│  │ │ This is a demonstration  ││  │ ┌────────────────┐ │  │
│  │ │ of our text-to-speech    ││  │ │ ● en-US-F-1   │ │  │
│  │ │ capabilities.            ││  │ │   Clara [▶]   │ │  │
│  │ │                           ││  │ │ ○ en-US-F-2   │ │  │
│  │ │                           ││  │ │   Emma [▶]   │ │  │
│  │ └───────────────────────────┘│  │ │ ○ en-US-M-1   │ │  │
│  │                    128 / 5000│  │ │   James [▶]  │ │  │
│  └───────────────────────────────┘  │ └────────────────┘ │  │
│                                     └────────────────────┘  │
│  Controls                                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Speed:  0.5x ──────●────────── 2.0x     [1.0x]     │   │
│  │ Pitch:  -1.0 ────────●──────── +1.0     [0.0]      │   │
│  │ Format: ○ MP3  ● WAV                                │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│                              [ Generate Speech ]             │
│                                                              │
│  Result                                                      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ▶  ▁▂▃▅▇▅▃▂▁▂▃▅▇▅▃▂  0:00 / 0:04                 │   │
│  │                                                      │   │
│  │  Duration: 4.2s │ Size: 67KB │ 128 chars consumed    │   │
│  │                                         [Download]    │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
```

## 3.7 Billing & Usage

```
┌──────────────────────────────────────────────────────────────┐
│  Billing & Usage              Period: [June 2026        ▼]  │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │ 1,842    │  │ 420 min  │  │ 285K     │  │ $64.19   │   │
│  │ STT Min  │  │ Streaming│  │ TTS Chars│  │ Total    │   │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘   │
│                                                              │
│  Quotas                                                      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ STT Minutes    ████████████████░░░░  1,842 / 5,000  │   │
│  │ Storage        █████████░░░░░░░░░░░  45.2 / 100 GB  │   │
│  │ Streams        ███░░░░░░░░░░░░░░░░░  3 / 10         │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  Daily Breakdown                                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  200│     █                                          │   │
│  │     │  █  █        █                                 │   │
│  │  100│  █  █  █  █  █  █     █                        │   │
│  │     │  █  █  █  █  █  █  █  █                        │   │
│  │    0│──────────────────────────                       │   │
│  │     Jun 1    Jun 8    Jun 15   Jun 22   Jun 27       │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  Cost Breakdown                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Resource         Usage         Unit Cost    Total    │   │
│  │ STT (Local)      1,500 min     $0.008       $12.00  │   │
│  │ STT (API)        342.5 min     $0.10        $34.25  │   │
│  │ Streaming        420 min       $0.02        $8.40   │   │
│  │ TTS              285K chars    $0.015/K     $4.28   │   │
│  │ Storage          45.2 GB       $0.05        $2.26   │   │
│  │ Translation      150K chars    $0.02/K      $3.00   │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │                                     Total: $64.19   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  Plan: Professional           [View Plan Details]            │
└──────────────────────────────────────────────────────────────┘
```

## 3.8 Admin System Health

```
┌──────────────────────────────────────────────────────────────┐
│  System Health                    All Systems Operational ●  │
│  Last updated: 12 seconds ago           [Auto-refresh: 30s] │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  Services (21)                                               │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐   │
│  │●UP     │ │●UP     │ │●UP     │ │●UP     │ │●DOWN   │   │
│  │Ingest  │ │Pre-proc│ │STT     │ │Stream  │ │Diariz  │   │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘   │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐   │
│  │●UP     │ │●UP     │ │●UP     │ │●UP     │ │●UP     │   │
│  │TTS     │ │LangDet │ │Translat│ │Transcr │ │Storage │   │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘   │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐   │
│  │●UP     │ │●UP     │ │●UP     │ │●UP     │ │●UP     │   │
│  │VocabCfg│ │Orchestr│ │Gateway │ │Auth    │ │Billing │   │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘   │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐   │
│  │●UP     │ │●UP     │ │●UP     │ │●UP     │ │●UP     │   │
│  │Notific │ │Analyti │ │Admin   │ │Agent   │ │LLM-PP  │   │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘   │
│  ┌────────┐                                                 │
│  │●UP     │                                                 │
│  │Kubeflow│                                                 │
│  └────────┘                                                 │
│                                                              │
│  Infrastructure                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ PostgreSQL   ●UP   Connections: 45/200   Lag: 0.2s  │   │
│  │ Redis        ●UP   Memory: 2.1/8 GB     Keys: 45K  │   │
│  │ Kafka        ●UP   Brokers: 3/3         Lag: 120   │   │
│  │ MinIO        ●UP   Buckets: 6           Used: 45GB │   │
│  │ Elasticsearch●UP   Indices: 8           Docs: 1.2M │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  GPU Utilization                                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ GPU-0 (A100 40GB)  │ Model: faster-whisper-large-v3 │   │
│  │ Memory: ████████░░  32/40 GB (78%)  │ Temp: 62°C   │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ GPU-1 (A100 40GB)  │ Model: custom-llm-7b           │   │
│  │ Memory: ██████████  38/40 GB (95%)  │ Temp: 71°C   │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
```

## 3.9 Admin Model Management

```
┌──────────────────────────────────────────────────────────────┐
│  Model Management                       [Trigger Training]   │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ 🎤 STT       │  │ 🔊 TTS       │  │ 🧠 LLM       │      │
│  │ whisper-v3   │  │ vits         │  │ custom-7b    │      │
│  │ v3.2.1  ●UP  │  │ v1.0.3  ●UP  │  │ v2.1.0  ●UP  │      │
│  │ [Deploy New] │  │ [Deploy New] │  │ [Deploy New] │      │
│  │ [Metrics →]  │  │ [Metrics →]  │  │ [Metrics →]  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│                                                              │
│  ┌──────────────┐  ┌──────────────┐                         │
│  │ 👥 Diarize   │  │ 🌐 Translate │                         │
│  │ pyannote     │  │ nllb-200     │                         │
│  │ v3.1.0  ●UP  │  │ v1.1.0  ●UP  │                         │
│  │ [Deploy New] │  │ [Deploy New] │                         │
│  │ [Metrics →]  │  │ [Metrics →]  │                         │
│  └──────────────┘  └──────────────┘                         │
│                                                              │
│  Training Runs                                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Run ID     Model      Status     Progress   Duration │   │
│  │ run-042    custom-llm ◉ Running  ████░░ 67% 4h 23m  │   │
│  │ run-041    whisper    ● Complete ██████ 100% 12h 05m │   │
│  │ run-040    vits       ● Complete ██████ 100% 8h 15m  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  GPU Allocation                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Node-1                                               │   │
│  │   GPU-0: whisper (inference) │ GPU-1: custom-llm     │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
```

---

# 4. Component Hierarchy Diagrams

## 4.1 Dashboard Page

```
DashboardPage
├── PageHeader (title="Dashboard")
├── div.grid (4 columns)
│   ├── StatCard (label="Jobs Today", value=142, trend=+12%)
│   ├── StatCard (label="Audio Hours", value=45.2, trend=+8%)
│   ├── StatCard (label="Accuracy", value=94.3%, trend=-0.2%)
│   └── StatCard (label="Active Streams", value=3, trend=0%)
├── div.grid (2 columns)
│   ├── Card
│   │   ├── CardHeader (title="Usage Trend")
│   │   └── CardContent
│   │       └── TrendChart (data=dailyUsage)
│   └── Card
│       ├── CardHeader (title="Quota Usage")
│       └── CardContent
│           ├── QuotaBar (label="STT Minutes", used=1842, limit=5000)
│           ├── QuotaBar (label="Storage", used=45.2, limit=100)
│           └── QuotaBar (label="Streams", used=3, limit=10)
├── Card
│   ├── CardHeader (title="Recent Jobs", action=<Link to="/jobs">)
│   └── CardContent
│       └── DataTable (columns=jobColumns, data=recentJobs)
│           └── StatusBadge (per row)
```

## 4.2 Transcript Viewer Page

```
TranscriptPage
├── PageHeader
│   ├── title (transcript name)
│   └── actions
│       ├── ExportDialog (trigger=<Button>Export</Button>)
│       ├── VersionHistoryDrawer (trigger=<Button>Versions</Button>)
│       └── Button (Share)
├── TranscriptToolbar
│   ├── Input (search within transcript)
│   └── Select (filter by speaker)
├── div.grid (2 columns: 2fr 1fr)
│   ├── div.left-panel
│   │   ├── AudioSyncPlayer
│   │   │   ├── PlayPauseButton
│   │   │   ├── Waveform
│   │   │   ├── TimeDisplay
│   │   │   └── SpeedSelector
│   │   └── TranscriptViewer (virtualized)
│   │       └── SegmentRow (repeated, ~150+)
│   │           ├── SpeakerAvatar (color-coded)
│   │           ├── SegmentText (or SegmentEditor when editing)
│   │           ├── TimestampBadge
│   │           ├── ConfidenceDot
│   │           └── EditButton
│   └── div.right-panel
│       └── EnrichmentPanel
│           └── Tabs
│               ├── Tab (Summary)
│               │   └── SummaryContent
│               ├── Tab (Entities)
│               │   └── EntityList
│               ├── Tab (Actions)
│               │   └── ActionItemList
│               ├── Tab (Topics)
│               │   └── TopicChips
│               └── Tab (Sentiment)
│                   └── SentimentDisplay
```

## 4.3 Job Detail / Pipeline Viewer

```
JobDetailPage
├── PageHeader
│   ├── title (file name)
│   ├── StatusBadge (job status)
│   └── actions
│       ├── Button (Cancel — if in progress)
│       └── Button (View Transcript — if completed)
├── Card
│   ├── CardHeader (title="Pipeline")
│   └── CardContent
│       └── PipelineViewer
│           └── PipelineStep (repeated, 7-8 steps)
│               ├── StepIcon (check/spinner/circle)
│               ├── StepName
│               ├── StepStatus
│               ├── StepDuration
│               └── Progress (if in_progress)
├── Card (if current step is active)
│   ├── CardHeader (title="Current Step: {name}")
│   └── CardContent
│       └── StepDetail
│           ├── Provider
│           ├── Model
│           ├── Progress bar
│           └── ETA
└── Card (if agent decision exists)
    ├── CardHeader (title="Agent Decision")
    └── CardContent
        └── AgentDecisionBlock
            ├── AgentType
            ├── ProviderSelected
            ├── ConfidenceBar
            └── ReasoningText
```

## 4.4 Admin Health Page

```
AdminHealthPage
├── PageHeader
│   ├── title="System Health"
│   └── SystemStatusBanner (overall status)
├── Card
│   ├── CardHeader (title="Services (21)")
│   └── CardContent
│       └── ServiceHealthGrid (CSS grid, 5 columns)
│           └── ServiceCard (repeated, 21)
│               ├── StatusDot (color)
│               ├── ServiceName
│               └── StatusText (UP/DOWN)
├── Card
│   ├── CardHeader (title="Infrastructure")
│   └── CardContent
│       └── InfraStatusPanel
│           └── InfraRow (repeated, 5)
│               ├── InfraName
│               ├── StatusDot
│               └── MetricValues
└── Card
    ├── CardHeader (title="GPU Utilization")
    └── CardContent
        └── GPUUtilizationCards (grid)
            └── GPUCard (repeated)
                ├── GPUName
                ├── ModelName
                ├── MemoryBar (Progress)
                └── Temperature
```

---

# 5. Data Flow Architecture

## 5.1 Overall Data Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                        Browser                                  │
│                                                                 │
│  ┌──────────┐    ┌──────────────┐    ┌──────────────────────┐  │
│  │ Zustand   │    │ React Query  │    │  React Components    │  │
│  │ Stores    │◄──►│ Cache        │◄──►│  (UI Layer)          │  │
│  │           │    │              │    │                      │  │
│  │ • auth    │    │ • staleTime  │    │  • Pages             │  │
│  │ • upload  │    │ • gcTime     │    │  • Feature Components│  │
│  │ • stream  │    │ • refetch    │    │  • Shared Components │  │
│  │ • ui      │    │ • optimistic │    │                      │  │
│  └──────────┘    └──────┬───────┘    └──────────────────────┘  │
│                         │                                       │
│                  ┌──────▼───────┐                               │
│                  │  API Client  │  (Axios + interceptors)       │
│                  │  + WebSocket │                               │
│                  └──────┬───────┘                               │
│                         │                                       │
└─────────────────────────┼───────────────────────────────────────┘
                          │ HTTPS / WSS
                 ┌────────▼────────┐
                 │  Istio Ingress  │
                 │  Gateway        │
                 └────────┬────────┘
                          │
        ┌─────────────────┼─────────────────┐
        │                 │                 │
  ┌─────▼──────┐   ┌─────▼──────┐   ┌─────▼──────┐
  │ Auth (14)  │   │ Ingest (1) │   │ STT (3/4)  │
  │ Billing(15)│   │ Orch (12)  │   │ TTS (5)    │
  │ Admin (18) │   │ Transcript │   │ Agent (19) │
  └────────────┘   │ (9)        │   │ LLM (20)   │
                   └────────────┘   └────────────┘
```

## 5.2 State Management Decision Tree

```
Is the data from the server?
  ├── YES → React Query (server state)
  │         • Jobs, transcripts, billing, analytics, health
  │         • Cached, auto-refetched, deduplicated
  │
  └── NO → Is it shared across components?
            ├── YES → Zustand (client state)
            │         • Auth session, upload queue, streaming session, UI prefs
            │
            └── NO → React useState (local state)
                      • Form inputs, modal open/close, dropdown selection
```

---

# 6. WebSocket Data Flow

```
┌──────────────────────────────────────────────────────────────┐
│  Streaming STT Data Flow                                     │
│                                                              │
│  ┌────────────┐    ┌────────────────┐    ┌───────────────┐  │
│  │ Microphone │    │ AudioCapture   │    │ WebSocket     │  │
│  │ (Browser)  │───►│ Manager        │───►│ Manager       │  │
│  │            │    │                │    │               │  │
│  │ MediaStream│    │ AudioWorklet   │    │ Binary frames │  │
│  │            │    │ → PCM 16kHz    │    │ → WSS server  │  │
│  └────────────┘    └────────────────┘    └───────┬───────┘  │
│                                                  │          │
│                                                  ▼          │
│                                          ┌──────────────┐   │
│                                          │ Server       │   │
│                                          │ (STT Module) │   │
│                                          └──────┬───────┘   │
│                                                  │          │
│                                                  ▼          │
│  ┌───────────────┐    ┌────────────────┐    ┌───────────┐  │
│  │ Streaming     │    │ useStreamingSTT│    │ WebSocket │  │
│  │ Transcript    │◄───│ Hook           │◄───│ Manager   │  │
│  │ Component     │    │                │    │           │  │
│  │               │    │ Updates store: │    │ Receives: │  │
│  │ • Partial     │    │ • segments     │    │ • partial │  │
│  │   (gray)      │    │ • partial      │    │ • final   │  │
│  │ • Final       │    │ • stats        │    │ • error   │  │
│  │   (black)     │    │ • status       │    │ • end     │  │
│  └───────────────┘    └────────────────┘    └───────────┘  │
└──────────────────────────────────────────────────────────────┘
```

---

# 7. Responsive Layout Strategy

## 7.1 Breakpoint Behavior

| Breakpoint | Sidebar | Content | Notable Changes |
|------------|---------|---------|-----------------|
| Mobile (< 768px) | Hidden (hamburger) | Full width, single column | Stat cards stack, tables become card lists, enrichment panel moves below transcript |
| Tablet (768-1024px) | Collapsed (icons) | Full width, 2-column where fits | Charts side by side, transcript + enrichment 60/40 |
| Desktop (1024-1440px) | Expanded | Standard layout | As wireframed |
| Wide (> 1440px) | Expanded | Wider content, more columns | Dashboard 4-col stats, transcript viewer gets more space |

## 7.2 Key Layout Shifts

```
Desktop (> 1024px):
┌────────┬─────────────────────────────────┐
│Sidebar │  ┌──────────────┬────────────┐  │
│        │  │ Transcript   │ Enrichment │  │
│        │  │ (66%)        │ (33%)      │  │
│        │  └──────────────┴────────────┘  │
└────────┴─────────────────────────────────┘

Tablet (768-1024px):
┌───┬────────────────────────────────────┐
│ ☰ │  ┌──────────────┬──────────────┐  │
│   │  │ Transcript   │ Enrichment   │  │
│   │  │ (60%)        │ (40%)        │  │
│   │  └──────────────┴──────────────┘  │
└───┴────────────────────────────────────┘

Mobile (< 768px):
┌────────────────────────────────────┐
│  ☰ UnifiedVoice        🔔  KJ    │
├────────────────────────────────────┤
│  ┌──────────────────────────────┐  │
│  │ Transcript (100%)           │  │
│  └──────────────────────────────┘  │
│  ┌──────────────────────────────┐  │
│  │ Enrichment (collapsible)    │  │
│  └──────────────────────────────┘  │
└────────────────────────────────────┘
```

---

# 8. Navigation & Information Architecture

## 8.1 Primary Navigation (Sidebar)

```
User Navigation:
├── Dashboard          (always visible)
├── Upload             (requires: stt:transcribe)
├── Live Stream        (requires: stt:stream)
├── Jobs               (requires: stt:transcribe)
├── Transcripts        (requires: transcript:read)
├── Text to Speech     (requires: tts:synthesize)
├── Billing            (requires: billing:read)
└── Settings           (always visible)
    ├── STT Config     (requires: config:read)
    ├── Pipeline       (requires: config:write)
    ├── Vocabularies   (requires: config:write)
    ├── Webhooks       (requires: webhook:write)
    ├── API Keys       (requires: api_key:read)
    └── Members        (requires: org:read)

Admin Navigation (hidden for member/viewer roles):
├── System Health      (requires: admin:*)
├── Tenants            (requires: admin:*)
├── Feature Flags      (requires: admin:*)
├── Models             (requires: admin:*)
├── Dead Letter Queue  (requires: admin:*)
└── Analytics          (requires: admin:*)
```

## 8.2 Secondary Navigation

- **Settings:** Tab bar (STT | Pipeline | Vocabularies | Webhooks | API Keys | Members)
- **Model Detail:** Tab bar (Overview | Metrics | Training | GPU)
- **Transcript:** In-page tabs for enrichment panel (Summary | Entities | Actions | Topics | Sentiment)

## 8.3 Notification Routing

| Notification Type | Click Navigates To |
|-------------------|--------------------|
| `job.completed` | `/jobs/{job_id}` |
| `job.failed` | `/jobs/{job_id}` |
| `quota.warning` | `/billing` |
| `agent.escalation` | `/admin/dlq` (admin) or `/jobs/{job_id}` (user) |
| `model.deployed` | `/admin/models/{model_id}` |

---

**End of UI Phase 5.** Phase 6 covers the Low-Level Design with exact TypeScript types, API client functions, hook signatures, and component props.
