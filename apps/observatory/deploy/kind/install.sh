#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
NAMESPACE=observatory
IMAGE_NAME=observatory
VERSION="$(<"$ROOT/VERSION")"
KUBE_CONTEXT=""
DATA_CLAIM=observatory-data

if [[ -z "${OBSERVATORY_DATA:-}" ]]; then
  echo "Set OBSERVATORY_DATA to the directory with stations.csv and the yearly temperature files." >&2
  exit 1
fi
if [[ ! -f "$OBSERVATORY_DATA/stations.csv" ]]; then
  echo "OBSERVATORY_DATA does not contain stations.csv: $OBSERVATORY_DATA" >&2
  exit 1
fi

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

# Scale to zero first so the data claim can be filled before the app starts.
# No --wait here: Kind binds a claim only when a pod uses it, so Helm would wait until it times out.
# The chart lives with the app until a shared chart for stateful web apps exists in helm-charts.
helm upgrade --install observatory "$ROOT/deploy/kind/chart" \
  --kube-context "$KUBE_CONTEXT" \
  --namespace "$NAMESPACE" \
  --create-namespace \
  --values "$ROOT/deploy/kind/values.yaml" \
  --set-string image.tag="$TAG" \
  --set replicaCount=0

kubectl --context "$KUBE_CONTEXT" -n "$NAMESPACE" delete pod observatory-data-loader --ignore-not-found --wait=true
kubectl --context "$KUBE_CONTEXT" -n "$NAMESPACE" apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: observatory-data-loader
spec:
  restartPolicy: Never
  containers:
    - name: loader
      image: busybox:1.37
      command: ["sleep", "3600"]
      volumeMounts:
        - name: data
          mountPath: /data
  volumes:
    - name: data
      persistentVolumeClaim:
        claimName: $DATA_CLAIM
EOF
kubectl --context "$KUBE_CONTEXT" -n "$NAMESPACE" wait --for=condition=Ready pod/observatory-data-loader --timeout=120s
kubectl --context "$KUBE_CONTEXT" -n "$NAMESPACE" cp "$OBSERVATORY_DATA/." observatory-data-loader:/data
kubectl --context "$KUBE_CONTEXT" -n "$NAMESPACE" delete pod observatory-data-loader --wait=true

helm upgrade --install observatory "$ROOT/deploy/kind/chart" \
  --kube-context "$KUBE_CONTEXT" \
  --namespace "$NAMESPACE" \
  --values "$ROOT/deploy/kind/values.yaml" \
  --set-string image.tag="$TAG" \
  --wait \
  --timeout 5m

echo
echo "Release is up on Kind cluster '$KIND_CLUSTER'. Forward the Service with:"
echo "  kubectl --context $KUBE_CONTEXT -n $NAMESPACE port-forward svc/observatory 8082:8080"
echo "Then open http://127.0.0.1:8082/interaction2.html"
echo "  curl -s http://127.0.0.1:8082/healthz"
echo "  curl -s http://127.0.0.1:8082/api/status"
