#!/usr/bin/env bash
set -e

PIDFILE=".streaming.pids"
LOGDIR=".streaming-logs"
GW_DB_URL="postgres://unifiedvoice:dev_password@localhost:5433/unifiedvoice_voice_gateway?sslmode=disable"

PORTS="8081 9050 8091 8095 8097 8098 8086 8090 8092 8093 8094 8096"

start() {
    for port in $PORTS; do
        pid=$(lsof -i :$port -t 2>/dev/null | head -1)
        if [ -n "$pid" ]; then
            echo "Error: port $port already in use (pid $pid). Run 'make stop-streaming' first."
            exit 1
        fi
    done

    mkdir -p "$LOGDIR"

    start_svc() {
        local name="$1"; shift
        echo "Starting $name..."
        "$@" > "$LOGDIR/$name.log" 2>&1 &
    }

    start_svc auth           go run ./services/auth/cmd/server
    start_svc storage        go run ./services/storage-svc/cmd/server
    start_svc streaming-stt  go run ./services/streaming-stt/cmd/server
    start_svc tts            go run ./services/tts/cmd/server
    start_svc agent-engine   go run ./services/agent-engine/cmd/server
    start_svc voice-gateway  env LISTEN_ADDR=:8098 DATABASE_URL="$GW_DB_URL" JWT_SECRET=dev-secret go run ./services/voice-gateway
    start_svc transcript     go run ./services/transcript/cmd/server
    start_svc notification   go run ./services/notification/cmd/server
    start_svc billing        go run ./services/billing/cmd/server
    start_svc analytics      go run ./services/analytics/cmd/server
    start_svc admin          go run ./services/admin/cmd/server
    start_svc llm-enrichment go run ./services/llm-enrichment/cmd/server

    echo ""
    echo "All streaming services started. Logs in $LOGDIR/"
    echo "  Ports: auth:8081 storage:9050 streaming-stt:8091 tts:8095"
    echo "         agent-engine:8097 voice-gateway:8098 transcript:8086"
    echo "         notification:8090 billing:8092 analytics:8093"
    echo "         admin:8094 llm-enrichment:8096"
    echo ""
    echo "Stop with: make stop-streaming"
    echo "Tail logs: tail -f $LOGDIR/<service>.log"
}

stop() {
    stopped=0
    for port in $PORTS; do
        pid=$(lsof -i :$port -t 2>/dev/null | head -1)
        if [ -n "$pid" ]; then
            echo "Stopping pid $pid on :$port..."
            kill "$pid" 2>/dev/null || true
            stopped=$((stopped + 1))
        fi
    done

    rm -f "$PIDFILE"

    if [ "$stopped" -eq 0 ]; then
        echo "No streaming services were running."
    else
        echo "Stopped $stopped service(s)."
    fi
}

status() {
    declare -A NAMES=(
        [8081]=auth [9050]=storage [8091]=streaming-stt [8095]=tts
        [8097]=agent-engine [8098]=voice-gateway [8086]=transcript
        [8090]=notification [8092]=billing [8093]=analytics
        [8094]=admin [8096]=llm-enrichment
    )

    running=0
    total=0
    echo "Streaming services:"
    for port in $PORTS; do
        name=${NAMES[$port]}
        pid=$(lsof -i :$port -t 2>/dev/null | head -1)
        total=$((total + 1))
        if [ -n "$pid" ]; then
            echo "  ✓ $name :$port (pid $pid)"
            running=$((running + 1))
        else
            echo "  ✗ $name :$port - not running"
        fi
    done
    echo ""
    echo "$running/$total services running."
}

case "${1:-start}" in
    start)  start ;;
    stop)   stop ;;
    status) status ;;
    *)      echo "Usage: $0 {start|stop|status}"; exit 1 ;;
esac
