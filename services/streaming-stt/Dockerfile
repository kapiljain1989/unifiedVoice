FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/streaming-stt/go.mod services/streaming-stt/go.sum ./services/streaming-stt/

RUN cd services/streaming-stt && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/streaming-stt/ ./services/streaming-stt/

RUN cd services/streaming-stt && CGO_ENABLED=0 GOOS=linux go build -o /streaming-stt-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /streaming-stt-server /streaming-stt-server
COPY services/streaming-stt/config.yaml /config.yaml
COPY migrations/streaming /migrations/streaming

ENV STREAMING_STT_CONFIG_PATH=/config.yaml

EXPOSE 8091

ENTRYPOINT ["/streaming-stt-server"]
