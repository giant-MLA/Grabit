# Order Management Service

A robust, scalable service for managing the complete lifecycle of orders in a payment platform. This service handles order creation, payment processing, delivery coordination, and order fulfillment with a focus on security, reliability, and traceability.

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Technology Stack](#technology-stack)
- [Architecture](#architecture)
- [Order Lifecycle](#order-lifecycle)
- [API Endpoints](#api-endpoints)
- [Message Queues](#message-queues)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Installation](#installation)
  - [Configuration](#configuration)
  - [Running the Service](#running-the-service)
- [Testing](#testing)
- [Deployment](#deployment)
- [Monitoring](#monitoring)
- [Security](#security)
- [Contributing](#contributing)
- [License](#license)

## Overview

The Order Management Service is a critical component of the payment platform ecosystem, responsible for orchestrating the complete order lifecycle from creation to fulfillment. It ensures secure payment processing through escrow mechanisms, coordinates delivery logistics, and maintains a comprehensive audit trail of all order events.

## Features

- **Order Lifecycle Management**: Complete management from creation to fulfillment or cancellation
- **Payment Escrow**: Secure payment handling with reserved funds until delivery confirmation
- **State Machine Validation**: Strict enforcement of valid order state transitions
- **Event-Driven Architecture**: Real-time event publishing for order status changes
- **QR Code Generation**: Secure delivery verification through QR codes
- **Redis Caching**: High-performance caching for frequently accessed data
- **Comprehensive Audit Trail**: Detailed history of all order events and status changes
- **Role-Based Access Control**: Fine-grained authorization for buyers, sellers, and admins
- **Distributed Tracing**: End-to-end visibility across service boundaries
- **Database Migrations**: Automated schema management with Flyway
- **Comprehensive Testing**: Unit, integration, and contract tests with high coverage

## Technology Stack

- **Language**: Java 21
- **Framework**: Spring Boot 3.1.5
- **Build Tool**: Maven
- **Database**: PostgreSQL with Flyway for migrations
- **Messaging**: Apache Kafka via Spring Cloud Stream
- **Caching**: Redis
- **Security**: Spring Security with OAuth2 Resource Server
- **API Documentation**: OpenAPI/Springdoc
- **Monitoring**: Micrometer with Prometheus and Zipkin
- **Testing**: JUnit 5, Testcontainers, Mockito, AssertJ
- **Code Quality**: JaCoCo for coverage, SonarQube integration
- **QR Codes**: ZXing library

## Architecture

The service follows a hexagonal (ports and adapters) architecture with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────────┐
│                    API Layer (REST)                         │
├─────────────────────────────────────────────────────────────┤
│                   Service Layer                             │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐ │
│  │ OrderService│  │ OrderStateMachine│  │ EventPublisher  │ │
│  └─────────────┘  └─────────────┘  └─────────────────────┘ │
├─────────────────────────────────────────────────────────────┤
│                   Repository Layer                          │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐ │
│  │ OrderRepo   │  │ PaymentRepo │  │ QrCodeRepository    │ │
│  └─────────────┘  └─────────────┘  └─────────────────────┘ │
├─────────────────────────────────────────────────────────────┤
│                    External Systems                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐ │
│  │   Kafka     │  │   Redis     │  │   PostgreSQL        │ │
│  └─────────────┘  └─────────────┘  └─────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

## Order Lifecycle

The order management service implements a comprehensive state machine to ensure valid transitions:

```mermaid
stateDiagram-v2
    [*] --> CREATED
    CREATED --> PAYMENT_RESERVED: Payment reserved
    CREATED --> CANCELLED: Order cancelled
    PAYMENT_RESERVED --> AWAITING_BUYER_CONFIRMATION: Delivery details provided
    PAYMENT_RESERVED --> CANCELLED: Order cancelled
    AWAITING_BUYER_CONFIRMATION --> CONFIRMED: Buyer confirms
    AWAITING_BUYER_CONFIRMATION --> CANCELLED: Order cancelled
    AWAITING_BUYER_CONFIRMATION --> EXPIRED: Time limit exceeded
    CONFIRMED --> QR_GENERATED: QR code created
    CONFIRMED --> CANCELLED: Order cancelled
    QR_GENERATED --> SHIPPED: Item shipped
    QR_GENERATED --> CANCELLED: Order cancelled
    QR_GENERATED --> EXPIRED: Time limit exceeded
    SHIPPED --> DELIVERED: Delivery confirmed
    SHIPPED --> CANCELLED: Order cancelled
    DELIVERED --> REFUNDED: Refund processed
    CANCELLED --> [*]
    REFUNDED --> [*]
    EXPIRED --> [*]
```

## API Endpoints

### Order Management

- `POST /api/orders` - Create a new order
- `GET /api/orders/{orderId}` - Get order details
- `GET /api/orders` - List orders for a user
- `PUT /api/orders/{orderId}/delivery` - Update delivery details
- `POST /api/orders/{orderId}/confirm` - Confirm order
- `POST /api/orders/{orderId}/complete` - Complete order with QR code
- `POST /api/orders/{orderId}/cancel` - Cancel order
- `POST /api/orders/{orderId}/refund` - Refund order (admin/seller)

### Health and Monitoring

- `GET /actuator/health` - Health status
- `GET /actuator/info` - Application information
- `GET /actuator/metrics` - Application metrics
- `GET /swagger-ui.html` - API documentation

## Message Queues

### Consumed Events

- **Payment Events** (`payment-events`): Processes payment status updates (RESERVED, COMPLETED, CANCELLED)

### Published Events

- **Order Events** (`orderEvents`): Publishes all order status changes for downstream services

## Getting Started

### Prerequisites

- Java 21 JDK
- Maven 3.8+
- PostgreSQL 14+
- Apache Kafka
- Redis
- Docker (for running dependencies in containers)

### Installation

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd order-management-service
   ```

2. Build the project:
   ```bash
   mvn clean install
   ```

### Configuration

The service is configured through `application.yml`. Key configuration properties include:

- Database connection details
- Kafka broker addresses
- Redis connection details
- JWT secret for token validation
- Flyway migration settings

Environment-specific configurations can be activated using Spring profiles:
- `dev` - Development environment
- `prod` - Production environment

### Running the Service

**Option 1: With Kubernetes (Recommended)**

1. Deploy infrastructure using the root deployment script:
   ```bash
   cd ..
   ./deploy.sh
   ```

2. Run the service locally (connects to K8s infrastructure):
   ```bash
   mvn spring-boot:run
   ```

   Or with a specific profile:
   ```bash
   mvn spring-boot:run -Dspring-boot.run.profiles=dev
   ```

**Option 2: Standalone for Development**

1. Start dependencies (PostgreSQL, Kafka, Redis) using Podman:
   ```bash
   # Start PostgreSQL
   podman run -d --name postgres -e POSTGRES_PASSWORD=admin -p 5432:5432 postgres:15
   
   # Start Redis
   podman run -d --name redis -p 6379:6379 redis:7
   
   # Start Kafka (requires more setup - see root README)
   ```

2. Run the service:
   ```bash
   mvn spring-boot:run
   ```

3. The service will be available at `http://localhost:8085`

## Testing

The project includes comprehensive tests:

- **Unit Tests**: Test individual components in isolation
- **Integration Tests**: Test the interaction between components
- **Contract Tests**: Verify API contracts with consumers

Run tests with:
```bash
# Run all tests
mvn test

# Run integration tests only
mvn failsafe:integration-test

# Run with specific profile
mvn test -P test
```

## Deployment

### Kubernetes (Recommended)

This service is part of the Grabit platform and is designed to be deployed via Kubernetes. Please refer to the [root README](../README.md#deployment) for full deployment instructions using the provided `deploy.sh` script.

### Manual / Local Deployment

1. **Build the JAR**:
   ```bash
   mvn clean package
   ```

2. **Run the JAR**:
   ```bash
   java -jar target/order-management-service-1.0-SNAPSHOT.jar
   ```

3. **Docker deployment**:
   ```bash
   # Using Podman
   podman build -t order-management-service -f Dockerfile.order-management .
   podman run -p 8085:8085 order-management-service
   
   # Using Docker
   docker build -t order-management-service -f Dockerfile.order-management .
   docker run -p 8085:8085 order-management-service
   ```

## Monitoring

The service exposes several monitoring endpoints:

- **Health**: `/actuator/health` - Overall service health
- **Metrics**: `/actuator/metrics` - Application metrics
- **Tracing**: Distributed tracing with Zipkin integration
- **Logging**: Structured logging with configurable levels

## Security

Security is implemented through:

- **OAuth2 Resource Server**: JWT token validation
- **Role-Based Access Control**: Fine-grained authorization with @PreAuthorize
- **Input Validation**: Request validation with Bean Validation
- **SQL Injection Protection**: JPA repository patterns
- **Secure Communication**: HTTPS/TLS in production

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for your changes
5. Ensure all tests pass
6. Submit a pull request

Please follow the existing code style and include comprehensive tests with your changes.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.