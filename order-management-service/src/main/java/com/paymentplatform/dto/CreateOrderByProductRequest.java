package com.paymentplatform.dto;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@NoArgsConstructor
@AllArgsConstructor
public class CreateOrderByProductRequest {
    private String buyerId;
    private String productId;
    private Integer quantity;
    private String platformId;
    private String contactPhone;
    private String deliveryAddress;
}
