FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off

COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/langdetect/go.mod services/langdetect/go.sum ./services/langdetect/

RUN cd services/langdetect && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/langdetect/ ./services/langdetect/

RUN cd services/langdetect && CGO_ENABLED=0 GOOS=linux go build -o /langdetect-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /langdetect-server /langdetect-server
COPY services/langdetect/config.yaml /config.yaml

ENV LANGDETECT_CONFIG_PATH=/config.yaml

EXPOSE 8087

ENTRYPOINT ["/langdetect-server"]
