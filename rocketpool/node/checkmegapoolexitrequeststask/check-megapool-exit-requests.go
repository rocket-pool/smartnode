package checkmegapoolexitrequeststask

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"
	eth2types "github.com/wealdtech/go-eth2-types/v2"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/network"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	rpvalidator "github.com/rocket-pool/smartnode/rocketpool/validator"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/math"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Keep exit requests in the scan for seven days after the cooperative phase.
const exitRequestEnforcementWindow = 7 * 24 * time.Hour

const megapoolExitRetryInterval = 24 * time.Hour

// Check megapool exit requests task
type Task struct {
	c              *cli.Command
	log            log.ColorLogger
	cfg            *config.RocketPoolConfig
	w              wallet.Wallet
	rp             *rocketpool.RocketPool
	bc             beacon.Client
	d              *client.Client
	gasThreshold   float64
	maxFee         *big.Int
	maxPriorityFee *big.Int
	gasLimit       uint64
	intervalSize   *big.Int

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

// Create check megapool exit requests task
const checkMegapoolExitRequestsColor = color.FgCyan

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(checkMegapoolExitRequestsColor)

	// Get services
	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return err
	}
	d, err := services.GetDocker(c)
	if err != nil {
		return err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return err
	}

	gasThreshold := cfg.Smartnode.AutoTxGasThreshold.Value.(float64)

	// Get the user-requested max fee
	maxFeeGwei := cfg.Smartnode.ManualMaxFee.Value.(float64)
	var maxFee *big.Int
	if maxFeeGwei == 0 {
		maxFee = nil
	} else {
		maxFee = math.GweiToWei(maxFeeGwei)
	}

	// Get the user-requested priority fee
	priorityFeeGwei := cfg.Smartnode.PriorityFee.Value.(float64)
	var priorityFee *big.Int
	if priorityFeeGwei == 0 {
		logger.Printlnf("WARNING: priority fee was missing or 0, setting a default of %.2f.", rpgas.DefaultPriorityFeeGwei)
		priorityFee = math.GweiToWei(rpgas.DefaultPriorityFeeGwei)
	} else {
		priorityFee = math.GweiToWei(priorityFeeGwei)
	}

	// Get the event log interval
	eventLogInterval, err := cfg.GetEventLogInterval()
	if err != nil {
		return err
	}

	*t = Task{
		c:              c,
		log:            logger,
		cfg:            cfg,
		w:              w,
		rp:             rp,
		bc:             bc,
		d:              d,
		gasThreshold:   gasThreshold,
		maxFee:         maxFee,
		maxPriorityFee: priorityFee,
		gasLimit:       0,
		intervalSize:   big.NewInt(int64(eventLogInterval)),
	}
	return nil
}

// Check for megapool validators that did not respond to an exit request
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Check if Saturn 2 is deployed
	if !state.Saturn2Deployed {
		t.log.Println("Saturn 2 is not deployed, skipping megapool exit requests check.")
		return nil
	}

	// Log
	t.log.Println("Checking for megapool validators that did not respond to an exit request...")

	// Get the latest state
	opts := &bind.CallOpts{
		BlockNumber: big.NewInt(0).SetUint64(state.ElBlockNumber),
	}

	// Get node account
	nodeAccount, err := t.w.GetNodeAccount()
	if err != nil {
		return err
	}

	// Get the cooperative exit phase duration
	cooperativeExitPhase, err := protocol.GetCooperativeExitPhase(t.rp, opts)
	if err != nil {
		return err
	}

	// Search the cooperative phase plus the enforcement window so overdue requests can be retried.
	lookbackDuration := cooperativeExitPhase + exitRequestEnforcementWindow
	lookbackBlocks := uint64(lookbackDuration / (time.Duration(state.BeaconConfig.SecondsPerSlot) * time.Second))
	if lookbackBlocks == 0 {
		lookbackBlocks = 1
	}
	var fromBlock *big.Int
	if state.ElBlockNumber > lookbackBlocks {
		fromBlock = big.NewInt(int64(state.ElBlockNumber - lookbackBlocks))
	} else {
		fromBlock = big.NewInt(0)
	}
	toBlock := big.NewInt(int64(state.ElBlockNumber))

	exitAddresses := t.cfg.Smartnode.GetPreviousRocketNetworkExitAddresses()
	exitRequests, err := network.GetMegapoolExitRequests(t.rp, t.intervalSize, fromBlock, toBlock, exitAddresses, opts)
	if err != nil {
		return err
	}
	if len(exitRequests) == 0 {
		return nil
	}

	// Get this node's megapool address, if one is deployed
	ownMegapoolDeployed := false
	nodeDetails, exists := state.NodeDetailsByAddress[nodeAccount.Address]
	if exists {
		ownMegapoolDeployed = nodeDetails.MegapoolDeployed
	}

	for _, request := range exitRequests {

		status, err := t.bc.GetValidatorStatus(request.Pubkey, nil)
		if err != nil {
			t.log.Printlnf("Error getting the status of validator %s: %s", request.Pubkey.Hex(), err.Error())
			continue
		}
		if !status.Exists {
			t.log.Printlnf("Validator %s not found on the beacon chain", request.Pubkey.Hex())
			continue
		}

		validatorIndex, err := strconv.ParseUint(status.Index, 10, 64)
		if err != nil {
			t.log.Printlnf("Error parsing validator index %s: %s", status.Index, err.Error())
			continue
		}

		// An initiated exit satisfies the request
		if status.ExitEpoch != beacon.FarFutureEpoch {
			t.log.Printlnf("Validator %d has already exited", validatorIndex)
			continue
		}

		// If the megapool belongs to this node, cooperate signing and submitting a voluntary exit
		if ownMegapoolDeployed && request.MegapoolAddress == nodeDetails.MegapoolAddress {
			t.log.Printlnf("Megapool %s (validator %d) belongs to this node; submitting a voluntary exit", request.MegapoolAddress.Hex(), validatorIndex)
			err := t.exitOwnMegapoolValidator(state, request, status)
			if err != nil {
				t.log.Printlnf("Error exiting megapool %s validator %d: %s", request.MegapoolAddress.Hex(), request.ValidatorId, err.Error())
			}
			continue
		}

		// Enforcing other operators' exit requests is an opt-in duty.
		if !t.cfg.Smartnode.EnableEnforcerTasks.Value.(bool) {
			t.log.Println("Skipping checks on megapool exit requests as the enforcer role is not enabled")
			continue
		}

		mp, err := megapool.NewMegapool(t.rp, request.MegapoolAddress, opts)
		if err != nil {
			t.log.Printlnf("Error creating a binding for megapool %s: %s", request.MegapoolAddress.Hex(), err.Error())
			continue
		}

		validatorInfo, err := mp.GetValidatorInfo(request.ValidatorId, nil)
		if err != nil {
			t.log.Printlnf("Error getting megapool %s validator %d: %s", request.MegapoolAddress.Hex(), request.ValidatorId, err.Error())
			continue
		}
		if !validatorInfo.Staked || validatorInfo.Exited || validatorInfo.Dissolved {
			continue
		}

		// Use the current chain time and state when deciding whether to submit an exit.
		header, err := t.rp.Client.HeaderByNumber(context.Background(), nil)
		if err != nil {
			t.log.Printlnf("Error getting the latest execution block: %s", err.Error())
			continue
		}
		now := time.Unix(int64(header.Time), 0)
		deadline := time.Unix(int64(request.RequestTimestamp), 0).Add(cooperativeExitPhase)
		if now.Before(deadline) {
			continue
		}

		if mp.GetVersion() < 2 {
			t.log.Printlnf("Validator %d has an expired exit request but cannot be forced to exit because megapool %s is on delegate version %d.", validatorIndex, request.MegapoolAddress.Hex(), mp.GetVersion())
			continue
		}

		// Consensus ignores exit requests for validators that have not been active long enough.
		head, err := t.bc.GetBeaconHead()
		if err != nil {
			t.log.Printlnf("Error getting the beacon head: %s", err.Error())
			continue
		}
		if status.ActivationEpoch > head.Epoch || head.Epoch-status.ActivationEpoch < state.BeaconConfig.ShardCommitteePeriod {
			t.log.Printlnf("Validator %d has not been active long enough to exit; skipping EL exit submission.", validatorIndex)
			continue
		}

		action := "ForceExit"
		if validatorInfo.Exiting {
			// An exit submission from any enforcer will delay retries
			lookback := uint64(megapoolExitRetryInterval / (time.Duration(state.BeaconConfig.SecondsPerSlot) * time.Second))
			from := new(big.Int).Sub(header.Number, new(big.Int).SetUint64(lookback))
			if from.Sign() < 0 {
				from.SetUint64(0)
			}
			lastSubmission, err := network.GetLatestMegapoolExitSubmission(t.rp, request.MegapoolAddress, request.ValidatorId, t.intervalSize, from, header.Number)
			if err != nil {
				t.log.Printlnf("Error checking megapool %s validator %d exit submissions: %s", request.MegapoolAddress.Hex(), request.ValidatorId, err.Error())
				continue
			}
			if !lastSubmission.IsZero() && now.Before(lastSubmission.Add(megapoolExitRetryInterval)) {
				t.log.Printlnf("Megapool %s validator %d exit request is still within the retry interval; skipping.", request.MegapoolAddress.Hex(), request.ValidatorId)
				continue
			}
			action = "RetryExit"
		}
		t.log.Printlnf("Megapool %s (validator %d) uses version %d; submitting %s", request.MegapoolAddress.Hex(), validatorIndex, mp.GetVersion(), action)
		if err := t.submitMegapoolExit(request, validatorInfo.Exiting); err != nil {
			t.log.Printlnf("Error submitting %s for megapool %s validator %d: %s", action, request.MegapoolAddress.Hex(), request.ValidatorId, err.Error())
			continue
		}
	}

	// Return
	return nil

}

// Sign and broadcast the voluntary exit for a megapool validator belonging to this node
func (t *Task) exitOwnMegapoolValidator(state *state.NetworkStateIndex, request network.MegapoolExitRequest, status beacon.ValidatorStatus) error {

	// Check the validator status on the megapool
	validatorInfo, exists := state.GetMegapoolValidatorInfo(request.MegapoolAddress, request.Pubkey)
	if !exists {
		return fmt.Errorf("validator %s not found in the megapool validator info map", request.Pubkey.Hex())
	}
	if !validatorInfo.ValidatorInfo.Staked {
		return fmt.Errorf("megapool %s validator %d is not staked", request.MegapoolAddress.Hex(), request.ValidatorId)
	}

	// Get the validator private key
	validatorKey, err := t.w.GetValidatorKeyByPubkey(request.Pubkey)
	if err != nil {
		return err
	}

	// Get beacon head
	head, err := t.bc.GetBeaconHead()
	if err != nil {
		return err
	}

	// Get voluntary exit signature domain
	signatureDomain, err := t.bc.GetDomainData(eth2types.DomainVoluntaryExit[:], head.Epoch, false)
	if err != nil {
		return err
	}

	// Get signed voluntary exit message
	signature, err := rpvalidator.GetSignedExitMessage(validatorKey, status.Index, head.Epoch, signatureDomain)
	if err != nil {
		return err
	}

	// Broadcast voluntary exit message
	if err := t.bc.ExitValidator(status.Index, head.Epoch, signature); err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully submitted a voluntary exit for validator %s (megapool %s).", status.Index, request.MegapoolAddress.Hex())

	// Return
	return nil
}

func (t *Task) submitMegapoolExit(request network.MegapoolExitRequest, retry bool) error {
	estimate := network.EstimateForceMegapoolExitGas
	submit := network.ForceMegapoolExit
	action := "ForceExit"
	if retry {
		estimate = network.EstimateRetryMegapoolExitGas
		submit = network.RetryMegapoolExit
		action = "RetryExit"
	}

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Fund the EIP-7002 exit fee for both gas estimation and submission
	exitFee, err := network.GetExitFee(t.rp, nil)
	if err != nil {
		return err
	}
	opts.Value = exitFee

	// Get the gas limit
	gasInfo, err := estimate(t.rp, request.MegapoolAddress, request.ValidatorId, opts)
	if err != nil {
		return fmt.Errorf("could not estimate the gas required for %s on megapool %s validator %d: %w", action, request.MegapoolAddress.Hex(), request.ValidatorId, err)
	}
	var gas *big.Int
	if t.gasLimit != 0 {
		gas = new(big.Int).SetUint64(t.gasLimit)
	} else {
		gas = new(big.Int).SetUint64(gasInfo.Safe)
	}

	// Get the max fee
	maxFee := t.maxFee
	if maxFee == nil || maxFee.Uint64() == 0 {
		maxFee, err = rpgas.GetHeadlessMaxFeeWeiWithLatestBlock(t.cfg, t.rp)
		if err != nil {
			return err
		}
	}

	// Print the gas info
	if !gasInfo.PrintAndCheck(true, t.gasThreshold, &t.log, maxFee, t.gasLimit) {
		return nil
	}

	opts.GasFeeCap = maxFee
	opts.GasTipCap = rpgas.GetPriorityFee(t.maxPriorityFee, maxFee)
	opts.GasLimit = gas.Uint64()

	// Submit the EL exit request via the network exit contract
	hash, err := submit(t.rp, request.MegapoolAddress, request.ValidatorId, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully submitted %s for megapool %s validator %d.", action, request.MegapoolAddress.Hex(), request.ValidatorId)

	// Return
	return nil
}
