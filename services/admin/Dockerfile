FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/admin/go.mod services/admin/go.sum ./services/admin/

RUN cd services/admin && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/admin/ ./services/admin/

RUN cd services/admin && CGO_ENABLED=0 GOOS=linux go build -o /admin-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /admin-server /admin-server
COPY services/admin/config.yaml /config.yaml
COPY migrations/admin/ /migrations/admin/

ENV ADMIN_CONFIG_PATH=/config.yaml
ENV ADMIN_MIGRATIONS_PATH=/migrations/admin

EXPOSE 8094

ENTRYPOINT ["/admin-server"]
