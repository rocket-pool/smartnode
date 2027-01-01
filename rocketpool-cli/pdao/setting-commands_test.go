package pdao

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

// Runs 'rocketpool pdao propose setting' and returns the setting that it would propose
func runSettingCommand(t *testing.T, args ...string) (api.PDAOBatchSetting, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "batch.json")
	app := &cli.Command{Name: "rocketpool"}
	RegisterCommands(app, "pdao", nil)

	command := append([]string{"rocketpool", "pdao", "propose", "setting"}, args[:2]...)
	command = append(command, "--yes", "--to-json", path)
	if err := app.Run(context.Background(), append(command, args[2:]...)); err != nil {
		return api.PDAOBatchSetting{}, err
	}
	settings, err := readBatchSettingsFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(settings) != 1 {
		t.Fatalf("got %d settings, want 1", len(settings))
	}
	return settings[0], nil
}

// Every command has to propose its own setting, with a value of the type that the contract expects
func TestSettingCommandsProposeTheirSetting(t *testing.T) {
	proposedBy := map[[2]string]string{}
	for _, group := range settingGroups {
		for _, setting := range group.settings {
			if setting.command != nil {
				continue
			}
			t.Run(group.name+"/"+setting.name, func(t *testing.T) {
				settingType, err := protocol.GetProposalSettingType(group.contract, setting.path)
				if err != nil {
					t.Fatal(err)
				}
				typeName := protocol.ProposalSettingTypeName(settingType)

				value, want := "1", "1"
				switch {
				case typeName == protocol.ProposalSettingTypeNameBool:
					value, want = "yes", "true"
				case setting.usage == durationUsage:
					value, want = "1h30m", "5400"
				case setting.raw || setting.usage == floatEthUsage:
					want = "1000000000000000000"
				}

				expected := api.PDAOBatchSetting{Contract: group.contract, Setting: setting.path, Type: typeName, Value: want}
				for _, name := range []string{setting.name, setting.alias} {
					got, err := runSettingCommand(t, group.name, name, value)
					if err != nil {
						t.Fatal(err)
					}
					if got != expected {
						t.Errorf("%s: got %+v, want %+v", name, got, expected)
					}
				}

				key := [2]string{group.contract, setting.path}
				if other, exists := proposedBy[key]; exists {
					t.Errorf("%s is also proposed by %s", setting.path, other)
				}
				proposedBy[key] = group.name + " " + setting.name
			})
		}
	}
}

func TestSettingCommandNamesAreUnique(t *testing.T) {
	var check func(path string, commands []*cli.Command)
	check = func(path string, commands []*cli.Command) {
		seen := map[string]bool{}
		for _, command := range commands {
			for _, name := range command.Names() {
				if name == "" || seen[name] {
					t.Errorf("%s has an empty or repeated name or alias: %q", path, name)
				}
				seen[name] = true
			}
			check(path+" "+command.Name, command.Commands)
		}
	}
	check("setting", createSettingCommands())
}

func TestSettingCommandValues(t *testing.T) {
	const invalid = ""
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"bool true", []string{"auction", "is-create-lot-enabled", "true"}, "true"},
		{"bool no", []string{"auction", "is-create-lot-enabled", "no"}, "false"},
		{"bool number", []string{"auction", "is-create-lot-enabled", "1"}, invalid},
		{"duration", []string{"auction", "lot-duration", "1h30m5s"}, "5405"},
		{"duration without a unit", []string{"auction", "lot-duration", "60"}, invalid},
		{"uint", []string{"network", "reth-deposit-delay", "7"}, "7"},
		{"uint zero", []string{"network", "reth-deposit-delay", "0"}, invalid},
		{"uint decimal", []string{"network", "reth-deposit-delay", "1.5"}, invalid},
		{"amount over 1", []string{"auction", "lot-minimum-eth-value", "1.5"}, "1500000000000000000"},
		{"amount in wei", []string{"auction", "lot-minimum-eth-value", "--raw", "7"}, "7"},
		{"amount in wei with decimals", []string{"auction", "lot-minimum-eth-value", "--raw", "1.5"}, invalid},
		{"amount without a wei option", []string{"megapool", "dissolve-penalty", "--raw", "7"}, invalid},
		{"fraction", []string{"network", "voter-share", "0.25"}, "250000000000000000"},
		{"fraction over 1", []string{"network", "voter-share", "1.5"}, invalid},
		{"fraction in wei", []string{"network", "voter-share", "--raw", "7"}, "7"},
		{"percentage over 100%", []string{"node", "max-stake-for-voting-power", "1.5"}, "1500000000000000000"},
		{"no value", []string{"network", "voter-share"}, invalid},
		{"two values", []string{"network", "voter-share", "0.1", "0.2"}, invalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := runSettingCommand(t, tt.args...)
			if (err != nil) != (tt.want == invalid) {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Value != tt.want {
				t.Errorf("got %q, want %q", got.Value, tt.want)
			}
		})
	}
}

func TestAllowListedControllersAddressListFlag(t *testing.T) {
	const addresses = "0x0000000000000000000000000000000000000001,0x0000000000000000000000000000000000000002"
	for _, flag := range []string{"--addressList", "-a"} {
		t.Run(flag, func(t *testing.T) {
			// Parse the flags without running the real action, which needs a node
			command := *allowListedControllersCommand
			var got string
			command.Action = func(_ context.Context, c *cli.Command) error {
				got = c.String("addressList")
				return nil
			}
			if err := command.Run(context.Background(), []string{command.Name, flag, addresses}); err != nil {
				t.Fatal(err)
			}
			if got != addresses {
				t.Errorf("got %q, want %q", got, addresses)
			}
		})
	}
}
