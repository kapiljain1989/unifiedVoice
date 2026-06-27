FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app


ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/preprocessing/go.mod services/preprocessing/go.sum ./services/preprocessing/

RUN cd services/preprocessing && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/preprocessing/ ./services/preprocessing/

RUN cd services/preprocessing && CGO_ENABLED=0 GOOS=linux go build -o /preprocessing-server ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /preprocessing-server /preprocessing-server
COPY services/preprocessing/config.yaml /config.yaml

ENV PREPROCESSING_CONFIG_PATH=/config.yaml

EXPOSE 8084

ENTRYPOINT ["/preprocessing-server"]
