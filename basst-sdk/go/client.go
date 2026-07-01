// Package basst is the vendor SDK for BASST. Every vendor (grabit,
// dashride, future partners) imports this package as the only way to
// speak to BASST about money or identity.
//
// Layout:
//
//   cfg := basst.NewConfig("https://basst.example", basst.ClientConfig{
//       ClientID: "...",
//       ClientSecret: "...",
//   })
//   c := basst.NewClient(cfg)
//
//   // Server-to-server (client_credentials token auto-fetched + cached)
//   hold, err := c.Holdoff.Authorize(ctx, basst.AuthorizeRequest{...})
//
//   // User-context (vendor exchanges an auth code)
//   tok, err := c.OAuth.ExchangeAuthCode(ctx, code, verifier, redirect, "")
//   // tok.AccessToken is used on Authorization: Bearer …
//
package basst

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Config is the long-lived SDK configuration. Config is safe for concurrent
// use; it carries immutable baseURL + client credentials.
type Config struct {
	BaseURL      string
	HTTPClient   *http.Client
	MaxRetries   int
	RetryBackoff time.Duration
	Scopes       []string // default scopes for client_credentials tokens
}

func NewConfig(baseURL string, opts ...func(*Config)) *Config {
	c := &Config{
		BaseURL:    trimRightSlash(baseURL),
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		MaxRetries: 3,
		RetryBackoff: 200 * time.Millisecond,
		Scopes:     []string{"wallet:read", "wallet:write", "hold:write"},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func WithHTTPClient(h *http.Client) func(*Config)         { return func(c *Config) { c.HTTPClient = h } }
func WithMaxRetries(n int) func(*Config)                  { return func(c *Config) { c.MaxRetries = n } }
func WithRetryBackoff(d time.Duration) func(*Config)      { return func(c *Config) { c.RetryBackoff = d } }
func WithScopes(ss ...string) func(*Config)               { return func(c *Config) { c.Scopes = ss } }

// Client is the public SDK handle. Use one per service replica.
type Client struct {
	cfg              *Config
	tokenMu          sync.Mutex
	clientCredToken  string
	clientCredExpiry time.Time

	OAuth     *OAuthClient
	Identity  *IdentityClient
	Wallet    *WalletClient
	Holdoff   *HoldoffClient
	Webhooks  *WebhookVerifier
}

// NewClient wires the resources. Pass your OAuth client credentials here.
// If the SDK is only used for user-context calls (vendor relays an already-
// minted access token), pass an empty ClientConfig and call VerifyBearer /
// FetchUserInfo with the user token.
type ClientConfig struct {
	ClientID     string
	ClientSecret string
}

func NewClient(cfg *Config, creds ClientConfig) *Client {
	c := &Client{cfg: cfg}
	oc := &OAuthClient{client: c, clientID: creds.ClientID, clientSecret: creds.ClientSecret}
	c.OAuth = oc
	c.Identity = &IdentityClient{client: c}
	c.Wallet = &WalletClient{client: c}
	c.Holdoff = &HoldoffClient{client: c}
	c.Webhooks = &WebhookVerifier{HMACWindow: 5 * time.Minute}
	return c
}

// do executes an HTTP request and decodes the JSON response.
// Automatically:
//   - Sets Authorization: Bearer <token> when bearer is non-empty
//   - Sends Idempotency-Key when idemKey is non-empty
//   - Retries on 5xx with exponential backoff + jitter
//   - Parses the {error:{code,message}} envelope
//
// Path is appended to cfg.BaseURL. body is JSON-encoded if non-nil.
// out is decoded from the .data object on success; pass nil to discard.
func (c *Client) do(ctx context.Context, method, path, bearer, idemKey string, body, out any) error {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := c.cfg.RetryBackoff << (attempt - 1)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff + jitter(backoff)):
			}
		}
		err := c.doOnce(ctx, method, path, bearer, idemKey, body, out)
		if err == nil {
			return nil
		}
		lastErr = err
		var be *BASSTError
		if errors.As(err, &be) {
			// 4xx (except 429) is terminal: stop retrying.
			if be.StatusCode < 500 && be.StatusCode != 429 {
				return err
			}
		}
	}
	return lastErr
}

func (c *Client) doOnce(ctx context.Context, method, path, bearer, idemKey string, body, out any) error {
	var bodyReader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("basst: marshal: %w", err)
		}
		bodyReader = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.cfg.BaseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("basst: http: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return decodeError(resp.StatusCode, raw)
	}
	if out == nil {
		return nil
	}
	// Try the {data:...} envelope; fall back to raw if absent.
	var env envelope
	if err := json.Unmarshal(raw, &env); err == nil && env.Data != nil {
		// Re-marshal into the receiver. Pointer-to-pointer is fine for
		// concrete receivers.
		bodyBytes, _ := json.Marshal(env.Data)
		return json.Unmarshal(bodyBytes, out)
	}
	return json.Unmarshal(raw, out)
}

// envelope mirrors BASST's {data,error} response shape.
type envelope struct {
	Data  json.RawMessage `json:"data,omitempty"`
	Error *wireError      `json:"error,omitempty"`
}

type wireError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// decodeError constructs a BASSTError from the wire envelope.
func decodeError(status int, raw []byte) *BASSTError {
	be := &BASSTError{StatusCode: status}
	var env envelope
	if err := json.Unmarshal(raw, &env); err == nil && env.Error != nil {
		be.Code = env.Error.Code
		be.Message = env.Error.Message
	} else {
		be.Message = string(raw)
	}
	return be
}

func trimRightSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

// jitter returns a small random duration in [0,max).
func jitter(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}
	// Use time alone for a stable jitter; avoids a math/rand import dance.
	ns := time.Now().UnixNano()
	return time.Duration(ns%int64(max)) * time.Nanosecond
}

// formValues is a tiny helper to build url.Values.
func formValues(kv map[string]string) url.Values {
	v := url.Values{}
	for k, s := range kv {
		v.Set(k, s)
	}
	return v
}
