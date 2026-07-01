FROM golang:1.25-alpine AS builder

WORKDIR /app

ENV GOWORK=off
COPY services/voice-gateway/go.mod services/voice-gateway/go.sum ./services/voice-gateway/

RUN cd services/voice-gateway && go mod download

COPY services/voice-gateway/ ./services/voice-gateway/

RUN cd services/voice-gateway && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /gateway .

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /gateway /gateway
COPY migrations/voice-gateway/ /migrations/voice-gateway/

USER nonroot:nonroot
EXPOSE 8080 5060

ENTRYPOINT ["/gateway"]
