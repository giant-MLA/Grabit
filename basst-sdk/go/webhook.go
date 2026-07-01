package basst

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

// WebhookVerifier helps vendors verify that a webhook callback genuinely
// came from BASST. The signature scheme:
//
//   X-BASST-Signature: t=<unix-seconds>,v1=<hex(hmac_sha256(secret, "<t>.<body>"))>
//
// Verifier.VerifySignature parses the header, recomputes HMAC-SHA256 over
// (<t> + "." + <request body>) using secret, compares with constant-time
// compare, and rejects events whose timestamp is older than HMACWindow.
type WebhookVerifier struct {
	HMACWindow time.Duration
}

// VerifySignature returns nil if the X-BASST-Signature header matches the
// supplied body using the secret, and the timestamp is within HMACWindow.
// On failure returns a BASST-shaped error.
func (v *WebhookVerifier) VerifySignature(headerValue, body []byte, secret string) error {
	if v.HMACWindow == 0 {
		v.HMACWindow = 5 * time.Minute
	}
	if secret == "" {
		return errors.New("basst: webhook secret empty")
	}
	tStr, sig, err := parseSignatureHeader(string(headerValue))
	if err != nil {
		return err
	}
	tUnix, err := strconv.ParseInt(tStr, 10, 64)
	if err != nil {
		return errors.New("basst: invalid timestamp in signature")
	}
	t := time.Unix(tUnix, 0)
	if drift := time.Since(t); drift > v.HMACWindow || -drift > v.HMACWindow {
		return errors.New("basst: webhook timestamp outside HMAC window")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(tStr))
	mac.Write([]byte{'.'})
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(want)) {
		return errors.New("basst: webhook signature mismatch")
	}
	return nil
}

// parseSignatureHeader parses "t=...,v1=...[,v1=...]".
func parseSignatureHeader(h string) (t string, v1 string, err error) {
	parts := strings.Split(h, ",")
	for _, p := range parts {
		eq := strings.IndexByte(p, '=')
		if eq < 0 {
			continue
		}
		k := strings.TrimSpace(p[:eq])
		v := strings.TrimSpace(p[eq+1:])
		switch k {
		case "t":
			t = v
		case "v1":
			if v1 == "" {
				v1 = v
			}
		}
	}
	if t == "" || v1 == "" {
		return "", "", errors.New("basst: missing t or v1 in signature header")
	}
	return t, v1, nil
}

// Sign is the inverse of VerifySignature. Useful in tests + in BASST's
// own outbox-to-webhook bridge (so test fixtures match real ones).
func Sign(body []byte, secret string, t time.Time) (header string) {
	tUnix := strconv.FormatInt(t.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(tUnix))
	mac.Write([]byte{'.'})
	mac.Write(body)
	v1 := hex.EncodeToString(mac.Sum(nil))
	return "t=" + tUnix + ",v1=" + v1
}
