# Grabit Payment Platform

A comprehensive payment platform system built with microservices architecture, designed to handle secure payment processing, order management, and QR code generation for seamless transactions.

## Table of Contents

- [Overview](#overview)
- [System Architecture](#system-architecture)
- [Services](#services)
  - [Order Management Service](#order-management-service)
  - [Payment Gateway Service](#payment-gateway-service)
  - [QR Code Service](#qr-code-service)
  - [Notification Service](#notification-service)
  - [Chat Integration Service](#chat-integration-service)
- [Technologies Used](#technologies-used)
- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Deployment](#deployment)
- [API Documentation](#api-documentation)
- [Monitoring and Logging](#monitoring-and-logging)
- [Security](#security)
- [Database Schema](#database-schema)
- [Event Flow](#event-flow)
- [Contributing](#contributing)
- [License](#license)

## Overview

The Grabit Payment Platform is a robust, scalable payment processing solution that facilitates secure transactions between buyers and sellers. The platform provides a complete ecosystem for managing orders, processing payments, generating QR codes for easy payment confirmation, and ensuring secure fund transfers.

Key features include:
- Secure escrow-based payment processing
- Real-time order tracking and management
- QR code generation for simplified payment confirmation
- Event-driven architecture for scalability
- Comprehensive audit trails for compliance
- Multi-channel notifications (WhatsApp, Telegram, SMS, Email)
- Live chat integration for buyer-seller communication
- RESTful APIs for easy integration

## System Architecture

The platform follows a microservices architecture pattern with event-driven communication between services:

```mermaid
graph LR
    subgraph Clients
        A[Buyer Client] -->|POST /api/orders| B[API Gateway]
        C[Seller Client] -->|PUT /api/orders/:id/delivery| B
    end

    subgraph Order Management [Order Mgmt<br>Java, Spring Boot]
        B -->|REST| D[OrderController]
        D --> E[OrderService]
        E -->|JPA| F[(PostgreSQL)]
        E -->|Cache| G[(Redis)]
        E -->|Events| H[(Kafka)]
        E -->|Tracing| I[(Zipkin)]
        E -->|Users| J[UserRepo]
        J -->|JPA| F
    end

    subgraph Payment Gateway [Payment Gateway<br>Go, Gin]
        H -->|OrderEvent| K[PaymentService]
        K -->|GORM| F
        K -->|Events| L[(Kafka)]
    end

    subgraph QR Code [QR Code<br>Python, FastAPI]
        H -->|OrderEvent| M[QrService]
        M -->|Cache| G
        M -->|Validate| E
        M -->|Events| N[(Kafka)]
    end

    subgraph Notification [Notification<br>Go, Gin]
        H -->|OrderEvent| O[NotificationService]
        O -->|GORM| F
        O -->|DMs| P[WhatsApp API]
        O -->|Fallback| Q[SMS/Email]
    end

    subgraph Chat Integration [Chat Integration<br>Python, FastAPI]
        H -->|OrderEvent| R[ChatService]
        R -->|WebSocket| A
        R -->|WebSocket| C
        R -->|DMs| P
        R -->|DMs| S[Telegram API]
        R -->|History| F
    end

    subgraph External Systems
        P -->|DMs| A
        P -->|DMs| C
        S -->|DMs| A
        S -->|DMs| C
    end

    subgraph Observability
        D -->|Tracing| I
        K -->|Tracing| I
        M -->|Tracing| I
        O -->|Tracing| I
        R -->|Tracing| I
    end

    F -->|Tables: users, orders,<br>qr_codes, notifications| E
    F -->|Schema| K
    F -->|Schema| O
    F -->|Schema| R
    G -->|Cache| M
    G -->|Cache| E
```

## Services

### Order Management Service

**Technology Stack:** Java, Spring Boot, Spring Data JPA, PostgreSQL, Kafka, Redis

The Order Management Service is the core service that handles the complete order lifecycle:
- Order creation, validation, and management
- Payment status tracking and escrow management
- Delivery coordination
- Event publishing to Kafka for other services
- User management and authentication
- Order status transitions and state management

**Key Components:**
- RESTful API endpoints for order operations
- Order state machine for managing status transitions
- Kafka producers for publishing order events
- PostgreSQL database for persistent storage
- Redis for caching frequently accessed data
- Zipkin for distributed tracing

### Payment Gateway Service

**Technology Stack:** Go, Gin, GORM, PostgreSQL, Kafka

The Payment Gateway Service handles secure payment processing:
- Wallet management for buyers and sellers
- Transaction processing with escrow
- Fund reservation and release mechanisms
- Payment status updates and notifications
- Integration with external payment providers

**Key Components:**
- Wallet service for managing user balances
- Transaction service for processing payments
- Kafka consumers for order events
- PostgreSQL database for transaction records
- Event producers for payment status updates

### QR Code Service

**Technology Stack:** Python, FastAPI, Redis, PostgreSQL

The QR Code Service generates and manages QR codes for payment confirmation:
- Dynamic QR code generation using buyer/seller information
- QR code validation and verification
- Cache management for quick access
- Integration with payment workflows

**Key Components:**
- QR code generation API
- Validation endpoints for payment confirmation
- Redis caching for frequently accessed codes
- PostgreSQL database for QR code metadata

### Notification Service

**Technology Stack:** Go, Gin, GORM, PostgreSQL

The Notification Service handles all communication with users:
- WhatsApp messaging for real-time updates
- SMS and email as fallback channels
- Notification templates and personalization
- Delivery status tracking

**Key Components:**
- Multi-channel notification system
- Template management for different message types
- Delivery status tracking
- Retry mechanisms for failed notifications

### Chat Integration Service

**Technology Stack:** Go, Gin, GORM, PostgreSQL, WebSocket

The Chat Integration Service enables real-time communication between buyers and sellers:
- WebSocket connections for instant messaging
- Message history storage
- Integration with WhatsApp and Telegram
- Moderation and spam protection

**Key Components:**
- WebSocket server for real-time communication
- Message routing between platform users
- Integration with external messaging platforms
- Message history and archiving

## Technologies Used

### Backend
- **Java 21** with **Spring Boot 3.5** for Order Management Service
- **Go** with **Gin Framework** for Payment Gateway and Notification Services
- **Python 3.11** with **FastAPI** for QR Code and Chat Integration Services
- **PostgreSQL 17** for data persistence
- **Redis** for caching
- **Apache Kafka** for event streaming
- **Zipkin** for distributed tracing

### DevOps & Deployment
- **Docker** for containerization
- **Docker Compose** for orchestration
- **Maven** for Java dependency management
- **Go Modules** for Go dependency management
- **Poetry** for Python dependency management

### Security
- **JWT** for authentication
- **OAuth2** for authorization
- **SCRAM-SHA-256** for PostgreSQL authentication
- **HTTPS** for secure communication

## Prerequisites

Before you begin, ensure you have the following installed:
- **Container Engine**: Podman (recommended) or Docker Desktop (v4.0+)
- **Orchestration**: Kubernetes (via Minikube, Kind, or Podman Desktop's K8s)
- **CLI Tools**:
  - `kubectl` (Kubernetes CLI)
  - `podman-compose` (if using Podman without K8s) or Docker Compose (v2.0+)
- **Languages** (for local development):
  - Java JDK 21
  - Go 1.21+
  - Python 3.11+
- **Build Tools**:
  - Maven 3.9+
- **Version Control**: Git

## Getting Started

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd Grabit
   ```

2. Set up environment variables:
   ```bash
   cp .env.example .env
   # Edit .env with your configurations
   ```

3. Build the container images:
   ```bash
   # Using Podman (recommended)
   ./build-images.sh
   ```

4. Deploy the platform using Kubernetes:
   ```bash
   ./deploy.sh
   ```

5. Verify services are running:
   ```bash
   kubectl get pods -n default
   kubectl get services -n default
   ```

## Deployment

### Kubernetes Deployment (Recommended)

The platform is designed to run on Kubernetes. We provide a convenience script to deploy all services and infrastructure:

```bash
./deploy.sh
```

This script will:
1. Apply infrastructure manifests (Postgres, Redis, Kafka, Zipkin)
2. Wait for infrastructure to be ready
3. Apply service manifests (Microservices, Nginx)

To tear down the deployment:
```bash
kubectl delete -f k8s/services/
kubectl delete -f k8s/infra/
```

### Local Development with Docker Compose (Legacy)

For quick local testing without Kubernetes (not recommended for production-like environments):

```bash
# Start all services
docker-compose up -d

# Stop all services
docker-compose down

# View logs
docker-compose logs -f <service-name>
```

> **Note**: This method is provided for backward compatibility only. For a production-like environment, use Kubernetes deployment.

### Production Deployment

For production deployment on a Kubernetes cluster:
- Ensure you have a valid Ingress Controller configured
- Update `k8s/services/configmap.yaml` with production values
- Configure proper persistent volumes for databases
- Set up SSL/TLS certificates (e.g., using cert-manager)
- Configure backup and disaster recovery
- Implement robust monitoring and alerting (Prometheus/Grafana)

## API Documentation

Each service provides OpenAPI/Swagger documentation:

- Order Management Service: `http://localhost:8083/swagger-ui.html`
- Payment Gateway Service: `http://localhost:8082/swagger/index.html`
- QR Code Service: `http://localhost:8000/docs`

## Monitoring and Logging

The platform includes comprehensive monitoring capabilities:

- **Zipkin**: Distributed tracing at `http://localhost:9411`
- **Kafka UI**: Kafka management at `http://localhost:8080`
- **Redis Commander**: Redis management at `http://localhost:8081`
- **Prometheus**: Metrics collection (when configured)
- **Grafana**: Dashboard visualization (when configured)

Logs can be accessed through:
```bash
# View logs for a specific pod
kubectl logs <pod-name>

# Follow logs in real-time
kubectl logs -f <pod-name>

# View logs for all pods of a service
kubectl logs -l app=<service-name>
```

## Security

The platform implements multiple security layers:

1. **Transport Security**: HTTPS for all external communications
2. **Authentication**: JWT tokens for API access
3. **Authorization**: Role-based access control
4. **Data Protection**: Encryption at rest and in transit
5. **Database Security**: SCRAM-SHA-256 authentication for PostgreSQL
6. **API Security**: Rate limiting and input validation

### PostgreSQL Security

PostgreSQL is configured with SCRAM-SHA-256 authentication, which provides stronger security than the traditional md5 method. All connections require proper username/password authentication.

To access the database directly:
```bash
# Get the postgres pod name
kubectl get pods -l app=postgres

# Access the database
kubectl exec -it <postgres-pod-name> -- psql -U postgres -d order_service_db
```

## Database Schema

The platform uses PostgreSQL with a shared database but separate schemas for each service:

### Order Management Schema
- `users` - User information (buyers, sellers, admins)
- `orders` - Order details and status
- `order_status_history` - Historical order status changes
- `payment_transactions` - Payment transaction records
- `qr_codes` - Generated QR codes
- `order_notifications` - Notification records
- `order_events` - Event sourcing for orders

### Shared Tables
- `flyway_schema_history` - Database migration tracking

## Event Flow

The platform uses an event-driven architecture with Kafka as the message broker:

1. **Order Creation**: Buyer creates order through Order Management Service
2. **Payment Reservation**: Payment Gateway reserves funds in escrow
3. **QR Generation**: QR Code Service generates payment QR code
4. **Payment Confirmation**: Buyer scans QR to confirm payment
5. **Fund Release**: Payment Gateway releases funds to seller
6. **Order Completion**: Order Management Service marks order as complete
7. **Notifications**: Notification Service sends updates to all parties

## Contributing

We welcome contributions to the Grabit Payment Platform! To contribute:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

Please ensure your code follows our coding standards and includes appropriate tests.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

**Note**: This is a demo/development platform. For production use, additional security measures, monitoring, and scaling considerations should be implemented.
