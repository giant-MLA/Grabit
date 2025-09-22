#!/bin/bash

echo "Verifying Kafka scripts setup..."

# Check if scripts directory exists
if [ ! -d "scripts" ]; then
    echo "ERROR: scripts directory not found!"
    exit 1
fi

# Check required files
REQUIRED_FILES=(
    "scripts/docker-compose.yml"
    "scripts/start-kafka-docker.sh"
    "scripts/stop-kafka-docker.sh"
    "scripts/setup-kafka-kraft.sh"
    "scripts/setup-kafka-complete.sh"
)

for file in "${REQUIRED_FILES[@]}"; do
    if [ ! -f "$file" ]; then
        echo "ERROR: Required file not found: $file"
        exit 1
    fi
done

echo "All required script files are present."
echo ""
echo "Scripts directory contents:"
ls -la scripts
echo ""
echo "Setup complete! You can now use the scripts in the scripts directory to manage Kafka."