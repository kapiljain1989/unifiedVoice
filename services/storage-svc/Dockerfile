FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app


ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/storage-svc/go.mod services/storage-svc/go.sum ./services/storage-svc/

RUN cd services/storage-svc && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/storage-svc/ ./services/storage-svc/

RUN cd services/storage-svc && CGO_ENABLED=0 GOOS=linux go build -o /storage-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /storage-server /storage-server
COPY services/storage-svc/config.yaml /config.yaml

ENV STORAGE_CONFIG_PATH=/config.yaml

EXPOSE 9050

ENTRYPOINT ["/storage-server"]
