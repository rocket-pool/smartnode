package config

import "testing"

func newRegexParam(current any) *Parameter {
	return &Parameter{
		ID:         "secret",
		Type:       ParameterType_String,
		Regex:      "^[A-Za-z0-9+/]{28}$",
		CanBeBlank: false,
		Value:      current,
		Default:    map[Network]any{Network_All: ""},
	}
}

// Regression: Deserialize checked the parameter's previous Value instead of
// the incoming value, so an invalid saved value was accepted whenever the
// current value was blank, and clearing a value was rejected whenever the
// current value was non-blank.
func TestStringParameterRegexChecksIncomingValue(t *testing.T) {
	p := newRegexParam("")
	if err := p.Deserialize(map[string]string{"secret": "not-a-valid-key"}, Network_All); err == nil {
		t.Fatal("invalid value accepted when current value was blank")
	}

	p = newRegexParam("AAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	if err := p.Deserialize(map[string]string{"secret": ""}, Network_All); err != nil {
		t.Fatalf("blank value should fall back to default, got %v", err)
	}
	if p.Value != "" {
		t.Fatalf("got %q, want default empty value", p.Value)
	}

	p = newRegexParam("")
	valid := "AAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if err := p.Deserialize(map[string]string{"secret": valid}, Network_All); err != nil {
		t.Fatal(err)
	}
	if p.Value != valid {
		t.Fatalf("got %q, want %q", p.Value, valid)
	}
}
