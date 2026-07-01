package basst

import (
	"testing"
	"time"
)

func TestSignAndVerify(t *testing.T) {
	body := []byte(`{"hello":"world"}`)
	secret := "whsec_test_abc"
	now := time.Now()

	hdr := Sign(body, secret, now)
	v := &WebhookVerifier{HMACWindow: time.Minute}

	if err := v.VerifySignature([]byte(hdr), body, secret); err != nil {
		t.Fatalf("expected signature to verify, got %v", err)
	}
}

func TestVerifyRejectsTamperedBody(t *testing.T) {
	body := []byte(`{"hello":"world"}`)
	tampered := []byte(`{"hello":"there"}`)
	secret := "whsec_test"
	now := time.Now()

	hdr := Sign(body, secret, now)
	v := &WebhookVerifier{HMACWindow: time.Minute}
	if err := v.VerifySignature([]byte(hdr), tampered, secret); err == nil {
		t.Fatalf("expected tampered body to be rejected")
	}
}

func TestVerifyRejectsBadSecret(t *testing.T) {
	body := []byte(`{"k":1}`)
	secret := "good"
	wrong := "bad"
	now := time.Now()

	hdr := Sign(body, secret, now)
	v := &WebhookVerifier{HMACWindow: time.Minute}
	if err := v.VerifySignature([]byte(hdr), body, wrong); err == nil {
		t.Fatalf("expected wrong secret to be rejected")
	}
}

func TestVerifyRejectsOldTimestamp(t *testing.T) {
	body := []byte(`{"k":1}`)
	now := time.Now().Add(-1 * time.Hour) // way outside the 1-min window

	hdr := Sign(body, "s", now)
	v := &WebhookVerifier{HMACWindow: time.Minute}
	if err := v.VerifySignature([]byte(hdr), body, "s"); err == nil {
		t.Fatalf("expected old timestamp to be rejected")
	}
}

func TestParseSignatureHeader(t *testing.T) {
	tStr, v1, err := parseSignatureHeader("t=1700000000,v1=abc123")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if tStr != "1700000000" || v1 != "abc123" {
		t.Fatalf("got (%q,%q), want (1700000000,abc123)", tStr, v1)
	}
}
