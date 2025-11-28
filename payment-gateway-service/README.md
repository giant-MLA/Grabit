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

## Architecture Overview

```mermaid
graph TD
    A[Client] --> B[API Gateway]
    B --> C[Payment Gateway Service]
    C --> D[(PostgreSQL Database)]
    C --> E[Kafka Message Broker]
    E --> F[Event Consumers]
    
    subgraph PaymentGatewayService
        C --> G[Wallet Service]
        C --> H[Transaction Service]
        C --> I[Validation Layer]
        C --> J[Error Handling]
    end
    
    subgraph ExternalSystems
        F --> K[Fraud Detection]
        F --> L[Analytics]
        F --> M[Notifications]
    end
```

## Payment Lifecycle

```mermaid
sequenceDiagram
    participant U as User
    participant A as API
    participant W as Wallet Service
    participant T as Transaction Service
    participant D as Database
    participant K as Kafka
    
    U->>A: 1. Create Wallet
    A->>W: Create Wallet
    W->>D: Save Wallet
    D-->>W: Wallet Created
    W-->>A: Wallet Response
    A->>U: Wallet Created
    
    U->>A: 2. Reserve Payment
    A->>T: Reserve Payment
    T->>W: Reserve Funds
    W->>D: Update Wallet<br/>(Decrease Balance,<br/>Increase Reserved)
    D-->>W: Wallet Updated
    W-->>T: Funds Reserved
    T->>D: Create Transaction
    D-->>T: Transaction Created
    T->>K: Publish RESERVED Event
    K-->>T: Event Published
    T-->>A: Reservation Success
    A->>U: Payment Reserved
    
    alt Release Funds
        U->>A: 3a. Release Funds
        A->>T: Release Funds
        T->>W: Release Funds
        W->>D: Update Wallet<br/>(Decrease Reserved)
        D-->>W: Wallet Updated
        W-->>T: Funds Released
        T->>D: Update Transaction<br/>Status=COMPLETED
        D-->>T: Transaction Updated
        T->>K: Publish COMPLETED Event
        K-->>T: Event Published
        T-->>A: Release Success
        A->>U: Funds Released
    else Cancel Transaction
        U->>A: 3b. Cancel Transaction
        A->>T: Cancel Transaction
        T->>W: Return Funds
        W->>D: Update Wallet<br/>(Increase Balance,<br/>Decrease Reserved)
        D-->>W: Wallet Updated
        W-->>T: Funds Returned
        T->>D: Update Transaction<br/>Status=CANCELLED
        D-->>T: Transaction Updated
        T->>K: Publish CANCELLED Event
        K-->>T: Event Published
        T-->>A: Cancel Success
        A->>U: Transaction Cancelled
    end
```

## Quick Start

### Prerequisites

1. Go 1.24+
2. Docker (for Kafka setup)
3. PostgreSQL database

### Running the Service

1. **Start Kafka** (using Docker/Podman):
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

## Deployment

This service is part of the Grabit platform and is designed to be deployed via Kubernetes. Please refer to the [root README](../README.md#deployment) for full deployment instructions using the provided `deploy.sh` script.

## Project Structure

```
.
├── cmd/
│   └── kafka-test/          # Kafka connectivity test tools
├── config/                   # Configuration management
├── constants/                # Application constants
├── database/                 # Database connection and utilities
├── handlers/                # HTTP request handlers
├── metrics/                 # Metrics collection
├── middleware/              # HTTP middleware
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

### Health Check
- `GET /health` - Health check endpoint

### Wallet Management
- `POST /wallets/{userId}` - Create a new wallet
- `GET /wallets/{userId}` - Get wallet details

### Transaction Processing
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