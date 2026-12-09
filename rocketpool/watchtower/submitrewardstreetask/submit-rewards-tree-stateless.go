package submitrewardstreetask

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rewards"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/tokens"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	hexutil "github.com/rocket-pool/smartnode/shared/hex"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/math"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rprewards "github.com/rocket-pool/smartnode/shared/services/rewards"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Submit rewards Merkle Tree task
type Task struct {
	c                *cli.Command
	log              *log.ColorLogger
	errLog           *log.ColorLogger
	cfg              *config.RocketPoolConfig
	w                wallet.Wallet
	rp               *rocketpool.RocketPool
	ec               rocketpool.ExecutionClient
	bc               beacon.Client
	lock             *sync.Mutex
	isRunning        bool
	generationPrefix string
	m                *state.NetworkStateManager

	// Wait after Run; nil means task.DefaultCooldown
	cooldown *time.Duration
}

var _ task.Task = (*Task)(nil)

// GetCooldown returns how long the task loop waits after running this task.
func (t *Task) GetCooldown() time.Duration {
	if t.cooldown == nil {
		return task.DefaultCooldown
	}
	return *t.cooldown
}

// Create submit rewards Merkle Tree task
const submitRewardsTreeColor = color.FgHiCyan
const errorColor = color.FgRed

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(submitRewardsTreeColor)
	errorLogger := log.NewColorLogger(errorColor)

	// Get services
	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return err
	}
	ec, err := services.GetEthClient(c)
	if err != nil {
		return err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return err
	}

	lock := &sync.Mutex{}
	*t = Task{
		cooldown:         new(5 * time.Second),
		c:                c,
		log:              &logger,
		errLog:           &errorLogger,
		cfg:              cfg,
		ec:               ec,
		bc:               bc,
		w:                w,
		rp:               rp,
		lock:             lock,
		isRunning:        false,
		generationPrefix: "[Merkle Tree]",
		m:                state.NewNetworkStateManager(rp, cfg.Smartnode.GetStateManagerContracts(), bc, &logger),
	}

	return nil
}

// Run checks for a rewards interval to submit. state is nil when the node is
// not on the Oracle DAO; the tree is then only built in Generate mode.
func (t *Task) Run(state *state.NetworkStateIndex) error {
	nodeTrusted := state != nil

	// Wait for clients to sync
	if err := services.WaitEthClientSynced(t.c, true); err != nil {
		return err
	}
	if err := services.WaitBeaconClientSynced(t.c, true); err != nil {
		return err
	}

	// Get node account
	nodeAccount, err := t.w.GetNodeAccount()
	if err != nil {
		return err
	}

	// Check node trusted status
	if !nodeTrusted {
		if t.cfg.Smartnode.RewardsTreeMode.Value.(cfgtypes.RewardsMode) != cfgtypes.RewardsMode_Generate {
			return nil
		}
		// Create the state, since it's not done except for manual generators
		latestBlock, err := t.m.GetLatestBeaconBlock()
		if err != nil {
			return fmt.Errorf("error getting latest Beacon block: %w", err)
		}
		ns, err := t.m.GetStateForSlot(latestBlock.Slot)
		if err != nil {
			return fmt.Errorf("error getting state for beacon slot %d: %w", latestBlock.Slot, err)
		}
		state = ns.ToIndexedNetworkState()
	}

	// Log
	t.log.Println("Checking for rewards checkpoint...")

	// Check if a rewards interval has passed and needs to be calculated
	startTime := state.NetworkDetails.IntervalStart
	intervalTime := state.NetworkDetails.IntervalDuration

	// Adjust for the first interval by making the start time the RPL inflation interval start time
	if startTime.Equal(time.Unix(0, 0)) {
		opts := &bind.CallOpts{
			BlockNumber: big.NewInt(0).SetUint64(state.ElBlockNumber),
		}
		startTime, err = tokens.GetRPLInflationIntervalStartTime(t.rp, opts)
		if err != nil {
			return fmt.Errorf("start time is zero, but error getting Rocket Pool deployment block: %w", err)
		}
		t.log.Printlnf("NOTE: rewards pool interval start time is 0, using the inflation interval start time according to the RPL token (%s)", startTime.String())
	}

	// Calculate the end time, which is the number of intervals that have gone by since the current one's start
	genesisTime := time.Unix(int64(state.BeaconConfig.GenesisTime), 0)
	secondsSinceGenesis := time.Duration(state.BeaconConfig.SecondsPerSlot*state.BeaconSlotNumber) * time.Second
	stateTime := genesisTime.Add(secondsSinceGenesis)
	timeSinceStart := stateTime.Sub(startTime)
	intervalsPassed := timeSinceStart / intervalTime
	endTime := startTime.Add(intervalTime * intervalsPassed)
	if intervalsPassed == 0 {
		return nil
	}

	// Get the block and timestamp of the consensus block that best matches the end time
	snapshotEnd, err := t.getSnapshotEnd(endTime, state)
	if err != nil {
		return err
	}
	snapshotBeaconBlock := snapshotEnd.ConsensusBlock
	elBlockNumber := snapshotEnd.ExecutionBlock

	// Get the number of the EL block matching the CL snapshot block
	snapshotElBlockHeader, err := t.ec.HeaderByNumber(context.Background(), big.NewInt(int64(elBlockNumber)))
	if err != nil {
		return err
	}
	elBlockIndex := snapshotElBlockHeader.Number.Uint64()

	// Get the current interval
	currentIndex := state.NetworkDetails.RewardIndex
	currentIndexBig := big.NewInt(0).SetUint64(currentIndex)

	// Check if rewards generation is already running
	t.lock.Lock()
	if t.isRunning {
		t.log.Println("Tree generation is already running in the background.")
		t.lock.Unlock()
		return nil
	}
	t.lock.Unlock()

	// Get the expected file paths
	rewardsTreePathJSON := t.cfg.Smartnode.GetRewardsTreePath(currentIndex, true, config.RewardsExtensionJSON)
	compressedRewardsTreePathJSON := rewardsTreePathJSON + config.RewardsTreeIpfsExtension

	// Check if we can reuse an existing file for this interval
	if t.isExistingRewardsFileValid(rewardsTreePathJSON, uint64(intervalsPassed)) {
		if !nodeTrusted {
			t.log.Printlnf("Merkle rewards tree for interval %d already exists at %s.", currentIndex, rewardsTreePathJSON)
			return nil
		}

		// Return if this node has already submitted the tree for the current interval and there's a file present
		hasSubmitted, err := t.hasSubmittedTree(nodeAccount.Address, currentIndexBig)
		if err != nil {
			return fmt.Errorf("error checking if Merkle tree submission has already been processed: %w", err)
		}
		if hasSubmitted {
			return nil
		}

		t.log.Printlnf("Merkle rewards tree for interval %d already exists at %s, attempting to resubmit...", currentIndex, rewardsTreePathJSON)

		// Deserialize the file
		localRewardsFile, err := rprewards.ReadLocalRewardsFile(rewardsTreePathJSON)
		if err != nil {
			return fmt.Errorf("Error reading rewards tree file: %w", err)
		}

		proofWrapper := localRewardsFile.Impl()

		// Save the compressed file - ignoring the cid as we stopped using it
		_, _, err = localRewardsFile.CreateCompressedFileAndCid()
		if err != nil {
			return fmt.Errorf("Error getting CID for file %s: %w", compressedRewardsTreePathJSON, err)
		}

		// Submit to the contracts
		submitted, err := t.submitRewardsSnapshot(currentIndexBig, snapshotBeaconBlock, elBlockIndex, proofWrapper, "", big.NewInt(int64(intervalsPassed)))
		if err != nil {
			return fmt.Errorf("Error submitting rewards snapshot: %w", err)
		}
		if submitted {
			t.log.Printlnf("Successfully submitted rewards snapshot for interval %d.", currentIndex)
		}
		return nil
	}

	// Generate the tree
	t.generateTree(intervalsPassed, nodeTrusted, currentIndex, snapshotEnd, elBlockIndex, startTime, endTime, snapshotElBlockHeader)

	// Done
	return nil

}

func (t *Task) handleError(err error) {
	t.errLog.Println(fmt.Errorf("%s %w", t.generationPrefix, err))
	t.errLog.Println("*** Rewards tree generation failed. ***")
	t.lock.Lock()
	t.isRunning = false
	t.lock.Unlock()
}

// Print a message from the tree generation goroutine
func (t *Task) printMessage(message string) {
	t.log.Printlnf("%s %s", t.generationPrefix, message)
}

// Checks to see if an existing rewards file is still valid
func (t *Task) isExistingRewardsFileValid(rewardsTreePath string, intervalsPassed uint64) bool {

	_, err := os.Stat(rewardsTreePath)
	if os.IsNotExist(err) {
		return false
	}

	// The file already exists, attempt to read it
	localRewardsFile, err := rprewards.ReadLocalRewardsFile(rewardsTreePath)
	if err != nil {
		t.log.Printlnf("WARNING: failed to read %s: %s\nRegenerating file...\n", rewardsTreePath, err.Error())
		return false
	}

	// Compare the number of intervals in it with the current number of intervals
	proofWrapper := localRewardsFile.Impl()
	if proofWrapper.GetIntervalsPassed() != intervalsPassed {
		t.log.Printlnf("Existing file for interval %d had %d intervals passed but %d have passed now, regenerating file...\n",
			proofWrapper.GetIndex(),
			proofWrapper.GetIntervalsPassed(),
			intervalsPassed,
		)
		return false
	}

	// File's good and it has the same number of intervals passed, so use it
	return true

}

// Kick off the tree generation goroutine
func (t *Task) generateTree(intervalsPassed time.Duration, nodeTrusted bool, currentIndex uint64, snapshotEnd *rprewards.SnapshotEnd, elBlockIndex uint64, startTime time.Time, endTime time.Time, snapshotElBlockHeader *types.Header) {

	go func() {
		t.lock.Lock()
		t.isRunning = true
		t.lock.Unlock()

		// Get an appropriate client
		client, err := utils.GetBestApiClient(t.rp, t.cfg, t.printMessage, snapshotElBlockHeader.Number)
		if err != nil {
			t.handleError(err)
			return
		}

		// Generate the tree
		err = t.generateTreeImpl(client, intervalsPassed, nodeTrusted, currentIndex, snapshotEnd, elBlockIndex, startTime, endTime, snapshotElBlockHeader)
		if err != nil {
			t.handleError(err)
		}

		t.lock.Lock()
		t.isRunning = false
		t.lock.Unlock()
	}()

}

// Implementation for rewards tree generation using a viable EC
func (t *Task) generateTreeImpl(rp *rocketpool.RocketPool, intervalsPassed time.Duration, nodeTrusted bool, currentIndex uint64, snapshotEnd *rprewards.SnapshotEnd, elBlockIndex uint64, startTime time.Time, endTime time.Time, snapshotElBlockHeader *types.Header) error {
	snapshotBeaconBlock := snapshotEnd.ConsensusBlock

	// Log
	if uint64(intervalsPassed) > 1 {
		t.log.Printlnf("WARNING: %d intervals have passed since the last rewards checkpoint was submitted! Rolling them into one...", uint64(intervalsPassed))
	}
	t.log.Printlnf("Rewards checkpoint has passed, starting Merkle tree generation for interval %d in the background.\n%s Snapshot Beacon block = %d, EL block = %d, running from %s to %s", currentIndex, t.generationPrefix, snapshotBeaconBlock, elBlockIndex, startTime, endTime)

	// Create a new state gen manager
	mgr := state.NewNetworkStateManager(rp, t.cfg.Smartnode.GetStateManagerContracts(), t.bc, t.log)

	// Create a new state for the target block
	state, err := mgr.GetStateForSlot(snapshotBeaconBlock)
	if err != nil {
		return fmt.Errorf("couldn't get network state for EL block %d, Beacon slot %d: %w", elBlockIndex, snapshotBeaconBlock, err)
	}

	// Generate the rewards file
	treegen, err := rprewards.NewTreeGenerator(t.log, t.generationPrefix, rprewards.NewRewardsExecutionClientFromConfig(rp, t.cfg), t.cfg, t.bc, currentIndex, startTime, endTime, snapshotEnd, snapshotElBlockHeader, uint64(intervalsPassed))
	if err != nil {
		return fmt.Errorf("Error creating Merkle tree generator: %w", err)
	}
	treeResult, err := treegen.GenerateTree(state)
	if err != nil {
		return fmt.Errorf("Error generating Merkle tree: %w", err)
	}
	rewardsFile := treeResult.RewardsFile
	for address, network := range treeResult.InvalidNetworkNodes {
		t.printMessage(fmt.Sprintf("WARNING: Node %s has invalid network %d assigned! Using 0 (mainnet) instead.", address.Hex(), network))
	}

	// Save the files
	t.printMessage("Generation complete! Saving files...")
	_, _, err = treegen.SaveFiles(treeResult, nodeTrusted)
	if err != nil {
		return fmt.Errorf("Error writing rewards artifacts to disk: %w", err)
	}

	if nodeTrusted {
		// Submit to the contracts
		submitted, err := t.submitRewardsSnapshot(big.NewInt(int64(currentIndex)), snapshotBeaconBlock, elBlockIndex, rewardsFile, "", big.NewInt(int64(intervalsPassed)))
		if err != nil {
			return fmt.Errorf("Error submitting rewards snapshot: %w", err)
		}
		if submitted {
			t.printMessage(fmt.Sprintf("Successfully submitted rewards snapshot for interval %d.", currentIndex))
		}
	} else {
		t.printMessage(fmt.Sprintf("Successfully generated rewards snapshot for interval %d.", currentIndex))
	}

	return nil

}

// Submit rewards info to the contracts
func (t *Task) submitRewardsSnapshot(index *big.Int, consensusBlock uint64, executionBlock uint64, rewardsFile rprewards.IRewardsFile, cid string, intervalsPassed *big.Int) (bool, error) {

	treeRootBytes, err := hex.DecodeString(hexutil.RemovePrefix(rewardsFile.GetMerkleRoot()))
	if err != nil {
		return false, fmt.Errorf("Error decoding merkle root: %w", err)
	}
	treeRoot := common.BytesToHash(treeRootBytes)

	// Create the arrays of rewards per network
	collateralRplRewards := []*big.Int{}
	oDaoRplRewards := []*big.Int{}
	nodeOperatorSmoothingPoolEthRewardsAndVoterShare := []*big.Int{}

	// Create the total rewards for each network
	for network := uint64(0); rewardsFile.HasRewardsForNetwork(network); network++ {

		collateralRplRewards = append(collateralRplRewards, zeroIfNil(rewardsFile.GetNetworkCollateralRpl(network)))
		oDaoRplRewards = append(oDaoRplRewards, zeroIfNil(rewardsFile.GetNetworkOracleDaoRpl(network)))
		nodeOperatorSmoothingPoolEthRewardsAndVoterShare = append(nodeOperatorSmoothingPoolEthRewardsAndVoterShare, zeroIfNil(rewardsFile.GetNetworkSmoothingPoolEth(network)))
	}

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return false, err
	}

	var gasLimits gaslimit.Limits

	submission := rewards.RewardSubmission{
		RewardIndex:      index,
		ExecutionBlock:   big.NewInt(0).SetUint64(executionBlock),
		ConsensusBlock:   big.NewInt(0).SetUint64(consensusBlock),
		MerkleRoot:       treeRoot,
		IntervalsPassed:  intervalsPassed,
		TreasuryETH:      zeroIfNil(rewardsFile.GetTotalProtocolDaoEth()),
		TreasuryRPL:      zeroIfNil(rewardsFile.GetTotalProtocolDaoRpl()),
		NodeRPL:          collateralRplRewards,
		TrustedNodeRPL:   oDaoRplRewards,
		NodeETH:          nodeOperatorSmoothingPoolEthRewardsAndVoterShare,
		UserETH:          zeroIfNil(rewardsFile.GetTotalPoolStakerSmoothingPoolEth()),
		SmoothingPoolETH: zeroIfNil(rewardsFile.GetTotalSmoothingPoolBalance()),
	}

	// Skip submission if the period has already reached consensus.
	currentRewardIndex, err := t.rp.GetRewardIndex(nil)
	if err != nil {
		t.log.Printlnf("Could not get current reward index: %s.", err.Error())
		t.log.Printlnf("Proceeding with submission.")
	} else if index.Cmp(currentRewardIndex) < 0 {
		t.log.Printlnf("Rewards period %s has already reached consensus (current index is %s), skipping submission.", index.String(), currentRewardIndex.String())
		return false, nil
	}

	// Get the gas limit
	gasLimits, err = rewards.EstimateSubmitRewardSnapshotGas(t.rp, submission, opts)
	if err != nil {
		return false, fmt.Errorf("Could not estimate the gas required to submit the rewards tree: %w", err)
	}

	// Print the gas info
	maxFee := utils.GetWatchtowerMaxFee(t.cfg).ToWei()
	if !gasLimits.PrintAndCheck(false, units.NewGwei(0), t.log, maxFee, 0) {
		return false, nil
	}

	opts.GasFeeCap = maxFee.BigInt()
	opts.GasTipCap = utils.GetWatchtowerPrioFee(t.cfg).ToWei().BigInt()
	opts.GasLimit = gasLimits.Safe

	var hash common.Hash
	// Submit rewards snapshot
	hash, err = rewards.SubmitRewardSnapshot(t.rp, submission, opts)
	if err != nil {
		return false, err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, t.log)
	if err != nil {
		return false, err
	}

	return true, nil
}

func zeroIfNil(v *big.Int) *big.Int {
	if v == nil {
		return big.NewInt(0)
	}
	return v
}

// Get the first finalized, successful consensus block that occurred after the given target time
func (t *Task) getSnapshotEnd(endTime time.Time, state *state.NetworkStateIndex) (*rprewards.SnapshotEnd, error) {

	// Get the beacon head
	beaconHead, err := t.bc.GetBeaconHead()
	if err != nil {
		return nil, fmt.Errorf("Error getting Beacon head: %w", err)
	}

	// Get the target block number
	eth2Config := state.BeaconConfig
	genesisTime := time.Unix(int64(eth2Config.GenesisTime), 0)
	totalTimespan := endTime.Sub(genesisTime)
	targetSlot := uint64(math.Ceil(totalTimespan.Seconds() / float64(eth2Config.SecondsPerSlot)))
	targetSlotEpoch := targetSlot / eth2Config.SlotsPerEpoch
	targetSlot = targetSlotEpoch*eth2Config.SlotsPerEpoch + (eth2Config.SlotsPerEpoch - 1) // The target slot becomes the last one in the Epoch
	requiredEpoch := targetSlotEpoch + 1                                                   // The smoothing pool requires 1 epoch beyond the target to be finalized, to check for late attestations

	// Check if the required epoch is finalized yet
	if beaconHead.FinalizedEpoch < requiredEpoch {
		return nil, fmt.Errorf("Snapshot end time = %s, slot (epoch) = %d (%d)... waiting until epoch %d is finalized (currently %d).", endTime, targetSlot, targetSlotEpoch, requiredEpoch, beaconHead.FinalizedEpoch)
	}

	out := &rprewards.SnapshotEnd{
		Slot: targetSlot,
	}

	// Get the first successful block
	for {
		// Try to get the current block
		block, exists, err := t.bc.GetBeaconBlock(fmt.Sprint(targetSlot))
		if err != nil {
			return nil, fmt.Errorf("Error getting Beacon block %d: %w", targetSlot, err)
		}

		// If the block was missing, try the previous one
		if !exists {
			t.log.Printlnf("Slot %d was missing, trying the previous one...", targetSlot)
			targetSlot--
			continue
		}

		// Gloas blocks only commit to the EL block hash, so the number has to be resolved
		elBlockNumber, hasElBlock, err := beacon.ResolveExecutionBlockNumber(context.Background(), t.ec, block)
		if err != nil {
			return nil, err
		}
		if !hasElBlock {
			t.log.Printlnf("Slot %d has no execution block, trying the previous one...", targetSlot)
			targetSlot--
			continue
		}

		// Ok, we have the first proposed finalized block - this is the one to use for the snapshot!
		out.ConsensusBlock = targetSlot
		out.ExecutionBlock = elBlockNumber
		break
	}

	return out, nil
}

// Check whether the rewards tree for the current interval been submitted by the node
func (t *Task) hasSubmittedTree(nodeAddress common.Address, index *big.Int) (bool, error) {
	stringArgument, err := abi.NewType("string", "string", nil)
	if err != nil {
		return false, err
	}
	addressArgument, err := abi.NewType("address", "address", nil)
	if err != nil {
		return false, err
	}
	uint256Argument, err := abi.NewType("uint256", "uint256", nil)
	if err != nil {
		return false, err
	}

	arguments := abi.Arguments{
		{Type: stringArgument}, {Type: addressArgument}, {Type: uint256Argument},
	}

	packedBytes, err := arguments.Pack("rewards.snapshot.submitted.node", nodeAddress, index)
	if err != nil {
		return false, err
	}

	return t.rp.RocketStorage.GetBool(nil, crypto.Keccak256Hash(packedBytes))
}
