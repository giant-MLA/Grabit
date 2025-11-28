# Notification Service

A microservice for handling multi-channel notifications (WhatsApp, SMS, Email) with template support and delivery tracking.

## Features

- **Multi-Channel Support**: WhatsApp, SMS, and Email
- **Template System**: Reusable message templates with variable substitution
- **Delivery Tracking**: Complete audit trail of notification delivery status
- **Retry Logic**: Automatic retry with exponential backoff
- **Kafka Integration**: Consumes notification events from other services
- **Mock Mode**: Works without API keys for development/testing

## Technology Stack

- **Language**: Go 1.21
- **Framework**: Gin
- **Database**: PostgreSQL with GORM
- **Messaging**: Kafka
- **APIs**: WhatsApp Business API, Twilio SMS, SendGrid Email

## Architecture

```mermaid
graph TB
    subgraph "External Services"
        WA[WhatsApp Business API<br/>Meta Graph API]
        TW[Twilio SMS API]
        SG[SendGrid Email API]
    end
    
    subgraph "Other Microservices"
        OMS[Order Management<br/>Service]
        PGS[Payment Gateway<br/>Service]
    end
    
    subgraph "Message Broker"
        KAFKA[Kafka<br/>notification-events topic]
    end
    
    subgraph "Notification Service"
        direction TB
        
        subgraph "Entry Points"
            API[HTTP API<br/>Gin Server :8083]
            KC[Kafka Consumer]
        end
        
        subgraph "Core Services"
            NS[Notification Service<br/>- Routing<br/>- Retry Logic<br/>- Status Tracking]
            TS[Template Service<br/>- Rendering<br/>- Caching]
        end
        
        subgraph "Channel Services"
            WS[WhatsApp Service]
            SS[SMS Service]
            ES[Email Service]
        end
        
        subgraph "Data Layer"
            DB[(PostgreSQL<br/>- notifications<br/>- templates<br/>- delivery_status)]
        end
        
        API --> NS
        KC --> NS
        NS --> TS
        NS --> WS
        NS --> SS
        NS --> ES
        NS --> DB
        TS --> DB
    end
    
    OMS -.Publish Events.-> KAFKA
    PGS -.Publish Events.-> KAFKA
    KAFKA --> KC
    
    WS --> WA
    SS --> TW
    ES --> SG
    
    style NS fill:#4CAF50
    style TS fill:#2196F3
    style WS fill:#FF9800
    style SS fill:#FF9800
    style ES fill:#FF9800
    style DB fill:#9C27B0
    style KAFKA fill:#FFC107
```

### Component Description

| Component | Responsibility |
|-----------|---------------|
| **HTTP API** | REST endpoints for direct notification management |
| **Kafka Consumer** | Consumes notification events from other services |
| **Notification Service** | Core orchestration, routing, retry logic |
| **Template Service** | Template rendering with variable substitution |
| **Channel Services** | WhatsApp, SMS, Email integration with external APIs |
| **Database** | Persistent storage for notifications, templates, and delivery status |

### Data Flow

1. **Event-Driven**: Other services publish events to Kafka → Kafka Consumer processes → Notification sent
2. **Direct API**: HTTP request → Notification Service → Channel Service → External API
3. **Template-Based**: Template rendered with variables → Message sent via selected channel
4. **Retry Flow**: Failed notification → Exponential backoff (1min, 5min, 15min) → Retry

## Configuration

### Environment Variables

```bash
# Server
SERVER_ADDRESS=:8083

# Database
DB_SOURCE=host=postgres port=5432 user=postgres password=admin dbname=notification_service_db sslmode=disable

# Kafka
KAFKA_BROKERS=kafka:29092

# WhatsApp (optional)
WHATSAPP_API_KEY=your_api_key
WHATSAPP_PHONE_ID=your_phone_id

# Twilio SMS (optional)
TWILIO_ACCOUNT_SID=your_account_sid
TWILIO_AUTH_TOKEN=your_auth_token
TWILIO_PHONE_NUMBER=+1234567890

# SendGrid Email (optional)
SENDGRID_API_KEY=your_api_key
SENDGRID_FROM_EMAIL=noreply@paymentplatform.com
```

**Note**: If API keys are not provided, the service runs in mock mode for development.

## API Endpoints

### Health Check
```
GET /health
```

### Send Notification
```
POST /notifications
Authorization: Bearer <token>

{
  "recipient_id": "user123",
  "recipient_type": "BUYER",
  "channel": "WHATSAPP",
  "subject": "Order Update",
  "message": "Your order has been confirmed",
  "recipient": "+1234567890",
  "priority": 5,
  "order_id": "order123"
}
```

### Get Notification
```
GET /notifications/:id
Authorization: Bearer <token>
```

### Get Delivery Status
```
GET /notifications/:id/status
Authorization: Bearer <token>
```

### Create Template
```
POST /templates
Authorization: Bearer <token>

{
  "name": "order_confirmed",
  "channel": "WHATSAPP",
  "subject": "Order Confirmed",
  "template": "Hello {{.CustomerName}}, your order {{.OrderID}} has been confirmed!",
  "variables": "{\"CustomerName\": \"string\", \"OrderID\": \"string\"}",
  "description": "Template for order confirmation"
}
```

## Kafka Integration

The service consumes from the `notification-events` topic. Event format:

```json
{
  "recipient_id": "user123",
  "recipient_type": "BUYER",
  "channel": "WHATSAPP",
  "template_name": "order_confirmed",
  "subject": "Order Update",
  "message": "Your order has been confirmed",
  "recipient": "+1234567890",
  "priority": 5,
  "order_id": "order123",
  "variables": {
    "CustomerName": "John Doe",
    "OrderID": "ORD-12345"
  }
}
```

## Database Schema

### notifications
- Stores all notification records
- Tracks status, retries, and delivery timestamps

### notification_templates
- Reusable message templates
- Supports variable substitution

### delivery_status
- Complete audit trail of delivery status changes

## Development

### Build
```bash
go build -o notification-service .
```

### Run
```bash
./notification-service
```

### Docker / Podman
```bash
# Using Podman
podman build -f Dockerfile.notification-service -t notification-service .
podman run -p 8083:8083 notification-service

# Using Docker
docker build -f Dockerfile.notification-service -t notification-service .
docker run -p 8083:8083 notification-service
```

## Deployment

This service is part of the Grabit platform and is designed to be deployed via Kubernetes. Please refer to the [root README](../README.md#deployment) for full deployment instructions using the provided `deploy.sh` script.

## Integration with Other Services

Other services can publish notification events to Kafka:

```go
event := NotificationEvent{
    RecipientID:   "user123",
    RecipientType: "BUYER",
    Channel:       "WHATSAPP",
    Message:       "Your order has been confirmed",
    Recipient:     "+1234567890",
    Priority:      5,
}

// Publish to notification-events topic
```

The notification service will automatically consume and process these events.
