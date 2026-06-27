FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app


ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/stt-engine/go.mod services/stt-engine/go.sum ./services/stt-engine/

RUN cd services/stt-engine && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/stt-engine/ ./services/stt-engine/

RUN cd services/stt-engine && CGO_ENABLED=0 GOOS=linux go build -o /stt-engine-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /stt-engine-server /stt-engine-server
COPY services/stt-engine/config.yaml /config.yaml

ENV STT_CONFIG_PATH=/config.yaml

EXPOSE 8085

ENTRYPOINT ["/stt-engine-server"]
