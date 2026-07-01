package basst

import "fmt"

// BASSTError is the typed error returned by every SDK call that hits
// BASST. The wire is {error:{code, message}}. Plus an HTTP status code.
type BASSTError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *BASSTError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("basst: %s: %s (status=%d)", e.Code, e.Message, e.StatusCode)
	}
	return fmt.Sprintf("basst: status=%d: %s", e.StatusCode, e.Message)
}

// Is returns true for errors.Is comparison against BASSTError sentinel
// codes (e.g. errors.Is(err, &BASSTError{Code: "kyc_cap_exceeded"})).
func (e *BASSTError) Is(target error) bool {
	t, ok := target.(*BASSTError)
	if !ok {
		return false
	}
	return t.Code == e.Code
}

// Sentinel codes vendors typically branch on.
const (
	CodeInvalidCredentials = "invalid_credentials"
	CodeUserExists         = "user_exists"
	CodeAccountSuspended   = "account_suspended"
	CodeLockedOut          = "locked_out"
	CodeInvalidOTP         = "invalid_otp"
	CodeInvalidScope       = "invalid_scope"
	CodeInsufficientFunds  = "insufficient_funds"
	CodeHoldNotFound       = "hold_not_found"
	CodeHoldExpired        = "hold_expired"
	CodeKYCCapExceeded     = "kyc_cap_exceeded"
	CodeIdempotencyConflict = "idempotency_conflict"
	CodeRateLimited        = "rate_limited"
)
