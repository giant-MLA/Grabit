# basst-sdk-java

Java / Spring Boot vendor SDK for **BASST**. Mirrors the [Go SDK](../go/).

## Install

Drop the JAR (or include as a submodule) into your Maven/Gradle build:

```xml
<dependency>
  <groupId>com.basst</groupId>
  <artifactId>basst-sdk</artifactId>
  <version>0.0.1-SNAPSHOT</version>
</dependency>
```

Requires Java 17+.

## Usage

```java
import com.basst.sdk.*;

Config cfg = Config.builder("https://basst.example")
    .scopes("wallet:read", "hold:write")
    .build();

BasstClient basst = new BasstClient(cfg,
    new BasstClient.ClientCredentials("grabit", "secret-xyz"));

// Server-to-server (token auto-cached + refreshed)
Hold hold = basst.holdoff().authorize(new HoldoffClient.AuthorizeRequest() {{
    userId = "user-123";
    amount = "3500.0000";
    currency = "TZS";
    splits = List.of(
        new Models.Split("driver-uid", "1000.0000", "DRIVER", null),
        new Models.Split("plat-uid",   "500.0000",  "PLATFORM", null),
        new Models.Split("merch-uid",  "2000.0000", "MERCHANT", null)
    );
    expiresInSeconds = 7 * 24 * 3600;
    idempotencyKey = orderId;
}});

// Verify a vendor's user-context access token
Map<String, Object> claims = basst.identity().verifyBearer(tok.accessToken());
if (basst.identity().hasScope(claims, "wallet:read")) { /* ... */ }

// Receive a webhook
WebhookVerifier v = new WebhookVerifier();
String err = v.verify(req.getHeader("X-BASST-Signature"),
                      req.getInputStream().readAllBytes(),
                      vendorWebhookSecret);
if (err != null) throw new SecurityException(err);
```

## Surface

| Class | Methods |
|---|---|
| `BasstClient` | root: `oauth()`, `identity()`, `wallet()`, `holdoff()`, `webhookVerifier()` |
| `OAuthClient` | `tokenForClientCredentials`, `exchangeAuthCode`, `refresh`, `userInfo`, `introspect` |
| `IdentityClient` | `verifyBearer`, `userInfo`, `subjectOf`, `hasScope` |
| `WalletClient` | `listAccounts`, `getAccount`, `topUp`, `withdraw`, `transfer`, `statement` |
| `HoldoffClient` | `authorize`, `get`, `capture`, `voidHold`, `extend` |
| `WebhookVerifier` | `verify`, `verifyOrThrow`, `sign` |
| `BasstError` | typed exception with `.getCode()` for sentinel branching |

## Behaviour

- **Idempotency**: pass `idempotencyKey` on every state-changing call; SDK propagates it as the `Idempotency-Key` HTTP header. Required for Authorize / Capture / Void.
- **Retries**: 5xx + 429 retry with exponential backoff + jitter (configurable via `Config.maxRetries` and `Config.retryBackoff`). 4xx is terminal.
- **Error envelope**: every response carries `{data: ..., error: {code, message}}`. SDK throws `BasstError` with the HTTP status and the wire code.
- **Token cache**: client_credentials tokens are refreshed 30s before declared expiry, thread-safe.

## Tests

```
mvn test
```
