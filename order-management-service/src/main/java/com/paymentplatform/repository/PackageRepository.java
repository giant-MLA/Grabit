package com.paymentplatform.repository;

import com.paymentplatform.domain.model.PackageDelivery;
import com.paymentplatform.domain.model.PackageStatus;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;

@Repository
public interface PackageRepository extends JpaRepository<PackageDelivery, String> {

    Optional<PackageDelivery> findByOrderId(String orderId);

    Optional<PackageDelivery> findByTrackingNumber(String trackingNumber);

    Page<PackageDelivery> findBySenderUserId(String senderUserId, Pageable pageable);

    Page<PackageDelivery> findByDriverUserId(String driverUserId, Pageable pageable);

    List<PackageDelivery> findByStatus(PackageStatus status);

    List<PackageDelivery> findByStatusIn(List<PackageStatus> statuses);
}