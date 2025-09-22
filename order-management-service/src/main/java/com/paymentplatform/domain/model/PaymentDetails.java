package com.paymentplatform.domain.model;

import jakarta.persistence.Column;
import jakarta.persistence.Embeddable;
import java.util.UUID;

import java.time.LocalDateTime;

@Embeddable
public class PaymentDetails {
    
    @Column(name = "transaction_id", length = 100)
    private UUID transactionId;
    
    @Column(name = "payment_status", length = 20)
    private String paymentStatus;
    
    @Column(name = "payment_method", length = 50)
    private String paymentMethod;
    
    @Column(name = "escrow_released_at")
    private LocalDateTime escrowReleasedAt;
    
    // Constructors
    public PaymentDetails() {}
    
    public PaymentDetails(UUID transactionId, String paymentStatus) {
        this.transactionId = transactionId;
        this.paymentStatus = paymentStatus;
    }
    
    // Getters and Setters
    public UUID getTransactionId() { return transactionId; }
    public void setTransactionId(UUID transactionId) { this.transactionId = transactionId; }
    
    public String getPaymentStatus() { return paymentStatus; }
    public void setPaymentStatus(String paymentStatus) { this.paymentStatus = paymentStatus; }
    
    public String getPaymentMethod() { return paymentMethod; }
    public void setPaymentMethod(String paymentMethod) { this.paymentMethod = paymentMethod; }
    
    public LocalDateTime getEscrowReleasedAt() { return escrowReleasedAt; }
    public void setEscrowReleasedAt(LocalDateTime escrowReleasedAt) { 
        this.escrowReleasedAt = escrowReleasedAt; 
    }
}