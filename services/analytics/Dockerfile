FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/analytics/go.mod services/analytics/go.sum ./services/analytics/

RUN cd services/analytics && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/analytics/ ./services/analytics/

RUN cd services/analytics && CGO_ENABLED=0 GOOS=linux go build -o /analytics-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /analytics-server /analytics-server
COPY services/analytics/config.yaml /config.yaml
COPY migrations/analytics/ /migrations/analytics/

ENV ANALYTICS_CONFIG_PATH=/config.yaml
ENV ANALYTICS_MIGRATIONS_PATH=/migrations/analytics

EXPOSE 8093

ENTRYPOINT ["/analytics-server"]
