package com.paymentplatform.service;

import com.paymentplatform.domain.event.DBOrderEvent;
import com.paymentplatform.domain.event.OrderEvent;
import com.paymentplatform.domain.model.*;
import com.paymentplatform.dto.*;
import com.paymentplatform.repository.*;
import com.paymentplatform.domain.exception.OrderNotFoundException;
import com.paymentplatform.domain.exception.InvalidOrderStateException;
import com.google.zxing.BarcodeFormat;
import com.google.zxing.client.j2se.MatrixToImageWriter;
import com.google.zxing.common.BitMatrix;
import com.google.zxing.qrcode.QRCodeWriter;
import io.micrometer.tracing.Tracer;
import io.micrometer.tracing.annotation.NewSpan;
import jakarta.validation.Valid;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.validation.annotation.Validated;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.io.ByteArrayOutputStream;
import java.time.ZonedDateTime;
import java.util.List;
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
    private final ProductRepository productRepository;
    private final OrderItemRepository orderItemRepository;
    private static final Logger logger = LoggerFactory.getLogger(OrderService.class);

    public OrderService(OrderRepository orderRepository, OrderStateMachine stateMachine, EventPublisher eventPublisher,
            PaymentTransactionRepository paymentTransactionRepository, QrCodeRepository qrCodeRepository,
            OrderNotificationRepository orderNotificationRepository, OrderEventRepository orderEventRepository,
            OrderStatusHistoryRepository orderStatusHistoryRepository, UserRepository userRepository,
            RedisTemplate<String, Object> redisTemplate, Tracer tracer, PaymentClient paymentClient,
            ProductRepository productRepository, OrderItemRepository orderItemRepository) {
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
    }

    @Transactional
    @PreAuthorize("hasRole('BUYER') and authentication.principal == #request.buyerId")
    @NewSpan("create-order")
    public OrderResponse createOrder(@Valid CreateOrderRequest request) {
        // Validate buyer and seller existence and roles
        Users buyer = userRepository.findById(request.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + request.getBuyerId()));
        if (!buyer.getRoles().contains(Users.Role.BUYER)) {
            throw new IllegalArgumentException("User is not a BUYER: " + request.getBuyerId());
        }
        Users seller = userRepository.findById(request.getSellerId())
                .orElseThrow(() -> new IllegalArgumentException("Seller not found: " + request.getSellerId()));
        if (!seller.getRoles().contains(Users.Role.SELLER)) {
            throw new IllegalArgumentException("User is not a SELLER: " + request.getSellerId());
        }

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

        // Call Payment Gateway Service to reserve payment and get QR code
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

        PaymentTransaction reserveTx = new PaymentTransaction();
        reserveTx.setTransactionId(UUID.randomUUID().toString());
        reserveTx.setOrderId(order.getOrderId());
        reserveTx.setTransactionType("RESERVE");
        reserveTx.setAmount(order.getAmount().add(order.getTransactionFee()));
        reserveTx.setCurrencyCode(order.getCurrencyCode());
        reserveTx.setStatus("RESERVED");
        paymentTransactionRepository.save(reserveTx);

        order.setTransactionId(reserveTx.getTransactionId());
        order.setQrCodeData(paymentResponse.getQrCode()); // Store the QR code from payment service
        stateMachine.transition(order, OrderStatus.PAYMENT_RESERVED);
        order.setPaymentStatus(PaymentStatus.RESERVED);
        order = orderRepository.save(order);

        recordStatusChange(order.getOrderId(), OrderStatus.CREATED, OrderStatus.PAYMENT_RESERVED,
                request.getBuyerId(), "Payment reserved", null);

        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.PAYMENT_RESERVED));

        DBOrderEvent dbEvent = new DBOrderEvent();
        dbEvent.setOrderId(order.getOrderId());
        dbEvent.setEventType("PAYMENT_RESERVED");
        dbEvent.setEventData("{\"amount\": " + order.getAmount() + ", \"status\": \"PAYMENT_RESERVED\"}");
        dbEvent.setAggregateVersion(order.getVersion());
        dbEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(dbEvent);

        OrderNotification sellerNotif = new OrderNotification();
        sellerNotif.setOrderId(order.getOrderId());
        sellerNotif.setNotificationType("ORDER_CREATED");
        sellerNotif.setRecipientType("SELLER");
        sellerNotif.setRecipientId(order.getSellerId());
        sellerNotif.setChannel("WHATSAPP");
        sellerNotif.setMessage("New order received: " + order.getOrderId());
        orderNotificationRepository.save(sellerNotif);

        return mapToOrderResponse(order);
    }

    @Transactional
    @PreAuthorize("hasRole('BUYER') and authentication.principal == #request.buyerId")
    @NewSpan("create-order-by-product")
    public OrderResponse createOrderByProduct(@Valid CreateOrderByProductRequest request) {
        // Validate product
        Product product = productRepository.findById(request.getProductId())
                .orElseThrow(() -> new IllegalArgumentException("Product not found: " + request.getProductId()));

        if (!product.getIsActive()) {
            throw new IllegalArgumentException("Product is not active: " + product.getName());
        }

        // Validate buyer
        Users buyer = userRepository.findById(request.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + request.getBuyerId()));

        // Calculate amounts
        java.math.BigDecimal quantity = java.math.BigDecimal.valueOf(request.getQuantity());
        java.math.BigDecimal amount = product.getPrice().multiply(quantity);
        java.math.BigDecimal transactionFee = amount.multiply(java.math.BigDecimal.valueOf(0.02)); // 2% fee

        // Create Order
        Order order = new Order();
        order.setOrderId(UUID.randomUUID().toString());
        order.setBuyerId(request.getBuyerId());
        order.setSellerId(product.getSellerId());
        order.setPlatformId(request.getPlatformId());
        order.setAmount(amount);
        order.setTransactionFee(transactionFee);
        order.setCurrencyCode(product.getCurrencyCode());
        order.setStatus(OrderStatus.CREATED);
        order.setPaymentStatus(PaymentStatus.PENDING);
        order.setContactPhone(request.getContactPhone());
        order.setDeliveryAddress(request.getDeliveryAddress());

        order = orderRepository.save(order);

        // Create Order Item
        OrderItem item = new OrderItem();
        item.setOrderItemId(UUID.randomUUID().toString());
        item.setOrderId(order.getOrderId());
        item.setProductId(product.getProductId());
        item.setProductName(product.getName());
        item.setQuantity(request.getQuantity());
        item.setUnitPrice(product.getPrice());
        item.setTotalPrice(amount);

        orderItemRepository.save(item);

        // Call Payment Gateway Service to reserve payment and get QR code
        PaymentReservationRequest paymentRequest = new PaymentReservationRequest(
                amount.doubleValue(),
                transactionFee.doubleValue(),
                order.getOrderId());

        PaymentReservationResponse paymentResponse;
        try {
            paymentResponse = paymentClient.reservePayment(request.getBuyerId(), paymentRequest);
        } catch (Exception e) {
            logger.error("Failed to reserve payment for order: {}", order.getOrderId(), e);
            throw new RuntimeException("Payment reservation failed: " + e.getMessage(), e);
        }

        // Create Transaction Record
        PaymentTransaction reserveTx = new PaymentTransaction();
        reserveTx.setTransactionId(UUID.randomUUID().toString());
        reserveTx.setOrderId(order.getOrderId());
        reserveTx.setTransactionType("RESERVE");
        reserveTx.setAmount(amount.add(transactionFee));
        reserveTx.setCurrencyCode(order.getCurrencyCode());
        reserveTx.setStatus("RESERVED");
        paymentTransactionRepository.save(reserveTx);

        // Update Order
        order.setTransactionId(reserveTx.getTransactionId());
        order.setQrCodeData(paymentResponse.getQrCode());
        stateMachine.transition(order, OrderStatus.PAYMENT_RESERVED);
        order.setPaymentStatus(PaymentStatus.RESERVED);
        order = orderRepository.save(order);

        recordStatusChange(order.getOrderId(), OrderStatus.CREATED, OrderStatus.PAYMENT_RESERVED,
                request.getBuyerId(), "Payment reserved", null);

        // Publish Events
        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.PAYMENT_RESERVED));

        DBOrderEvent dbEvent = new DBOrderEvent();
        dbEvent.setOrderId(order.getOrderId());
        dbEvent.setEventType("PAYMENT_RESERVED");
        dbEvent.setEventData("{\"amount\": " + order.getAmount() + ", \"status\": \"PAYMENT_RESERVED\"}");
        dbEvent.setAggregateVersion(order.getVersion());
        dbEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(dbEvent);

        // Return Response
        return mapToOrderResponse(order);
    }

    @Transactional
    @PreAuthorize("hasRole('SELLER') and authentication.principal == #orderId.sellerId")
    @NewSpan("update-delivery-details")
    public OrderResponse updateDeliveryDetails(String orderId, @Valid UpdateDeliveryDetailsRequest request) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));

        if (!OrderStatus.PAYMENT_RESERVED.equals(order.getStatus())) {
            throw new InvalidOrderStateException("Order must be in PAYMENT_RESERVED state, got: " + order.getStatus());
        }
        Order finalOrder = order;
        Users seller = userRepository.findById(order.getSellerId())
                .orElseThrow(() -> new IllegalArgumentException("Seller not found: " + finalOrder.getSellerId()));
        if (!seller.getRoles().contains(Users.Role.SELLER)) {
            throw new IllegalArgumentException("User is not a SELLER: " + order.getSellerId());
        }

        order.setDeliveryAddress(request.getDeliveryAddress());
        order.setDeliveryCity(request.getDeliveryCity());
        order.setDeliveryState(request.getDeliveryState());
        order.setDeliveryPostalCode(request.getDeliveryPostalCode());
        order.setDeliveryCountry(request.getDeliveryCountry());
        order.setContactInfo(request.getContactInfo());
        order.setContactPhone(request.getContactPhone());
        order.setContactEmail(request.getContactEmail());

        DBOrderEvent dbEvent = new DBOrderEvent();
        dbEvent.setOrderId(order.getOrderId());
        dbEvent.setEventType("DELIVERY_DETAILS_UPDATED");
        dbEvent.setEventData("{\"delivery_address\": \"" + request.getDeliveryAddress() + "\"}");
        dbEvent.setAggregateVersion(order.getVersion());
        dbEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(dbEvent);

        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.AWAITING_BUYER_CONFIRMATION));

        OrderNotification buyerNotif = new OrderNotification();
        buyerNotif.setOrderId(order.getOrderId());
        buyerNotif.setNotificationType("DELIVERY_DETAILS_UPDATED");
        buyerNotif.setRecipientType("BUYER");
        buyerNotif.setRecipientId(order.getBuyerId());
        buyerNotif.setChannel("WHATSAPP");
        buyerNotif.setMessage("Delivery details updated for order: " + order.getOrderId());
        orderNotificationRepository.save(buyerNotif);

        return mapToOrderResponse(order);
    }

    @Transactional
    @PreAuthorize("hasRole('BUYER') and authentication.principal == #orderId.buyerId")
    @NewSpan("confirm-order")
    public OrderResponse confirmOrder(String orderId) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        Order finalOrder = order;
        Users buyer = userRepository.findById(order.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + finalOrder.getBuyerId()));
        if (!buyer.getRoles().contains(Users.Role.BUYER)) {
            throw new IllegalArgumentException("User is not a BUYER: " + order.getBuyerId());
        }
        if (!stateMachine.isValidTransition(order, OrderStatus.CONFIRMED)) {
            throw new InvalidOrderStateException("Invalid state: " + order.getStatus());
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

        DBOrderEvent dbEvent = new DBOrderEvent();
        dbEvent.setOrderId(order.getOrderId());
        dbEvent.setEventType("QR_GENERATED");
        dbEvent.setEventData("{\"qr_code_data\": \"" + qrData + "\"}");
        dbEvent.setAggregateVersion(order.getVersion());
        dbEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(dbEvent);

        DBOrderEvent confirmedEvent = new DBOrderEvent();
        confirmedEvent.setOrderId(order.getOrderId());
        confirmedEvent.setEventType("CONFIRMED");
        confirmedEvent.setEventData("{\"confirmed_at\": \"" + order.getConfirmedAt() + "\"}");
        confirmedEvent.setAggregateVersion(order.getVersion());
        confirmedEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(confirmedEvent);

        OrderNotification sellerNotif = new OrderNotification();
        sellerNotif.setOrderId(order.getOrderId());
        sellerNotif.setNotificationType("ORDER_CONFIRMED");
        sellerNotif.setRecipientType("SELLER");
        sellerNotif.setRecipientId(order.getSellerId());
        sellerNotif.setChannel("WHATSAPP");
        sellerNotif.setMessage("Order confirmed, QR code generated: " + order.getOrderId());
        orderNotificationRepository.save(sellerNotif);

        return mapToOrderResponse(order);
    }

    @Transactional
    @PreAuthorize("hasRole('BUYER') and authentication.principal == #orderId.buyerId")
    @NewSpan("complete-order")
    public OrderResponse completeOrder(String orderId, String qrCodeData) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        Order finalOrder = order;
        Users buyer = userRepository.findById(order.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + finalOrder.getBuyerId()));
        if (!buyer.getRoles().contains(Users.Role.BUYER)) {
            throw new IllegalArgumentException("User is not a BUYER: " + order.getBuyerId());
        }
        if (!stateMachine.isValidTransition(order, OrderStatus.DELIVERED)) {
            throw new InvalidOrderStateException("Invalid state: " + order.getStatus());
        }

        String cachedQrData = (String) redisTemplate.opsForValue().get("qr:" + orderId);
        if (cachedQrData != null && !cachedQrData.equals(qrCodeData)) {
            throw new IllegalArgumentException("Invalid QR code data (cached)");
        }

        QrCode qrCode = qrCodeRepository.findByOrderId(orderId);
        if (qrCode == null || !qrCode.getQrCodeData().equals(qrCodeData) || !qrCode.getActive()) {
            throw new IllegalArgumentException("Invalid or expired QR code");
        }

        qrCode.setScannedAt(ZonedDateTime.now());
        qrCode.setScannedBy(order.getBuyerId());
        qrCode.setActive(false);
        qrCode.setScanCount(qrCode.getScanCount() + 1);
        qrCodeRepository.save(qrCode);

        redisTemplate.delete("qr:" + orderId);

        PaymentTransaction releaseTx = new PaymentTransaction();
        releaseTx.setTransactionId(UUID.randomUUID().toString());
        releaseTx.setOrderId(order.getOrderId());
        releaseTx.setTransactionType("RELEASE");
        releaseTx.setAmount(order.getAmount());
        releaseTx.setCurrencyCode(order.getCurrencyCode());
        releaseTx.setStatus("PENDING");
        paymentTransactionRepository.save(releaseTx);

        order.setPaymentStatus(PaymentStatus.RELEASED);
        order.setEscrowReleasedAt(ZonedDateTime.now());
        stateMachine.transition(order, OrderStatus.DELIVERED);
        order.setDeliveredAt(ZonedDateTime.now());
        order = orderRepository.save(order);

        recordStatusChange(order.getOrderId(), OrderStatus.QR_GENERATED, OrderStatus.DELIVERED,
                order.getBuyerId(), "Order completed", null);

        DBOrderEvent dbEvent = new DBOrderEvent();
        dbEvent.setOrderId(order.getOrderId());
        dbEvent.setEventType("DELIVERED");
        dbEvent.setEventData("{\"payment_status\": \"RELEASED\"}");
        dbEvent.setAggregateVersion(order.getVersion());
        dbEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(dbEvent);

        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.DELIVERED));

        OrderNotification sellerNotif = new OrderNotification();
        sellerNotif.setOrderId(order.getOrderId());
        sellerNotif.setNotificationType("ORDER_DELIVERED");
        sellerNotif.setRecipientType("SELLER");
        sellerNotif.setRecipientId(order.getSellerId());
        sellerNotif.setChannel("WHATSAPP");
        sellerNotif.setMessage("Order delivered and payment released: " + order.getOrderId());
        orderNotificationRepository.save(sellerNotif);

        return mapToOrderResponse(order);
    }

    @Transactional
    @PreAuthorize("hasRole('BUYER') and authentication.principal == #orderId.buyerId")
    @NewSpan("cancel-order")
    public OrderResponse cancelOrder(String orderId) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        Order finalOrder = order;
        Users buyer = userRepository.findById(order.getBuyerId())
                .orElseThrow(() -> new IllegalArgumentException("Buyer not found: " + finalOrder.getBuyerId()));
        if (!buyer.getRoles().contains(Users.Role.BUYER)) {
            throw new IllegalArgumentException("User is not a BUYER: " + order.getBuyerId());
        }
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

        DBOrderEvent dbEvent = new DBOrderEvent();
        dbEvent.setOrderId(order.getOrderId());
        dbEvent.setEventType("CANCELLED");
        dbEvent.setEventData("{\"reason\": \"Cancelled by user\"}");
        dbEvent.setAggregateVersion(order.getVersion());
        dbEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(dbEvent);

        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.CANCELLED));

        OrderNotification sellerNotif = new OrderNotification();
        sellerNotif.setOrderId(order.getOrderId());
        sellerNotif.setNotificationType("ORDER_CANCELLED");
        sellerNotif.setRecipientType("SELLER");
        sellerNotif.setRecipientId(order.getSellerId());
        sellerNotif.setChannel("WHATSAPP");
        sellerNotif.setMessage("Order cancelled: " + order.getOrderId());
        orderNotificationRepository.save(sellerNotif);

        OrderNotification buyerNotif = new OrderNotification();
        buyerNotif.setOrderId(order.getOrderId());
        buyerNotif.setNotificationType("ORDER_CANCELLED");
        buyerNotif.setRecipientType("BUYER");
        buyerNotif.setRecipientId(order.getBuyerId());
        buyerNotif.setChannel("WHATSAPP");
        buyerNotif.setMessage("Your order has been cancelled: " + order.getOrderId());
        orderNotificationRepository.save(buyerNotif);

        return mapToOrderResponse(order);
    }

    @Transactional
    @PreAuthorize("hasRole('ADMIN') or (hasRole('SELLER') and authentication.principal == #orderId.sellerId)")
    @NewSpan("refund-order")
    public OrderResponse refundOrder(String orderId, @jakarta.validation.constraints.NotBlank String refundReason) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        Order finalOrder = order;
        Users user = userRepository.findById(order.getSellerId())
                .orElseThrow(() -> new IllegalArgumentException("User not found: " + finalOrder.getSellerId()));
        if (!user.getRoles().contains(Users.Role.SELLER) && !user.getRoles().contains(Users.Role.ADMIN)) {
            throw new IllegalArgumentException("User is not a SELLER or ADMIN: " + order.getSellerId());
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
                "SELLER", "Order refunded", null);

        DBOrderEvent dbEvent = new DBOrderEvent();
        dbEvent.setOrderId(order.getOrderId());
        dbEvent.setEventType("REFUNDED");
        dbEvent.setEventData("{\"reason\": \"" + refundReason + "\"}");
        dbEvent.setAggregateVersion(order.getVersion());
        dbEvent.setCorrelationId(UUID.randomUUID().toString());
        orderEventRepository.save(dbEvent);

        eventPublisher.publish(new OrderEvent(order.getOrderId(), order.getBuyerId(), order.getSellerId(),
                order.getAmount(), order.getTransactionFee(), OrderStatus.REFUNDED));

        OrderNotification buyerNotif = new OrderNotification();
        buyerNotif.setOrderId(order.getOrderId());
        buyerNotif.setNotificationType("ORDER_REFUNDED");
        buyerNotif.setRecipientType("BUYER");
        buyerNotif.setRecipientId(order.getBuyerId());
        buyerNotif.setChannel("WHATSAPP");
        buyerNotif.setMessage("Order refunded: " + order.getOrderId() + ". Reason: " + refundReason);
        orderNotificationRepository.save(buyerNotif);

        return mapToOrderResponse(order);
    }

    @Transactional(readOnly = true)
    @PreAuthorize("hasRole('BUYER') or hasRole('SELLER')")
    @NewSpan("get-order")
    public OrderResponse getOrder(String orderId) {
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
        return mapToOrderResponse(order);
    }

    public PaginatedResponse<OrderResponse> listOrders(String userId, int page, int size) {
        Pageable pageable = PageRequest.of(page, size);
        Page<Order> orderPage = orderRepository.findByBuyerId(userId, pageable);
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

        logger.info("Status change recorded for order {}: {} -> {}",
                orderId, previousStatus, newStatus);
    }

    @Transactional(readOnly = true)
    @NewSpan("get-order-status-history")
    public List<OrderStatusHistory> getOrderStatusHistory(String orderId) {
        if (tracer.currentSpan() != null) {
            tracer.currentSpan().tag("order.id", orderId);
        }
        return orderStatusHistoryRepository.findByOrderIdOrderByChangedAtDesc(orderId);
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