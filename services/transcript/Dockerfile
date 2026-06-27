FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app


ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/transcript/go.mod services/transcript/go.sum ./services/transcript/

RUN cd services/transcript && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/transcript/ ./services/transcript/

RUN cd services/transcript && CGO_ENABLED=0 GOOS=linux go build -o /transcript-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /transcript-server /transcript-server
COPY services/transcript/config.yaml /config.yaml
COPY migrations/transcript/ /migrations/transcript/

ENV TRANSCRIPT_CONFIG_PATH=/config.yaml
ENV TRANSCRIPT_MIGRATIONS_PATH=/migrations/transcript

EXPOSE 8086

ENTRYPOINT ["/transcript-server"]
