package com.paymentplatform.service;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.paymentplatform.config.KafkaConfig;
import com.paymentplatform.domain.exception.InvalidOrderStateException;
import com.paymentplatform.domain.model.Order;
import com.paymentplatform.domain.model.OrderStatus;
import com.paymentplatform.domain.model.PaymentStatus;
import com.paymentplatform.repository.OrderRepository;
import io.micrometer.tracing.annotation.NewSpan;
import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.kafka.support.Acknowledgment;
import org.springframework.stereotype.Service;

import java.util.Optional;

/**
 * Replaces the previous dangling Spring Cloud Stream {@code Consumer<String>}
 * bean which never got invoked.
 *
 * Manual-commit {@link Acknowledgment}: permanently malformed payloads are
 * acknowledged (no retry); transient errors throw, triggering the configured
 * exponential back-off.
 */
@Service
public class PaymentEventListener {

    private static final Logger log = LoggerFactory.getLogger(PaymentEventListener.class);

    private final OrderRepository orderRepository;
    private final OrderStateMachine stateMachine;
    private final OrderService orderService;
    private final ObjectMapper objectMapper;

    public PaymentEventListener(OrderRepository orderRepository,
                                OrderStateMachine stateMachine,
                                OrderService orderService,
                                ObjectMapper objectMapper) {
        this.orderRepository = orderRepository;
        this.stateMachine = stateMachine;
        this.orderService = orderService;
        this.objectMapper = objectMapper;
    }

    @KafkaListener(
            topics = KafkaConfig.PAYMENT_EVENTS_TOPIC,
            groupId = KafkaConfig.GROUP_ID,
            containerFactory = "kafkaListenerContainerFactory")
    @NewSpan("payment-event")
    public void onMessage(ConsumerRecord<String, String> record, Acknowledgment ack) {
        JsonNode evt;
        try {
            evt = objectMapper.readTree(record.value());
        } catch (JsonProcessingException jpe) {
            log.warn("Unparseable payment event at offset {}: {}", record.offset(), jpe.getMessage());
            ack.acknowledge();
            return;
        }

        String orderId = text(evt, "orderId");
        String status = text(evt, "status");
        if (orderId == null || status == null) {
            log.warn("Malformed payment event at offset {}: {}", record.offset(), record.value());
            ack.acknowledge();
            return;
        }

        try {
            switch (status) {
                case "RESERVED"  -> handleReserved(orderId);
                case "COMPLETED" -> orderService.completeOrder(orderId, "");
                case "CANCELLED" -> orderService.cancelOrder(orderId);
                default          -> log.warn("Unknown payment status {} for order {}", status, orderId);
            }
            ack.acknowledge();
        } catch (Exception e) {
            log.error("Failed to process payment event {}: {}", record.value(), e.getMessage(), e);
            // do NOT ack → triggers retry via DefaultErrorHandler
            throw new RuntimeException("retry", e);
        }
    }

    private void handleReserved(String orderId) {
        Optional<Order> maybe = orderRepository.findById(orderId);
        if (maybe.isEmpty()) {
            log.warn("Order {} not found for RESERVED payment event", orderId);
            return;
        }
        Order order = maybe.get();
        if (order.getStatus() == OrderStatus.PAYMENT_RESERVED) {
            return;  // idempotent
        }
        if (!stateMachine.isValidTransition(order, OrderStatus.PAYMENT_RESERVED)) {
            throw new InvalidOrderStateException(
                "Cannot mark order " + orderId + " as PAYMENT_RESERVED from " + order.getStatus());
        }
        stateMachine.transition(order, OrderStatus.PAYMENT_RESERVED);
        order.setPaymentStatus(PaymentStatus.RESERVED);
        orderRepository.save(order);
    }

    private static String text(JsonNode n, String f) {
        return n.has(f) && !n.get(f).isNull() ? n.get(f).asText() : null;
    }
}
