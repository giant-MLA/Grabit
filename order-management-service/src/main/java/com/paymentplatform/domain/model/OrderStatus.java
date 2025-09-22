package com.paymentplatform.domain.model;

public enum OrderStatus {
    CREATED("Order created, awaiting payment"),
    PAYMENT_RESERVED("Payment reserved in escrow"),
    AWAITING_BUYER_CONFIRMATION("Awaiting buyer confirmation of delivery details"),
    CONFIRMED("Order confirmed by buyer"),
    QR_GENERATED("QR code generated for delivery"),
    DELIVERED("Order delivered and payment released"),
    CANCELLED("Order cancelled"),
    DELIVERY_DETAILS_PROVIDED("Delivery details provided"),
    SHIPPED("Order has been shipped"),
    EXPIRED("Order has expired"),
    REFUNDED("Order refunded");
    
    private final String description;
    
    OrderStatus(String description) {
        this.description = description;
    }
    
    public String getDescription() {
        return description;
    }
}