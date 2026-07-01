package com.basst.sdk;

import java.io.IOException;
import java.net.http.HttpResponse;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Objects;

/**
 * /v1/auth/holds/* SDK. The canonical escrow primitive. Every call
 * here uses a server-to-server client_credentials token (scoped to
 * hold:write); vendors never spend user-context tokens for money
 * movement.
 *
 * Idempotency-Key is REQUIRED on every state-changing call.
 */
public final class HoldoffClient {
    private final BasstClient client;

    HoldoffClient(BasstClient client) { this.client = client; }

    public static final class AuthorizeRequest {
        public String userId;
        public String amount;
        public String currency;
        public List<Models.Split> splits;
        public int expiresInSeconds;
        public Map<String, Object> metadata;
        public String idempotencyKey;
    }

    public Models.Hold authorize(AuthorizeRequest req) throws IOException, InterruptedException {
        if (req.idempotencyKey == null || req.idempotencyKey.isEmpty()) {
            throw new IllegalArgumentException("Idempotency-Key required for Authorize");
        }
        String bearer = client.oauth().tokenForClientCredentials();
        Map<String, Object> body = new HashMap<>();
        body.put("user_id", req.userId);
        body.put("amount", req.amount);
        body.put("currency", req.currency);
        body.put("splits", req.splits);
        body.put("expires_in_seconds", req.expiresInSeconds);
        body.put("metadata", req.metadata);
        HttpResponse<String> resp = client.send("POST", "/v1/auth/holds", bearer, req.idempotencyKey, body);
        client.raiseIfError(resp);
        return Json.decodeData(resp.body(), Models.Hold.class);
    }

    public Models.Hold get(String bearer, String holdId) throws IOException, InterruptedException {
        HttpResponse<String> resp = client.send("GET", "/v1/auth/holds/" + holdId, bearer, null, null);
        client.raiseIfError(resp);
        return Json.decodeData(resp.body(), Models.Hold.class);
    }

    /** amount == null means full capture. overrides == null means scale from splits JSON. */
    public Models.Hold capture(String holdId, String amount, List<Models.Split> overrides, String idempotencyKey)
            throws IOException, InterruptedException {
        if (idempotencyKey == null || idempotencyKey.isEmpty()) {
            throw new IllegalArgumentException("Idempotency-Key required for Capture");
        }
        String bearer = client.oauth().tokenForClientCredentials();
        Map<String, Object> body = new HashMap<>();
        if (amount != null && !amount.isEmpty()) body.put("amount", amount);
        if (overrides != null && !overrides.isEmpty()) body.put("splits", overrides);
        HttpResponse<String> resp = client.send("POST", "/v1/auth/holds/" + holdId + "/capture", bearer, idempotencyKey, body);
        client.raiseIfError(resp);
        return Json.decodeData(resp.body(), Models.Hold.class);
    }

    public Models.Hold voidHold(String holdId, String reason, String idempotencyKey)
            throws IOException, InterruptedException {
        if (idempotencyKey == null || idempotencyKey.isEmpty()) {
            throw new IllegalArgumentException("Idempotency-Key required for Void");
        }
        String bearer = client.oauth().tokenForClientCredentials();
        Map<String, Object> body = new HashMap<>();
        body.put("reason", Objects.toString(reason, ""));
        HttpResponse<String> resp = client.send("POST", "/v1/auth/holds/" + holdId + "/void", bearer, idempotencyKey, body);
        client.raiseIfError(resp);
        return Json.decodeData(resp.body(), Models.Hold.class);
    }

    public Models.Hold extend(String holdId, int addSeconds) throws IOException, InterruptedException {
        String bearer = client.oauth().tokenForClientCredentials();
        Map<String, Object> body = new HashMap<>();
        body.put("expires_in_seconds", addSeconds);
        HttpResponse<String> resp = client.send("PATCH", "/v1/auth/holds/" + holdId + "/extend", bearer, null, body);
        client.raiseIfError(resp);
        return Json.decodeData(resp.body(), Models.Hold.class);
    }
}

record ImportTest() {} // suppress "empty package" hint in IDE
