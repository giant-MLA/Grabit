package com.paymentplatform.service;

import com.paymentplatform.domain.exception.InvalidOrderStateException;
import com.paymentplatform.domain.model.Order;
import com.paymentplatform.domain.model.OrderStatus;
import org.junit.jupiter.api.Test;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

class OrderStateMachineTest {

    private final OrderStateMachine sm = new OrderStateMachine();

    @Test
    void happyPath_fullOrder() {
        Order o = new Order();
        o.setStatus(OrderStatus.CREATED);
        sm.transition(o, OrderStatus.PAYMENT_RESERVED);
        assertThat(o.getStatus()).isEqualTo(OrderStatus.PAYMENT_RESERVED);
        sm.transition(o, OrderStatus.AWAITING_BUYER_CONFIRMATION);
        sm.transition(o, OrderStatus.CONFIRMED);
        sm.transition(o, OrderStatus.QR_GENERATED);
        sm.transition(o, OrderStatus.SHIPPED);
        sm.transition(o, OrderStatus.DELIVERED);
        sm.transition(o, OrderStatus.REFUNDED);
        assertThat(o.getStatus()).isEqualTo(OrderStatus.REFUNDED);
    }

    @Test
    void cannotShipUnshippedOrder() {
        Order o = new Order();
        o.setStatus(OrderStatus.CREATED);
        assertThatThrownBy(() -> sm.transition(o, OrderStatus.SHIPPED))
            .isInstanceOf(InvalidOrderStateException.class);
    }

    @Test
    void cancelledIsTerminal() {
        Order o = new Order();
        o.setStatus(OrderStatus.CREATED);
        sm.transition(o, OrderStatus.CANCELLED);
        assertThat(o.getStatus()).isEqualTo(OrderStatus.CANCELLED);
        assertThatThrownBy(() -> sm.transition(o, OrderStatus.PAYMENT_RESERVED))
            .isInstanceOf(InvalidOrderStateException.class);
    }
}
