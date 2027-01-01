#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
NAMESPACE=documents-app-laravel
IMAGE_NAME=documents-app-laravel
VERSION="$(<"$ROOT/VERSION")"
CHART_VERSION="${CHART_VERSION:-0.1.1}"
LOCAL="$ROOT/deploy/kind/values.local.yaml"
HELM_ARGS=()
KUBE_CONTEXT=""

cd "$ROOT"

resolve_kind_cluster() {
  local clusters=()
  mapfile -t clusters < <(kind get clusters 2>/dev/null || true)

  if [[ ${#clusters[@]} -eq 0 ]]; then
    echo "no Kind cluster is running. Use an existing one or create Kind outside this repo." >&2
    exit 1
  fi

  if [[ -n "${KIND_CLUSTER:-}" ]]; then
    :
  elif grep -qx kind < <(printf '%s\n' "${clusters[@]}"); then
    KIND_CLUSTER=kind
  elif [[ ${#clusters[@]} -eq 1 ]]; then
    KIND_CLUSTER="${clusters[0]}"
  else
    echo "several Kind clusters are running: ${clusters[*]}" >&2
    echo "Set KIND_CLUSTER, for example: KIND_CLUSTER=${clusters[0]} $0" >&2
    exit 1
  fi

  if ! grep -qx "$KIND_CLUSTER" < <(printf '%s\n' "${clusters[@]}"); then
    echo "kind cluster '$KIND_CLUSTER' is not running. Running: ${clusters[*]}" >&2
    exit 1
  fi

  KUBE_CONTEXT="kind-${KIND_CLUSTER}"
}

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

resolve_kind_cluster

if ! kubectl --context "$KUBE_CONTEXT" get crd clusters.postgresql.cnpg.io >/dev/null 2>&1; then
  echo "CloudNativePG is not installed on Kind cluster '$KIND_CLUSTER'." >&2
  echo "Install the operator (see \"kind and the Laravel chart\" in README.md), then rerun this script." >&2
  exit 1
fi

# The tag follows the image content. New code gets a new tag, so Kubernetes replaces the pods.
# With a fixed tag the pod template stays the same and the old code keeps running.
# Provenance is off because it puts the build time in the image ID.
docker build --provenance=false -t "$IMAGE_NAME:local" "$ROOT"
image_id="$(docker image inspect --format '{{.Id}}' "$IMAGE_NAME:local")"
image_id="${image_id#sha256:}"
TAG="${VERSION}-${image_id:0:12}"
IMAGE="$IMAGE_NAME:$TAG"
docker tag "$IMAGE_NAME:local" "$IMAGE"
kind load docker-image "$IMAGE" --name "$KIND_CLUSTER"

kubectl --context "$KUBE_CONTEXT" apply -f "$ROOT/deploy/kind/cnpg/namespace.yaml"
kubectl --context "$KUBE_CONTEXT" apply -f "$ROOT/deploy/kind/cnpg/credentials-secrets.yaml"
kubectl --context "$KUBE_CONTEXT" apply -f "$ROOT/deploy/kind/cnpg/cluster.yaml"
kubectl --context "$KUBE_CONTEXT" apply -f "$ROOT/deploy/kind/data.yaml"
kubectl --context "$KUBE_CONTEXT" -n cnpg-documents wait --for=condition=Ready cluster/documents --timeout=300s
kubectl --context "$KUBE_CONTEXT" -n "$NAMESPACE" rollout status deployment/redis --timeout=180s

# Previous Kind installs ran Postgres as a Deployment in the app namespace.
kubectl --context "$KUBE_CONTEXT" -n "$NAMESPACE" delete deployment/postgres service/postgres --ignore-not-found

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
  --kube-context "$KUBE_CONTEXT" \
  --namespace "$NAMESPACE" \
  --create-namespace \
  --values "$ROOT/deploy/kind/values.yaml" \
  --values "$LOCAL" \
  --set-string image.tag="$TAG" \
  "${HELM_ARGS[@]}" \
  --wait \
  --timeout 10m

echo
echo "Release is up on Kind cluster '$KIND_CLUSTER'. Forward the web Service with:"
echo "  kubectl --context $KUBE_CONTEXT -n $NAMESPACE port-forward svc/documents-app-laravel 8080:80"
echo "Then open http://127.0.0.1:8080"
echo "  curl -s http://127.0.0.1:8080/up"
echo "  curl -s -X POST http://127.0.0.1:8080/api/documents -H 'Content-Type: application/json' -H 'Accept: application/json' -d '{\"title\":\"Policy\",\"body\":\"Hello from the cluster\"}'"
