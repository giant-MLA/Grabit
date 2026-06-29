#!/bin/bash
# Build all service images and (optionally) load them into a local cluster.
#
# Usage:
#   ./build-images.sh                          # build only (podman if available, else docker)
#   CLUSTER_TOOL=kind ./build-images.sh        # also `kind load docker-image` each one
#   CLUSTER_TOOL=minikube ./build-images.sh    # also `minikube image load`
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

if ! command -v podman >/dev/null 2>&1 && ! command -v docker >/dev/null 2>&1; then
  echo "ERROR: neither podman nor docker is installed" >&2
  exit 1
fi

if command -v podman >/dev/null 2>&1; then
  BUILDER=podman
else
  BUILDER=docker
fi

echo "▶ Using container engine: ${BUILDER}"

build_one() {
  local image_name="$1" context="$2" dockerfile="$3"
  echo "▶ Building ${image_name} from ${context}…"
  ${BUILDER} build -t "${image_name}:latest" -f "${context}/${dockerfile}" "${context}"
}

# Image names match the k8s manifests
build_one order-management-service  order-management-service  Dockerfile.order-management
build_one payment-gateway-service   payment-gateway-service   Dockerfile.payment-gateway
build_one qr-code-service           qr-code-service           Dockerfile.qr-code-service
build_one notification-service      notification-service      Dockerfile.notification-service
build_one chat-integration-service  chat-integration-service  Dockerfile.chat-integration

case "${CLUSTER_TOOL:-}" in
  kind)
    command -v kind >/dev/null 2>&1 || { echo "kind not installed"; exit 1; }
    for img in order-management-service payment-gateway-service qr-code-service notification-service chat-integration-service; do
      echo "▶ kind load: ${img}"
      kind load docker-image "${img}:latest"
    done
    ;;
  minikube)
    command -v minikube >/dev/null 2>&1 || { echo "minikube not installed"; exit 1; }
    for img in order-management-service payment-gateway-service qr-code-service notification-service chat-integration-service; do
      echo "▶ minikube load: ${img}"
      minikube image load "${img}:latest"
    done
    ;;
esac

echo "✅ All images built successfully."
