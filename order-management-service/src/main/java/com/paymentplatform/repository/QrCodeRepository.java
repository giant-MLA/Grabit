package com.paymentplatform.repository;

import com.paymentplatform.domain.model.QrCode;

import java.time.ZonedDateTime;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.stereotype.Repository;

@Repository
public interface QrCodeRepository extends JpaRepository<QrCode, Long> {
    QrCode findByOrderId(String orderId);

    @Modifying
    @Query("UPDATE QrCode q SET q.isActive = false WHERE q.expiresAt <= :time AND q.isActive = true")
    int expireQrCodes(ZonedDateTime time);
}