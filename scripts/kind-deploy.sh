#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
KIND_CLUSTER_NAME="unifiedvoice"
NAMESPACE="unifiedvoice"

SERVICES=(auth storage-svc ingestion orchestrator preprocessing stt-engine transcript langdetect diarization translation notification streaming-stt billing analytics admin tts agent-engine)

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
  docker build -t "unifiedvoice/web:latest" "$ROOT_DIR/web"
}

load_images() {
  echo "==> Loading images into Kind cluster..."
  for svc in "${SERVICES[@]}"; do
    echo "    Loading unifiedvoice/${svc}:latest..."
    kind load docker-image "unifiedvoice/${svc}:latest" --name "$KIND_CLUSTER_NAME"
  done
  echo "    Loading unifiedvoice/piper:latest..."
  kind load docker-image "unifiedvoice/piper:latest" --name "$KIND_CLUSTER_NAME"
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
}

deploy_ingress() {
  echo "==> Deploying NGINX Ingress Controller..."
  kubectl apply -f "$ROOT_DIR/deployments/k8s/ingress/nginx-controller.yaml"
  kubectl apply -f "$ROOT_DIR/deployments/k8s/ingress/configmap-nginx.yaml"

  echo "==> Waiting for ingress controller..."
  kubectl -n ingress-nginx rollout status deployment/ingress-nginx-controller --timeout=120s

  echo "==> Ingress controller ready"
}

deploy() {
  echo "==> Deploying to Kind cluster..."
  create_secrets
  deploy_ingress
  kubectl apply -k "$ROOT_DIR/deployments/k8s/"
  echo "==> Waiting for infrastructure..."
  kubectl -n "$NAMESPACE" rollout status statefulset/postgres --timeout=120s
  kubectl -n "$NAMESPACE" rollout status deployment/redis --timeout=60s
  kubectl -n "$NAMESPACE" rollout status deployment/minio --timeout=60s
  kubectl -n "$NAMESPACE" rollout status statefulset/kafka --timeout=120s
  kubectl -n "$NAMESPACE" rollout status deployment/whisper --timeout=180s
  kubectl -n "$NAMESPACE" rollout status deployment/piper-tts --timeout=180s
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
  echo "==> Ingress:"
  kubectl -n "$NAMESPACE" get ingress
  echo ""
  echo "==> Ingress Controller:"
  kubectl -n ingress-nginx get pods
  echo ""
  echo "==> Access (via Ingress):"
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
