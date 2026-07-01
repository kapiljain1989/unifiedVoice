#!/bin/bash
# Test agent WebSocket with text input for database knowledge demo
# Requires: websocat (brew install websocat)

set -e

BASE_URL="http://localhost:80"
EMAIL="demo@unifiedvoice.com"
PASSWORD="Demo1234!"
AGENT_ID="01KWCNRWV71X2A3C8385JNRDES"

echo "=== E-Commerce Customer Support Agent Test ==="
echo ""

# Get JWT token
TOKEN=$(curl -s "$BASE_URL/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}" | jq -r '.data.access_token')

if [ -z "$TOKEN" ] || [ "$TOKEN" = "null" ]; then
  echo "ERROR: Failed to get JWT token"
  exit 1
fi
echo "Got JWT token"

# Connect via WebSocket with text input
WS_URL="ws://localhost:80/v1/agents/$AGENT_ID/connect?token=$TOKEN"
echo "Connecting to agent..."
echo ""

QUESTION="${1:-What are the top 3 customers by total order amount?}"
echo "Question: $QUESTION"
echo ""

# Use websocat to send text_input and collect responses
# Timeout after 30 seconds
echo "{\"type\":\"text_input\",\"text\":\"$QUESTION\"}" | \
  timeout 30 websocat -n1 --text "$WS_URL" -E 2>&1 || true

echo ""
echo "=== Done ==="
