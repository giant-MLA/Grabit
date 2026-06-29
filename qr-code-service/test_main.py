"""Pytest suite for the QR Code Service.

Run with:
    pip install -r requirements.txt pytest pytest-asyncio httpx
    pytest -q
"""

from __future__ import annotations

import asyncio
import importlib
import os
import sys
from pathlib import Path

import pytest
from httpx import ASGITransport, AsyncClient

# Force a fresh in-memory SQLite + deterministic HMAC secret before importing main.
os.environ["DATABASE_URL"] = "sqlite+aiosqlite:///file:test_qr?mode=memory&cache=shared&uri=true"
os.environ.setdefault("HMAC_SECRET", "test-secret-xyz")

# Remove any leftover on-disk test DB so init_db runs against the in-memory one.
db_path = Path(__file__).parent / "test_qr.db"
if db_path.exists():
    db_path.unlink()

sys.path.insert(0, str(Path(__file__).parent))


@pytest.fixture(scope="session")
def app_module():
    """Import main once per test session; run init_db() explicitly because
    ASGITransport doesn't always fire lifespan for shared in-memory engines."""
    mod = importlib.import_module("main")

    async def _init():
        await mod.init_db()

    asyncio.get_event_loop().run_until_complete(_init()) if False else asyncio.run(_init())
    return mod


@pytest.fixture
async def client(app_module):
    transport = ASGITransport(app=app_module.app)
    async with AsyncClient(transport=transport, base_url="http://test") as ac:
        yield ac


@pytest.mark.asyncio
async def test_health(client):
    r = await client.get("/health")
    assert r.status_code == 200
    body = r.json()
    assert body["status"] == "ok"
    assert body["service"] == "qr-code-service"


def test_routes_registered(app_module):
    """Smoke check: FastAPI exposes the documented routes (plus built-ins)."""
    expected_paths = {"/generate-qr", "/validate-qr", "/health", "/metrics"}
    builtin_paths = {"/openapi.json", "/docs", "/docs/oauth2-redirect", "/redoc"}
    for route in app_module.app.routes:
        if hasattr(route, "path"):
            path = route.path
            if path in expected_paths or path.startswith("/qr/") or path in builtin_paths:
                continue
            raise AssertionError(f"unexpected route: {path}")


@pytest.mark.asyncio
async def test_generate_qr_returns_signed_payload(client):
    r = await client.post("/generate-qr", json={"orderId": "ord-test-1", "amount": "12.50"})
    assert r.status_code == 200, r.text
    body = r.json()
    assert body["payload"], "empty payload"
    assert body["qrImage"], "empty qrImage"
    assert body["qrId"], "empty qrId"
    assert body["expiresAt"], "empty expiresAt"


@pytest.mark.asyncio
async def test_generate_then_validate_round_trip(client):
    gen = (await client.post("/generate-qr",
                              json={"orderId": "ord-test-2", "amount": "50.00"})).json()
    r = await client.post("/validate-qr",
                          json={"payload": gen["payload"], "orderId": "ord-test-2"})
    assert r.status_code == 200, r.text
    body = r.json()
    assert body["valid"] is True
    assert body["orderId"] == "ord-test-2"


@pytest.mark.asyncio
async def test_redeeming_twice_fails(client):
    gen = (await client.post("/generate-qr",
                              json={"orderId": "ord-test-3", "amount": "1.00"})).json()
    r1 = await client.post("/validate-qr",
                            json={"payload": gen["payload"], "orderId": "ord-test-3"})
    r2 = await client.post("/validate-qr",
                            json={"payload": gen["payload"], "orderId": "ord-test-3"})
    assert r1.json()["valid"] is True
    assert r2.json()["valid"] is False
    assert r2.json()["reason"] == "already_redeemed"


@pytest.mark.asyncio
async def test_signature_tamper_rejected(client):
    """Decode, swap a char in the embedded signature field, re-encode. The
    resulting payload is structurally valid JSON but the HMAC fails."""
    import base64
    import json as _json

    gen = (await client.post("/generate-qr",
                              json={"orderId": "ord-test-4", "amount": "1.00"})).json()
    pad = "=" * (-len(gen["payload"]) % 4)
    raw = base64.urlsafe_b64decode(gen["payload"] + pad)
    doc = _json.loads(raw)
    # Flip one bit of the hex signature — still parseable but HMAC fails.
    original_sig = doc["sig"]
    flipped = ("0" if original_sig[0] != "0" else "1") + original_sig[1:]
    doc["sig"] = flipped
    tampered_b64 = base64.urlsafe_b64encode(_json.dumps(doc, separators=(",", ":")).encode()).decode().rstrip("=")

    r = await client.post("/validate-qr",
                          json={"payload": tampered_b64, "orderId": "ord-test-4"})
    body = r.json()
    assert body["valid"] is False
    assert body["reason"] == "bad_signature"


@pytest.mark.asyncio
async def test_order_id_mismatch(client):
    gen = (await client.post("/generate-qr",
                              json={"orderId": "ord-test-5", "amount": "1.00"})).json()
    r = await client.post("/validate-qr",
                          json={"payload": gen["payload"], "orderId": "ord-other"})
    assert r.json()["valid"] is False
    assert r.json()["reason"] == "order_id_mismatch"


@pytest.mark.asyncio
async def test_metrics_endpoint(client):
    r = await client.get("/metrics")
    assert r.status_code == 200
    assert r.headers["content-type"].startswith("text/plain") or "prometheus" in r.headers.get("content-type", "")
