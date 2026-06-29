package com.paymentplatform.service;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.paymentplatform.domain.model.Order;
import com.paymentplatform.domain.model.OrderStatus;
import com.paymentplatform.repository.OrderRepository;
import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.kafka.support.Acknowledgment;

import java.util.Optional;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

/** Verifies that the new Kafka consumer actually mutates order state. */
class PaymentEventListenerTest {

    private OrderRepository orderRepository;
    private OrderService orderService;
    private OrderStateMachine stateMachine;

    private PaymentEventListener listener;

    @BeforeEach
    void setUp() {
        orderRepository = mock(OrderRepository.class);
        orderService = mock(OrderService.class);
        stateMachine = new OrderStateMachine();
        listener = new PaymentEventListener(orderRepository, stateMachine, orderService, new ObjectMapper());
    }

    @Test
    void reservedEvent_transitionsOrder() {
        Order o = new Order();
        o.setOrderId("ord-1");
        o.setStatus(OrderStatus.CREATED);
        when(orderRepository.findById("ord-1")).thenReturn(Optional.of(o));

        Acknowledgment ack = mock(Acknowledgment.class);
        listener.onMessage(
            new ConsumerRecord<>("payment-events", 0, 0L, "ord-1", "{\"orderId\":\"ord-1\",\"status\":\"RESERVED\"}"),
            ack);

        verify(orderRepository).save(any(Order.class));
        verify(ack).acknowledge();
    }

    @Test
    void completedEvent_invokesCompleteOrder() {
        Acknowledgment ack = mock(Acknowledgment.class);
        listener.onMessage(
            new ConsumerRecord<>("payment-events", 0, 0L, "ord-1", "{\"orderId\":\"ord-1\",\"status\":\"COMPLETED\"}"),
            ack);

        verify(orderService).completeOrder(eq("ord-1"), eq(""));
        verify(ack).acknowledge();
    }

    @Test
    void malformedPayload_acksToAvoidPoisonPill() {
        Acknowledgment ack = mock(Acknowledgment.class);
        listener.onMessage(
            new ConsumerRecord<>("payment-events", 0, 0L, "ord-1", "garbage not json"),
            ack);
        verify(ack).acknowledge();
        verifyNoInteractions(orderService);
    }
}
