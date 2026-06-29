FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/llm-enrichment/go.mod services/llm-enrichment/go.sum ./services/llm-enrichment/

RUN cd services/llm-enrichment && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/llm-enrichment/ ./services/llm-enrichment/

RUN cd services/llm-enrichment && CGO_ENABLED=0 GOOS=linux go build -o /llm-enrichment-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /llm-enrichment-server /llm-enrichment-server
COPY services/llm-enrichment/config.yaml /config.yaml
COPY migrations/enrichment/ /migrations/enrichment/

ENV LLM_ENRICHMENT_CONFIG_PATH=/config.yaml
ENV LLM_ENRICHMENT_MIGRATIONS_PATH=/migrations/enrichment

EXPOSE 8096

ENTRYPOINT ["/llm-enrichment-server"]
