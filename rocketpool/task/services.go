package task

import (
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Services are the clients most tasks keep. The daemon loads them once with
// LoadServices and passes them to each task's Init; tasks embed them.
type Services struct {
	Cfg    *config.RocketPoolConfig
	Wallet wallet.Wallet
	RP     *rocketpool.RocketPool
	BC     beacon.Client
	EC     rocketpool.ExecutionClient
}

// LoadServices gets the shared services a task needs.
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
	ec, err := services.GetEthClient(c)
	if err != nil {
		return Services{}, err
	}
	return Services{Cfg: cfg, Wallet: w, RP: rp, BC: bc, EC: ec}, nil
}
