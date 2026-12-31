package cli

import "testing"

func TestValidateTimezoneLocation(t *testing.T) {
	valid := []string{
		"Etc/UTC",
		"Europe/London",
		"America/New_York",
		"America/Argentina/Buenos_Aires",
		"America/Port-au-Prince",
		"America/Blanc-Sablon",
		"Etc/GMT+5",
		"Etc/GMT-14",
	}
	for _, tz := range valid {
		if _, err := ValidateTimezoneLocation("timezone location", tz); err != nil {
			t.Errorf("ValidateTimezoneLocation(%q) returned error: %v", tz, err)
		}
	}

	invalid := []string{
		"",
		"UTC",
		"Europe/",
		"/London",
		"Europe/London/",
		"Europe London",
		"Europe/London;rm",
	}
	for _, tz := range invalid {
		if _, err := ValidateTimezoneLocation("timezone location", tz); err == nil {
			t.Errorf("ValidateTimezoneLocation(%q) returned no error", tz)
		}
	}
}

func TestValidateTokenTypeAddressLength(t *testing.T) {
	valid := "0x1111111111111111111111111111111111111111"
	if got, err := ValidateTokenType("token type", valid); err != nil || got != valid {
		t.Fatalf("valid address: got %q, err %v", got, err)
	}
	for _, in := range []string{"0x", "0x1", "0x1234", valid + "11", "0xZZ11111111111111111111111111111111111111"} {
		if _, err := ValidateTokenType("token type", in); err == nil {
			t.Errorf("ValidateTokenType(%q) returned no error", in)
		}
	}
	for _, in := range []string{"eth", "RPL", "fsrpl", "reth"} {
		if _, err := ValidateTokenType("token type", in); err != nil {
			t.Errorf("ValidateTokenType(%q): %v", in, err)
		}
	}
}
