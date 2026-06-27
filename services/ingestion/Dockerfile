FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app


ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/ingestion/go.mod services/ingestion/go.sum ./services/ingestion/

RUN cd services/ingestion && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/ingestion/ ./services/ingestion/

RUN cd services/ingestion && CGO_ENABLED=0 GOOS=linux go build -o /ingestion-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /ingestion-server /ingestion-server
COPY services/ingestion/config.yaml /config.yaml
COPY migrations/ingestion/ /migrations/ingestion/

ENV INGESTION_CONFIG_PATH=/config.yaml
ENV INGESTION_MIGRATIONS_PATH=/migrations/ingestion

EXPOSE 8082

ENTRYPOINT ["/ingestion-server"]
