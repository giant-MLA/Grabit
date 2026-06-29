package services

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/shopspring/decimal"
)

// decimal helpers using shopspring/decimal for safe arithmetic.
// We keep values in PG as text/decimal — all wallet math is exact.

// decimalAdd returns a+b as a fixed-point string.
func decimalAdd(a, b string) (string, error) {
	da, err := decimal.NewFromString(a)
	if err != nil {
		return "", fmt.Errorf("invalid decimal %q: %w", a, err)
	}
	db, err := decimal.NewFromString(b)
	if err != nil {
		return "", fmt.Errorf("invalid decimal %q: %w", b, err)
	}
	return da.Add(db).StringFixed(4), nil
}

// decimalSub returns a-b fixed.
func decimalSub(a, b string) (string, error) {
	da, err := decimal.NewFromString(a)
	if err != nil {
		return "", fmt.Errorf("invalid decimal %q: %w", a, err)
	}
	db, err := decimal.NewFromString(b)
	if err != nil {
		return "", fmt.Errorf("invalid decimal %q: %w", b, err)
	}
	return da.Sub(db).StringFixed(4), nil
}

func decimalGreaterEqual(a, b string) (bool, error) {
	da, err := decimal.NewFromString(a)
	if err != nil {
		return false, fmt.Errorf("invalid decimal %q: %w", a, err)
	}
	db, err := decimal.NewFromString(b)
	if err != nil {
		return false, fmt.Errorf("invalid decimal %q: %w", b, err)
	}
	return da.GreaterThanOrEqual(db), nil
}

// safeBigInt is a big.Int implementer for driver. Not used externally.
type safeBigInt struct{ big.Int }

func (safeBigInt) Value() (driver.Value, error) { return nil, nil }
func (safeBigInt) Scan(v interface{}) error     { return errors.New("unused") }

// stripQuotes trims surrounding quotes – GORM sometimes returns quoted strings.
func stripQuotes(s string) string { return strings.Trim(s, `"`) }
