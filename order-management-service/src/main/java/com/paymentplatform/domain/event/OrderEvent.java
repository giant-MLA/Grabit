package com.paymentplatform.domain.event;


import com.paymentplatform.domain.model.OrderStatus;
import com.fasterxml.jackson.annotation.JsonCreator;
import com.fasterxml.jackson.annotation.JsonProperty;
import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.UUID;

/**
 * Base event class for order-related events in the payment processing system.
 * This event is published to Kafka to notify other services (e.g., Payment Gateway Service for fund reservation/release,
 * QR Code Service for QR generation, Notification Service for WhatsApp alerts).
 * It supports the workflow where buyer initiates an order, funds are withheld in the digital wallet, seller provides delivery details,
 * buyer confirms, QR code is generated and placed on the product, and payment is released after buyer scans the QR code.
 */
public class OrderEvent {

    private final UUID eventId;
    private final String orderId;
    private final String buyerId;
    private final String sellerId;
    private final BigDecimal amount;
    private final BigDecimal transactionCost;
    private final OrderStatus status;
    private final LocalDateTime timestamp;

    /**
     * Constructor for creating an OrderEvent.
     * Used in the OrderService to publish events during state transitions (e.g., INITIATED for fund reservation,
     * CONFIRMED for QR code generation, COMPLETED for payment release to seller).
     */
    @JsonCreator
    public OrderEvent(@JsonProperty("orderId") String orderId,
                      @JsonProperty("status") OrderStatus status,
                      @JsonProperty("amount") BigDecimal totalAmount) {
        this.eventId = UUID.randomUUID();
        this.orderId = orderId;
        this.status = status;
        this.amount = totalAmount; // Total amount (product + transaction cost) for payment withholding/reservation
        this.transactionCost = BigDecimal.ZERO; // Can be extended if needed
        this.buyerId = null; // Populate from Order if available
        this.sellerId = null; // Populate from Order if available
        this.timestamp = LocalDateTime.now();
    }

    // Full constructor for more detailed events (e.g., when buyer/seller IDs are needed for notifications)
    public OrderEvent(String orderId, String buyerId, String sellerId, BigDecimal amount, BigDecimal transactionCost, OrderStatus status) {
        this.eventId = UUID.randomUUID();
        this.orderId = orderId;
        this.buyerId = buyerId;
        this.sellerId = sellerId;
        this.amount = amount;
        this.transactionCost = transactionCost;
        this.status = status;
        this.timestamp = LocalDateTime.now();
    }
public OrderEvent(String orderId,OrderStatus status) {
        this.eventId = UUID.randomUUID();
        this.orderId = orderId;
        this.buyerId = null; //to use when needed
        this.sellerId = null;
        this.amount = BigDecimal.ZERO;
        this.transactionCost = BigDecimal.ZERO;
        this.status = status;
        this.timestamp = LocalDateTime.now();

}
    // Getters
    public UUID getEventId() {
        return eventId;
    }

    public String getOrderId() {
        return orderId;
    }

    public String getBuyerId() {
        return buyerId;
    }

    public String getSellerId() {
        return sellerId;
    }

    public BigDecimal getAmount() {
        return amount;
    }

    public BigDecimal getTransactionCost() {
        return transactionCost;
    }

    public OrderStatus getStatus() {
        return status;
    }

    public LocalDateTime getTimestamp() {
        return timestamp;
    }

    @Override
    public String toString() {
        return "OrderEvent{" +
                "eventId='" + eventId + '\'' +
                ", orderId=" + orderId +
                ", buyerId='" + buyerId + '\'' +
                ", sellerId='" + sellerId + '\'' +
                ", amount=" + amount +
                ", transactionCost=" + transactionCost +
                ", status=" + status +
                ", timestamp=" + timestamp +
                '}';
    }
}