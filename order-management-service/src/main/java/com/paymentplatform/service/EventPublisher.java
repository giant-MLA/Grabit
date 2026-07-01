package com.paymentplatform.service;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.paymentplatform.config.KafkaConfig;
import com.paymentplatform.domain.event.OrderEvent;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.stereotype.Component;

import java.time.LocalDateTime;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * Publishes order lifecycle events to the {@code order-events} Kafka topic.
 *
 * The old implementation used Spring Cloud Stream's {@code StreamBridge},
 * which was bound to a non-existent binder. This publisher emits via
 * {@link KafkaTemplate}, with optional synchronous blocking (the producer is
 * configured with {@code acks=all} + idempotence for guaranteed delivery).
 */
@Component
public class EventPublisher {

    private static final Logger log = LoggerFactory.getLogger(EventPublisher.class);

    private final KafkaTemplate<String, String> kafka;
    private final ObjectMapper objectMapper;

    public EventPublisher(KafkaTemplate<String, String> kafka, ObjectMapper objectMapper) {
        this.kafka = kafka;
        this.objectMapper = objectMapper;
    }

    public void publish(OrderEvent event) {
        try {
            String payload = objectMapper.writeValueAsString(toMap(event));
            kafka.send(KafkaConfig.ORDER_EVENTS_TOPIC, event.getOrderId(), payload)
                .whenComplete((res, ex) -> {
                    if (ex != null) {
                        log.error("Failed to publish event for order {}: {}", event.getOrderId(), ex.getMessage(), ex);
                    } else {
                        log.debug("Published event for order {}: status={} partition={} offset={}",
                            event.getOrderId(),
                            event.getStatus(),
                            res.getRecordMetadata().partition(),
                            res.getRecordMetadata().offset());
                    }
                });
        } catch (JsonProcessingException e) {
            log.error("Could not serialise OrderEvent for order {}", event.getOrderId(), e);
        }
    }

    /**
     * Publishes a raw event payload (used by package-delivery events that
     * carry delivery-specific fields the base {@link OrderEvent} doesn't
     * model, e.g. driver id, recipient phone, tracking number). The Kafka
     * topic is the same {@code order-events} so existing consumers
     * (payment-gateway, notification) keep working.
     */
    public void publishRaw(String key, Map<String, Object> payload) {
        try {
            String json = objectMapper.writeValueAsString(payload);
            kafka.send(KafkaConfig.ORDER_EVENTS_TOPIC, key, json)
                .whenComplete((res, ex) -> {
                    if (ex != null) {
                        log.error("Failed to publish raw event for key {}: {}", key, ex.getMessage(), ex);
                    } else {
                        log.debug("Published raw event key={} partition={} offset={}",
                            key, res.getRecordMetadata().partition(), res.getRecordMetadata().offset());
                    }
                });
        } catch (JsonProcessingException e) {
            log.error("Could not serialise raw event for key {}", key, e);
        }
    }

    private Map<String, Object> toMap(OrderEvent e) {
        Map<String, Object> m = new LinkedHashMap<>();
        m.put("eventId", e.getEventId().toString());
        m.put("orderId", e.getOrderId());
        m.put("buyerId", e.getBuyerId());
        m.put("sellerId", e.getSellerId());
        m.put("amount", e.getAmount());
        m.put("transactionCost", e.getTransactionCost());
        m.put("status", e.getStatus().name());
        m.put("timestamp", LocalDateTime.now().toString());
        return m;
    }
}
