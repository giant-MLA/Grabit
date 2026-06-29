package com.paymentplatform.controller;

import com.paymentplatform.dto.*;
import com.paymentplatform.security.SecurityUtil;
import com.paymentplatform.service.OrderService;

import jakarta.validation.Valid;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.web.bind.annotation.*;

/**
 * REST endpoints for order lifecycle management.
 *
 * <p>Authorisation is enforced inside the service via
 * {@link SecurityUtil#currentUserId()} rather than via SpEL on
 * {@code @PreAuthorize}. The previous expression
 * {@code authentication.principal == #request.buyerId} was unsafe because
 * with an OAuth2 resource server the principal is a {@code Jwt} object,
 * not a String — so the equality silently failed for everyone.</p>
 */
@RestController
@RequestMapping("/api/orders")
public class OrderController {

    private final OrderService orderService;

    public OrderController(OrderService orderService) {
        this.orderService = orderService;
    }

    @PostMapping
    public ResponseEntity<ApiResponse<OrderResponse>> createOrder(
            @Valid @RequestBody CreateOrderRequest request) {
        requireBuyer(request.getBuyerId());
        OrderResponse resp = orderService.createOrder(request);
        return ResponseEntity.ok(ApiResponse.success("Order created successfully", resp));
    }

    @PostMapping("/by-product")
    public ResponseEntity<ApiResponse<OrderResponse>> createOrderByProduct(
            @Valid @RequestBody CreateOrderByProductRequest request) {
        requireBuyer(request.getBuyerId());
        OrderResponse resp = orderService.createOrderByProduct(request);
        return ResponseEntity.ok(ApiResponse.success("Order created successfully", resp));
    }

    @PostMapping("/cart")
    public ResponseEntity<ApiResponse<OrderResponse>> createOrderFromCart(
            @Valid @RequestBody CreateOrderCartRequest request) {
        requireBuyer(request.getBuyerId());
        OrderResponse resp = orderService.createOrderFromCart(request);
        return ResponseEntity.ok(ApiResponse.success("Order created successfully", resp));
    }

    @PutMapping("/{orderId}/delivery-details")
    public ResponseEntity<ApiResponse<OrderResponse>> updateDeliveryDetails(
            @PathVariable String orderId,
            @Valid @RequestBody UpdateDeliveryDetailsRequest request) {
        OrderResponse resp = orderService.updateDeliveryDetails(orderId, request);
        return ResponseEntity.ok(ApiResponse.success("Delivery details updated", resp));
    }

    @PostMapping("/{orderId}/confirm")
    public ResponseEntity<ApiResponse<OrderResponse>> confirmOrder(@PathVariable String orderId) {
        OrderResponse resp = orderService.confirmOrder(orderId);
        return ResponseEntity.ok(ApiResponse.success("Order confirmed, QR code generation triggered", resp));
    }

    @PostMapping("/{orderId}/complete")
    public ResponseEntity<ApiResponse<OrderResponse>> completeOrder(
            @PathVariable String orderId,
            @RequestParam String qrCode) {
        OrderResponse resp = orderService.completeOrder(orderId, qrCode);
        return ResponseEntity.ok(ApiResponse.success("Order completed, payment released", resp));
    }

    @PostMapping("/{orderId}/cancel")
    public ResponseEntity<ApiResponse<OrderResponse>> cancelOrder(@PathVariable String orderId) {
        return ResponseEntity.ok(ApiResponse.success("Order cancelled", orderService.cancelOrder(orderId)));
    }

    @PostMapping("/{orderId}/refund")
    public ResponseEntity<ApiResponse<OrderResponse>> refundOrder(
            @PathVariable String orderId,
            @RequestParam String refundReason) {
        requireAdminOrSeller(orderId);
        return ResponseEntity.ok(ApiResponse.success("Order refunded", orderService.refundOrder(orderId, refundReason)));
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

    private static void requireBuyer(String buyerId) {
        String me = SecurityUtil.currentUserIdOrNull();
        if (me != null && !me.equals(buyerId)) {
            throw new AccessDeniedException("Authenticated user (" + me + ") cannot act on behalf of " + buyerId);
        }
    }

    private void requireAdminOrSeller(String orderId) {
        // OrderService validates the seller id matches the user; we just gate the role here.
        if (!SecurityUtil.hasRole("ADMIN") && !SecurityUtil.hasRole("SELLER")) {
            throw new AccessDeniedException("Only SELLER/ADMIN may refund");
        }
    }
}
