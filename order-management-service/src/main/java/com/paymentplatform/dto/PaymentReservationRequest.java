package com.paymentplatform.dto;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@NoArgsConstructor
@AllArgsConstructor
public class PaymentReservationRequest {
    private Double amount;
    private Double transactionFee;
    private String orderId;
}
