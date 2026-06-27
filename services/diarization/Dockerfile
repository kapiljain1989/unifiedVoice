FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app
ENV GOWORK=off

COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/diarization/go.mod services/diarization/go.sum ./services/diarization/

RUN cd services/diarization && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/diarization/ ./services/diarization/

RUN cd services/diarization && CGO_ENABLED=0 GOOS=linux go build -o /diarization-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /diarization-server /diarization-server
COPY services/diarization/config.yaml /config.yaml
COPY services/diarization/migrations /services/diarization/migrations

ENV DIARIZATION_CONFIG_PATH=/config.yaml

EXPOSE 8088

ENTRYPOINT ["/diarization-server"]
