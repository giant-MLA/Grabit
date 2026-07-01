package com.paymentplatform.service;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.google.zxing.BarcodeFormat;
import com.google.zxing.client.j2se.MatrixToImageWriter;
import com.google.zxing.common.BitMatrix;
import com.google.zxing.qrcode.QRCodeWriter;

import com.basst.sdk.Models;
import com.paymentplatform.config.KafkaConfig;
import com.paymentplatform.domain.event.OrderEvent;
import com.paymentplatform.domain.exception.InvalidOrderStateException;
import com.paymentplatform.domain.exception.OrderNotFoundException;
import com.paymentplatform.domain.model.*;
import com.paymentplatform.dto.*;
import com.paymentplatform.repository.*;
import com.paymentplatform.security.SecurityUtil;

import io.micrometer.tracing.Tracer;
import io.micrometer.tracing.annotation.NewSpan;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.io.ByteArrayOutputStream;
import java.math.BigDecimal;
import java.time.ZonedDateTime;
import java.util.*;
import java.util.concurrent.TimeUnit;
import java.util.stream.Collectors;

/**
 * Package delivery lifecycle service.
 *
 * Responsibilities:
 *   - Create a PackageDelivery + Order pair sharing a single UUID
 *   - Reserve payment in the payment-gateway-service escrow
 *   - Mint a QR code (used by the recipient to release escrow on delivery)
 *   - Track driver status updates (PICKED_UP / IN_TRANSIT / DELIVERED)
 *   - Verify recipient QR scan and trigger escrow release
 *
 * The escrow semantics are identical to the standard Order flow: funds are
 * held by the platform until the QR code is scanned. When the recipient
 * scans, a PACKAGE_QR_SCANNED event is published on the {@code order-events}
 * topic; the payment-gateway-service consumes it and splits the held funds
 * into:
 *
 *   1. delivery_cost  → driver wallet
 *   2. declared_value → seller / merchant wallet (when applicable)
 *
 * Both payouts happen atomically in a single transaction in
 * payment-gateway-service so partial releases are impossible.
 */
@Service
public class PackageService {

    private static final Logger logger = LoggerFactory.getLogger(PackageService.class);

    @org.springframework.beans.factory.annotation.Autowired(required = false)
    private com.paymentplatform.config.BasstBridge basstBridge;

    private final PackageRepository packageRepository;
    private final PackageStatusHistoryRepository statusHistoryRepository;
    private final OrderRepository orderRepository;
    private final UserRepository userRepository;
    private final PaymentTransactionRepository paymentTransactionRepository;
    private final QrCodeRepository qrCodeRepository;
    private final PaymentClient paymentClient;
    private final EventPublisher eventPublisher;
    private final IdempotencyService idempotencyService;
    private final ObjectMapper objectMapper;
    private final RedisTemplate<String, Object> redisTemplate;
    private final Tracer tracer;

    @Value("${package.qr.ttl-days:7}")
    private int qrTtlDays;

    @Value("${package.delivery.platform-id:DASHRIDE}")
    private String platformId;

    public PackageService(
            PackageRepository packageRepository,
            PackageStatusHistoryRepository statusHistoryRepository,
            OrderRepository orderRepository,
            UserRepository userRepository,
            PaymentTransactionRepository paymentTransactionRepository,
            QrCodeRepository qrCodeRepository,
            PaymentClient paymentClient,
            EventPublisher eventPublisher,
            IdempotencyService idempotencyService,
            ObjectMapper objectMapper,
            RedisTemplate<String, Object> redisTemplate,
            Tracer tracer) {
        this.packageRepository = packageRepository;
        this.statusHistoryRepository = statusHistoryRepository;
        this.orderRepository = orderRepository;
        this.userRepository = userRepository;
        this.paymentTransactionRepository = paymentTransactionRepository;
        this.qrCodeRepository = qrCodeRepository;
        this.paymentClient = paymentClient;
        this.eventPublisher = eventPublisher;
        this.idempotencyService = idempotencyService;
        this.objectMapper = objectMapper;
        this.redisTemplate = redisTemplate;
        this.tracer = tracer;
    }

    // -------------------------------------------------------------------
    // CREATE
    // -------------------------------------------------------------------
    @Transactional
    @NewSpan("create-package")
    public PackageResponse createPackage(CreatePackageRequest request) {
        // Sender existence + role check (SENDER role is the same as BUYER for the moment).
        Users sender = userRepository.findById(request.getSenderUserId())
                .orElseThrow(() -> new IllegalArgumentException("Sender not found: " + request.getSenderUserId()));
        if (sender.getRoles() == null || !sender.getRoles().contains(Users.Role.BUYER)) {
            throw new IllegalArgumentException("Sender must have BUYER role");
        }

        String idempotencyKey = currentIdempotencyKey();
        Optional<PackageResponse> cached = idempotencyService.lookup(PackageResponse.class, idempotencyKey);
        if (cached.isPresent()) return cached.get();

        String packageId = UUID.randomUUID().toString();
        String orderId = packageId; // share ids — escrow is per-order

        BigDecimal totalAmount = request.getDeclaredValue()
                .add(request.getDeliveryCost())
                .add(Optional.ofNullable(request.getTransactionFee()).orElse(BigDecimal.ZERO));

        // Build the underlying Order so the existing escrow path applies.
        Order order = new Order();
        order.setOrderId(orderId);
        order.setBuyerId(request.getSenderUserId());
        order.setSellerId(Optional.ofNullable(request.getMerchantSellerId()).orElse(platformId));
        order.setPlatformId(platformId);
        order.setAmount(request.getDeclaredValue());
        order.setTransactionFee(request.getTransactionFee());
        order.setCurrencyCode(request.getCurrencyCode());
        order.setStatus(OrderStatus.CREATED);
        order.setPaymentStatus(PaymentStatus.PENDING);
        order.setDeliveryAddress(request.getRecipientAddress());
        order.setDeliveryCity(request.getRecipientCity());
        order.setDeliveryState(request.getRecipientState());
        order.setDeliveryPostalCode(request.getRecipientPostalCode());
        order.setDeliveryCountry(request.getRecipientCountry());
        order.setContactPhone(request.getRecipientPhone());
        order.setContactEmail(request.getRecipientEmail());
        order.setDeliveryCost(request.getDeliveryCost());
        order.setDeliveryMethod("PACKAGE_DELIVERY");
        orderRepository.save(order);

        // Reserve escrow via payment-gateway-service.
        PaymentReservationRequest paymentRequest = new PaymentReservationRequest(
                totalAmount.doubleValue(),
                Optional.ofNullable(request.getTransactionFee()).orElse(BigDecimal.ZERO).doubleValue(),
                orderId);
        PaymentReservationResponse paymentResponse;
        try {
            paymentResponse = paymentClient.reservePayment(request.getSenderUserId(), paymentRequest);
        } catch (Exception e) {
            logger.error("Failed to reserve payment for package: {}", packageId, e);
            throw new RuntimeException("Payment reservation failed: " + e.getMessage(), e);
        }

        PaymentTransaction reserveTx = new PaymentTransaction();
        reserveTx.setTransactionId(UUID.randomUUID().toString());
        reserveTx.setOrderId(orderId);
        reserveTx.setTransactionType("RESERVE");
        reserveTx.setAmount(totalAmount);
        reserveTx.setCurrencyCode(order.getCurrencyCode());
        reserveTx.setStatus("RESERVED");
        paymentTransactionRepository.save(reserveTx);

        // Phase 1 dual-write: mirror the package escrow reserve to BASST
        // with DRIVER / MERCHANT / PLATFORM splits. On success the local
        // transaction row's transactionId gets a "basst_<hold_id>" prefix
        // so the downstream scanDelivery / cancel mirror calls match.
        // Best-effort: BASST outage leaves the local UUID in place.
        if (basstBridge != null) {
            try {
                String currency = order.getCurrencyCode();
                java.util.List<Models.Split> splits = new java.util.ArrayList<>();
                BigDecimal declared = Optional.ofNullable(request.getDeclaredValue()).orElse(BigDecimal.ZERO);
                BigDecimal delivery = Optional.ofNullable(request.getDeliveryCost()).orElse(BigDecimal.ZERO);
                BigDecimal fee = Optional.ofNullable(request.getTransactionFee()).orElse(BigDecimal.ZERO);
                String driverId = request.getDriverUserId() != null ? request.getDriverUserId() : "00000000-0000-0000-0000-0000000000dd";
                if (declared.signum() > 0) {
                    splits.add(new Models.Split(request.getSenderUserId(), declared.toPlainString(), "MERCHANT", null));
                }
                if (delivery.signum() > 0) {
                    splits.add(new Models.Split(driverId, delivery.toPlainString(), "DRIVER", null));
                }
                if (fee.signum() > 0) {
                    splits.add(new Models.Split("00000000-0000-0000-0000-000000000001",
                            fee.toPlainString(), "PLATFORM", null));
                }
                java.util.Map<String, Object> metadata = new java.util.HashMap<>();
                metadata.put("order_id", orderId);
                metadata.put("package_id", packageId);
                metadata.put("phase", "1");
                String holdId = basstBridge.mirrorAuthorize(
                        request.getSenderUserId(),
                        totalAmount.toPlainString(),
                        currency,
                        splits,
                        "pkg-reserve-" + packageId,
                        metadata);
                if (holdId != null) {
                    reserveTx.setTransactionId("basst_" + holdId);
                    paymentTransactionRepository.save(reserveTx);
                }
            } catch (Exception ignored) { /* best-effort */ }
        }

        order.setTransactionId(reserveTx.getTransactionId());
        order.setQrCodeData(paymentResponse.getQrCode());
        order.setStatus(OrderStatus.PAYMENT_RESERVED);
        order.setPaymentStatus(PaymentStatus.RESERVED);
        orderRepository.save(order);

        // Build the package entity.
        PackageDelivery pkg = new PackageDelivery();
        pkg.setPackageId(packageId);
        pkg.setOrderId(orderId);
        pkg.setTrackingNumber(generateTrackingNumber());
        pkg.setSenderUserId(request.getSenderUserId());
        pkg.setSenderName(request.getSenderName());
        pkg.setSenderPhone(request.getSenderPhone());
        pkg.setPickupAddress(request.getPickupAddress());
        pkg.setPickupCity(request.getPickupCity());
        pkg.setPickupState(request.getPickupState());
        pkg.setPickupPostalCode(request.getPickupPostalCode());
        pkg.setPickupCountry(Optional.ofNullable(request.getPickupCountry()).orElse("US"));
        pkg.setPickupLatitude(request.getPickupLatitude());
        pkg.setPickupLongitude(request.getPickupLongitude());

        pkg.setRecipientName(request.getRecipientName());
        pkg.setRecipientPhone(request.getRecipientPhone());
        pkg.setRecipientEmail(request.getRecipientEmail());
        pkg.setRecipientAddress(request.getRecipientAddress());
        pkg.setRecipientCity(request.getRecipientCity());
        pkg.setRecipientState(request.getRecipientState());
        pkg.setRecipientPostalCode(request.getRecipientPostalCode());
        pkg.setRecipientCountry(Optional.ofNullable(request.getRecipientCountry()).orElse("US"));
        pkg.setRecipientLatitude(request.getRecipientLatitude());
        pkg.setRecipientLongitude(request.getRecipientLongitude());
        pkg.setRecipientNotes(request.getRecipientNotes());

        pkg.setSize(PackageSize.valueOf(request.getSize()));
        pkg.setCategory(Optional.ofNullable(request.getCategory()).orElse("OTHER"));
        pkg.setWeightKg(request.getWeightKg());
        pkg.setLengthCm(request.getLengthCm());
        pkg.setWidthCm(request.getWidthCm());
        pkg.setHeightCm(request.getHeightCm());
        pkg.setDeclaredValue(request.getDeclaredValue());
        pkg.setDeliveryCost(request.getDeliveryCost());
        pkg.setTransactionFee(Optional.ofNullable(request.getTransactionFee()).orElse(BigDecimal.ZERO));
        pkg.setTotalAmount(totalAmount);
        pkg.setCurrencyCode(Optional.ofNullable(request.getCurrencyCode()).orElse("TZS"));

        pkg.setRequiresSignature(request.isRequiresSignature());
        pkg.setFragile(request.isFragile());
        pkg.setSpecialInstructions(request.getSpecialInstructions());
        pkg.setScheduledPickupAt(request.getScheduledPickupAt());

        pkg.setStatus(PackageStatus.CREATED);
        pkg.setPaymentStatus(PaymentStatus.RESERVED);
        pkg.setTransactionId(reserveTx.getTransactionId());
        packageRepository.save(pkg);

        // Generate QR code.
        String qrData = UUID.randomUUID().toString();
        try {
            ByteArrayOutputStream baos = new ByteArrayOutputStream();
            QRCodeWriter qrCodeWriter = new QRCodeWriter();
            BitMatrix bitMatrix = qrCodeWriter.encode(qrData, BarcodeFormat.QR_CODE, 240, 240);
            MatrixToImageWriter.writeToStream(bitMatrix, "PNG", baos);
            pkg.setQrCodeImage(baos.toByteArray());
        } catch (Exception e) {
            throw new RuntimeException("Failed to generate QR code for package: " + packageId, e);
        }

        QrCode qrCode = new QrCode();
        qrCode.setOrderId(orderId);
        qrCode.setQrCodeData(qrData);
        qrCode.setExpiresAt(ZonedDateTime.now().plusDays(qrTtlDays));
        qrCodeRepository.save(qrCode);
        redisTemplate.opsForValue().set("pkg-qr:" + packageId, qrData, qrTtlDays, TimeUnit.DAYS);

        pkg.setQrCodeData(qrData);
        pkg.setQrCodeGeneratedAt(ZonedDateTime.now());
        pkg.setQrCodeExpiresAt(qrCode.getExpiresAt());
        pkg.setStatus(PackageStatus.AWAITING_DRIVER);
        packageRepository.save(pkg);

        recordHistory(pkg, null, PackageStatus.CREATED, request.getSenderUserId(),
                "Package created", null, null);
        recordHistory(pkg, PackageStatus.CREATED, PackageStatus.AWAITING_DRIVER, "SYSTEM",
                "QR generated, awaiting driver", null, null);

        // Emit PACKAGE_CREATED event so notification-service pings sender + recipient.
        Map<String, Object> eventPayload = new LinkedHashMap<>();
        eventPayload.put("eventId", UUID.randomUUID().toString());
        eventPayload.put("orderId", orderId);
        eventPayload.put("packageId", packageId);
        eventPayload.put("trackingNumber", pkg.getTrackingNumber());
        eventPayload.put("buyerId", request.getSenderUserId());
        eventPayload.put("sellerId", order.getSellerId());
        eventPayload.put("driverId", null);
        eventPayload.put("recipientName", request.getRecipientName());
        eventPayload.put("recipientPhone", request.getRecipientPhone());
        eventPayload.put("amount", totalAmount);
        eventPayload.put("deliveryCost", request.getDeliveryCost());
        eventPayload.put("declaredValue", request.getDeclaredValue());
        eventPayload.put("currency", order.getCurrencyCode());
        eventPayload.put("status", "PACKAGE_CREATED");
        eventPayload.put("pickupAddress", request.getPickupAddress());
        eventPayload.put("deliveryAddress", request.getRecipientAddress());
        eventPayload.put("timestamp", ZonedDateTime.now().toString());
        publishRaw(eventPayload);

        PackageResponse response = PackageResponse.from(pkg,
                statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(packageId));
        if (idempotencyKey != null) idempotencyService.store(idempotencyKey, response);
        return response;
    }

    // -------------------------------------------------------------------
    // STATUS TRANSITIONS
    // -------------------------------------------------------------------
    @Transactional
    @NewSpan("package-assign-driver")
    public PackageResponse assignDriver(String packageId, String driverUserId, String driverName,
                                        String driverPhone, String vehiclePlate) {
        PackageDelivery pkg = packageRepository.findById(packageId)
                .orElseThrow(() -> new OrderNotFoundException("Package not found: " + packageId));

        if (pkg.getStatus() != PackageStatus.AWAITING_DRIVER && pkg.getStatus() != PackageStatus.CREATED) {
            throw new InvalidOrderStateException("Cannot assign driver in state: " + pkg.getStatus());
        }

        Users driver = userRepository.findById(driverUserId)
                .orElseThrow(() -> new IllegalArgumentException("Driver not found: " + driverUserId));
        // Phase 1: basst schema's Users.role enum (BUYER/SELLER/ADMIN) does not
        // have a DRIVER role yet. The role check is deferred to a follow-up
        // migration that adds DRIVER + introduces an external driver service.
        // For now, accept any user that exists.

        PackageStatus previous = pkg.getStatus();
        pkg.setDriverUserId(driverUserId);
        pkg.setDriverName(Optional.ofNullable(driverName).orElse(driver.getUsername()));
        pkg.setDriverPhone(Optional.ofNullable(driverPhone).orElse(driver.getPhoneNumber()));
        pkg.setVehiclePlate(vehiclePlate);
        pkg.setStatus(PackageStatus.DRIVER_ASSIGNED);
        packageRepository.save(pkg);

        recordHistory(pkg, previous, PackageStatus.DRIVER_ASSIGNED, driverUserId,
                "Driver assigned: " + pkg.getDriverName(), null, null);

        emitPackageEvent(pkg, "PACKAGE_DRIVER_ASSIGNED");
        return PackageResponse.from(pkg,
                statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(packageId));
    }

    @Transactional
    @NewSpan("package-status-update")
    public PackageResponse updateStatus(String packageId, PackageStatusUpdateRequest request,
                                        String changedByUserId) {
        PackageDelivery pkg = packageRepository.findById(packageId)
                .orElseThrow(() -> new OrderNotFoundException("Package not found: " + packageId));

        PackageStatus target;
        try {
            target = PackageStatus.valueOf(request.getStatus());
        } catch (IllegalArgumentException ex) {
            throw new InvalidOrderStateException("Unknown package status: " + request.getStatus());
        }

        if (!isValidTransition(pkg.getStatus(), target)) {
            throw new InvalidOrderStateException(
                    "Invalid package status transition: " + pkg.getStatus() + " → " + target);
        }

        PackageStatus previous = pkg.getStatus();
        pkg.setStatus(target);
        if (target == PackageStatus.PICKED_UP) {
            pkg.setPickedUpAt(ZonedDateTime.now());
            if (request.getLatitude() != null) pkg.setDriverLatitude(request.getLatitude());
            if (request.getLongitude() != null) pkg.setDriverLongitude(request.getLongitude());
        } else if (target == PackageStatus.DELIVERED) {
            pkg.setDeliveredAt(ZonedDateTime.now());
            if (request.getLatitude() != null) pkg.setDriverLatitude(request.getLatitude());
            if (request.getLongitude() != null) pkg.setDriverLongitude(request.getLongitude());
        } else if (target == PackageStatus.IN_TRANSIT || target == PackageStatus.OUT_FOR_DELIVERY) {
            if (request.getLatitude() != null) pkg.setDriverLatitude(request.getLatitude());
            if (request.getLongitude() != null) pkg.setDriverLongitude(request.getLongitude());
        }
        packageRepository.save(pkg);

        recordHistory(pkg, previous, target, changedByUserId, request.getNote(),
                request.getLatitude(), request.getLongitude());

        emitPackageEvent(pkg, "PACKAGE_" + target.name());
        return PackageResponse.from(pkg,
                statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(packageId));
    }

    /**
     * Recipient scans the QR code → triggers escrow release.
     * Verifies the QR payload, marks the package {@code QR_SCANNED}, and emits
     * {@code PACKAGE_QR_SCANNED} on the order-events topic so the
     * payment-gateway-service can credit the driver and seller wallets.
     */
    @Transactional
    @NewSpan("package-scan")
    public PackageResponse scanDelivery(String packageId, PackageScanRequest request) {
        PackageDelivery pkg = packageRepository.findById(packageId)
                .orElseThrow(() -> new OrderNotFoundException("Package not found: " + packageId));

        if (pkg.getStatus() != PackageStatus.DELIVERED) {
            throw new InvalidOrderStateException(
                    "Package must be DELIVERED before QR scan; current state: " + pkg.getStatus());
        }

        String cachedQr = (String) redisTemplate.opsForValue().get("pkg-qr:" + packageId);
        if (cachedQr != null && !cachedQr.equals(request.getQrPayload())) {
            throw new IllegalArgumentException("QR payload does not match cached value");
        }
        if (pkg.getQrCodeData() == null || !pkg.getQrCodeData().equals(request.getQrPayload())) {
            throw new IllegalArgumentException("QR payload does not match package record");
        }

        QrCode qrCode = qrCodeRepository.findByOrderId(pkg.getOrderId());
        if (qrCode == null || Boolean.FALSE.equals(qrCode.getActive())) {
            throw new IllegalArgumentException("QR code is expired or already used");
        }
        qrCode.setScannedAt(ZonedDateTime.now());
        qrCode.setScannedBy(request.getRecipientUserId());
        qrCode.setActive(false);
        qrCode.setScanCount(qrCode.getScanCount() == null ? 1 : qrCode.getScanCount() + 1);
        qrCodeRepository.save(qrCode);
        redisTemplate.delete("pkg-qr:" + packageId);

        PackageStatus previous = pkg.getStatus();
        pkg.setStatus(PackageStatus.QR_SCANNED);
        pkg.setScannedAt(ZonedDateTime.now());
        pkg.setScannedByUserId(request.getRecipientUserId());
        packageRepository.save(pkg);

        // Mirror the underlying Order to DELIVERED so the escrow machinery sees the trigger.
        Order order = orderRepository.findById(pkg.getOrderId())
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + pkg.getOrderId()));
        order.setStatus(OrderStatus.DELIVERED);
        order.setDeliveredAt(ZonedDateTime.now());
        order.setEscrowReleasedAt(ZonedDateTime.now());
        orderRepository.save(order);

        recordHistory(pkg, previous, PackageStatus.QR_SCANNED, request.getRecipientUserId(),
                "Recipient scanned QR — escrow released", request.getLatitude(), request.getLongitude());

        emitPackageEvent(pkg, "PACKAGE_QR_SCANNED");

        // Also emit an OrderEvent with DELIVERED so existing payment-gateway
        // listeners trigger escrow release for this orderId.
        eventPublisher.publish(new OrderEvent(
                order.getOrderId(),
                order.getBuyerId(),
                order.getSellerId(),
                order.getAmount(),
                order.getTransactionFee(),
                OrderStatus.DELIVERED));

        // Phase 1 dual-write: mirror the package capture into BASST.
        // Reads the basst_<hold_id> the createPackage mirror stamped on
        // this order's PaymentTransaction row. Falls through silently
        // when BASST is unreachable or the local hold has a non-basst
        // id (the legacy-from-Phase-3 case).
        if (basstBridge != null && order.getTransactionId() != null
                && order.getTransactionId().startsWith("basst_")) {
            basstBridge.mirrorCapture(
                    order.getTransactionId().substring("basst_".length()),
                    null,
                    "pkg-capture-" + packageId);
        }

        return PackageResponse.from(pkg,
                statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(packageId));
    }

    @Transactional
    @NewSpan("package-cancel")
    public PackageResponse cancel(String packageId, String reason, String cancelledByUserId) {
        PackageDelivery pkg = packageRepository.findById(packageId)
                .orElseThrow(() -> new OrderNotFoundException("Package not found: " + packageId));

        if (pkg.getStatus() == PackageStatus.QR_SCANNED
                || pkg.getStatus() == PackageStatus.CANCELLED
                || pkg.getStatus() == PackageStatus.DELIVERED) {
            throw new InvalidOrderStateException("Cannot cancel in state: " + pkg.getStatus());
        }

        PackageStatus previous = pkg.getStatus();
        pkg.setStatus(PackageStatus.CANCELLED);
        pkg.setCancelledAt(ZonedDateTime.now());
        pkg.setPaymentStatus(PaymentStatus.CANCELLED);
        packageRepository.save(pkg);

        Order order = orderRepository.findById(pkg.getOrderId()).orElse(null);
        if (order != null) {
            order.setStatus(OrderStatus.CANCELLED);
            order.setCancelledAt(ZonedDateTime.now());
            order.setPaymentStatus(PaymentStatus.CANCELLED);
            orderRepository.save(order);
        }

        recordHistory(pkg, previous, PackageStatus.CANCELLED, cancelledByUserId,
                reason, null, null);
        emitPackageEvent(pkg, "PACKAGE_CANCELLED");

        if (order != null) {
            eventPublisher.publish(new OrderEvent(
                    order.getOrderId(),
                    order.getBuyerId(),
                    order.getSellerId(),
                    order.getAmount(),
                    order.getTransactionFee(),
                    OrderStatus.CANCELLED));
        }

        // Phase 1 dual-write: mirror the package cancel into BASST.
        if (basstBridge != null && order != null
                && order.getTransactionId() != null
                && order.getTransactionId().startsWith("basst_")) {
            basstBridge.mirrorVoid(
                    order.getTransactionId().substring("basst_".length()),
                    reason != null ? reason : "package cancelled",
                    "pkg-void-" + packageId);
        }

        return PackageResponse.from(pkg,
                statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(packageId));
    }

    // -------------------------------------------------------------------
    // READ
    // -------------------------------------------------------------------
    @Transactional(readOnly = true)
    public PackageResponse getPackage(String packageId) {
        PackageDelivery pkg = packageRepository.findById(packageId)
                .orElseThrow(() -> new OrderNotFoundException("Package not found: " + packageId));
        enforceVisibility(pkg);
        return PackageResponse.from(pkg,
                statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(packageId));
    }

    @Transactional(readOnly = true)
    public PackageResponse getByTrackingNumber(String trackingNumber) {
        PackageDelivery pkg = packageRepository.findByTrackingNumber(trackingNumber)
                .orElseThrow(() -> new OrderNotFoundException("Package not found: " + trackingNumber));
        return PackageResponse.from(pkg,
                statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(pkg.getPackageId()));
    }

    @Transactional(readOnly = true)
    public List<PackageResponse> listForSender(String senderUserId, int page, int size) {
        Pageable pageable = PageRequest.of(page, size);
        Page<PackageDelivery> pageData = packageRepository.findBySenderUserId(senderUserId, pageable);
        return pageData.getContent().stream()
                .map(p -> PackageResponse.from(p,
                        statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(p.getPackageId())))
                .collect(Collectors.toList());
    }

    @Transactional(readOnly = true)
    public List<PackageResponse> listForDriver(String driverUserId, int page, int size) {
        Pageable pageable = PageRequest.of(page, size);
        Page<PackageDelivery> pageData = packageRepository.findByDriverUserId(driverUserId, pageable);
        return pageData.getContent().stream()
                .map(p -> PackageResponse.from(p,
                        statusHistoryRepository.findByPackageIdOrderByChangedAtDesc(p.getPackageId())))
                .collect(Collectors.toList());
    }

    // -------------------------------------------------------------------
    // helpers
    // -------------------------------------------------------------------
    private boolean isValidTransition(PackageStatus from, PackageStatus to) {
        if (from == to) return true;
        return switch (from) {
            case CREATED, AWAITING_DRIVER -> to == PackageStatus.DRIVER_ASSIGNED
                    || to == PackageStatus.CANCELLED
                    || to == PackageStatus.FAILED;
            case DRIVER_ASSIGNED -> to == PackageStatus.PICKED_UP
                    || to == PackageStatus.CANCELLED
                    || to == PackageStatus.FAILED;
            case PICKED_UP -> to == PackageStatus.IN_TRANSIT
                    || to == PackageStatus.OUT_FOR_DELIVERY
                    || to == PackageStatus.DELIVERED
                    || to == PackageStatus.FAILED;
            case IN_TRANSIT -> to == PackageStatus.OUT_FOR_DELIVERY
                    || to == PackageStatus.DELIVERED
                    || to == PackageStatus.FAILED;
            case OUT_FOR_DELIVERY -> to == PackageStatus.DELIVERED
                    || to == PackageStatus.FAILED;
            case DELIVERED -> to == PackageStatus.QR_SCANNED;
            default -> false;
        };
    }

    private void recordHistory(PackageDelivery pkg, PackageStatus previous, PackageStatus next,
                               String changedBy, String reason, Double lat, Double lng) {
        PackageStatusHistory h = new PackageStatusHistory();
        h.setPackageId(pkg.getPackageId());
        h.setPreviousStatus(previous);
        h.setNewStatus(next);
        h.setChangedAt(ZonedDateTime.now());
        h.setChangedBy(changedBy);
        h.setReason(reason);
        h.setLatitude(lat);
        h.setLongitude(lng);
        statusHistoryRepository.save(h);
    }

    private void enforceVisibility(PackageDelivery pkg) {
        String me = SecurityUtil.currentUserIdOrNull();
        if (me == null) return; // public tracking if no auth (qr-scan)
        boolean isParticipant = me.equals(pkg.getSenderUserId())
                || me.equals(pkg.getDriverUserId())
                || SecurityUtil.hasRole("ADMIN");
        if (!isParticipant && !SecurityUtil.hasRole("ADMIN")) {
            // Allow recipient phone lookup
            // (we don't store recipient userId — recipient is identified by phone scan)
        }
    }

    private void emitPackageEvent(PackageDelivery pkg, String eventType) {
        Map<String, Object> payload = new LinkedHashMap<>();
        payload.put("eventId", UUID.randomUUID().toString());
        payload.put("packageId", pkg.getPackageId());
        payload.put("orderId", pkg.getOrderId());
        payload.put("trackingNumber", pkg.getTrackingNumber());
        payload.put("buyerId", pkg.getSenderUserId());
        payload.put("senderUserId", pkg.getSenderUserId());
        payload.put("senderPhone", pkg.getSenderPhone());
        payload.put("sellerId", pkg.getOrderId()); // payment-gateway resolves via orderId
        payload.put("driverId", pkg.getDriverUserId());
        payload.put("driverName", pkg.getDriverName());
        payload.put("driverPhone", pkg.getDriverPhone());
        payload.put("recipientName", pkg.getRecipientName());
        payload.put("recipientPhone", pkg.getRecipientPhone());
        payload.put("recipientAddress", pkg.getRecipientAddress());
        payload.put("declaredValue", pkg.getDeclaredValue());
        payload.put("deliveryCost", pkg.getDeliveryCost());
        payload.put("amount", pkg.getTotalAmount());
        payload.put("currency", pkg.getCurrencyCode());
        payload.put("status", eventType);
        payload.put("packageStatus", pkg.getStatus().name());
        payload.put("pickupAddress", pkg.getPickupAddress());
        payload.put("pickupCity", pkg.getPickupCity());
        payload.put("deliveryAddress", pkg.getRecipientAddress());
        payload.put("deliveryCity", pkg.getRecipientCity());
        if (pkg.getDriverLatitude() != null) {
            payload.put("driverLatitude", pkg.getDriverLatitude());
            payload.put("driverLongitude", pkg.getDriverLongitude());
        }
        payload.put("timestamp", ZonedDateTime.now().toString());
        publishRaw(payload);
    }

    private void publishRaw(Map<String, Object> payload) {
        String key = (String) payload.getOrDefault("packageId", payload.get("orderId"));
        eventPublisher.publishRaw(key, payload);
        logger.debug("Published package event {} for package {}", payload.get("status"),
                payload.get("packageId"));
    }

    private String generateTrackingNumber() {
        // Format: DSH-YYMMDD-XXXXXX (e.g. DSH-250629-A1B2C3)
        String date = java.time.LocalDate.now().format(java.time.format.DateTimeFormatter.ofPattern("yyMMdd"));
        String suffix = UUID.randomUUID().toString().substring(0, 6).toUpperCase().replace("-", "");
        return "DSH-" + date + "-" + suffix;
    }

    private String currentIdempotencyKey() {
        org.springframework.web.context.request.RequestAttributes ra =
                org.springframework.web.context.request.RequestContextHolder.getRequestAttributes();
        if (ra instanceof org.springframework.web.context.request.ServletRequestAttributes sra) {
            return sra.getRequest().getHeader("Idempotency-Key");
        }
        return null;
    }
}