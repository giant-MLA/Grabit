package com.paymentplatform.domain.model;

/**
 * Lifecycle states for a package delivery, from the sender creating it
 * (CREATED) all the way through to the recipient scanning the QR code
 * (QR_SCANNED). The state machine mirrors the order escrow flow but adds
 * two delivery-specific states: AWAITING_DRIVER and OUT_FOR_DELIVERY.
 *
 * The transition to QR_SCANNED is the terminal "release escrow" trigger —
 * the order-management service publishes a package-event with status
 * QR_SCANNED, the payment-gateway service listens and releases the
 * delivery_cost to the driver wallet (and declared_value to the seller
 * wallet when applicable).
 */
public enum PackageStatus {
    CREATED("Package created, payment reserved"),
    AWAITING_DRIVER("Payment reserved, awaiting a driver to accept"),
    DRIVER_ASSIGNED("Driver assigned to the package"),
    PICKED_UP("Driver picked up the package"),
    IN_TRANSIT("Package is in transit"),
    OUT_FOR_DELIVERY("Out for delivery"),
    DELIVERED("Package delivered, awaiting recipient QR scan"),
    QR_SCANNED("Recipient scanned QR — escrow released to driver and seller"),
    CANCELLED("Package cancelled, escrow refunded"),
    FAILED("Delivery failed");

    private final String description;

    PackageStatus(String description) {
        this.description = description;
    }

    public String getDescription() {
        return description;
    }
}