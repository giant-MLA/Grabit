package com.paymentplatform.dto;

public class PaymentReservationResponse {
    private String message;
    private String orderId;
    private String qrCode;

    public PaymentReservationResponse() {}

    public PaymentReservationResponse(String message, String orderId, String qrCode) {
        this.message = message;
        this.orderId = orderId;
        this.qrCode = qrCode;
    }

    public String getMessage() { return message; }
    public void setMessage(String message) { this.message = message; }

    public String getOrderId() { return orderId; }
    public void setOrderId(String orderId) { this.orderId = orderId; }

    public String getQrCode() { return qrCode; }
    public void setQrCode(String qrCode) { this.qrCode = qrCode; }
}
