package com.paymentplatform.repository;

import com.paymentplatform.domain.model.Order;
import com.paymentplatform.domain.model.OrderStatus;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;


@Repository
public interface OrderRepository extends JpaRepository<Order, String> {
    
    // Find orders by buyer
    Page<Order> findByBuyerIdOrderByCreatedAtDesc(String buyerId, Pageable pageable);
    
    // Find orders by seller
    Page<Order> findBySellerIdOrderByCreatedAtDesc(String sellerId, Pageable pageable);
    
    // Find orders by platform
    Page<Order> findByPlatformIdOrderByCreatedAtDesc(String platformId, Pageable pageable);
    
    // Find orders by status
    List<Order> findByStatus(OrderStatus status);
    
    // Find orders by buyer and status
    List<Order> findByBuyerIdAndStatus(String buyerId, OrderStatus status);
    
    // Find orders by seller and status
    List<Order> findBySellerIdAndStatus(String sellerId, OrderStatus status);
    
    // Find expired orders (for cleanup)
    @Query("SELECT o FROM Order o WHERE o.status = :status AND o.createdAt < :cutoffTime")
    List<Order> findExpiredOrders(@Param("status") OrderStatus status, 
                                 @Param("cutoffTime") LocalDateTime cutoffTime);
    
    // Count orders by status
    long countByStatus(OrderStatus status);
    
    // Find orders requiring QR generation
    @Query("SELECT o FROM Order o WHERE o.status = 'CONFIRMED' AND o.qrCodeData IS NULL")
    List<Order> findOrdersRequiringQRGeneration();
    
    // Check if buyer has pending orders
    boolean existsByBuyerIdAndStatusIn(String buyerId, List<OrderStatus> statuses);
    
    // Find orders by QR code data
    Optional<Order> findByQrCodeData(String qrCodeData);

    Page<Order> findByBuyerIdOrSellerId(String buyerId,String sellerId, Pageable pageable);
}