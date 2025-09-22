package com.paymentplatform.repository;

import com.paymentplatform.domain.model.DBOrderEvent;
import org.springframework.data.jpa.repository.JpaRepository;

public interface OrderEventRepository extends JpaRepository<DBOrderEvent, Long> {
}