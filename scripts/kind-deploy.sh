#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
KIND_CLUSTER_NAME="unifiedvoice"
NAMESPACE="unifiedvoice"

SERVICES=(auth storage-svc ingestion orchestrator preprocessing stt-engine transcript langdetect diarization translation notification streaming-stt billing analytics admin tts agent-engine voice-gateway diarization-worker)

usage() {
  echo "Usage: $0 {up|down|deploy|load-images|create-secrets|status|logs}"
  exit 1
}

kind_up() {
  echo "==> Creating Kind cluster..."
  if kind get clusters 2>/dev/null | grep -q "^${KIND_CLUSTER_NAME}$"; then
    echo "    Cluster '${KIND_CLUSTER_NAME}' already exists"
  else
    kind create cluster --name "$KIND_CLUSTER_NAME" --config "$ROOT_DIR/deployments/kind/kind-config.yaml"
  fi
  kubectl cluster-info --context "kind-${KIND_CLUSTER_NAME}"
}

kind_down() {
  echo "==> Deleting Kind cluster..."
  kind delete cluster --name "$KIND_CLUSTER_NAME"
}

docker_build() {
  echo "==> Building Docker images..."
  for svc in "${SERVICES[@]}"; do
    echo "    Building unifiedvoice/${svc}..."
    docker build -t "unifiedvoice/${svc}:latest" -f "$ROOT_DIR/services/${svc}/Dockerfile" "$ROOT_DIR"
  done
  echo "    Building unifiedvoice/piper..."
  docker build -t "unifiedvoice/piper:latest" "$ROOT_DIR/services/piper"
  echo "    Building unifiedvoice/web..."
  docker build -t "unifiedvoice/web:latest" \
    --build-arg API_AUTH_URL=http://auth:8081 \
    --build-arg API_INGESTION_URL=http://ingestion:8082 \
    --build-arg API_ORCHESTRATOR_URL=http://orchestrator:8083 \
    --build-arg API_TRANSCRIPT_URL=http://transcript:8086 \
    --build-arg API_NOTIFICATION_URL=http://notification:8090 \
    --build-arg API_BILLING_URL=http://billing:8092 \
    --build-arg API_ANALYTICS_URL=http://analytics:8093 \
    --build-arg API_ADMIN_URL=http://admin:8094 \
    --build-arg API_TTS_URL=http://tts:8095 \
    --build-arg API_ENRICHMENT_URL=http://llm-enrichment:8096 \
    --build-arg API_AGENT_ENGINE_URL=http://agent-engine:8097 \
    --build-arg API_VOICE_GATEWAY_URL=http://voice-gateway:8080 \
    "$ROOT_DIR/web"
}

load_images() {
  echo "==> Loading images into Kind cluster..."
  for svc in "${SERVICES[@]}"; do
    echo "    Loading unifiedvoice/${svc}:latest..."
    kind load docker-image "unifiedvoice/${svc}:latest" --name "$KIND_CLUSTER_NAME"
  done
  echo "    Loading unifiedvoice/piper:latest..."
  kind load docker-image "unifiedvoice/piper:latest" --name "$KIND_CLUSTER_NAME"
  echo "    Loading unifiedvoice/tei-embedding:latest..."
  kind load docker-image "unifiedvoice/tei-embedding:latest" --name "$KIND_CLUSTER_NAME"
  echo "    Loading unifiedvoice/web:latest..."
  kind load docker-image "unifiedvoice/web:latest" --name "$KIND_CLUSTER_NAME"
}

create_secrets() {
  echo "==> Creating secrets..."
  kubectl create namespace "$NAMESPACE" --dry-run=client -o yaml | kubectl apply -f -

  if [ ! -f "$ROOT_DIR/.keys/jwt-private.pem" ] || [ ! -f "$ROOT_DIR/.keys/jwt-public.pem" ]; then
    echo "    Generating JWT key pair..."
    mkdir -p "$ROOT_DIR/.keys"
    openssl genpkey -algorithm RSA -out "$ROOT_DIR/.keys/jwt-private.pem" -pkeyopt rsa_keygen_bits:2048
    openssl rsa -pubout -in "$ROOT_DIR/.keys/jwt-private.pem" -out "$ROOT_DIR/.keys/jwt-public.pem"
  fi

  echo "    Creating jwt-keys Secret..."
  kubectl create secret generic jwt-keys \
    --namespace "$NAMESPACE" \
    --from-file=jwt-private.pem="$ROOT_DIR/.keys/jwt-private.pem" \
    --from-file=jwt-public.pem="$ROOT_DIR/.keys/jwt-public.pem" \
    --dry-run=client -o yaml | kubectl apply -f -

  echo "    Creating voice-gateway-secrets..."
  # Generate a service token for gateway→agent-engine auth using the JWT private key
  if [ -f "$ROOT_DIR/.keys/jwt-private.pem" ]; then
    SERVICE_TOKEN=$(go run "$ROOT_DIR/scripts/gen-service-token.go" \
      "$ROOT_DIR/.keys/jwt-private.pem" "voice-gateway" 2>/dev/null || echo "")
    if [ -z "$SERVICE_TOKEN" ]; then
      SERVICE_TOKEN="dev-service-token-placeholder"
    fi
  else
    SERVICE_TOKEN="dev-service-token-placeholder"
  fi
  kubectl create secret generic voice-gateway-secrets \
    --namespace "$NAMESPACE" \
    --from-literal=agent-engine-service-token="$SERVICE_TOKEN" \
    --dry-run=client -o yaml | kubectl apply -f -
}

deploy_gateway() {
  echo "==> Installing Gateway API CRDs..."
  kubectl kustomize "https://github.com/nginx/nginx-gateway-fabric/config/crd/gateway-api/standard?ref=v2.6.6" | kubectl apply --server-side -f -

  echo "==> Installing NGINX Gateway Fabric CRDs..."
  kubectl apply --server-side -f https://raw.githubusercontent.com/nginx/nginx-gateway-fabric/v2.6.6/deploy/crds.yaml

  echo "==> Deploying NGINX Gateway Fabric controller..."
  kubectl apply -f "$ROOT_DIR/deployments/k8s/gateway/nginx-gateway-fabric.yaml"

  echo "==> Waiting for cert generator job..."
  kubectl -n nginx-gateway wait --for=condition=complete job/nginx-gateway-cert-generator --timeout=60s 2>/dev/null || true

  echo "==> Waiting for gateway controller..."
  kubectl -n nginx-gateway rollout status deployment/nginx-gateway --timeout=120s

  echo "==> Gateway controller ready"
}

deploy() {
  echo "==> Deploying to Kind cluster..."
  create_secrets
  deploy_gateway
  kubectl apply -k "$ROOT_DIR/deployments/k8s/"
  echo "==> Waiting for infrastructure..."
  kubectl -n "$NAMESPACE" rollout status statefulset/postgres --timeout=120s
  kubectl -n "$NAMESPACE" rollout status deployment/redis --timeout=60s
  kubectl -n "$NAMESPACE" rollout status deployment/minio --timeout=60s
  kubectl -n "$NAMESPACE" rollout status statefulset/kafka --timeout=120s
  kubectl -n "$NAMESPACE" rollout status deployment/whisper --timeout=180s
  kubectl -n "$NAMESPACE" rollout status deployment/piper-tts --timeout=180s
  kubectl -n "$NAMESPACE" rollout status deployment/tei-embedding --timeout=180s
  kubectl -n "$NAMESPACE" rollout status deployment/diarization-worker --timeout=300s
  echo "==> Waiting for services..."
  for svc in "${SERVICES[@]}"; do
    echo "    Waiting for ${svc}..."
    kubectl -n "$NAMESPACE" rollout status deployment/"${svc}" --timeout=120s 2>/dev/null || true
  done
  echo "    Waiting for web..."
  kubectl -n "$NAMESPACE" rollout status deployment/web --timeout=120s 2>/dev/null || true
  echo "==> Deployment complete"
  status
}

status() {
  echo "==> Cluster status:"
  kubectl -n "$NAMESPACE" get pods -o wide
  echo ""
  echo "==> Services:"
  kubectl -n "$NAMESPACE" get svc
  echo ""
  echo "==> Gateway:"
  kubectl -n "$NAMESPACE" get gateway,httproute
  echo ""
  echo "==> Gateway Controller:"
  kubectl -n nginx-gateway get pods
  echo ""
  echo "==> Access (via Gateway):"
  echo "    Web UI:       http://localhost"
  echo "    API:          http://localhost/v1/..."
  echo "    WebSocket:    ws://localhost/v1/stream/stt"
  echo "    Health:       http://localhost/healthz"
}

logs() {
  local svc="${2:-}"
  if [ -z "$svc" ]; then
    echo "Usage: $0 logs <service-name>"
    echo "Services: ${SERVICES[*]}"
    exit 1
  fi
  kubectl -n "$NAMESPACE" logs -l "app=${svc}" --tail=100 -f
}

case "${1:-}" in
  up)            kind_up ;;
  down)          kind_down ;;
  build)         docker_build ;;
  load-images)   load_images ;;
  create-secrets) create_secrets ;;
  deploy)        deploy ;;
  status)        status ;;
  logs)          logs "$@" ;;
  *)             usage ;;
esac
