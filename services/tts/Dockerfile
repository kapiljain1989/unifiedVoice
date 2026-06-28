FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/tts/go.mod services/tts/go.sum ./services/tts/

RUN cd services/tts && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/tts/ ./services/tts/

RUN cd services/tts && CGO_ENABLED=0 GOOS=linux go build -o /tts-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /tts-server /tts-server
COPY services/tts/config.yaml /config.yaml
COPY migrations/tts/ /migrations/tts/

ENV TTS_CONFIG_PATH=/config.yaml
ENV TTS_MIGRATIONS_PATH=/migrations/tts

EXPOSE 8095

ENTRYPOINT ["/tts-server"]
