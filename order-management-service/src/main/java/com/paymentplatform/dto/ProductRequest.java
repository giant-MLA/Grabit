package com.paymentplatform.dto;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.math.BigDecimal;

@Data
@NoArgsConstructor
@AllArgsConstructor
public class ProductRequest {
    private String sellerId;
    private String name;
    private String description;
    private BigDecimal price;
    private String currencyCode;
    private String category;
    private Integer stockQuantity;
    private String sku;
    private String imageUrl;
}
