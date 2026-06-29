package com.paymentplatform.controller;

import com.paymentplatform.dto.ApiResponse;
import com.paymentplatform.security.JwtIssuer;
import jakarta.validation.constraints.NotBlank;
import org.springframework.context.annotation.Profile;
import org.springframework.web.bind.annotation.*;

/**
 * Development-only token mint for the {@code dev}/{@code test} profiles.
 *
 * <pre>
 *   curl -X POST http://localhost:8085/auth/dev-token \
 *        -H "Content-Type: application/json" \
 *        -d '{"userId":"buyer1"}'
 * </pre>
 *
 * Production deployments should replace this with a proper IdP (Keycloak,
 * Auth0, etc.) issuing JWTs consumed by the {@code oauth2ResourceServer}
 * filter chain wired in {@link com.paymentplatform.config.SecurityConfig}.
 */
@RestController
@RequestMapping("/auth")
@Profile("dev | test")
public class AuthController {

    private final JwtIssuer issuer;

    public AuthController(JwtIssuer issuer) {
        this.issuer = issuer;
    }

    public record DevTokenRequest(@NotBlank String userId) {}
    public record DevTokenResponse(String token, String userId, long expiresInSeconds) {}

    @PostMapping("/dev-token")
    public ApiResponse<DevTokenResponse> mint(@RequestBody DevTokenRequest req) {
        long ttl = 3_600L;
        String token = issuer.issueForUserId(req.userId(), ttl);
        return ApiResponse.success("dev token issued", new DevTokenResponse(token, req.userId(), ttl));
    }
}
