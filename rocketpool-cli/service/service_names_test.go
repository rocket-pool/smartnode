package service

import (
	"slices"
	"testing"
)

func TestResolveServiceNames(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []string
		want []string
	}{
		{"none", nil, []string{}},
		{"compose names unchanged", []string{"eth1", "eth2", "validator", "grafana"}, []string{"eth1", "eth2", "validator", "grafana"}},
		{"execution aliases", []string{"ec", "el", "execution"}, []string{"eth1", "eth1", "eth1"}},
		{"consensus aliases", []string{"cc", "cl", "bc", "bn", "beacon", "consensus"}, []string{"eth2", "eth2", "eth2", "eth2", "eth2", "eth2"}},
		{"validator alias", []string{"vc"}, []string{"validator"}},
		{"mixed", []string{"grafana", "cc", "prometheus"}, []string{"grafana", "eth2", "prometheus"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveServiceNames(tc.in); !slices.Equal(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStartsValidator(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []string
		want bool
	}{
		{"full start", nil, true},
		{"full start, empty list", []string{}, true},
		{"grafana only", []string{"grafana"}, false},
		{"clients without validator", []string{"eth1", "eth2"}, false},
		{"validator", []string{"grafana", "validator"}, true},
		{"vc alias", resolveServiceNames([]string{"vc"}), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := startsValidator(tc.in); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
