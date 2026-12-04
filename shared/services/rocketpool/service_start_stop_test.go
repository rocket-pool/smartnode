package rocketpool

import "testing"

func TestComposeArgs(t *testing.T) {
	for _, tc := range []struct {
		name, command string
		services      []string
		want          string
	}{
		{"stop all", "stop", nil, "stop"},
		{"stop empty list", "stop", []string{}, "stop"},
		{"stop several", "stop", []string{"grafana", "prometheus"}, "stop grafana prometheus"},
		{"name needs quotes", "stop", []string{"grafana; rm -rf /"}, "stop 'grafana; rm -rf /'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := composeArgs(tc.command, tc.services); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStartArgs(t *testing.T) {
	for _, tc := range []struct {
		name     string
		services []string
		want     string
	}{
		{"start all", nil, "up -d --remove-orphans --quiet-pull"},
		{"start all, empty list", []string{}, "up -d --remove-orphans --quiet-pull"},
		{"start one leaves orphans alone", []string{"grafana"}, "up -d --quiet-pull grafana"},
		{"start several", []string{"eth2", "validator"}, "up -d --quiet-pull eth2 validator"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := startArgs(tc.services); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
