package com.paymentplatform.domain.model;

/**
 * Size bucket for a package, used by the payment-gateway-service's
 * delivery-cost calculator to apply weight + size fees.
 */
public enum PackageSize {
    SMALL,
    MEDIUM,
    LARGE,
    EXTRA_LARGE
}