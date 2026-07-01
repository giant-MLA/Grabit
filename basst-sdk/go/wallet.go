package basst

import (
	"context"
	"errors"
)

// Account mirrors the wire shape of basst.wallet_accounts.
type Account struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
	Balance  string `json:"balance"`
	Reserved string `json:"reserved"`
	Status   string `json:"status"`
	Version  int64  `json:"version"`
}

// WalletClient is the SDK surface for /v1/wallet/* endpoints.
type WalletClient struct{ client *Client }

// ListAccounts returns every wallet for the user (one per currency).
// bearer: a user-context access token.
func (w *WalletClient) ListAccounts(ctx context.Context, bearer string) ([]Account, error) {
	var env struct {
		Accounts []Account `json:"accounts"`
	}
	if err := w.client.do(ctx, "GET", "/v1/wallet/accounts", bearer, "", nil, &env); err != nil {
		return nil, err
	}
	return env.Accounts, nil
}

// GetAccount returns one (user, currency) wallet.
func (w *WalletClient) GetAccount(ctx context.Context, bearer, currency string) (*Account, error) {
	var a Account
	if err := w.client.do(ctx, "GET", "/v1/wallet/accounts/"+currency, bearer, "", nil, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

// TopUpRequest is the body for POST /v1/wallet/topup.
type TopUpRequest struct {
	UserID   string
	Currency string
	Amount   string
	Source   string // vendor-issued payment ref (MOBILE_MONEY / BANK / CARD)
	Ref      string
	IdemKey  string
}

// TopUp credits the user's wallet. Uses a server-to-server client_credentials
// token (Holdoff + TopUp both run with that token, not a user-context token).
func (w *WalletClient) TopUp(ctx context.Context, req TopUpRequest) (*Account, error) {
	bearer, err := w.client.OAuth.TokenForClientCredentials(ctx)
	if err != nil {
		return nil, err
	}
	body := map[string]any{
		"amount":   req.Amount,
		"currency": req.Currency,
		"source":   map[string]string{"type": req.Source, "ref": req.Ref},
	}
	var a Account
	err = w.client.do(ctx, "POST", "/v1/wallet/topup", bearer, req.IdemKey, body, &a)
	if err != nil {
		var be *BASSTError
		if errors.As(err, &be) && be.Code == CodeInsufficientFunds {
			return nil, err
		}
		return nil, err
	}
	return &a, nil
}

// Withdraw debits the user's wallet. Requires the user-context scope
// wallet:write and the bearer must be a user-context token.
func (w *WalletClient) Withdraw(ctx context.Context, bearer, currency, amount, idemKey string) (*Account, error) {
	body := map[string]any{"amount": amount, "currency": currency}
	var a Account
	if err := w.client.do(ctx, "POST", "/v1/wallet/withdraw", bearer, idemKey, body, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

// Transfer performs a peer-to-peer wallet transfer.
func (w *WalletClient) Transfer(ctx context.Context, bearer, toUserID, currency, amount, memo, idemKey string) error {
	body := map[string]any{
		"to_user_id": toUserID,
		"amount":     amount,
		"currency":   currency,
		"memo":       memo,
	}
	return w.client.do(ctx, "POST", "/v1/wallet/transfers", bearer, idemKey, body, nil)
}

// StatementRow is the wire shape of basst.wallet_ledger.
type StatementRow struct {
	ID                 int64   `json:"id"`
	HoldID             *string `json:"hold_id"`
	TransferID         *string `json:"transfer_id"`
	Direction          string  `json:"direction"`
	Amount             string  `json:"amount"`
	Currency           string  `json:"currency"`
	Kind               string  `json:"kind"`
	CounterpartyUserID *string `json:"counterparty_user_id"`
	BalanceAfter       string  `json:"balance_after"`
	ReservedAfter      string  `json:"reserved_after"`
	CreatedAt          string  `json:"created_at"`
}

// Statement returns a paginated ledger view.
func (w *WalletClient) Statement(ctx context.Context, bearer, currency string, afterID int64, limit int) ([]StatementRow, error) {
	q := make([]byte, 0, 64)
	q = append(q, "/v1/wallet/statements?"...)
	if currency != "" {
		q = append(q, "currency="...)
		q = append(q, currency...)
		q = append(q, '&')
	}
	if afterID > 0 {
		q = append(q, "after_id="...)
		q = append(q, itoa(afterID)...)
		q = append(q, '&')
	}
	if limit > 0 {
		q = append(q, "limit="...)
		q = append(q, itoa(int64(limit))...)
	}
	// Strip trailing &.
	if len(q) > 0 && q[len(q)-1] == '&' {
		q = q[:len(q)-1]
	}
	var env struct {
		Rows []StatementRow `json:"rows"`
	}
	if err := w.client.do(ctx, "GET", string(q), bearer, "", nil, &env); err != nil {
		return nil, err
	}
	return env.Rows, nil
}

// itoa is a tiny strconv-free int formatting helper; avoids an extra import.
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
