package com.paymentplatform.security;

import org.springframework.security.core.Authentication;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.security.oauth2.jwt.Jwt;

/**
 * Helpers for accessing the JWT that backed the current request.
 *
 * Controllers should call {@link #currentUserId()} (or {@link #currentUserIdOrNull()})
 * and explicitly compare to the resource being modified, instead of using the
 * fragile SpEL {@code authentication.principal == #request.buyerId} pattern
 * that fails when the principal is a {@link Jwt} (a non-String object).
 */
public final class SecurityUtil {

    private SecurityUtil() {}

    /** Returns the {@code sub} claim of the current JWT, or null if no auth. */
    public static String currentUserIdOrNull() {
        Authentication auth = SecurityContextHolder.getContext().getAuthentication();
        if (auth == null || !auth.isAuthenticated()) return null;
        Object principal = auth.getPrincipal();
        if (principal instanceof Jwt jwt) {
            String sub = jwt.getSubject();
            return (sub == null || sub.isBlank()) ? null : sub;
        }
        if (principal instanceof String s && !s.isBlank()) return s;
        return auth.getName();
    }

    /** Returns the {@code sub} claim or throws if missing. */
    public static String currentUserId() {
        String id = currentUserIdOrNull();
        if (id == null) throw new SecurityException("Authenticated principal has no usable id (sub)");
        return id;
    }

    /** Returns the roles claim parsed to a String array, or an empty array. */
    public static String[] currentRoles() {
        Authentication auth = SecurityContextHolder.getContext().getAuthentication();
        if (auth == null) return new String[0];
        return auth.getAuthorities().stream()
                .map(Object::toString)
                .map(s -> s.startsWith("ROLE_") ? s.substring(5) : s)
                .toArray(String[]::new);
    }

    public static boolean hasRole(String role) {
        for (String r : currentRoles()) if (r.equalsIgnoreCase(role)) return true;
        return false;
    }
}
