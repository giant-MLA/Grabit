# Payment Gateway Service - Payment Lifecycle

This document illustrates the complete payment lifecycle in the payment gateway service.

## Payment States Diagram

```mermaid
stateDiagram-v2
    [*] --> WALLET_CREATION: Create Wallet
    WALLET_CREATION --> WALLET_ACTIVE: Wallet Created
    
    WALLET_ACTIVE --> PAYMENT_RESERVATION: Reserve Payment
    PAYMENT_RESERVATION --> RESERVED: Funds Reserved
    
    RESERVED --> FUNDS_RELEASE: Release Funds
    FUNDS_RELEASE --> COMPLETED: Transaction Completed
    
    RESERVED --> TRANSACTION_CANCEL: Cancel Transaction
    TRANSACTION_CANCEL --> CANCELLED: Transaction Cancelled
    
    WALLET_ACTIVE --> ERROR: Insufficient Funds
    RESERVED --> ERROR: Processing Error
    FUNDS_RELEASE --> ERROR: Release Failed
    TRANSACTION_CANCEL --> ERROR: Cancellation Failed
    
    ERROR --> [*]
    COMPLETED --> [*]
    CANCELLED --> [*]
    
    state "Wallet States" as WalletStates {
        [*] --> INACTIVE: Create Wallet
        INACTIVE --> ACTIVE: Activate Wallet
        ACTIVE --> BLOCKED: Block Wallet
        BLOCKED --> ACTIVE: Unblock Wallet
        ACTIVE --> INACTIVE: Deactivate Wallet
    }
    
    state "Transaction States" as TransactionStates {
        [*] --> PENDING: Initiate Transaction
        PENDING --> RESERVED: Reserve Funds
        RESERVED --> COMPLETED: Release Funds
        RESERVED --> CANCELLED: Cancel Transaction
        PENDING --> FAILED: Transaction Failed
        RESERVED --> FAILED: Processing Error
    }
```

## Detailed Payment Flow

### 1. Wallet Creation Phase

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant WalletService
    participant Database
    participant EventStream
    
    Client->>API: POST /wallets/{userId}
    API->>WalletService: CreateWallet(userId)
    WalletService->>Database: INSERT INTO wallets (user_id, balance, status)
    Database-->>WalletService: Wallet created (balance=0.00, status=ACTIVE)
    WalletService->>EventStream: Publish "WALLET_CREATED" event
    EventStream-->>WalletService: Event published
    WalletService-->>API: Wallet object
    API->>Client: 201 Created + Wallet details
```

### 2. Payment Reservation Phase

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant TransactionService
    participant WalletService
    participant Database
    participant Kafka
    
    Client->>API: POST /wallets/{userId}/reserve
    API->>TransactionService: ReservePayment(userId, amount, fee, orderId)
    
    TransactionService->>WalletService: ReserveFunds(userId, amount+fee)
    WalletService->>Database: SELECT wallet WHERE user_id = userId
    Database-->>WalletService: Wallet details
    WalletService->>WalletService: Validate sufficient funds
    WalletService->>Database: UPDATE wallets SET balance = balance - (amount+fee), reserved = reserved + (amount+fee)
    Database-->>WalletService: Wallet updated
    
    TransactionService->>Database: INSERT INTO transactions (order_id, user_id, amount, transaction_fee, total_amount, status)
    Database-->>TransactionService: Transaction created (status=RESERVED)
    
    TransactionService->>Kafka: Publish "PAYMENT_RESERVED" event
    Kafka-->>TransactionService: Event published
    
    TransactionService-->>API: Success response
    API->>Client: 200 OK + Order details
```

### 3. Fund Release Phase

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant TransactionService
    participant WalletService
    participant Database
    participant Kafka
    
    Client->>API: POST /transactions/{orderId}/release
    API->>TransactionService: ReleaseFunds(orderId)
    
    TransactionService->>Database: SELECT transaction WHERE order_id = orderId AND status = 'RESERVED'
    Database-->>TransactionService: Transaction details
    
    TransactionService->>WalletService: ReleaseFunds(userId, totalAmount)
    WalletService->>Database: UPDATE wallets SET reserved = reserved - totalAmount
    Database-->>WalletService: Wallet updated
    
    TransactionService->>Database: UPDATE transactions SET status = 'COMPLETED' WHERE order_id = orderId
    Database-->>TransactionService: Transaction updated
    
    TransactionService->>Kafka: Publish "PAYMENT_COMPLETED" event
    Kafka-->>TransactionService: Event published
    
    TransactionService-->>API: Success response
    API->>Client: 200 OK + Confirmation
```

### 4. Transaction Cancellation Phase

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant TransactionService
    participant WalletService
    participant Database
    participant Kafka
    
    Client->>API: POST /transactions/{orderId}/cancel
    API->>TransactionService: CancelTransaction(orderId)
    
    TransactionService->>Database: SELECT transaction WHERE order_id = orderId AND status = 'RESERVED'
    Database-->>TransactionService: Transaction details
    
    TransactionService->>WalletService: ReleaseFunds(userId, totalAmount)
    WalletService->>Database: UPDATE wallets SET balance = balance + totalAmount, reserved = reserved - totalAmount
    Database-->>WalletService: Wallet updated
    
    TransactionService->>Database: UPDATE transactions SET status = 'CANCELLED' WHERE order_id = orderId
    Database-->>TransactionService: Transaction updated
    
    TransactionService->>Kafka: Publish "PAYMENT_CANCELLED" event
    Kafka-->>TransactionService: Event published
    
    TransactionService-->>API: Success response
    API->>Client: 200 OK + Confirmation
```

## Error Handling Flows

### Insufficient Funds Error

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant TransactionService
    participant WalletService
    participant Database
    
    Client->>API: POST /wallets/{userId}/reserve
    API->>TransactionService: ReservePayment(userId, amount, fee, orderId)
    TransactionService->>WalletService: ReserveFunds(userId, amount+fee)
    WalletService->>Database: SELECT wallet WHERE user_id = userId
    Database-->>WalletService: Wallet details
    WalletService->>WalletService: Check balance < amount+fee
    WalletService-->>TransactionService: Error: Insufficient funds
    TransactionService-->>API: 422 Unprocessable Entity
    API->>Client: 422 + Error details
```

### Transaction Not Found Error

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant TransactionService
    participant Database
    
    Client->>API: POST /transactions/{orderId}/release
    API->>TransactionService: ReleaseFunds(orderId)
    TransactionService->>Database: SELECT transaction WHERE order_id = orderId AND status = 'RESERVED'
    Database-->>TransactionService: No record found
    TransactionService-->>API: 404 Not Found
    API->>Client: 404 + Error details
```

## Event Streaming Architecture

```mermaid
graph LR
    A[Payment Gateway] --> B[Kafka Broker]
    B --> C[Fraud Detection Service]
    B --> D[Analytics Service]
    B --> E[Notification Service]
    B --> F[Audit Service]
    
    subgraph EventConsumers
        C
        D
        E
        F
    end
    
    subgraph PaymentEvents
        G[PAYMENT_RESERVED]
        H[PAYMENT_COMPLETED]
        I[PAYMENT_CANCELLED]
        J[WALLET_CREATED]
        K[WALLET_UPDATED]
    end
    
    G --> B
    H --> B
    I --> B
    J --> B
    K --> B
```

This lifecycle ensures that all payment operations are properly tracked, validated, and processed with appropriate error handling and event streaming for downstream systems.