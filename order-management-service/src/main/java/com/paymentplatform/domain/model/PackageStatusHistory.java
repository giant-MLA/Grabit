package com.paymentplatform.domain.model;

import jakarta.persistence.*;

import java.time.ZonedDateTime;

/**
 * Audit row appended every time a package transitions state. Used by
 * the dash_ride frontend tracking screen to render the package timeline.
 */
@Entity
@Table(name = "package_status_history", schema = "order_management")
public class PackageStatusHistory {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    @Column(name = "package_id", nullable = false)
    private String packageId;

    @Enumerated(EnumType.STRING)
    @Column(name = "previous_status")
    private PackageStatus previousStatus;

    @Enumerated(EnumType.STRING)
    @Column(name = "new_status", nullable = false)
    private PackageStatus newStatus;

    @Column(name = "changed_at", nullable = false)
    private ZonedDateTime changedAt = ZonedDateTime.now();

    @Column(name = "changed_by")
    private String changedBy;

    @Column(name = "reason", length = 500)
    private String reason;

    @Column(name = "latitude")
    private Double latitude;

    @Column(name = "longitude")
    private Double longitude;

    public Long getId() { return id; }
    public void setId(Long id) { this.id = id; }

    public String getPackageId() { return packageId; }
    public void setPackageId(String packageId) { this.packageId = packageId; }

    public PackageStatus getPreviousStatus() { return previousStatus; }
    public void setPreviousStatus(PackageStatus previousStatus) { this.previousStatus = previousStatus; }

    public PackageStatus getNewStatus() { return newStatus; }
    public void setNewStatus(PackageStatus newStatus) { this.newStatus = newStatus; }

    public ZonedDateTime getChangedAt() { return changedAt; }
    public void setChangedAt(ZonedDateTime changedAt) { this.changedAt = changedAt; }

    public String getChangedBy() { return changedBy; }
    public void setChangedBy(String changedBy) { this.changedBy = changedBy; }

    public String getReason() { return reason; }
    public void setReason(String reason) { this.reason = reason; }

    public Double getLatitude() { return latitude; }
    public void setLatitude(Double latitude) { this.latitude = latitude; }

    public Double getLongitude() { return longitude; }
    public void setLongitude(Double longitude) { this.longitude = longitude; }
}