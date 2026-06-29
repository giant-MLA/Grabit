#!/bin/bash
# Smoke-test the full happy-path flow over HTTP. Assumes `docker compose up -d`
# completed and the Nginx gateway is reachable at $E2E_HOST (default localhost).

set -euo pipefail

HOST="${E2E_HOST:-http://localhost}"
HDR='-H Content-Type:application/json'

echo "▶ Minting buyer dev token…"
TOKEN=$(curl -s -X POST "$HOST:8085/auth/dev-token" -H "Content-Type: application/json" \
  -d '{"userId":"buyer1","roles":["BUYER"],"ttlSeconds":3600}' | jq -r .token)
[[ -z "$TOKEN" || "$TOKEN" == "null" ]] && { echo "no token"; exit 1; }

echo "▶ Creating wallet…"
curl -s -X POST "$HOST:8082/wallets/buyer1" -H "Authorization: Bearer $TOKEN" > /dev/null

echo "▶ Creating product…"
PID=$(curl -s -X POST "$HOST:8085/api/products" \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"sellerId":"seller1","name":"E2E Phone","price":99.99,"currencyCode":"USD","stockQuantity":50,"isActive":true}' \
  | jq -r .productId)
echo "   productId=$PID"

echo "▶ Creating order…"
ORDER=$(curl -s -X POST "$HOST:8085/api/orders" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Idempotency-Key: e2e-$(date +%s)" \
  -H "Content-Type: application/json" \
  -d "{\"buyerId\":\"buyer1\",\"sellerId\":\"seller1\",\"platformId\":\"platform-001\",\"amount\":99.99,\"transactionFee\":2.0,\"currencyCode\":\"USD\"}")
ORDER_ID=$(echo "$ORDER" | jq -r .data.orderId)
echo "   orderId=$ORDER_ID"

echo "▶ Confirming…"
curl -s -X POST "$HOST:8085/api/orders/$ORDER_ID/confirm" -H "Authorization: Bearer $TOKEN" > /dev/null

echo "▶ Generating QR…"
PAYLOAD=$(curl -s -X POST "$HOST:8000/generate-qr" -H "Content-Type: application/json" \
  -d "{\"orderId\":\"$ORDER_ID\",\"amount\":\"99.99\"}" | jq -r .payload)

echo "▶ Validating QR…"
curl -s -X POST "$HOST:8000/validate-qr" -H "Content-Type: application/json" \
  -d "{\"payload\":\"$PAYLOAD\",\"orderId\":\"$ORDER_ID\"}"

echo "▶ Completing order…"
curl -s -X POST "$HOST:8085/api/orders/$ORDER_ID/complete?qrCode=$PAYLOAD" \
  -H "Authorization: Bearer $TOKEN"

echo ""
echo "✅ E2E happy-path completed"
