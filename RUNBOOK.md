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

## Topics & contracts

| Topic               | Direction     | Producer               | Consumer(s)                          |
|---------------------|---------------|------------------------|--------------------------------------|
| `order-events`      | publishes     | order-management       | notification-service, payment-gateway |
| `payment-events`    | publishes     | payment-gateway        | order-management (PaymentEventListener) |
| `qr-validated`      | publishes     | qr-code-service        | payment-gateway (future)             |

## Security model

- **Auth**: HS256 JWT issued by `/auth/dev-token` (dev/test profile only); production
  should integrate an OIDC IdP. Tokens carry `sub` and `roles` claims.
- **Service-to-service**: payment-gateway and chat-integration share `JWT_SECRET` for
  JWT verification. The HMAC shared with QR (`HMAC_SECRET`) is independent.
- **Network**: All inside-cluster service-to-service calls run on private ports via
  ClusterIP services; only Nginx is publicly exposed.
- **DB**: PostgreSQL with SCRAM-SHA-256; passwords must be rotated by replacing the
  `payment-platform-secrets` Secret.
