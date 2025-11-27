package com.paymentplatform.dto;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.math.BigDecimal;
import java.time.ZonedDateTime;

@Data
@NoArgsConstructor
@AllArgsConstructor
public class ProductResponse {
    private String productId;
    private String sellerId;
    private String name;
    private String description;
    private BigDecimal price;
    private String currencyCode;
    private String category;
    private Integer stockQuantity;
    private String sku;
    private String imageUrl;
    private Boolean isActive;
    private ZonedDateTime createdAt;
    private ZonedDateTime updatedAt;
}
