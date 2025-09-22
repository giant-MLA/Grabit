# Kafka Setup and Testing Guide

## Common Kafka Issues and Solutions

### 1. "Group Coordinator Not Available" Error

This error typically occurs when:
1. Kafka has just started and is still initializing
2. The `__consumer_offsets` topic hasn't been created yet
3. **Replication factor mismatch (most common cause)**
4. ZooKeeper issues (if using ZooKeeper mode)

### 2. Solutions

#### Option A: Fix Replication Factor (Most Important Fix)
The most common cause is that Kafka is configured for a replication factor higher than the number of available brokers.

If you're running a single broker setup, you need to set these properties in your `server.properties`:

```properties
# Internal topic settings for single broker
offsets.topic.replication.factor=1
transaction.state.log.replication.factor=1
transaction.state.log.min.isr=1
```

## Quick Start with Docker (Recommended)

The easiest way to get Kafka running for development is with Docker:

### Prerequisites
1. Install Docker Desktop from https://www.docker.com/products/docker-desktop
2. Ensure Docker is running

### Start Kafka
```bash
# On Windows
scripts\start-kafka-docker.bat

# On Mac/Linux
./scripts/start-kafka-docker.sh
```

### Stop Kafka
```bash
# On Windows
scripts\stop-kafka-docker.bat

# On Mac/Linux
./scripts/stop-kafka-docker.sh
```

This will start Kafka in KRaft mode (no ZooKeeper) on `localhost:9093`.

## Modern Kafka Setup (KRaft Mode - No ZooKeeper)

### Why Use KRaft Mode?
- Eliminates the need for ZooKeeper
- Simplifies deployment
- Better performance
- Native Kafka metadata management

### Setup Instructions

1. **Create the configuration file** (`scripts/kafka-kraft-single.properties`):
   ```properties
   # Broker and Controller Roles
   process.roles=broker,controller
   node.id=1
   
   # Listeners
   listeners=PLAINTEXT://:9092,CONTROLLER://:9093
   advertised.listeners=PLAINTEXT://localhost:9092
   listener.security.protocol.map=PLAINTEXT:PLAINTEXT,CONTROLLER:PLAINTEXT
   
   # Controller settings
   controller.quorum.voters=1@localhost:9093
   controller.listener.names=CONTROLLER
   
   # Log directories
   log.dirs=./kafka-logs
   
   # Replication settings for single node
   offsets.topic.replication.factor=1
   transaction.state.log.replication.factor=1
   transaction.state.log.min.isr=1
   ```

2. **Generate a cluster ID**:
   ```bash
   bin/kafka-storage.sh random-uuid
   ```

3. **Format the storage** (first time only):
   ```bash
   bin/kafka-storage.sh format -t <cluster-id> -c scripts/kraft-server.properties
   ```

4. **Start Kafka**:
   ```bash
   bin/kafka-server-start.sh scripts/kraft-server.properties
   ```

### Windows Setup
We've provided batch scripts in the `scripts` directory:
- `scripts/setup-kafka-kraft.bat`: Creates KRaft configuration
- `scripts/setup-kafka-complete.bat`: Complete setup including cluster ID generation and formatting

## Traditional Kafka Setup (With ZooKeeper)

#### Option B: Wait and Retry
Kafka usually resolves this automatically within a minute or two after startup.

#### Option C: Pre-create Topics
You can pre-create the required topics using Kafka's command-line tools:

```bash
# Create the payment-events topic
kafka-topics.sh --create --topic payment-events --bootstrap-server localhost:9092 --partitions 3 --replication-factor 1

# List topics to verify
kafka-topics.sh --list --bootstrap-server localhost:9092
```

#### Option D: Send a Test Message First
Sometimes sending a message first helps initialize the topic:

```bash
# Send a test message
echo '{"test": "initial message"}' | kafka-console-producer.sh --topic payment-events --bootstrap-server localhost:9092
```

## Testing with Our Tools

### 1. Test Producer Connection
```bash
./kafka-test.exe producer
```

### 2. Test Consumer Connection
```bash
./kafka-test.exe consumer
```

## Docker Setup (KRaft Mode)

For Docker with KRaft mode (no ZooKeeper):

```yaml
version: '3'
services:
  kafka:
    image: confluentinc/cp-kafka:latest
    ports:
      - "9093:9092"
    environment:
      KAFKA_PROCESS_ROLES: 'broker,controller'
      KAFKA_NODE_ID: 1
      KAFKA_CONTROLLER_QUORUM_VOTERS: '1@localhost:9093'
      KAFKA_LISTENERS: 'PLAINTEXT://:9092,CONTROLLER://:9093'
      KAFKA_ADVERTISED_LISTENERS: 'PLAINTEXT://localhost:9093'
      KAFKA_LISTENER_SECURITY_PROTOCOL_MAP: 'CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT'
      KAFKA_CONTROLLER_LISTENER_NAMES: 'CONTROLLER'
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
      KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR: 1
      KAFKA_TRANSACTION_STATE_LOG_MIN_ISR: 1
      KAFKA_LOG_DIRS: '/tmp/kraft-combined-logs'
    volumes:
      - ./data:/tmp/kraft-combined-logs
```

## Troubleshooting Tips

1. **Check if Kafka is running**:
   ```bash
   telnet localhost 9093
   ```

2. **Check Kafka logs**:
   Look for any error messages in the Kafka server logs.

3. **Verify configuration**:
   Make sure your `server.properties` file has the correct settings:
   ```
   listeners=PLAINTEXT://localhost:9092
   advertised.listeners=PLAINTEXT://localhost:9093
   offsets.topic.replication.factor=1
   transaction.state.log.replication.factor=1
   transaction.state.log.min.isr=1
   ```

4. **Restart Kafka**:
   Sometimes a simple restart resolves coordinator issues.

5. **Check broker count**:
   Ensure the replication factor doesn't exceed the number of brokers:
   ```bash
   kafka-broker-api-versions.sh --bootstrap-server localhost:9093
   ```

## Configuration Files

We've provided configuration files for different setups in the `scripts` directory:
- `scripts/kafka-single-broker.properties`: Traditional mode with single broker
- `scripts/kafka-kraft-single.properties`: KRaft mode configuration
- `scripts/setup-kafka.sh`: Unix setup script (traditional mode)
- `scripts/setup-kafka.bat`: Windows setup script (traditional mode)
- `scripts/setup-kafka-kraft.bat`: Windows setup script (KRaft mode)
- `scripts/setup-kafka-complete.bat`: Complete Windows setup (KRaft mode with formatting)
- `scripts/docker-compose.yml`: Docker setup for easy Kafka deployment
- `scripts/start-kafka-docker.bat`: Script to start Kafka with Docker
- `scripts/stop-kafka-docker.bat`: Script to stop Kafka with Docker

Use these files to properly configure your Kafka instance for your specific setup.