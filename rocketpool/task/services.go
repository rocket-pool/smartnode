package task

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Services are what the daemon gives every task. Tasks embed them; the daemon
// builds them once at startup and passes them to each task's New.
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
