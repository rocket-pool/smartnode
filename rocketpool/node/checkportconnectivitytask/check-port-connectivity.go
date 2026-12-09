package checkportconnectivitytask

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/rocket-pool/smartnode/shared/services"

	"github.com/fatih/color"

	"github.com/urfave/cli/v3"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/alerting"
	cfg "github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/state"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

const (
	portCheckTimeout = 5 * time.Second
	dnsLookupTimeout = 5 * time.Second
)

// Well-known resolvers addressed by IP to
// avoid a bootstrap DNS lookup.
var publicIPResolvers = []struct {
	addr     string // host:port (IP literal)
	hostname string // special hostname that returns the caller's public IP
}{
	{"208.67.222.222:53", "myip.opendns.com"},                // OpenDNS primary (IPv4)
	{"208.67.220.220:53", "myip.opendns.com"},                // OpenDNS secondary (IPv4)
	{"216.239.32.10:53", "o-o.myaddr.l.google.com"},          // Google ns1 (IPv4)
	{"[2620:119:35::35]:53", "myip.opendns.com"},             // OpenDNS primary (IPv6)
	{"[2620:119:53::53]:53", "myip.opendns.com"},             // OpenDNS secondary (IPv6)
	{"[2001:4860:4860::8888]:53", "o-o.myaddr.l.google.com"}, // Google ns1 (IPv6)
}

// Check port connectivity task
type Task struct {
	c   *cli.Command
	log log.ColorLogger
	cfg *cfg.RocketPoolConfig

	// Track previous state to avoid flooding with repeated alerts
	wasEth1PortOpen  bool
	wasBeaconP2POpen bool

	// Function pointers for network and alerting actions (to facilitate testing)
	getPublicIP                    func() (string, error)
	isPortReachableNATReflection   func(string, uint16) bool
	isPortReachableExternalService func(uint16) (bool, string, error)
	alertEth1P2PPortNotOpen        func(*cfg.RocketPoolConfig, uint16) error
	alertBeaconP2PPortNotOpen      func(*cfg.RocketPoolConfig, uint16) error

	// Wait after Run; nil means task.DefaultCooldown
	cooldown *time.Duration
}

var _ task.Task = (*Task)(nil)

// GetCooldown returns how long the task loop waits after running this task.
func (t *Task) GetCooldown() time.Duration {
	if t.cooldown == nil {
		return task.DefaultCooldown
	}
	return *t.cooldown
}

// Create check port connectivity task
const checkPortConnectivityColor = color.FgHiYellow

func (t *Task) Init(c *cli.Command) error {
	config, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	*t = Task{
		c:   c,
		log: log.NewColorLogger(checkPortConnectivityColor),
		cfg: config,
		// Assume ports are open at startup to avoid spurious alerts on first cycle
		wasEth1PortOpen:  true,
		wasBeaconP2POpen: true,

		// Default implementations
		getPublicIP:                    getPublicIP,
		isPortReachableNATReflection:   isPortReachableNATReflection,
		isPortReachableExternalService: isPortReachableExternalService,
		alertEth1P2PPortNotOpen:        alerting.AlertEth1P2PPortNotOpen,
		alertBeaconP2PPortNotOpen:      alerting.AlertBeaconP2PPortNotOpen,
	}
	return nil
}

// Check whether the configured execution/consensus client P2P ports are
// reachable from the internet. Sends an alert the first time either port is detected as closed.
func (t *Task) Run(_ *state.NetworkStateIndex) error {
	if t.cfg.Alertmanager.EnableAlerting.Value != true {
		return nil
	}
	if t.cfg.Alertmanager.AlertEnabled_PortConnectivityCheck.Value != true {
		return nil
	}
	t.log.Print("Checking port connectivity...")

	// EC and CC are always both local or both external - mixed configurations are rejected during validation.
	// We don't check external clients because the node operator is responsible for their
	// connectivity, and they may be behind a different firewall or NAT entirely.
	isLocalMode := t.cfg.ExecutionClientMode.Value.(cfgtypes.Mode) == cfgtypes.Mode_Local
	if !isLocalMode {
		return nil
	}

	ecOpen := false
	ccOpen := false
	ecP2PPort := t.cfg.ExecutionCommon.P2pPort.Value.(uint16)
	ccP2PPort := t.cfg.ConsensusCommon.P2pPort.Value.(uint16)
	publicIP, err := t.getPublicIP()
	if err == nil {
		ecOpen = t.isPortReachableNATReflection(publicIP, ecP2PPort)
		ccOpen = t.isPortReachableNATReflection(publicIP, ccP2PPort)
	}

	if !ecOpen {
		// Fallback to using an external service
		ecOpen, _, err = t.isPortReachableExternalService(ecP2PPort)
		if err != nil {
			return fmt.Errorf("error checking port connectivity: %w", err)
		}
	}
	if ecOpen {
		t.log.Printf("Port %d is OPEN.", ecP2PPort)
		if !t.wasEth1PortOpen {
			t.log.Printlnf("Execution client P2P port %d is now accessible from the internet.", ecP2PPort)
		}
	} else {
		if t.wasEth1PortOpen {
			t.log.Printlnf("WARNING: Execution client P2P port %d is not accessible from the internet.", ecP2PPort)
		}
		if err := t.alertEth1P2PPortNotOpen(t.cfg, ecP2PPort); err != nil {
			t.log.Printlnf("WARNING: Could not send Eth1P2PPortNotOpen alert: %s", err.Error())
		}
	}
	t.wasEth1PortOpen = ecOpen

	if !ccOpen {
		// Fallback to using an external service
		ccOpen, _, err = t.isPortReachableExternalService(ccP2PPort)
		if err != nil {
			return fmt.Errorf("error checking port connectivity: %w", err)
		}
	}
	if ccOpen {
		t.log.Printf("Port %d is OPEN.", ccP2PPort)
		if !t.wasBeaconP2POpen {
			t.log.Printlnf("Consensus client P2P port %d is now accessible from the internet.", ccP2PPort)
		}
	} else {
		if t.wasBeaconP2POpen {
			t.log.Printlnf("WARNING: Consensus client P2P port %d is not accessible from the internet.", ccP2PPort)
		}
		if err := t.alertBeaconP2PPortNotOpen(t.cfg, ccP2PPort); err != nil {
			t.log.Printlnf("WARNING: Could not send BeaconP2PPortNotOpen alert: %s", err.Error())
		}
	}
	t.wasBeaconP2POpen = ccOpen

	return nil
}

// getPublicIP resolves the node's public IP by querying a well-known resolver for a
// special hostname that echoes back the caller's IP. Resolver addresses are hard-coded
// as IP literals to avoid a bootstrap DNS lookup. Falls back through the list on error.
func getPublicIP() (string, error) {
	var lastErr error
	for _, res := range publicIPResolvers {
		resolverAddr := res.addr
		r := &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "udp", resolverAddr)
			},
		}
		ctx, cancel := context.WithTimeout(context.Background(), dnsLookupTimeout)
		addrs, err := r.LookupHost(ctx, res.hostname)
		cancel()
		if err != nil {
			lastErr = err
			continue
		}
		if len(addrs) > 0 {
			return addrs[0], nil
		}
	}
	return "", fmt.Errorf("all public IP resolvers failed; last error: %w", lastErr)
}

// isPortReachableNATReflection attempts a TCP connection to host:port and returns true if
// the connection succeeds within portCheckTimeout.
func isPortReachableNATReflection(host string, port uint16) bool {
	address := net.JoinHostPort(host, strconv.FormatUint(uint64(port), 10))
	conn, err := net.DialTimeout("tcp", address, portCheckTimeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// isPortReachableExternalService checks if a given port is open using canyouseeme.org.
func isPortReachableExternalService(port uint16) (bool, string, error) {
	// Endpoint is the main page, as form submits to itself
	endpoint := "https://canyouseeme.org/"

	// Prepare form data
	data := url.Values{}
	data.Set("port", strconv.FormatUint(uint64(port), 10))
	// Some forms include the submit button; include it to mimic
	data.Set("submit", "Check")

	// Create request
	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return false, "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.3") // Mimic browser

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, "", err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, "", err
	}
	responseText := string(body)

	if strings.Contains(responseText, "Success:") {
		return true, extractResult(responseText), nil
	} else if strings.Contains(responseText, "Error:") {
		return false, extractResult(responseText), nil
	}

	return false, responseText, fmt.Errorf("unable to parse result; unexpected response")
}

// extractResult pulls the relevant message from the HTML (simple substring search)
func extractResult(html string) string {
	// Find the start of the result message
	startIdx := strings.Index(html, "<div id=\"result\">")
	if startIdx == -1 {
		return "" // Fallback if not found
	}
	startIdx += len("<div id=\"result\">")

	endIdx := strings.Index(html[startIdx:], "</div>")
	if endIdx == -1 {
		return html[startIdx:]
	}

	return strings.TrimSpace(html[startIdx : startIdx+endIdx])
}
