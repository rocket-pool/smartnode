package units

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"
)

func TestParseEth(t *testing.T) {
	tests := []struct {
		in      string
		wantWei string
		tooMany bool
		invalid bool
	}{
		{in: "1", wantWei: "1000000000000000000"},
		{in: " 1.5 ", wantWei: "1500000000000000000"},
		{in: "0.000000000000000001", wantWei: "1"},
		{in: "1.123456789012345678", wantWei: "1123456789012345678"},
		{in: "123456789012345678901234.5", wantWei: "123456789012345678901234500000000000000000"},
		{in: "1.0000000000000000000", wantWei: "1000000000000000000"}, // trailing zeros are fine
		{in: "-2", wantWei: "-2000000000000000000"},
		{in: "0.0000000000000000001", tooMany: true},
		{in: "1.1234567890123456789", tooMany: true},
		{in: "", invalid: true},
		{in: "abc", invalid: true},
		{in: "1,5", invalid: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseEth(tt.in)
			switch {
			case tt.tooMany:
				if !errors.Is(err, ErrTooManyDecimals) {
					t.Fatalf("want ErrTooManyDecimals, got %v", err)
				}
			case tt.invalid:
				if err == nil || errors.Is(err, ErrTooManyDecimals) {
					t.Fatalf("want parse error, got %v", err)
				}
			default:
				if err != nil {
					t.Fatal(err)
				}
				if s := got.ToWei().String(); s != tt.wantWei {
					t.Fatalf("wei = %s, want %s", s, tt.wantWei)
				}
			}
		})
	}
}

func TestParseGweiAndWei(t *testing.T) {
	g, err := ParseGwei("1.000000001")
	if err != nil || g.ToWei().String() != "1000000001" {
		t.Fatalf("ParseGwei = %v, %v", g, err)
	}
	if _, err := ParseGwei("1.0000000001"); !errors.Is(err, ErrTooManyDecimals) {
		t.Fatalf("want ErrTooManyDecimals, got %v", err)
	}
	w, err := ParseWei("123456789012345678901234567890")
	if err != nil || w.String() != "123456789012345678901234567890" {
		t.Fatalf("ParseWei = %v, %v", w, err)
	}
	if _, err := ParseWei("1.5"); !errors.Is(err, ErrTooManyDecimals) {
		t.Fatalf("want ErrTooManyDecimals, got %v", err)
	}
}

func TestParseTokenAmount(t *testing.T) {
	got, err := ParseTokenAmount("1.2345678901", 10)
	if err != nil || got.String() != "12345678901" {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := ParseTokenAmount("1.23456789012", 10); !errors.Is(err, ErrTooManyDecimals) {
		t.Fatalf("want ErrTooManyDecimals, got %v", err)
	}
	if _, err := ParseTokenAmount("1.5", 0); !errors.Is(err, ErrTooManyDecimals) {
		t.Fatalf("want ErrTooManyDecimals, got %v", err)
	}
	if s := TokenAmountToDecimal(got, 10).String(); s != "1.2345678901" {
		t.Fatalf("TokenAmountToDecimal = %s", s)
	}
}

func TestRatio(t *testing.T) {
	r, err := ParseRatio("0.05")
	if err != nil {
		t.Fatal(err)
	}
	if r.ToWei().String() != "50000000000000000" {
		t.Fatalf("ToWei = %s", r.ToWei())
	}
	p, err := ParsePercent("5")
	if err != nil || p.Cmp(r) != 0 {
		t.Fatalf("ParsePercent = %v, %v", p, err)
	}
	if _, err := ParsePercent("0.0000000000000001"); err != nil {
		t.Fatalf("16 places of a percent should fit in a ratio: %v", err)
	}
	if _, err := ParsePercent("0.00000000000000001"); !errors.Is(err, ErrTooManyDecimals) {
		t.Fatalf("want ErrTooManyDecimals, got %v", err)
	}
	if !r.Percent().Equal(p.Percent()) || r.Percent().String() != "5" {
		t.Fatalf("Percent = %s", r.Percent())
	}

	onChain := RatioFromBigInt(big.NewInt(140000000000000000)) // 14%
	if onChain.String() != "0.14" {
		t.Fatalf("RatioFromBigInt = %s", onChain)
	}
	if onChain.BigInt().String() != "140000000000000000" {
		t.Fatalf("BigInt = %s", onChain.BigInt())
	}

	// Of truncates like Solidity's a * b / 1e18
	third := NewRatio(1, 3)
	if got := third.Of(WeiFromUint64(10)); got.String() != "3" {
		t.Fatalf("Of = %s", got)
	}
	if got := fmt.Sprintf("%.4f", third); got != "0.3333" {
		t.Fatalf("format = %s", got)
	}
}

func TestTruncate(t *testing.T) {
	e, _ := ParseEth("1.9999999")
	if got := fmt.Sprintf("%.6f", e.Truncate(6)); got != "1.999999" {
		t.Fatalf("Truncate = %s", got)
	}
	if got := fmt.Sprintf("%.6f", e); got != "2.000000" {
		t.Fatalf("%%.6f should round, got %s", got)
	}
}

func TestTokenAmountFromDecimal(t *testing.T) {
	d, _ := ParseEth("1.5")
	w, err := TokenAmountFromDecimal(d.Decimal, 6)
	if err != nil || w.String() != "1500000" {
		t.Fatalf("got %v, %v", w, err)
	}
	d, _ = ParseEth("1.1234567")
	if _, err := TokenAmountFromDecimal(d.Decimal, 6); !errors.Is(err, ErrTooManyDecimals) {
		t.Fatalf("want ErrTooManyDecimals, got %v", err)
	}
}

func TestDisplayHelpers(t *testing.T) {
	r, _ := ParseRatio("0.051234")
	if got := fmt.Sprintf("%.2f%%", Percent(r.Decimal)); got != "5.12%" {
		t.Fatalf("Percent = %s", got)
	}
	e, _ := ParseEth("1.0000001")
	if got := fmt.Sprintf("%.6f", e.Ceil(6)); got != "1.000001" {
		t.Fatalf("Ceil = %s", got)
	}
	if got := fmt.Sprintf("%.6f", e.Truncate(6)); got != "1.000000" {
		t.Fatalf("Truncate = %s", got)
	}
	if got := fmt.Sprintf("%f", Number{}); got != "0.000000" {
		t.Fatalf("Number = %s", got)
	}
}

// A new CLI must be able to read responses from an older daemon, which sent
// amounts as *big.Int (bare JSON numbers) rather than quoted strings.
func TestWeiDecodesLegacyJSONNumbers(t *testing.T) {
	var v struct{ A, B Wei }
	if err := json.Unmarshal([]byte(`{"A":1234567890123456789012,"B":"42"}`), &v); err != nil {
		t.Fatal(err)
	}
	if v.A.String() != "1234567890123456789012" || v.B.String() != "42" {
		t.Fatalf("got %s, %s", v.A, v.B)
	}
}

// Request values sent to an older daemon must stay plain integers or plain decimals (no exponents).
func TestWireStringsArePlain(t *testing.T) {
	e, _ := ParseEth("1.5")
	g, _ := ParseGwei("0.000000001")
	r, _ := ParseRatio("0.05")
	for _, s := range []string{e.ToWei().String(), g.ToWei().String(), r.ToWei().String(), r.String(), g.String()} {
		if strings.ContainsAny(s, "eE") {
			t.Fatalf("exponent in wire value %q", s)
		}
	}
	if e.ToWei().String() != "1500000000000000000" || g.ToWei().String() != "1" {
		t.Fatalf("got %s, %s", e.ToWei(), g.ToWei())
	}
}
