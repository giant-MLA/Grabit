package com.paymentplatform.service;

import com.paymentplatform.domain.model.Order;
import com.paymentplatform.domain.model.OrderStatus;
import com.paymentplatform.domain.exception.InvalidOrderStateException;
import org.springframework.stereotype.Component;

import java.util.EnumMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;

@Component
public class OrderStateMachine {

    private final Map<OrderStatus, Set<OrderStatus>> transitions;

    public OrderStateMachine() {
        transitions = new EnumMap<>(OrderStatus.class);
        transitions.put(OrderStatus.CREATED, Set.of(OrderStatus.PAYMENT_RESERVED, OrderStatus.CANCELLED));
        transitions.put(OrderStatus.PAYMENT_RESERVED, Set.of(OrderStatus.AWAITING_BUYER_CONFIRMATION, OrderStatus.CANCELLED));
        transitions.put(OrderStatus.AWAITING_BUYER_CONFIRMATION, Set.of(OrderStatus.CONFIRMED, OrderStatus.CANCELLED, OrderStatus.EXPIRED));
        transitions.put(OrderStatus.CONFIRMED, Set.of(OrderStatus.QR_GENERATED, OrderStatus.CANCELLED));
        transitions.put(OrderStatus.QR_GENERATED, Set.of(OrderStatus.SHIPPED, OrderStatus.CANCELLED, OrderStatus.EXPIRED));
        transitions.put(OrderStatus.SHIPPED, Set.of(OrderStatus.DELIVERED, OrderStatus.CANCELLED));
        transitions.put(OrderStatus.DELIVERED, Set.of(OrderStatus.REFUNDED));
        transitions.put(OrderStatus.CANCELLED, Set.of());
        transitions.put(OrderStatus.REFUNDED, Set.of());
        transitions.put(OrderStatus.EXPIRED, Set.of());
    }

    public boolean isValidTransition(Order order, OrderStatus nextStatus) {
        return transitions.getOrDefault(order.getStatus(), new HashSet<>()).contains(nextStatus);
    }

    public void transition(Order order, OrderStatus newStatus) {
        if (!isValidTransition(order, newStatus)) {
            throw new InvalidOrderStateException("Invalid transition from " + order.getStatus() + " to " + newStatus);
        }
        order.setStatus(newStatus);
    }
}