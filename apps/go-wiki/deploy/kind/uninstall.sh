#!/usr/bin/env bash
set -euo pipefail

NAMESPACE=go-wiki
RELEASE=go-wiki
KUBE_CONTEXT=""

resolve_kind_cluster() {
  local clusters=()
  mapfile -t clusters < <(kind get clusters 2>/dev/null || true)

  if [[ ${#clusters[@]} -eq 0 ]]; then
    echo "no Kind cluster is running." >&2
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

if ! helm list --kube-context "$KUBE_CONTEXT" -n "$NAMESPACE" -q | grep -qx "$RELEASE"; then
  echo "Release '$RELEASE' is not installed in namespace '$NAMESPACE' (context $KUBE_CONTEXT)." >&2
  exit 1
fi

helm uninstall "$RELEASE" \
  --kube-context "$KUBE_CONTEXT" \
  --namespace "$NAMESPACE" \
  --wait \
  --timeout 5m

if [[ "${DELETE_NAMESPACE:-}" == "1" ]]; then
  kubectl --context "$KUBE_CONTEXT" delete namespace "$NAMESPACE" --wait=true --timeout=5m
  echo "Removed namespace '$NAMESPACE'."
else
  echo
  echo "Helm release '$RELEASE' removed from namespace '$NAMESPACE'."
  echo "To drop the namespace too: DELETE_NAMESPACE=1 KIND_CLUSTER=$KIND_CLUSTER $0"
fi