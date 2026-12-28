package node

import (
	"context"
	"fmt"
	"slices"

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
	"github.com/rocket-pool/smartnode/shared/services/config"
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
		megapoolAddress, pubkeys, err := getMegapoolPubkeysWithFeeRecipient(rp, nodeAccount.Address)
		if err != nil {
			return nil, err
		}

		err = updateFeeRecipientsForSmoothingPoolJoin(
			cfg,
			*smoothingPoolContract.Address,
			distributor,
			megapoolAddress,
			pubkeys,
			func() error {
				return validator.RestartValidator(cfg, bc, nil, d)
			},
		)
		if err != nil {
			return nil, err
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

// Update per-key megapool overrides and the global fee recipient file to the Smoothing Pool,
// then restart the validator client, rolling both back if a later step fails.
func updateFeeRecipientsForSmoothingPoolJoin(
	cfg *config.RocketPoolConfig,
	smoothingPoolAddress common.Address,
	distributor common.Address,
	megapoolAddress common.Address,
	pubkeys []types.ValidatorPubkey,
	restartValidator func() error,
) error {
	if err := rocketpool.UpdateFeeRecipientPerKey(pubkeys, smoothingPoolAddress, cfg); err != nil {
		return fmt.Errorf("Error setting the fee recipient of your megapool validators to the Smoothing Pool: [%w]\nYou have not been opted into the Smoothing Pool.", err)
	}

	if err := rocketpool.UpdateGlobalFeeRecipientFile(smoothingPoolAddress, cfg); err != nil {
		if len(pubkeys) > 0 {
			if rollbackErr := rocketpool.UpdateFeeRecipientPerKey(pubkeys, megapoolAddress, cfg); rollbackErr != nil {
				return fmt.Errorf("***WARNING***\nError updating global fee recipient file: [%s]\nError setting megapool validator fee recipients back to your megapool: [%w]\nYour megapool validators may still have the Smoothing Pool as their fee recipient, even though you aren't opted in!\nPlease visit the Rocket Pool Discord server for help with these errors, so they can be set back to your megapool.", err.Error(), rollbackErr)
			}
		}
		return err
	}

	// Restart the VC
	if err := restartValidator(); err != nil {
		// Roll back per-key overrides while the VC may still be running, and restore the global fee recipient file
		var megapoolRollbackErr error
		if len(pubkeys) > 0 {
			megapoolRollbackErr = rocketpool.UpdateFeeRecipientPerKey(pubkeys, megapoolAddress, cfg)
		}
		globalRollbackErr := rocketpool.UpdateGlobalFeeRecipientFile(distributor, cfg)
		if globalRollbackErr != nil && megapoolRollbackErr != nil {
			return fmt.Errorf("***WARNING***\nError restarting validator: [%s]\nError setting fee recipient back to your node's distributor: [%s]\nError setting megapool validator fee recipients back to your megapool: [%w]\nYour node and megapool validators may still have the Smoothing Pool as their fee recipient, even though you aren't opted in!\nPlease visit the Rocket Pool Discord server for help with these errors, so they can be set back.", err.Error(), globalRollbackErr.Error(), megapoolRollbackErr)
		}
		if globalRollbackErr != nil {
			return fmt.Errorf("***WARNING***\nError restarting validator: [%s]\nError setting fee recipient back to your node's distributor: [%w]\nYour node now has the Smoothing Pool as its fee recipient, even though you aren't opted in!\nPlease visit the Rocket Pool Discord server for help with these errors, so it can be set back to your node's distributor.", err.Error(), globalRollbackErr)
		}

		// Restart the VC but don't pay attention to the errors, since a restart error got us here in the first place
		_ = restartValidator()

		if megapoolRollbackErr != nil {
			return fmt.Errorf("***WARNING***\nError restarting validator: [%s]\nYour global fee recipient has been set back to your node's distributor contract, but setting megapool validator fee recipients back to your megapool failed: [%w]\nYour megapool validators may still have the Smoothing Pool as their fee recipient, even though you aren't opted in!\nPlease visit the Rocket Pool Discord server for help with these errors, so they can be set back to your megapool.", err.Error(), megapoolRollbackErr)
		}

		if len(pubkeys) > 0 {
			return fmt.Errorf("Error restarting validator after updating the fee recipient to the Smoothing Pool: [%w]\nYour fee recipients have been set back to your node's distributor and megapool contracts.\nYou have not been opted into the Smoothing Pool.", err)
		}
		return fmt.Errorf("Error restarting validator after updating the fee recipient to the Smoothing Pool: [%w]\nYour fee recipient has been set back to your node's distributor contract.\nYou have not been opted into the Smoothing Pool.", err)
	}

	return nil
}

// Get the megapool address and pubkeys of the megapool validators that don't use the global fee recipient.
// These only exist on nodes that also have minipools.
func getMegapoolPubkeysWithFeeRecipient(rp *rocketpoolapi.RocketPool, nodeAddress common.Address) (common.Address, []types.ValidatorPubkey, error) {
	minipoolCount, err := minipool.GetNodeMinipoolCount(rp, nodeAddress, nil)
	if err != nil {
		return common.Address{}, nil, err
	}
	if minipoolCount == 0 {
		return common.Address{}, nil, nil
	}
	deployed, err := megapool.GetMegapoolDeployed(rp, nodeAddress, nil)
	if err != nil {
		return common.Address{}, nil, err
	}
	if !deployed {
		return common.Address{}, nil, nil
	}
	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(rp, nodeAddress, nil)
	if err != nil {
		return common.Address{}, nil, err
	}
	mp, err := megapool.NewMegaPoolV1(rp, megapoolAddress, nil)
	if err != nil {
		return common.Address{}, nil, err
	}
	pubkeys, err := mp.GetMegapoolPubkeys(nil)
	if err != nil {
		return common.Address{}, nil, err
	}
	return megapoolAddress, filterNonZeroPubkeys(pubkeys), nil
}

func filterNonZeroPubkeys(pubkeys []types.ValidatorPubkey) []types.ValidatorPubkey {
	return slices.DeleteFunc(pubkeys, func(pk types.ValidatorPubkey) bool {
		return pk == (types.ValidatorPubkey{})
	})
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
