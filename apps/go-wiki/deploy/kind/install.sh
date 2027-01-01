#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
NAMESPACE=go-wiki
IMAGE_NAME=gowiki
VERSION="$(<"$ROOT/VERSION")"
KUBE_CONTEXT=""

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

resolve_kind_cluster

docker build --provenance=false -t "$IMAGE_NAME:local" "$ROOT"
image_id="$(docker image inspect --format '{{.Id}}' "$IMAGE_NAME:local")"
image_id="${image_id#sha256:}"
TAG="${VERSION}-${image_id:0:12}"
IMAGE="$IMAGE_NAME:$TAG"
docker tag "$IMAGE_NAME:local" "$IMAGE"
kind load docker-image "$IMAGE" --name "$KIND_CLUSTER"

helm upgrade --install go-wiki "$ROOT/deploy/kind/chart" \
  --kube-context "$KUBE_CONTEXT" \
  --namespace "$NAMESPACE" \
  --create-namespace \
  --values "$ROOT/deploy/kind/values.yaml" \
  --set-string image.tag="$TAG" \
  --wait \
  --timeout 10m

echo
echo "Release is up on Kind cluster '$KIND_CLUSTER' (context $KUBE_CONTEXT). Forward the Service with:"
echo "  kubectl --context $KUBE_CONTEXT -n $NAMESPACE port-forward svc/go-wiki 8083:8080"
echo "Then open http://127.0.0.1:8083/"
echo "  curl -s http://127.0.0.1:8083/healthz"
echo "Traces (debug exporter):"
echo "  kubectl --context $KUBE_CONTEXT -n $NAMESPACE logs deploy/go-wiki-otel-collector -f"
echo "Remove the release:"
echo "  KIND_CLUSTER=$KIND_CLUSTER $(dirname "$0")/uninstall.sh"