# Package Delivery — Milkshake + DashRide Integration

This document describes how the **dash_ride** Expo app talks to the
**milkshake** microservices platform to ship a package end-to-end with
escrow, driver payout, QR-scan release, and lifecycle notifications.

## High-level flow

```
                       ┌──────────────────────────────────────────────┐
                       │              dash_ride (mobile)              │
                       │  • Quote form                                │
                       │  • Create package + reserve escrow           │
                       │  • Driver app: status updates                │
                       │  • Recipient app: QR scan                    │
                       └─────────────┬────────────────────────────────┘
                                     │ HTTPS / JWT
            ┌────────────────────────┼────────────────────────────────┐
            │                        │                                │
            ▼                        ▼                                ▼
  ┌──────────────────┐    ┌──────────────────────┐        ┌─────────────────────┐
  │ payment-gateway  │    │   order-management   │        │   notification      │
  │   -service       │    │      -service        │        │    -service         │
  │                  │    │                      │        │                     │
  │  POST /delivery/ │    │  POST /api/packages  │        │ order-events →      │
  │     quote        │    │  GET  /api/packages │        │ WhatsApp / SMS /    │
  │                  │    │  POST /:id/assign-   │        │ Email to sender /   │
  │  POST /wallets/  │    │       driver         │        │ recipient / driver  │
  │   :userId/       │    │  POST /:id/status    │        │                     │
  │   delivery/      │    │  POST /:id/scan      │        │                     │
  │   reserve        │    │  POST /:id/cancel    │        │                     │
  │                  │    │                      │        │                     │
  │  Escrow split on │    │  Publishes package-  │        │                     │
  │  PACKAGE_QR_     │    │  events to Kafka     │        │                     │
  │  SCANNED:        │    │  topic order-events  │        │                     │
  │   driver ←cost   │    │                      │        │                     │
  │   seller ←decl.  │    │                      │        │                     │
  └──────────────────┘    └──────────────────────┘        └─────────────────────┘
            │                        │                                ▲
            │                        └──────────── Kafka ────────────┘
            ▼                                 order-events
   ┌─────────────────┐
   │ PostgreSQL      │
   │ wallets,        │
   │ transactions,   │
   │ packages,       │
   │ package_status_ │
   │ history         │
   └─────────────────┘
```

## Sequence — happy path

1. **Quote** — Sender opens "Send a Package" in dash_ride.
   `POST /api/delivery/quote` (proxied via `nginx.conf` → `payment-gateway-service:8080`).
   `DeliveryCostCalculator.Quote` returns `base + distance + weight + fragile + signature`,
   scaled by `size_multiplier`, with an ETA.

2. **Create + reserve escrow** — Sender confirms.
   `POST /api/packages` on `order-management-service`.
   - Builds an `Order` + `PackageDelivery` sharing the same UUID.
   - Calls `paymentClient.reservePayment(...)` → `payment-gateway-service`.
     The `payment-gateway` `ReserveDeliveryPayment` reserves
     `declaredValue + deliveryCost + transactionFee` in the sender's
     wallet and persists a `Transaction` row with `Type=DELIVERY`,
     `DriverID=`, `SellerID=`, `DeliveryCost=`, `DeclaredValue=`.
   - Generates a QR code (UUID), stores it both in `qr_codes` (Postgres)
     and `pkg-qr:<packageId>` (Redis with TTL).
   - Persists `package_status_history`.
   - Publishes a `PACKAGE_CREATED` event on `order-events`.
   - Returns `PackageResponse` to dash_ride.

3. **Notification** — `notification-service` consumes `PACKAGE_CREATED`,
   renders the `package_created_sender` template (WhatsApp to sender)
   and the `package_created_recipient` template (SMS to recipient phone).

4. **Driver accepts** — Driver app calls
   `POST /api/packages/:id/assign-driver` on order-management.
   - Validates state and role (DRIVER).
   - Updates package status `AWAITING_DRIVER → DRIVER_ASSIGNED`.
   - Calls `payment-gateway-service` `AssignDriver(orderId, driverUserId)`
     so the eventual split-release knows the destination wallet.
   - Publishes `PACKAGE_DRIVER_ASSIGNED` → sender + driver get notified.

5. **Status updates** — Driver app pings
   `POST /api/packages/:id/status` as the package moves through
   `PICKED_UP → IN_TRANSIT → OUT_FOR_DELIVERY → DELIVERED`.
   Each step records history + emits a `PACKAGE_*` event. The recipient
   gets an SMS/WhatsApp at each step.

6. **Delivery** — When the package is physically delivered, the driver
   marks status `DELIVERED`. The recipient receives a WhatsApp with the
   QR payload + scan instructions.

7. **Recipient scans** — Recipient opens dash_ride, taps "Confirm
   delivery" → app calls `POST /api/packages/:id/scan` with the QR payload.
   - order-management-service verifies the QR against Redis + DB.
   - Marks `PackageStatus.QR_SCANNED`, sets `scannedAt`,
     mirrors underlying `Order.status = DELIVERED`,
     sets `Order.escrowReleasedAt`.
   - Publishes `PACKAGE_QR_SCANNED` on `order-events`.
   - Also publishes an `OrderEvent` with `status=DELIVERED` so any
     existing DELIVERED listeners fire.

8. **Escrow split** — `payment-gateway-service`'s `StartOrderEventsConsumer`
   callback detects `PACKAGE_QR_SCANNED` and calls
   `ReleaseDeliveryEscrow(orderID)`:
   - `deliveryCost` → driver wallet (via `ReleaseFundsToSeller`).
   - `declaredValue` → merchant wallet (or PLATFORM if none).
   - `transactionFee` stays with the platform.
   - Transaction marked `COMPLETED`. `DELIVERY_RELEASED` event emitted
     on `payment-events`.

9. **Notification** — `notification-service` picks up `PACKAGE_QR_SCANNED`
   and sends the sender a confirmation plus the driver a payout receipt
   (templates `package_qr_scanned_sender` / `package_qr_scanned_driver`).

10. **Tracking** — Throughout, dash_ride polls (or subscribes via WS in
    a future iteration) `GET /api/packages/:id` for the live timeline.

## REST contracts

### payment-gateway-service (Go)

| Method | Path                                                | Purpose                                                                 |
| ------ | --------------------------------------------------- | ----------------------------------------------------------------------- |
| POST   | `/api/delivery/quote`                               | Compute delivery cost + ETA for a (pickup → dropoff, size, weight).     |
| POST   | `/api/wallets/:userId/delivery/reserve`             | Reserve `declaredValue + deliveryCost + fee` in sender's wallet.        |
| POST   | `/api/delivery/:orderId/assign-driver`              | Record driver on a reserved delivery transaction.                       |

Internal Kafka consumer reacts to:
- `PACKAGE_QR_SCANNED` on `order-events` → `ReleaseDeliveryEscrow(orderID)`
- `PACKAGE_CANCELLED` on `order-events` → `CancelDeliveryEscrow(orderID)`

### order-management-service (Java / Spring Boot)

| Method | Path                                          | Purpose                                       |
| ------ | --------------------------------------------- | --------------------------------------------- |
| POST   | `/api/packages`                               | Create package, reserve escrow, generate QR.  |
| GET    | `/api/packages/{id}`                          | Get full tracking detail + status history.    |
| GET    | `/api/packages/tracking/{trackingNumber}`     | Public tracking by tracking number.           |
| GET    | `/api/packages?role=sender\|driver`           | List sender/driver packages.                  |
| POST   | `/api/packages/{id}/assign-driver`            | Driver claims a package.                      |
| POST   | `/api/packages/{id}/status`                   | Driver updates status.                        |
| POST   | `/api/packages/{id}/scan`                     | Recipient QR scan → triggers escrow release.  |
| POST   | `/api/packages/{id}/cancel`                   | Cancel (refund if not delivered).             |

### notification-service (Go)

| Method | Path                                          | Purpose                                                  |
| ------ | --------------------------------------------- | -------------------------------------------------------- |
| POST   | `/api/delivery/notifications`                 | Direct API push (no Kafka) for ad-hoc notifications.    |

Internal Kafka consumer (already wired) handles `PACKAGE_*` events on
`order-events` and dispatches the appropriate template-based
notifications.

## Escrow semantics

The package-delivery flow reuses the platform's escrow pattern:

```
              ┌───────────────────────────────────────────────────────────┐
              │                  SENDER'S WALLET                          │
              │                                                           │
              │   balance ──┐                                             │
              │             │                                             │
              │   reserved ─┼── (totalAmount = declared + delivery + fee) │
              │             │   held until QR scan                         │
              │             ▼                                             │
              │   on PACKAGE_QR_SCANNED:                                  │
              │     driver_wallet.balance += deliveryCost                 │
              │     seller_wallet.balance += declaredValue (if merchant)   │
              │     sender_wallet.reserved -= totalAmount                 │
              │                                                           │
              │   on PACKAGE_CANCELLED (pre-DELIVERED):                   │
              │     sender_wallet.reserved -= totalAmount                 │
              │     sender_wallet.balance += totalAmount  (refund)        │
              └───────────────────────────────────────────────────────────┘
```

Row-level locking (`SELECT ... FOR UPDATE`) is used on every wallet update
to prevent races between concurrent reservations, driver assignments, and
release calls. The split-release happens inside a single GORM transaction
in `ReleaseDeliveryEscrow` so the driver and seller credits either both
land or neither does.

## Kafka events

Topic: **`order-events`** (existing)

New status strings published by order-management-service:

| Status                       | Published when                                  |
| ---------------------------- | ----------------------------------------------- |
| `PACKAGE_CREATED`            | Sender creates package + escrow reserved        |
| `PACKAGE_DRIVER_ASSIGNED`    | Driver claims the package                       |
| `PACKAGE_PICKED_UP`          | Driver marks package picked up                  |
| `PACKAGE_IN_TRANSIT`         | Driver marks in transit                         |
| `PACKAGE_OUT_FOR_DELIVERY`   | Driver marks out for delivery                   |
| `PACKAGE_DELIVERED`          | Driver marks delivered (awaiting QR)            |
| `PACKAGE_QR_SCANNED`         | Recipient scanned QR — escrow released          |
| `PACKAGE_CANCELLED`          | Sender/admin cancelled the package              |
| `PACKAGE_FAILED`             | Delivery could not be completed                 |

Payload shape (relevant fields):

```json
{
  "orderId":          "uuid",
  "packageId":        "uuid",
  "trackingNumber":   "DSH-250629-A1B2C3",
  "buyerId":          "uuid (sender)",
  "senderUserId":     "uuid",
  "senderPhone":      "+255...",
  "driverId":         "uuid (when assigned)",
  "driverName":       "Asha M.",
  "driverPhone":      "+255...",
  "recipientName":    "John Doe",
  "recipientPhone":   "+255...",
  "recipientAddress": "...",
  "deliveryCost":     "3500.0000",
  "declaredValue":    "12000.0000",
  "amount":           "15700.0000",
  "currency":         "TZS",
  "status":           "PACKAGE_DRIVER_ASSIGNED",
  "packageStatus":    "DRIVER_ASSIGNED",
  "timestamp":        "2026-06-29T19:00:00Z"
}
```

Topic: **`payment-events`** (existing) — payment-gateway-service publishes:

| Status                 | Triggered by                                  |
| ---------------------- | --------------------------------------------- |
| `DELIVERY_RESERVED`    | Sender creates package                        |
| `DELIVERY_DRIVER_ASSIGNED` | Driver accepts                          |
| `DELIVERY_RELEASED`    | QR scan — escrow split to driver + seller     |
| `DELIVERY_CANCELLED`   | Package cancelled                             |

## Database schema (order_management schema)

```
packages
  package_id           PK
  order_id             FK → orders(order_id) UNIQUE  -- shared with escrow
  tracking_number      UNIQUE
  sender_user_id, sender_name, sender_phone
  pickup_address, pickup_city, pickup_state, pickup_postal_code, pickup_country
  pickup_latitude, pickup_longitude
  recipient_name, recipient_phone, recipient_email
  recipient_address, recipient_city, recipient_state, recipient_postal_code, recipient_country
  recipient_latitude, recipient_longitude, recipient_notes
  size (SMALL|MEDIUM|LARGE|EXTRA_LARGE), category, weight_kg, length/width/height_cm
  declared_value, delivery_cost, transaction_fee, total_amount, currency_code
  requires_signature, is_fragile, special_instructions, scheduled_pickup_at
  driver_user_id, driver_name, driver_phone, vehicle_plate
  driver_latitude, driver_longitude, pickup_eta_minutes, delivery_eta_minutes
  status (PackageStatus enum), payment_status (PaymentStatus enum)
  transaction_id (FK → payment_transactions.transaction_id)
  qr_code_data, qr_code_image (BYTEA), qr_code_generated_at, qr_code_expires_at
  scanned_at, scanned_by_user_id
  created_at, updated_at, picked_up_at, delivered_at, cancelled_at
  version (BIGINT — optimistic lock)

package_status_history
  id BIGSERIAL PK
  package_id FK → packages(package_id)
  previous_status, new_status
  changed_at, changed_by, reason
  latitude, longitude  (driver location at time of update)
```

The `payments.transactions` table now carries three new columns for
delivery jobs:

```
driver_id        VARCHAR  -- wallet id that gets the delivery_cost on release
declared_value   NUMERIC  -- merchant payout portion (for merchant shipments)
delivery_cost    NUMERIC  -- driver payout portion
currency         VARCHAR  -- ISO-ish code (TZS, USD, ...)
```

Existing transactions get zero values; only `TxDelivery` rows populate them.

## Running locally

```bash
# from the milkshake repo root
docker compose up -d postgres kafka redis
docker compose up -d order-management-service payment-gateway-service notification-service

# from the dash_ride repo
EXPO_PUBLIC_API_URL=http://localhost:8080 npm start
```

The order-management-service has `permitAll()` on the order endpoints
in dev profile, so JWT-less testing from Postman works out of the box.

Sample Postman / curl flow:

```bash
# 1. Quote
curl -X POST http://localhost:8080/api/delivery/quote \
  -H 'Content-Type: application/json' \
  -d '{
    "pickupLatitude": -6.7924, "pickupLongitude": 39.2083,
    "dropoffLatitude": -6.8150, "dropoffLongitude": 39.2700,
    "weightKg": 2.5, "size": "MEDIUM", "category": "ELECTRONICS",
    "isFragile": true, "requiresSignature": false,
    "declaredValue": 15000, "currency": "TZS"
  }'

# 2. Create the package (replace senderUserId with your user id)
curl -X POST http://localhost:8083/api/packages \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <jwt>' \
  -d '{
    "senderUserId": "user-123",
    "senderName": "Asha M.",
    "senderPhone": "+255700000001",
    "pickupAddress": "12 Bagamoyo Rd", "pickupCity": "Dar es Salaam",
    "pickupPostalCode": "11101", "pickupLatitude": -6.7924, "pickupLongitude": 39.2083,
    "recipientName": "John Doe",
    "recipientPhone": "+255700000002",
    "recipientAddress": "5 Morogoro Rd", "recipientCity": "Dar es Salaam",
    "recipientPostalCode": "11102",
    "recipientLatitude": -6.8150, "recipientLongitude": 39.2700,
    "weightKg": 2.5, "size": "MEDIUM", "category": "ELECTRONICS",
    "declaredValue": 15000, "deliveryCost": 3500, "currency": "TZS",
    "isFragile": true
  }'

# 3. Driver accepts
curl -X POST http://localhost:8083/api/packages/<packageId>/assign-driver \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <driver-jwt>' \
  -d '{"driverUserId":"driver-7","vehiclePlate":"T 123 ABC"}'

# 4. Driver updates status
curl -X POST http://localhost:8083/api/packages/<packageId>/status \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <driver-jwt>' \
  -d '{"status":"PICKED_UP","latitude":-6.7924,"longitude":39.2083}'

# 5. Recipient scans QR (after DELIVERED)
curl -X POST http://localhost:8083/api/packages/<packageId>/scan \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <recipient-jwt>' \
  -d '{"qrPayload":"<QR from step 2>","recipientUserId":"user-456"}'
```

## What's not yet implemented

- Real-time tracking push (websocket or SSE) — for now dash_ride polls
  `GET /api/packages/:id` every 30s. Tracked as a follow-up.
- Surge pricing in `DeliveryCostCalculator` (placeholder at 1.0×).
- Multi-stop deliveries (pickup from a merchant, drop at a hub, etc.).
- COD (cash on delivery) variant — only escrow flow today.
- Idempotency on `assign-driver` (currently relies on first-write-wins
  via row-locked update).
- Driver GPS streaming — status updates accept a single point; future
  work adds a Kafka topic the driver app streams to.

These are noted explicitly so they don't get forgotten. The escrow,
QR scan, notification, and driver-payout split are production-shaped.