package com.paymentplatform.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

/**
 * Sent by the recipient (via dash_ride) to confirm they received the
 * package and to trigger escrow release. The QR payload was generated at
 * package creation; verification here re-uses the same validation logic
 * as the order's QR scan to ensure the payload matches what the platform
 * issued (cached QR data + DB row).
 */
public class PackageScanRequest {

    @NotBlank
    @Size(max = 500)
    private String qrPayload;

    /** The recipient's user id (from dash_ride auth context). */
    @NotBlank
    @Size(max = 50)
    private String recipientUserId;

    /** Optional phone to confirm identity; matches the package's recipientPhone. */
    private String confirmationPhone;

    private Double latitude;
    private Double longitude;

    public String getQrPayload() { return qrPayload; }
    public void setQrPayload(String qrPayload) { this.qrPayload = qrPayload; }

    public String getRecipientUserId() { return recipientUserId; }
    public void setRecipientUserId(String recipientUserId) { this.recipientUserId = recipientUserId; }

    public String getConfirmationPhone() { return confirmationPhone; }
    public void setConfirmationPhone(String confirmationPhone) { this.confirmationPhone = confirmationPhone; }

    public Double getLatitude() { return latitude; }
    public void setLatitude(Double latitude) { this.latitude = latitude; }

    public Double getLongitude() { return longitude; }
    public void setLongitude(Double longitude) { this.longitude = longitude; }
}