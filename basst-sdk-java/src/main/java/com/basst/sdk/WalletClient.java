package com.basst.sdk;

import com.fasterxml.jackson.core.type.TypeReference;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * /v1/wallet/* SDK surface. Read methods take a user-context bearer;
 * TopUp uses a server-to-server client_credentials token (so a vendor
 * can fund a buyer's wallet without their session).
 */
public final class WalletClient {
    private final BasstClient client;

    WalletClient(BasstClient client) { this.client = client; }

    public List<Models.Account> listAccounts(String bearer) throws IOException, InterruptedException {
        // Use the JSON helper to extract .accounts into a List<Account>.
        var env = sendObject("GET", "/v1/wallet/accounts", bearer, null);
        var list = Json.MAPPER.convertValue(env.path("accounts"), new TypeReference<List<Models.Account>>() {});
        return list == null ? List.of() : list;
    }

    public Models.Account getAccount(String bearer, String currency) throws IOException, InterruptedException {
        HttpResponse<String> resp = client.send("GET", "/v1/wallet/accounts/" + currency.toUpperCase(), bearer, null, null);
        client.raiseIfError(resp);
        return Json.decodeData(resp.body(), Models.Account.class);
    }

    public static final class TopUpRequest {
        public String userId;
        public String currency;
        public String amount;
        public String sourceType;
        public String sourceRef;
        public String idempotencyKey;
    }

    public Models.Account topUp(TopUpRequest req) throws IOException, InterruptedException {
        String bearer = client.oauth().tokenForClientCredentials();
        Map<String, Object> body = new HashMap<>();
        body.put("amount", req.amount);
        body.put("currency", req.currency);
        Map<String, String> src = new HashMap<>();
        src.put("type", req.sourceType);
        src.put("ref",  req.sourceRef);
        body.put("source", src);
        HttpResponse<String> resp = client.send("POST", "/v1/wallet/topup", bearer, req.idempotencyKey, body);
        client.raiseIfError(resp);
        return Json.decodeData(resp.body(), Models.Account.class);
    }

    public Models.Account withdraw(String bearer, String currency, String amount, String idempotencyKey)
            throws IOException, InterruptedException {
        Map<String, Object> body = new HashMap<>();
        body.put("amount", amount);
        body.put("currency", currency);
        HttpResponse<String> resp = client.send("POST", "/v1/wallet/withdraw", bearer, idempotencyKey, body);
        client.raiseIfError(resp);
        return Json.decodeData(resp.body(), Models.Account.class);
    }

    public void transfer(String bearer, String toUserId, String currency, String amount, String memo, String idempotencyKey)
            throws IOException, InterruptedException {
        Map<String, Object> body = new HashMap<>();
        body.put("to_user_id", toUserId);
        body.put("amount", amount);
        body.put("currency", currency);
        body.put("memo", memo);
        HttpResponse<String> resp = client.send("POST", "/v1/wallet/transfers", bearer, idempotencyKey, body);
        client.raiseIfError(resp);
    }

    public List<Models.StatementRow> statement(String bearer, String currency, long afterId, int limit)
            throws IOException, InterruptedException {
        StringBuilder q = new StringBuilder("/v1/wallet/statements?");
        if (currency != null && !currency.isEmpty()) q.append("currency=").append(currency).append('&');
        if (afterId > 0) q.append("after_id=").append(afterId).append('&');
        if (limit > 0) q.append("limit=").append(limit);
        if (q.charAt(q.length()-1) == '&') q.setLength(q.length()-1);

        var env = sendObject("GET", q.toString(), bearer, null);
        var list = Json.MAPPER.convertValue(env.path("rows"), new TypeReference<List<Models.StatementRow>>() {});
        return list == null ? List.of() : list;
    }

    /** Returns the .data portion of the envelope as a generic JsonNode (for callers that need it). */
    private com.fasterxml.jackson.databind.JsonNode sendObject(String method, String path, String bearer, Object body)
            throws IOException, InterruptedException {
        HttpResponse<String> resp = client.send(method, path, bearer, null, body);
        client.raiseIfError(resp);
        var env = Json.MAPPER.readTree(resp.body());
        return env.path("data");
    }
}
