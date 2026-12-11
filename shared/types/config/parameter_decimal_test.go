package config

import (
	"testing"

	"github.com/shopspring/decimal"
)

func newDecimalParam() *Parameter {
	return &Parameter{
		ID:            "fee",
		Type:          ParameterType_Decimal,
		DecimalPlaces: 9,
		Default:       map[Network]any{Network_All: decimal.NewFromInt(2)},
	}
}

func TestDecimalParameterRoundTrip(t *testing.T) {
	p := newDecimalParam()
	if err := p.Deserialize(map[string]string{"fee": "1.123456789"}, Network("mainnet")); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	p.Serialize(out)
	if out["fee"] != "1.123456789" {
		t.Fatalf("serialized %q", out["fee"])
	}
}

func TestDecimalParameterLoadsLegacyFloats(t *testing.T) {
	p := newDecimalParam()
	// Older versions saved float64 values, which can carry binary noise or use exponents
	for in, want := range map[string]string{"0.30000000000000004": "0.3", "1e-05": "0.00001", "2": "2"} {
		if err := p.Deserialize(map[string]string{"fee": in}, Network("mainnet")); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got := p.DecimalValue(); !got.Equal(decimal.RequireFromString(want)) {
			t.Fatalf("%s: got %s, want %s", in, got, want)
		}
	}
	if err := p.Deserialize(map[string]string{"fee": "-1"}, Network("mainnet")); err == nil {
		t.Fatal("negative value should not load")
	}
}

func TestDecimalParameterParseIsStrict(t *testing.T) {
	p := newDecimalParam()
	if _, err := p.ParseDecimal("1.0000000001"); err == nil {
		t.Fatal("expected too-many-decimals error")
	}
	if _, err := p.ParseDecimal("-1"); err == nil {
		t.Fatal("expected negative error")
	}
	if d, err := p.ParseDecimal(" 1.5 "); err != nil || !d.Equal(decimal.RequireFromString("1.5")) {
		t.Fatalf("got %s, %v", d, err)
	}
}

func TestDecimalParameterChangeNetwork(t *testing.T) {
	p := newDecimalParam()
	p.Default[Network("testnet")] = decimal.NewFromInt(5)
	// A value equal to (but not the same pointer as) the old default should follow the new default
	p.Value = decimal.RequireFromString("2.0")
	p.ChangeNetwork(Network("mainnet"), Network("testnet"))
	if !p.DecimalValue().Equal(decimal.NewFromInt(5)) {
		t.Fatalf("got %s, want 5", p.DecimalValue())
	}
}
