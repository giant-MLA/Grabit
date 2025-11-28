package com.paymentplatform.controller;

import com.paymentplatform.service.OrderService;

import com.paymentplatform.dto.*;

import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/orders")
public class OrderController {

    private final OrderService orderService;

    public OrderController(OrderService orderService) {
        this.orderService = orderService;
    }

    @PostMapping
    @PreAuthorize("permitAll")
    public ResponseEntity<ApiResponse<OrderResponse>> createOrder(@RequestBody CreateOrderRequest request) {
        OrderResponse orderResponse = orderService.createOrder(request);
        ApiResponse<OrderResponse> apiResponse = ApiResponse.success("Order created successfully", orderResponse);
        return ResponseEntity.ok(apiResponse);
    }

    @PostMapping("/by-product")
    @PreAuthorize("permitAll")
    public ResponseEntity<ApiResponse<OrderResponse>> createOrderByProduct(
            @RequestBody CreateOrderByProductRequest request) {
        OrderResponse orderResponse = orderService.createOrderByProduct(request);
        ApiResponse<OrderResponse> apiResponse = ApiResponse.success("Order created successfully", orderResponse);
        return ResponseEntity.ok(apiResponse);
    }

    @PostMapping("/cart")
    @PreAuthorize("permitAll")
    public ResponseEntity<ApiResponse<OrderResponse>> createOrderFromCart(
            @RequestBody CreateOrderCartRequest request) {
        OrderResponse orderResponse = orderService.createOrderFromCart(request);
        ApiResponse<OrderResponse> apiResponse = ApiResponse.success("Order created successfully", orderResponse);
        return ResponseEntity.ok(apiResponse);
    }

    @PutMapping("/{orderId}/delivery-details")
    public ResponseEntity<ApiResponse<OrderResponse>> updateDeliveryDetails(@PathVariable String orderId,
            @RequestBody UpdateDeliveryDetailsRequest request) {
        OrderResponse orderResponse = orderService.updateDeliveryDetails(orderId, request);
        ApiResponse<OrderResponse> apiResponse = ApiResponse.success("Delivery details updated", orderResponse);
        return ResponseEntity.ok(apiResponse);
    }

    @PostMapping("/{orderId}/confirm")
    public ResponseEntity<ApiResponse<OrderResponse>> confirmOrder(@PathVariable String orderId) {
        OrderResponse orderResponse = orderService.confirmOrder(orderId);
        ApiResponse<OrderResponse> apiResponse = ApiResponse.success("Order confirmed, QR code generation triggered",
                orderResponse);
        return ResponseEntity.ok(apiResponse);
    }

    @PostMapping("/{orderId}/complete")
    public ResponseEntity<ApiResponse<OrderResponse>> completeOrder(@PathVariable String orderId,
            @RequestParam String qrCode) {
        OrderResponse orderResponse = orderService.completeOrder(orderId, qrCode);
        ApiResponse<OrderResponse> apiResponse = ApiResponse.success("Order completed, payment released",
                orderResponse);
        return ResponseEntity.ok(apiResponse);
    }

    @PostMapping("/{orderId}/cancel")
    public ResponseEntity<ApiResponse<OrderResponse>> cancelOrder(@PathVariable String orderId) {
        return ResponseEntity.ok(ApiResponse.success("Order cancelled", orderService.cancelOrder(orderId)));
    }

    @PostMapping("/{orderId}/refund")
    public ResponseEntity<ApiResponse<OrderResponse>> refundOrder(@PathVariable String orderId,
            @RequestParam String refundReason) {
        return ResponseEntity
                .ok(ApiResponse.success("Order refunded", orderService.refundOrder(orderId, refundReason)));
    }

    @GetMapping("/{orderId}")
    public ResponseEntity<ApiResponse<OrderResponse>> getOrder(@PathVariable String orderId) {
        return ResponseEntity.ok(ApiResponse.success("Order retrieved", orderService.getOrder(orderId)));
    }

    @GetMapping
    public PaginatedResponse<OrderResponse> listOrders(
            @RequestParam String userId,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        return orderService.listOrders(userId, page, size);
    }

}
