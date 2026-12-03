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
