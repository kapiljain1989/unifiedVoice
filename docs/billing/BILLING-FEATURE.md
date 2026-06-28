# Billing & Usage Service — Feature Documentation

> Service: `billing` | Port: 8092 | Database: `unifiedvoice_billing`

## Overview

The Billing service tracks per-tenant resource consumption, enforces quota limits based on plan tiers, and provides usage analytics APIs. It integrates with the existing pipeline via Kafka events and provides a quota-check endpoint consumed by the Ingestion service to gate uploads.

## Architecture

```
┌──────────────┐     Kafka: jobs.lifecycle     ┌──────────────┐
│  Orchestrator │ ─────────────────────────────►│   Billing    │
│  (lifecycle)  │                               │   Consumer   │
└──────────────┘                               └──────┬───────┘
                                                       │
                                                       ▼
                                               ┌──────────────┐
                                               │  Billing Svc  │
                                               │  (service)    │
                                               └──────┬───────┘
                                                       │
                              ┌─────────────────────────┼────────────────────────┐
                              │                         │                        │
                              ▼                         ▼                        ▼
                    ┌─────────────────┐    ┌──────────────────┐    ┌──────────────────┐
                    │  usage_events   │    │ usage_summaries  │    │    Kafka:        │
                    │  (raw records)  │    │ (aggregated)     │    │  billing.alerts  │
                    └─────────────────┘    └──────────────────┘    └──────────────────┘

┌──────────────┐    POST /internal/v1/billing/check-quota    ┌──────────────┐
│  Ingestion   │ ──────────────────────────────────────────►│   Billing    │
│  (upload)    │◄───── { allowed: true/false } ─────────────│   HTTP       │
└──────────────┘                                            └──────────────┘
```

## Features

### 1. Automatic Usage Recording

When a transcription job completes, the Billing service automatically records the STT minutes consumed.

**How it works:**
- The Billing Kafka consumer subscribes to `jobs.lifecycle` with consumer group `billing-lifecycle` (separate from notification and ingestion groups)
- Only `completed` status events are processed
- Uses `AudioDurationMs` (actual audio length from STT) when available, falls back to `TotalDurationMs` (wall-clock pipeline time) for backward compatibility
- Duration is converted to minutes: `ceil(durationMs / 60000 * 100) / 100` (minimum 0.01 minutes)
- A `usage_event` record is inserted for audit trail
- Monthly and daily `usage_summaries` are upserted (atomic increment via `ON CONFLICT DO UPDATE`)

### 2. Plan Tiers

Three predefined plan tiers are seeded in the `plans` table on first migration:

| Plan | STT Minutes | Storage | API Calls | Streaming Minutes | Monthly Price |
|------|-------------|---------|-----------|-------------------|---------------|
| **Free** | 60 min/mo | 5 GB | 1,000/mo | 10 min/mo | $0 |
| **Pro** | 6,000 min/mo | 50 GB | 100,000/mo | 600 min/mo | $49 |
| **Enterprise** | 100,000 min/mo | 1 TB | 10M/mo | 10,000 min/mo | $499 |

Plan limits are stored as JSONB in the `plans` table, making it easy to add new resource types without schema changes.

### 3. Auto-Provisioning

New tenants are automatically assigned the **Free** plan when they first interact with any billing endpoint. The `EnsureSubscription` method checks for an existing `tenant_subscription` and creates one with `plan_id=free` and `status=active` if none exists.

### 4. Quota Enforcement (Fail-Open)

The Ingestion service checks quota before accepting file uploads:

1. Ingestion calls `POST /internal/v1/billing/check-quota` with the tenant ID
2. Billing checks current monthly usage against plan limits
3. If `used + requested_amount > limit`, returns `allowed: false`
4. Ingestion rejects the upload with HTTP 429 `QUOTA_EXCEEDED`

**Fail-open design:** If the Billing service is unreachable or returns an error, the Ingestion service logs a warning and **allows the upload to proceed**. This prevents billing downtime from blocking the core transcription pipeline.

### 5. Threshold Alerts

When usage crosses 80%, 90%, or 100% of a plan limit, a `QuotaAlert` JSON message is published to the `billing.alerts` Kafka topic. Only the highest matching threshold is published per usage event (to avoid duplicate alerts).

### 6. Usage Analytics APIs

Four REST endpoints provide tenant-facing usage visibility:

- **Usage summary** — aggregated usage by resource for a given month
- **Daily usage** — day-by-day breakdown for a specific resource and date range
- **Plan details** — current plan name, limits, pricing, and subscription status
- **Quota status** — per-resource used/limit/remaining/percentage

## Database Schema

### Tables

| Table | Purpose | Primary Key |
|-------|---------|-------------|
| `usage_events` | Raw usage records (audit trail) | `event_id` |
| `usage_summaries` | Pre-aggregated totals by period | `(tenant_id, resource, period)` |
| `plans` | Plan tier definitions | `plan_id` |
| `tenant_subscriptions` | Tenant-to-plan mapping | `tenant_id` |

### Key Design Decisions

- **`usage_events` is partitioned** by `created_at` (range partitioning with DEFAULT partition) for future partition management
- **`usage_summaries` uses composite PK** `(tenant_id, resource, period)` where period is either `YYYY-MM` (monthly) or `YYYY-MM-DD` (daily)
- **Atomic aggregation** via `ON CONFLICT DO UPDATE SET total = total + $quantity, count = count + 1`
- **Plan limits stored as JSONB** for flexibility in adding resource types

### Indexes

- `idx_usage_events_tenant` — tenant_id
- `idx_usage_events_tenant_resource_created` — (tenant_id, resource, created_at)
- `idx_usage_events_job` — job_id
- `idx_tenant_subscriptions_plan` — plan_id

## Resource Types

| Resource | Key | Unit | Tracked By |
|----------|-----|------|------------|
| STT Minutes | `stt_minutes` | Minutes (float64) | Kafka lifecycle events |
| Storage | `storage_bytes` | Bytes (float64) | Future: storage service integration |
| API Calls | `api_calls` | Count (float64) | Future: API gateway metrics |
| Streaming Minutes | `streaming_minutes` | Minutes (float64) | Future: streaming-stt integration |

Currently, only `stt_minutes` is automatically tracked via the Kafka consumer. Other resource types are defined and enforced but require additional service integrations to record usage.

## Integration Points

| Service | Integration | Direction |
|---------|-------------|-----------|
| Orchestrator | `jobs.lifecycle` Kafka topic | Orchestrator publishes, Billing consumes |
| Ingestion | `POST /internal/v1/billing/check-quota` | Ingestion calls Billing HTTP |
| (Future) Notification | `billing.alerts` Kafka topic | Billing publishes quota alerts |

## Configuration

```yaml
server:
  port: 8092

database:
  host: postgres
  port: 5432
  database: unifiedvoice_billing

kafka_consumer:
  brokers:
    - kafka:9092
  lifecycle_topic: jobs.lifecycle
  group_id: billing-lifecycle

kafka_producer:
  brokers:
    - kafka:9092
  topic: billing.alerts

auth:
  jwt_public_key_path: /keys/jwt-public.pem
```

## E2E Tests

| Test | Validates |
|------|-----------|
| `TestBillingHealthCheck` | Service liveness (`/healthz`) |
| `TestBillingGetPlan` | Auto-provisioned free plan for new tenant |
| `TestBillingGetUsage` | Empty usage for new tenant |
| `TestBillingGetQuota` | Full quota remaining for new tenant |
| `TestBillingQuotaCheck` | Quota check returns full remaining quota |
| `TestBillingUsageTracking` | Upload audio, pipeline completes, usage appears in billing API |
