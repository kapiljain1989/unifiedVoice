# PHASE 4: Common Shared Architecture & Foundation

## UnifiedVoice — Enterprise STT/TTS Microservices Platform

**Status:** Draft — Awaiting Approval  
**Date:** 2026-06-26  
**Version:** 1.0  
**Primary Language:** Go (Golang)  
**Depends On:** [Phase 3 — Task Decomposition](./PHASE-3-TASK-DECOMPOSITION.md)

---

## Table of Contents

1. [Repository Structure & Go Module Layout](#1-repository-structure--go-module-layout)
2. [Shared Go Libraries (`pkg/`)](#2-shared-go-libraries-pkg)
3. [Authentication & Authorization Framework](#3-authentication--authorization-framework)
4. [Inter-Service Communication Standards](#4-inter-service-communication-standards)
5. [Message Broker Architecture (Kafka)](#5-message-broker-architecture-kafka)
6. [Database Strategy & Access Patterns](#6-database-strategy--access-patterns)
7. [Caching Strategy (Redis)](#7-caching-strategy-redis)
8. [Observability Stack](#8-observability-stack)
9. [API Gateway Configuration](#9-api-gateway-configuration)
10. [Service Mesh & Networking](#10-service-mesh--networking)
11. [AI/ML Infrastructure (Kubeflow/KServe)](#11-aiml-infrastructure-kubeflowkserve)
12. [AI Agentic Framework](#12-ai-agentic-framework)
13. [On-Premise Infrastructure Layout](#13-on-premise-infrastructure-layout)
14. [Secrets Management](#14-secrets-management)
15. [CI/CD Pipeline](#15-cicd-pipeline)
16. [Error Handling & Resilience Patterns](#16-error-handling--resilience-patterns)
17. [Multi-Tenancy Implementation](#17-multi-tenancy-implementation)
18. [Configuration Management](#18-configuration-management)

---

# 1. Repository Structure & Go Module Layout

## Monorepo Structure

```
unifiedvoice/
├── go.work                          # Go workspace file (Go 1.22+)
├── go.work.sum
├── proto/                           # Shared protobuf definitions
│   ├── buf.yaml                     # Buf build config
│   ├── buf.gen.yaml                 # Buf code generation config
│   ├── ingestion/v1/
│   │   └── ingestion.proto
│   ├── stt/v1/
│   │   └── stt.proto
│   ├── tts/v1/
│   │   └── tts.proto
│   ├── auth/v1/
│   │   └── auth.proto
│   ├── storage/v1/
│   │   └── storage.proto
│   ├── orchestrator/v1/
│   │   └── orchestrator.proto
│   ├── agent/v1/
│   │   └── agent.proto
│   ├── billing/v1/
│   │   └── billing.proto
│   ├── config/v1/
│   │   └── config.proto
│   ├── common/v1/
│   │   └── common.proto             # Shared types: Timestamp, Pagination, Error
│   └── events/v1/
│       └── events.proto             # All Kafka event schemas
│
├── pkg/                             # Shared Go libraries (importable by all services)
│   ├── auth/                        # JWT validation, RBAC middleware
│   ├── kafka/                       # Kafka producer/consumer wrappers
│   ├── grpcutil/                    # gRPC interceptors, dial helpers
│   ├── httputil/                    # HTTP middleware, response helpers
│   ├── observability/               # OpenTelemetry setup, logging, metrics
│   ├── database/                    # PostgreSQL connection, migration runner
│   ├── cache/                       # Redis client wrapper
│   ├── storage/                     # MinIO client wrapper
│   ├── config/                      # Viper-based config loader
│   ├── errors/                      # Standardized error types
│   ├── health/                      # Health check framework
│   ├── tenant/                      # Multi-tenancy context helpers
│   ├── testutil/                    # Test fixtures, mocks, integration helpers
│   └── version/                     # Build version injection
│
├── services/                        # Individual microservices
│   ├── ingestion/
│   │   ├── go.mod
│   │   ├── go.sum
│   │   ├── cmd/
│   │   │   └── server/
│   │   │       └── main.go
│   │   ├── internal/
│   │   │   ├── handler/             # HTTP/gRPC handlers
│   │   │   ├── service/             # Business logic
│   │   │   ├── repository/          # Database access
│   │   │   └── validator/           # Input validation
│   │   ├── Dockerfile
│   │   └── Makefile
│   ├── preprocessing/
│   ├── stt-batch/
│   ├── stt-streaming/
│   ├── tts/
│   ├── diarization/
│   ├── langdetect/
│   ├── translation/
│   ├── transcript/
│   ├── storage-svc/
│   ├── vocab-config/
│   ├── orchestrator/
│   ├── gateway/
│   ├── auth/
│   ├── billing/
│   ├── notification/
│   ├── analytics/
│   ├── admin/
│   ├── agent-orchestrator/
│   ├── llm-postprocessing/
│   └── kubeflow-ml/
│
├── deploy/                          # Deployment configs
│   ├── helm/
│   │   ├── charts/
│   │   │   ├── unifiedvoice/        # Umbrella chart
│   │   │   ├── ingestion/
│   │   │   ├── stt-batch/
│   │   │   └── ... (per service)
│   │   └── values/
│   │       ├── values-dev.yaml
│   │       ├── values-staging.yaml
│   │       └── values-production.yaml
│   ├── kubernetes/
│   │   ├── namespaces.yaml
│   │   ├── network-policies/
│   │   ├── gpu-device-plugin.yaml
│   │   └── resource-quotas/
│   ├── kubeflow/
│   │   ├── inference-services/
│   │   │   ├── whisper-large-v3.yaml
│   │   │   ├── faster-whisper.yaml
│   │   │   ├── vits-tts.yaml
│   │   │   ├── pyannote.yaml
│   │   │   ├── nllb-200.yaml
│   │   │   └── custom-llm.yaml
│   │   └── pipelines/
│   │       └── whisper-finetune.py
│   ├── istio/
│   │   ├── gateway.yaml
│   │   ├── virtual-services/
│   │   ├── destination-rules/
│   │   └── peer-authentication.yaml
│   └── monitoring/
│       ├── prometheus/
│       │   ├── prometheus.yaml
│       │   └── alerting-rules/
│       ├── grafana/
│       │   └── dashboards/
│       ├── elasticsearch/
│       ├── jaeger/
│       └── fluentd/
│
├── migrations/                      # Database migrations (per service)
│   ├── auth/
│   │   ├── 001_create_users.up.sql
│   │   ├── 001_create_users.down.sql
│   │   └── ...
│   ├── ingestion/
│   ├── billing/
│   └── ...
│
├── scripts/                         # Dev/ops scripts
│   ├── setup-dev.sh
│   ├── generate-proto.sh
│   ├── run-migrations.sh
│   └── seed-data.sh
│
├── docs/                            # Architecture documents (this file)
├── Makefile                         # Root Makefile
├── docker-compose.yaml              # Local dev environment
└── .gitlab-ci.yml                   # CI/CD pipeline
```

## Go Service Internal Structure (Standard per Service)

Every service follows this layout:

```
services/{service-name}/
├── go.mod                           # Module: github.com/unifiedvoice/{service}
├── go.sum
├── cmd/
│   └── server/
│       └── main.go                  # Entrypoint: config load → DI → server start
├── internal/                        # Private to this service
│   ├── handler/                     # HTTP handlers / gRPC server implementations
│   │   ├── grpc_handler.go
│   │   └── http_handler.go
│   ├── service/                     # Business logic layer (interfaces + implementations)
│   │   ├── service.go               # Interface definitions
│   │   └── service_impl.go
│   ├── repository/                  # Data access layer
│   │   ├── repository.go            # Interface definitions
│   │   ├── postgres_repository.go
│   │   └── redis_cache.go
│   ├── provider/                    # External provider integrations (for STT/TTS)
│   │   ├── provider.go              # Provider interface
│   │   ├── local_whisper.go
│   │   └── openai_api.go
│   ├── domain/                      # Domain models (structs, enums)
│   │   └── models.go
│   └── worker/                      # Kafka consumer workers (if async)
│       └── consumer.go
├── Dockerfile
├── Makefile
└── README.md
```

## Go Version & Key Dependencies

```
Go Version: 1.22+

Core Dependencies (all services):
  google.golang.org/grpc             # gRPC framework
  google.golang.org/protobuf         # Protobuf runtime
  github.com/gin-gonic/gin           # HTTP router (REST endpoints)
  github.com/jackc/pgx/v5            # PostgreSQL driver (native, no CGO)
  github.com/redis/go-redis/v9       # Redis client
  github.com/segmentio/kafka-go      # Kafka client (pure Go, no CGO)
  github.com/minio/minio-go/v7       # MinIO/S3 client
  github.com/spf13/viper             # Configuration management
  github.com/golang-jwt/jwt/v5       # JWT parsing/generation
  go.opentelemetry.io/otel           # OpenTelemetry SDK
  go.opentelemetry.io/otel/exporters/otlp  # OTLP exporter
  go.uber.org/zap                    # Structured logging
  github.com/prometheus/client_golang # Prometheus metrics
  golang.org/x/sync                  # errgroup, semaphore
  github.com/golang-migrate/migrate  # Database migrations
  github.com/google/uuid             # UUIDv7 generation
  github.com/sony/gobreaker          # Circuit breaker
  github.com/gorilla/websocket       # WebSocket (streaming service)

AI/ML Specific:
  github.com/kserve/kserve/...       # KServe Go client (inference requests)
  
Build:
  github.com/bufbuild/buf            # Protobuf linting, generation, breaking change detection
  github.com/golangci/golangci-lint   # Linter aggregator
```

---

# 2. Shared Go Libraries (`pkg/`)

## 2.1 `pkg/auth` — Authentication Middleware

```go
// pkg/auth/middleware.go

package auth

import (
    "context"
)

type UserContext struct {
    UserID   string
    TenantID string
    OrgID    string
    Roles    []string
    Permissions []string
}

type contextKey string
const userContextKey contextKey = "user_context"

// FromContext extracts UserContext from context (set by middleware).
func FromContext(ctx context.Context) (*UserContext, bool) { ... }

// GRPCUnaryInterceptor validates JWT from gRPC metadata and injects UserContext.
func GRPCUnaryInterceptor(validator TokenValidator) grpc.UnaryServerInterceptor { ... }

// GRPCStreamInterceptor validates JWT for streaming RPCs.
func GRPCStreamInterceptor(validator TokenValidator) grpc.StreamServerInterceptor { ... }

// GinMiddleware validates JWT from Authorization header for REST endpoints.
func GinMiddleware(validator TokenValidator) gin.HandlerFunc { ... }

// RequireRole returns middleware that enforces a minimum role.
func RequireRole(role string) gin.HandlerFunc { ... }

// RequirePermission returns middleware that checks a specific permission.
func RequirePermission(permission string) gin.HandlerFunc { ... }

// TokenValidator interface — implemented by auth service client.
type TokenValidator interface {
    ValidateJWT(token string) (*UserContext, error)
    ValidateAPIKey(key string) (*UserContext, error)
}

// LocalJWTValidator validates JWT locally using HMAC/RSA public key (no RPC needed).
type LocalJWTValidator struct {
    publicKey  crypto.PublicKey
    issuer     string
}
```

## 2.2 `pkg/kafka` — Kafka Producer/Consumer Wrapper

```go
// pkg/kafka/producer.go

package kafka

import (
    "context"
    "github.com/segmentio/kafka-go"
    "go.opentelemetry.io/otel"
)

type Producer struct {
    writer  *kafka.Writer
    tracer  trace.Tracer
}

type ProducerConfig struct {
    Brokers      []string
    Topic        string
    BatchSize    int           // default: 100
    BatchTimeout time.Duration // default: 10ms
    Async        bool          // default: false (sync for billing-critical)
    Compression  kafka.Compression // default: snappy
}

func NewProducer(cfg ProducerConfig) *Producer { ... }

// Publish sends a message with OpenTelemetry trace context propagated in headers.
func (p *Producer) Publish(ctx context.Context, key string, value []byte) error { ... }

// PublishProto marshals a protobuf message and publishes.
func (p *Producer) PublishProto(ctx context.Context, key string, msg proto.Message) error { ... }

func (p *Producer) Close() error { ... }
```

```go
// pkg/kafka/consumer.go

package kafka

type Consumer struct {
    reader  *kafka.Reader
    handler MessageHandler
    tracer  trace.Tracer
}

type ConsumerConfig struct {
    Brokers       []string
    Topic         string
    GroupID       string
    MinBytes      int           // default: 1KB
    MaxBytes      int           // default: 10MB
    MaxWait       time.Duration // default: 500ms
    StartOffset   int64         // default: kafka.LastOffset
    Concurrency   int           // default: 1 (parallel message handlers)
}

type MessageHandler func(ctx context.Context, msg Message) error

type Message struct {
    Key       string
    Value     []byte
    Topic     string
    Partition int
    Offset    int64
    Headers   map[string]string
    Timestamp time.Time
}

func NewConsumer(cfg ConsumerConfig, handler MessageHandler) *Consumer { ... }

// Run starts the consumer loop. Blocks until ctx is canceled.
// Automatically commits offsets after successful handler execution.
// On handler error: logs, increments error counter, moves to next message.
func (c *Consumer) Run(ctx context.Context) error { ... }

// RunWithRetry wraps handler with retry logic (max retries + DLQ).
func (c *Consumer) RunWithRetry(ctx context.Context, maxRetries int, dlqTopic string) error { ... }
```

## 2.3 `pkg/grpcutil` — gRPC Helpers

```go
// pkg/grpcutil/interceptors.go

package grpcutil

// ChainedUnaryInterceptors returns standard interceptor chain for all services.
func ChainedUnaryInterceptors(authValidator auth.TokenValidator) []grpc.UnaryServerInterceptor {
    return []grpc.UnaryServerInterceptor{
        RecoveryInterceptor(),         // Panic recovery → internal error
        TracingInterceptor(),          // OpenTelemetry span creation
        LoggingInterceptor(),          // Structured request logging
        MetricsInterceptor(),          // Prometheus request duration/count
        TenantInterceptor(),           // Extract tenant_id from metadata
        auth.GRPCUnaryInterceptor(authValidator),  // JWT/API key validation
    }
}

// DialService creates a gRPC client connection with standard options.
func DialService(target string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
    defaultOpts := []grpc.DialOption{
        grpc.WithTransportCredentials(insecure.NewCredentials()), // mTLS via Istio
        grpc.WithUnaryInterceptor(ClientTracingInterceptor()),
        grpc.WithUnaryInterceptor(ClientRetryInterceptor(3)),
        grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
    }
    return grpc.NewClient(target, append(defaultOpts, opts...)...)
}

// ServiceRegistrar sets up health check and reflection on a gRPC server.
func ServiceRegistrar(srv *grpc.Server, serviceName string) {
    healthpb.RegisterHealthServer(srv, health.NewServer())
    reflection.Register(srv)
}
```

## 2.4 `pkg/observability` — Logging, Tracing, Metrics

```go
// pkg/observability/setup.go

package observability

type Config struct {
    ServiceName    string
    Environment    string          // dev, staging, production
    OTLPEndpoint   string          // OpenTelemetry collector endpoint
    LogLevel       string          // debug, info, warn, error
    MetricsPort    int             // Prometheus scrape port (default: 9090)
}

// Init initializes the full observability stack:
//   - Structured logger (zap) with service name + trace_id in every log line
//   - OpenTelemetry tracer provider (OTLP exporter to Jaeger)
//   - Prometheus metrics registry
// Returns a cleanup function that flushes pending traces/metrics.
func Init(cfg Config) (cleanup func(), err error) { ... }

// Logger returns the configured zap.Logger.
func Logger() *zap.Logger { ... }

// Tracer returns the configured OpenTelemetry tracer.
func Tracer(name string) trace.Tracer { ... }
```

```go
// pkg/observability/metrics.go

package observability

// StandardMetrics creates the RED metrics (Rate, Errors, Duration) for a service.
type StandardMetrics struct {
    RequestsTotal   *prometheus.CounterVec   // labels: method, path, status
    RequestDuration *prometheus.HistogramVec  // labels: method, path
    ErrorsTotal     *prometheus.CounterVec   // labels: method, error_type
    ActiveRequests  prometheus.Gauge
}

func NewStandardMetrics(serviceName string) *StandardMetrics { ... }
```

```go
// pkg/observability/logging.go

package observability

// Structured log format (output):
// {
//   "level": "info",
//   "ts": "2026-06-26T14:30:00.000Z",
//   "caller": "handler/grpc_handler.go:42",
//   "msg": "transcription completed",
//   "service": "stt-batch",
//   "trace_id": "abc123def456",
//   "span_id": "789ghi",
//   "tenant_id": "tenant_001",
//   "job_id": "job_abc",
//   "duration_ms": 1234
// }

// ContextLogger extracts trace_id and tenant_id from context and returns enriched logger.
func ContextLogger(ctx context.Context) *zap.Logger { ... }
```

## 2.5 `pkg/database` — PostgreSQL Connection & Migrations

```go
// pkg/database/postgres.go

package database

import (
    "github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
    Host          string
    Port          int
    Database      string
    User          string
    Password      string  // loaded from Vault
    MaxConns      int32   // default: 20
    MinConns      int32   // default: 5
    MaxConnLife   time.Duration // default: 1 hour
    MaxConnIdle   time.Duration // default: 30 minutes
}

// NewPool creates a pgxpool.Pool with connection pooling, health checks,
// and OpenTelemetry instrumentation.
func NewPool(ctx context.Context, cfg Config) (*pgxpool.Pool, error) { ... }

// Migrate runs pending database migrations from the given directory.
// Uses golang-migrate with pgx driver.
func Migrate(databaseURL string, migrationsDir string) error { ... }

// WithTx executes fn within a transaction. Rolls back on error, commits on success.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error { ... }
```

## 2.6 `pkg/cache` — Redis Client Wrapper

```go
// pkg/cache/redis.go

package cache

import (
    "github.com/redis/go-redis/v9"
)

type Config struct {
    Addrs       []string      // Sentinel addresses or single node
    MasterName  string        // Sentinel master name (empty for standalone)
    Password    string
    DB          int
    PoolSize    int           // default: 20
}

type Cache struct {
    client redis.UniversalClient
}

func New(cfg Config) *Cache { ... }

// Get retrieves a value, returning ErrCacheMiss if not found.
func (c *Cache) Get(ctx context.Context, key string, dest interface{}) error { ... }

// Set stores a value with TTL. value is JSON-marshaled automatically.
func (c *Cache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error { ... }

// Delete removes a key.
func (c *Cache) Delete(ctx context.Context, key string) error { ... }

// Increment atomically increments a counter and returns the new value.
func (c *Cache) Increment(ctx context.Context, key string, ttl time.Duration) (int64, error) { ... }

// GetOrSet checks cache first; on miss, calls fn, stores result, returns it.
func (c *Cache) GetOrSet(ctx context.Context, key string, ttl time.Duration, fn func() (interface{}, error)) (interface{}, error) { ... }
```

## 2.7 `pkg/storage` — MinIO Client Wrapper

```go
// pkg/storage/minio.go

package storage

import (
    "github.com/minio/minio-go/v7"
)

type Config struct {
    Endpoint   string
    AccessKey  string
    SecretKey  string
    UseSSL     bool
    Region     string
}

type Client struct {
    minio *minio.Client
}

func New(cfg Config) (*Client, error) { ... }

// Upload stores a file and returns its full object path.
func (c *Client) Upload(ctx context.Context, bucket, key string, reader io.Reader, size int64, contentType string) (string, error) { ... }

// Download returns a reader for the stored object.
func (c *Client) Download(ctx context.Context, bucket, key string) (io.ReadCloser, error) { ... }

// PresignedGetURL generates a temporary download URL.
func (c *Client) PresignedGetURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error) { ... }

// PresignedPutURL generates a temporary upload URL.
func (c *Client) PresignedPutURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error) { ... }

// Delete removes an object.
func (c *Client) Delete(ctx context.Context, bucket, key string) error { ... }

// ObjectPath builds the standard path: /{tenant_id}/{category}/{job_id}/{filename}
func ObjectPath(tenantID, category, jobID, filename string) string { ... }
```

## 2.8 `pkg/errors` — Standardized Error Types

```go
// pkg/errors/errors.go

package errors

type ErrorCode string

const (
    CodeInvalidInput     ErrorCode = "INVALID_INPUT"
    CodeNotFound         ErrorCode = "NOT_FOUND"
    CodeUnauthorized     ErrorCode = "UNAUTHORIZED"
    CodeForbidden        ErrorCode = "FORBIDDEN"
    CodeQuotaExceeded    ErrorCode = "QUOTA_EXCEEDED"
    CodeRateLimited      ErrorCode = "RATE_LIMITED"
    CodeProviderError    ErrorCode = "PROVIDER_ERROR"
    CodeInternal         ErrorCode = "INTERNAL_ERROR"
    CodeUnavailable      ErrorCode = "SERVICE_UNAVAILABLE"
    CodeTimeout          ErrorCode = "TIMEOUT"
    CodeConflict         ErrorCode = "CONFLICT"
)

type AppError struct {
    Code    ErrorCode `json:"code"`
    Message string    `json:"message"`
    Details any       `json:"details,omitempty"`
    Cause   error     `json:"-"`
}

func (e *AppError) Error() string { ... }

// Maps AppError.Code to HTTP status code.
func (e *AppError) HTTPStatus() int { ... }

// Maps AppError.Code to gRPC status code.
func (e *AppError) GRPCStatus() *status.Status { ... }

// Constructor functions
func InvalidInput(msg string, details ...any) *AppError { ... }
func NotFound(resource string, id string) *AppError { ... }
func QuotaExceeded(resource string, limit int64) *AppError { ... }
func ProviderError(provider string, cause error) *AppError { ... }
// ... etc
```

## 2.9 `pkg/health` — Health Check Framework

```go
// pkg/health/health.go

package health

type Status string

const (
    StatusUp   Status = "UP"
    StatusDown Status = "DOWN"
)

type Check struct {
    Name   string `json:"name"`
    Status Status `json:"status"`
    Latency string `json:"latency,omitempty"`
}

type Report struct {
    Status Status  `json:"status"`
    Checks []Check `json:"checks"`
}

type Checker interface {
    Check(ctx context.Context) Check
}

// Registry holds all health checks for a service.
type Registry struct {
    checkers []Checker
}

func (r *Registry) Register(name string, checker Checker) { ... }

// PostgresChecker pings the database.
func PostgresChecker(pool *pgxpool.Pool) Checker { ... }

// RedisChecker pings Redis.
func RedisChecker(client redis.UniversalClient) Checker { ... }

// MinIOChecker checks MinIO connectivity.
func MinIOChecker(client *minio.Client) Checker { ... }

// KafkaChecker checks broker connectivity.
func KafkaChecker(brokers []string) Checker { ... }

// GinHealthHandler registers GET /healthz and GET /readyz endpoints.
func GinHealthHandler(r *gin.Engine, registry *Registry) { ... }

// GRPCHealthServer registers gRPC health check service.
func GRPCHealthServer(srv *grpc.Server, registry *Registry) { ... }
```

## 2.10 `pkg/tenant` — Multi-Tenancy Context

```go
// pkg/tenant/context.go

package tenant

type contextKey string
const tenantKey contextKey = "tenant_id"

// WithTenantID injects tenant ID into context.
func WithTenantID(ctx context.Context, tenantID string) context.Context { ... }

// FromContext extracts tenant ID from context. Returns error if missing.
func FromContext(ctx context.Context) (string, error) { ... }

// GRPCInterceptor extracts tenant_id from gRPC metadata and injects into context.
func GRPCInterceptor() grpc.UnaryServerInterceptor { ... }

// GinMiddleware extracts tenant_id from JWT claims and injects into gin.Context.
func GinMiddleware() gin.HandlerFunc { ... }

// PgxQueryDecorator wraps queries to automatically append WHERE tenant_id = $N.
// Used at the repository level for automatic tenant scoping.
type ScopedRepository struct {
    pool     *pgxpool.Pool
    tenantID string
}
```

---

# 3. Authentication & Authorization Framework

## 3.1 JWT Token Structure

```json
{
  "header": {
    "alg": "RS256",
    "typ": "JWT",
    "kid": "key-2026-06"
  },
  "payload": {
    "iss": "unifiedvoice",
    "sub": "user_01HXYZ123",
    "aud": "unifiedvoice-api",
    "exp": 1719410400,
    "iat": 1719409500,
    "jti": "jti_unique_id",
    "tenant_id": "tenant_acme",
    "org_id": "org_acme_corp",
    "roles": ["admin"],
    "permissions": [
      "stt:transcribe",
      "stt:stream",
      "tts:synthesize",
      "transcript:read",
      "transcript:write",
      "transcript:delete",
      "config:read",
      "config:write",
      "billing:read"
    ]
  }
}
```

## 3.2 Authentication Flow

```
Client                   API Gateway              Auth Service
  │                          │                         │
  │── POST /v1/auth/login ──►│                         │
  │   {email, password}      │── gRPC ValidateUser ───►│
  │                          │                         │── bcrypt verify
  │                          │                         │── check brute force
  │                          │                         │── check MFA
  │                          │◄── {user_context} ──────│
  │                          │                         │
  │                          │── Generate JWT ─────────│
  │                          │   (RS256, 15min TTL)    │
  │◄── {access_token,  ─────│                         │
  │     refresh_token}       │                         │
  │                          │                         │
  │── GET /v1/transcripts ──►│                         │
  │   Authorization: Bearer  │── Validate JWT ────────►│ (local validation
  │                          │   (local RS256 verify)  │  with public key)
  │                          │── Extract tenant_id ────│
  │                          │── Check rate limit ─────│
  │                          │── Check quota ──────────│ (gRPC to Billing)
  │                          │── Forward to service ──►│
```

## 3.3 API Key Authentication

```
Client                   API Gateway              Auth Service
  │                          │                         │
  │── GET /v1/transcripts ──►│                         │
  │   X-API-Key: uv_live_... │                         │
  │                          │── Hash key (SHA-256) ──►│
  │                          │── gRPC ValidateAPIKey ──►│
  │                          │                         │── Lookup hash in DB/Redis
  │                          │◄── {user_context} ──────│
  │                          │── Forward to service ──►│
```

## 3.4 RBAC Permission Matrix

```
Permission          Owner  Admin  Member  Viewer
─────────────────── ────── ────── ─────── ──────
stt:transcribe      ✓      ✓      ✓       ✗
stt:stream          ✓      ✓      ✓       ✗
tts:synthesize      ✓      ✓      ✓       ✗
transcript:read     ✓      ✓      ✓       ✓
transcript:write    ✓      ✓      ✓       ✗
transcript:delete   ✓      ✓      ✗       ✗
transcript:export   ✓      ✓      ✓       ✓
config:read         ✓      ✓      ✓       ✗
config:write        ✓      ✓      ✗       ✗
billing:read        ✓      ✓      ✗       ✗
billing:manage      ✓      ✗      ✗       ✗
org:manage          ✓      ✓      ✗       ✗
org:invite          ✓      ✓      ✗       ✗
api_key:manage      ✓      ✓      ✓       ✗
webhook:manage      ✓      ✓      ✗       ✗
admin:*             ✗      ✗      ✗       ✗ (super_admin only)
```

## 3.5 Inter-Service Authentication

All internal service-to-service calls are authenticated via **Istio mTLS** — no application-level auth for internal gRPC. Tenant context is propagated via gRPC metadata:

```go
// Service A calling Service B
md := metadata.New(map[string]string{
    "x-tenant-id":   tenantID,
    "x-user-id":     userID,
    "x-request-id":  requestID,
    "x-trace-id":    traceID,
})
ctx = metadata.NewOutgoingContext(ctx, md)
resp, err := sttClient.Transcribe(ctx, req)
```

---

# 4. Inter-Service Communication Standards

## 4.1 Protocol Selection Rules

| Scenario | Protocol | Reason |
|----------|----------|--------|
| Synchronous request/response (internal) | **gRPC** (Protobuf) | Type-safe, fast, streaming support |
| External client API | **REST** (JSON over HTTPS) | Standard, tooling, documentation |
| Async job processing | **Kafka** (Protobuf) | Decoupled, backpressure, replay |
| Real-time bidirectional (client) | **WebSocket** (JSON) | Live audio streaming, partial results |
| Event notifications | **Kafka** (Protobuf) | Fan-out to multiple consumers |

## 4.2 Protobuf Standards

```protobuf
// proto/common/v1/common.proto

syntax = "proto3";
package unifiedvoice.common.v1;

option go_package = "github.com/unifiedvoice/proto/common/v1;commonv1";

message Timestamp {
  int64 seconds = 1;
  int32 nanos = 2;
}

message Pagination {
  int32 page = 1;
  int32 page_size = 2;
  string sort_by = 3;
  string sort_order = 4;  // "asc" or "desc"
}

message PaginatedResponse {
  int32 total = 1;
  int32 page = 2;
  int32 page_size = 3;
  int32 total_pages = 4;
}

message ErrorDetail {
  string code = 1;
  string message = 2;
  map<string, string> metadata = 3;
}
```

## 4.3 gRPC Service Naming Convention

```
Service Discovery DNS (Kubernetes):
  {service-name}.unifiedvoice.svc.cluster.local:{port}

Examples:
  auth.unifiedvoice.svc.cluster.local:50051
  stt-batch.unifiedvoice.svc.cluster.local:50051
  billing.unifiedvoice.svc.cluster.local:50051

Standard Ports:
  gRPC:       50051
  HTTP/REST:  8080
  Metrics:    9090
  Health:     8081
```

## 4.4 REST API Standards

```
Base URL:     https://{host}/v1
Content-Type: application/json
Auth:         Authorization: Bearer {jwt}  OR  X-API-Key: {key}
Trace:        X-Request-Id: {uuid}  (injected by gateway if absent)

Standard Response Envelope:
{
  "data": { ... },
  "meta": {
    "request_id": "req_abc123",
    "timestamp": "2026-06-26T14:30:00Z"
  }
}

Error Response:
{
  "error": {
    "code": "INVALID_INPUT",
    "message": "File format not supported",
    "details": { "supported_formats": ["wav", "mp3", "flac"] }
  },
  "meta": {
    "request_id": "req_abc123"
  }
}

Pagination:
  GET /v1/transcripts?page=2&page_size=20&sort_by=created_at&sort_order=desc

  Response includes:
  "pagination": {
    "total": 142,
    "page": 2,
    "page_size": 20,
    "total_pages": 8
  }
```

---

# 5. Message Broker Architecture (Kafka)

## 5.1 Topic Naming Convention

```
Pattern: {domain}.{entity}.{action}

Job Pipeline Topics:
  ingestion.jobs.created
  preprocessing.jobs.completed
  preprocessing.jobs.failed
  stt.jobs.completed
  stt.jobs.failed
  diarization.jobs.completed
  diarization.jobs.failed
  llm.enrichment.completed
  llm.enrichment.failed
  translation.jobs.completed
  translation.jobs.failed

Dispatch Topics (Orchestrator → Workers):
  dispatch.preprocessing
  dispatch.stt
  dispatch.diarization
  dispatch.llm
  dispatch.translation

Usage/Billing Topics:
  usage.stt
  usage.tts
  usage.streaming
  usage.storage

Lifecycle Topics:
  jobs.lifecycle
  auth.events
  config.updated
  billing.alerts
  agent.escalations
  model.events
  transcript.events

Dead Letter Topics:
  dlq.preprocessing
  dlq.stt
  dlq.diarization
  dlq.llm
  dlq.translation
```

## 5.2 Topic Configuration

```yaml
# Standard topic defaults
default_config:
  partitions: 12
  replication_factor: 3
  retention_ms: 604800000      # 7 days
  cleanup_policy: delete
  compression_type: snappy

# High-throughput topics (usage events)
high_throughput:
  partitions: 24
  retention_ms: 259200000      # 3 days

# Billing-critical topics (exactly-once)
billing_critical:
  partitions: 12
  min_insync_replicas: 2
  acks: all                     # Producer: acks=all
  enable_idempotence: true      # Producer: exactly-once
```

## 5.3 Consumer Group Naming

```
Pattern: {service-name}-{purpose}

Examples:
  preprocessing-workers
  stt-batch-workers
  diarization-workers
  billing-usage-aggregator
  notification-dispatcher
  analytics-event-ingester
  transcript-assembler
  agent-failure-monitor
```

## 5.4 Message Schema (Protobuf via Kafka)

```protobuf
// proto/events/v1/events.proto

message EventEnvelope {
  string event_id = 1;          // UUIDv7
  string event_type = 2;        // e.g., "stt.jobs.completed"
  string tenant_id = 3;
  string job_id = 4;
  string trace_id = 5;          // OpenTelemetry trace propagation
  google.protobuf.Timestamp produced_at = 6;
  google.protobuf.Any payload = 7;  // Type-specific payload
}

message JobCreatedPayload {
  string file_path = 1;
  AudioMetadata metadata = 2;
  PipelineConfig pipeline_config = 3;
  Priority priority = 4;
  string callback_url = 5;
}

message STTCompletedPayload {
  string provider = 1;
  string model = 2;
  string language = 3;
  repeated TranscriptSegment segments = 4;
  int32 word_count = 5;
  float confidence_avg = 6;
}
```

---

# 6. Database Strategy & Access Patterns

## 6.1 Database Per Service (Logical Separation)

All services share a single PostgreSQL cluster but use **separate databases** for logical isolation:

```
PostgreSQL Cluster
├── unifiedvoice_auth        # Auth & User Service
├── unifiedvoice_ingestion   # Audio Ingestion Service
├── unifiedvoice_stt         # STT Engine + Streaming
├── unifiedvoice_tts         # TTS Generation
├── unifiedvoice_transcript  # Transcript Management
├── unifiedvoice_config      # Vocabulary & Model Config
├── unifiedvoice_orchestrator# Job Orchestrator
├── unifiedvoice_billing     # Billing & Usage
├── unifiedvoice_notification# Notification Service
├── unifiedvoice_analytics   # Analytics (separate for heavy writes)
├── unifiedvoice_admin       # Admin & Config
├── unifiedvoice_agent       # AI Agent Orchestrator
├── unifiedvoice_llm         # LLM Post-Processing
└── unifiedvoice_ml          # Kubeflow ML Pipeline
```

## 6.2 Connection Pooling (PgBouncer)

```
Service Pod → PgBouncer (sidecar or shared) → PostgreSQL Primary
                                             → PostgreSQL Replica (read-only queries)

PgBouncer Config:
  pool_mode = transaction
  default_pool_size = 20
  max_client_conn = 200
  reserve_pool_size = 5
```

## 6.3 Migration Standards

```
migrations/{service-name}/
├── 001_initial_schema.up.sql
├── 001_initial_schema.down.sql
├── 002_add_indexes.up.sql
├── 002_add_indexes.down.sql
└── ...

Rules:
- Every migration must have both .up.sql and .down.sql
- Migrations are idempotent (use IF NOT EXISTS, IF EXISTS)
- No destructive migrations in production without explicit approval
- All tables include: created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW()
- All tenant-scoped tables include: tenant_id VARCHAR(64) NOT NULL
- All tenant-scoped tables have index on tenant_id
- Use TIMESTAMPTZ (not TIMESTAMP) for all time fields
- Use JSONB (not JSON) for structured data
- Use TEXT (not VARCHAR) unless length constraint is meaningful
```

## 6.4 Standard Table Patterns

```sql
-- Tenant-scoped table template
CREATE TABLE IF NOT EXISTS {entity} (
    id          VARCHAR(26) PRIMARY KEY,     -- UUIDv7 or ULID
    tenant_id   VARCHAR(64) NOT NULL,
    -- ... entity-specific columns ...
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ                  -- Soft delete (nullable)
);

CREATE INDEX IF NOT EXISTS idx_{entity}_tenant_id ON {entity}(tenant_id);
CREATE INDEX IF NOT EXISTS idx_{entity}_created_at ON {entity}(created_at);

-- Auto-update updated_at trigger
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_{entity}_updated_at
    BEFORE UPDATE ON {entity}
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
```

---

# 7. Caching Strategy (Redis)

## 7.1 Key Naming Convention

```
Pattern: {service}:{entity}:{identifier}[:{sub-key}]

Examples:
  auth:session:{jti}                      # JWT session data
  auth:blacklist:{jti}                    # Revoked token
  auth:login_attempts:{email}             # Brute force counter
  auth:api_key:{key_hash}                # API key lookup cache

  config:tenant:{tenant_id}:stt           # STT config for tenant
  config:tenant:{tenant_id}:provider_chain # Provider preference
  config:vocab:{tenant_id}:{vocab_id}     # Vocabulary cache

  billing:quota:{tenant_id}:{resource}:{period}  # Usage counter
  billing:plan:{tenant_id}                        # Plan limits

  storage:quota:{tenant_id}               # Storage quota

  job:state:{job_id}                      # Active job state
  job:queue:{priority}                    # Priority queue (sorted set)
  job:progress:{job_id}                   # Processing progress

  stt:result:{job_id}                     # Cached STT result
  tts:cache:{content_hash}               # Cached TTS audio path

  stream:session:{session_id}             # Active streaming session
  stream:count:{tenant_id}               # Concurrent stream counter

  agent:system_state                      # System state snapshot
  model:endpoint:{model_type}:{version}   # KServe endpoint cache

  transcript:{transcript_id}              # Recently accessed transcript

  langdetect:{audio_fingerprint}          # Language detection cache
  translate:{content_hash}                # Translation cache

  ratelimit:{tenant_id}:{endpoint}        # Rate limiter state
  circuit:{service_name}                  # Circuit breaker state

  flags:{tenant_id}                       # Feature flags
```

## 7.2 TTL Standards

| Category | Default TTL | Reason |
|----------|-------------|--------|
| Session/auth tokens | Token remaining lifetime | Match token expiry |
| Configuration cache | 5 minutes | Balance freshness vs load |
| Rate limiter windows | Window duration (1min/1hr) | Sliding window |
| Job progress | 2 hours | Covers max processing time |
| Quota counters | End of billing period | Reset with period |
| Transcript cache | 1 hour | Recent-access pattern |
| STT/TTS result cache | 24 hours / 7 days | Longer for expensive compute |
| System state snapshot | 10 seconds | Near-real-time for agents |
| Model endpoints | 30 seconds | Fast refresh for health |
| Feature flags | 5 minutes | Admin changes propagate quickly |

## 7.3 Cache Invalidation Strategy

```
Strategy: Write-through + Event-driven invalidation

1. On config update:
   - Config Service writes to PostgreSQL
   - Config Service deletes Redis cache key
   - Config Service publishes `config.updated` Kafka event
   - All consuming services receive event and invalidate their local cache

2. On transcript update:
   - Transcript Service writes to PostgreSQL
   - Transcript Service deletes Redis cache for that transcript
   - Elasticsearch index is updated async

3. On feature flag change:
   - Admin Service writes to PostgreSQL
   - Admin Service deletes Redis `flags:{tenant_id}`
   - Admin Service publishes `config.updated` event
```

---

# 8. Observability Stack

## 8.1 Stack Components

```
┌─────────────────────────────────────────────────────────────────┐
│                    Observability Architecture                     │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  ┌──────────┐   ┌──────────────┐   ┌──────────────────────┐     │
│  │ Services │──►│ OTel Collector│──►│ Jaeger (Traces)       │     │
│  │ (Go apps)│   │ (DaemonSet)  │   └──────────────────────┘     │
│  │          │   │              │                                  │
│  │  zap ────│──►│ Fluentd ─────│──►┌──────────────────────┐     │
│  │  logs    │   │ (DaemonSet)  │   │ Elasticsearch (Logs)  │     │
│  │          │   │              │   │       ↓               │     │
│  │  prom ───│──►│              │   │ Kibana (Log UI)       │     │
│  │  metrics │   │              │   └──────────────────────┘     │
│  └──────────┘   └──────────────┘                                  │
│                                                                   │
│  ┌──────────────┐                  ┌──────────────────────┐     │
│  │ Prometheus   │◄── scrape ──────│ Service /metrics:9090 │     │
│  │ (StatefulSet)│                  └──────────────────────┘     │
│  │      │       │                                                 │
│  │      ▼       │                  ┌──────────────────────┐     │
│  │ Alertmanager │─── alerts ─────►│ PagerDuty / Slack     │     │
│  └──────┬───────┘                  └──────────────────────┘     │
│         │                                                         │
│         ▼                                                         │
│  ┌──────────────┐                                                 │
│  │   Grafana    │◄── dashboards                                   │
│  │  (Web UI)    │                                                 │
│  └──────────────┘                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## 8.2 Logging Standards

```go
// Every log line MUST include:
// - service: service name
// - trace_id: OpenTelemetry trace ID (for correlation)
// - tenant_id: tenant context (when available)

// Log levels:
// DEBUG: Detailed diagnostic (disabled in production)
// INFO:  Normal operations (request served, job completed)
// WARN:  Recoverable anomalies (retry triggered, cache miss)
// ERROR: Failures requiring investigation (provider down, DB error)

// DO NOT LOG:
// - Passwords, API keys, tokens, PII
// - Full request/response bodies (log summary instead)
// - Repetitive per-frame logs in streaming (use sampling)
```

## 8.3 Metrics Standards (RED + USE)

Every service exposes these metrics:

```
# RED Metrics (per endpoint)
{service}_requests_total{method, path, status}
{service}_request_duration_seconds{method, path}
{service}_errors_total{method, error_type}

# USE Metrics (resource utilization)
{service}_active_connections_gauge
{service}_goroutines_gauge
{service}_memory_bytes_gauge

# Business Metrics (service-specific)
stt_inference_duration_seconds{provider, model}
stt_words_transcribed_total{provider, language}
tts_characters_synthesized_total{provider, voice}
jobs_queue_depth_gauge{priority}
gpu_utilization_percent{node, gpu_index}
```

## 8.4 Distributed Tracing Standards

```
Trace Propagation: W3C TraceContext (traceparent header)

Span Naming Convention:
  {service}.{operation}
  
  Examples:
    ingestion.upload_file
    preprocessing.transcode_audio
    stt-batch.whisper_inference
    stt-batch.merge_chunks
    orchestrator.dispatch_step
    agent.plan_pipeline
    agent.route_provider
    billing.check_quota

Required Span Attributes:
  tenant_id, job_id (when applicable), provider (for AI services)

Trace Context Propagation:
  HTTP:   traceparent header (W3C)
  gRPC:   metadata (W3C)
  Kafka:  message headers (traceparent, tracestate)
```

## 8.5 Alerting Rules (Critical P0)

```yaml
# Prometheus alerting rules

groups:
  - name: unifiedvoice-critical
    rules:
      - alert: ServiceDown
        expr: up{job=~"unifiedvoice-.*"} == 0
        for: 1m
        labels: { severity: critical }

      - alert: HighErrorRate
        expr: rate({service}_errors_total[5m]) / rate({service}_requests_total[5m]) > 0.05
        for: 5m
        labels: { severity: critical }

      - alert: HighLatency
        expr: histogram_quantile(0.99, rate({service}_request_duration_seconds_bucket[5m])) > 5
        for: 5m
        labels: { severity: warning }

      - alert: GPUOutOfMemory
        expr: nvidia_gpu_memory_used_bytes / nvidia_gpu_memory_total_bytes > 0.95
        for: 2m
        labels: { severity: critical }

      - alert: KafkaConsumerLag
        expr: kafka_consumer_group_lag > 10000
        for: 10m
        labels: { severity: warning }

      - alert: JobQueueBacklog
        expr: jobs_queue_depth_gauge{priority="critical"} > 100
        for: 5m
        labels: { severity: critical }

      - alert: DiskSpaceLow
        expr: node_filesystem_avail_bytes / node_filesystem_size_bytes < 0.1
        for: 5m
        labels: { severity: critical }

      - alert: PostgreSQLReplicationLag
        expr: pg_replication_lag_seconds > 30
        for: 5m
        labels: { severity: warning }
```

---

# 9. API Gateway Configuration

## 9.1 Technology: Envoy Proxy (via Istio Ingress Gateway)

```yaml
# deploy/istio/gateway.yaml

apiVersion: networking.istio.io/v1beta1
kind: Gateway
metadata:
  name: unifiedvoice-gateway
  namespace: unifiedvoice
spec:
  selector:
    istio: ingressgateway
  servers:
    - port:
        number: 443
        name: https
        protocol: HTTPS
      tls:
        mode: SIMPLE
        credentialName: unifiedvoice-tls-cert
      hosts:
        - "api.unifiedvoice.local"
    - port:
        number: 443
        name: wss
        protocol: HTTPS
      tls:
        mode: SIMPLE
        credentialName: unifiedvoice-tls-cert
      hosts:
        - "stream.unifiedvoice.local"
```

## 9.2 Route Configuration

```yaml
# deploy/istio/virtual-services/api-routes.yaml

apiVersion: networking.istio.io/v1beta1
kind: VirtualService
metadata:
  name: unifiedvoice-api
spec:
  hosts:
    - "api.unifiedvoice.local"
  gateways:
    - unifiedvoice-gateway
  http:
    # Auth routes (no JWT required)
    - match:
        - uri: { prefix: "/v1/auth/" }
      route:
        - destination:
            host: auth.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # Audio upload
    - match:
        - uri: { prefix: "/v1/audio/" }
      route:
        - destination:
            host: ingestion.unifiedvoice.svc.cluster.local
            port: { number: 8080 }
      timeout: 300s    # 5min for large uploads

    # Job status
    - match:
        - uri: { prefix: "/v1/jobs/" }
      route:
        - destination:
            host: orchestrator.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # Transcripts
    - match:
        - uri: { prefix: "/v1/transcripts" }
      route:
        - destination:
            host: transcript.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # TTS
    - match:
        - uri: { prefix: "/v1/tts/" }
      route:
        - destination:
            host: tts.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # Config
    - match:
        - uri: { prefix: "/v1/vocabularies" }
        - uri: { prefix: "/v1/glossaries" }
        - uri: { prefix: "/v1/config/" }
      route:
        - destination:
            host: vocab-config.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # Billing
    - match:
        - uri: { prefix: "/v1/billing/" }
      route:
        - destination:
            host: billing.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # Webhooks
    - match:
        - uri: { prefix: "/v1/webhooks" }
        - uri: { prefix: "/v1/notifications" }
      route:
        - destination:
            host: notification.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # Analytics
    - match:
        - uri: { prefix: "/v1/analytics/" }
      route:
        - destination:
            host: analytics.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # Admin routes (admin role required)
    - match:
        - uri: { prefix: "/v1/admin/" }
      route:
        - destination:
            host: admin.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # API Keys
    - match:
        - uri: { prefix: "/v1/api-keys" }
      route:
        - destination:
            host: auth.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # User profile
    - match:
        - uri: { prefix: "/v1/users/" }
      route:
        - destination:
            host: auth.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

    # Health
    - match:
        - uri: { exact: "/healthz" }
      route:
        - destination:
            host: admin.unifiedvoice.svc.cluster.local
            port: { number: 8080 }

---
# WebSocket routes
apiVersion: networking.istio.io/v1beta1
kind: VirtualService
metadata:
  name: unifiedvoice-streaming
spec:
  hosts:
    - "stream.unifiedvoice.local"
  gateways:
    - unifiedvoice-gateway
  http:
    - match:
        - uri: { prefix: "/v1/stream/stt" }
      route:
        - destination:
            host: stt-streaming.unifiedvoice.svc.cluster.local
            port: { number: 8080 }
      timeout: 14400s  # 4 hours max stream
```

## 9.3 Rate Limiting

```yaml
# Istio EnvoyFilter for rate limiting (backed by Redis)

Rate Limits (per tenant):
  /v1/audio/upload:        60 requests/minute
  /v1/tts/synthesize:      120 requests/minute
  /v1/transcripts:         300 requests/minute
  /v1/stream/stt:          10 concurrent connections
  /v1/auth/login:          10 requests/minute (brute force)
  /v1/billing/*:           60 requests/minute
  Default:                 600 requests/minute
```

---

# 10. Service Mesh & Networking

## 10.1 Istio Service Mesh

```yaml
# All services run with Istio sidecar injection
apiVersion: security.istio.io/v1beta1
kind: PeerAuthentication
metadata:
  name: default
  namespace: unifiedvoice
spec:
  mtls:
    mode: STRICT    # All inter-service communication is mTLS
```

## 10.2 Network Policies

```yaml
# Each service has explicit network policies.
# Example: STT Batch can only reach KServe, MinIO, Kafka, Redis, and Config Service.

apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: stt-batch-policy
  namespace: unifiedvoice
spec:
  podSelector:
    matchLabels:
      app: stt-batch
  policyTypes: [Ingress, Egress]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: orchestrator
      ports:
        - port: 50051
  egress:
    - to:
        - podSelector: { matchLabels: { app: kserve-whisper } }
        - podSelector: { matchLabels: { app: minio } }
        - podSelector: { matchLabels: { app: kafka } }
        - podSelector: { matchLabels: { app: redis } }
        - podSelector: { matchLabels: { app: vocab-config } }
        - podSelector: { matchLabels: { app: langdetect } }
        - podSelector: { matchLabels: { app: agent-orchestrator } }
    - to:  # External API access (when provider mode is API)
        - ipBlock:
            cidr: 0.0.0.0/0
      ports:
        - port: 443
```

## 10.3 Namespace Layout

```
Kubernetes Namespaces:
  unifiedvoice          # All application services
  unifiedvoice-infra    # PostgreSQL, Redis, Kafka, MinIO, Elasticsearch
  unifiedvoice-ml       # Kubeflow, KServe InferenceServices, GPU workloads
  unifiedvoice-monitor  # Prometheus, Grafana, Jaeger, Fluentd, Kibana
  istio-system          # Istio control plane
```

---

# 11. AI/ML Infrastructure (Kubeflow/KServe)

## 11.1 KServe InferenceService Definitions

```yaml
# deploy/kubeflow/inference-services/whisper-large-v3.yaml

apiVersion: serving.kserve.io/v1beta1
kind: InferenceService
metadata:
  name: whisper-large-v3
  namespace: unifiedvoice-ml
spec:
  predictor:
    model:
      modelFormat:
        name: pytorch
      storageUri: "s3://models/whisper/large-v3/v1.0"
      resources:
        requests:
          nvidia.com/gpu: "1"
          memory: "16Gi"
          cpu: "4"
        limits:
          nvidia.com/gpu: "1"
          memory: "20Gi"
          cpu: "8"
      runtimeVersion: "latest"
    minReplicas: 1
    maxReplicas: 8
    scaleTarget: 5          # Target concurrent requests per pod
    scaleMetric: concurrency
    containerConcurrency: 1  # 1 inference at a time per GPU

---
# deploy/kubeflow/inference-services/custom-llm.yaml

apiVersion: serving.kserve.io/v1beta1
kind: InferenceService
metadata:
  name: custom-llm
  namespace: unifiedvoice-ml
spec:
  predictor:
    model:
      modelFormat:
        name: pytorch
      storageUri: "s3://models/custom-llm/v1.0"
      resources:
        requests:
          nvidia.com/gpu: "2"     # Multi-GPU for large models
          memory: "80Gi"
          cpu: "8"
        limits:
          nvidia.com/gpu: "2"
          memory: "96Gi"
          cpu: "16"
    minReplicas: 1
    maxReplicas: 4
    scaleTarget: 3
    containerConcurrency: 1
```

## 11.2 Go ↔ KServe Communication

```go
// Go services call KServe via gRPC V2 Inference Protocol

// pkg/kserve/client.go

package kserve

import (
    pb "github.com/kserve/kserve/pkg/apis/serving/v1beta1/grpc"
)

type InferenceClient struct {
    conn   *grpc.ClientConn
    client pb.GRPCInferenceServiceClient
}

func NewInferenceClient(endpoint string) (*InferenceClient, error) { ... }

// Infer sends an inference request to a KServe model.
func (c *InferenceClient) Infer(ctx context.Context, modelName string, inputs []*pb.ModelInferRequest_InferInputTensor) (*pb.ModelInferResponse, error) { ... }

// InferAudio sends preprocessed audio bytes to Whisper for transcription.
func (c *InferenceClient) InferAudio(ctx context.Context, audioBytes []byte, language string) (*WhisperResult, error) { ... }

// InferText sends text to LLM for enrichment (summarization, entity extraction, etc.).
func (c *InferenceClient) InferText(ctx context.Context, prompt string, maxTokens int) (*LLMResult, error) { ... }
```

## 11.3 GPU Node Pool Configuration

```yaml
# Kubernetes GPU node configuration

apiVersion: v1
kind: Node
metadata:
  labels:
    node.kubernetes.io/gpu: "true"
    nvidia.com/gpu.product: "NVIDIA-A100-SXM4-80GB"
    unifiedvoice/gpu-pool: "inference"

---
# GPU resource quota per namespace
apiVersion: v1
kind: ResourceQuota
metadata:
  name: gpu-quota
  namespace: unifiedvoice-ml
spec:
  hard:
    requests.nvidia.com/gpu: "16"     # Total GPUs for ML namespace
    limits.nvidia.com/gpu: "16"

---
# Priority classes for GPU scheduling
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: gpu-critical
value: 1000000
description: "Critical GPU workloads (STT batch, LLM inference)"

apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: gpu-normal
value: 500000
description: "Normal GPU workloads (TTS, diarization)"

apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: gpu-low
value: 100000
description: "Low-priority GPU (training, experiments)"
```

---

# 12. AI Agentic Framework

## 12.1 Agent Architecture (Go Implementation)

```go
// services/agent-orchestrator/internal/agent/framework.go

package agent

// Agent represents an autonomous AI agent that follows the ReAct pattern.
type Agent struct {
    name        string
    llmClient   *kserve.InferenceClient  // Custom LLM via KServe
    tools       *ToolRegistry
    maxSteps    int                       // Max reasoning steps (default: 10)
    tracer      trace.Tracer
    logger      *zap.Logger
}

// Tool represents a callable capability registered by a microservice.
type Tool struct {
    Name        string                `json:"name"`
    Description string                `json:"description"`
    InputSchema json.RawMessage       `json:"input_schema"`
    Execute     func(ctx context.Context, input json.RawMessage) (json.RawMessage, error)
}

// ToolRegistry holds all available tools across services.
type ToolRegistry struct {
    tools map[string]*Tool
    mu    sync.RWMutex
}

// AgentStep represents one iteration of the ReAct loop.
type AgentStep struct {
    StepNumber  int             `json:"step"`
    Observation string          `json:"observation"`    // What the agent sees
    Reasoning   string          `json:"reasoning"`      // Agent's thought process
    Action      string          `json:"action"`         // Tool to call (or "finish")
    ActionInput json.RawMessage `json:"action_input"`   // Tool input
    Result      json.RawMessage `json:"result"`         // Tool output
}

// DecisionTrace captures the full agent execution for auditing.
type DecisionTrace struct {
    AgentName   string        `json:"agent"`
    JobID       string        `json:"job_id"`
    TenantID    string        `json:"tenant_id"`
    Steps       []AgentStep   `json:"steps"`
    FinalAnswer json.RawMessage `json:"final_answer"`
    Confidence  float64       `json:"confidence"`
    DurationMs  int64         `json:"duration_ms"`
    Timestamp   time.Time     `json:"timestamp"`
}

// Run executes the ReAct loop until the agent decides to finish or maxSteps is reached.
func (a *Agent) Run(ctx context.Context, input AgentInput) (*AgentOutput, error) {
    // 1. Build system prompt with available tools
    // 2. Loop:
    //    a. Send observation to LLM → get reasoning + action
    //    b. If action == "finish" → return final answer
    //    c. Execute tool → get result
    //    d. Add result as new observation
    //    e. Repeat
    // 3. Log full DecisionTrace to Elasticsearch
    ...
}
```

## 12.2 Registered Tools (per Agent)

```
Planning Agent Tools:
  - get_audio_metadata(job_id) → {duration, codec, sample_rate, file_size}
  - get_tenant_config(tenant_id) → {stt_config, pipeline_config, provider_prefs}
  - get_system_state() → {gpu_util, queue_depths, active_jobs}
  - get_model_catalog() → [{model, status, gpu_mem, latency_p99}]

Routing Agent Tools:
  - get_gpu_availability() → {nodes: [{id, free_gpus, queue_depth}]}
  - get_provider_health() → {openai: UP, google: UP, local: DEGRADED}
  - get_provider_costs(provider, minutes) → {estimated_cost}
  - get_queue_depth(service) → {depth, estimated_wait_seconds}
  - get_tenant_budget(tenant_id) → {remaining_budget, period_end}

Recovery Agent Tools:
  - get_job_error(job_id) → {step, error_code, error_message, stack_trace}
  - get_job_history(job_id) → {attempts: [{provider, error, timestamp}]}
  - retry_job(job_id, {provider, model, chunk_size}) → {new_attempt_id}
  - skip_step(job_id, step) → {updated_pipeline}
  - escalate(job_id, reason) → {escalation_id}

Quality Agent Tools:
  - get_transcript_confidence(job_id) → {avg_confidence, low_segments: [...]}
  - reprocess_segments(job_id, segment_ids, {model, provider}) → {reprocess_job_id}
  - compare_transcripts(job_id_a, job_id_b) → {diff, wer}

Cost Optimization Agent Tools:
  - get_usage_summary(tenant_id, period) → {stt_minutes, cost, by_provider}
  - get_provider_pricing() → {openai: $/min, google: $/min, local: $/gpu-hour}
  - update_routing_preference(tenant_id, {preferred_provider, budget_limit}) → {updated}
```

## 12.3 Agent LLM Prompt Structure

```
System Prompt (Planning Agent example):

You are a Planning Agent for UnifiedVoice, an enterprise speech-to-text platform.
Your job is to analyze incoming audio processing jobs and determine the optimal 
pipeline configuration.

Available tools:
{tool_descriptions}

You must respond in this exact format:
Observation: <what you currently know>
Reasoning: <your analysis>
Action: <tool_name OR finish>
Action Input: <JSON input for the tool>

When you have enough information, respond with:
Action: finish
Action Input: {"pipeline": [...], "provider": "...", "model": "...", "confidence": 0.95}

Guidelines:
- For audio < 1 minute, prefer local Whisper (avoid API overhead)
- For audio > 30 minutes, check GPU availability before committing to local
- If GPU utilization > 80%, consider routing to API provider
- Always check tenant's provider preference before overriding
- If confidence < 0.7, escalate to human review
```

---

# 13. On-Premise Infrastructure Layout

## 13.1 Hardware Topology

```
┌─────────────────────────────────────────────────────────┐
│                  On-Premise Data Center                   │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  ┌─────────────── Control Plane Nodes ──────────────┐   │
│  │  Node 1: K8s Master + etcd                        │   │
│  │  Node 2: K8s Master + etcd                        │   │
│  │  Node 3: K8s Master + etcd                        │   │
│  └──────────────────────────────────────────────────┘   │
│                                                           │
│  ┌─────────────── CPU Worker Nodes ─────────────────┐   │
│  │  Nodes 4-9: 64 CPU cores, 256GB RAM each         │   │
│  │  Runs: All non-GPU services, PostgreSQL,          │   │
│  │        Redis, Kafka, Elasticsearch, MinIO         │   │
│  └──────────────────────────────────────────────────┘   │
│                                                           │
│  ┌─────────────── GPU Worker Nodes ─────────────────┐   │
│  │  Nodes 10-13: 32 CPU cores, 256GB RAM,           │   │
│  │               4x NVIDIA A100 80GB each            │   │
│  │  Runs: KServe (Whisper, LLM, TTS, Diarization)   │   │
│  │  Total: 16 GPUs                                    │   │
│  └──────────────────────────────────────────────────┘   │
│                                                           │
│  ┌─────────────── Storage ──────────────────────────┐   │
│  │  MinIO Cluster: 4 nodes, 100TB usable             │   │
│  │  Erasure coding: EC:4 (4 data + 4 parity)        │   │
│  └──────────────────────────────────────────────────┘   │
│                                                           │
│  ┌─────────────── Network ──────────────────────────┐   │
│  │  10Gbps inter-node fabric                         │   │
│  │  Load Balancer: MetalLB (bare-metal LB for K8s)   │   │
│  │  DNS: CoreDNS (internal) + customer DNS (external)│   │
│  └──────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

## 13.2 Hardware Requirements

### Tier 1 — Minimum (Dev / Pilot, ~5 tenants)

| Component | Nodes | CPU/Node | RAM/Node | GPU/Node | Storage/Node |
|-----------|-------|----------|----------|----------|--------------|
| K8s Combined (control + worker) | 3 | 8 cores | 32GB | — | 500GB SSD |
| GPU Worker | 1 | 16 cores | 64GB | 1x A100 40GB | 500GB SSD |

**Total: 4 nodes, 1 GPU.** The 3 combined nodes run the K8s control plane alongside microservices, Kafka, PostgreSQL, and Redis. MinIO runs as pods on these nodes using local PersistentVolumes (no dedicated storage servers). Whisper + LLM share a single GPU via KServe time-sharing. Suitable for development, internal pilot, or low-volume production.

### Tier 2 — Recommended Production (~50 tenants)

| Component | Nodes | CPU/Node | RAM/Node | GPU/Node | Storage/Node |
|-----------|-------|----------|----------|----------|--------------|
| K8s Control Plane | 3 | 8 cores | 32GB | — | 200GB SSD |
| CPU Workers | 4 | 32 cores | 128GB | — | 1TB SSD |
| GPU Workers | 2 | 16 cores | 128GB | 2x A100 40GB | 500GB SSD |
| MinIO Storage | 2 | 8 cores | 32GB | — | 8TB HDD |

**Total: 11 nodes, 4 GPUs.** Dedicated GPU allocation per model family (Whisper, LLM, TTS, diarization). MinIO on 2 dedicated nodes with erasure coding. Supports concurrent batch + streaming workloads with headroom for spikes.

### Tier 3 — Scale-Out (High Volume, 200+ tenants)

| Component | Nodes | CPU/Node | RAM/Node | GPU/Node | Storage/Node |
|-----------|-------|----------|----------|----------|--------------|
| K8s Control Plane | 3 | 8 cores | 32GB | — | 200GB SSD |
| CPU Workers | 8 | 32 cores | 128GB | — | 1TB SSD |
| GPU Workers | 4 | 16 cores | 128GB | 4x A100 80GB | 1TB SSD |
| MinIO Storage | 4 | 8 cores | 64GB | — | 25TB HDD |

**Total: 19 nodes, 16 GPUs.** Full GPU topology from Phase 5 HLD. Multiple Whisper replicas, LLM with tensor parallelism across GPUs, independent TTS and diarization pools. MinIO erasure coding across 4 nodes for durability.

### Scaling Guidance

- **Tier 1 → Tier 2:** Separate control plane from workers, add GPU workers (GPU is the bottleneck), add dedicated MinIO nodes.
- **Tier 2 → Tier 3:** Scale GPU workers and upgrade to A100 80GB for LLM tensor parallelism; add MinIO nodes for storage capacity.
- All tiers use the same software configuration — scaling is purely additive (add nodes, adjust KServe replica counts and HPA thresholds).

---

# 14. Secrets Management

## 14.1 HashiCorp Vault Integration

```go
// pkg/config/vault.go

package config

// VaultConfig for connecting to on-prem Vault instance.
type VaultConfig struct {
    Address    string // https://vault.unifiedvoice.local:8200
    AuthMethod string // "kubernetes" (uses K8s service account)
    Role       string // per-service role
    SecretPath string // secret/data/unifiedvoice/{service}
}

// Secrets loaded from Vault:
//   - PostgreSQL credentials
//   - Redis password
//   - MinIO access/secret keys
//   - Kafka SASL credentials (if enabled)
//   - JWT signing private key (RSA)
//   - External API keys (OpenAI, Google, Azure)
//   - Stripe API key
//   - SMTP credentials
//   - Webhook signing secrets

// LoadSecrets retrieves secrets from Vault and merges into Viper config.
func LoadSecrets(cfg VaultConfig) error { ... }
```

## 14.2 Secret Rotation

```
Strategy: Vault dynamic secrets + lease renewal

- PostgreSQL: Vault generates short-lived credentials (1-hour TTL), auto-renewed
- API keys (external): Stored as KV v2 secrets, rotated manually via admin UI
- JWT signing key: RSA key pair rotated quarterly, old keys kept for validation during overlap
- Webhook secrets: Per-tenant, rotated on demand via API
```

---

# 15. CI/CD Pipeline

## 15.1 Pipeline Stages

```yaml
# .gitlab-ci.yml (or equivalent)

stages:
  - lint
  - test
  - build
  - security-scan
  - push
  - deploy

lint:
  stage: lint
  script:
    - buf lint proto/
    - buf breaking proto/ --against .git#branch=main
    - golangci-lint run ./...

test:
  stage: test
  script:
    - go test ./pkg/... -race -cover -coverprofile=coverage.txt
    - go test ./services/*/... -race -cover -short
  artifacts:
    reports:
      coverage_report: coverage.txt

integration-test:
  stage: test
  services:
    - postgres:16
    - redis:7
    - bitnami/kafka:latest
    - minio/minio:latest
  script:
    - go test ./services/*/... -race -tags=integration

build:
  stage: build
  parallel:
    matrix:
      - SERVICE: [ingestion, preprocessing, stt-batch, stt-streaming, tts, ...]
  script:
    - cd services/$SERVICE
    - docker build -t harbor.internal/unifiedvoice/$SERVICE:$CI_COMMIT_SHA .

security-scan:
  stage: security-scan
  script:
    - trivy image harbor.internal/unifiedvoice/$SERVICE:$CI_COMMIT_SHA

push:
  stage: push
  script:
    - docker push harbor.internal/unifiedvoice/$SERVICE:$CI_COMMIT_SHA
    - docker tag ... :latest && docker push ... :latest

deploy-staging:
  stage: deploy
  environment: staging
  script:
    - helm upgrade --install unifiedvoice deploy/helm/charts/unifiedvoice
        --namespace unifiedvoice
        --values deploy/helm/values/values-staging.yaml
        --set image.tag=$CI_COMMIT_SHA
  when: manual

deploy-production:
  stage: deploy
  environment: production
  script:
    - helm upgrade --install unifiedvoice deploy/helm/charts/unifiedvoice
        --namespace unifiedvoice
        --values deploy/helm/values/values-production.yaml
        --set image.tag=$CI_COMMIT_SHA
  when: manual
  only:
    - main
```

## 15.2 Go Build Standards

```dockerfile
# Standard multi-stage Dockerfile for all Go services

FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
    -o /app ./cmd/server/

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app /app
EXPOSE 8080 50051 9090
ENTRYPOINT ["/app"]
```

---

# 16. Error Handling & Resilience Patterns

## 16.1 Circuit Breaker (per external dependency)

```go
// Applied to: External API calls, KServe inference, inter-service gRPC

import "github.com/sony/gobreaker"

cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
    Name:        "openai-stt",
    MaxRequests: 5,              // Requests allowed in half-open state
    Interval:    60 * time.Second, // Interval to clear counts in closed state
    Timeout:     30 * time.Second, // Time to wait before half-open
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
        return counts.Requests >= 10 && failureRatio >= 0.5
    },
    OnStateChange: func(name string, from, to gobreaker.State) {
        observability.Logger().Warn("circuit breaker state change",
            zap.String("breaker", name),
            zap.String("from", from.String()),
            zap.String("to", to.String()),
        )
    },
})
```

## 16.2 Retry Policy

```go
// pkg/retry/retry.go

type Config struct {
    MaxRetries     int           // default: 3
    InitialBackoff time.Duration // default: 100ms
    MaxBackoff     time.Duration // default: 30s
    Multiplier     float64       // default: 2.0
    Jitter         bool          // default: true
    RetryableCheck func(error) bool // which errors to retry
}

func Do(ctx context.Context, cfg Config, fn func() error) error { ... }

// Standard retryable errors:
// - Network timeouts
// - gRPC Unavailable / ResourceExhausted
// - HTTP 429, 500, 502, 503, 504
// - Kafka produce failures
// NOT retryable:
// - HTTP 400, 401, 403, 404
// - gRPC InvalidArgument, NotFound, PermissionDenied
// - Business logic errors
```

## 16.3 Graceful Shutdown

```go
// Every service main.go follows this pattern:

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Trap SIGTERM/SIGINT
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

    // Start servers
    g, ctx := errgroup.WithContext(ctx)
    g.Go(func() error { return grpcServer.Serve(lis) })
    g.Go(func() error { return httpServer.ListenAndServe() })
    g.Go(func() error { return kafkaConsumer.Run(ctx) })

    // Wait for shutdown signal
    <-sigCh
    logger.Info("shutdown signal received, draining...")

    // Grace period: 30 seconds
    shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer shutdownCancel()

    // Stop accepting new requests
    grpcServer.GracefulStop()
    httpServer.Shutdown(shutdownCtx)
    cancel() // Cancel consumer context

    // Wait for in-flight work to complete
    g.Wait()

    // Flush traces, metrics, logs
    observability.Shutdown(shutdownCtx)
    logger.Info("shutdown complete")
}
```

---

# 17. Multi-Tenancy Implementation

## 17.1 Tenant Isolation Model

```
Level: Application-layer isolation (shared infrastructure, logical separation)

┌─────────────────────────────────────────┐
│          Shared Kubernetes Cluster        │
│  ┌─────────────────────────────────────┐ │
│  │       Shared PostgreSQL Cluster      │ │
│  │  ┌──────────┐  ┌──────────────────┐ │ │
│  │  │ Tenant A │  │ Tenant B         │ │ │
│  │  │ (rows)   │  │ (rows)           │ │ │
│  │  └──────────┘  └──────────────────┘ │ │
│  └─────────────────────────────────────┘ │
│  ┌─────────────────────────────────────┐ │
│  │         Shared MinIO Cluster         │ │
│  │  ┌──────────┐  ┌──────────────────┐ │ │
│  │  │/tenant_a/│  │/tenant_b/        │ │ │
│  │  └──────────┘  └──────────────────┘ │ │
│  └─────────────────────────────────────┘ │
└─────────────────────────────────────────┘

Isolation enforced at:
  1. API Gateway: JWT contains tenant_id, injected into every request
  2. Application layer: Every query includes WHERE tenant_id = ?
  3. Storage layer: Bucket paths prefixed with tenant_id
  4. Kafka: tenant_id in every message header
  5. Redis: tenant_id in every cache key
  6. Elasticsearch: tenant_id field in every document, filtered on every query
```

## 17.2 Tenant Context Propagation

```
Client Request → Gateway (extract tenant_id from JWT)
  → gRPC metadata: x-tenant-id
    → Service A reads tenant_id from metadata
      → DB query: WHERE tenant_id = $1
      → MinIO path: /{tenant_id}/...
      → Redis key: {service}:{entity}:{tenant_id}:...
      → Kafka message header: tenant_id
        → Service B reads tenant_id from Kafka header
          → Same isolation pattern
```

---

# 18. Configuration Management

## 18.1 Configuration Hierarchy

```
Priority (highest to lowest):
  1. Environment variables (12-factor app)
  2. Vault secrets (injected at startup)
  3. Helm values (per-environment)
  4. Default config (embedded in binary)

Config loaded via Viper in this order.
```

## 18.2 Standard Environment Variables

```bash
# Every service reads these:
UV_SERVICE_NAME=stt-batch
UV_ENVIRONMENT=production          # dev, staging, production
UV_LOG_LEVEL=info

# Database
UV_DB_HOST=postgres.unifiedvoice-infra.svc.cluster.local
UV_DB_PORT=5432
UV_DB_NAME=unifiedvoice_stt
UV_DB_USER=stt_batch               # from Vault
UV_DB_PASSWORD=xxx                 # from Vault
UV_DB_MAX_CONNS=20

# Redis
UV_REDIS_ADDRS=redis-0:26379,redis-1:26379,redis-2:26379
UV_REDIS_MASTER=mymaster
UV_REDIS_PASSWORD=xxx              # from Vault

# Kafka
UV_KAFKA_BROKERS=kafka-0:9092,kafka-1:9092,kafka-2:9092

# MinIO
UV_MINIO_ENDPOINT=minio.unifiedvoice-infra.svc.cluster.local:9000
UV_MINIO_ACCESS_KEY=xxx            # from Vault
UV_MINIO_SECRET_KEY=xxx            # from Vault

# Observability
UV_OTEL_ENDPOINT=otel-collector.unifiedvoice-monitor.svc.cluster.local:4317

# Vault
UV_VAULT_ADDR=https://vault.unifiedvoice-infra.svc.cluster.local:8200
UV_VAULT_ROLE=stt-batch

# gRPC Ports
UV_GRPC_PORT=50051
UV_HTTP_PORT=8080
UV_METRICS_PORT=9090
```

## 18.3 Service Startup Sequence

```
1. Load config from Viper (env vars + defaults)
2. Connect to Vault → load secrets → merge into config
3. Initialize observability (logger, tracer, metrics)
4. Connect to PostgreSQL (with retry)
5. Run pending database migrations
6. Connect to Redis (with retry)
7. Connect to Kafka (with retry)
8. Connect to MinIO (with retry)
9. Register health checks
10. Start gRPC server
11. Start HTTP server
12. Start Kafka consumer(s)
13. Log "service ready" + listen for SIGTERM
```

---

**This completes Phase 4.** All cross-cutting architecture is defined with Go-specific implementations, shared library contracts, infrastructure layout, and operational standards.

Awaiting your review before proceeding to **Phase 5 (High-Level Design)**.
