# Billing & Usage API Reference

> Service: Billing | Port: 8092 | Base path: `/v1/billing`

All endpoints under `/v1/billing/*` require a valid Bearer JWT token in the `Authorization` header. The internal quota-check endpoint (`/internal/v1/billing/check-quota`) is unauthenticated and intended for cluster-internal use only.

---

## Endpoints

### GET /v1/billing/usage

Returns aggregated usage for the authenticated tenant.

**Query Parameters**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `period` | string | `current` | `current` (this month), `previous` (last month), or `YYYY-MM` |

**Response** `200 OK`

```json
{
  "data": {
    "tenant_id": "tenant_2f80b3ad-5c58-40c5-9",
    "period": "2026-06",
    "usage": {
      "stt_minutes": 42.35,
      "storage_bytes": 0,
      "api_calls": 0,
      "streaming_minutes": 0
    },
    "plan_id": "free"
  },
  "meta": { "request_id": "req_...", "timestamp": "2026-06-27T12:00:00Z" }
}
```

---

### GET /v1/billing/usage/daily

Returns daily usage breakdown for a specific resource.

**Query Parameters**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `resource` | string | No | Resource type. Default: `stt_minutes`. Options: `stt_minutes`, `storage_bytes`, `api_calls`, `streaming_minutes` |
| `from` | string | No | Start date `YYYY-MM-DD` |
| `to` | string | No | End date `YYYY-MM-DD` |

**Response** `200 OK`

```json
{
  "data": [
    {
      "tenant_id": "tenant_2f80b3ad-5c58-40c5-9",
      "resource": "stt_minutes",
      "period": "2026-06-25",
      "total": 12.5,
      "count": 8
    },
    {
      "tenant_id": "tenant_2f80b3ad-5c58-40c5-9",
      "resource": "stt_minutes",
      "period": "2026-06-26",
      "total": 29.85,
      "count": 15
    }
  ]
}
```

---

### GET /v1/billing/plan

Returns the current plan and subscription details for the authenticated tenant.

**Response** `200 OK`

```json
{
  "data": {
    "plan_id": "free",
    "name": "Free",
    "limits": {
      "stt_minutes_per_month": 60,
      "storage_bytes": 5368709120,
      "api_calls_per_month": 1000,
      "streaming_minutes_per_month": 10
    },
    "pricing": {
      "monthly_price_cents": 0,
      "stt_per_minute_cents": 0,
      "storage_per_gb_month_cents": 0
    },
    "status": "active"
  }
}
```

**Available Plans**

| Plan | STT Minutes/mo | Storage | API Calls/mo | Streaming Min/mo | Price |
|------|---------------|---------|--------------|-----------------|-------|
| free | 60 | 5 GB | 1,000 | 10 | $0 |
| pro | 6,000 | 50 GB | 100,000 | 600 | $49 |
| enterprise | 100,000 | 1 TB | 10,000,000 | 10,000 | $499 |

---

### GET /v1/billing/quota

Returns per-resource quota status with usage percentages.

**Response** `200 OK`

```json
{
  "data": {
    "tenant_id": "tenant_2f80b3ad-5c58-40c5-9",
    "plan_id": "free",
    "period": "2026-06",
    "resources": [
      {
        "resource": "stt_minutes",
        "used": 42.35,
        "limit": 60,
        "remaining": 17.65,
        "percent": 70.58
      },
      {
        "resource": "storage_bytes",
        "used": 0,
        "limit": 5368709120,
        "remaining": 5368709120,
        "percent": 0
      },
      {
        "resource": "api_calls",
        "used": 0,
        "limit": 1000,
        "remaining": 1000,
        "percent": 0
      },
      {
        "resource": "streaming_minutes",
        "used": 0,
        "limit": 10,
        "remaining": 10,
        "percent": 0
      }
    ]
  }
}
```

---

### POST /internal/v1/billing/check-quota

**Internal endpoint** — no authentication required. Used by other services (e.g., Ingestion) to verify quota before accepting work.

**Request Body**

```json
{
  "tenant_id": "tenant_2f80b3ad-5c58-40c5-9",
  "resource": "stt_minutes",
  "requested_amount": 1.0
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `tenant_id` | string | Yes | Tenant identifier |
| `resource` | string | Yes | Resource type to check |
| `requested_amount` | float | No | Amount to consume (default: 0) |

**Response** `200 OK`

```json
{
  "data": {
    "allowed": true,
    "used": 42.35,
    "limit": 60,
    "remaining": 17.65
  }
}
```

When quota is exceeded:

```json
{
  "data": {
    "allowed": false,
    "used": 60.12,
    "limit": 60,
    "remaining": 0
  }
}
```

---

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `UNAUTHORIZED` | 401 | Missing or invalid JWT token |
| `QUOTA_EXCEEDED` | 429 | Tenant has exceeded plan limits |
| `INTERNAL_ERROR` | 500 | Server error |

---

## Kafka Events

### Consumed

| Topic | Group ID | Payload | Action |
|-------|----------|---------|--------|
| `jobs.lifecycle` | `billing-lifecycle` | `JobLifecycleEvent` (protobuf) | Records STT minutes for completed jobs |

### Produced

| Topic | Payload | Trigger |
|-------|---------|---------|
| `billing.alerts` | `QuotaAlert` (JSON) | Usage crosses 80%, 90%, or 100% of plan limit |

**QuotaAlert payload:**

```json
{
  "tenant_id": "tenant_...",
  "resource": "stt_minutes",
  "threshold_percent": 90,
  "used": 54.5,
  "limit": 60,
  "period": "2026-06",
  "timestamp": "2026-06-27T15:30:00Z"
}
```
