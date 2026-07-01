package com.basst.sdk;

import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.time.Duration;
import java.time.Instant;
import java.util.Base64;

/**
 * Verifies X-BASST-Signature signatures on inbound webhooks from BASST.
 * Vendors use this inside their controller that handles BASST callbacks.
 *
 * Wire format:
 *   X-BASST-Signature: t=<unix-seconds>,v1=<hex(hmac_sha256(secret, "t.<body>"))>
 */
public final class WebhookVerifier {
    private final Duration window;

    public WebhookVerifier() { this(Duration.ofMinutes(5)); }

    public WebhookVerifier(Duration window) {
        this.window = window;
    }

    /** Returns null if the signature is valid; otherwise a description of why not. */
    public String verify(String headerValue, byte[] body, String secret) {
        if (secret == null || secret.isEmpty()) return "empty secret";
        if (headerValue == null || headerValue.isEmpty()) return "missing header";
        long now = Instant.now().getEpochSecond();

        Long t = null;
        String v1 = null;
        for (String p : headerValue.split(",")) {
            int eq = p.indexOf('=');
            if (eq < 0) continue;
            String k = p.substring(0, eq).trim();
            String v = p.substring(eq + 1).trim();
            if ("t".equals(k)) {
                try { t = Long.parseLong(v); } catch (NumberFormatException ignored) {}
            } else if ("v1".equals(k) && v1 == null) {
                v1 = v;
            }
        }
        if (t == null || v1 == null) return "missing t/v1";

        long drift = Math.abs(now - t);
        if (drift > window.getSeconds()) return "timestamp outside window: drift=" + drift + "s";

        try {
            Mac mac = Mac.getInstance("HmacSHA256");
            mac.init(new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8), "HmacSHA256"));
            mac.update(Long.toString(t).getBytes(StandardCharsets.UTF_8));
            mac.update((byte) '.');
            mac.update(body);
            String want = toHex(mac.doFinal());
            if (constantTimeEquals(want, v1)) return null;
            return "signature mismatch";
        } catch (Exception e) {
            return "verify error: " + e.getMessage();
        }
    }

    /** Convenience: same as verify but throws on failure. */
    public void verifyOrThrow(String headerValue, byte[] body, String secret) {
        String err = verify(headerValue, body, secret);
        if (err != null) throw new SecurityException("webhook signature rejected: " + err);
    }

    /** The reverse of verify — used by tests + fixtures. */
    public String sign(byte[] body, String secret, Instant t) {
        long ts = t.getEpochSecond();
        String tsStr = Long.toString(ts);
        try {
            Mac mac = Mac.getInstance("HmacSHA256");
            mac.init(new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8), "HmacSHA256"));
            mac.update(tsStr.getBytes(StandardCharsets.UTF_8));
            mac.update((byte) '.');
            mac.update(body);
            return "t=" + tsStr + ",v1=" + toHex(mac.doFinal());
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
    }

    private static String toHex(byte[] b) {
        StringBuilder sb = new StringBuilder(b.length * 2);
        for (byte x : b) {
            int v = x & 0xff;
            if (v < 16) sb.append('0');
            sb.append(Integer.toHexString(v));
        }
        return sb.toString();
    }

    private static boolean constantTimeEquals(String a, String b) {
        if (a == null || b == null) return false;
        byte[] aa = a.getBytes(StandardCharsets.UTF_8);
        byte[] bb = b.getBytes(StandardCharsets.UTF_8);
        return MessageDigest.isEqual(aa, bb);
    }

    // Used by sign helper for base64-alternate encoding cases (none currently, kept for parity).
    @SuppressWarnings("unused")
    private static String b64url(byte[] b) { return Base64.getUrlEncoder().withoutPadding().encodeToString(b); }
}
