package com.basst.sdk;

import com.fasterxml.jackson.annotation.JsonProperty;

import java.time.Instant;
import java.util.List;

/**
 * Wire-shape models. All field names match the BASST JSON envelope
 * exactly so Jackson can deserialise without custom mapping.
 *
 * Kept as nested records inside Models to avoid package clutter. Each
 * model also has a static factory for the wire shape.
 */
public final class Models {
    private Models() {}

    /** /v1/auth/holds wire shape. */
    public record Hold(
        @JsonProperty("hold_id")         String holdId,
        @JsonProperty("user_id")         String userId,
        @JsonProperty("vendor_client_id") String vendorClientId,
        @JsonProperty("amount")          String amount,
        @JsonProperty("captured_amount") String capturedAmount,
        @JsonProperty("currency")        String currency,
        @JsonProperty("status")          String status,
        @JsonProperty("splits")          List<Split> splits,
        @JsonProperty("expires_at")      Instant expiresAt,
        @JsonProperty("authorized_at")   Instant authorizedAt,
        @JsonProperty("captured_at")     Instant capturedAt,
        @JsonProperty("voided_at")       Instant voidedAt,
        @JsonProperty("metadata")        Object metadata
    ) {}

    /** One leg of an Authorize/Capture. */
    public record Split(
        @JsonProperty("recipient_user_id") String recipientUserId,
        @JsonProperty("amount")           String amount,
        @JsonProperty("role")             String role,
        @JsonProperty("memo")             String memo
    ) {}

    /** /v1/wallet/accounts wire shape. */
    public record Account(
        @JsonProperty("id")       String id,
        @JsonProperty("user_id")  String userId,
        @JsonProperty("currency") String currency,
        @JsonProperty("balance")  String balance,
        @JsonProperty("reserved") String reserved,
        @JsonProperty("status")   String status,
        @JsonProperty("version")  Long version
    ) {}

    /** /v1/wallet/statements wire shape. */
    public record StatementRow(
        @JsonProperty("id")                  long id,
        @JsonProperty("hold_id")             String holdId,
        @JsonProperty("transfer_id")         String transferId,
        @JsonProperty("direction")           String direction,
        @JsonProperty("amount")              String amount,
        @JsonProperty("currency")            String currency,
        @JsonProperty("kind")                String kind,
        @JsonProperty("counterparty_user_id") String counterpartyUserId,
        @JsonProperty("balance_after")       String balanceAfter,
        @JsonProperty("reserved_after")      String reservedAfter,
        @JsonProperty("created_at")          String createdAt
    ) {}

    /** /oidc/token wire shape. */
    public record AccessToken(
        @JsonProperty("access_token")  String accessToken,
        @JsonProperty("refresh_token") String refreshToken,
        @JsonProperty("id_token")      String idToken,
        @JsonProperty("token_type")    String tokenType,
        @JsonProperty("expires_in")    int expiresIn,
        @JsonProperty("scope")         String scope
    ) {}

    /** /oidc/userinfo wire shape. */
    public record UserInfo(
        @JsonProperty("sub")            String sub,
        @JsonProperty("email")          String email,
        @JsonProperty("email_verified") Boolean emailVerified,
        @JsonProperty("phone_number")   String phoneNumber,
        @JsonProperty("phone_verified") Boolean phoneVerified,
        @JsonProperty("name")           String name,
        @JsonProperty("basst_tier")     String basstTier
    ) {}

    /** API surface envelope: {data: ..., error: {code, message}}. */
    public record Envelope<T>(
        @JsonProperty("data")  T data,
        @JsonProperty("error") WireError error
    ) {}

    public record WireError(
        @JsonProperty("code")    String code,
        @JsonProperty("message") String message
    ) {}
}
