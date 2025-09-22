package com.paymentplatform.dto;

import com.paymentplatform.domain.model.*;

import java.math.BigDecimal;
import java.time.ZonedDateTime;
import java.time.ZonedDateTime;

public class OrderResponse {
    private String orderId;
    private String buyerId;
    private String sellerId;
    private String platformId;
    private OrderStatus status;
    private PaymentStatus paymentStatus;
    private String qrCodeData;
    private String statusDescription;
    private BigDecimal amount;
    private BigDecimal transactionFee;
    private BigDecimal totalAmount;
    private String productDetails;
    private DeliveryDetails deliveryDetails;
    private PaymentDetails paymentDetails;
    private ZonedDateTime createdAt;
    private ZonedDateTime updatedAt;
    private ZonedDateTime confirmedAt;
    private ZonedDateTime deliveredAt;
    private ZonedDateTime cancelledAt;
    private boolean hasQrCode;
    

    public OrderResponse() {}

    // Static factory method
    public OrderResponse(String orderId, String buyerId, String sellerId, String platformId,
                         BigDecimal amount, BigDecimal transactionFee, OrderStatus status,
                         PaymentStatus paymentStatus, DeliveryDetails deliveryDetails,
                         String qrCodeData, ZonedDateTime createdAt, ZonedDateTime updatedAt,
                         ZonedDateTime confirmedAt, ZonedDateTime deliveredAt, ZonedDateTime cancelledAt) {
        this.orderId = orderId;
        this.buyerId = buyerId;
        this.sellerId = sellerId;
        this.platformId = platformId;
        this.amount = amount;
        this.transactionFee = transactionFee;
        this.status = status;
        this.paymentStatus = paymentStatus;
        this.deliveryDetails = deliveryDetails;
        this.qrCodeData = qrCodeData;
        this.createdAt = createdAt;
        this.updatedAt = updatedAt;
        this.confirmedAt = confirmedAt;
        this.deliveredAt = deliveredAt;
        this.cancelledAt = cancelledAt;
    }
    // Getters and Setters
    public String getOrderId() { return orderId; }
    public void setOrderId(String orderId) { this.orderId = orderId; }
    
    public String getBuyerId() { return buyerId; }
    public void setBuyerId(String buyerId) { this.buyerId = buyerId; }
    
    public String getSellerId() { return sellerId; }
    public void setSellerId(String sellerId) { this.sellerId = sellerId; }
    
    public String getPlatformId() { return platformId; }
    public void setPlatformId(String platformId) { this.platformId = platformId; }
    
    public OrderStatus getStatus() { return status; }
    public void setStatus(OrderStatus status) { this.status = status; }
    
    public String getStatusDescription() { return statusDescription; }
    public void setStatusDescription(String statusDescription) { this.statusDescription = statusDescription; }
    
    public BigDecimal getAmount() { return amount; }
    public void setAmount(BigDecimal amount) { this.amount = amount; }
    
    public BigDecimal getTransactionFee() { return transactionFee; }
    public void setTransactionFee(BigDecimal transactionFee) { this.transactionFee = transactionFee; }
    
    public BigDecimal getTotalAmount() { return totalAmount; }
    public void setTotalAmount(BigDecimal totalAmount) { this.totalAmount = totalAmount; }
    
    public String getProductDetails() { return productDetails; }
    public void setProductDetails(String productDetails) { this.productDetails = productDetails; }
    
    public DeliveryDetails getDeliveryDetails() { return deliveryDetails; }
    public void setDeliveryDetails(DeliveryDetails deliveryDetails) { this.deliveryDetails = deliveryDetails; }
    
    public PaymentDetails getPaymentDetails() { return paymentDetails; }
    public void setPaymentDetails(PaymentDetails paymentDetails) { this.paymentDetails = paymentDetails; }
    
    public ZonedDateTime getCreatedAt() { return createdAt; }
    public void setCreatedAt(ZonedDateTime createdAt) { this.createdAt = createdAt; }
    
    public ZonedDateTime getUpdatedAt() { return updatedAt; }
    public void setUpdatedAt(ZonedDateTime updatedAt) { this.updatedAt = updatedAt; }
    
    public ZonedDateTime getConfirmedAt() { return confirmedAt; }
    public void setConfirmedAt(ZonedDateTime confirmedAt) { this.confirmedAt = confirmedAt; }
    
    public ZonedDateTime getDeliveredAt() { return deliveredAt; }
    public void setDeliveredAt(ZonedDateTime deliveredAt) { this.deliveredAt = deliveredAt; }
    
    public boolean isHasQrCode() { return hasQrCode; }
    public void setHasQrCode(boolean hasQrCode) { this.hasQrCode = hasQrCode; }

    public PaymentStatus getPaymentStatus() {
        return paymentStatus;
    }

    public void setPaymentStatus(PaymentStatus paymentStatus) {
        this.paymentStatus = paymentStatus;
    }

    public String getQrCodeData() {
        return qrCodeData;
    }

    public void setQrCodeData(String qrCodeData) {
        this.qrCodeData = qrCodeData;
    }

    public ZonedDateTime getCancelledAt() {
        return cancelledAt;
    }

    public void setCancelledAt(ZonedDateTime cancelledAt) {
        this.cancelledAt = cancelledAt;
    }
}