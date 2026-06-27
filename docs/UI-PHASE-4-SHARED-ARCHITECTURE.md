# UnifiedVoice — UI Phase 4: Shared Architecture

| Field | Value |
|-------|-------|
| **Status** | Draft — Awaiting Approval |
| **Date** | 2026-06-27 |
| **Version** | 1.0 |
| **Depends On** | `UI-PHASE-3-TASK-DECOMPOSITION.md` |
| **Primary Language** | TypeScript 5+ |

---

## Table of Contents

1. [Project Structure](#1-project-structure)
2. [Shadcn/ui Component Registry & Tailwind Configuration](#2-shadcnui-component-registry--tailwind-configuration)
3. [Authentication & Authorization Framework](#3-authentication--authorization-framework)
4. [API Client Layer](#4-api-client-layer)
5. [Server State Management (TanStack React Query)](#5-server-state-management-tanstack-react-query)
6. [Client State Management (Zustand)](#6-client-state-management-zustand)
7. [WebSocket Manager](#7-websocket-manager)
8. [Routing & Navigation](#8-routing--navigation)
9. [Error Handling & Error Boundaries](#9-error-handling--error-boundaries)
10. [Theming & Design System](#10-theming--design-system)
11. [Internationalization (i18n) Readiness](#11-internationalization-i18n-readiness)
12. [Data Visualization (Charts)](#12-data-visualization-charts)
13. [File Upload Infrastructure](#13-file-upload-infrastructure)
14. [Audio Playback Infrastructure](#14-audio-playback-infrastructure)
15. [Testing Strategy](#15-testing-strategy)
16. [Build & Deployment](#16-build--deployment)
17. [Performance Optimization](#17-performance-optimization)
18. [Security](#18-security)

---

# 1. Project Structure

```
unifiedvoice-ui/
├── public/
│   ├── favicon.ico
│   └── fonts/
├── src/
│   ├── app/                              # Next.js App Router
│   │   ├── layout.tsx                    # Root layout (providers, fonts)
│   │   ├── globals.css                   # Tailwind base + custom CSS vars
│   │   │
│   │   ├── (auth)/                       # Auth route group
│   │   │   ├── layout.tsx                # Centered card layout
│   │   │   ├── login/
│   │   │   │   └── page.tsx
│   │   │   └── register/
│   │   │       └── page.tsx
│   │   │
│   │   ├── (portal)/                     # User portal route group
│   │   │   ├── layout.tsx                # Sidebar + TopBar layout
│   │   │   ├── dashboard/
│   │   │   │   ├── page.tsx
│   │   │   │   └── loading.tsx
│   │   │   ├── upload/
│   │   │   │   └── page.tsx
│   │   │   ├── stream/
│   │   │   │   └── page.tsx
│   │   │   ├── jobs/
│   │   │   │   ├── page.tsx
│   │   │   │   └── [id]/
│   │   │   │       └── page.tsx
│   │   │   ├── transcripts/
│   │   │   │   ├── page.tsx
│   │   │   │   └── [id]/
│   │   │   │       └── page.tsx
│   │   │   ├── tts/
│   │   │   │   └── page.tsx
│   │   │   ├── billing/
│   │   │   │   └── page.tsx
│   │   │   └── settings/
│   │   │       ├── page.tsx              # STT config (default tab)
│   │   │       ├── layout.tsx            # Settings sub-nav
│   │   │       ├── pipeline/
│   │   │       │   └── page.tsx
│   │   │       ├── vocabularies/
│   │   │       │   └── page.tsx
│   │   │       ├── webhooks/
│   │   │       │   └── page.tsx
│   │   │       ├── api-keys/
│   │   │       │   └── page.tsx
│   │   │       └── members/
│   │   │           └── page.tsx
│   │   │
│   │   ├── (admin)/                      # Admin route group
│   │   │   ├── layout.tsx                # Admin sidebar + TopBar layout
│   │   │   └── admin/
│   │   │       ├── health/
│   │   │       │   └── page.tsx
│   │   │       ├── tenants/
│   │   │       │   ├── page.tsx
│   │   │       │   └── [id]/
│   │   │       │       └── page.tsx
│   │   │       ├── feature-flags/
│   │   │       │   └── page.tsx
│   │   │       ├── models/
│   │   │       │   ├── page.tsx
│   │   │       │   └── [id]/
│   │   │       │       └── page.tsx
│   │   │       ├── dlq/
│   │   │       │   └── page.tsx
│   │   │       └── analytics/
│   │   │           └── page.tsx
│   │   │
│   │   └── api/                          # Next.js API routes (BFF)
│   │       └── auth/
│   │           └── refresh/
│   │               └── route.ts
│   │
│   ├── components/
│   │   ├── ui/                           # Shadcn/ui primitives (auto-generated)
│   │   │   ├── button.tsx
│   │   │   ├── input.tsx
│   │   │   ├── dialog.tsx
│   │   │   └── ...
│   │   ├── layout/                       # Layout components
│   │   │   ├── app-sidebar.tsx
│   │   │   ├── admin-sidebar.tsx
│   │   │   ├── top-bar.tsx
│   │   │   ├── breadcrumbs.tsx
│   │   │   └── page-header.tsx
│   │   ├── shared/                       # Shared composite components
│   │   │   ├── data-table.tsx
│   │   │   ├── status-badge.tsx
│   │   │   ├── stat-card.tsx
│   │   │   ├── empty-state.tsx
│   │   │   ├── confirm-dialog.tsx
│   │   │   ├── loading-skeleton.tsx
│   │   │   ├── audio-player.tsx
│   │   │   ├── file-dropzone.tsx
│   │   │   └── quota-bar.tsx
│   │   └── features/                     # Feature-specific components
│   │       ├── auth/
│   │       ├── dashboard/
│   │       ├── upload/
│   │       ├── streaming/
│   │       ├── jobs/
│   │       ├── transcript/
│   │       ├── tts/
│   │       ├── billing/
│   │       ├── webhooks/
│   │       ├── notifications/
│   │       ├── settings/
│   │       └── admin/
│   │
│   ├── hooks/                            # Shared custom hooks
│   │   ├── use-auth.ts
│   │   ├── use-debounce.ts
│   │   ├── use-media-query.ts
│   │   └── use-keyboard-shortcut.ts
│   │
│   ├── lib/                              # Utilities and clients
│   │   ├── api/
│   │   │   ├── client.ts                 # Axios instance + interceptors
│   │   │   ├── query-keys.ts             # React Query key factory
│   │   │   ├── auth.ts                   # Auth API functions
│   │   │   ├── jobs.ts
│   │   │   ├── transcripts.ts
│   │   │   ├── tts.ts
│   │   │   ├── billing.ts
│   │   │   ├── webhooks.ts
│   │   │   ├── notifications.ts
│   │   │   ├── config.ts
│   │   │   ├── analytics.ts
│   │   │   └── admin.ts
│   │   ├── websocket/
│   │   │   ├── manager.ts                # WebSocket connection manager
│   │   │   └── audio-capture.ts          # Mic → PCM frames
│   │   ├── upload/
│   │   │   └── upload-manager.ts         # XHR upload with progress
│   │   ├── utils.ts                      # cn(), formatDuration(), etc.
│   │   └── constants.ts                  # App-wide constants
│   │
│   ├── stores/                           # Zustand stores
│   │   ├── auth-store.ts
│   │   ├── upload-store.ts
│   │   ├── streaming-store.ts
│   │   ├── notification-store.ts
│   │   └── ui-store.ts
│   │
│   ├── types/                            # Shared TypeScript types
│   │   ├── api.ts                        # Generic API response types
│   │   ├── auth.ts
│   │   ├── jobs.ts
│   │   ├── transcripts.ts
│   │   ├── tts.ts
│   │   ├── billing.ts
│   │   ├── webhooks.ts
│   │   ├── notifications.ts
│   │   ├── config.ts
│   │   ├── analytics.ts
│   │   └── admin.ts
│   │
│   └── styles/
│       └── tailwind-preset.ts            # Custom Tailwind preset
│
├── tests/
│   ├── unit/                             # Vitest unit tests
│   ├── component/                        # Testing Library component tests
│   └── e2e/                              # Playwright E2E tests
│       └── fixtures/
│
├── .env.local                            # Local environment
├── .env.production
├── components.json                       # Shadcn/ui config
├── next.config.ts
├── tailwind.config.ts
├── tsconfig.json
├── vitest.config.ts
├── playwright.config.ts
├── Dockerfile
├── .dockerignore
└── package.json
```

---

# 2. Shadcn/ui Component Registry & Tailwind Configuration

## 2.1 Required Shadcn/ui Components

```bash
npx shadcn@latest init
npx shadcn@latest add button input label card dialog sheet \
  dropdown-menu table select tabs badge tooltip separator \
  switch slider textarea avatar popover command skeleton \
  sonner alert alert-dialog checkbox radio-group scroll-area \
  progress toggle toggle-group breadcrumb collapsible sidebar
```

## 2.2 Tailwind Configuration

```typescript
// tailwind.config.ts

import type { Config } from "tailwindcss";

const config: Config = {
  darkMode: "class",
  content: ["./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        brand: {
          50: "#eff6ff",
          100: "#dbeafe",
          500: "#3b82f6",
          600: "#2563eb",
          700: "#1d4ed8",
          900: "#1e3a5f",
        },
        status: {
          healthy: "#22c55e",
          degraded: "#eab308",
          down: "#ef4444",
          queued: "#6b7280",
          processing: "#3b82f6",
          completed: "#22c55e",
          failed: "#ef4444",
          cancelled: "#9ca3af",
        },
      },
      fontFamily: {
        sans: ["var(--font-inter)"],
        mono: ["var(--font-jetbrains-mono)"],
      },
      keyframes: {
        "pulse-dot": {
          "0%, 100%": { opacity: "1" },
          "50%": { opacity: "0.5" },
        },
      },
      animation: {
        "pulse-dot": "pulse-dot 1.5s ease-in-out infinite",
      },
    },
  },
  plugins: [require("tailwindcss-animate")],
};

export default config;
```

## 2.3 CSS Variables (globals.css)

```css
/* src/app/globals.css */

@tailwind base;
@tailwind components;
@tailwind utilities;

@layer base {
  :root {
    --background: 0 0% 100%;
    --foreground: 222.2 84% 4.9%;
    --card: 0 0% 100%;
    --card-foreground: 222.2 84% 4.9%;
    --primary: 221.2 83.2% 53.3%;
    --primary-foreground: 210 40% 98%;
    --muted: 210 40% 96.1%;
    --muted-foreground: 215.4 16.3% 46.9%;
    --destructive: 0 84.2% 60.2%;
    --border: 214.3 31.8% 91.4%;
    --ring: 221.2 83.2% 53.3%;
    --radius: 0.5rem;

    --status-healthy: 142 71% 45%;
    --status-degraded: 48 96% 53%;
    --status-down: 0 84% 60%;
  }

  .dark {
    --background: 222.2 84% 4.9%;
    --foreground: 210 40% 98%;
    --card: 222.2 84% 4.9%;
    --card-foreground: 210 40% 98%;
    --primary: 217.2 91.2% 59.8%;
    --primary-foreground: 222.2 47.4% 11.2%;
    --muted: 217.2 32.6% 17.5%;
    --muted-foreground: 215 20.2% 65.1%;
    --border: 217.2 32.6% 17.5%;
  }
}
```

---

# 3. Authentication & Authorization Framework

## 3.1 Token Strategy

```
┌─────────────┐     ┌──────────────────┐     ┌───────────────┐
│   Browser    │     │  Next.js BFF     │     │  Backend API  │
│              │     │  /api/auth/*     │     │               │
│              │     │                  │     │               │
│  POST /login ├────►│ Proxy to backend ├────►│ /v1/auth/login│
│              │◄────┤ Set httpOnly     │◄────┤ Returns JWT   │
│              │     │ cookie with AT   │     │ + RT          │
│              │     │ Store RT in      │     │               │
│              │     │ httpOnly cookie  │     │               │
└─────────────┘     └──────────────────┘     └───────────────┘

AT = Access Token (httpOnly cookie, 15 min TTL)
RT = Refresh Token (httpOnly cookie, 7 day TTL)
```

## 3.2 Next.js Middleware (Route Protection)

```typescript
// src/middleware.ts

import { NextRequest, NextResponse } from "next/server";

const PUBLIC_PATHS = ["/login", "/register"];
const ADMIN_PREFIX = "/admin";

export function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl;

  if (PUBLIC_PATHS.some((p) => pathname.startsWith(p))) {
    return NextResponse.next();
  }

  const accessToken = request.cookies.get("uv_access_token")?.value;
  if (!accessToken) {
    const loginUrl = new URL("/login", request.url);
    loginUrl.searchParams.set("redirect", pathname);
    return NextResponse.redirect(loginUrl);
  }

  if (pathname.startsWith(ADMIN_PREFIX)) {
    const payload = decodeJWTPayload(accessToken);
    const roles: string[] = payload?.roles ?? [];
    if (!roles.some((r) => r === "owner" || r === "admin")) {
      return NextResponse.redirect(new URL("/dashboard", request.url));
    }
  }

  return NextResponse.next();
}

function decodeJWTPayload(token: string): Record<string, unknown> | null {
  try {
    const base64 = token.split(".")[1];
    return JSON.parse(atob(base64));
  } catch {
    return null;
  }
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico|api/).*)"],
};
```

## 3.3 Auth Store

```typescript
// src/stores/auth-store.ts

import { create } from "zustand";
import { persist } from "zustand/middleware";
import type { User, Role, Permission } from "@/types/auth";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;

  setUser: (user: User) => void;
  clearAuth: () => void;
  hasRole: (role: Role) => boolean;
  hasPermission: (permission: Permission) => boolean;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      isAuthenticated: false,
      isLoading: true,

      setUser: (user) => set({ user, isAuthenticated: true, isLoading: false }),
      clearAuth: () => set({ user: null, isAuthenticated: false, isLoading: false }),

      hasRole: (role) => {
        const { user } = get();
        return user?.roles.includes(role) ?? false;
      },

      hasPermission: (permission) => {
        const { user } = get();
        return user?.permissions.includes(permission) ?? false;
      },
    }),
    { name: "uv-auth", partialize: (state) => ({ user: state.user, isAuthenticated: state.isAuthenticated }) }
  )
);
```

## 3.4 Role-Based UI Guards

```typescript
// src/components/shared/require-role.tsx

import { useAuthStore } from "@/stores/auth-store";
import type { Role } from "@/types/auth";

interface RequireRoleProps {
  role: Role | Role[];
  children: React.ReactNode;
  fallback?: React.ReactNode;
}

export function RequireRole({ role, children, fallback = null }: RequireRoleProps) {
  const { hasRole } = useAuthStore();
  const roles = Array.isArray(role) ? role : [role];
  if (!roles.some(hasRole)) return <>{fallback}</>;
  return <>{children}</>;
}
```

---

# 4. API Client Layer

## 4.1 Axios Instance with Interceptors

```typescript
// src/lib/api/client.ts

import axios, { AxiosError, InternalAxiosRequestConfig } from "axios";

export const apiClient = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL ?? "https://api.unifiedvoice.local",
  withCredentials: true,
  headers: { "Content-Type": "application/json" },
  timeout: 30_000,
});

let isRefreshing = false;
let failedQueue: Array<{
  resolve: (value?: unknown) => void;
  reject: (reason?: unknown) => void;
}> = [];

function processQueue(error: Error | null) {
  failedQueue.forEach((prom) => (error ? prom.reject(error) : prom.resolve()));
  failedQueue = [];
}

apiClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const originalRequest = error.config as InternalAxiosRequestConfig & { _retry?: boolean };

    if (error.response?.status === 401 && !originalRequest._retry) {
      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject });
        }).then(() => apiClient(originalRequest));
      }

      originalRequest._retry = true;
      isRefreshing = true;

      try {
        await axios.post("/api/auth/refresh", {}, { withCredentials: true });
        processQueue(null);
        return apiClient(originalRequest);
      } catch (refreshError) {
        processQueue(refreshError as Error);
        window.location.href = "/login";
        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false;
      }
    }

    return Promise.reject(normalizeError(error));
  }
);

export interface ApiError {
  code: string;
  message: string;
  details?: Record<string, string>;
  status: number;
}

function normalizeError(error: AxiosError): ApiError {
  const data = error.response?.data as Record<string, unknown> | undefined;
  return {
    code: (data?.code as string) ?? "UNKNOWN_ERROR",
    message: (data?.message as string) ?? error.message,
    details: data?.details as Record<string, string> | undefined,
    status: error.response?.status ?? 0,
  };
}
```

## 4.2 Typed API Response Wrapper

```typescript
// src/types/api.ts

export interface ApiResponse<T> {
  data: T;
  meta?: {
    page: number;
    page_size: number;
    total_count: number;
    total_pages: number;
  };
}

export interface PaginationParams {
  page?: number;
  page_size?: number;
  sort_by?: string;
  sort_order?: "asc" | "desc";
}
```

---

# 5. Server State Management (TanStack React Query)

## 5.1 Provider Configuration

```typescript
// src/app/layout.tsx (partial)

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { ReactQueryDevtools } from "@tanstack/react-query-devtools";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 60_000,
      gcTime: 5 * 60_000,
      retry: 2,
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: 0,
    },
  },
});
```

## 5.2 Query Key Factory

```typescript
// src/lib/api/query-keys.ts

export const queryKeys = {
  auth: {
    currentUser: ["auth", "me"] as const,
    apiKeys: ["auth", "api-keys"] as const,
    orgMembers: (orgId: string) => ["auth", "org", orgId, "members"] as const,
  },

  jobs: {
    all: ["jobs"] as const,
    list: (filters: Record<string, unknown>) => ["jobs", "list", filters] as const,
    detail: (id: string) => ["jobs", "detail", id] as const,
  },

  transcripts: {
    all: ["transcripts"] as const,
    list: (filters: Record<string, unknown>) => ["transcripts", "list", filters] as const,
    detail: (id: string) => ["transcripts", "detail", id] as const,
    versions: (id: string) => ["transcripts", id, "versions"] as const,
    search: (query: string) => ["transcripts", "search", query] as const,
  },

  tts: {
    voices: (filters?: Record<string, unknown>) => ["tts", "voices", filters] as const,
  },

  billing: {
    usage: (period: string) => ["billing", "usage", period] as const,
    daily: (from: string, to: string) => ["billing", "daily", from, to] as const,
    plan: ["billing", "plan"] as const,
  },

  webhooks: {
    all: ["webhooks"] as const,
    deliveries: (webhookId: string) => ["webhooks", webhookId, "deliveries"] as const,
  },

  notifications: {
    all: ["notifications"] as const,
    unreadCount: ["notifications", "unread-count"] as const,
  },

  config: {
    stt: ["config", "stt"] as const,
    vocabularies: ["config", "vocabularies"] as const,
  },

  analytics: {
    overview: (period: string) => ["analytics", "overview", period] as const,
    latency: (period: string, step?: string) => ["analytics", "latency", period, step] as const,
    agentDecisions: (period: string) => ["analytics", "agent-decisions", period] as const,
  },

  admin: {
    health: ["admin", "health"] as const,
    tenants: (filters?: Record<string, unknown>) => ["admin", "tenants", filters] as const,
    featureFlags: ["admin", "feature-flags"] as const,
    models: ["admin", "models"] as const,
    modelDetail: (id: string) => ["admin", "models", id] as const,
    modelMetrics: (id: string) => ["admin", "models", id, "metrics"] as const,
    trainingRuns: ["admin", "training-runs"] as const,
    gpuStatus: ["admin", "gpu-status"] as const,
    dlq: ["admin", "dlq"] as const,
  },
} as const;
```

## 5.3 Stale/Cache Time Strategy

| Data Type | Stale Time | Cache Time | Refetch Interval |
|-----------|-----------|-----------|-----------------|
| User profile | 5 min | 30 min | — |
| Job list | 30 sec | 5 min | — |
| Job detail (in progress) | 0 | 5 min | 5 sec |
| Job detail (completed) | 5 min | 30 min | — |
| Transcripts | 2 min | 10 min | — |
| TTS voices | 30 min | 60 min | — |
| Billing usage | 5 min | 30 min | — |
| Notifications (unread) | 0 | 1 min | 30 sec |
| System health (admin) | 0 | 1 min | 30 sec |
| Analytics | 5 min | 30 min | — |
| Feature flags | 1 min | 5 min | — |
| GPU status | 0 | 1 min | 30 sec |
| Training runs (active) | 0 | 1 min | 10 sec |

## 5.4 Example: Jobs Query Hook

```typescript
// src/hooks/use-jobs.ts

import { useQuery, useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { queryKeys } from "@/lib/api/query-keys";
import { jobsApi } from "@/lib/api/jobs";
import type { JobFilters, Job, JobDetail } from "@/types/jobs";

export function useJobs(filters: JobFilters) {
  return useInfiniteQuery({
    queryKey: queryKeys.jobs.list(filters),
    queryFn: ({ pageParam = 1 }) => jobsApi.list({ ...filters, page: pageParam }),
    getNextPageParam: (lastPage) =>
      lastPage.meta && lastPage.meta.page < lastPage.meta.total_pages
        ? lastPage.meta.page + 1
        : undefined,
    staleTime: 30_000,
  });
}

export function useJob(id: string) {
  return useQuery({
    queryKey: queryKeys.jobs.detail(id),
    queryFn: () => jobsApi.get(id),
    refetchInterval: (query) => {
      const job = query.state.data;
      if (job && (job.status === "queued" || job.status === "processing")) {
        return 5_000;
      }
      return false;
    },
  });
}

export function useCancelJob() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (jobId: string) => jobsApi.cancel(jobId),
    onSuccess: (_, jobId) => {
      queryClient.invalidateQueries({ queryKey: queryKeys.jobs.detail(jobId) });
      queryClient.invalidateQueries({ queryKey: queryKeys.jobs.all });
    },
  });
}
```

---

# 6. Client State Management (Zustand)

## 6.1 Store Catalog

| Store | Purpose | Persist |
|-------|---------|---------|
| `authStore` | User session, role checks | Yes (user, isAuthenticated) |
| `uploadStore` | File queue, upload progress, pipeline config | Yes (queue survives navigation) |
| `streamingStore` | WebSocket state, transcript segments, session stats | No |
| `notificationStore` | Unread count cache for instant badge | No |
| `uiStore` | Sidebar collapsed, theme, locale preference | Yes |

## 6.2 Upload Store

```typescript
// src/stores/upload-store.ts

import { create } from "zustand";
import { persist } from "zustand/middleware";

interface UploadFile {
  id: string;
  file: File;
  name: string;
  size: number;
  status: "pending" | "uploading" | "completed" | "failed";
  progress: number;
  jobId?: string;
  error?: string;
}

interface PipelineConfig {
  language: string;
  provider: "local" | "openai" | "google" | "azure" | "auto";
  diarization: boolean;
  expectedSpeakers: number;
  priority: "critical" | "high" | "normal" | "low";
}

interface UploadState {
  files: UploadFile[];
  config: PipelineConfig;

  addFiles: (files: File[]) => void;
  removeFile: (id: string) => void;
  updateProgress: (id: string, progress: number) => void;
  setFileStatus: (id: string, status: UploadFile["status"], jobId?: string) => void;
  setConfig: (config: Partial<PipelineConfig>) => void;
  clearCompleted: () => void;
}

const defaultConfig: PipelineConfig = {
  language: "auto",
  provider: "auto",
  diarization: true,
  expectedSpeakers: 2,
  priority: "normal",
};

export const useUploadStore = create<UploadState>()(
  persist(
    (set) => ({
      files: [],
      config: defaultConfig,

      addFiles: (newFiles) =>
        set((state) => ({
          files: [
            ...state.files,
            ...newFiles.map((f) => ({
              id: crypto.randomUUID(),
              file: f,
              name: f.name,
              size: f.size,
              status: "pending" as const,
              progress: 0,
            })),
          ],
        })),

      removeFile: (id) =>
        set((state) => ({ files: state.files.filter((f) => f.id !== id) })),

      updateProgress: (id, progress) =>
        set((state) => ({
          files: state.files.map((f) => (f.id === id ? { ...f, progress } : f)),
        })),

      setFileStatus: (id, status, jobId) =>
        set((state) => ({
          files: state.files.map((f) =>
            f.id === id ? { ...f, status, jobId } : f
          ),
        })),

      setConfig: (partial) =>
        set((state) => ({ config: { ...state.config, ...partial } })),

      clearCompleted: () =>
        set((state) => ({
          files: state.files.filter((f) => f.status !== "completed"),
        })),
    }),
    {
      name: "uv-upload",
      partialize: (state) => ({ config: state.config }),
    }
  )
);
```

## 6.3 Streaming Store

```typescript
// src/stores/streaming-store.ts

import { create } from "zustand";

type ConnectionStatus = "disconnected" | "connecting" | "connected" | "reconnecting";

interface StreamSegment {
  type: "partial" | "final";
  text: string;
  startMs?: number;
  endMs?: number;
  confidence?: number;
  segmentIndex: number;
  speaker?: string;
}

interface StreamingState {
  sessionId: string | null;
  connectionStatus: ConnectionStatus;
  segments: StreamSegment[];
  currentPartial: string | null;
  durationMs: number;
  wordCount: number;
  segmentCount: number;

  setSession: (id: string) => void;
  setConnectionStatus: (status: ConnectionStatus) => void;
  addSegment: (segment: StreamSegment) => void;
  setPartial: (text: string | null) => void;
  updateStats: (duration: number, words: number, segments: number) => void;
  reset: () => void;
}

export const useStreamingStore = create<StreamingState>()((set) => ({
  sessionId: null,
  connectionStatus: "disconnected",
  segments: [],
  currentPartial: null,
  durationMs: 0,
  wordCount: 0,
  segmentCount: 0,

  setSession: (id) => set({ sessionId: id }),
  setConnectionStatus: (status) => set({ connectionStatus: status }),
  addSegment: (segment) =>
    set((state) => ({
      segments: [...state.segments, segment],
      currentPartial: null,
    })),
  setPartial: (text) => set({ currentPartial: text }),
  updateStats: (duration, words, segments) =>
    set({ durationMs: duration, wordCount: words, segmentCount: segments }),
  reset: () =>
    set({
      sessionId: null,
      connectionStatus: "disconnected",
      segments: [],
      currentPartial: null,
      durationMs: 0,
      wordCount: 0,
      segmentCount: 0,
    }),
}));
```

## 6.4 UI Store

```typescript
// src/stores/ui-store.ts

import { create } from "zustand";
import { persist } from "zustand/middleware";

interface UIState {
  sidebarCollapsed: boolean;
  theme: "light" | "dark" | "system";

  toggleSidebar: () => void;
  setSidebarCollapsed: (collapsed: boolean) => void;
  setTheme: (theme: UIState["theme"]) => void;
}

export const useUIStore = create<UIState>()(
  persist(
    (set) => ({
      sidebarCollapsed: false,
      theme: "system",

      toggleSidebar: () => set((s) => ({ sidebarCollapsed: !s.sidebarCollapsed })),
      setSidebarCollapsed: (collapsed) => set({ sidebarCollapsed: collapsed }),
      setTheme: (theme) => set({ theme }),
    }),
    { name: "uv-ui" }
  )
);
```

---

# 7. WebSocket Manager

## 7.1 Connection Manager

```typescript
// src/lib/websocket/manager.ts

type MessageHandler = (message: ServerMessage) => void;

interface WebSocketConfig {
  url: string;
  token: string;
  onMessage: MessageHandler;
  onStatusChange: (status: ConnectionStatus) => void;
}

type ConnectionStatus = "disconnected" | "connecting" | "connected" | "reconnecting";

interface SessionConfig {
  type: "session_config";
  language: string;
  provider: "local" | "openai" | "google" | "azure";
  vocabulary?: string[];
  sample_rate: number;
  encoding: "pcm_s16le";
  interim_results: boolean;
  max_duration_seconds: number;
}

type ServerMessage =
  | { type: "session_started"; session_id: string; language: string; provider: string; model: string }
  | { type: "partial"; text: string; confidence: number; segment_index: number }
  | { type: "final"; text: string; start_ms: number; end_ms: number; confidence: number; words: WordTiming[]; segment_index: number }
  | { type: "session_end"; session_id: string; full_transcript: string; duration_ms: number; word_count: number; segment_count: number }
  | { type: "error"; code: string; message: string };

interface WordTiming {
  text: string;
  start_ms: number;
  end_ms: number;
  confidence: number;
}

export class WebSocketManager {
  private ws: WebSocket | null = null;
  private config: WebSocketConfig;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;

  constructor(config: WebSocketConfig) {
    this.config = config;
  }

  connect(): void {
    this.config.onStatusChange("connecting");
    const wsUrl = `${this.config.url}?token=${this.config.token}`;
    this.ws = new WebSocket(wsUrl);
    this.ws.binaryType = "arraybuffer";

    this.ws.onopen = () => {
      this.reconnectAttempts = 0;
      this.config.onStatusChange("connected");
    };

    this.ws.onmessage = (event) => {
      if (typeof event.data === "string") {
        const msg = JSON.parse(event.data) as ServerMessage;
        this.config.onMessage(msg);
      }
    };

    this.ws.onclose = (event) => {
      if (!event.wasClean && this.reconnectAttempts < this.maxReconnectAttempts) {
        this.reconnect();
      } else {
        this.config.onStatusChange("disconnected");
      }
    };

    this.ws.onerror = () => {
      this.ws?.close();
    };
  }

  sendConfig(sessionConfig: SessionConfig): void {
    this.ws?.send(JSON.stringify(sessionConfig));
  }

  sendAudioFrame(frame: ArrayBuffer): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(frame);
    }
  }

  endStream(): void {
    this.ws?.send(JSON.stringify({ type: "end_of_stream" }));
  }

  disconnect(): void {
    if (this.reconnectTimer) clearTimeout(this.reconnectTimer);
    this.ws?.close(1000, "Client disconnect");
    this.ws = null;
    this.config.onStatusChange("disconnected");
  }

  private reconnect(): void {
    this.config.onStatusChange("reconnecting");
    const delay = Math.min(1000 * Math.pow(2, this.reconnectAttempts), 30_000);
    this.reconnectAttempts++;
    this.reconnectTimer = setTimeout(() => this.connect(), delay);
  }
}
```

## 7.2 Audio Capture

```typescript
// src/lib/websocket/audio-capture.ts

export class AudioCaptureManager {
  private stream: MediaStream | null = null;
  private audioContext: AudioContext | null = null;
  private workletNode: AudioWorkletNode | null = null;
  private onFrame: ((frame: ArrayBuffer) => void) | null = null;

  async start(deviceId: string, onFrame: (frame: ArrayBuffer) => void): Promise<void> {
    this.onFrame = onFrame;

    this.stream = await navigator.mediaDevices.getUserMedia({
      audio: { deviceId, sampleRate: 16000, channelCount: 1, echoCancellation: true },
    });

    this.audioContext = new AudioContext({ sampleRate: 16000 });
    await this.audioContext.audioWorklet.addModule("/audio-worklet-processor.js");

    const source = this.audioContext.createMediaStreamSource(this.stream);
    this.workletNode = new AudioWorkletNode(this.audioContext, "pcm-processor");

    this.workletNode.port.onmessage = (event: MessageEvent) => {
      this.onFrame?.(event.data as ArrayBuffer);
    };

    source.connect(this.workletNode);
    this.workletNode.connect(this.audioContext.destination);
  }

  stop(): void {
    this.stream?.getTracks().forEach((t) => t.stop());
    this.audioContext?.close();
    this.stream = null;
    this.audioContext = null;
    this.workletNode = null;
  }

  static async getDevices(): Promise<MediaDeviceInfo[]> {
    const devices = await navigator.mediaDevices.enumerateDevices();
    return devices.filter((d) => d.kind === "audioinput");
  }
}
```

---

# 8. Routing & Navigation

## 8.1 Route Groups and Layouts

```typescript
// src/app/(portal)/layout.tsx

import { AppSidebar } from "@/components/layout/app-sidebar";
import { TopBar } from "@/components/layout/top-bar";
import { SidebarProvider } from "@/components/ui/sidebar";

export default function PortalLayout({ children }: { children: React.ReactNode }) {
  return (
    <SidebarProvider>
      <div className="flex h-screen w-full">
        <AppSidebar />
        <div className="flex flex-1 flex-col overflow-hidden">
          <TopBar />
          <main className="flex-1 overflow-y-auto p-6">{children}</main>
        </div>
      </div>
    </SidebarProvider>
  );
}
```

## 8.2 Sidebar Navigation Structure

```typescript
// src/components/layout/app-sidebar.tsx (navigation items)

const portalNavItems = [
  { title: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
  { title: "Upload", href: "/upload", icon: Upload },
  { title: "Live Stream", href: "/stream", icon: Mic },
  { title: "Jobs", href: "/jobs", icon: ListTodo },
  { title: "Transcripts", href: "/transcripts", icon: FileText },
  { title: "TTS", href: "/tts", icon: Volume2 },
  { title: "Billing", href: "/billing", icon: CreditCard },
  { title: "Settings", href: "/settings", icon: Settings },
];

const adminNavItems = [
  { title: "System Health", href: "/admin/health", icon: HeartPulse },
  { title: "Tenants", href: "/admin/tenants", icon: Building2 },
  { title: "Feature Flags", href: "/admin/feature-flags", icon: Flag },
  { title: "Models", href: "/admin/models", icon: Brain },
  { title: "Dead Letter Queue", href: "/admin/dlq", icon: AlertTriangle },
  { title: "Analytics", href: "/admin/analytics", icon: BarChart3 },
];
```

## 8.3 Breadcrumb Generation

```typescript
// src/components/layout/breadcrumbs.tsx

"use client";

import { usePathname } from "next/navigation";
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbSeparator } from "@/components/ui/breadcrumb";

const labelMap: Record<string, string> = {
  dashboard: "Dashboard",
  upload: "Upload",
  stream: "Live Stream",
  jobs: "Jobs",
  transcripts: "Transcripts",
  tts: "Text to Speech",
  billing: "Billing",
  settings: "Settings",
  admin: "Admin",
  health: "System Health",
  tenants: "Tenants",
  "feature-flags": "Feature Flags",
  models: "Models",
  dlq: "Dead Letter Queue",
  analytics: "Analytics",
};

export function AppBreadcrumbs() {
  const pathname = usePathname();
  const segments = pathname.split("/").filter(Boolean);

  return (
    <Breadcrumb>
      {segments.map((segment, index) => {
        const href = "/" + segments.slice(0, index + 1).join("/");
        const label = labelMap[segment] ?? segment;
        const isLast = index === segments.length - 1;

        return (
          <BreadcrumbItem key={href}>
            {!isLast ? (
              <>
                <BreadcrumbLink href={href}>{label}</BreadcrumbLink>
                <BreadcrumbSeparator />
              </>
            ) : (
              <span className="text-foreground font-medium">{label}</span>
            )}
          </BreadcrumbItem>
        );
      })}
    </Breadcrumb>
  );
}
```

---

# 9. Error Handling & Error Boundaries

## 9.1 Global Error Boundary

```typescript
// src/app/(portal)/error.tsx

"use client";

import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";

export default function PortalError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    console.error("Portal error:", error);
  }, [error]);

  return (
    <div className="flex h-full items-center justify-center">
      <Card className="w-[400px]">
        <CardHeader>
          <CardTitle>Something went wrong</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-muted-foreground text-sm">
            An unexpected error occurred. Please try again.
          </p>
        </CardContent>
        <CardFooter>
          <Button onClick={reset}>Try Again</Button>
        </CardFooter>
      </Card>
    </div>
  );
}
```

## 9.2 API Error Toast Pattern

```typescript
// src/hooks/use-mutation-with-toast.ts

import { useMutation, UseMutationOptions } from "@tanstack/react-query";
import { toast } from "sonner";
import type { ApiError } from "@/lib/api/client";

export function useMutationWithToast<TData, TVariables>(
  options: UseMutationOptions<TData, ApiError, TVariables> & {
    successMessage?: string;
    errorMessage?: string;
  }
) {
  const { successMessage, errorMessage, ...mutationOptions } = options;

  return useMutation<TData, ApiError, TVariables>({
    ...mutationOptions,
    onSuccess: (...args) => {
      if (successMessage) toast.success(successMessage);
      mutationOptions.onSuccess?.(...args);
    },
    onError: (error, ...args) => {
      toast.error(errorMessage ?? error.message);
      mutationOptions.onError?.(error, ...args);
    },
  });
}
```

---

# 10. Theming & Design System

## 10.1 Dark/Light Mode

```typescript
// src/app/layout.tsx (partial — theme provider)

import { ThemeProvider } from "next-themes";

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body>
        <ThemeProvider attribute="class" defaultTheme="system" enableSystem disableTransitionOnChange>
          <QueryProvider>
            {children}
          </QueryProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
```

## 10.2 Status Color Mapping

```typescript
// src/lib/utils.ts

import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export const jobStatusColor: Record<string, string> = {
  queued: "bg-status-queued text-white",
  processing: "bg-status-processing text-white",
  completed: "bg-status-completed text-white",
  failed: "bg-status-failed text-white",
  cancelled: "bg-status-cancelled text-white",
};

export const serviceHealthColor: Record<string, string> = {
  UP: "text-status-healthy",
  DOWN: "text-status-down",
  DEGRADED: "text-status-degraded",
};
```

---

# 11. Internationalization (i18n) Readiness

## 11.1 String Externalization Strategy

```typescript
// src/lib/i18n.ts

import { getRequestConfig } from "next-intl/server";

export default getRequestConfig(async ({ locale }) => ({
  messages: (await import(`../messages/${locale}.json`)).default,
}));
```

```
src/messages/
├── en.json           # English (default)
└── ...               # Future locales
```

## 11.2 RTL-Ready Layout

All Tailwind classes use logical properties:
- `ms-` / `me-` instead of `ml-` / `mr-`
- `ps-` / `pe-` instead of `pl-` / `pr-`
- `start` / `end` instead of `left` / `right`

---

# 12. Data Visualization (Charts)

## 12.1 Chart Library: Recharts

```typescript
// src/components/shared/trend-chart.tsx

"use client";

import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from "recharts";

interface TrendChartProps {
  data: Array<{ date: string; value: number }>;
  color?: string;
  yAxisLabel?: string;
}

export function TrendChart({ data, color = "hsl(var(--primary))", yAxisLabel }: TrendChartProps) {
  return (
    <ResponsiveContainer width="100%" height={300}>
      <LineChart data={data}>
        <CartesianGrid strokeDasharray="3 3" className="stroke-muted" />
        <XAxis dataKey="date" className="text-xs text-muted-foreground" />
        <YAxis label={yAxisLabel ? { value: yAxisLabel, angle: -90 } : undefined} />
        <Tooltip
          contentStyle={{
            backgroundColor: "hsl(var(--card))",
            border: "1px solid hsl(var(--border))",
            borderRadius: "var(--radius)",
          }}
        />
        <Line type="monotone" dataKey="value" stroke={color} strokeWidth={2} dot={false} />
      </LineChart>
    </ResponsiveContainer>
  );
}
```

## 12.2 Chart Types Needed

| Chart Component | Used By | Library Component |
|----------------|---------|-------------------|
| `TrendChart` | Dashboard, Admin Analytics | `LineChart` |
| `DailyBarChart` | Billing, Admin Analytics | `BarChart` |
| `QuotaGauge` | Dashboard, Billing | Custom (Shadcn Progress) |
| `ProviderDonut` | Dashboard, Admin Analytics | `PieChart` |
| `LatencyPercentileChart` | Admin Analytics | `LineChart` (multi-line) |
| `GPUMemoryBar` | Admin Health, GPU Status | Custom (Shadcn Progress) |

---

# 13. File Upload Infrastructure

## 13.1 Upload Manager (XHR for Progress)

```typescript
// src/lib/upload/upload-manager.ts

interface UploadOptions {
  file: File;
  config: {
    language: string;
    provider: string;
    diarization: boolean;
    expected_speakers: number;
    priority: string;
  };
  onProgress: (percent: number) => void;
  abortSignal?: AbortSignal;
}

interface UploadResult {
  job_id: string;
  status: string;
  estimated_wait_seconds: number;
}

export function uploadFile({ file, config, onProgress, abortSignal }: UploadOptions): Promise<UploadResult> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    const formData = new FormData();

    formData.append("file", file);
    Object.entries(config).forEach(([key, value]) => {
      formData.append(key, String(value));
    });

    xhr.upload.addEventListener("progress", (e) => {
      if (e.lengthComputable) {
        onProgress(Math.round((e.loaded / e.total) * 100));
      }
    });

    xhr.addEventListener("load", () => {
      if (xhr.status === 202) {
        resolve(JSON.parse(xhr.responseText).data as UploadResult);
      } else {
        reject(JSON.parse(xhr.responseText));
      }
    });

    xhr.addEventListener("error", () => reject(new Error("Upload failed")));

    if (abortSignal) {
      abortSignal.addEventListener("abort", () => xhr.abort());
    }

    xhr.open("POST", `${process.env.NEXT_PUBLIC_API_URL}/v1/audio/upload`);
    xhr.withCredentials = true;
    xhr.send(formData);
  });
}
```

## 13.2 Client-Side Validation

```typescript
// src/lib/upload/validators.ts

const ALLOWED_FORMATS = new Set([
  "audio/wav", "audio/mpeg", "audio/flac", "audio/mp4", "audio/ogg", "audio/webm",
  "video/mp4", "video/webm", "video/x-matroska", "video/avi",
]);

const MAX_FILE_SIZE = 5 * 1024 * 1024 * 1024; // 5GB

export interface ValidationResult {
  valid: boolean;
  error?: string;
}

export function validateFile(file: File): ValidationResult {
  if (!ALLOWED_FORMATS.has(file.type)) {
    return { valid: false, error: `Unsupported format: ${file.type || "unknown"}` };
  }
  if (file.size > MAX_FILE_SIZE) {
    return { valid: false, error: `File too large (max 5GB): ${formatBytes(file.size)}` };
  }
  return { valid: true };
}

function formatBytes(bytes: number): string {
  const units = ["B", "KB", "MB", "GB"];
  let i = 0;
  let size = bytes;
  while (size >= 1024 && i < units.length - 1) {
    size /= 1024;
    i++;
  }
  return `${size.toFixed(1)} ${units[i]}`;
}
```

---

# 14. Audio Playback Infrastructure

## 14.1 Shared Audio Player

```typescript
// src/components/shared/audio-player.tsx — interface

interface AudioPlayerProps {
  src: string;
  onTimeUpdate?: (currentTimeMs: number) => void;
  onPlay?: () => void;
  onPause?: () => void;
  className?: string;
}

// Features:
// - Play/pause/seek controls
// - Playback speed selector (0.5x, 0.75x, 1x, 1.25x, 1.5x, 2x)
// - Current time / total duration display
// - Progress bar with seek
// - Volume control
// - Keyboard: Space (play/pause), Left/Right (seek 5s), Up/Down (volume)
```

## 14.2 Transcript-Synced Playback

```typescript
// src/hooks/use-audio-sync.ts

interface UseAudioSyncOptions {
  segments: Array<{ start_ms: number; end_ms: number }>;
  onSegmentChange: (index: number) => void;
}

// Syncs audio playback position with transcript segment highlighting.
// On timeUpdate: find the segment whose start_ms <= currentTime <= end_ms
// and call onSegmentChange with its index.
// TranscriptViewer scrolls to and highlights the active segment.
```

---

# 15. Testing Strategy

## 15.1 Test Pyramid

| Layer | Tool | Scope | Target Coverage |
|-------|------|-------|-----------------|
| Unit | Vitest | Utility functions, store logic, data transforms | 90% of `lib/`, `stores/` |
| Component | Testing Library + Vitest | Component rendering, user interactions | Key user-facing components |
| Integration | MSW + Testing Library | API interaction flows (login, upload, search) | Critical user paths |
| E2E | Playwright | Full user flows in browser | 10 critical paths |

## 15.2 MSW Mock Setup

```typescript
// tests/mocks/handlers.ts

import { http, HttpResponse } from "msw";

export const handlers = [
  http.post("*/v1/auth/login", () =>
    HttpResponse.json({
      data: {
        access_token: "mock-jwt",
        refresh_token: "mock-refresh",
        user: { user_id: "u1", email: "test@example.com", roles: ["owner"] },
      },
    })
  ),

  http.get("*/v1/jobs", () =>
    HttpResponse.json({
      data: [],
      meta: { page: 1, page_size: 20, total_count: 0, total_pages: 0 },
    })
  ),

  // ... handlers for each API endpoint
];
```

## 15.3 Critical E2E Test Flows

| # | Flow | Pages Covered |
|---|------|---------------|
| 1 | Login → Dashboard | `/login`, `/dashboard` |
| 2 | Upload file → View job → View transcript | `/upload`, `/jobs/[id]`, `/transcripts/[id]` |
| 3 | Edit transcript → Verify version created | `/transcripts/[id]` |
| 4 | Export transcript (SRT) | `/transcripts/[id]` |
| 5 | TTS: enter text, select voice, generate, play | `/tts` |
| 6 | Billing page renders charts | `/billing` |
| 7 | Settings: update STT config, save | `/settings` |
| 8 | Admin: health page shows services | `/admin/health` |
| 9 | Admin: deploy model version | `/admin/models/[id]` |
| 10 | Admin: resolve DLQ entry | `/admin/dlq` |

---

# 16. Build & Deployment

## 16.1 Dockerfile

```dockerfile
# Dockerfile

FROM node:20-alpine AS base

FROM base AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci

FROM base AS builder
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
ENV NEXT_TELEMETRY_DISABLED=1
RUN npm run build

FROM base AS runner
WORKDIR /app
ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1

RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nextjs

COPY --from=builder /app/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static

USER nextjs
EXPOSE 3000
ENV PORT=3000
ENV HOSTNAME="0.0.0.0"

CMD ["node", "server.js"]
```

## 16.2 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `NEXT_PUBLIC_API_URL` | Backend API base URL | `https://api.unifiedvoice.local` |
| `NEXT_PUBLIC_WS_URL` | WebSocket URL for streaming STT | `wss://stream.unifiedvoice.local` |
| `NEXT_PUBLIC_APP_NAME` | Application display name | `UnifiedVoice` |

## 16.3 Kubernetes Deployment

```yaml
# deploy/k8s/ui-deployment.yaml

apiVersion: apps/v1
kind: Deployment
metadata:
  name: unifiedvoice-ui
  namespace: unifiedvoice
spec:
  replicas: 2
  selector:
    matchLabels:
      app: unifiedvoice-ui
  template:
    metadata:
      labels:
        app: unifiedvoice-ui
    spec:
      containers:
        - name: ui
          image: harbor.local/unifiedvoice/ui:latest
          ports:
            - containerPort: 3000
          env:
            - name: NEXT_PUBLIC_API_URL
              value: "https://api.unifiedvoice.local"
            - name: NEXT_PUBLIC_WS_URL
              value: "wss://stream.unifiedvoice.local"
          resources:
            requests:
              cpu: 100m
              memory: 256Mi
            limits:
              cpu: 500m
              memory: 512Mi
          livenessProbe:
            httpGet:
              path: /
              port: 3000
            initialDelaySeconds: 10
            periodSeconds: 30
          readinessProbe:
            httpGet:
              path: /
              port: 3000
            initialDelaySeconds: 5
            periodSeconds: 10
---
apiVersion: v1
kind: Service
metadata:
  name: unifiedvoice-ui
  namespace: unifiedvoice
spec:
  selector:
    app: unifiedvoice-ui
  ports:
    - port: 3000
      targetPort: 3000
```

## 16.4 Istio VirtualService (UI Routing)

```yaml
# deploy/istio/virtual-services/ui-routes.yaml

apiVersion: networking.istio.io/v1beta1
kind: VirtualService
metadata:
  name: unifiedvoice-ui
spec:
  hosts:
    - "app.unifiedvoice.local"
  gateways:
    - unifiedvoice-gateway
  http:
    - route:
        - destination:
            host: unifiedvoice-ui.unifiedvoice.svc.cluster.local
            port:
              number: 3000
```

---

# 17. Performance Optimization

## 17.1 Code Splitting

- **Automatic:** Next.js App Router splits per-route automatically
- **Manual:** Dynamic imports for heavy components:
  ```typescript
  const AudioPlayer = dynamic(() => import("@/components/shared/audio-player"), { ssr: false });
  const RichTextEditor = dynamic(() => import("@/components/features/transcript/segment-editor"));
  const Chart = dynamic(() => import("@/components/shared/trend-chart"), { ssr: false });
  ```

## 17.2 Virtualization

```typescript
// Virtualized lists for:
// - Transcript segments (1000+ per document)
// - Job list (hundreds per tenant)
// - Search results
// Using @tanstack/react-virtual

import { useVirtualizer } from "@tanstack/react-virtual";

// Applied in TranscriptViewer, JobListTable, SearchResults
```

## 17.3 Image & Font Optimization

```typescript
// src/app/layout.tsx
import { Inter, JetBrains_Mono } from "next/font/google";

const inter = Inter({ subsets: ["latin"], variable: "--font-inter" });
const jetbrainsMono = JetBrains_Mono({ subsets: ["latin"], variable: "--font-jetbrains-mono" });
```

## 17.4 Bundle Budget Enforcement

```javascript
// next.config.ts
const nextConfig = {
  output: "standalone",
  experimental: {
    optimizePackageImports: ["recharts", "lucide-react", "@tanstack/react-table"],
  },
};
```

---

# 18. Security

## 18.1 Content Security Policy

```typescript
// next.config.ts (headers)

const securityHeaders = [
  {
    key: "Content-Security-Policy",
    value: [
      "default-src 'self'",
      "script-src 'self' 'unsafe-eval' 'unsafe-inline'",
      `connect-src 'self' ${process.env.NEXT_PUBLIC_API_URL} ${process.env.NEXT_PUBLIC_WS_URL}`,
      "img-src 'self' data: blob:",
      "media-src 'self' blob:",
      "style-src 'self' 'unsafe-inline'",
      "font-src 'self'",
      "frame-ancestors 'none'",
    ].join("; "),
  },
  { key: "X-Frame-Options", value: "DENY" },
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  { key: "Permissions-Policy", value: "microphone=(self), camera=()" },
];
```

## 18.2 XSS Prevention

- React's built-in JSX escaping for all rendered content
- `DOMPurify` for any user-provided HTML (e.g., SSML preview)
- No `dangerouslySetInnerHTML` without sanitization

## 18.3 Sensitive Data Handling

- API keys displayed once on creation, then masked (`uv_key_****...****`)
- Webhook signing secrets never displayed after creation
- JWT never exposed to JavaScript (httpOnly cookies)
- No sensitive data in URL parameters (use POST body or headers)

## 18.4 CSRF Protection

- All state-changing requests use `withCredentials: true` with httpOnly cookies
- Backend validates `Origin` header via Istio CORS config
- `SameSite=Strict` on auth cookies

---

**End of UI Phase 4.** Phase 5 covers High-Level Design with wireframes and flow diagrams.
