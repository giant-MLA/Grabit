package com.basst.sdk;

/**
 * Typed exception returned by every SDK call that hits BASST.
 *
 * Mirrors the wire envelope {error:{code, message}} plus the HTTP
 * status code. Use {@link #getCode()} for sentinel branching.
 *
 * Example:
 *   try {
 *       client.holdoff().authorize(...);
 *   } catch (BasstError e) {
 *       if ("kyc_cap_exceeded".equals(e.getCode())) { ... }
 *   }
 */
public class BasstError extends RuntimeException {
    private final int statusCode;
    private final String code;

    public BasstError(int statusCode, String code, String message) {
        super(format(statusCode, code, message));
        this.statusCode = statusCode;
        this.code = code;
    }

    public int getStatusCode() { return statusCode; }
    public String getCode()    { return code; }

    private static String format(int statusCode, String code, String message) {
        if (code == null || code.isEmpty()) {
            return "basst: status=" + statusCode + ": " + message;
        }
        return "basst: " + code + ": " + message + " (status=" + statusCode + ")";
    }

    /** Sentinel codes vendors typically branch on. */
    public static final String CODE_INVALID_CREDENTIALS   = "invalid_credentials";
    public static final String CODE_USER_EXISTS           = "user_exists";
    public static final String CODE_ACCOUNT_SUSPENDED     = "account_suspended";
    public static final String CODE_LOCKED_OUT            = "locked_out";
    public static final String CODE_INVALID_OTP           = "invalid_otp";
    public static final String CODE_INVALID_SCOPE         = "invalid_scope";
    public static final String CODE_INSUFFICIENT_FUNDS    = "insufficient_funds";
    public static final String CODE_HOLD_NOT_FOUND        = "hold_not_found";
    public static final String CODE_HOLD_EXPIRED          = "hold_expired";
    public static final String CODE_KYC_CAP_EXCEEDED      = "kyc_cap_exceeded";
    public static final String CODE_IDEMPOTENCY_CONFLICT  = "idempotency_conflict";
    public static final String CODE_RATE_LIMITED          = "rate_limited";
}
