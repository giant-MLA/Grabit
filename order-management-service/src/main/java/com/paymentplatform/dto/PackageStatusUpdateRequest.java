package com.paymentplatform.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;

/**
 * Driver-facing status update. Sent via dash_ride's driver app (or any
 * authenticated client) as the driver picks up, transports, and delivers
 * the package. The order-management service validates the state transition
 * and emits a Kafka event so payment-gateway can track (but does not
 * release escrow until {@code QR_SCANNED}).
 */
public class PackageStatusUpdateRequest {

    @NotBlank
    @Pattern(regexp = "DRIVER_ASSIGNED|PICKED_UP|IN_TRANSIT|OUT_FOR_DELIVERY|DELIVERED|FAILED")
    private String status;

    private String note;

    private Double latitude;
    private Double longitude;

    public String getStatus() { return status; }
    public void setStatus(String status) { this.status = status; }

    public String getNote() { return note; }
    public void setNote(String note) { this.note = note; }

    public Double getLatitude() { return latitude; }
    public void setLatitude(Double latitude) { this.latitude = latitude; }

    public Double getLongitude() { return longitude; }
    public void setLongitude(Double longitude) { this.longitude = longitude; }
}