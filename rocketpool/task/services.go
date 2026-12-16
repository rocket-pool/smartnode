package task

import (
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Services are the clients most tasks keep. Tasks load them in Init.
type Services struct {
	Cfg    *config.RocketPoolConfig
	Wallet wallet.Wallet
	RP     *rocketpool.RocketPool
	BC     *services.BeaconClientManager
	EC     *services.ExecutionClientManager
}

// LoadServices gets the shared services a task needs.
func LoadServices(c *cli.Command) (Services, error) {
	var s Services
	var err error
	if s.Cfg, err = services.GetConfig(c); err != nil {
		return Services{}, err
	}
	if s.Wallet, err = services.GetWallet(c); err != nil {
		return Services{}, err
	}
	if s.RP, err = services.GetRocketPool(c); err != nil {
		return Services{}, err
	}
	if s.BC, err = services.GetBeaconClient(c); err != nil {
		return Services{}, err
	}
	if s.EC, err = services.GetEthClient(c); err != nil {
		return Services{}, err
	}
	return s, nil
}
