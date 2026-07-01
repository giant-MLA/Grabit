package com.basst.sdk;

import com.fasterxml.jackson.databind.JsonNode;
import io.jsonwebtoken.Claims;
import io.jsonwebtoken.Jws;
import io.jsonwebtoken.Jwts;

import java.io.IOException;
import java.math.BigInteger;
import java.net.URI;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.security.KeyFactory;
import java.security.interfaces.RSAPublicKey;
import java.security.spec.RSAPublicKeySpec;
import java.time.Duration;
import java.time.Instant;
import java.util.Base64;
import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.locks.ReentrantLock;

/**
 * JWT / OIDC support. Fetches /oidc/.well-known/jwks.json, caches keys
 * 10 minutes, verifies RS256 tokens against the matching kid.
 *
 * Use {@link #verifyBearer(String)} to validate a vendor-issued JWT
 * before trusting its claims, and {@link #userInfo(String)} to read
 * full OIDC claims.
 */
public final class IdentityClient {
    private final BasstClient client;

    private final ReentrantLock mu = new ReentrantLock();
    private volatile Map<String, RSAPublicKey> keys = new HashMap<>();
    private volatile Instant jwksFetchedAt = Instant.EPOCH;

    IdentityClient(BasstClient client) { this.client = client; }

    /** Verifies the bearer against BASST's JWKS. Returns the parsed claims on success. */
    public Map<String, Object> verifyBearer(String bearer) {
        try {
            // Split the JWT to read header.kid and key lookup, then verify with JJWT.
            String[] parts = bearer.split("\\.");
            if (parts.length != 3) throw new IllegalArgumentException("malformed token");
            String headerJson = new String(Base64.getUrlDecoder().decode(parts[0]), java.nio.charset.StandardCharsets.UTF_8);
            JsonNode hdr = Json.MAPPER.readTree(headerJson);
            String kid = hdr.path("kid").asText(null);
            String alg = hdr.path("alg").asText("");
            if (!"RS256".equals(alg)) throw new IllegalArgumentException("unexpected alg: " + alg);
            if (kid == null || kid.isEmpty()) {
                Map<String, RSAPublicKey> snap = currentKeys();
                if (snap.size() == 1) {
                    return verifyWith(bearer, snap.values().iterator().next());
                }
                throw new IllegalArgumentException("token has no kid header");
            }
            RSAPublicKey key = currentKeys().get(kid);
            if (key == null) {
                refreshJwks();
                key = currentKeys().get(kid);
            }
            if (key == null) throw new IllegalArgumentException("unknown kid: " + kid);
            return verifyWith(bearer, key);
        } catch (IOException | InterruptedException | java.security.NoSuchAlgorithmException | java.security.spec.InvalidKeySpecException e) {
            throw new RuntimeException("verifyBearer failed: " + e.getMessage(), e);
        }
    }

    private Map<String, Object> verifyWith(String bearer, RSAPublicKey key) {
        Jws<Claims> jws = Jwts.parser()
                .verifyWith(key)
                .build()
                .parseSignedClaims(bearer);
        Claims c = jws.getPayload();
        Map<String, Object> out = new HashMap<>(c);
        out.put("raw", bearer);
        return out;
    }

    /** Fetch full OIDC userinfo using the bearer. */
    public Models.UserInfo userInfo(String bearer) throws IOException, InterruptedException {
        return client.oauth().userInfo(bearer);
    }

    public String subjectOf(Map<String, Object> claims) {
        Object v = claims == null ? null : claims.get("sub");
        return v == null ? null : v.toString();
    }

    public boolean hasScope(Map<String, Object> claims, String scope) {
        if (claims == null) return false;
        Object v = claims.get("scope");
        if (!(v instanceof String s)) return false;
        for (String sc : s.split("\\s+")) {
            if (sc.equals(scope)) return true;
        }
        return false;
    }

    // ---- jwks cache ----

    private Map<String, RSAPublicKey> currentKeys() {
        if (jwksFetchedAt.isBefore(Instant.now().minus(Duration.ofMinutes(10))) || keys.isEmpty()) {
            try {
                refreshJwks();
            } catch (IOException | InterruptedException | java.security.NoSuchAlgorithmException | java.security.spec.InvalidKeySpecException ignored) {
            }
        }
        return keys;
    }

    private void refreshJwks() throws IOException, InterruptedException, java.security.NoSuchAlgorithmException, java.security.spec.InvalidKeySpecException {
        mu.lock();
        try {
            HttpRequest req = HttpRequest.newBuilder()
                    .uri(URI.create(client.config().baseUrl() + "/oidc/.well-known/jwks.json"))
                    .timeout(Duration.ofSeconds(10))
                    .header("Accept", "application/json")
                    .GET()
                    .build();
            HttpResponse<String> resp = client.config().httpClient().send(req, HttpResponse.BodyHandlers.ofString());
            if (resp.statusCode() != 200) throw new IOException("jwks status " + resp.statusCode());
            JsonNode doc = Json.MAPPER.readTree(resp.body());
            Map<String, RSAPublicKey> out = new HashMap<>();
            for (JsonNode k : doc.path("keys")) {
                if (!"RSA".equals(k.path("kty").asText())) continue;
                if (!"RS256".equals(k.path("alg").asText())) continue;
                String kid = k.path("kid").asText();
                BigInteger n = new BigInteger(Base64.getUrlDecoder().decode(k.path("n").asText()));
                BigInteger e = new BigInteger(Base64.getUrlDecoder().decode(k.path("e").asText()));
                RSAPublicKey pk = (RSAPublicKey) KeyFactory.getInstance("RSA")
                        .generatePublic(new RSAPublicKeySpec(n, e));
                out.put(kid, pk);
            }
            this.keys = out;
            this.jwksFetchedAt = Instant.now();
        } finally {
            mu.unlock();
        }
    }
}
