package com.paymentplatform.repository;

import com.paymentplatform.domain.model.PaymentTransaction;
import org.springframework.data.jpa.repository.JpaRepository;

import java.util.List;

public interface PaymentTransactionRepository extends JpaRepository<PaymentTransaction, String> {

    /**
     * Returns the most recent payment transaction for the order with the
     * supplied status. Used by {@code OrderService.completeOrder} and
     * {@code OrderService.refundOrder} to read the basst_ hold_id off the
     * latest RESERVED row when the dual-write path is enabled.
     */
    List<PaymentTransaction> findByOrderIdAndStatusOrderByCreatedAtDesc(String orderId, String status);

    PaymentTransaction findFirstByOrderIdOrderByCreatedAtDesc(String orderId);
}
