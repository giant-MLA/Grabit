package com.paymentplatform.repository;

import com.paymentplatform.domain.model.OrderStatusHistory;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import java.util.List;
import java.util.Optional;

public interface OrderStatusHistoryRepository extends JpaRepository<OrderStatusHistory, Long> {

    /**
     * Find all status history entries for a specific order, ordered by change time
     * descending
     */
    List<OrderStatusHistory> findByOrderIdOrderByChangedAtDesc(String orderId);

    /**
     * Find the most recent status change for an order
     */
    @Query("SELECT h FROM OrderStatusHistory h WHERE h.orderId = :orderId ORDER BY h.changedAt DESC LIMIT 1")
    Optional<OrderStatusHistory> findLatestByOrderId(@Param("orderId") String orderId);

    /**
     * Count status changes for a specific order
     */
    long countByOrderId(String orderId);
}