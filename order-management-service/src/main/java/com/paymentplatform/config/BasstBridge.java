package com.paymentplatform.config;

import com.basst.sdk.BasstClient;
import com.basst.sdk.HoldoffClient;
import com.basst.sdk.Models;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Component;

import java.util.List;
import java.util.Map;

/**
 * Optional Spring bean bridging {@link OrderService} and {@link PackageService}
 * to the BASST holdoff primitives via the Java SDK.
 *
 * In Phase 1 (dual-write):
 *   - The local Postgres ledger remains authoritative.
 *   - Every successful local transition that moves money also fires a best-
 *     effort call into BASST. Failures are logged but never block the
 *     local op.
 *
 * The {@code @Autowired(required = false)} pattern means {@code OrderService}
 * and {@code PackageService} can be constructed by tests without a BasstClient
 * in the context: when this bean is null, {@link OrderService} simply
 * skips the dual-write.
 *
 * Phase 2 (gated on 7 days of zero drift) will flip authority, at which
 * point this bean becomes required and the local mirror writes drop out.
 */
@Component
public class BasstBridge {
    private static final Logger log = LoggerFactory.getLogger(BasstBridge.class);

    private final BasstClient basst;

    @Autowired
    public BasstBridge(BasstClient basst) {
        this.basst = basst;
    }

    /**
     * Mirrors an Authorize to {@code /v1/auth/holds}. Returns the hold_id on
     * success, or null on failure.
     */
    public String mirrorAuthorize(String userId, String amount, String currency,
                                  List<Models.Split> splits, String idempotencyKey, Map<String, Object> metadata) {
        try {
            HoldoffClient.AuthorizeRequest req = new HoldoffClient.AuthorizeRequest();
            req.userId = userId;
            req.amount = amount;
            req.currency = currency;
            req.splits = splits;
            req.expiresInSeconds = 7 * 24 * 3600;
            req.idempotencyKey = idempotencyKey;
            req.metadata = metadata;
            Models.Hold hold = basst.holdoff().authorize(req);
            return hold.holdId();
        } catch (Exception e) {
            log.warn("BASST dual-write authorize failed: {}", e.getMessage());
            return null;
        }
    }

    /** Mirrors a Capture to {@code /v1/auth/holds/{id}/capture}. Best-effort. */
    public void mirrorCapture(String holdId, String amount, String idempotencyKey) {
        if (holdId == null || holdId.isEmpty()) return;
        try {
            basst.holdoff().capture(holdId, amount, null, idempotencyKey);
        } catch (Exception e) {
            log.warn("BASST dual-write capture failed: hold={} amount={} err={}", holdId, amount, e.getMessage());
        }
    }

    /** Mirrors a Void to {@code /v1/auth/holds/{id}/void}. Best-effort. */
    public void mirrorVoid(String holdId, String reason, String idempotencyKey) {
        if (holdId == null || holdId.isEmpty()) return;
        try {
            basst.holdoff().voidHold(holdId, reason, idempotencyKey);
        } catch (Exception e) {
            log.warn("BASST dual-write void failed: hold={} err={}", holdId, e.getMessage());
        }
    }
}
