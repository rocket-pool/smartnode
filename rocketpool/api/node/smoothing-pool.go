package node

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/ethereum/go-ethereum/common"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/minipool"
	"github.com/rocket-pool/smartnode/bindings/node"
	"github.com/rocket-pool/smartnode/bindings/rewards"
	rocketpoolapi "github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/rocketpool/validator"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

func getSmoothingPoolRegistrationStatus(c *cli.Command) (*api.GetSmoothingPoolRegistrationStatusResponse, error) {

	// Get services
	if err := services.RequireNodeWallet(c); err != nil {
		return nil, err
	}
	if err := services.RequireRocketStorage(c); err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}
	ec, err := services.GetEthClient(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.GetSmoothingPoolRegistrationStatusResponse{}

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Check registration status
	response.NodeRegistered, err = node.GetSmoothingPoolRegistrationState(rp, nodeAccount.Address, nil)
	if err != nil {
		return nil, err
	}

	// Get registration time
	regChangeTime, err := node.GetSmoothingPoolRegistrationChanged(rp, nodeAccount.Address, nil)
	if err != nil {
		return nil, err
	}

	// Get the rewards interval
	intervalTime, err := rewards.GetClaimIntervalTime(rp, nil)
	if err != nil {
		return nil, err
	}

	// Get the time the user can next change their opt-in status
	latestBlockTime, err := ec.LatestBlockTime(context.Background())
	if err != nil {
		return nil, err
	}
	changeAvailableTime := regChangeTime.Add(intervalTime)
	response.TimeLeftUntilChangeable = changeAvailableTime.Sub(latestBlockTime)

	// Return response
	return &response, nil

}

func canSetSmoothingPoolStatus(c *cli.Command, status bool) (*api.CanSetSmoothingPoolRegistrationStatusResponse, error) {

	// Get services
	if err := services.RequireNodeWallet(c); err != nil {
		return nil, err
	}
	if err := services.RequireRocketStorage(c); err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.CanSetSmoothingPoolRegistrationStatusResponse{}

	// Get gas estimate
	opts, err := w.GetNodeAccountTransactor()
	if err != nil {
		return nil, err
	}
	gasLimits, err := node.EstimateSetSmoothingPoolRegistrationStateGas(rp, status, opts)
	if err == nil {
		response.GasLimits = gasLimits
	}

	return &response, err

}

func setSmoothingPoolStatus(c *cli.Command, status bool, t *snroute.TransactOpts) (*api.SetSmoothingPoolRegistrationStatusResponse, error) {
	opts := t.Opts()
	// A masqueraded transaction cannot be submitted. Reject it before changing
	// local fee recipients or restarting the validator.
	if opts.NoSend {
		return nil, wallet.ErrIsMasquerading
	}

	// Get services
	if err := services.RequireNodeWallet(c); err != nil {
		return nil, err
	}
	if err := services.RequireRocketStorage(c); err != nil {
		return nil, err
	}
	cfg, err := services.GetConfig(c)
	if err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}
	if w.IsNodeMasquerading() {
		return nil, wallet.ErrIsMasquerading
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return nil, err
	}
	d, err := services.GetDocker(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.SetSmoothingPoolRegistrationStatusResponse{}

	// Get node account and distributor address
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// If opting in, change the fee recipient to the Smoothing Pool before submitting the TX so the fee recipient is guaranteed to be non-penalizable at all times
	if status {
		smoothingPoolContract, err := rp.GetContract("rocketSmoothingPool", nil)
		if err != nil {
			return nil, err
		}
		distributor, err := node.GetDistributorAddress(rp, nodeAccount.Address, nil)
		if err != nil {
			return nil, err
		}

		// Move the megapool validators that have their own fee recipient while the validator client is still running
		pubkeys, err := getMegapoolPubkeysWithFeeRecipient(rp, nodeAccount.Address)
		if err != nil {
			return nil, err
		}
		err = rocketpool.UpdateFeeRecipientPerKey(pubkeys, *smoothingPoolContract.Address, cfg)
		// Without a keymanager token there is no keymanager that could have set any
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("Error setting the fee recipient of your megapool validators to the Smoothing Pool: [%w]\nYou have not been opted into the Smoothing Pool.", err)
		}

		err = rocketpool.UpdateGlobalFeeRecipientFile(*smoothingPoolContract.Address, cfg)
		if err != nil {
			return nil, err
		}

		// Restart the VC
		err = validator.RestartValidator(cfg, bc, nil, d)
		if err != nil {
			// Set the fee recipient back to the node distributor
			err2 := rocketpool.UpdateGlobalFeeRecipientFile(distributor, cfg)
			if err2 != nil {
				return nil, fmt.Errorf("***WARNING***\nError restarting validator: [%s]\nError setting fee recipient back to your node's distributor: [%w]\nYour node now has the Smoothing Pool as its fee recipient, even though you aren't opted in!\nPlease visit the Rocket Pool Discord server for help with these errors, so it can be set back to your node's distributor.", err.Error(), err2)
			}

			// Restart the VC but don't pay attention to the errors, since a restart error got us here in the first place
			_ = validator.RestartValidator(cfg, bc, nil, d)

			return nil, fmt.Errorf("Error restarting validator after updating the fee recipient to the Smoothing Pool: [%w]\nYour fee recipient has been set back to your node's distributor contract.\nYou have not been opted into the Smoothing Pool.", err)
		}
	}

	// Set the registration status
	// NOTE: for opt out, this is done *before* updating the fee recipient to prevent any possibility of errors causing the node to use the distributor when the user hasn't actually opted out yet
	hash, err := node.SetSmoothingPoolRegistrationState(rp, status, opts)
	if err != nil {
		return nil, err
	}
	response.TxHash = hash

	// Return response
	return &response, nil

}

// Get the pubkeys of the megapool validators that don't use the global fee recipient.
// These only exist on nodes that also have minipools.
func getMegapoolPubkeysWithFeeRecipient(rp *rocketpoolapi.RocketPool, nodeAddress common.Address) ([]types.ValidatorPubkey, error) {
	minipoolCount, err := minipool.GetNodeMinipoolCount(rp, nodeAddress, nil)
	if err != nil {
		return nil, err
	}
	if minipoolCount == 0 {
		return nil, nil
	}
	deployed, err := megapool.GetMegapoolDeployed(rp, nodeAddress, nil)
	if err != nil {
		return nil, err
	}
	if !deployed {
		return nil, nil
	}
	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(rp, nodeAddress, nil)
	if err != nil {
		return nil, err
	}
	mp, err := megapool.NewMegaPoolV1(rp, megapoolAddress, nil)
	if err != nil {
		return nil, err
	}
	return mp.GetMegapoolPubkeys(nil)
}

func GetSmoothingPoolBalance(rp *rocketpoolapi.RocketPool, ec *services.ExecutionClientManager) (*api.SmoothingRewardsResponse, error) {
	smoothingPoolContract, err := rp.GetContract("rocketSmoothingPool", nil)
	if err != nil {
		return nil, err
	}

	response := api.SmoothingRewardsResponse{}

	balanceWei, err := ec.BalanceAt(context.Background(), *smoothingPoolContract.Address, nil)
	if err != nil {
		return nil, err
	}
	response.EthBalance = balanceWei

	return &response, nil
}

func getSmoothingPoolRegistrationStatusHandler(ctx snroute.Context) {
	resp, err := getSmoothingPoolRegistrationStatus(ctx.Command())
	response.WriteResponse(ctx.Writer, resp, err)
}

func canSetSmoothingPoolStatusHandler(ctx snroute.Context) {
	if !ctx.Request.URL.Query().Has("status") {
		response.WriteErrorResponse(ctx.Writer, &response.BadRequestError{Err: fmt.Errorf("missing required parameter 'status'")})
		return
	}
	status := ctx.Request.URL.Query().Get("status") == "true"
	resp, err := canSetSmoothingPoolStatus(ctx.Command(), status)
	response.WriteResponse(ctx.Writer, resp, err)
}

func setSmoothingPoolStatusHandler(ctx snroute.WriteContext) {
	status := ctx.Request.FormValue("status") == "true"
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := setSmoothingPoolStatus(ctx.Command(), status, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}
