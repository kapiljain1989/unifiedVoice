#!/usr/bin/env bash
set -euo pipefail

AUTH_URL="${AUTH_URL:-http://localhost:8081}"
INGESTION_URL="${INGESTION_URL:-http://localhost:8082}"

echo "==> Seeding demo data..."

echo "    Registering demo user..."
REGISTER_RESP=$(curl -s -w "\n%{http_code}" -X POST "${AUTH_URL}/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo@unifiedvoice.dev",
    "password": "Demo1234!",
    "full_name": "Demo User",
    "organization_name": "UnifiedVoice Demo"
  }')

HTTP_CODE=$(echo "$REGISTER_RESP" | tail -1)
BODY=$(echo "$REGISTER_RESP" | head -n -1)

if [ "$HTTP_CODE" = "201" ] || [ "$HTTP_CODE" = "200" ]; then
  echo "    User registered successfully"
elif [ "$HTTP_CODE" = "409" ]; then
  echo "    User already exists, continuing..."
else
  echo "    Registration failed (HTTP ${HTTP_CODE}): ${BODY}"
fi

echo "    Logging in..."
LOGIN_RESP=$(curl -s -X POST "${AUTH_URL}/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo@unifiedvoice.dev",
    "password": "Demo1234!"
  }')

TOKEN=$(echo "$LOGIN_RESP" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)

if [ -z "$TOKEN" ]; then
  echo "    Login failed: ${LOGIN_RESP}"
  exit 1
fi

echo "    Login successful, got token"

SAMPLE_AUDIO="/tmp/unifiedvoice-sample.wav"
if [ ! -f "$SAMPLE_AUDIO" ]; then
  echo "    Creating sample audio file..."
  if command -v say &>/dev/null; then
    say -o /tmp/unifiedvoice-sample.aiff "Hello, this is a sample audio file for UnifiedVoice. The batch speech to text pipeline converts audio recordings into text transcripts with word level timestamps."
    ffmpeg -y -i /tmp/unifiedvoice-sample.aiff -ar 16000 -ac 1 "$SAMPLE_AUDIO" 2>/dev/null
    rm -f /tmp/unifiedvoice-sample.aiff
  else
    ffmpeg -y -f lavfi -i "sine=frequency=440:duration=3" -ar 16000 -ac 1 "$SAMPLE_AUDIO" 2>/dev/null
  fi
fi

echo "    Uploading sample audio..."
UPLOAD_RESP=$(curl -s -X POST "${INGESTION_URL}/api/v1/audio/upload" \
  -H "Authorization: Bearer ${TOKEN}" \
  -F "file=@${SAMPLE_AUDIO}" \
  -F "language=en")

JOB_ID=$(echo "$UPLOAD_RESP" | grep -o '"job_id":"[^"]*"' | cut -d'"' -f4)

if [ -z "$JOB_ID" ]; then
  echo "    Upload failed: ${UPLOAD_RESP}"
  exit 1
fi

echo "    Upload successful, job_id: ${JOB_ID}"
echo ""
echo "==> Seed data created:"
echo "    Email:    demo@unifiedvoice.dev"
echo "    Password: Demo1234!"
echo "    Job ID:   ${JOB_ID}"
echo ""
echo "    Monitor pipeline: curl -s -H 'Authorization: Bearer ${TOKEN}' ${INGESTION_URL}/../orchestrator:8083/api/v1/pipelines/${JOB_ID}"
