package com.paymentplatform.dto;

import com.paymentplatform.domain.model.PackageDelivery;
import com.paymentplatform.domain.model.PackageSize;
import com.paymentplatform.domain.model.PackageStatus;
import com.paymentplatform.domain.model.PackageStatusHistory;
import com.paymentplatform.domain.model.PaymentStatus;

import java.math.BigDecimal;
import java.time.ZonedDateTime;
import java.util.Base64;
import java.util.List;
import java.util.stream.Collectors;

/**
 * Wire-format response for the dash_ride "track my package" screen.
 *
 * The {@code qrCodeImageBase64} field is populated when the QR code has
 * been generated and not yet scanned — the driver shows this to the
 * recipient who scans it via dash_ride (which calls
 * {@code POST /api/packages/:id/scan}).
 */
public class PackageResponse {

    private String packageId;
    private String orderId;
    private String trackingNumber;
    private PackageStatus status;
    private PaymentStatus paymentStatus;

    private String senderUserId;
    private String senderName;
    private String senderPhone;
    private String pickupAddress;
    private String pickupCity;
    private String pickupState;
    private String pickupPostalCode;
    private String pickupCountry;
    private Double pickupLatitude;
    private Double pickupLongitude;

    private String recipientName;
    private String recipientPhone;
    private String recipientEmail;
    private String recipientAddress;
    private String recipientCity;
    private String recipientState;
    private String recipientPostalCode;
    private String recipientCountry;
    private Double recipientLatitude;
    private Double recipientLongitude;

    private PackageSize size;
    private String category;
    private BigDecimal weightKg;
    private BigDecimal lengthCm;
    private BigDecimal widthCm;
    private BigDecimal heightCm;
    private BigDecimal declaredValue;
    private BigDecimal deliveryCost;
    private BigDecimal transactionFee;
    private BigDecimal totalAmount;
    private String currencyCode;

    private boolean requiresSignature;
    private boolean fragile;
    private String specialInstructions;

    private String driverUserId;
    private String driverName;
    private String driverPhone;
    private String vehiclePlate;
    private Double driverLatitude;
    private Double driverLongitude;
    private Integer pickupEtaMinutes;
    private Integer deliveryEtaMinutes;

    private String qrCodeData;
    private String qrCodeImageBase64;
    private ZonedDateTime qrCodeGeneratedAt;
    private ZonedDateTime qrCodeExpiresAt;

    private List<StatusEvent> history;

    private ZonedDateTime createdAt;
    private ZonedDateTime updatedAt;
    private ZonedDateTime pickedUpAt;
    private ZonedDateTime deliveredAt;
    private ZonedDateTime scannedAt;
    private ZonedDateTime cancelledAt;

    public static PackageResponse from(PackageDelivery pkg, List<PackageStatusHistory> history) {
        PackageResponse r = new PackageResponse();
        r.packageId = pkg.getPackageId();
        r.orderId = pkg.getOrderId();
        r.trackingNumber = pkg.getTrackingNumber();
        r.status = pkg.getStatus();
        r.paymentStatus = pkg.getPaymentStatus();

        r.senderUserId = pkg.getSenderUserId();
        r.senderName = pkg.getSenderName();
        r.senderPhone = pkg.getSenderPhone();
        r.pickupAddress = pkg.getPickupAddress();
        r.pickupCity = pkg.getPickupCity();
        r.pickupState = pkg.getPickupState();
        r.pickupPostalCode = pkg.getPickupPostalCode();
        r.pickupCountry = pkg.getPickupCountry();
        r.pickupLatitude = pkg.getPickupLatitude();
        r.pickupLongitude = pkg.getPickupLongitude();

        r.recipientName = pkg.getRecipientName();
        r.recipientPhone = pkg.getRecipientPhone();
        r.recipientEmail = pkg.getRecipientEmail();
        r.recipientAddress = pkg.getRecipientAddress();
        r.recipientCity = pkg.getRecipientCity();
        r.recipientState = pkg.getRecipientState();
        r.recipientPostalCode = pkg.getRecipientPostalCode();
        r.recipientCountry = pkg.getRecipientCountry();
        r.recipientLatitude = pkg.getRecipientLatitude();
        r.recipientLongitude = pkg.getRecipientLongitude();

        r.size = pkg.getSize();
        r.category = pkg.getCategory();
        r.weightKg = pkg.getWeightKg();
        r.lengthCm = pkg.getLengthCm();
        r.widthCm = pkg.getWidthCm();
        r.heightCm = pkg.getHeightCm();
        r.declaredValue = pkg.getDeclaredValue();
        r.deliveryCost = pkg.getDeliveryCost();
        r.transactionFee = pkg.getTransactionFee();
        r.totalAmount = pkg.getTotalAmount();
        r.currencyCode = pkg.getCurrencyCode();

        r.requiresSignature = pkg.isRequiresSignature();
        r.fragile = pkg.isFragile();
        r.specialInstructions = pkg.getSpecialInstructions();

        r.driverUserId = pkg.getDriverUserId();
        r.driverName = pkg.getDriverName();
        r.driverPhone = pkg.getDriverPhone();
        r.vehiclePlate = pkg.getVehiclePlate();
        r.driverLatitude = pkg.getDriverLatitude();
        r.driverLongitude = pkg.getDriverLongitude();
        r.pickupEtaMinutes = pkg.getPickupEtaMinutes();
        r.deliveryEtaMinutes = pkg.getDeliveryEtaMinutes();

        r.qrCodeData = pkg.getQrCodeData();
        if (pkg.getQrCodeImage() != null) {
            r.qrCodeImageBase64 = Base64.getEncoder().encodeToString(pkg.getQrCodeImage());
        }
        r.qrCodeGeneratedAt = pkg.getQrCodeGeneratedAt();
        r.qrCodeExpiresAt = pkg.getQrCodeExpiresAt();

        r.history = history == null ? List.of() : history.stream()
                .map(StatusEvent::from)
                .collect(Collectors.toList());

        r.createdAt = pkg.getCreatedAt();
        r.updatedAt = pkg.getUpdatedAt();
        r.pickedUpAt = pkg.getPickedUpAt();
        r.deliveredAt = pkg.getDeliveredAt();
        r.scannedAt = pkg.getScannedAt();
        r.cancelledAt = pkg.getCancelledAt();
        return r;
    }

    public static class StatusEvent {
        private PackageStatus status;
        private ZonedDateTime timestamp;
        private String note;
        private Double latitude;
        private Double longitude;

        public static StatusEvent from(PackageStatusHistory h) {
            StatusEvent e = new StatusEvent();
            e.status = h.getNewStatus();
            e.timestamp = h.getChangedAt();
            e.note = h.getReason();
            e.latitude = h.getLatitude();
            e.longitude = h.getLongitude();
            return e;
        }

        public PackageStatus getStatus() { return status; }
        public ZonedDateTime getTimestamp() { return timestamp; }
        public String getNote() { return note; }
        public Double getLatitude() { return latitude; }
        public Double getLongitude() { return longitude; }
    }

    // Standard getters
    public String getPackageId() { return packageId; }
    public String getOrderId() { return orderId; }
    public String getTrackingNumber() { return trackingNumber; }
    public PackageStatus getStatus() { return status; }
    public PaymentStatus getPaymentStatus() { return paymentStatus; }

    public String getSenderUserId() { return senderUserId; }
    public String getSenderName() { return senderName; }
    public String getSenderPhone() { return senderPhone; }
    public String getPickupAddress() { return pickupAddress; }
    public String getPickupCity() { return pickupCity; }
    public String getPickupState() { return pickupState; }
    public String getPickupPostalCode() { return pickupPostalCode; }
    public String getPickupCountry() { return pickupCountry; }
    public Double getPickupLatitude() { return pickupLatitude; }
    public Double getPickupLongitude() { return pickupLongitude; }

    public String getRecipientName() { return recipientName; }
    public String getRecipientPhone() { return recipientPhone; }
    public String getRecipientEmail() { return recipientEmail; }
    public String getRecipientAddress() { return recipientAddress; }
    public String getRecipientCity() { return recipientCity; }
    public String getRecipientState() { return recipientState; }
    public String getRecipientPostalCode() { return recipientPostalCode; }
    public String getRecipientCountry() { return recipientCountry; }
    public Double getRecipientLatitude() { return recipientLatitude; }
    public Double getRecipientLongitude() { return recipientLongitude; }

    public PackageSize getSize() { return size; }
    public String getCategory() { return category; }
    public BigDecimal getWeightKg() { return weightKg; }
    public BigDecimal getLengthCm() { return lengthCm; }
    public BigDecimal getWidthCm() { return widthCm; }
    public BigDecimal getHeightCm() { return heightCm; }
    public BigDecimal getDeclaredValue() { return declaredValue; }
    public BigDecimal getDeliveryCost() { return deliveryCost; }
    public BigDecimal getTransactionFee() { return transactionFee; }
    public BigDecimal getTotalAmount() { return totalAmount; }
    public String getCurrencyCode() { return currencyCode; }

    public boolean isRequiresSignature() { return requiresSignature; }
    public boolean isFragile() { return fragile; }
    public String getSpecialInstructions() { return specialInstructions; }

    public String getDriverUserId() { return driverUserId; }
    public String getDriverName() { return driverName; }
    public String getDriverPhone() { return driverPhone; }
    public String getVehiclePlate() { return vehiclePlate; }
    public Double getDriverLatitude() { return driverLatitude; }
    public Double getDriverLongitude() { return driverLongitude; }
    public Integer getPickupEtaMinutes() { return pickupEtaMinutes; }
    public Integer getDeliveryEtaMinutes() { return deliveryEtaMinutes; }

    public String getQrCodeData() { return qrCodeData; }
    public String getQrCodeImageBase64() { return qrCodeImageBase64; }
    public ZonedDateTime getQrCodeGeneratedAt() { return qrCodeGeneratedAt; }
    public ZonedDateTime getQrCodeExpiresAt() { return qrCodeExpiresAt; }

    public List<StatusEvent> getHistory() { return history; }

    public ZonedDateTime getCreatedAt() { return createdAt; }
    public ZonedDateTime getUpdatedAt() { return updatedAt; }
    public ZonedDateTime getPickedUpAt() { return pickedUpAt; }
    public ZonedDateTime getDeliveredAt() { return deliveredAt; }
    public ZonedDateTime getScannedAt() { return scannedAt; }
    public ZonedDateTime getCancelledAt() { return cancelledAt; }
}