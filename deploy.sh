#!/bin/bash

echo "Deploying Infrastructure..."
kubectl apply -f k8s/infra/postgres.yaml
kubectl apply -f k8s/infra/redis.yaml
kubectl apply -f k8s/infra/kafka.yaml
kubectl apply -f k8s/infra/zipkin.yaml

echo "Waiting for infrastructure to be ready..."
sleep 10

echo "Deploying Services..."
kubectl apply -f k8s/services/configmap.yaml
kubectl apply -f k8s/services/order-management.yaml
kubectl apply -f k8s/services/payment-gateway.yaml
kubectl apply -f k8s/services/qr-code-service.yaml
kubectl apply -f k8s/services/notification-service.yaml
kubectl apply -f k8s/services/chat-integration-service.yaml
kubectl apply -f k8s/services/nginx.yaml

echo "Deployment Complete!"
echo "Access the API Gateway at http://localhost:30080"
