package com.basst.sdk;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.Map;
import java.util.concurrent.ThreadLocalRandom;

/**
 * Root SDK entrypoint. Construct once per process; pass to dependent
 * services. Thread safe.
 *
 * <pre>{@code
 *   BasstClient c = new BasstClient(
 *       Config.builder("https://basst.example").build(),
 *       new ClientCredentials("grabit", "secret-xyz"));
 *
 *   // Server-to-server (auto-fetches + caches a client_credentials token)
 *   Hold h = c.holdoff().authorize(req);
 *
 *   // User-context (vendor's BFF exchanges an OAuth code)
 *   AccessToken tok = c.oauth().exchangeAuthCode(code, verifier, redirect, null);
 *
 *   Claims claims = c.identity().verifyBearer(tok.accessToken());
 * }</pre>
 */
public final class BasstClient {
    private final Config config;
    private final ClientCredentials credentials;

    private final OAuthClient    oauth;
    private final IdentityClient identity;
    private final WalletClient   wallet;
    private final HoldoffClient  holdoff;

    public BasstClient(Config config, ClientCredentials credentials) {
        this.config = config;
        this.credentials = credentials;
        this.oauth    = new OAuthClient(this);
        this.identity = new IdentityClient(this);
        this.wallet   = new WalletClient(this);
        this.holdoff  = new HoldoffClient(this);
    }

    public Config config()                       { return config; }
    public ClientCredentials credentials()      { return credentials; }

    public OAuthClient    oauth()    { return oauth; }
    public IdentityClient identity() { return identity; }
    public WalletClient   wallet()   { return wallet; }
    public HoldoffClient  holdoff()  { return holdoff; }

    WebhookVerifier webhookVerifier() {
        return new WebhookVerifier(config.webhookHmacWindow());
    }

    // ---- Internal HTTP transport ----

    HttpResponse<String> send(String method, String path, String bearer, String idempotencyKey,
                              Object body) throws IOException, InterruptedException {
        HttpResponse<String> last = null;
        for (int attempt = 0; attempt <= config.maxRetries(); attempt++) {
            if (attempt > 0) {
                long backoffMs = config.retryBackoff().toMillis() * (1L << (attempt - 1));
                long jitterMs  = ThreadLocalRandom.current().nextLong(backoffMs / 2);
                Thread.sleep(backoffMs + jitterMs);
            }
            last = doOnce(method, path, bearer, idempotencyKey, body);
            if (last.statusCode() < 400) return last;
            int status = last.statusCode();
            // 4xx (except 429) is terminal.
            if (status < 500 && status != 429) return last;
        }
        return last;
    }

    private HttpResponse<String> doOnce(String method, String path, String bearer, String idempotencyKey,
                                        Object body) throws IOException, InterruptedException {
        HttpRequest.Builder b = HttpRequest.newBuilder()
                .uri(URI.create(config.baseUrl() + path))
                .timeout(Duration.ofSeconds(30))
                .header("Accept", "application/json");
        if (bearer != null && !bearer.isEmpty()) {
            b.header("Authorization", "Bearer " + bearer);
        }
        if (idempotencyKey != null && !idempotencyKey.isEmpty()) {
            b.header("Idempotency-Key", idempotencyKey);
        }
        HttpRequest.BodyPublisher pub;
        switch (method) {
            case "GET"    -> pub = HttpRequest.BodyPublishers.noBody();
            case "DELETE" -> pub = HttpRequest.BodyPublishers.noBody();
            case "POST", "PUT", "PATCH" -> {
                byte[] bytes = body == null ? new byte[0] : Json.encode(body);
                b.header("Content-Type", "application/json");
                pub = HttpRequest.BodyPublishers.ofByteArray(bytes);
            }
            default -> throw new IllegalArgumentException("method: " + method);
        }
        b.method(method, pub);
        return config.httpClient().send(b.build(), HttpResponse.BodyHandlers.ofString());
    }

    void raiseIfError(HttpResponse<String> resp) {
        if (resp.statusCode() < 400) return;
        String body = resp.body();
        String code = "";
        String message = body == null ? "" : body;
        try {
            var env = Json.MAPPER.readValue(body, Models.Envelope.class);
            if (env != null && env.error() != null) {
                code    = env.error().code();
                message = env.error().message();
            }
        } catch (IOException ignored) {
            // body wasn't the envelope shape — keep raw message
        }
        throw new BasstError(resp.statusCode(), code, message);
    }

    /** Client credentials pair for client_credentials grant. */
    public record ClientCredentials(String clientId, String clientSecret) {
        public ClientCredentials { if (clientId == null || clientId.isEmpty()) throw new IllegalArgumentException(); }
    }
}
