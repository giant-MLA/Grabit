"""
Grabit / Milkshake — QR Code Service.

Responsibilities:
* `POST /generate-qr` — issue a signed QR payload tied to an order.
* `POST /validate-qr` — verify a QR was issued by us and is not yet redeemed.
* `GET  /health`     — liveness/readiness for k8s.
* `GET  /metrics`    — Prometheus exposition (if prometheus_client installed).
* Kafka:
    * Consumes `order-events` (status=PAYMENT_RESERVED) → auto-generates a QR.
    * Publishes `qr-validated` after every successful validation.

Security:
* Payloads are signed with HMAC-SHA256 using `HMAC_SECRET`. The same secret
  must be configured on payment-gateway for offline verification if needed.
* Codes are single-use; redeeming flips `redeemed=true` in Postgres.
"""

from __future__ import annotations

import asyncio
import base64
import hashlib
import hmac
import io
import json
import logging
import os
import time
import uuid
from contextlib import asynccontextmanager
from datetime import datetime, timedelta, timezone

from aiokafka import AIOKafkaConsumer, AIOKafkaProducer
from fastapi import Depends, FastAPI, HTTPException, status
from fastapi.responses import Response
from pydantic import BaseModel, Field
from pydantic_settings import BaseSettings
from sqlalchemy import Boolean, Column, DateTime, Integer, String, select
from sqlalchemy.ext.asyncio import AsyncSession, async_sessionmaker, create_async_engine
from sqlalchemy.orm import DeclarativeBase

import qrcode

LOG = logging.getLogger("qr-service")
logging.basicConfig(level=os.getenv("LOG_LEVEL", "INFO"))


# ----------------------------------------------------------------------
# Settings
# ----------------------------------------------------------------------
class Settings(BaseSettings):
    database_url: str = Field(
        default="sqlite+aiosqlite:///./qr.db",
        alias="DATABASE_URL",
    )
    redis_url: str | None = Field(default=None, alias="REDIS_URL")
    kafka_brokers: str = Field(default="kafka:29092", alias="KAFKA_BROKERS")
    hmac_secret: str = Field(default="change-me-shared-with-qr-service", alias="HMAC_SECRET")
    qr_topic_order_events: str = Field(default="order-events", alias="QR_TOPIC_ORDER_EVENTS")
    qr_topic_validated: str = Field(default="qr-validated", alias="QR_TOPIC_VALIDATED")
    qr_ttl_minutes: int = Field(default=60 * 24 * 7, alias="QR_TTL_MINUTES")
    qr_box_size: int = Field(default=10, alias="QR_BOX_SIZE")

    class Config:
        env_prefix = ""


settings = Settings()


# ----------------------------------------------------------------------
# Database
# ----------------------------------------------------------------------
class Base(DeclarativeBase):
    pass


class QrCode(Base):
    __tablename__ = "qr_codes"

    id = Column(String, primary_key=True, default=lambda: str(uuid.uuid4()))
    order_id = Column(String, index=True, nullable=False)
    amount = Column(String, nullable=False)
    currency = Column(String, default="USD")
    signed_payload = Column(String, nullable=False, unique=True)
    qr_png_b64 = Column(String, nullable=False)
    short_token = Column(String, nullable=False, unique=True, index=True)
    issued_at = Column(DateTime, default=lambda: datetime.now(timezone.utc), nullable=False)
    expires_at = Column(DateTime, nullable=False)
    redeemed = Column(Boolean, default=False, nullable=False)
    redeemed_at = Column(DateTime, nullable=True)
    scan_count = Column(Integer, default=0, nullable=False)


engine = create_async_engine(settings.database_url, future=True)
SessionLocal = async_sessionmaker(engine, expire_on_commit=False, class_=AsyncSession)


async def init_db() -> None:
    async with engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)


async def get_session() -> AsyncSession:
    async with SessionLocal() as session:
        yield session


# ----------------------------------------------------------------------
# Redis cache (optional)
# ----------------------------------------------------------------------
try:
    import redis.asyncio as redis_async

    redis_client = redis_async.from_url(settings.redis_url, decode_responses=True) if settings.redis_url else None
except Exception:  # pragma: no cover - optional dep
    redis_client = None


# ----------------------------------------------------------------------
# Kafka
# ----------------------------------------------------------------------
kafka_consumer: AIOKafkaConsumer | None = None
kafka_producer: AIOKafkaProducer | None = None


async def kafka_lifespan(app: FastAPI):
    global kafka_consumer, kafka_producer
    try:
        kafka_producer = AIOKafkaProducer(bootstrap_servers=settings.kafka_brokers.split(","))
        await kafka_producer.start()

        kafka_consumer = AIOKafkaConsumer(
            settings.qr_topic_order_events,
            bootstrap_servers=settings.kafka_brokers.split(","),
            group_id="qr-code-service",
            auto_offset_reset="earliest",
        )
        await kafka_consumer.start()
        asyncio.create_task(_consume_order_events(kafka_consumer))
        LOG.info("kafka connected")
    except Exception as exc:
        LOG.warning("kafka unavailable: %s (events disabled)", exc)
        kafka_producer = None
        kafka_consumer = None

    yield

    if kafka_consumer:
        await kafka_consumer.stop()
    if kafka_producer:
        await kafka_producer.stop()
    if redis_client:
        await redis_client.close()
    await engine.dispose()


async def _consume_order_events(consumer: AIOKafkaConsumer) -> None:
    async for msg in consumer:
        try:
            payload = json.loads(msg.value)
        except Exception:
            continue
        status_name = payload.get("status")
        if status_name != "PAYMENT_RESERVED":
            continue
        order_id = payload.get("orderId") or payload.get("order_id")
        amount = payload.get("amount")
        if not order_id or amount is None:
            continue
        try:
            async with SessionLocal() as session:
                db_code = await issue_qr(session, order_id=order_id, amount=str(amount))
            LOG.info("auto-generated QR for order %s", order_id)
            if redis_client:
                await redis_client.setex(f"qr:{db_code.short_token}", 600, db_code.short_token)
        except Exception as exc:
            LOG.exception("auto-generate failed for %s: %s", order_id, exc)


# ----------------------------------------------------------------------
# Crypto / signing
# ----------------------------------------------------------------------
def _sign(order_id: str, amount: str, expires_at: datetime, nonce: str) -> str:
    msg = f"{order_id}|{amount}|{int(expires_at.timestamp())}|{nonce}".encode()
    sig = hmac.new(settings.hmac_secret.encode(), msg, hashlib.sha256).hexdigest()
    return sig


def make_payload(order_id: str, amount: str, expires_at: datetime, nonce: str) -> dict:
    return {
        "orderId": order_id,
        "amount": amount,
        "exp": int(expires_at.timestamp()),
        "nonce": nonce,
        "sig": _sign(order_id, amount, expires_at, nonce),
    }


def encode_payload(payload: dict) -> str:
    raw = json.dumps(payload, separators=(",", ":"), sort_keys=True).encode()
    return base64.urlsafe_b64encode(raw).decode().rstrip("=")


def decode_payload(token: str) -> dict:
    pad = "=" * (-len(token) % 4)
    raw = base64.urlsafe_b64decode(token + pad)
    return json.loads(raw)


def verify_signature(payload: dict) -> bool:
    sig = payload.pop("sig", None)
    expected = _sign(payload["orderId"], payload["amount"],
                     datetime.fromtimestamp(payload["exp"], tz=timezone.utc),
                     payload["nonce"])
    return hmac.compare_digest(sig or "", expected)


def render_png(payload_str: str) -> str:
    qr = qrcode.QRCode(
        version=1,
        error_correction=qrcode.constants.ERROR_CORRECT_LEVEL_H,
        box_size=settings.qr_box_size,
        border=4,
    )
    qr.add_data(payload_str)
    qr.make(fit=True)
    img = qr.make_image(fill_color="black", back_color="white")
    buf = io.BytesIO()
    img.save(buf, format="PNG")
    return base64.b64encode(buf.getvalue()).decode()


# ----------------------------------------------------------------------
# Business logic
# ----------------------------------------------------------------------
class GenerateReq(BaseModel):
    orderId: str = Field(min_length=1)
    amount: str = Field(min_length=1)
    currency: str = "USD"


class GenerateResp(BaseModel):
    qrId: str
    payload: str  # base64url(JSON+signed)
    qrImage: str  # base64(PNG)
    expiresAt: str


class ValidateReq(BaseModel):
    payload: str
    orderId: str


class ValidateResp(BaseModel):
    valid: bool
    orderId: str | None = None
    amount: str | None = None
    reason: str | None = None


async def issue_qr(session: AsyncSession, order_id: str, amount: str, currency: str = "USD") -> QrCode:
    expires_at = datetime.now(timezone.utc) + timedelta(minutes=settings.qr_ttl_minutes)
    nonce = uuid.uuid4().hex
    payload = make_payload(order_id, amount, expires_at, nonce)
    payload_str = encode_payload(payload)
    qr_png = render_png(payload_str)

    db_code = QrCode(
        order_id=order_id,
        amount=amount,
        currency=currency,
        signed_payload=payload_str,
        qr_png_b64=qr_png,
        short_token=nonce,
        expires_at=expires_at,
        redeemed=False,
        scan_count=0,
    )
    session.add(db_code)
    await session.commit()
    return db_code


async def validate_qr(session: AsyncSession, payload: str, expected_order_id: str) -> ValidateResp:
    try:
        decoded = decode_payload(payload)
    except Exception:
        return ValidateResp(valid=False, reason="malformed_payload")

    if not verify_signature(dict(decoded)):
        return ValidateResp(valid=False, reason="bad_signature")

    if decoded["orderId"] != expected_order_id:
        return ValidateResp(valid=False, reason="order_id_mismatch")

    expires_at = datetime.fromtimestamp(decoded["exp"], tz=timezone.utc)
    if expires_at < datetime.now(timezone.utc):
        return ValidateResp(valid=False, reason="expired")

    # Find by short_token to ensure single-use semantics.
    nonce = decoded["nonce"]
    q = await session.execute(select(QrCode).where(QrCode.short_token == nonce))
    db_code = q.scalar_one_or_none()
    if db_code is None:
        return ValidateResp(valid=False, reason="unknown_code")
    if db_code.redeemed:
        return ValidateResp(valid=False, reason="already_redeemed")
    if db_code.scan_count >= 5:
        return ValidateResp(valid=False, reason="scan_limit_exceeded")

    db_code.scan_count += 1
    db_code.redeemed = True
    db_code.redeemed_at = datetime.now(timezone.utc)
    await session.commit()

    if kafka_producer:
        try:
            await kafka_producer.send_and_wait(
                settings.qr_topic_validated,
                json.dumps({
                    "orderId": db_code.order_id,
                    "amount": db_code.amount,
                    "validatedAt": db_code.redeemed_at.isoformat(),
                }).encode(),
            )
        except Exception as exc:
            LOG.warning("could not publish qr-validated: %s", exc)

    return ValidateResp(
        valid=True,
        orderId=db_code.order_id,
        amount=db_code.amount,
    )


# ----------------------------------------------------------------------
# FastAPI app
# ----------------------------------------------------------------------
@asynccontextmanager
async def lifespan(app: FastAPI):
    await init_db()
    # Spawn kafka lifespan concurrently.
    async def _kafka():
        async with kafka_lifespan(app):
            yield
    # Use the simple version: start kafka as background task.
    task = asyncio.create_task(_kafka_runtime(app))
    try:
        yield
    finally:
        task.cancel()


kafka_task: asyncio.Task | None = None


@asynccontextmanager
async def _kafka_runtime(app: FastAPI):
    global kafka_consumer, kafka_producer
    try:
        kafka_producer = AIOKafkaProducer(bootstrap_servers=settings.kafka_brokers.split(","))
        await kafka_producer.start()
        kafka_consumer = AIOKafkaConsumer(
            settings.qr_topic_order_events,
            bootstrap_servers=settings.kafka_brokers.split(","),
            group_id="qr-code-service",
            auto_offset_reset="earliest",
        )
        await kafka_consumer.start()
        asyncio.create_task(_consume_order_events(kafka_consumer))
        LOG.info("kafka up")
    except Exception as exc:
        LOG.warning("kafka disabled: %s", exc)
        kafka_producer = None
        kafka_consumer = None

    try:
        yield
    finally:
        try:
            if kafka_consumer:
                await kafka_consumer.stop()
            if kafka_producer:
                await kafka_producer.stop()
        except Exception:
            pass


app = FastAPI(title="Grabit QR Code Service", lifespan=lifespan)


@app.get("/health")
async def health() -> dict:
    return {"status": "ok", "service": "qr-code-service"}


@app.post("/generate-qr", response_model=GenerateResp)
async def generate_qr(req: GenerateReq, session: AsyncSession = Depends(get_session)) -> GenerateResp:
    db_code = await issue_qr(session, req.orderId, req.amount, req.currency)
    return GenerateResp(
        qrId=db_code.short_token,
        payload=db_code.signed_payload,
        qrImage=db_code.qr_png_b64,
        expiresAt=db_code.expires_at.isoformat(),
    )


@app.post("/validate-qr", response_model=ValidateResp)
async def validate(req: ValidateReq, session: AsyncSession = Depends(get_session)) -> ValidateResp:
    return await validate_qr(session, req.payload, req.orderId)


@app.get("/qr/{short_token}/image")
async def image(short_token: str, session: AsyncSession = Depends(get_session)) -> Response:
    q = await session.execute(select(QrCode).where(QrCode.short_token == short_token))
    db_code = q.scalar_one_or_none()
    if db_code is None:
        raise HTTPException(status_code=404, detail="unknown")
    raw = base64.b64decode(db_code.qr_png_b64)
    return Response(content=raw, media_type="image/png")


@app.get("/metrics")
async def metrics() -> Response:
    try:
        from prometheus_client import CONTENT_TYPE_LATEST, generate_latest
        return Response(content=generate_latest(), media_type=CONTENT_TYPE_LATEST)
    except ImportError:
        return Response(content="# prometheus_client not installed", media_type="text/plain")
