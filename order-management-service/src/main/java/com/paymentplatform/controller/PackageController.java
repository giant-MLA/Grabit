package com.paymentplatform.controller;

import com.paymentplatform.domain.exception.OrderNotFoundException;
import com.paymentplatform.dto.*;
import com.paymentplatform.security.SecurityUtil;
import com.paymentplatform.service.PackageService;

import jakarta.validation.Valid;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.web.bind.annotation.*;

import java.util.List;

/**
 * REST endpoints for the dash_ride "Send a Package" feature.
 *
 * <pre>
 *   POST   /api/packages                       — sender creates a package (reserves escrow)
 *   GET    /api/packages/{id}                  — sender/driver/admin tracking
 *   GET    /api/packages/tracking/{tracking}   — public tracking by tracking number
 *   GET    /api/packages?role=sender           — list sender's packages
 *   GET    /api/packages?role=driver           — list driver's packages
 *   POST   /api/packages/{id}/assign-driver    — driver claims the package
 *   POST   /api/packages/{id}/status           — driver updates status
 *   POST   /api/packages/{id}/scan             — recipient QR scan → escrow release
 *   POST   /api/packages/{id}/cancel           — sender cancels (refund if not delivered)
 * </pre>
 *
 * Auth is enforced via {@link SecurityUtil} — only the package's sender,
 * driver, or ADMIN may view/update; the QR scan endpoint is callable by the
 * recipient (proxied through dash_ride which authenticates on their behalf).
 */
@RestController
@RequestMapping("/api/packages")
public class PackageController {

    private final PackageService packageService;

    public PackageController(PackageService packageService) {
        this.packageService = packageService;
    }

    @PostMapping
    public ResponseEntity<ApiResponse<PackageResponse>> createPackage(
            @Valid @RequestBody CreatePackageRequest request) {
        requireSender(request.getSenderUserId());
        PackageResponse resp = packageService.createPackage(request);
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success("Package created, payment reserved", resp));
    }

    @GetMapping("/{packageId}")
    public ResponseEntity<ApiResponse<PackageResponse>> getPackage(@PathVariable String packageId) {
        return ResponseEntity.ok(ApiResponse.success("Package retrieved",
                packageService.getPackage(packageId)));
    }

    @GetMapping("/tracking/{trackingNumber}")
    public ResponseEntity<ApiResponse<PackageResponse>> getByTrackingNumber(
            @PathVariable String trackingNumber) {
        return ResponseEntity.ok(ApiResponse.success("Package retrieved",
                packageService.getByTrackingNumber(trackingNumber)));
    }

    @GetMapping
    public ResponseEntity<ApiResponse<List<PackageResponse>>> listPackages(
            @RequestParam(defaultValue = "sender") String role,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size) {
        String me = SecurityUtil.currentUserIdOrNull();
        if (me == null) {
            throw new AccessDeniedException("Authentication required");
        }
        List<PackageResponse> result = switch (role.toLowerCase()) {
            case "driver" -> packageService.listForDriver(me, page, size);
            default -> packageService.listForSender(me, page, size);
        };
        return ResponseEntity.ok(ApiResponse.success("Packages listed", result));
    }

    @PostMapping("/{packageId}/assign-driver")
    public ResponseEntity<ApiResponse<PackageResponse>> assignDriver(
            @PathVariable String packageId,
            @RequestBody AssignDriverRequest request) {
        if (request == null || request.driverUserId == null || request.driverUserId.isBlank()) {
            // Default: the authenticated caller is the driver.
            request = new AssignDriverRequest();
            request.driverUserId = SecurityUtil.currentUserIdOrNull();
        }
        if (request.driverUserId == null) {
            throw new AccessDeniedException("Driver authentication required");
        }
        PackageResponse resp = packageService.assignDriver(packageId,
                request.driverUserId, request.driverName, request.driverPhone, request.vehiclePlate);
        return ResponseEntity.ok(ApiResponse.success("Driver assigned", resp));
    }

    @PostMapping("/{packageId}/status")
    public ResponseEntity<ApiResponse<PackageResponse>> updateStatus(
            @PathVariable String packageId,
            @Valid @RequestBody PackageStatusUpdateRequest request) {
        String me = SecurityUtil.currentUserIdOrNull();
        if (me == null) {
            throw new AccessDeniedException("Driver authentication required");
        }
        PackageResponse resp = packageService.updateStatus(packageId, request, me);
        return ResponseEntity.ok(ApiResponse.success("Package status updated", resp));
    }

    @PostMapping("/{packageId}/scan")
    public ResponseEntity<ApiResponse<PackageResponse>> scanDelivery(
            @PathVariable String packageId,
            @Valid @RequestBody PackageScanRequest request) {
        PackageResponse resp = packageService.scanDelivery(packageId, request);
        return ResponseEntity.ok(ApiResponse.success("Package scanned, escrow released", resp));
    }

    @PostMapping("/{packageId}/cancel")
    public ResponseEntity<ApiResponse<PackageResponse>> cancel(
            @PathVariable String packageId,
            @RequestBody(required = false) CancelPackageRequest request) {
        String me = SecurityUtil.currentUserIdOrNull();
        if (me == null) {
            throw new AccessDeniedException("Authentication required");
        }
        String reason = request == null ? "Cancelled by user" : request.reason;
        PackageResponse resp = packageService.cancel(packageId, reason, me);
        return ResponseEntity.ok(ApiResponse.success("Package cancelled", resp));
    }

    private static void requireSender(String senderUserId) {
        String me = SecurityUtil.currentUserIdOrNull();
        if (me != null && !me.equals(senderUserId) && !SecurityUtil.hasRole("ADMIN")) {
            throw new AccessDeniedException("Authenticated user cannot act as sender " + senderUserId);
        }
    }

    public static class AssignDriverRequest {
        public String driverUserId;
        public String driverName;
        public String driverPhone;
        public String vehiclePlate;
    }

    public static class CancelPackageRequest {
        public String reason;
    }
}