# Grabit Payment Platform

A comprehensive payment platform built with a microservices architecture, designed to handle
secure payment processing, order management, and QR code generation for seamless transactions.

> **Status**: revamp complete. Every service has been re-wired, the security model is now real,
> Kafka topics are consistent, the payment-gateway escrow math is correct, and CI + runbook are in place.
> See [`RUNBOOK.md`](RUNBOOK.md) for day-2 ops.

## Table of Contents

- [Overview](#overview)
- [System Architecture](#system-architecture)
- [Services](#services)
- [Quick Start](#quick-start)
- [Kafka Topics](#kafka-topics)
- [Configuration](#configuration)
- [Testing](#testing)
- [Deployment](#deployment)
- [Security](#security)
- [What Changed in this Revamp](#what-changed-in-this-revamp)

## Overview

The Grabit Payment Platform is a robust, scalable payment processing solution that facilitates
secure transactions between buyers and sellers. Key features include:

- Secure escrow-based payment processing (decimal-exact)
- Real-time order tracking and management
- HMAC-signed, single-use QR code generation
- Event-driven architecture with a single source of truth for Kafka topic names
- Comprehensive audit trails for compliance
- Multi-channel notifications (WhatsApp, Telegram, SMS, Email) with retry semantics
- WebSocket-based chat integration with JWT authentication
- RESTful APIs with idempotency-key support

## System Architecture

```mermaid
graph LR
    subgraph Clients
        A[Buyer Client] -->|POST /api/orders| B[Nginx API Gateway :80]
        C[Seller Client] -->|PUT /api/orders/:id/delivery| B
    end

    subgraph Order Management [Order Mgmt · Java 21, Spring Boot 3]
        B -->|REST| D[OrderController]
        D --> E[OrderService]
        E -->|JPA| F[(PostgreSQL<br>order_service_db)]
        E -->|Cache| G[(Redis)]
        E -->|Kafka| H[(Kafka)]
        E -->|Feign| K[Payment Gateway]
        E -->|Feign| QR[QR Code Service]
    end

    subgraph Payment Gateway [Payment Gateway · Go]
        K -->|HTTP| P[TransactionService]
        P -->|GORM| F2[(PostgreSQL<br>payment_service_db)]
        K -->|Kafka| H
    end

    subgraph QR Code [QR Code Service · Python/FastAPI]
        QR -->|HMAC signed| M[POST /generate-qr]
        QR -->|Validate| N[POST /validate-qr]
        QR -->|GORM| F3[(PostgreSQL<br>qr_code_service_db)]
        QR -->|Cache| G
        QR -->|Kafka| H
    end

    subgraph Notification [Notification Service · Go]
        NS[Kafka consumer<br>order-events → emails/DM]
        NS -->|GORM| F4[(PostgreSQL<br>notification_service_db)]
        NS -->|SendGrid/Twilio/Meta| EXT[External Providers]
    end

    subgraph Chat Integration [Chat Integration · Go]
        CH[WebSocket `/ws/:userId`] -->|gRPC/REST| D
        CH -->|gRPC/REST| QR
        CH -->|GORM| F5[(PostgreSQL<br>chat_service_db)]
    end

    H -->|payment-events| D
    H -->|order-events| NS
    H -->|order-events| P
    H -->|order-events| QR
```

## Services

| Service                | Lang / Stack                | Internal Port | Compose Port | Public Path              |
|------------------------|-----------------------------|---------------|--------------|--------------------------|
| Order Management       | Java 21 + Spring Boot 3     | 8085          | 8085         | `/api/orders`, `/api/products` |
| Payment Gateway        | Go 1.24 + Gin               | 8080          | 8082         | `/api/payments/`         |
| QR Code Service        | Python 3.12 + FastAPI       | 8000          | 8000         | `/api/qr/`               |
| Notification Service   | Go 1.21 + Gin               | 8083          | 8084         | `/api/notifications/`, `/api/templates/` |
| Chat Integration       | Go 1.21 + Gin + WebSocket   | 8085          | 8086         | `/api/chat/`, `/ws/`    |
| Nginx                  | nginx 1.27                  | 80            | 80           | `/healthz`, all the above |

Infrastructure dependencies: PostgreSQL 15+ (5 logical DBs), Redis 7, Kafka 7.6 (KRaft mode),
Zipkin.

## Quick Start

```bash
cp .env.example .env        # then edit secrets
./build-images.sh
docker compose up -d
./scripts/e2e.sh            # smoke-tests the happy path end-to-end
```

Or for Kubernetes:

```bash
CLUSTER_TOOL=kind ./build-images.sh   # builds + loads into your kind cluster
./deploy.sh
```

## Kafka Topics

A single source of truth in `payment-gateway-service/constants/constants.go` (copied into
the other services via configuration).

| Topic                | Direction      | Producer                  | Consumers                                |
|----------------------|----------------|---------------------------|------------------------------------------|
| `order-events`       | publishes      | order-management          | notification, payment-gateway, qr-code   |
| `payment-events`     | publishes      | payment-gateway           | order-management (PaymentEventListener)  |
| `notification-events`| publishes      | external                  | notification (HTTP-tolerant fallback)    |
| `qr-validated`       | publishes      | qr-code-service           | payment-gateway (audit), notification     |

## Configuration

Every service reads from environment variables. See `.env.example` for the full list and
`k8s/services/configmap.yaml` for the K8s mapping. Highlights:

- `JWT_SECRET` (≥ 32 bytes): **dev fallback only.** HS256 dev tokens are still accepted by
  payment-gateway's `AuthMiddleware` and dashride's `security.go`. Production uses the
  BASST-issued RS256 path documented in [BASST Integration](#basst-integration-phase-1--dual-write).
- `HMAC_SECRET` / `QR_HMAC_SECRET`: shared between payment-gateway and qr-code-service.
  Used to sign QR payloads.
- `WHATSAPP_*`, `TWILIO_*`, `SENDGRID_*`: provider credentials; leave empty to keep the
  mock fallbacks active.

### BASST Phase-1 env contract (`BASST_ENABLED=true` required for dual-write to be active)

| Variable | Used by | Default | Meaning |
| --- | --- | --- | --- |
| `BASST_ENABLED` | all services | `false` | When `true`, every money-moving call mirrors to BASST as an additional HTTP round-trip. Local ledgers remain authoritative in Phase 1. |
| `BASST_BASE_URL` | all services | `http://localhost:8080` | The BASST API server. In production point this at the deployed cluster (e.g. `https://basst.example.com`). |
| `BASST_CLIENT_ID` | all services | unset | OAuth2 client_credentials `client_id` issued by BASST's developer console. |
| `BASST_CLIENT_SECRET` | all services | unset | OAuth2 client_credentials `client_secret` (shown once at console app creation). |

When `BASST_ENABLED=false` the dual-write adapter is constructed with `inner = nil`; every
Mirror call short-circuits to a no-op and the local ledger continues unchanged. Leaving the env
vars unset lets a developer run the platform end-to-end against a locally running `basst-api`
without any registered vendor app — first start the BASST stack (`docker compose up`), then
register grabit and dashride in the developer console at `/dashboard/apps`, copy the resulting
client credentials into each vendor's env, and `BASST_ENABLED=true` to flip the mirror live.

## Testing

```bash
# Order-management
cd order-management-service
mvn test

# Go services
cd payment-gateway-service && go test -race -count=1 ./...
cd notification-service    && go test -race -count=1 ./...
cd chat-integration-service && go test -race -count=1 ./...

# QR service
cd qr-code-service
pip install -r requirements.txt pytest pytest-asyncio httpx
pytest -q
```

CI runs all of the above plus secrets scanning on every push (see `.github/workflows/`).

A REST client collection lives at `scripts/postman/` and an end-to-end smoke script at
`scripts/e2e.sh`.

## Deployment

- `build-images.sh` produces Podman- or Docker-built images for every service. Pass
  `CLUSTER_TOOL=kind` or `CLUSTER_TOOL=minikube` to also load them into a local cluster.
- `deploy.sh` rolls out infra (postgres, redis, kafka, zipkin) and then all services +
  the ConfigMap + Secret + Nginx gateway. It applies the previously missing
  `postgres-init-script` so each per-service database is created on first boot.
- For production: replace the inline Secret with a real sealed-secrets object, swap the JWT
  issuer for an OIDC IdP, enable TLS on every Ingress, and set strict pod security policies.

## Security

- **Transport security**: TLS terminates at the Nginx Ingress in production.
- **Authentication**: JWT (HS256); production deployments should use an OIDC IdP.
- **Authorization**: Role-based access enforced via `SecurityUtil.currentUserId()` in
  the service layer for orders; `@PreAuthorize`-style annotations have been removed
  because they were unsafe against the `Jwt` principal type.
- **Data protection**: All wallet math is in decimal (never floats). QR payloads are
  HMAC-SHA256 signed and single-use; /validate returns `bad_signature`/`expired`
  instead of leaking details.
- **Database security**: PostgreSQL uses SCRAM-SHA-256.

See `RUNBOOK.md` for secret rotation, schema repair, and incident response.

## What Changed in this Revamp

Highlights of the changes shipped in this iteration (see `milkshake-analysis-plan.md` for
the full audit):

- **Phase 0 – Repo hygiene**: `.env.example`, `.gitignore` secret-blocking, GitHub Actions
  CI with Postgres + Kafka services, secret-scanning, Dependabot.
- **Phase 1 – Infra wiring**: every ConfigMap key referenced by the deployments is now
  declared; `postgres-init-script` actually applied by `deploy.sh`; port unification
  across compose + k8s + nginx; probes, resource limits, Ingress, Grafana provisioning
  with a starter dashboard, Prometheus scrape targets for all four Go services.
- **Phase 2a/b/c – Order management**: real Spring Security with HS256 JWT verification,
  dev token endpoint, manual authorisation helpers (`SecurityUtil.currentUserId()`),
  drop of the dangling Spring Cloud Stream `Consumer<String>` bean, working
  `KafkaListener` against `payment-events`, ObjectMapper-based JSON serialization,
  idempotency-key support with Redis cache, inventory decrement, fixed
  `OrderStateMachine` transitions, fixed tests, added a real `PaymentEventListenerTest`.
- **Phase 3 – Payment gateway**: `sprintf` actually works now, decimal-based wallet math
  with row-level locking, real escrow credit on `release`, real refund to buyer on
  `cancel`, configurable QR URL (no more hard-coded `http://qr-code-service:8000`),
  Kafka topic typo (`payment-event` → `payment-events`) fixed, real JWT validation
  middleware, Prometheus `/metrics` endpoint, unit tests against sqlite for the
  decimal helpers + wallet flows.
- **Phase 4 – QR code service**: HMAC-signed payloads, Postgres persistence, Redis cache,
  Kafka producer (`qr-validated`) and consumer (`order-events`), `/validate-qr` endpoint
  with single-use semantics, proper Dockerfile (was using a non-existent base tag),
  requirements pinned, async test suite.
- **Phase 5 – Chat integration**: safe webhook parsing (no unchecked type assertions),
  WebSocket hub at `/ws/:userId`, JWT middleware, normalised `conversation_cart_item`
  table replacing the JSON blob, state machine uses real numerics, unit tests for the
  parser.
- **Phase 6 – Notification service**: scheduled `RunRetryLoop` that finally fires
  `ProcessPendingRetries`, `order-events` bridge that auto-emits notifications on order
  state changes, JWT middleware, Prometheus endpoint, cache invalidation works on
  updates, dual-mode text/HTML templates.
- **Phase 7 – Observability**: Spring Boot Actuator with `/actuator/prometheus` and
  `/actuator/health/{liveness,readiness}`; Prometheus scrapes all five services;
  Zipkin reporter already on the classpath; Grafana auto-provisions the dataset + dashboard.
- **Phase 8 – Tests + docs**: `scripts/e2e.sh` runs the full happy path, REST client
  collection, `RUNBOOK.md` with secret rotation + Kafka restart + schema repair,
  rewritten README with corrected architecture diagram and topic matrix.

---

## BASST Integration (Phase 1 — dual-write)

Grabit is migrating from running its own Postgres ledger to delegating every money-movement to
[BASST](https://github.com/giant-MLA/basst). Phase 1 keeps the local ledger authoritative
while every reserve / capture / void is mirrored to `basst.wallet_holds` as a canonical
audit trail. Phase 2 (gated on 7 days of zero drift) flips authority.

### Vendored SDK

| Path | Vendors use |
| --- | --- |
| `basst-sdk/go/` | Go services: `payment-gateway-service`, future additions |
| `basst-sdk-java/` | Java/Spring Boot: `order-management-service` (Spring Security filter + Feign replacement) |

Each `go.mod` and `pom.xml` references the SDK via a `replace` / `basst-local` repository pointing at the vendored tree so the build resolves without publishing to a registry.

### Money-mirrored call sites

| Service | Phase-1 mirror | File |
| --- | --- | --- |
| `order-management-service.OrderService.createOrder` | `BasstBridge.mirrorAuthorize(hold with MERCHANT + PLATFORM splits)` | `…/service/OrderService.java` |
| `order-management-service.OrderService.completeOrder` | `BasstBridge.mirrorCapture(holdId)` on the row carrying `transactionId.startsWith("basst_")` | same |
| `order-management-service.OrderService.refundOrder` | `BasstBridge.mirrorVoid(holdId)` | same |
| `order-management-service.PackageService.createPackage` | `mirrorAuthorize` with DRIVER + MERCHANT + PLATFORM splits | `…/service/PackageService.java` |
| `order-management-service.PackageService.scanDelivery` | `mirrorCapture` on `basst_*` row | same |
| `order-management-service.PackageService.cancel` | `mirrorVoid` | same |
| `payment-gateway-service` Go side | `internal/basst/integration.go` exposes `MirrorAuthorize / MirrorCapture / MirrorVoid / MirrorReserveDelivery` and an opt-in `main.go` adapter | `internal/basst/integration.go` |

Each mirror call uses `Idempotency-Key` derived from the local order/package id, so the BASST
24h dedup catches retries safely. Mirror failures are logged and **never** fail the local op.

### JWT verification

The dev-mode HS256 path in `payment-gateway-service/middleware/security.go` is retained for
backwards compat but **replaced** by `middleware/basst_auth.go` when BASST is configured.
`order-management-service` adds `security/BasstJwtAuthFilter` (`OncePerRequestFilter`) that
calls `basst.identity().verifyBearer(bearer)` against BASST's JWKS and stamps the
`SecurityContextHolder` with `UsernamePasswordAuthenticationToken(sub, roles)`.

Production: deploy `BASST_ENABLED=true` + `BASST_BASE_URL` + `BASST_CLIENT_ID` + `BASST_CLIENT_SECRET`. Tokens issued by `/oidc/token` for each vendor are verified against `/oidc/.well-known/jwks.json`. The dev-mode HS256 bypass is no longer reachable.

**Note**: This is a demo/development platform. For production, swap to a real OIDC IdP,
externalise all secrets to a vault, enforce network policies, and add comprehensive
observability (tracing, profiling, log aggregation).
