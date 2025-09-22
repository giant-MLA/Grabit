package com.paymentplatform.repository;


import com.paymentplatform.domain.model.OrderNotification;
import org.springframework.data.jpa.repository.JpaRepository;

public interface OrderNotificationRepository extends JpaRepository<OrderNotification, Long> {
}
