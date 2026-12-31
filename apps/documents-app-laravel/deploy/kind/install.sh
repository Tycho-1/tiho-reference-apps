#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
NAMESPACE=documents-app-laravel
IMAGE=documents-app-laravel:0.1.4
KIND_CLUSTER="${KIND_CLUSTER:-tiho-test}"
CHART_VERSION="${CHART_VERSION:-0.1.1}"
LOCAL="$ROOT/deploy/kind/values.local.yaml"
HELM_ARGS=()

cd "$ROOT"

if [[ -n "${CHART:-}" ]]; then
  if [[ ! -f "$CHART/Chart.yaml" ]]; then
    echo "Laravel chart not found at $CHART" >&2
    exit 1
  fi
else
  helm repo add tycho-1 https://tycho-1.github.io/helm-charts/ --force-update >/dev/null
  helm repo update tycho-1 >/dev/null
  CHART=tycho-1/laravel
  HELM_ARGS+=(--version "$CHART_VERSION")
fi

if ! kind get clusters 2>/dev/null | grep -qx "$KIND_CLUSTER"; then
  echo "kind cluster '$KIND_CLUSTER' is not running. Start it, or set KIND_CLUSTER." >&2
  exit 1
fi

docker build -t "$IMAGE" "$ROOT"
kind load docker-image "$IMAGE" --name "$KIND_CLUSTER"

kubectl apply -f "$ROOT/deploy/kind/data.yaml"
kubectl -n "$NAMESPACE" rollout status deployment/postgres --timeout=180s
kubectl -n "$NAMESPACE" rollout status deployment/redis --timeout=180s

if [[ ! -f "$LOCAL" ]]; then
  key="base64:$(openssl rand -base64 32)"
  cat > "$LOCAL" <<EOF
secret:
  stringData:
    APP_KEY: "${key}"
EOF
  echo "Wrote $LOCAL"
fi

helm upgrade --install documents-app-laravel "$CHART" \
  --namespace "$NAMESPACE" \
  --create-namespace \
  --values "$ROOT/deploy/kind/values.yaml" \
  --values "$LOCAL" \
  "${HELM_ARGS[@]}" \
  --wait \
  --timeout 10m

echo
echo "Release is up. Forward the web Service with:"
echo "  kubectl -n $NAMESPACE port-forward svc/documents-app-laravel 8080:80"
echo "Then open http://127.0.0.1:8080"
echo "  curl -s http://127.0.0.1:8080/up"
echo "  curl -s -X POST http://127.0.0.1:8080/api/documents -H 'Content-Type: application/json' -H 'Accept: application/json' -d '{\"title\":\"Policy\",\"body\":\"Hello from the cluster\"}'"
