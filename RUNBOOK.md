# Grabit/Milkshake — Operator Runbook

## Quick start (Docker Compose)

```bash
cp .env.example .env             # edit secrets
./build-images.sh                # build all images
docker compose up -d              # start postgres, redis, kafka, all services, nginx, prom, grafana
./scripts/e2e.sh                 # run the smoke-test flow
```

Services then listen at:

| Service                | Port  | Health                                |
|------------------------|-------|---------------------------------------|
| Nginx gateway          | 80    | http://localhost/healthz              |
| Order Management       | 8085  | http://localhost:8085/actuator/health |
| Payment Gateway        | 8082  | http://localhost:8082/health          |
| QR Code Service        | 8000  | http://localhost:8000/health          |
| Notification           | 8084  | http://localhost:8084/health          |
| Chat Integration       | 8086  | http://localhost:8086/health          |
| Kafka UI               | 8080  | http://localhost:8080                 |
| Redis Commander        | 8081  | http://localhost:8081                 |
| Zipkin                 | 9411  | http://localhost:9411                 |
| Prometheus             | 9090  | http://localhost:9090                 |
| Grafana                | 3000  | http://localhost:3000                 |

## Quick start (Kubernetes)

```bash
CLUSTER_TOOL=kind ./build-images.sh
./deploy.sh
kubectl get pods -n default
```

The Nginx NodePort is exposed on `30080`. Access Swagger for the order service at
`http://localhost:30080/api/orders/...`. Switch to a real Ingress by editing
`k8s/services/nginx.yaml` and pointing DNS at the cluster.

## Day-2 operations

### Restart Kafka cleanly

The platform uses KRaft (no ZooKeeper). To restart the broker:

```bash
kubectl delete pod kafka-0 -n default
kubectl rollout status deployment/kafka -n default
```

Re-publish cached messages: every topic has `cleanup.policy=delete`; the auto-created
internal `__consumer_offsets` topic is rebuilt by KRaft.

### Fix a drifted Flyway schema

```bash
kubectl exec -it $(kubectl get pod -l app=order-management -o name | head -1) -n default -- \
  java -jar app.jar --spring.flyway.repair
```

### Rotate the JWT signing secret

1. Update `JWT_SECRET` in `k8s/services/secrets.yaml` (and `.env` locally).
2. `kubectl apply -f k8s/services/secrets.yaml`.
3. Restart both order-management, chat-integration and payment-gateway.
4. Re-issue dev tokens.

### Rotate the QR HMAC secret

This invalidates **all outstanding QR codes**. Set `HMAC_SECRET` (and `QR_HMAC_SECRET` in
payment-gateway) to the same new value, then redeploy qr-code-service and payment-gateway.

### Inspect a stuck notification

```bash
kubectl exec -it $(kubectl get pod -l app=postgres -o name | head -1) -n default -- \
  psql -U postgres -d notification_service_db -c \
  "SELECT id,status,retry_count,scheduled_at,error_message FROM notifications ORDER BY created_at DESC LIMIT 10;"
```

## Troubleshooting

| Symptom                                | Likely cause                                            | Fix                                                    |
|----------------------------------------|--------------------------------------------------------|--------------------------------------------------------|
| 502 on `/api/orders`                   | Nginx upstream port mismatch (`8083` vs `8085`)        | Edit `k8s/services/nginx.yaml`; service already on `8083` |
| `env-config` key not found             | stale pod after ConfigMap edit                          | `kubectl rollout restart deployment/<svc>`             |
| `payment-gateway` returns 500 on reserve | QR service down                                        | Check `qr-code-service` pod, /health endpoint          |
| Wallet balance drift                   | Legacy `float64` row from old deploys                  | Migrate to decimal DB column                          |
| Notification never fires               | Was publishing to `notification-events` (now `order-events`) | Order events now bridge via OrderEventNotifier    |
| `Invalid token` after flipping `BASST_ENABLED=true` | Service still serving the dev HS256 verifier               | Restart after the ENV is read on boot. `middleware/security.go` falls back to dev mode when `BASST_ENABLED=false`, not the other way around |
| Mirrored hold mismatches the local row | Dual-write drift (Phase 1 expected < 0.01 TZS per 24h) | `kubectl logs ... \| grep "basst dual-write"`; check `BASST_BASE_URL` reachability + clock skew; emergency: set `BASST_ENABLED=false` and run `notifications/payment-gateway` in local-only mode |
| `401 Unauthorized` on every API call with no token | Spring Security dev profile bypass not active          | Start with `-Dspring.profiles.active=dev` or set `BASST_ENABLED=true` with valid vendor credentials; dev `permitAll()` only fires when both are absent |

### BASST dual-write failure modes

The Phase-1 mirror is **best-effort, never blocking**. If `BASST_ENABLED=true` and the BASST
API is unreachable, every `Mirror*` call returns silently after a 5 s timeout. Symptom of a
leak is a steady rise in `basst_outbox_pending` lag (visible via `basst-expire` + `basst-outbox`
Prometheus metrics — exported on every binary's `/metrics`). When lag crosses 60 s:

1. Check `basst-api` /healthz first.
2. Inspect `kubernetes logs deployment/basst-api` for `closed` Postgres pool errors.
3. If the issue is a stale Postgres connection: restart `basst-api` + `basst-outbox` together
   (outbox needs the same DB connections).
4. If lag persists past 5 min, kill the mirror path entirely by setting
   `BASST_ENABLED=false` on the vendor service(s). Local ledgers continue to settle, BASST is
   simply out of sync until you can backfill manually.

## Topics & contracts

| Topic               | Direction     | Producer               | Consumer(s)                          |
|---------------------|---------------|------------------------|--------------------------------------|
| `order-events`      | publishes     | order-management       | notification-service, payment-gateway |
| `payment-events`    | publishes     | payment-gateway        | order-management (PaymentEventListener) |
| `qr-validated`      | publishes     | qr-code-service        | payment-gateway (future)             |

## Security model

- **Auth (Phase 1)**: BASST-issued RS256 JWTs (preferred). Dev profile still mints HS256
  tokens via `/auth/dev-token` and accepts them — both payment-gateway's `BasstAuthMiddleware`
  and order-management's `BasstJwtAuthFilter` use the SDK's `identity.verifyBearer()` against
  `/oidc/.well-known/jwks.json` when `BASST_ENABLED=true`. Tokens carry `sub`, `aud`, `scope`,
  `basst_tier`. `kid` is mandatory in the JWT header; the JWKS cache refreshes every 10 min
  and on unknown `kid`.
- **Service-to-service (Phase 1)**: payment-gateway uses client_credentials JWTs issued by
  BASST (same env contract: `BASST_CLIENT_ID` + `BASST_CLIENT_SECRET`). chat-integration and
  notification-service keep their HS256 dev secrets until Phase 2 — at that point the Phase-1
  mirror writes become authoritative and the local ledgers are torn down.
- **Network**: All inside-cluster service-to-service calls run on private ports via
  ClusterIP services; only Nginx is publicly exposed.
- **DB**: PostgreSQL with SCRAM-SHA-256; passwords must be rotated by replacing the
  `payment-platform-secrets` Secret.
