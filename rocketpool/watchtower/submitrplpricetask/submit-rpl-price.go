package submitrplpricetask

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/rocket-pool/smartnode/bindings/dao/trustednode"
	"github.com/rocket-pool/smartnode/bindings/network"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"

	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/units"
)

const (
	OptimismMessengerAbi string = `[
		{
		"inputs": [],
		"name": "rateStale",
		"outputs": [
			{
			"internalType": "bool",
			"name": "",
			"type": "bool"
			}
		],
		"stateMutability": "view",
		"type": "function"
		},
		{
		"inputs": [],
		"name": "submitRate",
		"outputs": [],
		"stateMutability": "nonpayable",
		"type": "function"
		}
	]`

	PolygonMessengerAbi string = `[
		{
		"inputs": [],
		"name": "rateStale",
		"outputs": [
			{
			"internalType": "bool",
			"name": "",
			"type": "bool"
			}
		],
		"stateMutability": "view",
		"type": "function"
		},
		{
		"inputs": [],
		"name": "submitRate",
		"outputs": [],
		"stateMutability": "nonpayable",
		"type": "function"
		}
	]`

	ArbitrumMessengerAbi string = `[
		{
		"inputs": [],
		"name": "rateStale",
		"outputs": [
			{
			"internalType": "bool",
			"name": "",
			"type": "bool"
			}
		],
		"stateMutability": "view",
		"type": "function"
		},
		{
		"inputs": [
			{
			"internalType": "uint256",
			"name": "_maxSubmissionCost",
			"type": "uint256"
			},
			{
			"internalType": "uint256",
			"name": "_gasLimit",
			"type": "uint256"
			},
			{
			"internalType": "uint256",
			"name": "_gasPriceBid",
			"type": "uint256"
			}
		],
		"name": "submitRate",
		"outputs": [],
		"stateMutability": "payable",
		"type": "function"
		}
	]`

	zkSyncEraMessengerAbi string = `[
		{
			"inputs": [],
			"name": "rateStale",
			"outputs": [
			{
				"internalType": "bool",
				"name": "",
				"type": "bool"
			}
			],
			"stateMutability": "view",
			"type": "function"
		},
		{
			"inputs": [
			{
				"internalType": "uint256",
				"name": "_l2GasLimit",
				"type": "uint256"
			},
			{
				"internalType": "uint256",
				"name": "_l2GasPerPubdataByteLimit",
				"type": "uint256"
			}
			],
			"name": "submitRate",
			"outputs": [],
			"stateMutability": "payable",
			"type": "function"
		}
	]`

	ScrollMessengerAbi string = `[
		{
		"inputs": [],
		"name": "rateStale",
		"outputs": [
			{
			"internalType": "bool",
			"name": "",
			"type": "bool"
			}
		],
		"stateMutability": "view",
		"type": "function"
		},
		{
		"inputs": [
			{
			"internalType": "uint256",
			"name": "_l2GasLimit",
			"type": "uint256"
			}
		],
		"name": "submitRate",
		"outputs": [],
		"stateMutability": "payable",
		"type": "function"
		}
	]`

	ScrollFeeEstimatorAbi string = `[
		{
			"inputs": [
				{
				"internalType": "uint256",
				"name": "_l2GasLimit",
				"type": "uint256"
				}
			],
			"name": "estimateCrossDomainMessageFee",
			"outputs": [ 
				{
				"internalType":"uint256","name":"","type":"uint256"
				}
			]
			,"stateMutability":"view",
			"type": "function"
		}
	]`

	RplTwapPoolAbi string = `[
		{
		"inputs": [{
			"internalType": "uint32[]",
			"name": "secondsAgos",
			"type": "uint32[]"
		}],
		"name": "observe",
		"outputs": [{
			"internalType": "int56[]",
			"name": "tickCumulatives",
			"type": "int56[]"
		}, {
			"internalType": "uint160[]",
			"name": "secondsPerLiquidityCumulativeX128s",
			"type": "uint160[]"
		}],
		"stateMutability": "view",
		"type": "function"
		}
	]`
)

// Settings
const (
	SubmissionKey string = "network.prices.submitted.node.key"
	BlocksPerTurn uint64 = 75 // Approx. 15 minutes

	twapNumberOfSeconds uint32 = 60 * 60 * 12 // 12 hours
)

// getIndexToSubmit deterministically selects the ODAO member index whose turn
// it is to submit during the turn that contains the given block number.
// The shuffle is derived from a keccak256-seeded permutation for the same
func getIndexToSubmit(blockNumber, count uint64) uint64 {
	if count <= 1 {
		return 0
	}

	turn := blockNumber / BlocksPerTurn
	epoch := turn / count
	position := turn % count

	// Seed the shuffle with keccak256(epoch || count) so that adding or
	// removing an ODAO member rerolls the order rather than producing a
	// permutation that happens to overlap with a previous one.
	var seed [16]byte
	binary.BigEndian.PutUint64(seed[0:8], epoch)
	binary.BigEndian.PutUint64(seed[8:16], count)
	digest := crypto.Keccak256(seed[:])

	perm := make([]uint64, count)
	for i := range perm {
		perm[i] = uint64(i)
	}

	offset := 0
	for i := count - 1; i > 0; i-- {
		if offset+8 > len(digest) {
			digest = crypto.Keccak256(digest)
			offset = 0
		}
		r := binary.BigEndian.Uint64(digest[offset : offset+8])
		offset += 8
		j := r % (i + 1)
		perm[i], perm[j] = perm[j], perm[i]
	}

	return perm[position]
}

type poolObserveResponse struct {
	TickCumulatives                    []*big.Int `abi:"tickCumulatives"`
	SecondsPerLiquidityCumulativeX128s []*big.Int `abi:"secondsPerLiquidityCumulativeX128s"`
}

// Submit RPL price task
type Task struct {
	running task.Guard

	task.Services
	task.Cooldown
}

// Create submit RPL price task
const submitRplPriceColor = color.FgYellow

var logger = log.NewTaskLogger(submitRplPriceColor, "submit-rpl-price")

const errorColor = color.FgRed

var errLogger = log.NewTaskLogger(errorColor, "submit-rpl-price")

func New(s *task.Services) task.Task {
	return &Task{Services: *s}
}

// Submit RPL price
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Check if submission is enabled
	if !state.NetworkDetails.SubmitPricesEnabled {
		return nil
	}

	for _, m := range t.l2Messengers() {
		if err := t.submitL2Price(m); err != nil {
			// Not fatal for this task, so log it and carry on
			logger.Errorlnf("Error submitting %s price: %s", m.name, err)
		}
	}

	// Log
	logger.Println("Checking for RPL price checkpoint...")

	lastSubmissionBlock := state.NetworkDetails.PricesBlock

	referenceTimestamp := t.Cfg.Smartnode.PriceBalanceSubmissionReferenceTimestamp.Value.(int64)

	// Get the duration in seconds for the interval between submissions
	submissionIntervalInSeconds := int64(state.NetworkDetails.PricesSubmissionFrequency)
	eth2Config := state.BeaconConfig

	var hasSubmittedPastBlock bool
	var eventFound bool
	var nextSubmissionTime time.Time
	var targetBlockNumber uint64
	var lastSubmissionSlotTimestamp uint64
	var err error
	// Check if the node has submitted prices for the latest block
	if lastSubmissionBlock != 0 {
		var lastSubmissionEvent network.PriceUpdatedEvent
		eventFound, lastSubmissionEvent, err = network.GetPriceUpdatedEvent(t.RP, lastSubmissionBlock, nil)
		if err != nil {
			logger.Errorlnf("Error getting price submission event for block %d", lastSubmissionBlock)
			return err
		}
		if !eventFound {
			logger.Printlnf("No price submission event found for block %d", lastSubmissionBlock)
		} else {
			lastSubmissionSlotTimestamp = lastSubmissionEvent.SlotTimestamp.Uint64()

			hasSubmittedPastBlock, err = t.hasSubmittedSpecificBlockPrices(t.NodeAddress, lastSubmissionBlock, lastSubmissionSlotTimestamp, state.NetworkDetails.RplPrice.BigInt())
			if err != nil {
				logger.Errorlnf("Error checking if node has submitted prices for block %d: %s", lastSubmissionBlock, err.Error())
				return err
			}
		}
	}
	if hasSubmittedPastBlock || lastSubmissionBlock == 0 || !eventFound {
		// If the node participated in consensus, find the next submission target
		var targetBlockHeader *types.Header
		var validTarget bool
		_, nextSubmissionTime, targetBlockHeader, validTarget, err = utils.FindNextSubmissionTarget(t.RP, eth2Config, t.BC, t.RP.Client, lastSubmissionBlock, referenceTimestamp, submissionIntervalInSeconds)
		if err != nil {
			return err
		}
		targetBlockNumber = targetBlockHeader.Number.Uint64()
		if !validTarget {
			if targetBlockNumber == lastSubmissionBlock {
				// No submission needed: Already submitted for this block
				logger.Println("Prices have already been submitted for this block")
			}
			if targetBlockNumber < lastSubmissionBlock {
				logger.Printlnf("Target block %d is behind last submission block %d", targetBlockNumber, lastSubmissionBlock)
			}
			return nil
		}
	}

	if targetBlockNumber > state.ElBlockNumber {
		// No submission needed: Target block in the future
		logger.Println("Not enough time has passed for the next price submission")
		return nil
	}

	if targetBlockNumber == 0 {
		// If the node didn't participate in consensus, use the last submission block as the target block as a health check
		logger.Printlnf("Node has not participated on the consensus for block %d, using it as the target block.", lastSubmissionBlock)
		targetBlockNumber = lastSubmissionBlock
		nextSubmissionTime = time.Unix(int64(lastSubmissionSlotTimestamp), 0)

	}

	// Check if the process is already running
	if !t.running.TryStart() {
		logger.Println("Prices report is already running in the background.")
		return nil
	}

	t.running.Go(func() error {
		logPrefix := "[Price Report]"
		logger.Printlnf("%s Starting price report in a separate thread.", logPrefix)

		// Log
		logger.Printlnf("Getting RPL price for block %d...", targetBlockNumber)

		// Get RPL price at block
		rplPrice, err := t.getRplTwap(targetBlockNumber)
		if err != nil {
			return fmt.Errorf("%s %w", logPrefix, err)
		}

		// Log
		logger.Printlnf("RPL price: %.6f ETH", units.NewWei(rplPrice).ToEth().Truncate(6))

		submissionTimestamp := uint64(nextSubmissionTime.Unix())

		// Check if we have reported these specific values before
		hasSubmittedSpecific, err := t.hasSubmittedSpecificBlockPrices(t.NodeAddress, targetBlockNumber, submissionTimestamp, rplPrice)
		if err != nil {
			return fmt.Errorf("%s %w", logPrefix, err)
		}
		if hasSubmittedSpecific {
			return nil
		}

		// We haven't submitted these values, check if we've submitted any for this block so we can log it
		hasSubmitted, err := t.hasSubmittedBlockPrices(t.NodeAddress, targetBlockNumber, submissionTimestamp)
		if err != nil {
			return fmt.Errorf("%s %w", logPrefix, err)
		}
		if hasSubmitted {
			logger.Printlnf("Have previously submitted out-of-date prices for block %d, trying again...", targetBlockNumber)
		}

		// Log
		logger.Println("Submitting RPL price...")

		// Submit RPL price
		if err := t.submitRplPrice(targetBlockNumber, submissionTimestamp, rplPrice); err != nil {
			return fmt.Errorf("%s could not submit RPL price: %w", logPrefix, err)
		}

		// Log and return
		logger.Printlnf("%s Price report complete.", logPrefix)
		return nil
	}, t.handleError)

	// Return
	return nil

}

func (t *Task) handleError(err error) {
	errLogger.Println(err)
	errLogger.Println("*** Price report failed. ***")
}

// Check whether prices for a block has already been submitted by the node
func (t *Task) hasSubmittedBlockPrices(nodeAddress common.Address, blockNumber uint64, slotTimestamp uint64) (bool, error) {

	blockNumberBuf := make([]byte, 32)
	big.NewInt(int64(blockNumber)).FillBytes(blockNumberBuf)

	slotTimestampBuf := make([]byte, 32)
	big.NewInt(int64(slotTimestamp)).FillBytes(slotTimestampBuf)
	return t.RP.RocketStorage.GetBool(nil, crypto.Keccak256Hash([]byte(SubmissionKey), nodeAddress.Bytes(), blockNumberBuf, slotTimestampBuf))

}

// Check whether specific prices for a block has already been submitted by the node
func (t *Task) hasSubmittedSpecificBlockPrices(nodeAddress common.Address, blockNumber uint64, slotTimestamp uint64, rplPrice *big.Int) (bool, error) {
	blockNumberBuf := make([]byte, 32)
	big.NewInt(int64(blockNumber)).FillBytes(blockNumberBuf)

	slotTimestampBuf := make([]byte, 32)
	big.NewInt(int64(slotTimestamp)).FillBytes(slotTimestampBuf)

	rplPriceBuf := make([]byte, 32)
	rplPrice.FillBytes(rplPriceBuf)

	return t.RP.RocketStorage.GetBool(nil, crypto.Keccak256Hash([]byte(SubmissionKey), nodeAddress.Bytes(), blockNumberBuf, slotTimestampBuf, rplPriceBuf))

}

// Get RPL price via TWAP at block
func (t *Task) getRplTwap(blockNumber uint64) (*big.Int, error) {

	// Initialize call options
	opts := &bind.CallOpts{
		BlockNumber: big.NewInt(int64(blockNumber)),
	}

	poolAddress := t.Cfg.Smartnode.GetRplTwapPoolAddress()
	if poolAddress == "" {
		return nil, fmt.Errorf("RPL TWAP pool contract not deployed on this network")
	}

	// Get a client with the block number available
	client, err := utils.GetBestApiClient(t.RP, t.Cfg, t.printMessage, opts.BlockNumber)
	if err != nil {
		return nil, err
	}

	// Construct the pool contract instance
	parsed, err := abi.JSON(strings.NewReader(RplTwapPoolAbi))
	if err != nil {
		return nil, fmt.Errorf("error decoding RPL TWAP pool ABI: %w", err)
	}
	addr := common.HexToAddress(poolAddress)
	poolContract := bind.NewBoundContract(addr, parsed, client.Client, client.Client, client.Client)
	pool := rocketpool.Contract{
		Contract: poolContract,
		Address:  &addr,
		ABI:      &parsed,
		Client:   client.Client,
	}

	// Get RPL price
	response := poolObserveResponse{}
	interval := twapNumberOfSeconds
	args := []uint32{interval, 0}

	err = pool.Call(opts, &response, "observe", args)
	if err != nil {
		return nil, fmt.Errorf("could not get RPL price at block %d: %w", blockNumber, err)
	}
	if len(response.TickCumulatives) < 2 {
		return nil, fmt.Errorf("TWAP contract didn't have enough tick cumulatives for block %d (raw: %v)", blockNumber, response.TickCumulatives)
	}

	tick := big.NewInt(0).Sub(response.TickCumulatives[1], response.TickCumulatives[0])
	tick.Div(tick, big.NewInt(int64(interval))) // tick = (cumulative[1] - cumulative[0]) / interval

	base := big.NewInt(1_000_100_000_000_000_000) // 1.0001e18
	one := big.NewInt(1_000_000_000_000_000_000)  // 1e18

	numerator := big.NewInt(0).Exp(base, tick, nil) // 1.0001e18 ^ tick
	numerator.Mul(numerator, one)

	denominator := big.NewInt(0).Exp(one, tick, nil) // 1e18 ^ tick
	denominator.Div(numerator, denominator)          // denominator = (1.0001e18^tick / 1e18^tick)

	numerator.Mul(one, one)                               // 1e18 ^ 2
	rplPrice := big.NewInt(0).Div(numerator, denominator) // 1e18 ^ 2 / (1.0001e18^tick * 1e18 / 1e18^tick)

	// Return
	return rplPrice, nil

}

func (t *Task) printMessage(message string) {
	logger.Println(message)
}

// Submit RPL price and total effective RPL stake
func (t *Task) submitRplPrice(blockNumber uint64, slotTimestamp uint64, rplPrice *big.Int) error {

	// Log
	logger.Printlnf("Submitting RPL price for block %d...", blockNumber)

	sent, err := t.Transact(&logger, "submit the RPL price",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return network.EstimateSubmitPricesGas(t.RP, blockNumber, slotTimestamp, rplPrice, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return network.SubmitPrices(t.RP, blockNumber, slotTimestamp, rplPrice, opts)
		})
	if err != nil || !sent {
		return err
	}

	// Log
	logger.Printlnf("Successfully submitted RPL price for block %d.", blockNumber)

	// Return
	return nil

}

// l2Messenger relays the RPL price to an L2
type l2Messenger struct {
	name    string
	address string
	abi     string

	// submitArgs returns the value to send with submitRate and its arguments,
	// for messengers that pay for the L2 transaction; nil if they need neither
	submitArgs func(t *Task) (*big.Int, []any, error)
}

func (t *Task) l2Messengers() []l2Messenger {
	sn := t.Cfg.Smartnode
	return []l2Messenger{
		{name: "Optimism", address: sn.GetOptimismMessengerAddress(), abi: OptimismMessengerAbi},
		{name: "Polygon", address: sn.GetPolygonMessengerAddress(), abi: PolygonMessengerAbi},
		// Submit to both Arbitrum messengers until the first one sunsets
		{name: "Arbitrum V1", address: sn.GetArbitrumMessengerAddress(), abi: ArbitrumMessengerAbi, submitArgs: (*Task).arbitrumSubmitArgs},
		{name: "Arbitrum V2", address: sn.GetArbitrumMessengerAddressV2(), abi: ArbitrumMessengerAbi, submitArgs: (*Task).arbitrumSubmitArgs},
		{name: "zkSync Era", address: sn.GetZkSyncEraMessengerAddress(), abi: zkSyncEraMessengerAbi, submitArgs: (*Task).zkSyncEraSubmitArgs},
		// Base uses the Optimism messenger
		{name: "Base", address: sn.GetBaseMessengerAddress(), abi: OptimismMessengerAbi},
		{name: "Scroll", address: sn.GetScrollMessengerAddress(), abi: ScrollMessengerAbi, submitArgs: (*Task).scrollSubmitArgs},
	}
}

// submitL2Price calls submitRate on the messenger if its rate is stale and
// it's this node's turn to submit
func (t *Task) submitL2Price(m l2Messenger) error {
	if m.address == "" {
		// No price messenger deployed on the current network
		return nil
	}

	// Construct the price messenger contract instance
	parsed, err := abi.JSON(strings.NewReader(m.abi))
	if err != nil {
		return fmt.Errorf("Failed decoding ABI: %w", err)
	}
	addr := common.HexToAddress(m.address)
	messenger := rocketpool.Contract{
		Contract: bind.NewBoundContract(addr, parsed, t.RP.Client, t.RP.Client, t.RP.Client),
		Address:  &addr,
		ABI:      &parsed,
		Client:   t.RP.Client,
	}

	// Check if the rate is stale
	var rateStale bool
	if err := messenger.Call(nil, &rateStale, "rateStale"); err != nil {
		return fmt.Errorf("Failed to query rate staleness: %w", err)
	}
	if !rateStale {
		return nil
	}

	// Get total number of ODAO members
	count, err := trustednode.GetMemberCount(t.RP, nil)
	if err != nil {
		return fmt.Errorf("Failed to get member count: %w", err)
	}

	// Find out which index we are
	var index = uint64(0)
	for i := uint64(0); i < count; i++ {
		addr, err := trustednode.GetMemberAt(t.RP, i, nil)
		if err != nil {
			return fmt.Errorf("Failed to get member at %d: %w", i, err)
		}
		if addr == t.NodeAddress {
			index = i
			break
		}
	}

	// Get current block number
	blockNumber, err := t.RP.Client.BlockNumber(context.Background())
	if err != nil {
		return fmt.Errorf("Failed to get block number: %w", err)
	}

	// Check whose turn it is to submit
	if index != getIndexToSubmit(blockNumber, count) {
		return nil
	}

	var value *big.Int
	var args []any
	if m.submitArgs != nil {
		value, args, err = m.submitArgs(t)
		if err != nil {
			return err
		}
	}

	// Temporary gas calculations until this gets put into a binding
	input, err := messenger.ABI.Pack("submitRate", args...)
	if err != nil {
		return fmt.Errorf("Could not encode input data: %w", err)
	}

	sent, err := t.Transact(&logger, "submit the rate to "+m.name,
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			opts.Value = value
			return t.estimateGasLimit(opts, messenger.Address, input)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			logger.Printlnf("Submitting rate to %s...", m.name)
			return task.TxHash(messenger.Transact(opts, "submitRate", args...))
		})
	if err != nil || !sent {
		return err
	}

	logger.Printlnf("Successfully submitted %s price for block %d.", m.name, blockNumber)
	return nil
}

// arbitrumSubmitArgs pays for the L2 transaction and the retryable ticket that carries it
func (t *Task) arbitrumSubmitArgs() (*big.Int, []any, error) {
	// Get the current network recommended max fee
	suggestedMaxFee, err := rpgas.GetHeadlessMaxFeeWeiWithLatestBlock(t.Cfg, t.RP)
	if err != nil {
		return nil, nil, fmt.Errorf("error getting recommended base fee from the network for Arbitrum price submission: %w", err)
	}

	// Constants for Arbitrum
	bufferMultiplier := big.NewInt(4)
	dataLength := big.NewInt(36)
	arbitrumGasLimit := big.NewInt(40000)
	arbitrumMaxFeePerGas := big.NewInt(100_000_000) // 0.1 gwei

	// Gas limit calculation on Arbitrum
	maxSubmissionCost := big.NewInt(6)
	maxSubmissionCost.Mul(maxSubmissionCost, dataLength)
	maxSubmissionCost.Add(maxSubmissionCost, big.NewInt(1400))
	maxSubmissionCost.Mul(maxSubmissionCost, suggestedMaxFee)  // (1400 + 6 * dataLength) * baseFee
	maxSubmissionCost.Mul(maxSubmissionCost, bufferMultiplier) // Multiply by the buffer constant for safety

	// Provide enough ETH for the L2 and roundtrip TX's
	value := big.NewInt(0)
	value.Mul(arbitrumGasLimit, arbitrumMaxFeePerGas)
	value.Add(value, maxSubmissionCost)

	return value, []any{maxSubmissionCost, arbitrumGasLimit, arbitrumMaxFeePerGas}, nil
}

// zkSyncEraSubmitArgs pays for the L2 transaction
func (t *Task) zkSyncEraSubmitArgs() (*big.Int, []any, error) {
	// Constants for zkSync Era
	l1GasPerPubdataByte := big.NewInt(17)
	fairL2GasPrice := big.NewInt(500_000_000) // 0.5 gwei
	l2GasLimit := big.NewInt(750000)
	gasPerPubdataByte := big.NewInt(800)
	maxFee := utils.GetWatchtowerMaxFee(t.Cfg).ToWei()

	// Value calculation on zkSync Era
	pubdataPrice := big.NewInt(0).Mul(l1GasPerPubdataByte, maxFee.BigInt())
	minL2GasPrice := big.NewInt(0).Add(pubdataPrice, gasPerPubdataByte)
	minL2GasPrice.Sub(minL2GasPrice, big.NewInt(1))
	minL2GasPrice.Div(minL2GasPrice, gasPerPubdataByte)
	gasPrice := big.NewInt(0).Set(fairL2GasPrice)
	if minL2GasPrice.Cmp(gasPrice) > 0 {
		gasPrice.Set(minL2GasPrice)
	}
	txValue := big.NewInt(0).Mul(l2GasLimit, gasPrice)

	return txValue, []any{l2GasLimit, gasPerPubdataByte}, nil
}

// scrollSubmitArgs pays the cross-domain message fee
func (t *Task) scrollSubmitArgs() (*big.Int, []any, error) {
	feeEstimatorAbi, err := abi.JSON(strings.NewReader(ScrollFeeEstimatorAbi))
	if err != nil {
		return nil, nil, fmt.Errorf("Failed decoding Scroll fee estimator ABI: %w", err)
	}
	addr := common.HexToAddress(t.Cfg.Smartnode.GetScrollFeeEstimatorAddress())
	feeEstimator := rocketpool.Contract{
		Contract: bind.NewBoundContract(addr, feeEstimatorAbi, t.RP.Client, t.RP.Client, t.RP.Client),
		Address:  &addr,
		ABI:      &feeEstimatorAbi,
		Client:   t.RP.Client,
	}

	// Set a fixed gas limit a bit above the estimated 85,283
	l2GasLimit := big.NewInt(90000)

	// Query the L2 message fee
	var messageFee *big.Int
	if err := feeEstimator.Call(nil, &messageFee, "estimateCrossDomainMessageFee", l2GasLimit); err != nil {
		return nil, nil, fmt.Errorf("Error getting cross domain message fee for Scroll: %w", err)
	}
	return messageFee, []any{l2GasLimit}, nil
}

// estimateGasLimit estimates gas limit for a transaction
func (t *Task) estimateGasLimit(opts *bind.TransactOpts, contractAddress *common.Address, input []byte) (gaslimit.Limits, error) {
	// Estimate gas limit
	gasLimit, err := t.RP.Client.EstimateGas(context.Background(), ethereum.CallMsg{
		From:     opts.From,
		To:       contractAddress,
		GasPrice: nil,
		Value:    opts.Value,
		Data:     input,
	})
	if err != nil {
		return gaslimit.Limits{}, err
	}

	// Get the safe gas limit
	safeGasLimit := uint64(float64(gasLimit) * rocketpool.GasLimitMultiplier)
	gasLimit = min(gasLimit, rocketpool.MaxGasLimit)
	safeGasLimit = min(safeGasLimit, rocketpool.MaxGasLimit)

	return gaslimit.Limits{
		Estimated: gasLimit,
		Safe:      safeGasLimit,
	}, nil
}
