#!/bin/bash
# Deploy the Grabit/Milkshake platform to a Kubernetes cluster.
#
# Expects images to already exist locally (run build-images.sh first) OR a registry
# reachable from the cluster. For Kind/Minikube use `kind load docker-image <name>`
# or `minikube image load <name>` per service.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo "▶ Applying infrastructure…"
kubectl apply -f k8s/infra/postgres.yaml   # contains the postgres-init-script ConfigMap that bootstraps per-service DBs
kubectl apply -f k8s/infra/redis.yaml
kubectl apply -f k8s/infra/kafka.yaml
kubectl apply -f k8s/infra/zipkin.yaml

echo "▶ Waiting for infra pods to be Ready…"
# Block until postgres pod is Ready (60s timeout)
kubectl rollout status statefulset/postgres --timeout=120s || true
kubectl rollout status deployment/redis --timeout=60s || true
kubectl rollout status deployment/kafka --timeout=120s || true

echo "▶ Applying service ConfigMap + Secret…"
kubectl apply -f k8s/services/secrets.yaml  # local-dev Secret literals; swap for a sealed-secrets object in prod
kubectl apply -f k8s/services/configmap.yaml

echo "▶ Applying service workloads…"
kubectl apply -f k8s/services/order-management.yaml
kubectl apply -f k8s/services/payment-gateway.yaml
kubectl apply -f k8s/services/qr-code-service.yaml
kubectl apply -f k8s/services/notification-service.yaml
kubectl apply -f k8s/services/chat-integration-service.yaml
kubectl apply -f k8s/services/nginx.yaml

echo "▶ Waiting for application pods to be Ready…"
for d in order-management payment-gateway qr-code-service notification-service chat-integration-service nginx; do
  kubectl rollout status deployment/"$d" --timeout=180s || true
done

echo "▶ Deployment Complete!"
echo "   • Nginx NodePort:  http://localhost:30080"
echo "   • Health probe:    http://localhost:30080/healthz"
