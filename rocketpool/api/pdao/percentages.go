package pdao

import (
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/dao/protocol"
	rpnode "github.com/rocket-pool/smartnode/bindings/node"
	psettings "github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

func getRewardsPercentages(c *cli.Command) (*api.PDAOGetRewardsPercentagesResponse, error) {
	// Get services
	if err := services.RequireEthClientSynced(c); err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.PDAOGetRewardsPercentagesResponse{}

	// Get the percentages
	rewardsPercents, err := psettings.GetRewardsPercentages(rp, nil)
	if err != nil {
		return nil, err
	}

	// Return them
	response.Node = units.NewWei(rewardsPercents.NodePercentage)
	response.OracleDao = units.NewWei(rewardsPercents.OdaoPercentage)
	response.ProtocolDao = units.NewWei(rewardsPercents.PdaoPercentage)
	return &response, nil
}

func canProposeRewardsPercentages(c *cli.Command, node units.Wei, odao units.Wei, pdao units.Wei) (*api.PDAOCanProposeRewardsPercentagesResponse, error) {
	// Validate sum of percentages == 100%
	one := units.NewEth(1).ToWei()
	sum := node.Add(odao).Add(pdao)
	if sum.Cmp(one) != 0 {
		return nil, fmt.Errorf("values don't add up to 100%%")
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
	response := api.PDAOCanProposeRewardsPercentagesResponse{}

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Sync
	var isRplLockingAllowed bool

	// Get is RPL locking allowed
	isRplLockingAllowed, err = rpnode.GetRPLLockedAllowed(rp, nodeAccount.Address, nil)
	if err != nil {
		return nil, err
	}

	// Update & return response
	response.IsRplLockingDisallowed = !isRplLockingAllowed

	// return if proposing is not possible
	response.CanPropose = !response.IsRplLockingDisallowed
	if !response.CanPropose {
		return &response, nil
	}

	// Get the account transactor
	opts, err := w.GetNodeAccountTransactor()
	if err != nil {
		return nil, err
	}

	// Get the latest finalized block number and corresponding pollard
	blockNumber, pollard, err := createPollard(rp, cfg, bc)
	if err != nil {
		return nil, fmt.Errorf("error creating pollard: %w", err)
	}
	response.BlockNumber = blockNumber

	// Simulate
	gasLimits, err := protocol.EstimateProposeSetRewardsPercentageGas(rp, "update RPL rewards distribution", odao, pdao, node, blockNumber, pollard, opts)
	if err != nil {
		return nil, err
	}
	response.GasLimits = gasLimits

	// Return response
	return &response, nil
}

func proposeRewardsPercentages(c *cli.Command, node units.Wei, odao units.Wei, pdao units.Wei, blockNumber uint32, t *snroute.TransactOpts) (*api.PDAOProposeRewardsPercentagesResponse, error) {
	opts := t.Opts()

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
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.PDAOProposeRewardsPercentagesResponse{}

	// Get the account transactor
	// Decode the pollard
	pollard, err := getPollard(rp, cfg, bc, blockNumber)
	if err != nil {
		return nil, fmt.Errorf("error regenerating pollard: %w", err)
	}

	// Submit the proposal
	proposalID, hash, err := protocol.ProposeSetRewardsPercentage(rp, "update RPL rewards distribution", odao, pdao, node, blockNumber, pollard, opts)
	if err != nil {
		return nil, err
	}
	response.ProposalId = proposalID
	response.TxHash = hash

	// Return response
	return &response, nil
}

func getRewardsPercentagesHandler(ctx snroute.Context) {
	resp, err := getRewardsPercentages(ctx.Command())
	response.WriteResponse(ctx.Writer, resp, err)
}

func canProposeRewardsPercentagesHandler(ctx snroute.Context) {
	node, odaoAmt, pdaoAmt, err := parseRewardPercentages(ctx.Request)
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := canProposeRewardsPercentages(ctx.Command(), node, odaoAmt, pdaoAmt)
	response.WriteResponse(ctx.Writer, resp, err)
}

func proposeRewardsPercentagesHandler(ctx snroute.WriteContext) {
	node, odaoAmt, pdaoAmt, err := parseRewardPercentages(ctx.Request)
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	blockNumber, err := parseUint32Param(ctx.Request, "blockNumber")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := proposeRewardsPercentages(ctx.Command(), node, odaoAmt, pdaoAmt, blockNumber, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}
