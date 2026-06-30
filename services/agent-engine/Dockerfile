FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/agent-engine/go.mod services/agent-engine/go.sum ./services/agent-engine/

RUN cd services/agent-engine && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/agent-engine/ ./services/agent-engine/

RUN cd services/agent-engine && CGO_ENABLED=0 GOOS=linux go build -o /agent-engine-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

RUN useradd -r -s /bin/false appuser

COPY --from=builder /agent-engine-server /agent-engine-server
COPY services/agent-engine/config.yaml /config.yaml
COPY migrations/agent-engine/ /migrations/agent-engine/

ENV AGENT_ENGINE_CONFIG_PATH=/config.yaml
ENV AGENT_ENGINE_MIGRATIONS_PATH=/migrations/agent-engine

EXPOSE 8097

USER appuser

ENTRYPOINT ["/agent-engine-server"]
