package com.paymentplatform.repository;

import com.paymentplatform.domain.model.Product;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;

@Repository
public interface ProductRepository extends JpaRepository<Product, String> {

    List<Product> findBySellerId(String sellerId);

    List<Product> findBySellerIdAndIsActive(String sellerId, Boolean isActive);

    List<Product> findByIsActive(Boolean isActive);

    Optional<Product> findByProductIdAndIsActive(String productId, Boolean isActive);

    @Query("SELECT p FROM Product p WHERE LOWER(p.name) LIKE LOWER(CONCAT('%', :searchTerm, '%')) AND p.isActive = true")
    List<Product> searchByName(@Param("searchTerm") String searchTerm);

    @Query("SELECT p FROM Product p WHERE p.category = :category AND p.isActive = true")
    List<Product> findByCategory(@Param("category") String category);

    @Query("SELECT p FROM Product p WHERE p.sellerId = :sellerId AND LOWER(p.name) LIKE LOWER(CONCAT('%', :searchTerm, '%')) AND p.isActive = true")
    List<Product> searchBySellerAndName(@Param("sellerId") String sellerId, @Param("searchTerm") String searchTerm);
}
