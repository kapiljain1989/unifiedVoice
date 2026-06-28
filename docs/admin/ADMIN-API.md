# Admin & Configuration Service — API Reference

> Service: `admin` | Port: 8094 | Database: `unifiedvoice_admin`

All endpoints require `super_admin` role.

## Endpoints

### GET /v1/admin/health

Aggregated service health. Pings /healthz on all configured services concurrently.

**Response:**
```json
{
  "services": [
    {
      "name": "auth",
      "url": "http://auth:8081",
      "status": "up",
      "latency_ms": 12
    },
    {
      "name": "billing",
      "url": "http://billing:8092",
      "status": "down",
      "latency_ms": 2001,
      "error": "context deadline exceeded"
    }
  ]
}
```

### GET /v1/admin/tenants

Read-only tenant list with plan and usage data. Merges data from auth (org info, member count) and billing (plan, STT usage).

**Response:**
```json
{
  "tenants": [
    {
      "tenant_id": "tnt_abc123",
      "org_name": "Acme Corp",
      "plan_id": "pro",
      "plan_name": "Professional",
      "stt_minutes_used": 142.5,
      "stt_minutes_limit": 6000,
      "member_count": 5
    }
  ]
}
```

### GET /v1/admin/flags

List all feature flags.

**Response:**
```json
{
  "flags": [
    {
      "id": "ff_abc123",
      "key": "enable_new_stt_provider",
      "description": "Route 10% of traffic to new provider",
      "enabled": true,
      "tenant_id": null,
      "metadata": {},
      "created_at": "2026-06-28T10:00:00Z",
      "updated_at": "2026-06-28T10:00:00Z"
    }
  ]
}
```

### POST /v1/admin/flags

Create a feature flag.

**Request:**
```json
{
  "key": "enable_new_stt_provider",
  "description": "Route 10% of traffic to new provider",
  "enabled": false,
  "tenant_id": "tnt_abc123",
  "metadata": { "rollout_percent": 10 }
}
```

**Response:** `201 Created` with the created flag object.

### PUT /v1/admin/flags/:id

Update a feature flag. All fields are optional.

**Request:**
```json
{
  "enabled": true,
  "description": "Updated description"
}
```

**Response:** Updated flag object.

### DELETE /v1/admin/flags/:id

Delete a feature flag.

**Response:**
```json
{ "deleted": true }
```

### GET /v1/admin/config

List all system configuration entries.

**Response:**
```json
{
  "configs": [
    {
      "key": "max_upload_size_mb",
      "value": "500",
      "description": "Maximum upload file size in MB",
      "updated_at": "2026-06-28T10:00:00Z",
      "updated_by": "usr_abc123"
    }
  ]
}
```

### PUT /v1/admin/config/:key

Create or update a system configuration entry.

**Request:**
```json
{
  "value": "1000",
  "description": "Maximum upload file size in MB"
}
```

**Response:** Updated config object.

## Internal Endpoints (no auth)

These are consumed by the admin service to aggregate tenant data.

### GET /internal/v1/auth/tenants

Returns all tenants with org name, plan, and member count.

### GET /internal/v1/billing/tenants/usage

Returns per-tenant current-month STT usage with plan info.

## Database Schema

### feature_flags

| Column | Type | Notes |
|--------|------|-------|
| id | VARCHAR(64) | PK, `ff_` prefix + UUID |
| key | VARCHAR(100) | Unique |
| description | TEXT | |
| enabled | BOOLEAN | Default false |
| tenant_id | VARCHAR(64) | NULL = global |
| metadata | JSONB | Default `{}` |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | Auto-updated via trigger |

### system_configs

| Column | Type | Notes |
|--------|------|-------|
| key | VARCHAR(100) | PK |
| value | TEXT | |
| description | TEXT | |
| updated_at | TIMESTAMPTZ | Auto-updated via trigger |
| updated_by | VARCHAR(64) | User ID of last editor |
