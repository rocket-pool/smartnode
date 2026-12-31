package node

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/goccy/go-json"

	"github.com/rocket-pool/smartnode/shared/services/config"
	rprewards "github.com/rocket-pool/smartnode/shared/services/rewards"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

// Starts a fake node daemon that reports two unusable rewards tree files and
// points the CLI at it. The returned function lists the intervals downloaded.
func startRewardsDaemon(t *testing.T) func() []string {
	t.Helper()
	var lock sync.Mutex
	downloaded := []string{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var response any = api.APIResponse{Status: "success"}
		switch r.URL.Path {
		case "/api/service/get-client-status":
			status := api.ClientStatusResponse{Status: "success"}
			status.EcManagerStatus.PrimaryClientStatus.IsSynced = true
			status.BcManagerStatus.PrimaryClientStatus.IsSynced = true
			response = status
		case "/api/node/get-rewards-info":
			response = api.NodeGetRewardsInfoResponse{
				Status:     "success",
				Registered: true,
				InvalidIntervals: []rprewards.IntervalInfo{
					{Index: 3},
					{Index: 4, TreeFileExists: true},
				},
			}
		case "/api/network/download-rewards-file":
			lock.Lock()
			downloaded = append(downloaded, r.FormValue("interval"))
			lock.Unlock()
		}
		_ = json.NewEncoder(w).Encode(response)
	}))
	t.Cleanup(server.Close)

	_, portString, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.ParseUint(portString, 10, 16)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cfg, err := config.NewRocketPoolConfig(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	cfg.IsCLI = true // keeps the API token file inside dir, as the CLI does
	cfg.Api.ApiPort.Value = uint16(port)
	if err := cfg.Save(dir, rocketpool.SettingsFile); err != nil {
		t.Fatal(err)
	}

	previous := rocketpool.Defaults
	rocketpool.SetDefaults(rocketpool.Globals{ConfigPath: dir})
	t.Cleanup(func() { rocketpool.SetDefaults(previous) })

	return func() []string {
		lock.Lock()
		defer lock.Unlock()
		return slices.Clone(downloaded)
	}
}

// Replaces stdin with a pipe holding the given input.
func setStdin(t *testing.T, input string) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteString(input); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	previous := os.Stdin
	os.Stdin = reader
	t.Cleanup(func() {
		os.Stdin = previous
		_ = reader.Close()
	})
}

func TestGetRewardsDownloadsMissingTrees(t *testing.T) {
	tests := []struct {
		name  string
		yes   bool
		input string
		want  []string
	}{
		{name: "confirmed at the prompt", input: "y\n", want: []string{"3", "4"}},
		{name: "declined at the prompt", input: "n\n", want: []string{}},
		// The "n" is only read if the command prompts despite --yes.
		{name: "--yes skips the prompt", yes: true, input: "n\n", want: []string{"3", "4"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			downloaded := startRewardsDaemon(t)
			setStdin(t, test.input)

			if err := getRewards(test.yes); err != nil {
				t.Fatal(err)
			}
			if got := downloaded(); !slices.Equal(got, test.want) {
				t.Errorf("downloaded intervals %v, want %v", got, test.want)
			}
		})
	}
}
