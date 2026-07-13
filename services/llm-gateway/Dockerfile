FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

ENV GOWORK=off
COPY pkg/go.mod pkg/go.sum ./pkg/
COPY services/llm-gateway/go.mod services/llm-gateway/go.sum ./services/llm-gateway/

RUN cd services/llm-gateway && go mod download

COPY pkg/ ./pkg/
COPY services/llm-gateway/ ./services/llm-gateway/

RUN cd services/llm-gateway && CGO_ENABLED=0 GOOS=linux go build -o /llm-gateway-server ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /llm-gateway-server /llm-gateway-server
COPY services/llm-gateway/config.yaml /config.yaml

ENV LLM_GATEWAY_CONFIG_PATH=/config.yaml

EXPOSE 8098

ENTRYPOINT ["/llm-gateway-server"]
