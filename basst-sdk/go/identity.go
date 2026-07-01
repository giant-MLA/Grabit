package basst

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// IdentityClient is the SDK surface for verifying bearer tokens and
// reading userinfo. It also knows how to fetch the BASST JWKS.
type IdentityClient struct {
	client *Client

	jwksMu sync.Mutex
	jwks   map[string]*rsa.PublicKey // kid → key
	jwksFetchedAt time.Time
	jwksURL string
}

// VerifyBearer parses the JWT, verifies the RS256 signature against
// BASST's JWKS, and returns the parsed claims.
//
// The SDK fetches the JWKS on first call and lazily refreshes it every
// 10 minutes (or when an unknown kid is encountered).
//
// Pass the JWT through Authorization: Bearer <token> style — strip the
// "Bearer " prefix before calling.
//
// claims returns map[string]any with at least: sub, aud, scope, basst_tier,
// exp, iat, jti. Callers should treat scope as space-separated.
func (i *IdentityClient) VerifyBearer(ctx context.Context, bearer string) (map[string]any, error) {
	tok, err := jwt.Parse(bearer, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodRS256.Alg() {
			return nil, fmt.Errorf("unexpected alg %s", t.Method.Alg())
		}
		kid, _ := t.Header["kid"].(string)
		key, err := i.publicKeyForKID(ctx, kid)
		if err != nil {
			return nil, err
		}
		return key, nil
	})
	if err != nil {
		return nil, fmt.Errorf("basst: verify bearer: %w", err)
	}
	if !tok.Valid {
		return nil, errors.New("basst: token invalid")
	}
	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("basst: invalid claims")
	}
	out := make(map[string]any, len(claims))
	for k, v := range claims {
		out[k] = v
	}
	return out, nil
}

func (i *IdentityClient) publicKeyForKID(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	i.jwksMu.Lock()
	defer i.jwksMu.Unlock()
	if i.jwks != nil && time.Since(i.jwksFetchedAt) < 10*time.Minute {
		if k, ok := i.jwks[kid]; ok {
			return k, nil
		}
	}
	// (Re)fetch.
	if err := i.refreshJWKS(ctx); err != nil {
		return nil, err
	}
	if kid == "" {
		// Pick the only key, if there's only one.
		if len(i.jwks) == 1 {
			for _, k := range i.jwks {
				return k, nil
			}
		}
		return nil, errors.New("basst: JWT missing kid header")
	}
	k, ok := i.jwks[kid]
	if !ok {
		return nil, fmt.Errorf("basst: unknown kid %q", kid)
	}
	return k, nil
}

func (i *IdentityClient) refreshJWKS(ctx context.Context) error {
	url := i.client.cfg.BaseURL + "/oidc/.well-known/jwks.json"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := i.client.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("basst: jwks: status %d", resp.StatusCode)
	}
	var doc struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return err
	}
	keys := map[string]*rsa.PublicKey{}
	for _, raw := range doc.Keys {
		var k struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			Alg string `json:"alg"`
			N   string `json:"n"`
			E   string `json:"e"`
			Use string `json:"use"`
		}
		if err := json.Unmarshal(raw, &k); err != nil {
			continue
		}
		if k.Kty != "RSA" || k.Alg != "RS256" {
			continue
		}
		nb, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		eb, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		n := new(big.Int).SetBytes(nb)
		eInt := new(big.Int).SetBytes(eb)
		pub := &rsa.PublicKey{N: n, E: int(eInt.Int64())}
		keys[k.Kid] = pub
	}
	if len(keys) == 0 {
		return errors.New("basst: jwks contained no usable keys")
	}
	i.jwks = keys
	i.jwksFetchedAt = time.Now()
	return nil
}

// FetchUser calls /oidc/userinfo with the supplied bearer token.
// Equivalent to OAuthClient.UserInfo; here for ergonomic placement next
// to VerifyBearer (vendors verify first, then read claims).
func (i *IdentityClient) FetchUser(ctx context.Context, bearer string) (*UserInfo, error) {
	return i.client.OAuth.UserInfo(ctx, bearer)
}

// SubjectOf is a tiny convenience for the very common "I just verified
// the bearer, give me the user_id" pattern.
func (i *IdentityClient) SubjectOf(claims map[string]any) string {
	if v, ok := claims["sub"].(string); ok {
		return v
	}
	return ""
}

// scopesOf reads the space-separated "scope" claim.
func (i *IdentityClient) scopesOf(claims map[string]any) []string {
	s, _ := claims["scope"].(string)
	if s == "" {
		return nil
	}
	return strings.Fields(s)
}

// HasScope returns true if the claim set carries the named scope.
func (i *IdentityClient) HasScope(claims map[string]any, scope string) bool {
	for _, s := range i.scopesOf(claims) {
		if s == scope {
			return true
		}
	}
	return false
}
