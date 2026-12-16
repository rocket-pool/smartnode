package task

import (
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Services are what the daemon gives every task. Tasks embed them; the daemon
// loads them once with LoadServices, sets them on each task it builds, and then
// calls Init.
type Services struct {
	Cmd    *cli.Command
	Cfg    *config.RocketPoolConfig
	Wallet wallet.Wallet
	RP     *rocketpool.RocketPool
	BC     beacon.Client

	// Docker is set by the node daemon only
	Docker *client.Client
	// Gas is the daemon's transaction gas policy
	Gas rpgas.Policy
}

// LoadServices gets the services every daemon has. The daemon sets Docker and
// Gas itself.
func LoadServices(c *cli.Command) (Services, error) {
	cfg, err := services.GetConfig(c)
	if err != nil {
		return Services{}, err
	}
	w, err := services.GetWallet(c)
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
	return Services{Cmd: c, Cfg: cfg, Wallet: w, RP: rp, BC: bc}, nil
}
