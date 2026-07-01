package com.paymentplatform.repository;

import com.paymentplatform.domain.model.PackageStatusHistory;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface PackageStatusHistoryRepository extends JpaRepository<PackageStatusHistory, Long> {

    List<PackageStatusHistory> findByPackageIdOrderByChangedAtDesc(String packageId);
}