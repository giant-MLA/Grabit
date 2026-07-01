package basst

import (
	"context"
	"errors"
	"time"
)

// Hold is the canonical wire shape (matches internal/holdoff.Hold JSON).
type Hold struct {
	ID             string         `json:"hold_id"`
	UserID         string         `json:"user_id"`
	VendorClientID string         `json:"vendor_client_id"`
	Amount         string         `json:"amount"`
	CapturedAmount string         `json:"captured_amount"`
	Currency       string         `json:"currency"`
	Status         string         `json:"status"`
	Splits         []Split        `json:"splits"`
	ExpiresAt      time.Time      `json:"expires_at"`
	AuthorizedAt   time.Time      `json:"authorized_at"`
	CapturedAt     *time.Time     `json:"captured_at,omitempty"`
	VoidedAt       *time.Time     `json:"voided_at,omitempty"`
	Metadata       map[string]any `json:"metadata"`
}

// Split is one leg of a Hold.
type Split struct {
	RecipientUserID string `json:"recipient_user_id"`
	Amount          string `json:"amount"`
	Role            string `json:"role"`
	Memo            string `json:"memo,omitempty"`
}

// AuthorizeRequest is the body for POST /v1/auth/holds.
type AuthorizeRequest struct {
	UserID         string
	Amount         string
	Currency       string
	Splits         []Split
	ExpiresInSecs  int
	Metadata       map[string]any
	IdempotencyKey string
}

// HoldoffClient is the SDK surface for /v1/auth/holds/* — the canonical
// escrow primitive. All endpoints use client_credentials tokens; vendors
// never spend user-context tokens for money-movement calls.
type HoldoffClient struct{ client *Client }

// Authorize reserves funds for the user. Splits define the planned
// capture-time recipients.
//
// IdempotencyKey is REQUIRED for safe retries (BASST dedupes 24h).
func (h *HoldoffClient) Authorize(ctx context.Context, req AuthorizeRequest) (*Hold, error) {
	bearer, err := h.client.OAuth.TokenForClientCredentials(ctx)
	if err != nil {
		return nil, err
	}
	if req.IdempotencyKey == "" {
		return nil, errors.New("basst: IdempotencyKey required for Authorize")
	}
	body := map[string]any{
		"user_id":            req.UserID,
		"vendor_client_id":   vendorClientIDFromBearer(bearer),
		"amount":             req.Amount,
		"currency":           req.Currency,
		"splits":             req.Splits,
		"expires_in_seconds": req.ExpiresInSecs,
		"metadata":           req.Metadata,
	}
	var hold Hold
	if err := h.client.do(ctx, "POST", "/v1/auth/holds", bearer, req.IdempotencyKey, body, &hold); err != nil {
		return nil, err
	}
	return &hold, nil
}

// Get reads the hold by id (client_credentials or user-context token).
func (h *HoldoffClient) Get(ctx context.Context, bearer, id string) (*Hold, error) {
	var hold Hold
	if err := h.client.do(ctx, "GET", "/v1/auth/holds/"+id, bearer, "", nil, &hold); err != nil {
		return nil, err
	}
	return &hold, nil
}

// Capture performs capture. amount == "" means full capture.
// overrides is optional; if set, must sum to amount.
func (h *HoldoffClient) Capture(ctx context.Context, holdID, amount string, overrides []Split, idemKey string) (*Hold, error) {
	bearer, err := h.client.OAuth.TokenForClientCredentials(ctx)
	if err != nil {
		return nil, err
	}
	if idemKey == "" {
		return nil, errors.New("basst: IdempotencyKey required for Capture")
	}
	body := map[string]any{}
	if amount != "" {
		body["amount"] = amount
	}
	if len(overrides) > 0 {
		body["splits"] = overrides
	}
	var hold Hold
	if err := h.client.do(ctx, "POST", "/v1/auth/holds/"+holdID+"/capture", bearer, idemKey, body, &hold); err != nil {
		return nil, err
	}
	return &hold, nil
}

// Void releases the unfunded remainder.
func (h *HoldoffClient) Void(ctx context.Context, holdID, reason, idemKey string) (*Hold, error) {
	bearer, err := h.client.OAuth.TokenForClientCredentials(ctx)
	if err != nil {
		return nil, err
	}
	if idemKey == "" {
		return nil, errors.New("basst: IdempotencyKey required for Void")
	}
	body := map[string]any{"reason": reason}
	var hold Hold
	if err := h.client.do(ctx, "POST", "/v1/auth/holds/"+holdID+"/void", bearer, idemKey, body, &hold); err != nil {
		return nil, err
	}
	return &hold, nil
}

// Extend bumps expires_at by addSeconds.
func (h *HoldoffClient) Extend(ctx context.Context, holdID string, addSeconds int) (*Hold, error) {
	bearer, err := h.client.OAuth.TokenForClientCredentials(ctx)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"expires_in_seconds": addSeconds}
	var hold Hold
	if err := h.client.do(ctx, "PATCH", "/v1/auth/holds/"+holdID+"/extend", bearer, "", body, &hold); err != nil {
		return nil, err
	}
	return &hold, nil
}

// vendorClientIDFromBearer is a stub: the vendor id is currently
// extracted from the calling SDK's config (passed in NewClient). For
// the v0 of the SDK we leave it as a placeholder; a fuller version would
// keep ClientID on the OAuthClient and read it from there.
func vendorClientIDFromBearer(_ string) string {
	return ""
}
