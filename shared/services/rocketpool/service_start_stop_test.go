package rocketpool

import "testing"

func TestComposeArgs(t *testing.T) {
	for _, tc := range []struct {
		name, command string
		services      []string
		want          string
	}{
		{"start all", "up -d --remove-orphans --quiet-pull", nil, "up -d --remove-orphans --quiet-pull"},
		{"start one", "up -d --remove-orphans --quiet-pull", []string{"grafana"}, "up -d --remove-orphans --quiet-pull grafana"},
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
