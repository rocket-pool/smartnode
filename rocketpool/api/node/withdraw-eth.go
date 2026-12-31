package node

import (
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/node"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"

	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

func canNodeWithdrawEth(c *cli.Command, amountWei units.Wei) (*api.CanNodeWithdrawEthResponse, error) {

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

	// Response
	response := api.CanNodeWithdrawEthResponse{}

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Data
	var wg errgroup.Group
	var nodeDetails node.NodeDetails
	var ethStaked units.Wei

	// Get node details
	wg.Go(func() error {
		var err error
		nodeDetails, err = node.GetNodeDetails(rp, nodeAccount.Address, false, nil)
		return err
	})

	// Get RPL stake
	wg.Go(func() error {
		var err error
		ethStaked, err = node.GetNodeEthBalance(rp, nodeAccount.Address, nil)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return nil, err
	}

	// Check data
	response.InsufficientBalance = (amountWei.Cmp(ethStaked) > 0)
	response.HasDifferentWithdrawalAddress = (nodeAccount.Address != nodeDetails.PrimaryWithdrawalAddress)

	// Update & return response
	response.CanWithdraw = !response.InsufficientBalance && !response.HasDifferentWithdrawalAddress
	if !response.CanWithdraw {
		return &response, nil
	}

	// Get gas estimate (it reverts when the checks above fail, which would hide their reasons)
	opts, err := w.GetNodeAccountTransactor()
	if err != nil {
		return nil, err
	}
	gasLimits, err := node.EstimateWithdrawEthGas(rp, nodeAccount.Address, amountWei, opts)
	if err != nil {
		return nil, err
	}
	response.GasLimits = gasLimits
	return &response, nil

}

func nodeWithdrawEth(c *cli.Command, amountWei units.Wei, t *snroute.TransactOpts) (*api.NodeWithdrawRplResponse, error) {
	opts := t.Opts()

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

	// Response
	response := api.NodeWithdrawRplResponse{}

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Withdraw ETH
	tx, err := node.WithdrawEth(rp, nodeAccount.Address, amountWei, opts)
	if err != nil {
		return nil, err
	}
	response.TxHash = tx.Hash()

	// Return response
	return &response, nil

}

func canWithdrawEthHandler(ctx snroute.Context) {
	amountWei, err := parseNodeWei(ctx.Request, "amountWei")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := canNodeWithdrawEth(ctx.Command(), amountWei)
	response.WriteResponse(ctx.Writer, resp, err)
}

func withdrawEthHandler(ctx snroute.WriteContext) {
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
	resp, err := nodeWithdrawEth(ctx.Command(), amountWei, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}
