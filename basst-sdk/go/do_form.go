package basst

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// newFormRequest builds an application/x-www-form-urlencoded POST request
// to BASST's /oidc/token (and similar) endpoints. Used by OAuthClient.
func newFormRequest(ctx context.Context, method, path string, form url.Values, basicAuthHeader string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, "", bytes.NewReader([]byte(form.Encode())))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if basicAuthHeader != "" {
		req.Header.Set("Authorization", basicAuthHeader)
	}
	// Place URL onto a side-channel; doRequest consumes it.
	req.URL.Path = path
	return req, nil
}

// doForm is the dual of do: it sends an x-www-form-urlencoded request.
// We avoid a round trip through Client.do by inlining a minimal copy.
func (c *Client) doForm(ctx context.Context, req *http.Request, out any) error {
	host := c.cfg.BaseURL
	full := host + req.URL.Path
	bodyBytes, _ := io.ReadAll(req.Body)
	_ = req.Body.Close()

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
		r2, err := http.NewRequestWithContext(ctx, req.Method, full, bytes.NewReader(bodyBytes))
		if err != nil {
			return err
		}
		for k, vs := range req.Header {
			for _, v := range vs {
				r2.Header.Add(k, v)
			}
		}
		resp, err := c.cfg.HTTPClient.Do(r2)
		if err != nil {
			lastErr = err
			continue
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode >= 400 {
			be := decodeError(resp.StatusCode, raw)
			var baserr *BASSTError
			if !asBasst(be, &baserr) {
				return be
			}
			if baserr.StatusCode < 500 && baserr.StatusCode != 429 {
				return be
			}
			lastErr = be
			continue
		}
		if out == nil {
			return nil
		}
		return json.Unmarshal(raw, out)
	}
	return lastErr
}

func asBasst(be *BASSTError, target **BASSTError) bool {
	*target = be
	return true
}

// _ = strconv.Itoa — keep import live while tests land.
var _ = strconv.Itoa
