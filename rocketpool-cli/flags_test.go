package main

import (
	"context"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func walkCommands(path string, command *cli.Command, visit func(path string, command *cli.Command)) {
	visit(path, command)
	for _, subcommand := range command.Commands {
		walkCommands(path+" "+subcommand.Name, subcommand, visit)
	}
}

// Aliases have to be in the Aliases field. In urfave/cli v3, a flag named "flag, f" has no alias.
func TestFlagNames(t *testing.T) {
	app := newApp()
	walkCommands(app.Name, app, func(path string, command *cli.Command) {
		seen := map[string]bool{}
		for _, flag := range command.Flags {
			// flag.Names() removes everything after a comma, so read the fields instead
			fields := reflect.ValueOf(flag).Elem()
			names := append([]string{fields.FieldByName("Name").String()}, fields.FieldByName("Aliases").Interface().([]string)...)
			for _, name := range names {
				if name == "" || strings.ContainsAny(name, ", ") {
					t.Errorf("%s: invalid flag name %q", path, name)
				}
				if seen[name] {
					t.Errorf("%s: flag name %q is used twice", path, name)
				}
				seen[name] = true
			}
		}
	})
}

// Some of these are also aliases of global flags: -f is --maxFee and -n is --nonce.
// The command's own flag has to be the one that's set.
func TestFlagAliases(t *testing.T) {
	for _, tt := range []struct {
		command string
		flag    string
		alias   string
		value   string
	}{
		{"minipool delegate-upgrade", "minipool", "-m", "all"},
		{"minipool delegate-upgrade", "include-finalized", "-f", ""},
		{"minipool rescue-dissolved", "minipool", "-m", "0x0000000000000000000000000000000000000001"},
		{"minipool rescue-dissolved", "amount", "-a", "1"},
		{"minipool rescue-dissolved", "no-send", "-n", ""},
		{"megapool notify-final-balance", "no-send", "-n", ""},
	} {
		t.Run(tt.command+" "+tt.alias, func(t *testing.T) {
			app := newApp()
			// Skip the alert check, which creates an API token and contacts the node
			app.Before, app.After = nil, nil
			app.Writer, app.ErrWriter = io.Discard, io.Discard
			ran := false
			walkCommands("", app, func(path string, command *cli.Command) {
				if strings.TrimSpace(path) != tt.command {
					return
				}
				// Check the flags without running the real action
				command.Action = func(_ context.Context, c *cli.Command) error {
					ran = true
					if !c.IsSet(tt.flag) {
						t.Errorf("--%s wasn't set", tt.flag)
					}
					if tt.value != "" && c.String(tt.flag) != tt.value {
						t.Errorf("--%s is %q, want %q", tt.flag, c.String(tt.flag), tt.value)
					}
					for _, global := range []string{"maxFee", "nonce"} {
						if value := c.Root().String(global); value != "" {
							t.Errorf("--%s was set to %q", global, value)
						}
					}
					return nil
				}
			})
			args := append([]string{"rocketpool"}, strings.Fields(tt.command)...)
			args = append(args, tt.alias)
			if tt.value != "" {
				args = append(args, tt.value)
			}
			if err := app.Run(context.Background(), args); err != nil {
				t.Fatal(err)
			}
			if !ran {
				t.Fatal("the command didn't run")
			}
		})
	}
}
