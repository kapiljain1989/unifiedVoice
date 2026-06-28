# Billing Service — Quick Setup Guide

## Prerequisites

- Go 1.23+
- Docker Compose (local dev) or Kind (Kubernetes)
- PostgreSQL with `unifiedvoice_billing` database
- Kafka broker
- JWT key pair (`.keys/jwt-public.pem`)

---

## Local Development

### 1. Start infrastructure

```bash
make dev
```

This starts PostgreSQL, Redis, Kafka, and MinIO via Docker Compose.

### 2. Create the billing database

If this is your first time, the database may not exist yet:

```bash
psql -h localhost -p 5433 -U unifiedvoice -d postgres \
  -c "CREATE DATABASE unifiedvoice_billing;"
```

### 3. Run migrations

```bash
make migrate
```

This runs all service migrations including billing. The billing migration creates four tables (`usage_events`, `usage_summaries`, `plans`, `tenant_subscriptions`) and seeds three plan tiers (free, pro, enterprise).

### 4. Start the billing service

```bash
make run-billing
```

The service starts on port **8092**. Migrations also run automatically on startup.

### 5. Verify

```bash
curl http://localhost:8092/healthz
# {"status":"ok"}
```

---

## Kind Cluster Deployment

### 1. Build and deploy everything

```bash
make kind-deploy
```

This builds all Docker images (including billing), loads them into Kind, and deploys all K8s manifests. The billing database is created by the postgres-init ConfigMap on first cluster setup.

If deploying billing to an **existing** cluster where the database wasn't previously created:

```bash
kubectl -n unifiedvoice exec -it postgres-0 -- \
  psql -U unifiedvoice -d postgres -c "CREATE DATABASE unifiedvoice_billing;"
```

### 2. Verify the pod

```bash
kubectl -n unifiedvoice get pods -l app=billing
# NAME                       READY   STATUS    RESTARTS   AGE
# billing-xxxx-yyyy          1/1     Running   0          1m
```

### 3. Test via Ingress

```bash
# Health check
curl http://localhost/healthz

# Get plan (requires auth token)
TOKEN=$(curl -s http://localhost/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"your@email.com","password":"your-password"}' | \
  jq -r '.data.access_token')

curl -s http://localhost/v1/billing/plan \
  -H "Authorization: Bearer $TOKEN" | jq .
```

---

## API Quick Reference

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/v1/billing/usage?period=current` | JWT | Monthly usage summary |
| GET | `/v1/billing/usage/daily?resource=stt_minutes&from=2026-06-01&to=2026-06-30` | JWT | Daily usage breakdown |
| GET | `/v1/billing/plan` | JWT | Current plan and limits |
| GET | `/v1/billing/quota` | JWT | Per-resource quota status |
| POST | `/internal/v1/billing/check-quota` | None | Internal quota check |

---

## Usage Example: Check Quota Status

```bash
curl -s http://localhost/v1/billing/quota \
  -H "Authorization: Bearer $TOKEN" | jq '.data.resources[] | select(.resource == "stt_minutes")'
```

```json
{
  "resource": "stt_minutes",
  "used": 42.35,
  "limit": 60,
  "remaining": 17.65,
  "percent": 70.58
}
```

---

## Run E2E Tests

```bash
# Against local services
make e2e-test

# Against Kind cluster (via Ingress)
make e2e-test-kind
```

Billing-specific tests:

```bash
go test -v -run TestBilling ./tests/e2e/...
```

---

## File Structure

```
services/billing/
├── cmd/server/main.go              # Entry point, wiring
├── config.yaml                     # Local dev config
├── Dockerfile                      # Multi-stage build
├── go.mod
├── go.sum
└── internal/
    ├── consumer/consumer.go        # Kafka consumer (jobs.lifecycle)
    ├── domain/models.go            # Domain types and constants
    ├── handler/http_handler.go     # Gin HTTP routes
    ├── repository/
    │   ├── repository.go           # Repository interfaces
    │   ├── postgres_usage.go       # Usage events & summaries
    │   ├── postgres_plan.go        # Plans
    │   └── postgres_subscription.go # Subscriptions
    └── service/
        ├── service.go              # BillingService interface
        ├── billing_service.go      # Core logic
        └── alert_publisher.go      # Kafka alert producer

migrations/billing/
├── 001_create_billing_tables.up.sql
└── 001_create_billing_tables.down.sql

tests/e2e/billing_test.go          # 6 E2E tests
```

---

## Configuration Reference

| Env Variable | Default | Description |
|--------------|---------|-------------|
| `BILLING_CONFIG_PATH` | `services/billing/config.yaml` | Config file path |
| `BILLING_MIGRATIONS_PATH` | `migrations/billing` | Migrations directory |

| Config Key | Type | Description |
|------------|------|-------------|
| `server.port` | int | HTTP port (default: 8092) |
| `database.*` | object | PostgreSQL connection settings |
| `kafka_consumer.brokers` | []string | Kafka broker addresses |
| `kafka_consumer.lifecycle_topic` | string | Topic to consume (default: `jobs.lifecycle`) |
| `kafka_consumer.group_id` | string | Consumer group (default: `billing-lifecycle`) |
| `kafka_producer.brokers` | []string | Kafka broker addresses |
| `kafka_producer.topic` | string | Alert topic (default: `billing.alerts`) |
| `auth.jwt_public_key_path` | string | Path to RS256 public key |
