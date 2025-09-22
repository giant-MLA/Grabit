# Kafka Scripts Directory

This directory contains all the scripts and configuration files needed to set up and run Kafka for the payment gateway service.

## Docker-Based Setup (Recommended)

### Quick Start
1. Install Docker Desktop from https://www.docker.com/products/docker-desktop
2. Run `start-kafka-docker.bat` (Windows) or `./start-kafka-docker.sh` (Mac/Linux)
3. Kafka will be available at `localhost:9093`

### Scripts
- `start-kafka-docker.bat` / `start-kafka-docker.sh` - Start Kafka using Docker
- `stop-kafka-docker.bat` / `stop-kafka-docker.sh` - Stop Kafka container

## Configuration Files
- `docker-compose.yml` - Docker Compose configuration for Kafka KRaft mode
- `kafka-kraft-single.properties` - Kafka configuration for KRaft mode (single broker)
- `kafka-single-broker.properties` - Kafka configuration for traditional mode (single broker)

## Manual Setup Scripts (Windows)

### KRaft Mode Setup
- `setup-kafka-kraft.bat` - Creates KRaft configuration file
- `setup-kafka-complete.bat` - Complete setup including cluster ID generation and formatting

### Traditional Mode Setup
- `setup-kafka.bat` - Creates traditional Kafka configuration
- `setup-kafka.sh` - Unix equivalent of setup-kafka.bat

## Usage Instructions

### For Development (Docker - Recommended)
1. Ensure Docker is running
2. Execute `start-kafka-docker.bat` (Windows) or `./start-kafka-docker.sh` (Mac/Linux)
3. Kafka will start and be available at `localhost:9093`

### For Production/Advanced Use
1. Use the appropriate setup script for your environment
2. Follow the manual configuration steps in the main documentation

## Notes
- All scripts are configured to work with the payment gateway service
- Kafka topics will be created automatically when messages are published
- The default topic for payment events is `payment-events`