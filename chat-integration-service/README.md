# Chat Integration Service

A conversational order creation service that enables customers to place orders via WhatsApp/SMS through natural language interactions.

## Features

- **Conversational Flow**: Step-by-step order creation
- **Natural Language Processing**: Parse user intent from messages
- **Product Search**: Automatic product lookup by name
- **State Management**: Track conversation progress with 30-minute sessions
- **Order Automation**: Seamless integration with order and payment services
- **Message Logging**: Complete conversation history
- **Mock Mode**: Test without WhatsApp API

## System Architecture

```mermaid
graph TB
    subgraph "User Interface"
        WA[WhatsApp/SMS]
    end
    
    subgraph "Chat Integration Service"
        WH[Webhook Handler]
        CS[Conversation Service]
        SM[State Machine]
        MP[Message Parser]
        OC[Order Client]
        DB[(PostgreSQL<br/>Sessions & Logs)]
    end
    
    subgraph "Backend Services"
        OS[Order Service<br/>Product Search]
        PS[Payment Service<br/>QR Generation]
        NS[Notification Service]
    end
    
    WA --> WH
    WH --> CS
    CS --> SM
    CS --> MP
    CS --> OC
    CS --> DB
    OC --> OS
    OS --> PS
    PS --> NS
    NS --> Seller[Seller]
    
    style CS fill:#4CAF50
    style SM fill:#2196F3
    style MP fill:#FF9800
    style DB fill:#9C27B0
```

## Technology Stack

- **Language**: Go 1.21
- **Framework**: Gin
- **Database**: PostgreSQL with GORM
- **Integration**: Order Service, Payment Service

## Conversation Flow

### Example Interaction

```
Customer: Hi
Bot: 👋 Welcome! I can help you place an order.
     Please tell me the product name you'd like to order.

Customer: iPhone 15
Bot: ✅ Product: iPhone 15 Pro
     💰 Price: 120000.00 KES
     How many would you like to order?

Customer: 2
Bot: 📱 Please provide your phone number for order updates.
     Format: +254712345678

Customer: 0712345678
Bot: 📍 Where should we deliver your order?
     Please provide your delivery address.

Customer: 123 Kimathi Street, Nairobi
Bot: 📋 *Order Summary*
     Product: iPhone 15 Pro
     Quantity: 2
     Unit Price: 120000.00 KES
     Total: 240000.00 KES
     Phone: +254712345678
     Address: 123 Kimathi Street, Nairobi
     
     Reply 'YES' to confirm or 'NO' to cancel.

Customer: YES
Bot: ✅ Order created successfully!
     Order ID: ORD-12345
     Total: 240000.00 KES
     
     The seller will receive a payment QR code shortly.
```

## State Machine

The conversation follows an 8-state flow:

1. **IDLE** - Waiting for user to start
2. **AWAITING_PRODUCT** - Collecting product name
3. **AWAITING_QUANTITY** - Collecting quantity
4. **AWAITING_PHONE** - Collecting phone number
5. **AWAITING_ADDRESS** - Collecting delivery address
6. **CONFIRMING** - Showing order summary
7. **PROCESSING** - Creating order
8. **COMPLETED** - Order created successfully

## Configuration

### Environment Variables

```bash
# Server
SERVER_ADDRESS=:8085

# Database
DB_SOURCE=host=postgres port=5432 user=postgres password=admin dbname=chat_service_db sslmode=disable

# WhatsApp
WHATSAPP_API_KEY=your_api_key
WHATSAPP_PHONE_ID=your_phone_id
WHATSAPP_WEBHOOK_TOKEN=your_webhook_token

# Service URLs
ORDER_SERVICE_URL=http://order-management:8085
PAYMENT_SERVICE_URL=http://payment-gateway:8080

# Platform
DEFAULT_PLATFORM_ID=platform-001
```

## API Endpoints

### Health Check
```
GET /health
```

### WhatsApp Webhook
```
GET /webhook/whatsapp
  - Webhook verification

POST /webhook/whatsapp
  - Receive WhatsApp messages
```

### Mock Endpoint (Testing)
```
POST /api/mock/message
{
  "user_id": "+254712345678",
  "message": "iPhone 15"
}
```

## Database Schema

### conversation_sessions
- Tracks active conversations
- Stores conversation state
- Contains accumulated order data (JSON)
- 30-minute expiration

### message_logs
- Complete conversation history
- Inbound and outbound messages
- Timestamp tracking

## Development

### Build
```bash
go build -o chat-integration-service .
```

### Run
```bash
./chat-integration-service
```

### Docker / Podman
```bash
# Using Podman
podman build -f Dockerfile.chat-integration -t chat-integration-service .
podman run -p 8085:8085 chat-integration-service

# Using Docker
docker build -f Dockerfile.chat-integration -t chat-integration-service .
docker run -p 8085:8085 chat-integration-service
```

## Deployment

This service is part of the Grabit platform and is designed to be deployed via Kubernetes. Please refer to the [root README](../README.md#deployment) for full deployment instructions using the provided `deploy.sh` script.

## Testing Without WhatsApp

Use the mock endpoint to test the conversation flow:

```bash
# Start conversation
curl -X POST http://localhost:8085/api/mock/message \
  -H "Content-Type: application/json" \
  -d '{"user_id": "+254712345678", "message": "Hi"}'

# Search for product
curl -X POST http://localhost:8085/api/mock/message \
  -H "Content-Type: application/json" \
  -d '{"user_id": "+254712345678", "message": "iPhone"}'

# Provide quantity
curl -X POST http://localhost:8085/api/mock/message \
  -H "Content-Type: application/json" \
  -d '{"user_id": "+254712345678", "message": "2"}'

# And so on...
```

## WhatsApp Integration

To integrate with real WhatsApp Business API:

1. **Setup WhatsApp Business Account**
   - Register at Meta Business Suite
   - Get API credentials

2. **Configure Webhook**
   - Set webhook URL: `https://your-domain.com/webhook/whatsapp`
   - Set verify token in environment variables

3. **Update Environment Variables**
   ```bash
   WHATSAPP_API_KEY=your_real_api_key
   WHATSAPP_PHONE_ID=your_phone_id
   WHATSAPP_WEBHOOK_TOKEN=your_webhook_token
   ```

4. **Deploy Service**
   - Ensure service is publicly accessible
   - WhatsApp requires HTTPS

## Message Parser Features

- **Quantity Extraction**: Understands "2", "two", "2 pieces"
- **Phone Validation**: Formats to international format (+254...)
- **Confirmation Detection**: Recognizes "yes", "y", "confirm", "ok"
- **Cancellation Detection**: Recognizes "no", "n", "cancel", "stop"
- **Start Commands**: "start", "hi", "hello", "order"

## Integration with Order Service

The chat service requires the Order Service to have:

1. **Product Search Endpoint**
   ```
   GET /api/products/search?q={name}
   ```

2. **Create Order by Product Endpoint**
   ```
   POST /api/orders/by-product
   {
     "buyerId": "string",
     "productId": "string",
     "quantity": number,
     "platformId": "string",
     "contactPhone": "string",
     "deliveryAddress": "string"
   }
   ```

## Error Handling

- Invalid product: "❌ No products found"
- Invalid quantity: "❌ Invalid quantity. Please enter a valid number"
- Invalid phone: "❌ Invalid phone number"
- Order creation failure: Transitions to ERROR state
- Session timeout: Auto-expires after 30 minutes

## Logging

All messages are logged to the database:
- Session ID
- User ID
- Direction (INBOUND/OUTBOUND)
- Message content
- Timestamp

## Future Enhancements

- Multi-language support
- Image/voice message handling
- Order status tracking via chat
- Payment confirmation via chat
- Delivery tracking updates
- Product recommendations
- Cart management (multiple products)
