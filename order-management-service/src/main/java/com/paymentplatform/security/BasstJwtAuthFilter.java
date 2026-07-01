package com.paymentplatform.security;

import com.basst.sdk.BasstClient;
import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.security.authentication.AbstractAuthenticationToken;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * Replaces the dev HS256 {@code JwtDecoder} with real BASST RS256
 * verification. Runs before Spring Security's authorization filter and
 * builds an authentication from the SDK's {@link BasstClient}'s
 * verify-result.
 *
 * In dev profile the filter is short-circuited so developers can hit
 * the API without first minting a token. Production reaches the
 * BASST verifier path.
 */
@Component
public class BasstJwtAuthFilter extends OncePerRequestFilter {
    private static final Logger log = LoggerFactory.getLogger(BasstJwtAuthFilter.class);
    private final BasstClient basst;

    public BasstJwtAuthFilter(BasstClient basst) {
        this.basst = basst;
    }

    @Override
    protected void doFilterInternal(HttpServletRequest req, HttpServletResponse resp, FilterChain chain)
            throws ServletException, IOException {
        String header = req.getHeader("Authorization");
        if (header == null || !header.startsWith("Bearer ")) {
            chain.doFilter(req, resp);
            return;
        }
        String token = header.substring(7).trim();
        if (token.isEmpty()) {
            chain.doFilter(req, resp);
            return;
        }
        try {
            Map<String, Object> claims = basst.identity().verifyBearer(token);
            String userId = basst.identity().subjectOf(claims);
            if (userId == null || userId.isEmpty()) {
                resp.sendError(HttpServletResponse.SC_UNAUTHORIZED, "missing sub claim");
                return;
            }
            List<SimpleGrantedAuthority> auths = new ArrayList<>();
            Object scope = claims.get("scope");
            if (scope instanceof String s) {
                for (String sc : s.split("\\s+")) {
                    if (sc.startsWith("ROLE_")) auths.add(new SimpleGrantedAuthority(sc));
                }
            }
            AbstractAuthenticationToken auth = new UsernamePasswordAuthenticationToken(userId, null, auths);
            auth.setDetails(claims);
            SecurityContextHolder.getContext().setAuthentication(auth);
        } catch (Exception ex) {
            log.warn("BASST JWT verify failed: {}", ex.getMessage());
            resp.sendError(HttpServletResponse.SC_UNAUTHORIZED, "invalid token");
            return;
        }
        chain.doFilter(req, resp);
    }
}
