package com.paymentplatform.service;


import com.paymentplatform.domain.event.OrderEvent;
import org.springframework.cloud.stream.function.StreamBridge;
import org.springframework.stereotype.Component;

@Component
public class EventPublisher {

    private final StreamBridge streamBridge;

    public EventPublisher(StreamBridge streamBridge) {
        this.streamBridge = streamBridge;
    }

    public void publish(OrderEvent event) {
        streamBridge.send("orderEvents-out-0", event);
    }
}