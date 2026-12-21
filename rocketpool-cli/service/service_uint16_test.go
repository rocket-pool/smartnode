package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/urfave/cli/v3"

	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

// Headless config flags for uint16 parameters must reject values above
// 65535 instead of silently truncating them (e.g. port 70000 -> 4464).
func TestUpdateConfigParamFromCliArgUint16Range(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   uint
		want    uint16
		wantErr bool
	}{
		{"zero", 0, 0, false},
		{"typical port", 8545, 8545, false},
		{"max uint16", 65535, 65535, false},
		{"one above max", 65536, 0, true},
		{"port above max", 70000, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			param := &cfgtypes.Parameter{
				ID:    "httpPort",
				Name:  "HTTP Port",
				Type:  cfgtypes.ParameterType_Uint16,
				Value: uint16(8545),
			}
			var updateErr error
			command := &cli.Command{
				Flags: []cli.Flag{
					&cli.UintFlag{Name: "executionCommon-httpPort"},
				},
				Action: func(_ context.Context, c *cli.Command) error {
					updateErr = updateConfigParamFromCliArg(c, "executionCommon", param, nil)
					return nil
				},
			}
			args := []string{"test", fmt.Sprintf("--executionCommon-httpPort=%d", tc.value)}
			if err := command.Run(context.Background(), args); err != nil {
				t.Fatalf("command run failed: %v", err)
			}
			if tc.wantErr {
				if updateErr == nil {
					t.Fatalf("value %d: expected error, got param value %v", tc.value, param.Value)
				}
				if param.Value != uint16(8545) {
					t.Fatalf("value %d: param must stay unchanged on error, got %v", tc.value, param.Value)
				}
				return
			}
			if updateErr != nil {
				t.Fatalf("value %d: unexpected error: %v", tc.value, updateErr)
			}
			if param.Value != tc.want {
				t.Fatalf("value %d: got %v, want %d", tc.value, param.Value, tc.want)
			}
		})
	}
}
