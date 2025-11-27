#!/bin/bash

echo "Building container images with Podman..."

# Build Order Management Service
echo "Building order-management..."
podman build -t order-management:latest -f order-management-service/Dockerfile.order-management ./order-management-service

# Build Payment Gateway Service
echo "Building payment-gateway..."
podman build -t payment-gateway:latest -f payment-gateway-service/Dockerfile.payment-gateway ./payment-gateway-service

# Build QR Code Service
echo "Building qr-code-service..."
podman build -t qr-code-service:latest -f qr-code-service/Dockerfile.qr-code-service ./qr-code-service

# Build Notification Service
echo "Building notification-service..."
podman build -t notification-service:latest -f notification-service/Dockerfile.notification-service ./notification-service

# Build Chat Integration Service
echo "Building chat-integration-service..."
podman build -t chat-integration-service:latest -f chat-integration-service/Dockerfile.chat-integration ./chat-integration-service

echo "All images built successfully!"
echo "Images are now available for Kubernetes deployment."
