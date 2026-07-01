package com.basst.sdk;

import java.net.http.HttpClient;
import java.time.Duration;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

/**
 * Long-lived SDK configuration. Config is thread-safe and immutable;
 * supply it once to {@link BasstClient} and reuse.
 *
 * <pre>{@code
 * Config cfg = new Config.Builder("https://basst.example")
 *     .httpClient(httpClient)
 *     .maxRetries(3)
 *     .scopes("wallet:read", "hold:write")
 *     .build();
 * }</pre>
 */
public final class Config {
    private final String baseUrl;
    private final HttpClient httpClient;
    private final int maxRetries;
    private final Duration retryBackoff;
    private final List<String> scopes;
    private final Duration webhookHmacWindow;

    private Config(Builder b) {
        this.baseUrl = trimSlash(b.baseUrl);
        this.httpClient = b.httpClient;
        this.maxRetries = b.maxRetries;
        this.retryBackoff = b.retryBackoff;
        this.scopes = List.copyOf(b.scopes);
        this.webhookHmacWindow = b.webhookHmacWindow;
    }

    public String baseUrl()                 { return baseUrl; }
    public HttpClient httpClient()          { return httpClient; }
    public int maxRetries()                 { return maxRetries; }
    public Duration retryBackoff()          { return retryBackoff; }
    public List<String> scopes()            { return scopes; }
    public Duration webhookHmacWindow()     { return webhookHmacWindow; }

    public static Builder builder(String baseUrl) { return new Builder(baseUrl); }

    public static final class Builder {
        private final String baseUrl;
        private HttpClient httpClient = HttpClient.newBuilder()
                .connectTimeout(Duration.ofSeconds(5))
                .build();
        private int maxRetries = 3;
        private Duration retryBackoff = Duration.ofMillis(200);
        private List<String> scopes = new ArrayList<>(Arrays.asList(
                "wallet:read", "wallet:write", "hold:write"));
        private Duration webhookHmacWindow = Duration.ofMinutes(5);

        private Builder(String baseUrl) { this.baseUrl = baseUrl; }

        public Builder httpClient(HttpClient httpClient) { this.httpClient = httpClient; return this; }
        public Builder maxRetries(int maxRetries) { this.maxRetries = maxRetries; return this; }
        public Builder retryBackoff(Duration d) { this.retryBackoff = d; return this; }
        public Builder scopes(String... s) { this.scopes = new ArrayList<>(Arrays.asList(s)); return this; }
        public Builder webhookHmacWindow(Duration d) { this.webhookHmacWindow = d; return this; }

        public Config build() { return new Config(this); }
    }

    private static String trimSlash(String s) {
        while (s != null && !s.isEmpty() && s.charAt(s.length()-1) == '/') {
            s = s.substring(0, s.length()-1);
        }
        return s;
    }
}
