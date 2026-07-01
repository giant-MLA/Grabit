package com.basst.sdk;

import org.junit.jupiter.api.Test;

import java.time.Instant;

import static org.junit.jupiter.api.Assertions.*;

class WebhookVerifierTest {

    @Test
    void signsAndVerifies() {
        byte[] body = "{\"hello\":\"world\"}".getBytes();
        String secret = "whsec_test_abc";
        Instant now = Instant.now();
        WebhookVerifier v = new WebhookVerifier();
        String h = v.sign(body, secret, now);
        assertNull(v.verify(h, body, secret));
    }

    @Test
    void rejectsTamperedBody() {
        byte[] body = "{\"k\":1}".getBytes();
        byte[] tampered = "{\"k\":2}".getBytes();
        String secret = "whsec_test";
        WebhookVerifier v = new WebhookVerifier();
        String h = v.sign(body, secret, Instant.now());
        assertNotNull(v.verify(h, tampered, secret));
    }

    @Test
    void rejectsWrongSecret() {
        byte[] body = "{\"k\":1}".getBytes();
        String secret = "good";
        WebhookVerifier v = new WebhookVerifier();
        String h = v.sign(body, secret, Instant.now());
        assertNotNull(v.verify(h, body, "bad"));
    }

    @Test
    void rejectsOldTimestamp() {
        byte[] body = "{\"k\":1}".getBytes();
        WebhookVerifier v = new WebhookVerifier();
        String h = v.sign(body, "s", Instant.now().minusSeconds(3600));
        assertNotNull(v.verify(h, body, "s"));
    }

    @Test
    void rejectsMissingHeader() {
        WebhookVerifier v = new WebhookVerifier();
        assertNotNull(v.verify(null, new byte[]{1}, "s"));
        assertNotNull(v.verify("", new byte[]{1}, "s"));
    }
}
