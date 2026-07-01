package basst

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// OAuthClient wraps the OAuth2 / OIDC server-side flow.
//
// It carries:
//   - client_credentials grant — used for server-to-server calls
//     (Holdoff.Authorize, Wallet.TopUp, etc.).
//   - authorization_code + PKCE — used to exchange the code the vendor's
//     mobile/web client got from BASST's consent UI.
//
// The client_credentials token is refreshed in-memory on expiry; thread
// safe.
type OAuthClient struct {
	client       *Client
	clientID     string
	clientSecret string

	mu           sync.Mutex
	cached       string
	cachedExpiry time.Time
}

// AccessToken is the response of /oidc/token.
type AccessToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	IDToken      string `json:"id_token,omitempty"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope,omitempty"`
}

// UserInfo is the response of /oidc/userinfo.
type UserInfo struct {
	Sub            string `json:"sub"`
	Email          string `json:"email,omitempty"`
	EmailVerified  bool   `json:"email_verified,omitempty"`
	PhoneNumber    string `json:"phone_number,omitempty"`
	PhoneVerified  bool   `json:"phone_verified,omitempty"`
	Name           string `json:"name,omitempty"`
	BasstTier      string `json:"basst_tier,omitempty"`
}

// TokenForClientCredentials returns a (cached) client_credentials access token,
// refreshing it when within 30 seconds of expiry. Scopes default to the SDK
// Config's Scopes unless overrides are passed.
func (o *OAuthClient) TokenForClientCredentials(ctx context.Context, scopes ...string) (string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.cached != "" && time.Until(o.cachedExpiry) > 30*time.Second {
		return o.cached, nil
	}
	if o.clientID == "" || o.clientSecret == "" {
		return "", fmt.Errorf("basst: client_credentials not configured (missing client_id/secret)")
	}
	scopes = pickScopes(o.client.cfg.Scopes, scopes)
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("scope", joinScopes(scopes))
	auth := basicAuthHeader(o.clientID, o.clientSecret)
	req, err := newFormRequest(ctx, "POST", "/oidc/token", form, auth)
	if err != nil {
		return "", err
	}
	var tok AccessToken
	if err := o.client.doForm(ctx, req, &tok); err != nil {
		return "", err
	}
	if tok.AccessToken == "" {
		return "", fmt.Errorf("basst: empty access_token from /oidc/token")
	}
	o.cached = tok.AccessToken
	o.cachedExpiry = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	return o.cached, nil
}

// ExchangeAuthCode performs grant_type=authorization_code. The caller
// (typically a backend-for-frontend) passes the redirect_uri and verifier
// exactly as sent to /oidc/authorize.
func (o *OAuthClient) ExchangeAuthCode(ctx context.Context, code, codeVerifier, redirectURI, clientID string) (*AccessToken, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("code_verifier", codeVerifier)
	if clientID == "" {
		clientID = o.clientID
	}
	form.Set("client_id", clientID)
	if o.clientSecret != "" {
		form.Set("client_secret", o.clientSecret)
	}
	auth := basicAuthHeader(clientID, o.clientSecret)
	req, err := newFormRequest(ctx, "POST", "/oidc/token", form, auth)
	if err != nil {
		return nil, err
	}
	var tok AccessToken
	if err := o.client.doForm(ctx, req, &tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

// Refresh swaps a refresh_token for a fresh pair.
func (o *OAuthClient) Refresh(ctx context.Context, refreshToken string) (*AccessToken, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	auth := basicAuthHeader(o.clientID, o.clientSecret)
	req, err := newFormRequest(ctx, "POST", "/oidc/token", form, auth)
	if err != nil {
		return nil, err
	}
	var tok AccessToken
	if err := o.client.doForm(ctx, req, &tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

// UserInfo fetches the OIDC userinfo claim set for the given bearer token.
// Pass a vendor's user-context access token from ExchangeAuthCode here.
func (o *OAuthClient) UserInfo(ctx context.Context, bearer string) (*UserInfo, error) {
	var ui UserInfo
	if err := o.client.do(ctx, "GET", "/oidc/userinfo", bearer, "", nil, &ui); err != nil {
		return nil, err
	}
	return &ui, nil
}

// Introspect asks BASST if a token is currently active. Returns the
// parsed claims on success; CodeInvalidClient-style error if not.
func (o *OAuthClient) Introspect(ctx context.Context, token string) (map[string]any, error) {
	form := url.Values{}
	form.Set("token", token)
	auth := basicAuthHeader(o.clientID, o.clientSecret)
	req, err := newFormRequest(ctx, "POST", "/oidc/introspect", form, auth)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := o.client.doForm(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// helpers

func basicAuthHeader(id, secret string) string {
	if id == "" {
		return ""
	}
	v := id + ":" + secret
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(v))
}

func pickScopes(defaults, overrides []string) []string {
	if len(overrides) > 0 {
		return overrides
	}
	return defaults
}

func joinScopes(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += " "
		}
		out += s
	}
	return out
}

// unused import guards — keep strconv referenced even when signing isn't
// invoked yet so unused-import detection doesn't fire.
var _ = strconv.Atoi
