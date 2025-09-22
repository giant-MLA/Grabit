# Payment Gateway Service - Kafka Management Guide

This guide explains how to use the organized Kafka management scripts to set up and run Kafka for the payment gateway service.

## Directory Structure

All Kafka-related scripts and configuration files are now organized in the `scripts` directory:

```
scripts/
├── docker-compose.yml              # Docker setup for Kafka KRaft mode
├── kafka-kraft-single.properties   # Kafka KRaft mode configuration
├── kafka-single-broker.properties  # Kafka traditional mode configuration
├── README.md                       # Documentation for scripts directory
├── setup-kafka-complete.bat        # Complete Windows setup (KRaft mode)
├── setup-kafka-kraft.bat           # Windows setup (KRaft mode)
├── setup-kafka.bat                 # Windows setup (traditional mode)
├── setup-kafka.sh                  # Unix setup (traditional mode)
├── start-kafka-docker.bat          # Start Kafka with Docker (Windows)
├── start-kafka-docker.sh           # Start Kafka with Docker (Unix)
├── stop-kafka-docker.bat           # Stop Kafka container (Windows)
└── stop-kafka-docker.sh            # Stop Kafka container (Unix)
```

## Quick Start (Recommended Approach)

The easiest way to get Kafka running for development is with Docker:

### Windows
```cmd
scripts\start-kafka-docker.bat
```

### Mac/Linux
```bash
./scripts/start-kafka-docker.sh
```

This will:
1. Start Kafka in KRaft mode (no ZooKeeper)
2. Expose Kafka on `localhost:9093`
3. Automatically create required directories and configuration

To stop Kafka:
```cmd
scripts\stop-kafka-docker.bat
```
or
```bash
./scripts/stop-kafka-docker.sh
```

## Manual Setup Options

### Option 1: KRaft Mode (Modern Approach - No ZooKeeper)

#### Windows
```cmd
scripts\setup-kafka-kraft.bat
```

This creates the KRaft configuration file and provides instructions for:
1. Generating a cluster ID
2. Formatting storage
3. Starting Kafka

#### Unix/Linux
```bash
./scripts/setup-kafka-kraft.sh
```

### Option 2: Traditional Mode (With ZooKeeper)

#### Windows
```cmd
scripts\setup-kafka.bat
```

#### Unix/Linux
```bash
./scripts/setup-kafka.sh
```

## Testing Kafka Connectivity

After starting Kafka, you can test the connection using the provided test tools:

1. **Test Producer Connection**:
   ```bash
   cd cmd\kafka-test
   go build
   .\kafka-test.exe producer
   ```

2. **Test Consumer Connection**:
   ```bash
   .\kafka-test.exe consumer
   ```

## Configuration Details

### KRaft Mode Configuration
The KRaft mode configuration (`kafka-kraft-single.properties`) includes:
- Single broker/controller setup
- Proper replication factors for single-node deployment
- Correct listener configurations
- Optimized settings for development

### Traditional Mode Configuration
The traditional mode configuration (`kafka-single-broker.properties`) includes:
- Single broker setup
- Proper replication factors
- Correct listener configurations

## Troubleshooting

### Common Issues and Solutions

1. **Port Conflicts**: 
   - The Docker setup uses port 9093 to avoid conflicts with locally installed Kafka

2. **"Group Coordinator Not Available" Errors**:
   - This is resolved by using proper replication factors (set to 1 for single broker)

3. **Topic Creation Issues**:
   - Kafka will automatically create topics when messages are published
   - The default topic for payment events is `payment-events`

### Checking Kafka Status

```bash
# Check if Kafka is running
telnet localhost 9093

# Check Docker containers
docker ps

# View Kafka logs
docker logs kafka-payment-gateway
```

## Integration with Payment Gateway Service

The payment gateway service is configured to:
- Connect to Kafka at `localhost:9093`
- Use the `payment-events` topic for transaction events
- Automatically handle topic creation
- Publish events for reserved payments, released funds, and cancelled transactions

## Best Practices

1. **Development**: Use the Docker-based setup for quick and easy development
2. **Production**: Consider using the manual setup with proper security configurations
3. **Monitoring**: Regularly check Kafka logs for any issues
4. **Backup**: Ensure proper backup strategies for production deployments
5. **Security**: In production, configure authentication and encryption

## Next Steps

1. Start Kafka using the Docker approach
2. Test connectivity with the provided tools
3. Start the payment gateway service
4. Test the full integration by processing payment transactions

The organized scripts make it much easier to manage Kafka setup and ensure consistent configuration across different environments.