#!/bin/bash

echo "Starting Kafka using Docker..."

# Check if Docker is installed
if ! command -v docker &> /dev/null
then
    echo "Docker is not installed or not in PATH"
    echo "Please install Docker from https://www.docker.com/products/docker-desktop"
    exit 1
fi

# Create data directory if it doesn't exist
mkdir -p kafka-data

# Start Kafka using Docker Compose
echo "Starting Kafka container..."
docker-compose up -d

if [ $? -eq 0 ]; then
    echo "Kafka is starting..."
    echo ""
    echo "To check if Kafka is running:"
    echo "  docker-compose logs -f"
    echo ""
    echo "To stop Kafka:"
    echo "  ./stop-kafka-docker.sh"
    echo ""
    echo "Kafka should be available at localhost:9092"
else
    echo "Failed to start Kafka"
    exit 1
fi