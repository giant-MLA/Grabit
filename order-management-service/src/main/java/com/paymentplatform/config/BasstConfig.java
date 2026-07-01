package com.paymentplatform.config;

import com.basst.sdk.BasstClient;
import com.basst.sdk.Config;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

/**
 * Provides a {@link BasstClient} bean to the Spring context.
 *
 * Reads:
 *   basst.url          \xE2\x80\x94 e.g. http://localhost:8080
 *   basst.client-id    \xE2\x80\x94 OAuth client_credentials client_id
 *   basst.client-secret
 *
 * The SDK's client_credentials token cache and JWKS fetcher take over
 * from there. {@code OrderService} and {@code PackageService} call
 * {@link BasstClient#holdoff()} on every money-moving call; the local
 * ledger remains authoritative in Phase 1 (dual-write), BASST becomes
 * authoritative in Phase 2 once 7 days of zero drift.
 */
@Configuration
public class BasstConfig {

    @Value("${basst.url:http://localhost:8080}")
    private String basstUrl;

    @Value("${basst.client-id:}")
    private String basstClientId;

    @Value("${basst.client-secret:}")
    private String basstClientSecret;

    @Bean
    public BasstClient basstClient() {
        Config cfg = Config.builder(basstUrl).build();
        return new BasstClient(cfg,
                new BasstClient.ClientCredentials(basstClientId, basstClientSecret));
    }
}
