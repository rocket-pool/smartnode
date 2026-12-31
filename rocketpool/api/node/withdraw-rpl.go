package node

import (
	"context"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	node131 "github.com/rocket-pool/smartnode/bindings/legacy/v1.3.1/node"
	"github.com/rocket-pool/smartnode/bindings/node"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"

	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

func canNodeWithdrawRpl(c *cli.Command) (*api.CanNodeWithdrawRplResponse, error) {

	// Get services
	if err := services.RequireNodeRegistered(c); err != nil {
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
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Pin all contract reads to a single block so currentTime matches the queried state
	header, err := ec.HeaderByNumber(context.Background(), nil)
	if err != nil {
		return nil, err
	}
	callOpts := &bind.CallOpts{BlockNumber: header.Number}

	// Data
	var wg errgroup.Group
	var rplUnstaking units.Wei
	var rplLastUnstakedTime uint64
	var rplStakedTime uint64
	var unstakingPeriod *big.Int
	var withdrawalCooldown *big.Int
	var isRPLWithdrawalAddressSet bool
	var rplWithdrawalAddress common.Address

	// Get unstaking RPL balance
	wg.Go(func() error {
		var err error
		rplUnstaking, err = node.GetNodeUnstakingRPL(rp, nodeAccount.Address, callOpts)
		return err
	})

	// Get RPL last unstaked time
	wg.Go(func() error {
		var err error
		rplLastUnstakedTime, err = node.GetNodeLastUnstakeTime(rp, nodeAccount.Address, callOpts)
		return err
	})

	// Get RPL last staked time
	wg.Go(func() error {
		var err error
		rplStakedTime, err = node.GetNodeRPLStakedTime(rp, nodeAccount.Address, callOpts)
		return err
	})

	// Get unstaking period
	wg.Go(func() error {
		var err error
		unstakingPeriod, err = protocol.GetNodeUnstakingPeriod(rp, callOpts)
		return err
	})

	// Get withdrawal cooldown
	wg.Go(func() error {
		var err error
		withdrawalCooldown, err = protocol.GetWithdrawalCooldown(rp, callOpts)
		return err
	})

	// Check if the RPL withdrawal address is set
	wg.Go(func() error {
		var err error
		isRPLWithdrawalAddressSet, err = node.GetNodeRPLWithdrawalAddressIsSet(rp, nodeAccount.Address, callOpts)
		return err
	})

	// Get the RPL withdrawal address
	wg.Go(func() error {
		var err error
		rplWithdrawalAddress, err = node.GetNodeRPLWithdrawalAddress(rp, nodeAccount.Address, callOpts)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return nil, err
	}

	return buildCanNodeWithdrawRplResponse(canNodeWithdrawRplInput{
		nodeAddress:               nodeAccount.Address,
		rplUnstaking:              rplUnstaking,
		currentTime:               header.Time,
		rplLastUnstakedTime:       rplLastUnstakedTime,
		unstakingPeriod:           unstakingPeriod,
		rplStakedTime:             rplStakedTime,
		withdrawalCooldown:        withdrawalCooldown,
		isRPLWithdrawalAddressSet: isRPLWithdrawalAddressSet,
		rplWithdrawalAddress:      rplWithdrawalAddress,
	}, func() (gaslimit.Limits, error) {
		opts, err := w.GetNodeAccountTransactor()
		if err != nil {
			return gaslimit.Limits{}, err
		}
		return node.EstimateWithdrawRPLGas(rp, opts)
	})

}

type canNodeWithdrawRplInput struct {
	nodeAddress               common.Address
	rplUnstaking              units.Wei
	currentTime               uint64
	rplLastUnstakedTime       uint64
	unstakingPeriod           *big.Int
	rplStakedTime             uint64
	withdrawalCooldown        *big.Int
	isRPLWithdrawalAddressSet bool
	rplWithdrawalAddress      common.Address
}

func isUnstakingPeriodActive(currentTime, lastUnstakeTime uint64, unstakingPeriod *big.Int) bool {
	if currentTime <= lastUnstakeTime {
		return true
	}
	if unstakingPeriod == nil || unstakingPeriod.Sign() < 0 {
		return false
	}
	if !unstakingPeriod.IsUint64() {
		return true
	}
	return (currentTime - lastUnstakeTime) <= unstakingPeriod.Uint64()
}

func isWithdrawalCooldownActive(currentTime, rplStakedTime uint64, withdrawalCooldown *big.Int) bool {
	if withdrawalCooldown == nil || withdrawalCooldown.Sign() <= 0 {
		return false
	}
	if currentTime < rplStakedTime {
		return true
	}
	if !withdrawalCooldown.IsUint64() {
		return true
	}
	return (currentTime - rplStakedTime) < withdrawalCooldown.Uint64()
}

func buildCanNodeWithdrawRplResponse(input canNodeWithdrawRplInput, estimateGas func() (gaslimit.Limits, error)) (*api.CanNodeWithdrawRplResponse, error) {
	response := api.CanNodeWithdrawRplResponse{}

	// Mirror RocketNodeStaking._withdrawUnstakingRPL and _callerAllowedFor:
	// withdrawal is blocked while block.timestamp - lastUnstakeTime <= unstakingPeriod,
	// while block.timestamp - rplStakedTime < withdrawalCooldown, when no RPL is unstaking,
	// or when an RPL withdrawal address is set and differs from the node address.
	response.InsufficientBalance = !input.rplUnstaking.IsPositive()
	response.UnstakingPeriodActive = isUnstakingPeriodActive(input.currentTime, input.rplLastUnstakedTime, input.unstakingPeriod)
	response.WithdrawalCooldownActive = isWithdrawalCooldownActive(input.currentTime, input.rplStakedTime, input.withdrawalCooldown)
	response.HasDifferentRPLWithdrawalAddress = input.isRPLWithdrawalAddressSet && input.nodeAddress != input.rplWithdrawalAddress

	response.CanWithdraw = !response.InsufficientBalance && !response.UnstakingPeriodActive && !response.WithdrawalCooldownActive && !response.HasDifferentRPLWithdrawalAddress
	if !response.CanWithdraw {
		return &response, nil
	}

	gasLimits, err := estimateGas()
	if err != nil {
		return nil, err
	}
	response.GasLimits = gasLimits
	return &response, nil
}

func nodeWithdrawRpl(c *cli.Command, t *snroute.TransactOpts) (*api.NodeWithdrawRplResponse, error) {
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
	response := api.NodeWithdrawRplResponse{}

	var hash common.Hash
	// Withdraw RPL
	hash, err = node.WithdrawRPL(rp, opts)
	if err != nil {
		return nil, err
	}
	response.TxHash = hash

	// Return response
	return &response, nil

}

// Used if saturn is not deployed (v1.3.1)
func canNodeWithdrawRplv1_3_1(c *cli.Command, amountWei *big.Int) (*api.CanNodeWithdrawRplv1_3_1Response, error) {
	// Get services
	if err := services.RequireNodeRegistered(c); err != nil {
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
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.CanNodeWithdrawRplv1_3_1Response{}

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Data
	var wg errgroup.Group
	var rplStake *big.Int
	var minimumRplStake *big.Int
	var maximumRplStake *big.Int
	nodeRplLocked := big.NewInt(0)
	var currentTime uint64
	var rplStakedTime uint64
	var withdrawalDelay time.Duration
	var isRPLWithdrawalAddressSet bool
	var rplWithdrawalAddress common.Address

	// Get RPL stake
	wg.Go(func() error {
		var err error
		rplStake, err = node131.GetNodeRPLStake(rp, nodeAccount.Address, nil)
		return err
	})

	// Get minimum RPL stake
	wg.Go(func() error {
		var err error
		minimumRplStake, err = node131.GetNodeMinimumRPLStake(rp, nodeAccount.Address, nil)
		return err
	})

	// Get maximum RPL stake
	wg.Go(func() error {
		var err error
		maximumRplStake, err = node131.GetNodeMaximumRPLStake(rp, nodeAccount.Address, nil)
		return err
	})

	// Get current block
	wg.Go(func() error {
		header, err := ec.HeaderByNumber(context.Background(), nil)
		if err == nil {
			currentTime = header.Time
		}
		return err
	})

	// Get RPL staked time
	wg.Go(func() error {
		var err error
		rplStakedTime, err = node131.GetNodeRPLStakedTime(rp, nodeAccount.Address, nil)
		return err
	})

	// Get withdrawal delay
	wg.Go(func() error {
		var err error
		withdrawalDelay, err = protocol.GetRewardsClaimIntervalTime(rp, nil)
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
		nodeRplLocked, err = node131.GetNodeRPLLocked(rp, nodeAccount.Address, nil)
		return err
	})

	// Get gas estimate
	wg.Go(func() error {
		opts, err := w.GetNodeAccountTransactor()
		if err != nil {
			return err
		}
		gasLimits, err := node131.EstimateWithdrawRPLGas(rp, nodeAccount.Address, amountWei, opts)
		if err == nil {
			response.GasLimits = gasLimits
		}
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return nil, err
	}

	// Check data
	var remainingRplStake big.Int
	remainingRplStake.Sub(rplStake, amountWei)
	remainingRplStake.Sub(&remainingRplStake, nodeRplLocked)
	response.InsufficientBalance = (amountWei.Cmp(rplStake) > 0)
	response.BelowMaxRPLStake = (remainingRplStake.Cmp(maximumRplStake) < 0)
	response.MinipoolsUndercollateralized = (remainingRplStake.Cmp(minimumRplStake) < 0)
	response.WithdrawalDelayActive = ((currentTime - rplStakedTime) < uint64(withdrawalDelay.Seconds()))
	response.HasDifferentRPLWithdrawalAddress = (isRPLWithdrawalAddressSet && nodeAccount.Address != rplWithdrawalAddress)

	// Update & return response
	response.CanWithdraw = !response.InsufficientBalance && !response.MinipoolsUndercollateralized && !response.WithdrawalDelayActive && !response.HasDifferentRPLWithdrawalAddress && !response.BelowMaxRPLStake
	return &response, nil
}

// Used if saturn is not deployed (v1.3.1)
func nodeWithdrawRplv1_3_1(c *cli.Command, amountWei *big.Int, t *snroute.TransactOpts) (*api.NodeWithdrawRplResponse, error) {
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

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Response
	response := api.NodeWithdrawRplResponse{}

	var hash common.Hash
	// Withdraw RPL
	hash, err = node131.WithdrawRPL(rp, nodeAccount.Address, amountWei, opts)
	if err != nil {
		return nil, err
	}
	response.TxHash = hash

	// Return response
	return &response, nil
}

func canWithdrawRplHandler(ctx snroute.Context) {
	resp, err := canNodeWithdrawRpl(ctx.Command())
	response.WriteResponse(ctx.Writer, resp, err)
}

func withdrawRplHandler(ctx snroute.WriteContext) {
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := nodeWithdrawRpl(ctx.Command(), opts)
	response.WriteResponse(ctx.Writer, resp, err)
}

func canWithdrawRplV131Handler(ctx snroute.Context) {
	amountWei, err := parseNodeBigInt(ctx.Request, "amountWei")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := canNodeWithdrawRplv1_3_1(ctx.Command(), amountWei)
	response.WriteResponse(ctx.Writer, resp, err)
}

func withdrawRplV131Handler(ctx snroute.WriteContext) {
	amountWei, err := parseNodeBigInt(ctx.Request, "amountWei")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := nodeWithdrawRplv1_3_1(ctx.Command(), amountWei, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}
