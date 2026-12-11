package units

import (
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// ErrTooManyDecimals is returned when a value has more fractional digits than
// its unit (or token) can represent. Values are rejected rather than rounded so
// the amount the user typed is exactly the amount that is used.
var ErrTooManyDecimals = errors.New("too many decimal places")

// parseDecimal parses a base-10 string exactly, rejecting values that can't be
// represented with maxPlaces fractional digits.
func parseDecimal(value string, maxPlaces int32) (decimal.Decimal, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return decimal.Zero, fmt.Errorf("empty value")
	}
	d, err := decimal.NewFromString(trimmed)
	if err != nil {
		return decimal.Zero, fmt.Errorf("not a valid number")
	}
	if !d.Equal(d.Truncate(maxPlaces)) {
		return decimal.Zero, fmt.Errorf("%w (at most %d allowed)", ErrTooManyDecimals, maxPlaces)
	}
	return d, nil
}

// ParseEth parses an exact ETH (or 18-decimal token) amount, e.g. "1.5".
func ParseEth(value string) (Eth, error) {
	d, err := parseDecimal(value, ethExp)
	return Eth{d}, err
}

// ParseGwei parses an exact gwei amount, e.g. "0.25".
func ParseGwei(value string) (Gwei, error) {
	d, err := parseDecimal(value, gweiExp)
	return Gwei{d}, err
}

// ParseWei parses a whole number of wei.
func ParseWei(value string) (Wei, error) {
	d, err := parseDecimal(value, weiExp)
	return Wei{d.Round(0)}, err
}

// ParseRatio parses a fraction, e.g. "0.05" for 5%.
func ParseRatio(value string) (Ratio, error) {
	d, err := parseDecimal(value, ratioExp)
	return Ratio{d}, err
}

// ParsePercent parses a percentage, e.g. "5" or "12.5", into a Ratio.
func ParsePercent(value string) (Ratio, error) {
	d, err := parseDecimal(value, ratioExp-2)
	return Ratio{d.Shift(-2)}, err
}

// ParseTokenAmount parses a human-readable amount of a token with the given
// number of decimals and returns it in the token's base units.
func ParseTokenAmount(value string, decimals uint8) (Wei, error) {
	d, err := parseDecimal(value, int32(decimals))
	if err != nil {
		return Wei{}, err
	}
	return Wei{d.Shift(int32(decimals)).Round(0)}, nil
}

// TokenAmountFromDecimal converts a human-readable amount of a token with the
// given number of decimals to the token's base units. Amounts with more decimal
// places than the token supports are rejected rather than rounded.
func TokenAmountFromDecimal(amount decimal.Decimal, decimals uint8) (Wei, error) {
	if !amount.Equal(amount.Truncate(int32(decimals))) {
		return Wei{}, fmt.Errorf("%w (at most %d allowed)", ErrTooManyDecimals, decimals)
	}
	return Wei{amount.Shift(int32(decimals)).Round(0)}, nil
}

// TokenAmountToDecimal converts an amount in a token's base units to its
// human-readable value, exactly.
func TokenAmountToDecimal(amount Wei, decimals uint8) decimal.Decimal {
	return amount.Shift(-int32(decimals))
}
