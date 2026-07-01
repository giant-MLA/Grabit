package com.paymentplatform.dto;

public class PaymentReservationRequest {
    private Double amount;
    private Double transactionFee;
    private String orderId;

    public PaymentReservationRequest() {}

    public PaymentReservationRequest(Double amount, Double transactionFee, String orderId) {
        this.amount = amount;
        this.transactionFee = transactionFee;
        this.orderId = orderId;
    }

    public Double getAmount() { return amount; }
    public void setAmount(Double amount) { this.amount = amount; }

    public Double getTransactionFee() { return transactionFee; }
    public void setTransactionFee(Double transactionFee) { this.transactionFee = transactionFee; }

    public String getOrderId() { return orderId; }
    public void setOrderId(String orderId) { this.orderId = orderId; }
}
