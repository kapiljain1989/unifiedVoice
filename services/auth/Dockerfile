FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app


ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY proto/gen/go.mod proto/gen/go.sum ./proto/gen/
COPY services/auth/go.mod services/auth/go.sum ./services/auth/

RUN cd services/auth && go mod download

COPY pkg/ ./pkg/
COPY proto/gen/ ./proto/gen/
COPY services/auth/ ./services/auth/

RUN cd services/auth && CGO_ENABLED=0 GOOS=linux go build -o /auth-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /auth-server /auth-server
COPY services/auth/config.yaml /config.yaml
COPY migrations/auth/ /migrations/auth/

ENV AUTH_CONFIG_PATH=/config.yaml
ENV AUTH_MIGRATIONS_PATH=/migrations/auth

EXPOSE 8081

ENTRYPOINT ["/auth-server"]
