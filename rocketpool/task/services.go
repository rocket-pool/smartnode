package task

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Services are what the daemon gives every task. Tasks embed them; the daemon
// loads them once with LoadServices and passes them to each task's New.
type Services struct {
	Cmd *cli.Command
	Cfg *config.RocketPoolConfig
	// Wallet is the daemon's wallet: masquerading only in observe mode
	Wallet wallet.Wallet
	// NodeAddress is Wallet's node address
	NodeAddress common.Address
	RP          *rocketpool.RocketPool
	BC          beacon.Client

	// Saturn2Deployed is whether Saturn 2 was deployed at startup. The daemons
	// restart when the protocol version changes, so it can't go stale.
	Saturn2Deployed bool
	// EventLogInterval is the most blocks the EC will scan in one log query
	EventLogInterval int

	// Set by the node daemon only
	Docker *client.Client
	// HdWallet is the node's real wallet, which ignores masquerade
	HdWallet wallet.Wallet

	// Gas is the daemon's transaction gas policy
	Gas rpgas.Policy
}

// LoadServices gets the services every daemon has, around the wallet the
// daemon chose at startup. The daemon sets the rest itself.
func LoadServices(c *cli.Command, w wallet.Wallet, nodeAddress common.Address) (Services, error) {
	cfg, err := services.GetConfig(c)
	if err != nil {
		return Services{}, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return Services{}, err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return Services{}, err
	}
	saturn2Deployed, err := state.IsSaturn2Deployed(rp, nil)
	if err != nil {
		return Services{}, fmt.Errorf("error checking if Saturn 2 is deployed: %w", err)
	}
	eventLogInterval, err := cfg.GetEventLogInterval()
	if err != nil {
		return Services{}, err
	}
	return Services{
		Cmd:              c,
		Cfg:              cfg,
		Wallet:           w,
		NodeAddress:      nodeAddress,
		RP:               rp,
		BC:               bc,
		Saturn2Deployed:  saturn2Deployed,
		EventLogInterval: eventLogInterval,
	}, nil
}
