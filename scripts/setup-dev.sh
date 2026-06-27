#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"
KEYS_DIR="$ROOT_DIR/.keys"

echo "==> Setting up UnifiedVoice dev environment"

# Generate RSA key pair for JWT signing
if [ ! -f "$KEYS_DIR/jwt-private.pem" ]; then
    echo "==> Generating JWT RSA key pair"
    mkdir -p "$KEYS_DIR"
    openssl genrsa -out "$KEYS_DIR/jwt-private.pem" 2048 2>/dev/null
    openssl rsa -in "$KEYS_DIR/jwt-private.pem" -pubout -out "$KEYS_DIR/jwt-public.pem" 2>/dev/null
    echo "    Keys generated at $KEYS_DIR/"
else
    echo "==> JWT keys already exist at $KEYS_DIR/"
fi

# Start infrastructure containers
echo "==> Starting Docker Compose services"
docker compose -f "$ROOT_DIR/docker-compose.yaml" up -d

echo "==> Waiting for services to be ready..."
sleep 5

# Run database migrations
echo "==> Running database migrations"
for service_dir in "$ROOT_DIR"/migrations/*/; do
    service_name=$(basename "$service_dir")
    db_name="unifiedvoice_${service_name}"
    echo "    Migrating $db_name..."
    if command -v migrate &>/dev/null; then
        migrate -path "$service_dir" -database "postgres://unifiedvoice:dev_password@localhost:5432/${db_name}?sslmode=disable" up 2>/dev/null || true
    else
        echo "    [SKIP] golang-migrate CLI not installed. Install: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
    fi
done

echo ""
echo "==> Dev environment ready!"
echo "    PostgreSQL: localhost:5432 (user: unifiedvoice, pass: dev_password)"
echo "    Redis:      localhost:6379"
echo "    Kafka:      localhost:9094"
echo "    MinIO:      localhost:9000 (console: localhost:9001, user: minioadmin)"
echo "    JWT keys:   $KEYS_DIR/"
