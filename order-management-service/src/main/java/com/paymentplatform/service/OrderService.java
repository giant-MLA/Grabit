package com.paymentplatform.service;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import com.google.zxing.BarcodeFormat;
import com.google.zxing.client.j2se.MatrixToImageWriter;
import com.google.zxing.common.BitMatrix;
import com.google.zxing.qrcode.QRCodeWriter;

import com.basst.sdk.Models;
import com.paymentplatform.config.BasstBridge;
import com.paymentplatform.domain.event.DBOrderEvent;
import com.paymentplatform.domain.event.OrderEvent;
import com.paymentplatform.domain.model.*;
import com.paymentplatform.domain.exception.OrderNotFoundException;
import com.paymentplatform.domain.exception.InvalidOrderStateException;
import com.paymentplatform.dto.*;
import com.paymentplatform.repository.*;
import com.paymentplatform.security.SecurityUtil;

import io.micrometer.tracing.Tracer;
import io.micrometer.tracing.annotation.NewSpan;

import jakarta.validation.Valid;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.validation.annotation.Validated;

import java.io.ByteArrayOutputStream;
import java.math.BigDecimal;
import java.time.ZonedDateTime;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.UUID;
import java.util.concurrent.TimeUnit;
import java.util.stream.Collectors;

@Service
@Validated
public class OrderService {

    private final OrderRepository orderRepository;
    private final OrderStateMachine stateMachine;
    private final EventPublisher eventPublisher;
    private final PaymentTransactionRepository paymentTransactionRepository;
    private final QrCodeRepository qrCodeRepository;
    private final OrderNotificationRepository orderNotificationRepository;
    private final OrderEventRepository orderEventRepository;
    private final OrderStatusHistoryRepository orderStatusHistoryRepository;
    private final UserRepository userRepository;
    private final RedisTemplate<String, Object> redisTemplate;
    private final PaymentClient paymentClient;
    private final Tracer tracer;
    /**
     * Optional Phase 1 dual-write bridge. {@code @Autowired(required = false)}
     * so existing tests can construct {@code OrderService} without the
     * BASST context; in production Spring wires this in via the {@code
     * BasstConfig} bean.
     */
    @Autowired(required = false)
    private com.paymentplatform.config.BasstBridge basstBridge;
    private final ProductRepository productRepository;
    private final OrderItemRepository orderItemRepository;
    private final IdempotencyService idempotencyService;
    private final ObjectMapper objectMapper;
    private static final Logger logger = LoggerFactory.getLogger(OrderService.class);

    public OrderService(OrderRepository orderRepository, OrderStateMachine stateMachine, EventPublisher eventPublisher,
                        PaymentTransactionRepository paymentTransactionRepository, QrCodeRepository qrCodeRepository,
                        OrderNotificationRepository orderNotificationRepository, OrderEventRepository orderEventRepository,
                        OrderStatusHistoryRepository orderStatusHistoryRepository, UserRepository userRepository,
                        RedisTemplate<String, Object> redisTemplate, Tracer tracer, PaymentClient paymentClient,
                        ProductRepository productRepository, OrderItemRepository orderItemRepository,
                        IdempotencyService idempotencyService, ObjectMapper objectMapper) {
        this.orderRepository = orderRepository;
        this.stateMachine = stateMachine;
        this.eventPublisher = eventPublisher;
        this.paymentTransactionRepository = paymentTransactionRepository;
        this.qrCodeRepository = qrCodeRepository;
        this.orderNotificationRepository = orderNotificationRepository;
        this.orderEventRepository = orderEventRepository;
        this.orderStatusHistoryRepository = orderStatusHistoryRepository;
        this.userRepository = userRepository;
        this.redisTemplate = redisTemplate;
        this.tracer = tracer;
        this.paymentClient = paymentClient;
        this.productRepository = productRepository;
        this.orderItemRepository = orderItemRepository;
        this.idempotencyService = idempotencyService;
        this.objectMapper = objectMapper;
    }

    // -------------------------------------------------------------------
    // CREATE
    // -------------------------------------------------------------------
    @Transactional
    @NewSpan("create-order")
    public OrderResponse createOrder(@Valid CreateOrderRequest request) {
        // Buyer / seller existence & roles
        Users buyer = userRepository.findById(request.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + request.getBuyerId()));
        requireRole(buyer, Users.Role.BUYER);
        if (request.getSellerId() != null && !request.getSellerId().isBlank()) {
            Users seller = userRepository.findById(request.getSellerId())
                    .orElseThrow(() -> new IllegalArgumentException("Seller not found: " + request.getSellerId()));
            requireRole(seller, Users.Role.SELLER);
        }

        // Idempotency: if the client supplied the same key, return the cached response.
        String idempotencyKey = currentIdempotencyKey();
        Optional<OrderResponse> cached = idempotencyService.lookup(OrderResponse.class, idempotencyKey);
        if (cached.isPresent()) return cached.get();

        Order order = new Order();
        order.setOrderId(UUID.randomUUID().toString());
        order.setBuyerId(request.getBuyerId());
        order.setSellerId(request.getSellerId());
        order.setPlatformId(request.getPlatformId());
        order.setAmount(request.getAmount());
        order.setTransactionFee(request.getTransactionFee());
        order.setCurrencyCode(request.getCurrencyCode());
        order.setStatus(OrderStatus.CREATED);
        order.setPaymentStatus(PaymentStatus.PENDING);

        order = orderRepository.save(order);

        // Reserve payment via Payment Gateway
        PaymentReservationRequest paymentRequest = new PaymentReservationRequest(
                request.getAmount().doubleValue(),
                request.getTransactionFee().doubleValue(),
                order.getOrderId());

        PaymentReservationResponse paymentResponse;
        try {
            paymentResponse = paymentClient.reservePayment(request.getBuyerId(), paymentRequest);
        } catch (Exception e) {
            logger.error("Failed to reserve payment for order: {}", order.getOrderId(), e);
            throw new RuntimeException("Payment reservation failed: " + e.getMessage(), e);
        }

        // Inventory: decrement stock for any referenced products (set upstream in cart path;
        // direct createOrder may not specify products so we skip when no items).
        // Persist reserve transaction locally for audit
        PaymentTransaction reserveTx = new PaymentTransaction();
        reserveTx.setTransactionId(UUID.randomUUID().toString());
        reserveTx.setOrderId(order.getOrderId());
        reserveTx.setTransactionType("RESERVE");
        reserveTx.setAmount(order.getAmount().add(order.getTransactionFee()));
        reserveTx.setCurrencyCode(order.getCurrencyCode());
        reserveTx.setStatus("RESERVED");
        paymentTransactionRepository.save(reserveTx);

        // Phase 1 dual-write: mirror the local reserve into BASST so the
        // completeOrder / refundOrder downstream holds are visible from
        // the same Id. On success the row's transactionId gets a
        // "basst_<hold_id>" prefix; failures keep the local UUID and the
        // prefix-check in completeOrder/refundOrder simply skips.
        if (basstBridge != null) {
            try {
                String totalAmount = order.getAmount().add(order.getTransactionFee()).toPlainString();
                String currency = order.getCurrencyCode();
                java.util.List<Models.Split> splits = new java.util.ArrayList<>();
                if (order.getSellerId() != null && order.getAmount() != null && order.getAmount().signum() > 0) {
                    splits.add(new Models.Split(order.getSellerId(), order.getAmount().toPlainString(),
                            "MERCHANT", null));
                }
                if (order.getTransactionFee() != null && order.getTransactionFee().signum() > 0
                        && "00000000-0000-0000-0000-000000000001".equals(order.getSellerId())) {
                    splits.add(new Models.Split(order.getSellerId(),
                            order.getTransactionFee().toPlainString(), "PLATFORM", null));
                }
                java.util.Map<String, Object> metadata = new java.util.HashMap<>();
                metadata.put("order_id", order.getOrderId());
                metadata.put("phase", "1");
                String holdId = basstBridge.mirrorAuthorize(
                        order.getBuyerId(),
                        totalAmount,
                        currency,
                        splits,
                        "reserve-" + order.getOrderId(),
                        metadata);
                if (holdId != null) {
                    reserveTx.setTransactionId("basst_" + holdId);
                    paymentTransactionRepository.save(reserveTx);
                    order.setTransactionId(reserveTx.getTransactionId());
                }
            } catch (Exception e) {
                // best-effort: keep the local UUID
            }
        }

        order.setTransactionId(reserveTx.getTransactionId());
        order.setQrCodeData(paymentResponse.getQrCode());
        if (stateMachine.isValidTransition(order, OrderStatus.PAYMENT_RESERVED)) {
            stateMachine.transition(order, OrderStatus.PAYMENT_RESERVED);
        }
        order.setPaymentStatus(PaymentStatus.RESERVED);
        order = orderRepository.save(order);

        recordStatusChange(order.getOrderId(), OrderStatus.CREATED, OrderStatus.PAYMENT_RESERVED,
                request.getBuyerId(), "Payment reserved", null);

        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.PAYMENT_RESERVED));

        OrderResponse response = mapToOrderResponse(order);
        if (idempotencyKey != null) idempotencyService.store(idempotencyKey, response);
        return response;
    }

    @Transactional
    @NewSpan("create-order-cart")
    public OrderResponse createOrderFromCart(@Valid CreateOrderCartRequest request) {
        if (request.getItems() == null || request.getItems().isEmpty()) {
            throw new IllegalArgumentException("Cart cannot be empty");
        }

        Users buyer = userRepository.findById(request.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + request.getBuyerId()));
        requireRole(buyer, Users.Role.BUYER);

        String sellerId = null;
        BigDecimal totalAmount = BigDecimal.ZERO;
        for (CreateOrderCartRequest.CartItemDto item : request.getItems()) {
            Product product = productRepository.findById(item.getProductId())
                    .orElseThrow(() -> new IllegalArgumentException("Product not found: " + item.getProductId()));

            if (product.getStockQuantity() == null || product.getStockQuantity() < item.getQuantity()) {
                throw new IllegalArgumentException("Insufficient stock for product: " + item.getProductId());
            }
            if (sellerId == null) sellerId = product.getSellerId();
            else if (!sellerId.equals(product.getSellerId())) {
                throw new IllegalArgumentException("Multi-seller orders not supported yet");
            }
            totalAmount = totalAmount.add(product.getPrice().multiply(BigDecimal.valueOf(item.getQuantity())));
        }

        BigDecimal totalFee = totalAmount.multiply(new BigDecimal("0.02"));

        Order order = new Order();
        order.setOrderId(UUID.randomUUID().toString());
        order.setBuyerId(request.getBuyerId());
        order.setSellerId(sellerId);
        order.setPlatformId(request.getPlatformId());
        order.setAmount(totalAmount);
        order.setTransactionFee(totalFee);
        order.setCurrencyCode("TZS");
        order.setStatus(OrderStatus.CREATED);
        order.setPaymentStatus(PaymentStatus.PENDING);
        order.setContactPhone(request.getContactPhone());
        order.setDeliveryAddress(request.getDeliveryAddress());
        order = orderRepository.save(order);

        for (CreateOrderCartRequest.CartItemDto item : request.getItems()) {
            Product product = productRepository.findById(item.getProductId()).orElseThrow();
            OrderItem orderItem = new OrderItem();
            orderItem.setOrderId(order.getOrderId());
            orderItem.setProductId(item.getProductId());
            orderItem.setProductName(product.getName());
            orderItem.setQuantity(item.getQuantity());
            orderItem.setUnitPrice(product.getPrice());
            orderItem.setTotalPrice(product.getPrice().multiply(BigDecimal.valueOf(item.getQuantity())));
            orderItemRepository.save(orderItem);

            // Decrement stock with optimistic locking catch
            try {
                product.setStockQuantity(product.getStockQuantity() - item.getQuantity());
                productRepository.save(product);
            } catch (DataIntegrityViolationException dive) {
                throw new IllegalArgumentException("Product stock went negative; please retry: " + item.getProductId(), dive);
            }
        }

        PaymentReservationRequest paymentRequest = new PaymentReservationRequest(
                totalAmount.doubleValue(), totalFee.doubleValue(), order.getOrderId());
        PaymentReservationResponse paymentResponse;
        try {
            paymentResponse = paymentClient.reservePayment(request.getBuyerId(), paymentRequest);
        } catch (Exception e) {
            logger.error("Failed to reserve payment for order: {}", order.getOrderId(), e);
            throw new RuntimeException("Payment reservation failed: " + e.getMessage(), e);
        }

        PaymentTransaction reserveTx = new PaymentTransaction();
        reserveTx.setTransactionId(UUID.randomUUID().toString());
        reserveTx.setOrderId(order.getOrderId());
        reserveTx.setTransactionType("RESERVE");
        reserveTx.setAmount(totalAmount.add(totalFee));
        reserveTx.setCurrencyCode(order.getCurrencyCode());
        reserveTx.setStatus("RESERVED");
        paymentTransactionRepository.save(reserveTx);

        order.setTransactionId(reserveTx.getTransactionId());
        order.setQrCodeData(paymentResponse.getQrCode());
        stateMachine.transition(order, OrderStatus.PAYMENT_RESERVED);
        order.setPaymentStatus(PaymentStatus.RESERVED);
        order = orderRepository.save(order);

        recordStatusChange(order.getOrderId(), OrderStatus.CREATED, OrderStatus.PAYMENT_RESERVED,
                request.getBuyerId(), "Payment reserved", null);
        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.PAYMENT_RESERVED));

        return mapToOrderResponse(order);
    }

    @Transactional
    @NewSpan("create-order-product")
    public OrderResponse createOrderByProduct(@Valid CreateOrderByProductRequest request) {
        Product product = productRepository.findById(request.getProductId())
                .orElseThrow(() -> new IllegalArgumentException("Product not found: " + request.getProductId()));
        if (product.getStockQuantity() == null || product.getStockQuantity() < request.getQuantity()) {
            throw new IllegalArgumentException("Insufficient stock");
        }

        BigDecimal totalAmount = product.getPrice().multiply(BigDecimal.valueOf(request.getQuantity()));
        BigDecimal totalFee = totalAmount.multiply(new BigDecimal("0.02"));

        CreateOrderRequest orderRequest = new CreateOrderRequest();
        orderRequest.setBuyerId(request.getBuyerId());
        orderRequest.setSellerId(product.getSellerId());
        orderRequest.setPlatformId(request.getPlatformId());
        orderRequest.setAmount(totalAmount);
        orderRequest.setTransactionFee(totalFee);
        orderRequest.setCurrencyCode(product.getCurrencyCode());
        orderRequest.setProductDetails(product.getName());
        orderRequest.setContactPhone(request.getContactPhone());
        orderRequest.setDeliveryAddress(request.getDeliveryAddress());
        return createOrder(orderRequest);
    }

    // -------------------------------------------------------------------
    // UPDATE
    // -------------------------------------------------------------------
    @Transactional
    @NewSpan("update-delivery-details")
    public OrderResponse updateDeliveryDetails(String orderId, @Valid UpdateDeliveryDetailsRequest request) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));

        order.setDeliveryAddress(request.getDeliveryAddress());
        order.setDeliveryCity(request.getDeliveryCity());
        order.setDeliveryState(request.getDeliveryState());
        order.setDeliveryPostalCode(request.getDeliveryPostalCode());
        order.setDeliveryCountry(request.getDeliveryCountry());
        order.setContactInfo(request.getContactInfo());
        order.setContactPhone(request.getContactPhone());
        order.setContactEmail(request.getContactEmail());
        order.setDeliveryInstructions(request.getDeliveryInstructions());

        order = orderRepository.save(order);
        recordStatusChange(order.getOrderId(), order.getStatus(), order.getStatus(),
                order.getBuyerId(), "Delivery details updated", null);
        return mapToOrderResponse(order);
    }

    public OrderResponse confirmOrder(String orderId) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));

        // Allow direct confirm from PAYMENT_RESERVED or AWAITING_BUYER_CONFIRMATION.
        if (order.getStatus() == OrderStatus.PAYMENT_RESERVED) {
            stateMachine.transition(order, OrderStatus.AWAITING_BUYER_CONFIRMATION);
        } else if (order.getStatus() != OrderStatus.AWAITING_BUYER_CONFIRMATION) {
            if (!stateMachine.isValidTransition(order, OrderStatus.CONFIRMED)) {
                throw new InvalidOrderStateException("Cannot confirm order in state: " + order.getStatus());
            }
        }

        stateMachine.transition(order, OrderStatus.CONFIRMED);
        order.setConfirmedAt(ZonedDateTime.now());
        order = orderRepository.save(order);

        String qrData = UUID.randomUUID().toString();
        QrCode qrCode = new QrCode();
        qrCode.setOrderId(order.getOrderId());
        qrCode.setQrCodeData(qrData);
        qrCode.setExpiresAt(ZonedDateTime.now().plusDays(7));

        try {
            ByteArrayOutputStream baos = new ByteArrayOutputStream();
            QRCodeWriter qrCodeWriter = new QRCodeWriter();
            BitMatrix bitMatrix = qrCodeWriter.encode(qrData, BarcodeFormat.QR_CODE, 200, 200);
            MatrixToImageWriter.writeToStream(bitMatrix, "PNG", baos);
            qrCode.setQrCodeImage(baos.toByteArray());
        } catch (Exception e) {
            throw new RuntimeException("Failed to generate QR code image", e);
        }
        qrCodeRepository.save(qrCode);
        redisTemplate.opsForValue().set("qr:" + order.getOrderId(), qrData, 7, TimeUnit.DAYS);

        order.setQrCodeData(qrData);
        order.setQrCodeGeneratedAt(ZonedDateTime.now());
        order.setQrCodeExpiresAt(qrCode.getExpiresAt());
        stateMachine.transition(order, OrderStatus.QR_GENERATED);
        order = orderRepository.save(order);

        recordStatusChange(order.getOrderId(), OrderStatus.CONFIRMED, OrderStatus.QR_GENERATED,
                "SYSTEM", "QR Code generated", null);

        recordDbEvent(order, "QR_GENERATED", Map.of("qr_code_data", qrData));
        recordDbEvent(order, "CONFIRMED", Map.of("confirmed_at", order.getConfirmedAt().toString()));

        saveNotification(order.getSellerId(), order.getOrderId(), "ORDER_CONFIRMED", "SELLER",
                "Order confirmed, QR code generated: " + order.getOrderId());

        return mapToOrderResponse(order);
    }

    @Transactional
    @NewSpan("complete-order")
    public OrderResponse completeOrder(String orderId, String qrCodeData) {
        Order found = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        Users buyer = userRepository.findById(found.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + found.getBuyerId()));
        requireRole(buyer, Users.Role.BUYER);
        Order order = found;

        if (!stateMachine.isValidTransition(order, OrderStatus.DELIVERED)) {
            throw new InvalidOrderStateException("Cannot complete order in state: " + order.getStatus());
        }

        String cachedQrData = (String) redisTemplate.opsForValue().get("qr:" + orderId);
        if (cachedQrData != null && !cachedQrData.equals(qrCodeData)) {
            throw new IllegalArgumentException("Invalid QR code data (cached)");
        }
        QrCode qrCode = qrCodeRepository.findByOrderId(orderId);
        if (qrCode == null || !qrCode.getQrCodeData().equals(qrCodeData) || Boolean.FALSE.equals(qrCode.getActive())) {
            throw new IllegalArgumentException("Invalid or expired QR code");
        }

        qrCode.setScannedAt(ZonedDateTime.now());
        qrCode.setScannedBy(order.getBuyerId());
        qrCode.setActive(false);
        qrCode.setScanCount(qrCode.getScanCount() == null ? 1 : qrCode.getScanCount() + 1);
        qrCodeRepository.save(qrCode);
        redisTemplate.delete("qr:" + orderId);

        stateMachine.transition(order, OrderStatus.DELIVERED);
        order.setDeliveredAt(ZonedDateTime.now());
        order = orderRepository.save(order);
        recordStatusChange(order.getOrderId(), order.getStatus(), OrderStatus.DELIVERED,
                order.getBuyerId(), "Order delivered", null);
        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.DELIVERED));

        // Phase 1 dual-write: mirror the release into BASST. The local
        // ledger remains authoritative; BASST becomes primary in Phase 2.
        // The hold_id is preserved on the order's PaymentTransaction row
        // (set during createOrder's mirror) and read off the latest RESERVED
        // tx record.
        if (basstBridge != null) {
            try {
                PaymentTransaction reserved = paymentTransactionRepository
                        .findFirstByOrderIdOrderByCreatedAtDesc(order.getOrderId());
                if (reserved != null && !"RESERVED".equals(reserved.getStatus())) reserved = null;
                if (reserved != null && reserved.getTransactionId() != null
                        && reserved.getTransactionId().startsWith("basst_")) {
                    basstBridge.mirrorCapture(reserved.getTransactionId(), null,
                            "capture-" + order.getOrderId());
                }
            } catch (Exception ignored) { /* best-effort */ }
        }

        return mapToOrderResponse(order);
    }

    public OrderResponse cancelOrder(String orderId) {
        Order found = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        Users buyer = userRepository.findById(found.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + found.getBuyerId()));
        requireRole(buyer, Users.Role.BUYER);
        Order order = found;
        if (!stateMachine.isValidTransition(order, OrderStatus.CANCELLED)) {
            throw new InvalidOrderStateException("Cannot cancel order in state: " + order.getStatus());
        }
        PaymentTransaction cancelTx = new PaymentTransaction();
        cancelTx.setTransactionId(UUID.randomUUID().toString());
        cancelTx.setOrderId(order.getOrderId());
        cancelTx.setTransactionType("CANCEL");
        cancelTx.setAmount(order.getAmount().add(order.getTransactionFee()));
        cancelTx.setCurrencyCode(order.getCurrencyCode());
        cancelTx.setStatus("PENDING");
        paymentTransactionRepository.save(cancelTx);

        stateMachine.transition(order, OrderStatus.CANCELLED);
        order.setPaymentStatus(PaymentStatus.CANCELLED);
        order.setCancelledAt(ZonedDateTime.now());
        order = orderRepository.save(order);
        recordStatusChange(order.getOrderId(), OrderStatus.CREATED, OrderStatus.CANCELLED,
                order.getBuyerId(), "Order cancelled", null);

        recordDbEvent(order, "CANCELLED", Map.of("reason", "Cancelled by user"));
        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.CANCELLED));

        saveNotification(order.getSellerId(), order.getOrderId(), "ORDER_CANCELLED", "SELLER",
                "Order cancelled: " + order.getOrderId());
        saveNotification(order.getBuyerId(), order.getOrderId(), "ORDER_CANCELLED", "BUYER",
                "Your order has been cancelled: " + order.getOrderId());
        return mapToOrderResponse(order);
    }

    @Transactional
    @NewSpan("refund-order")
    public OrderResponse refundOrder(String orderId, @jakarta.validation.constraints.NotBlank String refundReason) {
        Order found = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        Order order = found;
        if (!SecurityUtil.hasRole("ADMIN") && !SecurityUtil.hasRole("SELLER")) {
            throw new SecurityException("Only SELLER/ADMIN may refund");
        }
        if (!SecurityUtil.hasRole("ADMIN")) {
            String me = SecurityUtil.currentUserId();
            if (!me.equals(order.getSellerId())) {
                throw new SecurityException("Sellers can only refund their own orders");
            }
        }
        if (!stateMachine.isValidTransition(order, OrderStatus.REFUNDED)) {
            throw new InvalidOrderStateException("Cannot refund order in state: " + order.getStatus());
        }

        PaymentTransaction refundTx = new PaymentTransaction();
        refundTx.setTransactionId(UUID.randomUUID().toString());
        refundTx.setOrderId(order.getOrderId());
        refundTx.setTransactionType("REFUND");
        refundTx.setAmount(order.getAmount().add(order.getTransactionFee()));
        refundTx.setCurrencyCode(order.getCurrencyCode());
        refundTx.setStatus("PENDING");
        paymentTransactionRepository.save(refundTx);

        stateMachine.transition(order, OrderStatus.REFUNDED);
        order.setPaymentStatus(PaymentStatus.REFUNDED);
        order.setRefundId(refundTx.getTransactionId());
        order.setRefundAmount(refundTx.getAmount());
        order.setRefundReason(refundReason);
        order = orderRepository.save(order);
        recordStatusChange(order.getOrderId(), OrderStatus.DELIVERED, OrderStatus.REFUNDED,
                "SELLER", "Order refunded", refundReason);

        recordDbEvent(order, "REFUNDED", Map.of("reason", refundReason));
        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.REFUNDED));

        saveNotification(order.getBuyerId(), order.getOrderId(), "ORDER_REFUNDED", "BUYER",
                "Order refunded: " + order.getOrderId() + ". Reason: " + refundReason);

        // Phase 1 dual-write: mirror the refund into BASST. Best-effort.
        if (basstBridge != null) {
            try {
                PaymentTransaction reserved = paymentTransactionRepository
                        .findFirstByOrderIdOrderByCreatedAtDesc(order.getOrderId());
                if (reserved != null && !"RESERVED".equals(reserved.getStatus())) reserved = null;
                if (reserved != null && reserved.getTransactionId() != null
                        && reserved.getTransactionId().startsWith("basst_")) {
                    basstBridge.mirrorVoid(reserved.getTransactionId(), refundReason,
                            "void-" + order.getOrderId());
                }
            } catch (Exception ignored) { /* best-effort */ }
        }

        return mapToOrderResponse(order);
    }

    @Transactional(readOnly = true)
    @NewSpan("get-order")
    public OrderResponse getOrder(String orderId) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        // Loosen visibility for BUYER/SELLER/ADMIN of the order
        String me = SecurityUtil.currentUserIdOrNull();
        if (me != null
                && !me.equals(order.getBuyerId())
                && !me.equals(order.getSellerId())
                && !SecurityUtil.hasRole("ADMIN")) {
            throw new SecurityException("Not authorised to view this order");
        }
        return mapToOrderResponse(order);
    }

    public PaginatedResponse<OrderResponse> listOrders(String userId, int page, int size) {
        Pageable pageable = PageRequest.of(page, size);
        Page<Order> orderPage = orderRepository.findByBuyerIdOrSellerId(userId, userId, pageable);
        List<OrderResponse> orders = orderPage.getContent().stream().map(this::mapToOrderResponse)
                .collect(Collectors.toList());
        return new PaginatedResponse<>(orders, page, size, orderPage.getTotalPages(), orderPage.getTotalElements());
    }

    @Scheduled(cron = "0 0 0 * * ?")
    @Transactional
    @NewSpan("expire-qr-codes")
    public void expireQrCodes() {
        int count = qrCodeRepository.expireQrCodes(ZonedDateTime.now());
        logger.info("Expired {} QR codes", count);
    }

    // -------------------------------------------------------------------
    // helpers
    // -------------------------------------------------------------------
    private void recordStatusChange(String orderId, OrderStatus previousStatus, OrderStatus newStatus,
                                    String changedBy, String reason, String metadata) {
        OrderStatusHistory history = new OrderStatusHistory();
        history.setOrderId(orderId);
        history.setPreviousStatus(previousStatus != null ? previousStatus.name() : null);
        history.setNewStatus(newStatus.name());
        history.setChangedAt(ZonedDateTime.now());
        history.setChangedBy(changedBy);
        history.setReason(reason);
        history.setMetadata(metadata);
        orderStatusHistoryRepository.save(history);
        logger.info("Status change recorded for order {}: {} -> {}", orderId, previousStatus, newStatus);
    }

    @Transactional(readOnly = true)
    public List<OrderStatusHistory> getOrderStatusHistory(String orderId) {
        if (tracer.currentSpan() != null) tracer.currentSpan().tag("order.id", orderId);
        return orderStatusHistoryRepository.findByOrderIdOrderByChangedAtDesc(orderId);
    }

    private void recordDbEvent(Order order, String type, Map<String, ?> data) {
        DBOrderEvent dbEvent = new DBOrderEvent();
        dbEvent.setOrderId(order.getOrderId());
        dbEvent.setEventType(type);
        try {
            ObjectNode node = objectMapper.createObjectNode();
            data.forEach((k, v) -> node.putPOJO(k, v));
            dbEvent.setEventData(objectMapper.writeValueAsString(node));
        } catch (JsonProcessingException e) {
            dbEvent.setEventData("{}");
        }
        dbEvent.setAggregateVersion(order.getVersion());
        dbEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(dbEvent);
    }

    private void saveNotification(String recipientId, String orderId, String type, String recipientType, String message) {
        OrderNotification notif = new OrderNotification();
        notif.setOrderId(orderId);
        notif.setNotificationType(type);
        notif.setRecipientType(recipientType);
        notif.setRecipientId(recipientId);
        notif.setChannel("WHATSAPP");
        notif.setMessage(message);
        orderNotificationRepository.save(notif);
    }

    private void requireRole(Users user, Users.Role required) {
        if (!user.getRoles().contains(required)) {
            throw new IllegalArgumentException(
                "User " + user.getUserId() + " is missing role " + required);
        }
    }

    /**
     * Reads the {@code Idempotency-Key} request header from the current request
     * (set by the {@code IdempotencyKeyFilter}). Null means "no idempotency".
     */
    private String currentIdempotencyKey() {
        org.springframework.web.context.request.RequestAttributes ra =
                org.springframework.web.context.request.RequestContextHolder.getRequestAttributes();
        if (ra instanceof org.springframework.web.context.request.ServletRequestAttributes sra) {
            return sra.getRequest().getHeader("Idempotency-Key");
        }
        return null;
    }

    private OrderResponse mapToOrderResponse(Order order) {
        return new OrderResponse(
                order.getOrderId(),
                order.getBuyerId(),
                order.getSellerId(),
                order.getPlatformId(),
                order.getAmount(),
                order.getTransactionFee(),
                order.getStatus(),
                order.getPaymentStatus(),
                new DeliveryDetails(
                        order.getDeliveryAddress(),
                        order.getDeliveryCity(),
                        order.getDeliveryState(),
                        order.getDeliveryPostalCode(),
                        order.getDeliveryCountry(),
                        order.getContactInfo(),
                        order.getContactPhone(),
                        order.getContactEmail(),
                        order.getDeliveryWindowStart(),
                        order.getDeliveryWindowEnd(),
                        order.getDeliveryCost(),
                        order.getDeliveryInstructions(),
                        order.getDeliveryMethod()),
                order.getQrCodeData(),
                order.getCreatedAt(),
                order.getUpdatedAt(),
                order.getConfirmedAt(),
                order.getDeliveredAt(),
                order.getCancelledAt());
    }
}
