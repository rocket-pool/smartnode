package config

import "testing"

// Mirrors the Bitfly/beaconcha.in secret parameter, the only parameter with a
// Regex: a 28-character Base64 string with an empty default.
func newRegexStringParam(currentValue string) *Parameter {
	return &Parameter{
		ID:         "bitflySecret",
		Type:       ParameterType_String,
		Default:    map[Network]any{Network_All: ""},
		Regex:      "^[A-Za-z0-9+/]{28}$",
		CanBeBlank: false,
		Value:      currentValue,
	}
}

func TestStringParameterRegexValidation(t *testing.T) {
	// On the real load path the parameter still holds its default ("") when
	// Deserialize runs, so validation must look at the stored value.
	p := newRegexStringParam("")
	if err := p.Deserialize(map[string]string{"bitflySecret": "not-a-valid-key!!"}, Network("mainnet")); err == nil {
		t.Fatal("malformed value should not load")
	}

	p = newRegexStringParam("")
	if err := p.Deserialize(map[string]string{"bitflySecret": "ABCDEFGHIJKLMNOPQRSTUVWXYZab"}, Network("mainnet")); err != nil {
		t.Fatalf("valid value should load: %v", err)
	}
	if p.Value != "ABCDEFGHIJKLMNOPQRSTUVWXYZab" {
		t.Fatalf("got value %q", p.Value)
	}

	// A blank stored value falls back to the default instead of failing the regex.
	p = newRegexStringParam("")
	if err := p.Deserialize(map[string]string{"bitflySecret": ""}, Network("mainnet")); err != nil {
		t.Fatalf("blank value should load: %v", err)
	}
	if p.Value != "" {
		t.Fatalf("got value %q, want default", p.Value)
	}

	// A blank stored value must also load when the current value is non-empty.
	p = newRegexStringParam("ABCDEFGHIJKLMNOPQRSTUVWXYZab")
	if err := p.Deserialize(map[string]string{"bitflySecret": ""}, Network("mainnet")); err != nil {
		t.Fatalf("blank value should load over a non-empty current value: %v", err)
	}
}
