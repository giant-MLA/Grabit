package com.paymentplatform.dto;

import jakarta.validation.constraints.*;

import java.math.BigDecimal;
import java.time.ZonedDateTime;

/**
 * Payload from the dash_ride "send a package" flow. The sender has already
 * obtained a delivery-cost quote from {@code POST /api/delivery/quote} on
 * the payment-gateway-service and supplied the quoted {@link #deliveryCost}
 * so the order-management service can pass it through to escrow.
 *
 * On success the order-management service:
 *   1. Creates a PackageDelivery + Order pair sharing the same UUID
 *   2. Calls payment-gateway to reserve (declaredValue + deliveryCost + fee)
 *   3. Generates a QR code (recipient scans on delivery → escrow release)
 *   4. Publishes a {@code PACKAGE_CREATED} event on Kafka for the
 *      notification-service to ping the sender + recipient + (eventually) driver
 */
public class CreatePackageRequest {

    @NotBlank
    @Size(max = 50)
    private String senderUserId;

    @NotBlank
    @Size(max = 100)
    private String senderName;

    @NotBlank
    @Size(max = 32)
    private String senderPhone;

    @NotBlank
    @Size(max = 500)
    private String pickupAddress;

    @NotBlank
    @Size(max = 100)
    private String pickupCity;

    private String pickupState;

    @NotBlank
    @Size(max = 20)
    private String pickupPostalCode;

    private String pickupCountry = "US";

    private Double pickupLatitude;
    private Double pickupLongitude;

    @NotBlank
    @Size(max = 100)
    private String recipientName;

    @NotBlank
    @Size(max = 32)
    private String recipientPhone;

    private String recipientEmail;

    @NotBlank
    @Size(max = 500)
    private String recipientAddress;

    @NotBlank
    @Size(max = 100)
    private String recipientCity;

    private String recipientState;

    @NotBlank
    @Size(max = 20)
    private String recipientPostalCode;

    private String recipientCountry = "US";

    private Double recipientLatitude;
    private Double recipientLongitude;

    private String recipientNotes;

    @NotBlank
    @Pattern(regexp = "SMALL|MEDIUM|LARGE|EXTRA_LARGE")
    private String size = "MEDIUM";

    @NotBlank
    @Pattern(regexp = "DOCUMENT|FOOD|ELECTRONICS|CLOTHING|FRAGILE|OTHER")
    private String category = "OTHER";

    @NotNull
    @DecimalMin(value = "0.01", message = "Weight must be > 0")
    private BigDecimal weightKg;

    private BigDecimal lengthCm;
    private BigDecimal widthCm;
    private BigDecimal heightCm;

    @NotNull
    @DecimalMin(value = "0.00")
    private BigDecimal declaredValue;

    /** Pre-quoted by payment-gateway's /api/delivery/quote. */
    @NotNull
    @DecimalMin(value = "0.01")
    private BigDecimal deliveryCost;

    @DecimalMin(value = "0.00")
    private BigDecimal transactionFee = BigDecimal.ZERO;

    @NotBlank
    @Size(max = 8)
    private String currencyCode = "TZS";

    private boolean requiresSignature = false;
    private boolean fragile = false;

    @Size(max = 1000)
    private String specialInstructions;

    private ZonedDateTime scheduledPickupAt;

    /** Used as the seller-payout target when declaredValue > 0 (e.g. merchant shipments). */
    private String merchantSellerId;

    // Getters / setters

    public String getSenderUserId() { return senderUserId; }
    public void setSenderUserId(String senderUserId) { this.senderUserId = senderUserId; }

    public String getSenderName() { return senderName; }
    public void setSenderName(String senderName) { this.senderName = senderName; }

    public String getSenderPhone() { return senderPhone; }
    public void setSenderPhone(String senderPhone) { this.senderPhone = senderPhone; }

    public String getPickupAddress() { return pickupAddress; }
    public void setPickupAddress(String pickupAddress) { this.pickupAddress = pickupAddress; }

    public String getPickupCity() { return pickupCity; }
    public void setPickupCity(String pickupCity) { this.pickupCity = pickupCity; }

    public String getPickupState() { return pickupState; }
    public void setPickupState(String pickupState) { this.pickupState = pickupState; }

    public String getPickupPostalCode() { return pickupPostalCode; }
    public void setPickupPostalCode(String pickupPostalCode) { this.pickupPostalCode = pickupPostalCode; }

    public String getPickupCountry() { return pickupCountry; }
    public void setPickupCountry(String pickupCountry) { this.pickupCountry = pickupCountry; }

    public Double getPickupLatitude() { return pickupLatitude; }
    public void setPickupLatitude(Double pickupLatitude) { this.pickupLatitude = pickupLatitude; }

    public Double getPickupLongitude() { return pickupLongitude; }
    public void setPickupLongitude(Double pickupLongitude) { this.pickupLongitude = pickupLongitude; }

    public String getRecipientName() { return recipientName; }
    public void setRecipientName(String recipientName) { this.recipientName = recipientName; }

    public String getRecipientPhone() { return recipientPhone; }
    public void setRecipientPhone(String recipientPhone) { this.recipientPhone = recipientPhone; }

    public String getRecipientEmail() { return recipientEmail; }
    public void setRecipientEmail(String recipientEmail) { this.recipientEmail = recipientEmail; }

    public String getRecipientAddress() { return recipientAddress; }
    public void setRecipientAddress(String recipientAddress) { this.recipientAddress = recipientAddress; }

    public String getRecipientCity() { return recipientCity; }
    public void setRecipientCity(String recipientCity) { this.recipientCity = recipientCity; }

    public String getRecipientState() { return recipientState; }
    public void setRecipientState(String recipientState) { this.recipientState = recipientState; }

    public String getRecipientPostalCode() { return recipientPostalCode; }
    public void setRecipientPostalCode(String recipientPostalCode) { this.recipientPostalCode = recipientPostalCode; }

    public String getRecipientCountry() { return recipientCountry; }
    public void setRecipientCountry(String recipientCountry) { this.recipientCountry = recipientCountry; }

    public Double getRecipientLatitude() { return recipientLatitude; }
    public void setRecipientLatitude(Double recipientLatitude) { this.recipientLatitude = recipientLatitude; }

    public Double getRecipientLongitude() { return recipientLongitude; }
    public void setRecipientLongitude(Double recipientLongitude) { this.recipientLongitude = recipientLongitude; }

    public String getRecipientNotes() { return recipientNotes; }
    public void setRecipientNotes(String recipientNotes) { this.recipientNotes = recipientNotes; }

    public String getSize() { return size; }
    public void setSize(String size) { this.size = size; }

    public String getCategory() { return category; }
    public void setCategory(String category) { this.category = category; }

    public BigDecimal getWeightKg() { return weightKg; }
    public void setWeightKg(BigDecimal weightKg) { this.weightKg = weightKg; }

    public BigDecimal getLengthCm() { return lengthCm; }
    public void setLengthCm(BigDecimal lengthCm) { this.lengthCm = lengthCm; }

    public BigDecimal getWidthCm() { return widthCm; }
    public void setWidthCm(BigDecimal widthCm) { this.widthCm = widthCm; }

    public BigDecimal getHeightCm() { return heightCm; }
    public void setHeightCm(BigDecimal heightCm) { this.heightCm = heightCm; }

    public BigDecimal getDeclaredValue() { return declaredValue; }
    public void setDeclaredValue(BigDecimal declaredValue) { this.declaredValue = declaredValue; }

    public BigDecimal getDeliveryCost() { return deliveryCost; }
    public void setDeliveryCost(BigDecimal deliveryCost) { this.deliveryCost = deliveryCost; }

    public BigDecimal getTransactionFee() { return transactionFee; }
    public void setTransactionFee(BigDecimal transactionFee) { this.transactionFee = transactionFee; }

    public String getCurrencyCode() { return currencyCode; }
    public void setCurrencyCode(String currencyCode) { this.currencyCode = currencyCode; }

    public boolean isRequiresSignature() { return requiresSignature; }
    public void setRequiresSignature(boolean requiresSignature) { this.requiresSignature = requiresSignature; }

    public boolean isFragile() { return fragile; }
    public void setFragile(boolean fragile) { this.fragile = fragile; }

    public String getSpecialInstructions() { return specialInstructions; }
    public void setSpecialInstructions(String specialInstructions) { this.specialInstructions = specialInstructions; }

    public ZonedDateTime getScheduledPickupAt() { return scheduledPickupAt; }
    public void setScheduledPickupAt(ZonedDateTime scheduledPickupAt) { this.scheduledPickupAt = scheduledPickupAt; }

    public String getMerchantSellerId() { return merchantSellerId; }
    public void setMerchantSellerId(String merchantSellerId) { this.merchantSellerId = merchantSellerId; }

    public String getDriverUserId() { return driverUserId; }
    public void setDriverUserId(String driverUserId) { this.driverUserId = driverUserId; }

    private String driverUserId;
}