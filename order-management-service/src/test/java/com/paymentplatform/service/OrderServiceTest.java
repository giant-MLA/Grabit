package com.paymentplatform.service;

import com.paymentplatform.domain.event.OrderEvent;
import com.paymentplatform.domain.model.*;
import com.paymentplatform.domain.event.DBOrderEvent;
import com.paymentplatform.dto.CreateOrderRequest;
import com.paymentplatform.dto.CreateOrderByProductRequest;
import com.paymentplatform.dto.UpdateDeliveryDetailsRequest;
import com.paymentplatform.dto.OrderResponse;
import com.paymentplatform.dto.PaymentReservationResponse;
import com.paymentplatform.dto.PaymentReservationRequest;
import com.paymentplatform.repository.*;
import io.micrometer.tracing.Tracer;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.MockitoAnnotations;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.data.redis.core.ValueOperations;

import java.math.BigDecimal;
import java.time.ZonedDateTime;
import java.util.Optional;
import java.util.UUID;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.*;

class OrderServiceTest {

    @Mock
    private OrderRepository orderRepository;

    @Mock
    private OrderStateMachine stateMachine;

    @Mock
    private EventPublisher eventPublisher;

    @Mock
    private PaymentTransactionRepository paymentTransactionRepository;

    @Mock
    private QrCodeRepository qrCodeRepository;

    @Mock
    private OrderNotificationRepository orderNotificationRepository;

    @Mock
    private OrderEventRepository orderEventRepository;

    @Mock
    private OrderStatusHistoryRepository orderStatusHistoryRepository;

    @Mock
    private UserRepository userRepository;

    @Mock
    private RedisTemplate<String, Object> redisTemplate;

    @Mock
    private ValueOperations<String, Object> valueOperations;

    @Mock
    private Tracer tracer;

    @Mock
    private PaymentClient paymentClient;

    @Mock
    private ProductRepository productRepository;

    @Mock
    private OrderItemRepository orderItemRepository;

    @InjectMocks
    private OrderService orderService;

    @BeforeEach
    void setUp() {
        MockitoAnnotations.openMocks(this);
        when(redisTemplate.opsForValue()).thenReturn(valueOperations);
    }

    @Test
    void createOrder_Success() {
        CreateOrderRequest request = new CreateOrderRequest();
        request.setBuyerId("buyer1");
        request.setSellerId("seller1");
        request.setPlatformId("platform1");
        BigDecimal amount = BigDecimal.valueOf(100.00);
        request.setAmount(amount);
        request.setTransactionFee(BigDecimal.valueOf(5.00));
        request.setCurrencyCode("USD");

        Users buyer = new Users();
        buyer.setUserId("buyer1");
        buyer.getRoles().add(Users.Role.BUYER);
        Users seller = new Users();
        seller.setUserId("seller1");
        seller.getRoles().add(Users.Role.SELLER);

        Order order = new Order();
        order.setOrderId(UUID.randomUUID().toString());
        order.setBuyerId("buyer1");
        order.setSellerId("seller1");
        order.setPlatformId("platform1");
        order.setAmount(BigDecimal.valueOf(100.00));
        order.setTransactionFee(BigDecimal.valueOf(5.00));
        order.setCurrencyCode("USD");
        order.setStatus(OrderStatus.PAYMENT_RESERVED);
        order.setPaymentStatus(PaymentStatus.PENDING);

        PaymentTransaction tx = new PaymentTransaction();
        tx.setTransactionId(UUID.randomUUID().toString());
        tx.setOrderId(order.getOrderId());
        tx.setTransactionType("RESERVE");
        tx.setAmount(BigDecimal.valueOf(105.00));
        tx.setCurrencyCode("USD");
        tx.setStatus("PENDING");

        PaymentReservationResponse paymentResponse = new PaymentReservationResponse("Success", "order-id",
                "qr-code-data");

        when(userRepository.findById("buyer1")).thenReturn(Optional.of(buyer));
        when(userRepository.findById("seller1")).thenReturn(Optional.of(seller));
        when(orderRepository.save(any(Order.class))).thenReturn(order);
        when(paymentTransactionRepository.save(any(PaymentTransaction.class))).thenReturn(tx);
        when(paymentClient.reservePayment(anyString(), any(PaymentReservationRequest.class)))
                .thenReturn(paymentResponse);

        OrderResponse response = orderService.createOrder(request);

        assertNotNull(response);
        assertEquals(OrderStatus.PAYMENT_RESERVED, response.getStatus());
        verify(orderRepository, times(2)).save(any(Order.class));
        verify(paymentTransactionRepository).save(any(PaymentTransaction.class));
        verify(eventPublisher).publish(any(OrderEvent.class));
        verify(orderNotificationRepository).save(any(OrderNotification.class));
    }

    @Test
    void createOrder_InvalidBuyerRole_ThrowsException() {
        CreateOrderRequest request = new CreateOrderRequest();
        request.setBuyerId("buyer1");
        request.setSellerId("seller1");
        request.setPlatformId("platform1");
        BigDecimal amount = BigDecimal.valueOf(100.00);
        request.setAmount(amount);
        BigDecimal transactionFee = BigDecimal.valueOf(5.00);
        request.setTransactionFee(transactionFee);
        request.setCurrencyCode("USD");

        Users buyer = new Users();
        buyer.setUserId("buyer1");
        Users seller = new Users();
        seller.setUserId("seller1");
        seller.getRoles().add(Users.Role.SELLER);

        when(userRepository.findById("buyer1")).thenReturn(Optional.of(buyer));
        when(userRepository.findById("seller1")).thenReturn(Optional.of(seller));

        assertThrows(IllegalArgumentException.class, () -> orderService.createOrder(request));
    }

    @Test
    void updateDeliveryDetails_Success() {
        String orderId = UUID.randomUUID().toString();
        UpdateDeliveryDetailsRequest request = new UpdateDeliveryDetailsRequest();
        request.setDeliveryAddress("123 Main St");
        request.setDeliveryWindowStart(ZonedDateTime.now());
        request.setDeliveryWindowEnd(ZonedDateTime.now().plusDays(7));

        Order order = new Order();
        order.setOrderId(orderId);
        order.setSellerId("seller1");
        order.setStatus(OrderStatus.PAYMENT_RESERVED);

        Order updatedOrder = new Order();
        updatedOrder.setOrderId(orderId);
        updatedOrder.setSellerId("seller1");
        updatedOrder.setStatus(OrderStatus.AWAITING_BUYER_CONFIRMATION);
        updatedOrder.setDeliveryWindowStart(request.getDeliveryWindowStart());
        updatedOrder.setDeliveryWindowEnd(request.getDeliveryWindowEnd());
        OrderStatusHistory history = new OrderStatusHistory();
        history.setOrderId(orderId);

        Users seller = new Users();
        seller.setUserId("seller1");
        seller.getRoles().add(Users.Role.SELLER);

        when(orderRepository.findById(orderId)).thenReturn(Optional.of(order));
        when(userRepository.findById("seller1")).thenReturn(Optional.of(seller));
        when(orderRepository.save(any(Order.class))).thenReturn(order);
        doNothing().when(stateMachine).transition(any(Order.class), eq(OrderStatus.AWAITING_BUYER_CONFIRMATION));

        OrderResponse response = orderService.updateDeliveryDetails(orderId, request);

        assertNotNull(response);
        verify(orderRepository).save(any(Order.class));
        verify(stateMachine).transition(any(Order.class), eq(OrderStatus.AWAITING_BUYER_CONFIRMATION));
        verify(eventPublisher).publish(any(OrderEvent.class));
        verify(orderNotificationRepository).save(any(OrderNotification.class));
    }

    @Test
    void createOrderByProduct_Success() {
        CreateOrderByProductRequest request = new CreateOrderByProductRequest();
        request.setBuyerId("buyer1");
        request.setProductId("product1");
        request.setQuantity(2);
        request.setPlatformId("platform1");
        request.setContactPhone("1234567890");
        request.setDeliveryAddress("123 Main St");

        Product product = new Product();
        product.setProductId("product1");
        product.setSellerId("seller1");
        product.setPrice(BigDecimal.valueOf(50.00));
        product.setCurrencyCode("USD");
        product.setIsActive(true);
        product.setName("Test Product");

        Users buyer = new Users();
        buyer.setUserId("buyer1");
        buyer.getRoles().add(Users.Role.BUYER);

        Order order = new Order();
        order.setOrderId(UUID.randomUUID().toString());
        order.setBuyerId("buyer1");
        order.setSellerId("seller1");
        order.setAmount(BigDecimal.valueOf(100.00));
        order.setTransactionFee(BigDecimal.valueOf(2.00));
        order.setCurrencyCode("USD");
        order.setStatus(OrderStatus.PAYMENT_RESERVED);

        PaymentReservationResponse paymentResponse = new PaymentReservationResponse("Success", "order-id",
                "qr-code-data");

        when(productRepository.findById("product1")).thenReturn(Optional.of(product));
        when(userRepository.findById("buyer1")).thenReturn(Optional.of(buyer));
        when(orderRepository.save(any(Order.class))).thenReturn(order);
        when(paymentClient.reservePayment(anyString(), any(PaymentReservationRequest.class)))
                .thenReturn(paymentResponse);
        when(paymentTransactionRepository.save(any(PaymentTransaction.class))).thenReturn(new PaymentTransaction());

        OrderResponse response = orderService.createOrderByProduct(request);

        assertNotNull(response);
        verify(orderRepository, times(2)).save(any(Order.class));
        verify(orderEventRepository).save(any(DBOrderEvent.class));
        verify(orderItemRepository).save(any(OrderItem.class));
    }

    @Test
    void confirmOrder_Success() {
        String orderId = UUID.randomUUID().toString();
        Order order = new Order();
        order.setOrderId(orderId);
        order.setBuyerId("buyer1");
        order.setSellerId("seller1");
        order.setStatus(OrderStatus.AWAITING_BUYER_CONFIRMATION);
        order.setVersion(1L);

        Users buyer = new Users();
        buyer.setUserId("buyer1");
        buyer.getRoles().add(Users.Role.BUYER);

        when(orderRepository.findById(orderId)).thenReturn(Optional.of(order));
        when(userRepository.findById("buyer1")).thenReturn(Optional.of(buyer));
        when(stateMachine.isValidTransition(order, OrderStatus.CONFIRMED)).thenReturn(true);
        when(orderRepository.save(any(Order.class))).thenReturn(order);
        when(qrCodeRepository.save(any(QrCode.class))).thenReturn(new QrCode());

        OrderResponse response = orderService.confirmOrder(orderId);

        assertNotNull(response);
        verify(stateMachine).transition(order, OrderStatus.CONFIRMED);
        verify(stateMachine).transition(order, OrderStatus.QR_GENERATED);
        verify(orderEventRepository, times(2)).save(any(DBOrderEvent.class)); // QR_GENERATED and CONFIRMED
    }
}