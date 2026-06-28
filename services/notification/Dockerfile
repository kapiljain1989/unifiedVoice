FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/notification/go.mod services/notification/go.sum ./services/notification/

RUN cd services/notification && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/notification/ ./services/notification/

RUN cd services/notification && CGO_ENABLED=0 GOOS=linux go build -o /notification-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /notification-server /notification-server
COPY services/notification/config.yaml /config.yaml
COPY migrations/notification/ /migrations/notification/

ENV NOTIFICATION_CONFIG_PATH=/config.yaml
ENV NOTIFICATION_MIGRATIONS_PATH=/migrations/notification

EXPOSE 8090

ENTRYPOINT ["/notification-server"]
