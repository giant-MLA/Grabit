package com.basst.sdk;

import java.io.IOException;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.util.Base64;
import java.util.Map;
import java.util.concurrent.locks.ReentrantLock;

/**
 * OAuth2 / OIDC client. Implements:
 *
 *   - client_credentials grant    — server-to-server (Holdoff, Wallet.TopUp, etc.)
 *   - authorization_code + PKCE  — used by vendor mobile / web client
 *   - refresh_token grant
 *
 * The client_credentials token is cached in-memory and refreshed
 * 30 s before its declared expiry.
 */
public final class OAuthClient {
    private final BasstClient client;

    private final ReentrantLock mu = new ReentrantLock();
    private volatile String cachedToken;
    private volatile Instant cachedExpiry = Instant.EPOCH;

    OAuthClient(BasstClient client) { this.client = client; }

    /** Returns a (cached) client_credentials access token, refreshing on expiry. */
    public String tokenForClientCredentials() throws IOException, InterruptedException {
        tokenForClientCredentials(java.util.List.of());
        return cachedToken;
    }

    /** Overload: refresh with custom scopes. */
    public synchronized String tokenForClientCredentials(java.util.List<String> overrides) throws IOException, InterruptedException {
        mu.lock();
        try {
            if (cachedToken != null && Instant.now().isBefore(cachedExpiry.minusSeconds(30))) {
                return cachedToken;
            }
        } finally {
            mu.unlock();
        }

        var pair = client.credentials();
        if (pair == null || pair.clientId() == null || pair.clientId().isEmpty()) {
            throw new IllegalStateException("client credentials not configured");
        }

        java.util.List<String> scopes = overrides.isEmpty() ? client.config().scopes() : overrides;
        String body = "grant_type=client_credentials&scope=" + join(scopes);
        HttpRequest req = HttpRequest.newBuilder()
                .uri(URI.create(client.config().baseUrl() + "/oidc/token"))
                .timeout(java.time.Duration.ofSeconds(30))
                .header("Content-Type", "application/x-www-form-urlencoded")
                .header("Accept", "application/json")
                .header("Authorization", basicAuth(pair.clientId(), pair.clientSecret()))
                .POST(HttpRequest.BodyPublishers.ofString(body))
                .build();

        HttpResponse<String> resp = client.config().httpClient().send(req, HttpResponse.BodyHandlers.ofString());
        client.raiseIfError(resp);

        mu.lock();
        try {
            var tok = Json.MAPPER.readValue(resp.body(), Models.AccessToken.class);
            this.cachedToken = tok.accessToken();
            this.cachedExpiry = Instant.now().plusSeconds(tok.expiresIn());
            return cachedToken;
        } finally {
            mu.unlock();
        }
    }

    /** Exchanges an authorization_code for tokens. BFF-side use. */
    public Models.AccessToken exchangeAuthCode(String code, String codeVerifier, String redirectUri, String clientIdOverride)
            throws IOException, InterruptedException {
        var pair = client.credentials();
        String cid = clientIdOverride != null ? clientIdOverride : pair.clientId();
        String secret = pair.clientSecret();
        String body = "grant_type=authorization_code"
                + "&code=" + enc(code)
                + "&redirect_uri=" + enc(redirectUri)
                + "&code_verifier=" + enc(codeVerifier)
                + "&client_id=" + enc(cid);
        if (secret != null && !secret.isEmpty()) body += "&client_secret=" + enc(secret);

        HttpRequest req = HttpRequest.newBuilder()
                .uri(URI.create(client.config().baseUrl() + "/oidc/token"))
                .timeout(java.time.Duration.ofSeconds(30))
                .header("Content-Type", "application/x-www-form-urlencoded")
                .header("Authorization", basicAuth(cid, secret))
                .POST(HttpRequest.BodyPublishers.ofString(body))
                .build();

        HttpResponse<String> resp = client.config().httpClient().send(req, HttpResponse.BodyHandlers.ofString());
        client.raiseIfError(resp);
        return Json.MAPPER.readValue(resp.body(), Models.AccessToken.class);
    }

    /** Refreshes a refresh_token for a fresh pair. */
    public Models.AccessToken refresh(String refreshToken) throws IOException, InterruptedException {
        var pair = client.credentials();
        String body = "grant_type=refresh_token&refresh_token=" + enc(refreshToken);
        HttpRequest req = HttpRequest.newBuilder()
                .uri(URI.create(client.config().baseUrl() + "/oidc/token"))
                .timeout(java.time.Duration.ofSeconds(30))
                .header("Content-Type", "application/x-www-form-urlencoded")
                .header("Authorization", basicAuth(pair.clientId(), pair.clientSecret()))
                .POST(HttpRequest.BodyPublishers.ofString(body))
                .build();

        HttpResponse<String> resp = client.config().httpClient().send(req, HttpResponse.BodyHandlers.ofString());
        client.raiseIfError(resp);
        return Json.MAPPER.readValue(resp.body(), Models.AccessToken.class);
    }

    /** Fetches /oidc/userinfo using the supplied user-context bearer. */
    public Models.UserInfo userInfo(String bearer) throws IOException, InterruptedException {
        HttpResponse<String> resp = client.send("GET", "/oidc/userinfo", bearer, null, null);
        client.raiseIfError(resp);
        return Json.MAPPER.readValue(resp.body(), Models.UserInfo.class);
    }

    /** Token introspection for diagnostics. */
    public Map<String, Object> introspect(String token) throws IOException, InterruptedException {
        var pair = client.credentials();
        String body = "token=" + enc(token);
        HttpRequest req = HttpRequest.newBuilder()
                .uri(URI.create(client.config().baseUrl() + "/oidc/introspect"))
                .timeout(java.time.Duration.ofSeconds(30))
                .header("Content-Type", "application/x-www-form-urlencoded")
                .header("Authorization", basicAuth(pair.clientId(), pair.clientSecret()))
                .POST(HttpRequest.BodyPublishers.ofString(body))
                .build();
        HttpResponse<String> resp = client.config().httpClient().send(req, HttpResponse.BodyHandlers.ofString());
        client.raiseIfError(resp);
        return Json.MAPPER.readValue(resp.body(), new com.fasterxml.jackson.core.type.TypeReference<Map<String, Object>>() {});
    }

    // helpers

    private static String basicAuth(String id, String secret) {
        if (id == null || id.isEmpty()) return "";
        String v = id + ":" + (secret == null ? "" : secret);
        return "Basic " + Base64.getEncoder().encodeToString(v.getBytes(StandardCharsets.UTF_8));
    }

    private static String join(java.util.List<String> ss) {
        return String.join(" ", ss);
    }

    private static String enc(String s) {
        return URLEncoder.encode(s == null ? "" : s, StandardCharsets.UTF_8);
    }
}
