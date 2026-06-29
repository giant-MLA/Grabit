package com.paymentplatform.service;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.datatype.jsr310.JavaTimeModule;
import com.paymentplatform.domain.event.OrderEvent;
import com.paymentplatform.domain.model.*;
import com.paymentplatform.dto.CreateOrderRequest;
import com.paymentplatform.dto.OrderResponse;
import com.paymentplatform.dto.PaymentReservationResponse;
import com.paymentplatform.dto.UpdateDeliveryDetailsRequest;
import com.paymentplatform.repository.*;
import io.micrometer.tracing.Tracer;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.mockito.ArgumentCaptor;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.data.redis.core.ValueOperations;

import java.math.BigDecimal;
import java.util.Optional;
import java.util.UUID;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.*;

class OrderServiceTest {

    private OrderRepository orderRepository;
    private OrderStateMachine stateMachine;
    private EventPublisher eventPublisher;
    private PaymentTransactionRepository paymentTransactionRepository;
    private QrCodeRepository qrCodeRepository;
    private OrderNotificationRepository orderNotificationRepository;
    private OrderEventRepository orderEventRepository;
    private OrderStatusHistoryRepository orderStatusHistoryRepository;
    private UserRepository userRepository;
    private RedisTemplate<String, Object> redisTemplate;
    private ValueOperations<String, Object> valueOperations;
    private Tracer tracer;
    private PaymentClient paymentClient;
    private ProductRepository productRepository;
    private OrderItemRepository orderItemRepository;
    private IdempotencyService idempotencyService;

    private OrderService orderService;
    private ObjectMapper objectMapper;

    @BeforeEach
    void setUp() {
        orderRepository = mock(OrderRepository.class);
        stateMachine = new OrderStateMachine();
        eventPublisher = mock(EventPublisher.class);
        paymentTransactionRepository = mock(PaymentTransactionRepository.class);
        qrCodeRepository = mock(QrCodeRepository.class);
        orderNotificationRepository = mock(OrderNotificationRepository.class);
        orderEventRepository = mock(OrderEventRepository.class);
        orderStatusHistoryRepository = mock(OrderStatusHistoryRepository.class);
        userRepository = mock(UserRepository.class);
        redisTemplate = mock(RedisTemplate.class);
        valueOperations = mock(ValueOperations.class);
        tracer = mock(Tracer.class, RETURNS_DEEP_STUBS);
        paymentClient = mock(PaymentClient.class);
        productRepository = mock(ProductRepository.class);
        orderItemRepository = mock(OrderItemRepository.class);
        idempotencyService = mock(IdempotencyService.class);

        when(redisTemplate.opsForValue()).thenReturn(valueOperations);

        objectMapper = new ObjectMapper().registerModule(new JavaTimeModule());

        orderService = new OrderService(
                orderRepository, stateMachine, eventPublisher,
                paymentTransactionRepository, qrCodeRepository,
                orderNotificationRepository, orderEventRepository,
                orderStatusHistoryRepository, userRepository,
                redisTemplate, tracer, paymentClient,
                productRepository, orderItemRepository,
                idempotencyService, objectMapper);
    }

    @Test
    void createOrder_happyPath_publishesPaymentReservedEvent() {
        Users buyer = makeUser("buyer1", Users.Role.BUYER);
        Users seller = makeUser("seller1", Users.Role.SELLER);
        when(userRepository.findById("buyer1")).thenReturn(Optional.of(buyer));
        when(userRepository.findById("seller1")).thenReturn(Optional.of(seller));
        when(orderRepository.save(any(Order.class))).thenAnswer(inv -> inv.getArgument(0));
        when(paymentClient.reservePayment(eq("buyer1"), any())).thenReturn(
            new PaymentReservationResponse("ok", "ord-1", "qr-payload"));

        CreateOrderRequest req = new CreateOrderRequest();
        req.setBuyerId("buyer1");
        req.setSellerId("seller1");
        req.setPlatformId("platform-001");
        req.setAmount(BigDecimal.valueOf(100));
        req.setTransactionFee(BigDecimal.valueOf(2.50));
        req.setCurrencyCode("USD");

        OrderResponse resp = orderService.createOrder(req);

        assertThat(resp).isNotNull();
        assertThat(resp.getStatus()).isEqualTo(OrderStatus.PAYMENT_RESERVED);
        assertThat(resp.getPaymentStatus()).isEqualTo(PaymentStatus.RESERVED);
        assertThat(resp.getQrCodeData()).isEqualTo("qr-payload");
        verify(paymentClient).reservePayment(eq("buyer1"), any());
        verify(eventPublisher).publish(any(OrderEvent.class));
        verify(paymentTransactionRepository).save(any(PaymentTransaction.class));
    }

    @Test
    void createOrder_buyerWithoutRole_throws() {
        Users buyer = makeUser("buyer1");
        Users seller = makeUser("seller1", Users.Role.SELLER);
        when(userRepository.findById("buyer1")).thenReturn(Optional.of(buyer));
        when(userRepository.findById("seller1")).thenReturn(Optional.of(seller));

        CreateOrderRequest req = new CreateOrderRequest();
        req.setBuyerId("buyer1");
        req.setSellerId("seller1");
        req.setAmount(BigDecimal.valueOf(100));

        assertThatThrownBy(() -> orderService.createOrder(req))
            .isInstanceOf(IllegalArgumentException.class)
            .hasMessageContaining("BUYER");
    }

    @Test
    void updateDeliveryDetails_doesNotMutateState() {
        String orderId = UUID.randomUUID().toString();
        Order order = new Order();
        order.setOrderId(orderId);
        order.setSellerId("seller1");
        order.setStatus(OrderStatus.PAYMENT_RESERVED);
        when(orderRepository.findById(orderId)).thenReturn(Optional.of(order));
        when(orderRepository.save(any(Order.class))).thenAnswer(inv -> inv.getArgument(0));

        UpdateDeliveryDetailsRequest req = new UpdateDeliveryDetailsRequest();
        req.setDeliveryAddress("123 Main St");
        req.setDeliveryCity("Nairobi");

        OrderResponse resp = orderService.updateDeliveryDetails(orderId, req);

        assertThat(resp).isNotNull();
        assertThat(resp.getStatus()).isEqualTo(OrderStatus.PAYMENT_RESERVED);
        assertThat(resp.getDeliveryDetails().getDeliveryAddress()).isEqualTo("123 Main St");
        verify(orderRepository).save(any(Order.class));
        verify(orderStatusHistoryRepository).save(any(OrderStatusHistory.class));
    }

    @Test
    void cancelOrder_transitionsAndPersistsRefundRecord() {
        String orderId = UUID.randomUUID().toString();
        Order order = new Order();
        order.setOrderId(orderId);
        order.setBuyerId("buyer1");
        order.setStatus(OrderStatus.PAYMENT_RESERVED);
        order.setAmount(BigDecimal.valueOf(100));
        order.setTransactionFee(BigDecimal.valueOf(2));
        order.setCurrencyCode("USD");
        Users buyer = makeUser("buyer1", Users.Role.BUYER);
        when(userRepository.findById("buyer1")).thenReturn(Optional.of(buyer));
        when(orderRepository.findById(orderId)).thenReturn(Optional.of(order));
        when(orderRepository.save(any(Order.class))).thenAnswer(inv -> inv.getArgument(0));

        OrderResponse resp = orderService.cancelOrder(orderId);

        assertThat(resp.getStatus()).isEqualTo(OrderStatus.CANCELLED);
        ArgumentCaptor<PaymentTransaction> txCaptor = ArgumentCaptor.forClass(PaymentTransaction.class);
        verify(paymentTransactionRepository).save(txCaptor.capture());
        assertThat(txCaptor.getValue().getTransactionType()).isEqualTo("CANCEL");
        verify(eventPublisher).publish(any(OrderEvent.class));
    }

    private Users makeUser(String id, Users.Role... roles) {
        Users u = new Users();
        u.setUserId(id);
        u.setUsername("u_" + id);
        u.setEmail(id + "@example.com");
        u.setPhoneNumber("+254712345678");
        for (Users.Role r : roles) u.getRoles().add(r);
        return u;
    }
}
