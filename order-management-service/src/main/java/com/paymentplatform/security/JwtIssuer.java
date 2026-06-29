package com.paymentplatform.security;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.paymentplatform.domain.model.Users;
import com.paymentplatform.repository.UserRepository;
import io.jsonwebtoken.Jwts;
import io.jsonwebtoken.SignatureAlgorithm;
import io.jsonwebtoken.security.Keys;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

import javax.crypto.SecretKey;
import java.time.Instant;
import java.util.Base64;
import java.util.Date;
import java.util.List;
import java.util.Map;

/**
 * Issues short-lived HS256 JWTs for service-to-service calls and developer login.
 *
 * In production an external IdP should replace this; the helper is useful for
 * integration tests and local dev. The repository already has seeded users
 * (buyer1/seller1/admin1) — see V1.0.0__create_users_table.sql.
 */
@Component
public class JwtIssuer {

    private final SecretKey key;
    private final UserRepository users;

    public JwtIssuer(@Value("${jwt.secret}") String secret, UserRepository users) {
        this.key = Keys.hmacShaKeyFor(secret.getBytes());
        this.users = users;
    }

    /** Build a token for the supplied {@link Users} with their roles. */
    public String issue(Users u) {
        Instant now = Instant.now();
        return Jwts.builder()
                .setSubject(u.getUserId())
                .claim("preferred_username", u.getUsername())
                .claim("roles", u.getRoles().stream().map(Enum::name).toList())
                .setIssuedAt(Date.from(now))
                .setExpiration(Date.from(now.plusSeconds(3600)))
                .signWith(key, SignatureAlgorithm.HS256)
                .compact();
    }

    /** Convenience helper used by {@code AuthController}. */
    public String issueForUserId(String userId) {
        Users u = users.findById(userId)
                .orElseThrow(() -> new IllegalArgumentException("Unknown user " + userId));
        return issue(u);
    }

    public String issueForUserId(String userId, long ttlSeconds) {
        Instant now = Instant.now();
        return Jwts.builder()
                .setSubject(userId)
                .claim("preferred_username", userId)
                .claim("roles", List.of())
                .setIssuedAt(Date.from(now))
                .setExpiration(Date.from(now.plusSeconds(ttlSeconds)))
                .signWith(key, SignatureAlgorithm.HS256)
                .compact();
    }
}
