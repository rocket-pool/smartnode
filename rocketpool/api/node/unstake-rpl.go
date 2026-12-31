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

func canNodeUnstakeRpl(c *cli.Command, amountWei units.Wei) (*api.CanNodeUnstakeRplResponse, error) {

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
	var megapoolRplStake units.Wei
	var totalRplStake units.Wei
	var lockedRpl units.Wei
	var isRPLWithdrawalAddressSet bool
	var rplWithdrawalAddress common.Address

	// Get megapool RPL stake
	wg.Go(func() error {
		var err error
		megapoolRplStake, err = node.GetNodeMegapoolStakedRPL(rp, nodeAccount.Address, nil)
		return err
	})

	// Get total RPL stake
	wg.Go(func() error {
		var err error
		totalRplStake, err = node.GetNodeStakedRPL(rp, nodeAccount.Address, nil)
		return err
	})

	// Get locked RPL
	wg.Go(func() error {
		var err error
		lockedRpl, err = node.GetNodeLockedRPL(rp, nodeAccount.Address, nil)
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

	// Wait for data
	if err := wg.Wait(); err != nil {
		return nil, err
	}

	return buildCanNodeUnstakeRplResponse(canNodeUnstakeRplInput{
		nodeAddress:               nodeAccount.Address,
		amountWei:                 amountWei,
		megapoolRplStake:          megapoolRplStake,
		totalRplStake:             totalRplStake,
		lockedRpl:                 lockedRpl,
		isRPLWithdrawalAddressSet: isRPLWithdrawalAddressSet,
		rplWithdrawalAddress:      rplWithdrawalAddress,
	}, func() (gaslimit.Limits, error) {
		opts, err := w.GetNodeAccountTransactor()
		if err != nil {
			return gaslimit.Limits{}, err
		}
		return node.EstimateUnstakeGas(rp, amountWei, opts)
	})

}

type canNodeUnstakeRplInput struct {
	nodeAddress               common.Address
	amountWei                 units.Wei
	megapoolRplStake          units.Wei
	totalRplStake             units.Wei
	lockedRpl                 units.Wei
	isRPLWithdrawalAddressSet bool
	rplWithdrawalAddress      common.Address
}

func buildCanNodeUnstakeRplResponse(input canNodeUnstakeRplInput, estimateGas func() (gaslimit.Limits, error)) (*api.CanNodeUnstakeRplResponse, error) {
	response := api.CanNodeUnstakeRplResponse{}

	// Unstaking is bounded by both the node's megapool stake and its unlocked
	// total stake (totalStake - lockedRPL), since locked RPL is backed by total
	// staked RPL (legacy + megapool).
	maxUnstakable := input.megapoolRplStake
	unlockedRpl := input.totalRplStake.Sub(input.lockedRpl)
	if unlockedRpl.Cmp(maxUnstakable) < 0 {
		maxUnstakable = unlockedRpl
	}

	// Check data
	response.InsufficientBalance = !maxUnstakable.IsPositive() || input.amountWei.Cmp(maxUnstakable) > 0
	response.HasDifferentRPLWithdrawalAddress = input.isRPLWithdrawalAddressSet && input.nodeAddress != input.rplWithdrawalAddress

	// Update & return response
	response.CanUnstake = !response.InsufficientBalance && !response.HasDifferentRPLWithdrawalAddress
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

func nodeUnstakeRpl(c *cli.Command, amountWei units.Wei, t *snroute.TransactOpts) (*api.NodeUnstakeRplResponse, error) {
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
	response := api.NodeUnstakeRplResponse{}

	var hash common.Hash
	// Withdraw RPL
	hash, err = node.UnstakeRPL(rp, amountWei, opts)
	if err != nil {
		return nil, err
	}
	response.TxHash = hash

	// Return response
	return &response, nil

}

func canUnstakeRplHandler(ctx snroute.Context) {
	amountWei, err := parseNodeWei(ctx.Request, "amountWei")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := canNodeUnstakeRpl(ctx.Command(), amountWei)
	response.WriteResponse(ctx.Writer, resp, err)
}

func unstakeRplHandler(ctx snroute.WriteContext) {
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
	resp, err := nodeUnstakeRpl(ctx.Command(), amountWei, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}
