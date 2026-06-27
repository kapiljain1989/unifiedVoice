FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app


ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/orchestrator/go.mod services/orchestrator/go.sum ./services/orchestrator/

RUN cd services/orchestrator && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/orchestrator/ ./services/orchestrator/

RUN cd services/orchestrator && CGO_ENABLED=0 GOOS=linux go build -o /orchestrator-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /orchestrator-server /orchestrator-server
COPY services/orchestrator/config.yaml /config.yaml
COPY migrations/orchestrator/ /migrations/orchestrator/

ENV ORCHESTRATOR_CONFIG_PATH=/config.yaml
ENV ORCHESTRATOR_MIGRATIONS_PATH=/migrations/orchestrator

EXPOSE 8083

ENTRYPOINT ["/orchestrator-server"]
