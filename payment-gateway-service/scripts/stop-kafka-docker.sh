#!/bin/bash

echo "Stopping Kafka Docker container..."

# Check if Docker is installed
if ! command -v docker &> /dev/null
then
    echo "Docker is not installed or not in PATH"
    exit 1
fi

# Stop Kafka using Docker Compose
docker-compose down

if [ $? -eq 0 ]; then
    echo "Kafka container stopped successfully"
else
    echo "Failed to stop Kafka container"
    exit 1
fi