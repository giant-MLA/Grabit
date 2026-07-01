package com.paymentplatform.domain.model;

import jakarta.persistence.*;

import java.math.BigDecimal;
import java.time.ZonedDateTime;

/**
 * A package delivery request — created by the sender via dash_ride (or any
 * client), reserves payment in escrow, then a driver picks it up and
 * delivers it to the recipient. The recipient scans the QR code on the
 * package to release escrow to the driver (delivery_cost) and the seller
 * (declared_value, when applicable).
 *
 * This entity shares the same {@code order_id} as the underlying
 * {@link Order} so the existing escrow, refund, and audit machinery in
 * order-management applies without duplication. The Order's amount is
 * populated with the total (declared_value + delivery_cost + transaction_fee).
 */
@Entity
@Table(name = "packages", schema = "order_management")
public class PackageDelivery {

    @Id
    @Column(name = "package_id")
    private String packageId; // UUID

    /** Same id as the underlying Order so payment-gateway can resolve escrow by orderId. */
    @Column(name = "order_id", nullable = false, unique = true)
    private String orderId;

    @Column(name = "tracking_number", nullable = false, unique = true)
    private String trackingNumber;

    @Column(name = "sender_user_id", nullable = false)
    private String senderUserId;

    @Column(name = "sender_name")
    private String senderName;

    @Column(name = "sender_phone")
    private String senderPhone;

    @Column(name = "pickup_address")
    private String pickupAddress;

    @Column(name = "pickup_city")
    private String pickupCity;

    @Column(name = "pickup_state")
    private String pickupState;

    @Column(name = "pickup_postal_code")
    private String pickupPostalCode;

    @Column(name = "pickup_country")
    private String pickupCountry = "US";

    @Column(name = "pickup_latitude")
    private Double pickupLatitude;

    @Column(name = "pickup_longitude")
    private Double pickupLongitude;

    @Column(name = "recipient_name", nullable = false)
    private String recipientName;

    @Column(name = "recipient_phone", nullable = false)
    private String recipientPhone;

    @Column(name = "recipient_email")
    private String recipientEmail;

    @Column(name = "recipient_address", nullable = false)
    private String recipientAddress;

    @Column(name = "recipient_city")
    private String recipientCity;

    @Column(name = "recipient_state")
    private String recipientState;

    @Column(name = "recipient_postal_code")
    private String recipientPostalCode;

    @Column(name = "recipient_country")
    private String recipientCountry = "US";

    @Column(name = "recipient_latitude")
    private Double recipientLatitude;

    @Column(name = "recipient_longitude")
    private Double recipientLongitude;

    @Column(name = "recipient_notes")
    private String recipientNotes;

    @Enumerated(EnumType.STRING)
    @Column(name = "size", nullable = false)
    private PackageSize size = PackageSize.MEDIUM;

    @Column(name = "category")
    private String category = "OTHER";

    @Column(name = "weight_kg", nullable = false)
    private BigDecimal weightKg;

    @Column(name = "length_cm")
    private BigDecimal lengthCm;

    @Column(name = "width_cm")
    private BigDecimal widthCm;

    @Column(name = "height_cm")
    private BigDecimal heightCm;

    @Column(name = "declared_value", nullable = false)
    private BigDecimal declaredValue = BigDecimal.ZERO;

    @Column(name = "delivery_cost", nullable = false)
    private BigDecimal deliveryCost = BigDecimal.ZERO;

    @Column(name = "transaction_fee")
    private BigDecimal transactionFee = BigDecimal.ZERO;

    @Column(name = "total_amount", nullable = false)
    private BigDecimal totalAmount = BigDecimal.ZERO;

    @Column(name = "currency_code")
    private String currencyCode = "TZS";

    @Column(name = "requires_signature")
    private boolean requiresSignature = false;

    @Column(name = "is_fragile")
    private boolean fragile = false;

    @Column(name = "special_instructions", length = 1000)
    private String specialInstructions;

    @Column(name = "scheduled_pickup_at")
    private ZonedDateTime scheduledPickupAt;

    @Column(name = "driver_user_id")
    private String driverUserId;

    @Column(name = "driver_name")
    private String driverName;

    @Column(name = "driver_phone")
    private String driverPhone;

    @Column(name = "vehicle_plate")
    private String vehiclePlate;

    @Column(name = "driver_latitude")
    private Double driverLatitude;

    @Column(name = "driver_longitude")
    private Double driverLongitude;

    @Column(name = "pickup_eta_minutes")
    private Integer pickupEtaMinutes;

    @Column(name = "delivery_eta_minutes")
    private Integer deliveryEtaMinutes;

    @Enumerated(EnumType.STRING)
    @Column(name = "status", nullable = false)
    private PackageStatus status = PackageStatus.CREATED;

    @Enumerated(EnumType.STRING)
    @Column(name = "payment_status", nullable = false)
    private PaymentStatus paymentStatus = PaymentStatus.PENDING;

    @Column(name = "transaction_id")
    private String transactionId;

    @Column(name = "qr_code_data")
    private String qrCodeData;

    @Column(name = "qr_code_image", columnDefinition = "bytea")
    private byte[] qrCodeImage;

    @Column(name = "qr_code_generated_at")
    private ZonedDateTime qrCodeGeneratedAt;

    @Column(name = "qr_code_expires_at")
    private ZonedDateTime qrCodeExpiresAt;

    @Column(name = "scanned_at")
    private ZonedDateTime scannedAt;

    @Column(name = "scanned_by_user_id")
    private String scannedByUserId;

    @Column(name = "created_at", nullable = false)
    private ZonedDateTime createdAt = ZonedDateTime.now();

    @Column(name = "updated_at")
    private ZonedDateTime updatedAt = ZonedDateTime.now();

    @Column(name = "picked_up_at")
    private ZonedDateTime pickedUpAt;

    @Column(name = "delivered_at")
    private ZonedDateTime deliveredAt;

    @Column(name = "cancelled_at")
    private ZonedDateTime cancelledAt;

    @Version
    @Column(name = "version")
    private Long version = 0L;

    // Getters and setters

    public String getPackageId() { return packageId; }
    public void setPackageId(String packageId) { this.packageId = packageId; }

    public String getOrderId() { return orderId; }
    public void setOrderId(String orderId) { this.orderId = orderId; }

    public String getTrackingNumber() { return trackingNumber; }
    public void setTrackingNumber(String trackingNumber) { this.trackingNumber = trackingNumber; }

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

    public PackageSize getSize() { return size; }
    public void setSize(PackageSize size) { this.size = size; }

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

    public BigDecimal getTotalAmount() { return totalAmount; }
    public void setTotalAmount(BigDecimal totalAmount) { this.totalAmount = totalAmount; }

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

    public String getDriverUserId() { return driverUserId; }
    public void setDriverUserId(String driverUserId) { this.driverUserId = driverUserId; }

    public String getDriverName() { return driverName; }
    public void setDriverName(String driverName) { this.driverName = driverName; }

    public String getDriverPhone() { return driverPhone; }
    public void setDriverPhone(String driverPhone) { this.driverPhone = driverPhone; }

    public String getVehiclePlate() { return vehiclePlate; }
    public void setVehiclePlate(String vehiclePlate) { this.vehiclePlate = vehiclePlate; }

    public Double getDriverLatitude() { return driverLatitude; }
    public void setDriverLatitude(Double driverLatitude) { this.driverLatitude = driverLatitude; }

    public Double getDriverLongitude() { return driverLongitude; }
    public void setDriverLongitude(Double driverLongitude) { this.driverLongitude = driverLongitude; }

    public Integer getPickupEtaMinutes() { return pickupEtaMinutes; }
    public void setPickupEtaMinutes(Integer pickupEtaMinutes) { this.pickupEtaMinutes = pickupEtaMinutes; }

    public Integer getDeliveryEtaMinutes() { return deliveryEtaMinutes; }
    public void setDeliveryEtaMinutes(Integer deliveryEtaMinutes) { this.deliveryEtaMinutes = deliveryEtaMinutes; }

    public PackageStatus getStatus() { return status; }
    public void setStatus(PackageStatus status) { this.status = status; }

    public PaymentStatus getPaymentStatus() { return paymentStatus; }
    public void setPaymentStatus(PaymentStatus paymentStatus) { this.paymentStatus = paymentStatus; }

    public String getTransactionId() { return transactionId; }
    public void setTransactionId(String transactionId) { this.transactionId = transactionId; }

    public String getQrCodeData() { return qrCodeData; }
    public void setQrCodeData(String qrCodeData) { this.qrCodeData = qrCodeData; }

    public byte[] getQrCodeImage() { return qrCodeImage; }
    public void setQrCodeImage(byte[] qrCodeImage) { this.qrCodeImage = qrCodeImage; }

    public ZonedDateTime getQrCodeGeneratedAt() { return qrCodeGeneratedAt; }
    public void setQrCodeGeneratedAt(ZonedDateTime qrCodeGeneratedAt) { this.qrCodeGeneratedAt = qrCodeGeneratedAt; }

    public ZonedDateTime getQrCodeExpiresAt() { return qrCodeExpiresAt; }
    public void setQrCodeExpiresAt(ZonedDateTime qrCodeExpiresAt) { this.qrCodeExpiresAt = qrCodeExpiresAt; }

    public ZonedDateTime getScannedAt() { return scannedAt; }
    public void setScannedAt(ZonedDateTime scannedAt) { this.scannedAt = scannedAt; }

    public String getScannedByUserId() { return scannedByUserId; }
    public void setScannedByUserId(String scannedByUserId) { this.scannedByUserId = scannedByUserId; }

    public ZonedDateTime getCreatedAt() { return createdAt; }
    public void setCreatedAt(ZonedDateTime createdAt) { this.createdAt = createdAt; }

    public ZonedDateTime getUpdatedAt() { return updatedAt; }
    public void setUpdatedAt(ZonedDateTime updatedAt) { this.updatedAt = updatedAt; }

    public ZonedDateTime getPickedUpAt() { return pickedUpAt; }
    public void setPickedUpAt(ZonedDateTime pickedUpAt) { this.pickedUpAt = pickedUpAt; }

    public ZonedDateTime getDeliveredAt() { return deliveredAt; }
    public void setDeliveredAt(ZonedDateTime deliveredAt) { this.deliveredAt = deliveredAt; }

    public ZonedDateTime getCancelledAt() { return cancelledAt; }
    public void setCancelledAt(ZonedDateTime cancelledAt) { this.cancelledAt = cancelledAt; }

    public Long getVersion() { return version; }
    public void setVersion(Long version) { this.version = version; }
}