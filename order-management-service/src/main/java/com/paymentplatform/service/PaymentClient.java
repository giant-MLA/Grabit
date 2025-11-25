package com.paymentplatform.service;

import com.paymentplatform.dto.PaymentReservationRequest;
import com.paymentplatform.dto.PaymentReservationResponse;
import org.springframework.cloud.openfeign.FeignClient;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;

@FeignClient(name = "payment-gateway-service", url = "${payment.gateway.url:http://payment-gateway-service:8080}")
public interface PaymentClient {

    @PostMapping("/wallets/{userId}/reserve")
    PaymentReservationResponse reservePayment(
            @PathVariable("userId") String userId,
            @RequestBody PaymentReservationRequest request);
}
