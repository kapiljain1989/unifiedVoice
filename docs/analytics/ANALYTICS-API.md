# Analytics & Reporting API

Base URL: `/v1/analytics`

All endpoints require JWT authentication via `Authorization: Bearer <token>` header.

## Endpoints

### GET /v1/analytics/overview

Period summary of pipeline performance.

**Query Parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| from | string (date) | First of current month | Start date (YYYY-MM-DD) |
| to | string (date) | Today | End date (YYYY-MM-DD) |

**Response:**

```json
{
  "data": {
    "total_jobs": 142,
    "completed_jobs": 130,
    "failed_jobs": 8,
    "cancelled_jobs": 4,
    "success_rate": 91.5,
    "avg_duration_ms": 12450
  }
}
```

---

### GET /v1/analytics/pipelines/daily

Daily breakdown of pipeline statistics.

**Query Parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| from | string (date) | First of current month | Start date (YYYY-MM-DD) |
| to | string (date) | Today | End date (YYYY-MM-DD) |

**Response:**

```json
{
  "data": [
    {
      "day": "2026-06-25",
      "pipeline_type": "standard",
      "total_jobs": 15,
      "completed_jobs": 14,
      "failed_jobs": 1,
      "cancelled_jobs": 0,
      "avg_duration_ms": 11200
    }
  ]
}
```

---

### GET /v1/analytics/steps

Per-step performance metrics.

**Query Parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| from | string (date) | First of current month | Start date (YYYY-MM-DD) |
| to | string (date) | Today | End date (YYYY-MM-DD) |

**Response:**

```json
{
  "data": [
    {
      "step_name": "stt",
      "total_runs": 142,
      "avg_duration_ms": 8500,
      "p50_duration_ms": 7200,
      "p95_duration_ms": 15000,
      "failure_rate": 2.1
    }
  ]
}
```

---

### GET /v1/analytics/errors

Top errors by frequency.

**Query Parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| from | string (date) | First of current month | Start date (YYYY-MM-DD) |
| to | string (date) | Today | End date (YYYY-MM-DD) |
| limit | integer | 10 | Maximum number of errors to return |

**Response:**

```json
{
  "data": [
    {
      "error_message": "step timed out",
      "count": 5,
      "last_seen": "2026-06-27 14:30:00+00"
    }
  ]
}
```

---

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| UNAUTHORIZED | 401 | Missing or invalid JWT token |
| INTERNAL | 500 | Server error |

## Architecture

The analytics service consumes `jobs.lifecycle` Kafka events (consumer group: `analytics-lifecycle`) and records terminal pipeline states (completed, failed, cancelled). Data is aggregated into daily stats tables for fast querying.

### Database Tables

| Table | Description |
|-------|-------------|
| pipeline_events | Raw event log (append-only, partitioned by created_at) |
| daily_pipeline_stats | Daily aggregation by tenant + pipeline_type |
| daily_step_stats | Daily aggregation by tenant + step_name |
