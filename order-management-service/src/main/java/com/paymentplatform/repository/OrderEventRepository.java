package com.paymentplatform.repository;

import org.springframework.data.jpa.repository.JpaRepository;

import com.paymentplatform.domain.event.DBOrderEvent;

public interface OrderEventRepository extends JpaRepository<DBOrderEvent, Long> {
}