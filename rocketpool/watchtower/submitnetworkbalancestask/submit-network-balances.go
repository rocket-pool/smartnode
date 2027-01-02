package submitnetworkbalancestask

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/network"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	rptypes "github.com/rocket-pool/smartnode/bindings/types"
	rpstate "github.com/rocket-pool/smartnode/bindings/utils/state"
	"github.com/rocket-pool/smartnode/shared/units"

	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rprewards "github.com/rocket-pool/smartnode/shared/services/rewards"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/types/eth2/generic"
)

const (
	networkBalanceSubmissionKey string = "network.balances.submitted.node"
)

// storageGetter is an interface that allows us to inject a stub storage getter
type storageGetter interface {
	GetBool(opts *bind.CallOpts, _key [32]byte) (bool, error)
}

type rewardSplitCalculator interface {
	CalculateRewards(megapoolAddress common.Address, rewards *big.Int, elBlockNumber uint64) (megapool.RewardSplit, error)
}

type smoothingPoolShareCalculator interface {
	GetSmoothingPoolShare(ns *state.NetworkStateIndex, elBlockHeader *types.Header, slotTime time.Time) (*big.Int, error)
}

type withdrawalFinder interface {
	FindWithdrawal(slot uint64, validatorIndex uint64) (*generic.Withdrawal, error)
}

// Submit network balances task
type Task struct {
	storage storageGetter
	running task.Guard

	task.Services
	task.Cooldown
}

// liveRewardSplitCalculator calls the on-chain megapool contract.
type liveRewardSplitCalculator struct {
	rp *rocketpool.RocketPool
}

func (c *liveRewardSplitCalculator) CalculateRewards(megapoolAddress common.Address, rewards *big.Int, elBlockNumber uint64) (megapool.RewardSplit, error) {
	megapoolContract, err := megapool.NewMegaPoolV1(c.rp, megapoolAddress, nil)
	if err != nil {
		return megapool.RewardSplit{}, fmt.Errorf("error loading megapool contract: %w", err)
	}
	opts := &bind.CallOpts{
		BlockNumber: new(big.Int).SetUint64(elBlockNumber),
	}
	return megapoolContract.CalculateRewards(units.NewWei(rewards), opts)
}

// liveSmoothingPoolCalculator uses the tree generator to approximate the
// rETH share of the smoothing pool.
type liveSmoothingPoolCalculator struct {
	log    *log.ColorLogger
	cfg    *config.RocketPoolConfig
	bc     beacon.Client
	client *rocketpool.RocketPool
}

func (c *liveSmoothingPoolCalculator) GetSmoothingPoolShare(ns *state.NetworkStateIndex, elBlockHeader *types.Header, slotTime time.Time) (*big.Int, error) {
	currentIndex := ns.NetworkDetails.RewardIndex
	startTime := ns.NetworkDetails.IntervalStart
	intervalTime := ns.NetworkDetails.IntervalDuration

	timeSinceStart := slotTime.Sub(startTime)
	intervalsPassed := timeSinceStart / intervalTime
	endTime := slotTime
	snapshotEnd := &rprewards.SnapshotEnd{
		Slot:           ns.BeaconSlotNumber,
		ConsensusBlock: ns.BeaconSlotNumber,
		ExecutionBlock: ns.ElBlockNumber,
	}

	treegen, err := rprewards.NewTreeGenerator(c.log, "[Balances]", rprewards.NewRewardsExecutionClientFromConfig(c.client, c.cfg), c.cfg, c.bc, currentIndex, startTime, endTime, snapshotEnd, elBlockHeader, uint64(intervalsPassed))
	if err != nil {
		return nil, fmt.Errorf("error creating merkle tree generator to approximate share of smoothing pool: %w", err)
	}
	share, err := treegen.ApproximateStakerShareOfSmoothingPool(ns)
	if err != nil {
		return nil, fmt.Errorf("error getting approximate share of smoothing pool: %w", err)
	}
	return share, nil
}

// Network balance info
type networkBalances struct {
	Block                   uint64
	SlotTimestamp           uint64
	DepositPool             *big.Int
	MinipoolsTotal          *big.Int
	MinipoolsStaking        *big.Int
	MegapoolStaking         *big.Int
	MegapoolsUserShareTotal *big.Int
	DistributorShareTotal   *big.Int
	SmoothingPoolShare      *big.Int
	RETHContract            *big.Int
	RETHSupply              *big.Int
	NodeCreditBalance       *big.Int
	TotalStaking            *big.Int
	OriginalTotalBalanceWei *big.Int
	OriginalRatioWei        *big.Int
	ClampedTotalBalanceWei  *big.Int
	ClampedRatioWei         *big.Int
}
type validatorBalanceDetails struct {
	IsStaking   bool
	UserBalance *big.Int
}

type megapoolBalanceDetail struct {
	BeaconBalanceTotal *big.Int
	UserCapital        *big.Int
	ContractBalance    *big.Int
	RethRewards        *big.Int
	StakingBalance     *big.Int
}

// Create submit network balances task
const submitNetworkBalancesColor = color.FgYellow

var logger = log.NewTaskLogger(submitNetworkBalancesColor, "submit-network-balances")

const errorColor = color.FgRed

var errLogger = log.NewTaskLogger(errorColor, "submit-network-balances")

func New(s *task.Services) task.Task {
	return &Task{Services: *s, storage: s.RP.RocketStorage}
}

// Submit network balances
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Check if balance submission is enabled
	if !state.NetworkDetails.SubmitBalancesEnabled {
		return nil
	}

	// Check the last submission block
	lastSubmissionBlock := state.NetworkDetails.BalancesBlock
	lastSubmissionRate := legacyWeiToEth(state.NetworkDetails.RETHExchangeRate.ToWei().BigInt())

	referenceTimestamp := t.Cfg.Smartnode.PriceBalanceSubmissionReferenceTimestamp.Value.(int64)
	// Get the duration in seconds for the interval between submissions
	submissionIntervalInSeconds := int64(state.NetworkDetails.BalancesSubmissionFrequency)
	eth2Config := state.BeaconConfig

	// Log
	logger.Println("Checking for network balance checkpoint...")
	slotNumber, targetSlotTime, targetBlockHeader, validTarget, err := utils.FindNextSubmissionTarget(t.RP, eth2Config, t.BC, t.RP.Client, lastSubmissionBlock, referenceTimestamp, submissionIntervalInSeconds)
	if err != nil {
		return err
	}
	targetBlockNumber := targetBlockHeader.Number.Uint64()
	if !validTarget {
		if targetBlockNumber == lastSubmissionBlock {
			// No submission needed: Already submitted for this block
			logger.Println("Balances have already been submitted for this block")
		}
		if targetBlockNumber < lastSubmissionBlock {
			logger.Printlnf("Target block %d is behind last submission block %d", targetBlockNumber, lastSubmissionBlock)
		}
		return nil
	}

	if targetBlockNumber > state.ElBlockNumber {
		// No submission needed: Target block in the future
		logger.Println("Not enough time has passed for the next balances submission")
		return nil
	}

	// Check if the process is already running
	if !t.running.TryStart() {
		logger.Println("Balance report is already running in the background.")
		return nil
	}

	t.running.Go(func() error {
		logPrefix := "[Balance Report]"
		logger.Printlnf("%s Starting balance report in a separate thread.", logPrefix)

		// Log
		logger.Printlnf("Calculating network balances for block %d...", targetBlockNumber)

		// Get network balances at block
		balances, err := t.getNetworkBalances(targetBlockHeader, big.NewInt(int64(targetBlockNumber)), slotNumber, targetSlotTime)
		if err != nil {
			return fmt.Errorf("%s %w", logPrefix, err)
		}

		// Log
		logger.Printlnf("Deposit pool balance: %.12f", units.NewWei(balances.DepositPool).ToEth())
		logger.Printlnf("Node credit balance: %.12f", units.NewWei(balances.NodeCreditBalance).ToEth())
		logger.Printlnf("Total minipool user balance: %.12f", units.NewWei(balances.MinipoolsTotal).ToEth())
		logger.Printlnf("Staking minipool user balance: %.12f", units.NewWei(balances.MinipoolsStaking).ToEth())
		logger.Printlnf("Fee distributor user balance: %.12f", units.NewWei(balances.DistributorShareTotal).ToEth())
		logger.Printlnf("Total megapool user balance: %.12f", units.NewWei(balances.MegapoolsUserShareTotal).ToEth())
		logger.Printlnf("Staking megapool user balance: %.12f", units.NewWei(balances.MegapoolStaking).ToEth())
		logger.Printlnf("Smoothing pool user balance: %.12f", units.NewWei(balances.SmoothingPoolShare).ToEth())
		logger.Printlnf("rETH contract balance: %.12f", units.NewWei(balances.RETHContract).ToEth())
		logger.Printlnf("rETH token supply: %.12f", units.NewWei(balances.RETHSupply).ToEth())

		var maxRethDelta units.Wei
		logger.Printlnf("Checking if total ETH needs to be limited due to max Reth ratio delta...")
		// Fetch the max Reth delta
		maxRethDelta, err = protocol.GetMaxRethDelta(t.RP, nil)
		if err != nil {
			return fmt.Errorf("%s %w", logPrefix, err)
		}
		balances.calculateTotalEthAndRethRate(maxRethDelta, lastSubmissionRate)

		if balances.OriginalTotalBalanceWei.Cmp(balances.ClampedTotalBalanceWei) != 0 {
			logger.Printlnf("Total ETH submission needs to be limited due to max Reth ratio delta: %.6f -> %.6f", units.NewWei(balances.OriginalTotalBalanceWei).ToEth(), units.NewWei(balances.ClampedTotalBalanceWei).ToEth())
		}
		// The staked balance cannot be greater than the total ETH balance
		if balances.ClampedTotalBalanceWei.Cmp(balances.TotalStaking) < 0 {
			balances.TotalStaking = balances.ClampedTotalBalanceWei
		}

		// Check if we have reported these specific values before
		balances.SlotTimestamp = uint64(targetSlotTime.Unix())
		hasSubmittedSpecific, err := t.hasSubmittedSpecificBlockBalances(t.NodeAddress, targetBlockNumber, balances)
		if err != nil {
			return fmt.Errorf("%s %w", logPrefix, err)
		}
		if hasSubmittedSpecific {
			return nil
		}

		// We haven't submitted these values, check if we've submitted any for this block so we can log it
		hasSubmitted, err := t.hasSubmittedBlockBalances(t.NodeAddress, targetBlockNumber)
		if err != nil {
			return fmt.Errorf("%s %w", logPrefix, err)
		}
		if hasSubmitted {
			logger.Printlnf("Have previously submitted out-of-date balances for block %d, trying again...", targetBlockNumber)
		}

		// Submit balances
		if err := t.submitBalances(balances); err != nil {
			return fmt.Errorf("%s could not submit network balances: %w", logPrefix, err)
		}

		// Log and return
		logger.Printlnf("%s Balance report complete.", logPrefix)
		return nil
	}, t.handleError)
	// Return
	return nil

}

func (b *networkBalances) applyMaxRethDelta(maxRethDelta *big.Int, lastSubmissionRate float64) {

	lastSubmissionRateWei := legacyEthToWei(lastSubmissionRate)

	actualRatioChangeWei := new(big.Int).Sub(b.OriginalRatioWei, lastSubmissionRateWei)

	// If the ratio changed more than the allowed max Reth delta,
	// clamp the total ETH to the maximum allowed change
	if actualRatioChangeWei.Cmp(maxRethDelta) > 0 {
		// Ratio increased too much - clamp to maximum allowed increase
		b.ClampedRatioWei = new(big.Int).Add(lastSubmissionRateWei, maxRethDelta)
		b.ClampedTotalBalanceWei = new(big.Int).Mul(b.OriginalTotalBalanceWei, b.ClampedRatioWei)
		b.ClampedTotalBalanceWei.Div(b.ClampedTotalBalanceWei, b.OriginalRatioWei)
		return

		// Compare the actual ratio change to the negative max Reth delta
	} else if actualRatioChangeWei.Cmp(new(big.Int).Neg(maxRethDelta)) < 0 {
		// Ratio decreased too much - clamp to maximum allowed decrease
		b.ClampedRatioWei = new(big.Int).Sub(lastSubmissionRateWei, maxRethDelta)
		b.ClampedTotalBalanceWei = new(big.Int).Mul(b.OriginalTotalBalanceWei, b.ClampedRatioWei)
		b.ClampedTotalBalanceWei.Div(b.ClampedTotalBalanceWei, b.OriginalRatioWei)
		return
	}

	// No clamping needed - use original totalETH and ratio
	b.ClampedTotalBalanceWei = b.OriginalTotalBalanceWei
	b.ClampedRatioWei = b.OriginalRatioWei

}

func (t *Task) handleError(err error) {
	errLogger.Println(err)
	errLogger.Println("*** Balance report failed. ***")
}

func blockBalancesKey(nodeAddress common.Address, blockNumber uint64) [32]byte {
	blockNumberBuf := make([]byte, 32)
	big.NewInt(int64(blockNumber)).FillBytes(blockNumberBuf)
	return crypto.Keccak256Hash([]byte(networkBalanceSubmissionKey), nodeAddress.Bytes(), blockNumberBuf)
}

func specificBlockBalancesKey(nodeAddress common.Address, blockNumber uint64, balances networkBalances) [32]byte {
	blockNumberBuf := make([]byte, 32)
	big.NewInt(int64(blockNumber)).FillBytes(blockNumberBuf)

	slotTimestampBuf := make([]byte, 32)
	big.NewInt(int64(balances.SlotTimestamp)).FillBytes(slotTimestampBuf)

	totalEthBuf := make([]byte, 32)
	balances.ClampedTotalBalanceWei.FillBytes(totalEthBuf)

	stakingBuf := make([]byte, 32)
	balances.TotalStaking.FillBytes(stakingBuf)

	rethSupplyBuf := make([]byte, 32)
	balances.RETHSupply.FillBytes(rethSupplyBuf)

	return crypto.Keccak256Hash([]byte(networkBalanceSubmissionKey), nodeAddress.Bytes(), blockNumberBuf, slotTimestampBuf, totalEthBuf, stakingBuf, rethSupplyBuf)
}

// Check whether balances for a block has already been submitted by the node
func (t *Task) hasSubmittedBlockBalances(nodeAddress common.Address, blockNumber uint64) (bool, error) {

	return t.storage.GetBool(nil, blockBalancesKey(nodeAddress, blockNumber))

}

// Check whether specific balances for a block has already been submitted by the node
func (t *Task) hasSubmittedSpecificBlockBalances(nodeAddress common.Address, blockNumber uint64, balances networkBalances) (bool, error) {

	return t.storage.GetBool(nil, specificBlockBalancesKey(nodeAddress, blockNumber, balances))

}

// Prints a message to the log
func (t *Task) printMessage(message string) {
	logger.Println(message)
}

// Get the network balances at a specific block
func (t *Task) getNetworkBalances(elBlockHeader *types.Header, elBlock *big.Int, beaconBlock uint64, slotTime time.Time) (networkBalances, error) {

	// Get a client with the block number available
	client, err := utils.GetBestApiClient(t.RP, t.Cfg, t.printMessage, elBlock)
	if err != nil {
		return networkBalances{}, err
	}

	// Create a new state gen manager
	mgr := state.NewNetworkStateManager(client, t.Cfg.Smartnode.GetStateManagerContracts(), t.BC, &logger)

	// Create a new state for the target block
	ns, err := mgr.GetStateForSlot(beaconBlock)
	if err != nil {
		return networkBalances{}, fmt.Errorf("couldn't get network state for EL block %s, Beacon slot %d: %w", elBlock, beaconBlock, err)
	}

	rewardCalc := &liveRewardSplitCalculator{rp: client}
	spCalc := &liveSmoothingPoolCalculator{log: &logger, cfg: t.Cfg, bc: t.BC, client: client}
	elc, err := services.GetEthClient(t.Cmd)
	if err != nil {
		return networkBalances{}, err
	}
	wFinder := services.NewWithdrawalFinder(t.BC, elc, ns.BeaconConfig)

	return t.getNetworkBalancesFromState(ns, elBlockHeader, slotTime, rewardCalc, spCalc, wFinder)
}

// getNetworkBalancesFromState computes the network balances from an already-loaded NetworkState.
func (t *Task) getNetworkBalancesFromState(
	state *state.NetworkStateIndex,
	elBlockHeader *types.Header,
	slotTime time.Time,
	rewardCalc rewardSplitCalculator,
	spCalc smoothingPoolShareCalculator,
	wFinder withdrawalFinder,
) (networkBalances, error) {

	// Data
	var wg errgroup.Group
	var depositPoolBalance *big.Int
	var mpBalanceDetails []validatorBalanceDetails
	var megapoolBalanceDetails []megapoolBalanceDetail
	var distributorShares []*big.Int
	var smoothingPoolShare *big.Int
	rethContractBalance := state.NetworkDetails.RETHBalance.BigInt()
	rethTotalSupply := state.NetworkDetails.TotalRETHSupply.BigInt()

	// Get deposit pool balance
	depositPoolBalance = state.NetworkDetails.DepositPoolUserBalance.BigInt()

	// Get minipool balance details
	wg.Go(func() error {
		mpBalanceDetails = make([]validatorBalanceDetails, len(state.MinipoolDetails))
		for i, mpd := range state.MinipoolDetails {
			mpBalanceDetails[i] = t.getMinipoolBalanceDetails(&mpd, state)
		}
		return nil
	})

	// Get megapool balance details
	wg.Go(func() error {
		megapoolBalanceDetails = make([]megapoolBalanceDetail, len(state.MegapoolDetails))
		i := 0
		for megapoolAddress, megapoolDetails := range state.MegapoolDetails {
			var err error
			megapoolBalanceDetails[i], err = t.getMegapoolBalanceDetails(megapoolAddress, state, megapoolDetails, rewardCalc, wFinder)
			if err != nil {
				return fmt.Errorf("error getting megapool balance details: %w", err)
			}
			i++
		}
		return nil
	})

	// Get distributor balance details
	wg.Go(func() error {
		distributorShares = make([]*big.Int, len(state.NodeDetails))
		for i, node := range state.NodeDetails {
			feeInfo := state.NodeFeeDetailsByAddress[node.NodeAddress]
			if feeInfo == nil {
				continue
			}
			distributorShares[i] = feeInfo.DistributorBalanceUserETH // Uses the go-lib based off-chain calculation method instead of the contract method
		}

		return nil
	})

	// Get the smoothing pool user share
	wg.Go(func() error {
		var err error
		smoothingPoolShare, err = spCalc.GetSmoothingPoolShare(state, elBlockHeader, slotTime)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return networkBalances{}, err
	}

	// Balances
	balances := networkBalances{
		Block:                   elBlockHeader.Number.Uint64(),
		DepositPool:             depositPoolBalance,
		MinipoolsTotal:          big.NewInt(0),
		MinipoolsStaking:        big.NewInt(0),
		DistributorShareTotal:   big.NewInt(0),
		MegapoolsUserShareTotal: big.NewInt(0),
		MegapoolStaking:         big.NewInt(0),
		SmoothingPoolShare:      smoothingPoolShare,
		RETHContract:            rethContractBalance,
		RETHSupply:              rethTotalSupply,
		NodeCreditBalance:       big.NewInt(0),
	}

	// Add minipool balances
	for _, mp := range mpBalanceDetails {
		balances.MinipoolsTotal.Add(balances.MinipoolsTotal, mp.UserBalance)
		if mp.IsStaking {
			balances.MinipoolsStaking.Add(balances.MinipoolsStaking, mp.UserBalance)
		}
	}

	// Add megapool balances
	for _, mega := range megapoolBalanceDetails {
		balances.MegapoolsUserShareTotal.Add(balances.MegapoolsUserShareTotal, mega.UserCapital)
		balances.MegapoolsUserShareTotal.Add(balances.MegapoolsUserShareTotal, mega.RethRewards)
		balances.MegapoolStaking.Add(balances.MegapoolStaking, mega.StakingBalance)
	}

	// Add node credits
	for _, node := range state.NodeDetails {
		balances.NodeCreditBalance.Add(balances.NodeCreditBalance, node.DepositCreditBalance.BigInt())
	}

	// Add distributor shares
	for _, share := range distributorShares {
		balances.DistributorShareTotal.Add(balances.DistributorShareTotal, share)
	}

	// Return
	return balances, nil

}

func (t *Task) getMegapoolBalanceDetails(megapoolAddress common.Address, state *state.NetworkStateIndex, megapoolDetails rpstate.NativeMegapoolDetails, rewardCalc rewardSplitCalculator, wFinder withdrawalFinder) (megapoolBalanceDetail, error) {
	megapoolBalanceDetails := megapoolBalanceDetail{}
	megapoolValidators := state.MegapoolToPubkeysMap[megapoolAddress]
	// iterate the megapoolValidators array
	megapoolBeaconBalanceTotal := big.NewInt(0)
	megapoolStakingBalance := big.NewInt(0)
	blockEpoch := state.BeaconSlotNumber / state.BeaconConfig.SlotsPerEpoch

	totalWithdrawnBalance := big.NewInt(0)
	for _, megapoolValidatorKey := range megapoolValidators {
		// Grab the validator details from the pubkey
		megapoolValidatorDetails := state.MegapoolValidatorDetails[megapoolValidatorKey]
		megapoolValidatorInfo, exists := state.GetMegapoolValidatorInfo(megapoolAddress, megapoolValidatorKey)
		if !exists {
			continue
		}

		// If the validator was dissolved, exited, or in queue, ignore the beacon balance
		if megapoolValidatorInfo.ValidatorInfo.Dissolved || megapoolValidatorInfo.ValidatorInfo.Exited || megapoolValidatorInfo.ValidatorInfo.InQueue {
			continue
		}

		// Pre-stake
		if megapoolValidatorInfo.ValidatorInfo.InPrestake {
			megapoolBeaconBalanceTotal.Add(megapoolBeaconBalanceTotal, units.NewMilliEth(uint64(megapoolValidatorInfo.ValidatorInfo.LastRequestedValue)).ToWei().BigInt())
			continue
		}

		// If the validator is exiting, beacon balance = max(beacon balance, withdrawn balance)
		// If the beacon balance is zero we need to find the withdrawn balance from the beacon chain
		if megapoolValidatorInfo.ValidatorInfo.Exiting {
			if megapoolValidatorDetails.Balance == 0 {
				// Find the withdrawn balance from the beacon chain
				searchWithdrawSlot := megapoolValidatorDetails.WithdrawableEpoch * state.BeaconConfig.SlotsPerEpoch
				// Convert the validator index to a uint64
				validatorIndex, err := strconv.ParseUint(megapoolValidatorDetails.Index, 10, 64)
				if err != nil {
					return megapoolBalanceDetails, fmt.Errorf("error converting validator index %s to uint64: %w", megapoolValidatorDetails.Index, err)
				}
				withdrawal, err := wFinder.FindWithdrawal(searchWithdrawSlot, validatorIndex)
				if err != nil {
					return megapoolBalanceDetails, fmt.Errorf("error finding withdrawal for validator %d: %w", validatorIndex, err)
				}
				// Track the withdrawn balance so we can discount it from the pending rewards on the contract
				totalWithdrawnBalance.Add(totalWithdrawnBalance, units.NewGwei(withdrawal.Amount).ToWei().BigInt())
				// Add the withdrawn balance to the beacon balance so its user share is not ignored
				megapoolBeaconBalanceTotal.Add(megapoolBeaconBalanceTotal, units.NewGwei(withdrawal.Amount).ToWei().BigInt())
			} else {
				// Not withdrawn yet, treat it as a staking validator
				megapoolBeaconBalanceTotal.Add(megapoolBeaconBalanceTotal, units.NewGwei(megapoolValidatorDetails.Balance).ToWei().BigInt())
				megapoolStakingBalance.Add(megapoolStakingBalance, units.NewGwei(megapoolValidatorDetails.Balance).ToWei().BigInt())
				megapoolStakingBalance.Sub(megapoolStakingBalance, state.NetworkDetails.ReducedBond.BigInt())
			}
			continue
		}

		// Staked
		if megapoolValidatorInfo.ValidatorInfo.Staked {
			if megapoolValidatorDetails.ActivationEpoch == beacon.FarFutureEpoch || megapoolValidatorDetails.ActivationEpoch > blockEpoch {
				megapoolBeaconBalanceTotal.Add(megapoolBeaconBalanceTotal, units.NewMilliEth(uint64(megapoolValidatorInfo.ValidatorInfo.DepositValue)).ToWei().BigInt())
			} else {
				megapoolBeaconBalanceTotal.Add(megapoolBeaconBalanceTotal, units.NewGwei(megapoolValidatorDetails.Balance).ToWei().BigInt())
				if megapoolValidatorDetails.ActivationEpoch < blockEpoch && megapoolValidatorDetails.ExitEpoch > blockEpoch {
					megapoolStakingBalance.Add(megapoolStakingBalance, units.NewGwei(megapoolValidatorDetails.Balance).ToWei().BigInt())
					megapoolStakingBalance.Sub(megapoolStakingBalance, state.NetworkDetails.ReducedBond.BigInt())
				}
			}
			continue
		}

	}

	megapoolBalanceDetails.BeaconBalanceTotal = megapoolBeaconBalanceTotal
	megapoolBalanceDetails.StakingBalance = megapoolStakingBalance
	megapoolBalanceDetails.UserCapital = megapoolDetails.UserCapital.BigInt()
	megapoolBalanceDetails.ContractBalance = megapoolDetails.EthBalance.BigInt()

	// Rewards := total beacon balance increase + pending rewards on the megapool contract (already subtract the refund and assigned value) - total withdrawn balance
	pendingRewards := big.NewInt(0).Sub(megapoolDetails.PendingRewards.BigInt(), totalWithdrawnBalance)

	beaconBalanceIncrease := big.NewInt(0).Sub(megapoolBeaconBalanceTotal, megapoolDetails.UserCapital.BigInt())
	beaconBalanceIncrease = beaconBalanceIncrease.Sub(beaconBalanceIncrease, megapoolDetails.NodeBond.BigInt())
	rewards := big.NewInt(0).Add(beaconBalanceIncrease, pendingRewards)

	megapoolBalanceDetails.RethRewards = big.NewInt(0)
	if rewards.Cmp(big.NewInt(0)) > 0 {
		rewardsSplit, err := rewardCalc.CalculateRewards(megapoolAddress, rewards, state.ElBlockNumber)
		if err != nil {
			return megapoolBalanceDetail{}, fmt.Errorf("error calculating rewards split: %w", err)
		}
		megapoolBalanceDetails.RethRewards = rewardsSplit.RethRewards.BigInt()
	} else if rewards.Cmp(big.NewInt(0)) != 0 && big.NewInt(0).Add(rewards, megapoolDetails.NodeBond.BigInt()).Cmp(big.NewInt(0)) < 0 {
		// If rewards are negative, and surpass the node bond, the amount surpassing the node bond should be assigned to the rETH share
		megapoolBalanceDetails.RethRewards = big.NewInt(0).Add(rewards, megapoolDetails.NodeBond.BigInt())
	}

	return megapoolBalanceDetails, nil
}

// Get minipool balance details
func (t *Task) getMinipoolBalanceDetails(mpd *rpstate.NativeMinipoolDetails, state *state.NetworkStateIndex) validatorBalanceDetails {

	status := mpd.Status
	userDepositBalance := mpd.UserDepositBalance
	mpType := mpd.DepositType
	validator := state.MinipoolValidatorDetails[mpd.Pubkey]

	blockEpoch := state.BeaconSlotNumber / state.BeaconConfig.SlotsPerEpoch

	// Ignore vacant minipools
	if mpd.IsVacant {
		return validatorBalanceDetails{
			UserBalance: big.NewInt(0),
		}
	}

	// Dissolved minipools don't contribute to rETH
	if status == rptypes.Dissolved {
		return validatorBalanceDetails{
			UserBalance: big.NewInt(0),
		}
	}

	// Use user deposit balance if initialized or prelaunch
	if status == rptypes.Initialized || status == rptypes.Prelaunch {
		return validatorBalanceDetails{
			UserBalance: userDepositBalance.BigInt(),
		}
	}

	// "Broken" LEBs rolled back to a pre-Atlas delegate cannot use the on-chain
	// calculateUserShare (which reads userDepositBalanceLegacy == MaxUint256 and returns
	// the entire balance). Emulate the v3 RocketMinipoolDelegate.calculateUserShare math
	// off-chain so toggling between v2 and v3 produces an identical user balance across
	// all states (active, slashed, user-distributed, and finalised).
	if mpd.DepositType == rptypes.Variable && (mpd.Version == 1 || mpd.Version == 2) {
		totalBalance := new(big.Int).Set(mpd.Balance.BigInt())
		totalBalance.Add(totalBalance, units.NewGwei(validator.Balance).ToWei().BigInt())
		totalBalance.Sub(totalBalance, mpd.NodeRefundBalance.BigInt())
		return validatorBalanceDetails{
			IsStaking:   (validator.Exists && validator.ActivationEpoch < blockEpoch && validator.ExitEpoch > blockEpoch),
			UserBalance: calculateV3VariableUserShare(totalBalance, mpd.NodeDepositBalance.BigInt(), mpd.NodeFee.BigInt(), mpd.PenaltyRate.BigInt()),
		}
	}

	// Use user deposit balance if validator not yet active on beacon chain at block
	if !validator.Exists || validator.ActivationEpoch >= blockEpoch {
		return validatorBalanceDetails{
			UserBalance: userDepositBalance.BigInt(),
		}
	}

	// Here userBalance is CalculateUserShare(beaconBalance + minipoolBalance - refund)
	userBalance := mpd.UserShareOfBalanceIncludingBeacon
	if userDepositBalance.IsZero() && mpType == rptypes.Full {
		return validatorBalanceDetails{
			IsStaking:   (validator.ExitEpoch > blockEpoch),
			UserBalance: userBalance.Sub(units.NewEth(16).ToWei()).BigInt(), // Remove 16 ETH from the user balance for full minipools in the refund queue
		}
	}
	return validatorBalanceDetails{
		IsStaking:   (validator.ExitEpoch > blockEpoch),
		UserBalance: userBalance.BigInt(),
	}

}

var (
	minipoolCalcBase         = units.NewEth(1).ToWei().BigInt()
	minipoolRewardsThreshold = units.NewEth(8).ToWei().BigInt()
	minipoolTotalCapital     = units.NewEth(32).ToWei().BigInt()
)

// calculateV3VariableUserShare mirrors RocketMinipoolDelegate (v3) calculateUserShare
// for a bond-reduced Variable minipool rolled back to a legacy delegate,
// where userCapital = 32 ETH - nodeCapital.
func calculateV3VariableUserShare(totalBalance, nodeCapital, nodeFee, penaltyRate *big.Int) *big.Int {
	if totalBalance.Sign() <= 0 {
		return big.NewInt(0)
	}
	if nodeCapital.Cmp(minipoolTotalCapital) >= 0 {
		return big.NewInt(0)
	}
	userCapital := new(big.Int).Sub(minipoolTotalCapital, nodeCapital)

	var nodeShare *big.Int
	if totalBalance.Cmp(minipoolRewardsThreshold) < 0 {
		// Sub-8 ETH balance is treated as skimmed rewards (no penalty applied, matching v3)
		nodeShare = calculateV3NodeRewards(nodeCapital, userCapital, nodeFee, totalBalance)
	} else {
		nodeShare = big.NewInt(0)
		if totalBalance.Cmp(minipoolTotalCapital) > 0 {
			rewards := new(big.Int).Sub(totalBalance, minipoolTotalCapital)
			nodeShare = new(big.Int).Add(nodeCapital, calculateV3NodeRewards(nodeCapital, userCapital, nodeFee, rewards))
		} else if totalBalance.Cmp(userCapital) > 0 {
			nodeShare = new(big.Int).Sub(totalBalance, userCapital)
		}

		if penaltyRate.Sign() > 0 {
			penaltyAmount := new(big.Int).Mul(nodeShare, penaltyRate)
			penaltyAmount.Quo(penaltyAmount, minipoolCalcBase)
			if penaltyAmount.Cmp(nodeShare) > 0 {
				penaltyAmount.Set(nodeShare)
			}
			nodeShare.Sub(nodeShare, penaltyAmount)
		}
	}

	if nodeShare.Cmp(totalBalance) >= 0 {
		return big.NewInt(0)
	}
	return new(big.Int).Sub(totalBalance, nodeShare)
}

// calculateV3NodeRewards mirrors RocketMinipoolDelegate (v3) calculateNodeRewards.
func calculateV3NodeRewards(nodeCapital, userCapital, nodeFee, rewards *big.Int) *big.Int {
	capital := new(big.Int).Add(userCapital, nodeCapital)
	nodePortion := new(big.Int).Mul(rewards, nodeCapital)
	nodePortion.Quo(nodePortion, capital)

	userPortion := new(big.Int).Sub(rewards, nodePortion)
	commission := new(big.Int).Mul(userPortion, nodeFee)
	commission.Quo(commission, minipoolCalcBase)

	return new(big.Int).Add(nodePortion, commission)
}

// Calculate the total ETH balance and the rETH rate
func (b *networkBalances) calculateTotalEthAndRethRate(maxRethDelta units.Wei, lastSubmissionRate float64) {

	// Calculate total ETH balance
	totalEth := big.NewInt(0)
	totalEth.Sub(totalEth, b.NodeCreditBalance)
	totalEth.Add(totalEth, b.DepositPool)
	totalEth.Add(totalEth, b.MinipoolsTotal)
	totalEth.Add(totalEth, b.MegapoolsUserShareTotal)
	totalEth.Add(totalEth, b.RETHContract)
	totalEth.Add(totalEth, b.DistributorShareTotal)
	totalEth.Add(totalEth, b.SmoothingPoolShare)

	ratio := legacyWeiToEth(totalEth) / legacyWeiToEth(b.RETHSupply)

	b.OriginalTotalBalanceWei = totalEth
	b.OriginalRatioWei = legacyEthToWei(ratio)

	b.TotalStaking = big.NewInt(0).Add(b.MinipoolsStaking, b.MegapoolStaking)
	// Apply the max Reth delta
	b.applyMaxRethDelta(maxRethDelta.BigInt(), lastSubmissionRate)

}

// Submit network balances
func (t *Task) submitBalances(balances networkBalances) error {

	// Log
	logger.Printlnf("Submitting network balances for block %d...", balances.Block)

	sent, err := t.Transact(&logger, "submit network balances",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			limits, err := network.EstimateSubmitBalancesGas(t.RP, balances.Block, balances.SlotTimestamp, balances.ClampedTotalBalanceWei, balances.TotalStaking, balances.RETHSupply, opts)
			if err != nil && enableSubmissionAfterConsensus_Balances && strings.Contains(err.Error(), "Network balances for an equal or higher block are set") {
				// Override the gas info to force a submission
				logger.Println("Network balance consensus has already been reached but submitting anyway for the health check.")
				return gaslimit.Limits{
					Estimated: utils.BalanceSubmissionForcedGas,
					Safe:      utils.BalanceSubmissionForcedGas,
				}, nil
			}
			return limits, err
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return network.SubmitBalances(t.RP, balances.Block, balances.SlotTimestamp, balances.ClampedTotalBalanceWei, balances.TotalStaking, balances.RETHSupply, opts)
		})
	if err != nil || !sent {
		return err
	}

	// Log
	logger.Printlnf("Successfully submitted network balances for block %d.", balances.Block)

	// Return
	return nil

}

// legacyWeiToEth and legacyEthToWei are verbatim copies of the old
// shared/math.WeiToEth and shared/math.EthToWei. They convert through float64
// (and big.Float, truncating), so they lose precision and are off by a wei for
// many inputs. Do NOT use them anywhere else: use shared/units instead.
//
// They exist only because the rETH ratio submitted by the oDAO must be
// bit-for-bit identical across every watchtower. Changing how the ratio is
// computed requires a coordinated release, so the old float math is preserved
// here until that happens.
//
//nolint:forbidigo // intentionally float; see above
func legacyWeiToEth(wei *big.Int) float64 {
	if wei == nil {
		return 0
	}
	var weiFloat big.Float
	var eth big.Float
	weiFloat.SetInt(wei)
	eth.Quo(&weiFloat, big.NewFloat(1e18))
	eth64, _ := eth.Float64()
	return eth64
}

// See legacyWeiToEth.
//
//nolint:forbidigo // intentionally float; see legacyWeiToEth
func legacyEthToWei(eth float64) *big.Int {
	var ethFloat big.Float
	var weiFloat big.Float
	var wei big.Int
	ethFloat.SetString(strconv.FormatFloat(eth, 'f', -1, 64))
	weiFloat.Mul(&ethFloat, big.NewFloat(1e18))
	weiFloat.Int(&wei)
	return &wei
}
