package com.paymentplatform.config;

import jakarta.servlet.*;
import jakarta.servlet.http.HttpServletRequest;
import org.slf4j.MDC;
import org.springframework.core.Ordered;
import org.springframework.stereotype.Component;

import java.io.IOException;
import java.util.UUID;

/**
 * Stamps an {@code X-Request-Id} header (or honours a client-supplied one) onto
 * every request and surfaces it in {@code MDC} so logs include a request
 * correlation id.
 */
@Component
public class IdempotencyKeyFilter implements Filter, Ordered {

    @Override
    public int getOrder() { return Ordered.HIGHEST_PRECEDENCE + 10; }

    @Override
    public void doFilter(ServletRequest req, ServletResponse res, FilterChain chain) throws IOException, ServletException {
        if (req instanceof HttpServletRequest httpReq) {
            String requestId = httpReq.getHeader("X-Request-Id");
            if (requestId == null || requestId.isBlank()) requestId = UUID.randomUUID().toString();
            MDC.put("requestId", requestId);
            try {
                chain.doFilter(req, res);
            } finally {
                MDC.remove("requestId");
            }
        } else {
            chain.doFilter(req, res);
        }
    }
}
