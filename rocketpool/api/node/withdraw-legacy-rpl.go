package node

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/node"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"

	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

func canNodeUnstakeLegacyRpl(c *cli.Command, amountWei units.Wei) (*api.CanNodeUnstakeLegacyRplResponse, error) {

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

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Data
	var wg errgroup.Group
	var legacyRplStake units.Wei
	var totalRplStake units.Wei
	var nodeRplLocked units.Wei
	var isRPLWithdrawalAddressSet bool
	var rplWithdrawalAddress common.Address
	var rplStakeThreshold units.Wei

	// Get RPL stake
	wg.Go(func() error {
		var err error
		legacyRplStake, err = node.GetNodeLegacyStakedRPL(rp, nodeAccount.Address, nil)
		return err
	})

	// Get total RPL stake
	wg.Go(func() error {
		var err error
		totalRplStake, err = node.GetNodeStakedRPL(rp, nodeAccount.Address, nil)
		return err
	})

	// Check if the RPL withdrawal address is set
	wg.Go(func() error {
		var err error
		isRPLWithdrawalAddressSet, err = node.GetNodeRPLWithdrawalAddressIsSet(rp, nodeAccount.Address, nil)
		return err
	})

	// Get the RPL withdrawal address
	wg.Go(func() error {
		var err error
		rplWithdrawalAddress, err = node.GetNodeRPLWithdrawalAddress(rp, nodeAccount.Address, nil)
		return err
	})

	// Get RPL locked on node
	wg.Go(func() error {
		var err error
		nodeRplLocked, err = node.GetNodeLockedRPL(rp, nodeAccount.Address, nil)
		return err
	})

	// Get the minimum amount of legacy staked RPL a node must have after unstaking
	wg.Go(func() error {
		var err error
		rplStakeThreshold, err = node.GetNodeMinimumLegacyRPLStake(rp, nodeAccount.Address, nil)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return nil, err
	}

	return buildCanNodeUnstakeLegacyRplResponse(canNodeUnstakeLegacyRplInput{
		nodeAddress:               nodeAccount.Address,
		amountWei:                 amountWei,
		legacyRplStake:            legacyRplStake,
		totalRplStake:             totalRplStake,
		lockedRpl:                 nodeRplLocked,
		rplStakeThreshold:         rplStakeThreshold,
		isRPLWithdrawalAddressSet: isRPLWithdrawalAddressSet,
		rplWithdrawalAddress:      rplWithdrawalAddress,
	}, func() (gaslimit.Limits, error) {
		opts, err := w.GetNodeAccountTransactor()
		if err != nil {
			return gaslimit.Limits{}, err
		}
		return node.EstimateUnstakeLegacyRPLGas(rp, amountWei, opts)
	})

}

type canNodeUnstakeLegacyRplInput struct {
	nodeAddress               common.Address
	amountWei                 units.Wei
	legacyRplStake            units.Wei
	totalRplStake             units.Wei
	lockedRpl                 units.Wei
	rplStakeThreshold         units.Wei
	isRPLWithdrawalAddressSet bool
	rplWithdrawalAddress      common.Address
}

func buildCanNodeUnstakeLegacyRplResponse(input canNodeUnstakeLegacyRplInput, estimateGas func() (gaslimit.Limits, error)) (*api.CanNodeUnstakeLegacyRplResponse, error) {
	response := api.CanNodeUnstakeLegacyRplResponse{}

	// Same checks as RocketNodeStaking._decreaseNodeLegacyRPLStake: the legacy stake
	// must stay at or above the minimum, and locked RPL is backed by the total stake
	// (legacy + megapool), not by the legacy stake alone.
	response.InsufficientBalance = input.amountWei.Cmp(input.legacyRplStake) > 0 ||
		input.totalRplStake.Cmp(input.amountWei.Add(input.lockedRpl)) < 0
	response.BelowMaxRPLStake = input.legacyRplStake.Cmp(input.amountWei.Add(input.rplStakeThreshold)) < 0
	response.HasDifferentRPLWithdrawalAddress = input.isRPLWithdrawalAddressSet && input.nodeAddress != input.rplWithdrawalAddress

	// Update & return response
	response.CanUnstake = !response.InsufficientBalance && !response.BelowMaxRPLStake && !response.HasDifferentRPLWithdrawalAddress
	if !response.CanUnstake {
		return &response, nil
	}

	// Get gas estimate (it reverts when the checks above fail, which would hide their reasons)
	gasLimits, err := estimateGas()
	if err != nil {
		return nil, err
	}
	response.GasLimits = gasLimits
	return &response, nil
}

func nodeUnstakeLegacyRpl(c *cli.Command, amountWei units.Wei, t *snroute.TransactOpts) (*api.NodeUnstakeLegacyRplResponse, error) {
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
	response := api.NodeUnstakeLegacyRplResponse{}

	var hash common.Hash
	// Unstake legacy RPL
	hash, err = node.UnstakeLegacyRPL(rp, amountWei, opts)
	if err != nil {
		return nil, err
	}
	response.TxHash = hash

	// Return response
	return &response, nil

}

func canUnstakeLegacyRplHandler(ctx snroute.Context) {
	amountWei, err := parseNodeWei(ctx.Request, "amountWei")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := canNodeUnstakeLegacyRpl(ctx.Command(), amountWei)
	response.WriteResponse(ctx.Writer, resp, err)
}

func unstakeLegacyRplHandler(ctx snroute.WriteContext) {
	amountWei, err := parseNodeWei(ctx.Request, "amountWei")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := nodeUnstakeLegacyRpl(ctx.Command(), amountWei, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}
