# Payment Gateway Service

A robust payment gateway service built with Go, featuring wallet management, transaction processing, and event streaming with Kafka.

## Features

- Wallet creation and management
- Payment reservation and release
- Transaction processing with proper validation
- Event streaming with Apache Kafka
- RESTful API with proper error handling
- Database integration with PostgreSQL
- Structured logging and metrics collection

## Quick Start

### Prerequisites

1. Go 1.24+
2. Docker (for Kafka setup)
3. PostgreSQL database

### Running the Service

1. **Start Kafka** (using Docker):
   ```bash
   # Windows
   scripts\start-kafka-docker.bat
   
   # Mac/Linux
   ./scripts/start-kafka-docker.sh
   ```

2. **Build the service**:
   ```bash
   go build
   ```

3. **Run the service**:
   ```bash
   ./payment-gateway-service
   ```

## Project Structure

```
.
├── cmd/
│   └── kafka-test/          # Kafka connectivity test tools
├── config/                   # Configuration management
├── constants/                # Application constants
├── database/                # Database connection and utilities
├── handlers/                # HTTP request handlers
├── metrics/                  # Metrics collection
├── middleware/               # HTTP middleware
├── models/                   # Data models
├── scripts/                  # Kafka setup and management scripts
├── services/                # Business logic services
├── utils/                    # Utility functions
└── ...
```

## Kafka Management

All Kafka-related scripts and configuration files are organized in the `scripts` directory:

- **Docker Setup**: Quick start with Docker (recommended for development)
- **Manual Setup**: Advanced configuration for production use
- **Management Tools**: Scripts for starting, stopping, and managing Kafka

See [KAFKA_MANAGEMENT_GUIDE.md](KAFKA_MANAGEMENT_GUIDE.md) for detailed instructions.

## API Endpoints

- `GET /health` - Health check endpoint
- `POST /wallets/{userId}` - Create a new wallet
- `GET /wallets/{userId}` - Get wallet details
- `POST /wallets/{userId}/reserve` - Reserve payment funds
- `POST /transactions/{orderId}/release` - Release reserved funds
- `POST /transactions/{orderId}/cancel` - Cancel a reserved transaction
- `GET /transactions/{orderId}` - Get transaction details

## Configuration

The service can be configured using environment variables:

- `DB_SOURCE` - PostgreSQL connection string
- `SERVER_ADDRESS` - Server address (default: ":8080")
- `KAFKA_BROKERS` - Kafka broker addresses (default: "localhost:9093")

## Testing

Run tests with:
```bash
go test ./...
```

## Documentation

- [IMPROVEMENTS_SUMMARY.md](IMPROVEMENTS_SUMMARY.md) - Summary of all improvements made
- [KAFKA_MANAGEMENT_GUIDE.md](KAFKA_MANAGEMENT_GUIDE.md) - Detailed Kafka management guide
- [KAFKA_SETUP.md](KAFKA_SETUP.md) - Kafka setup and troubleshooting guide
- Individual Go files contain detailed API documentation

## Contributing

1. Fork the repository
2. Create your feature branch
3. Commit your changes
4. Push to the branch
5. Create a new Pull Request

## License

MIT License