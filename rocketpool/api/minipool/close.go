package minipool

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/minipool"
	"github.com/rocket-pool/smartnode/bindings/node"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"

	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/flashbots"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Gas can't be estimated against current chain state (the fee distributor's distribute() in the bundle hasn't executed yet)
const distributeBalanceBundleGasLimit uint64 = 600000

type minipoolCloseAction int

const (
	closeActionNone minipoolCloseAction = iota
	closeActionDissolved
	closeActionFinalise
	closeActionDistribute
)

var minipoolCloseThreshold = units.NewEth(8).ToWei()

func classifyMinipoolClose(status types.MinipoolStatus, balance, refund units.Wei, distributed bool) minipoolCloseAction {
	switch status {
	case types.Dissolved:
		return closeActionDissolved

	case types.Staking, types.Withdrawable:
		// Ignore minipools with a balance lower than the refund
		if balance.Cmp(refund) < 0 {
			return closeActionNone
		}

		// If effective balance is >= 8 ETH, distributeBalance(false) splits it properly and finalises,
		// even if userDistributed was set earlier (finalise() would send all leftover ETH to rETH).
		effectiveBalance := balance.Sub(refund)
		if effectiveBalance.Cmp(minipoolCloseThreshold) >= 0 {
			return closeActionDistribute
		}

		// Below 8 ETH, only minipools already distributed by a user can be finalised directly.
		if distributed {
			return closeActionFinalise
		}

		return closeActionNone

	default:
		return closeActionNone
	}
}

func getMinipoolCloseDetailsForNode(c *cli.Command) (*api.GetMinipoolCloseDetailsForNodeResponse, error) {

	// Get services
	if err := services.RequireNodeRegistered(c); err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.GetMinipoolCloseDetailsForNodeResponse{}

	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Check if express tickets have been provisioned for the node
	response.ExpressTicketsProvisioned, err = node.GetExpressTicketsProvisioned(rp, nodeAccount.Address, nil)
	if err != nil {
		return nil, fmt.Errorf("error checking if the node's express tickets are provisioned: %w", err)
	}

	// Check the fee distributor
	response.IsFeeDistributorInitialized, err = node.GetFeeDistributorInitialized(rp, nodeAccount.Address, nil)
	if err != nil {
		return nil, fmt.Errorf("error checking if the node's fee distributor is initialized: %w", err)
	}
	if !response.IsFeeDistributorInitialized {
		return &response, nil
	}

	// Get the minipool addresses for this node
	addresses, err := minipool.GetNodeMinipoolAddresses(rp, nodeAccount.Address, nil)
	if err != nil {
		return nil, fmt.Errorf("error getting minipool addresses: %w", err)
	}

	// Get the transaction opts
	opts, err := w.GetNodeAccountTransactor()
	if err != nil {
		return nil, err
	}

	// Iterate over each minipool to get its close details
	details := make([]api.MinipoolCloseDetails, len(addresses))
	for bsi := 0; bsi < len(addresses); bsi += MinipoolDetailsBatchSize {

		// Get batch start & end index
		msi := bsi
		mei := bsi + MinipoolDetailsBatchSize
		if mei > len(addresses) {
			mei = len(addresses)
		}

		// Load details
		var wg errgroup.Group
		for mi := msi; mi < mei; mi++ {
			mi := mi
			wg.Go(func() error {
				address := addresses[mi]
				mpDetails, err := getMinipoolCloseDetails(rp, address, nodeAccount.Address, opts)
				if err == nil {
					details[mi] = mpDetails
				}
				return err
			})
		}
		if err := wg.Wait(); err != nil {
			return nil, err
		}

	}

	// Get the beacon statuses for each closeable minipool
	pubkeys := []types.ValidatorPubkey{}
	pubkeyMap := map[common.Address]types.ValidatorPubkey{}
	for _, mp := range details {
		if mp.MinipoolStatus == types.Dissolved {
			// Ignore dissolved minipools
			continue
		}
		pubkey, err := minipool.GetMinipoolPubkey(rp, mp.Address, nil)
		if err != nil {
			return nil, fmt.Errorf("error getting pubkey for minipool %s: %w", mp.Address.Hex(), err)
		}
		pubkeyMap[mp.Address] = pubkey
		pubkeys = append(pubkeys, pubkey)
	}
	statusMap, err := bc.GetValidatorStatuses(pubkeys, nil)
	if err != nil {
		return nil, fmt.Errorf("error getting beacon status of minipools: %w", err)
	}

	// Review closeability based on validator status
	for i, mp := range details {
		pubkey := pubkeyMap[mp.Address]
		validator := statusMap[pubkey]
		if mp.MinipoolStatus != types.Dissolved {
			details[i].BeaconState = validator.Status
			if validator.Status != beacon.ValidatorState_WithdrawalDone {
				details[i].CanClose = false
			}
		}
	}

	response.Details = details
	return &response, nil

}

func getMinipoolCloseDetails(rp *rocketpool.RocketPool, minipoolAddress common.Address, nodeAddress common.Address, opts *bind.TransactOpts) (api.MinipoolCloseDetails, error) {

	// Create minipool
	mp, err := minipool.NewMinipool(rp, minipoolAddress, nil)
	if err != nil {
		return api.MinipoolCloseDetails{}, err
	}

	// Validate minipool owner
	if err := validateMinipoolOwner(mp, nodeAddress); err != nil {
		return api.MinipoolCloseDetails{}, err
	}

	var details api.MinipoolCloseDetails
	details.Address = mp.GetAddress()
	details.MinipoolVersion = mp.GetVersion()

	// Ignore minipools that are too old
	if details.MinipoolVersion < 3 {
		details.CanClose = false
		return details, nil
	}

	mpv3, success := minipool.GetMinipoolAsV3(mp)
	if !success {
		return api.MinipoolCloseDetails{}, fmt.Errorf("cannot create v3 binding for minipool %s, version %d", minipoolAddress.Hex(), details.MinipoolVersion)
	}

	// Get the balance / share info and status details
	var wg1 errgroup.Group
	wg1.Go(func() error {
		var err error
		details.Balance, err = rp.Client.BalanceAt(context.Background(), minipoolAddress, nil)
		if err != nil {
			return fmt.Errorf("error getting balance of minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})
	wg1.Go(func() error {
		var err error
		details.Refund, err = mp.GetNodeRefundBalance(nil)
		if err != nil {
			return fmt.Errorf("error getting refund balance of minipool %s: %w", mp.GetAddress().Hex(), err)
		}
		return nil
	})
	wg1.Go(func() error {
		var err error
		details.IsFinalized, err = mp.GetFinalised(nil)
		if err != nil {
			return fmt.Errorf("error getting finalized status of minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})
	wg1.Go(func() error {
		var err error
		details.MinipoolStatus, err = mp.GetStatus(nil)
		if err != nil {
			return fmt.Errorf("error getting status of minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})
	wg1.Go(func() error {
		var err error
		details.UserDepositBalance, err = mp.GetUserDepositBalance(nil)
		if err != nil {
			return fmt.Errorf("error getting user deposit balance of minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})
	wg1.Go(func() error {
		var err error
		details.Distributed, err = mpv3.GetUserDistributed(nil)
		if err != nil {
			return fmt.Errorf("error checking if user distributed minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})

	if err := wg1.Wait(); err != nil {
		return api.MinipoolCloseDetails{}, err
	}

	// Can't close a minipool that's already finalized
	if details.IsFinalized {
		details.CanClose = false
		return details, nil
	}

	// Make sure it's in a closeable state
	action := classifyMinipoolClose(details.MinipoolStatus, details.Balance, details.Refund, details.Distributed)
	if action == closeActionNone {
		details.CanClose = false
		return details, nil
	}
	details.CanClose = true

	// Estimate gas for the selected close action
	switch action {
	case closeActionDissolved:
		gasLimits, err := mp.EstimateCloseGas(opts)
		if err != nil {
			return api.MinipoolCloseDetails{}, fmt.Errorf("error estimating close gas for MP %s: %w", minipoolAddress.Hex(), err)
		}
		details.GasLimits = gasLimits

	case closeActionFinalise:
		// It's already been distributed and has no >=8 ETH capital left to split, so just finalize it
		gasLimits, err := mpv3.EstimateFinaliseGas(opts)
		if err != nil {
			return api.MinipoolCloseDetails{}, fmt.Errorf("error estimating finalise gas for MP %s: %w", minipoolAddress.Hex(), err)
		}
		details.GasLimits = gasLimits

	case closeActionDistribute:
		effectiveBalance := details.Balance.Sub(details.Refund)
		details.NodeShare, err = mp.CalculateNodeShare(effectiveBalance, nil)
		if err != nil {
			return api.MinipoolCloseDetails{}, fmt.Errorf("error getting node share of minipool %s: %w", mp.GetAddress().Hex(), err)
		}

		// Do a distribution, which will finalize it
		gasLimits, err := mpv3.EstimateDistributeBalanceGas(false, opts)
		if err != nil {
			return api.MinipoolCloseDetails{}, fmt.Errorf("error estimating distribute balance gas for MP %s: %w", minipoolAddress.Hex(), err)
		}
		details.GasLimits = gasLimits
	}

	return details, nil

}

func closeMinipool(c *cli.Command, minipoolAddress common.Address, t *snroute.TransactOpts, bundle bool) (*api.CloseMinipoolResponse, error) {
	opts := t.Opts()

	// Get services
	if err := services.RequireNodeRegistered(c); err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.CloseMinipoolResponse{}

	// Create minipool
	mp, err := minipool.NewMinipool(rp, minipoolAddress, nil)
	if err != nil {
		return nil, err
	}

	// Check if it's an upgraded Atlas-era minipool
	mpv3, success := minipool.GetMinipoolAsV3(mp)
	if !success {
		return nil, fmt.Errorf("cannot create v3 binding for minipool %s, version %d", minipoolAddress.Hex(), mp.GetVersion())
	}

	// Get some details
	var status types.MinipoolStatus
	var distributed bool
	var balance units.Wei
	var refund units.Wei
	var wg errgroup.Group
	wg.Go(func() error {
		var err error
		status, err = mp.GetStatus(nil)
		if err != nil {
			return fmt.Errorf("error getting status of minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})
	wg.Go(func() error {
		var err error
		distributed, err = mpv3.GetUserDistributed(nil)
		if err != nil {
			return fmt.Errorf("error checking distributed flag of minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})
	wg.Go(func() error {
		var err error
		balance, err = rp.Client.BalanceAt(context.Background(), minipoolAddress, nil)
		if err != nil {
			return fmt.Errorf("error getting balance of minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})
	wg.Go(func() error {
		var err error
		refund, err = mp.GetNodeRefundBalance(nil)
		if err != nil {
			return fmt.Errorf("error getting refund balance of minipool %s: %w", minipoolAddress.Hex(), err)
		}
		return nil
	})

	if err := wg.Wait(); err != nil {
		return nil, err
	}

	switch classifyMinipoolClose(status, balance, refund, distributed) {
	case closeActionNone:
		return nil, fmt.Errorf("minipool %s cannot be closed in its current state (status: %s, balance: %s ETH, refund: %s ETH, distributed: %t)", minipoolAddress.Hex(), status.String(), balance.ToEth(), refund.ToEth(), distributed)

	case closeActionDissolved:
		// If it's dissolved, just close it
		hash, err := mp.Close(opts)
		if err != nil {
			return nil, err
		}
		response.TxHash = hash

	case closeActionFinalise:
		// It's already been distributed and has no >=8 ETH capital left to split, so just finalize it
		hash, err := mpv3.Finalise(opts)
		if err != nil {
			return nil, err
		}
		response.TxHash = hash

	case closeActionDistribute:
		cfg, err := services.GetConfig(c)
		if err != nil {
			return nil, fmt.Errorf("error getting config: %w", err)
		}

		ec, err := services.GetEthClient(c)
		if err != nil {
			return nil, fmt.Errorf("error getting eth client: %w", err)
		}

		relayUrl := cfg.Smartnode.GetFlashbotsRelayUrl()
		useBundle := bundle
		if useBundle && relayUrl == "" {
			return nil, fmt.Errorf("a bundle was requested but Flashbots bundles are only supported on mainnet; there is no relay for this network")
		}

		var distributorAddress common.Address
		if relayUrl != "" {
			w, err := services.GetWallet(c)
			if err != nil {
				return nil, err
			}
			nodeAccount, err := w.GetNodeAccount()
			if err != nil {
				return nil, err
			}
			distributorAddress, err = node.GetDistributorAddress(rp, nodeAccount.Address, nil)
			if err != nil {
				return nil, fmt.Errorf("error getting fee distributor address: %w", err)
			}

			if !useBundle {
				distributorBalance, err := ec.BalanceAt(context.Background(), distributorAddress, nil)
				if err != nil {
					return nil, fmt.Errorf("error getting fee distributor balance: %w", err)
				}
				useBundle = distributorBalance.Cmp(units.NewWei(big.NewInt(1))) == 0
			}
		}

		if !useBundle {
			// Do a plain distribution, which will finalize it
			hash, err := mpv3.DistributeBalance(false, opts)
			if err != nil {
				return nil, err
			}
			response.TxHash = hash
			return &response, nil
		}

		// Empty the fee distributor and distribute the minipool balance (which also finalizes
		// it) atomically in the same block via a Flashbots bundle.
		distributor, err := node.NewDistributor(rp, distributorAddress, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating fee distributor binding: %w", err)
		}

		// First tx: fee distributor distribute()
		distributorTx, err := distributor.PrepareDistribute(opts)
		if err != nil {
			return nil, fmt.Errorf("error preparing fee distributor distribute tx for bundle: %w", err)
		}

		// Second tx: minipool distributeBalance(), with bumped nonce and a fixed gas limit
		opts.Nonce = new(big.Int).SetUint64(distributorTx.Nonce() + 1)
		opts.GasLimit = distributeBalanceBundleGasLimit

		distBalTx, err := mpv3.PrepareDistributeBalance(false, opts)
		if err != nil {
			return nil, fmt.Errorf("error preparing distribute balance tx for bundle on minipool %s: %w", minipoolAddress.Hex(), err)
		}

		// Send the 2-tx bundle (distribute then distributeBalance)
		timeoutCtx, cancel := context.WithTimeout(context.Background(), flashbots.DefaultSubmissionTimeout)
		success, err := flashbots.SubmitBundleAndWait(timeoutCtx, nil, ec, relayUrl, []*gethtypes.Transaction{distributorTx, distBalTx}, flashbots.DefaultBundleBlockCount)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("error sending bundle for distribute+distributeBalance: %w", err)
		}
		if !success {
			return nil, fmt.Errorf("bundle for minipool %s distribute+distributeBalance was not included. Bundles usually require a higher priority fee to get included", minipoolAddress.Hex())
		}

		// Report the distributeBalance tx hash (the last tx in the bundle).
		response.TxHash = distBalTx.Hash()
	}

	// Return response
	return &response, nil

}

func getMinipoolCloseDetailsForNodeHandler(ctx snroute.Context) {
	resp, err := getMinipoolCloseDetailsForNode(ctx.Command())
	response.WriteResponse(ctx.Writer, resp, err)
}

func closeHandler(ctx snroute.WriteContext) {
	addr, err := parseAddress(ctx.Request, "address")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	bundle := ctx.Request.FormValue("bundle") == "true"
	resp, err := closeMinipool(ctx.Command(), addr, opts, bundle)
	response.WriteResponse(ctx.Writer, resp, err)
}
