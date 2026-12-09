package checkminipoolexitrequeststask

import (
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"
	eth2types "github.com/wealdtech/go-eth2-types/v2"

	"github.com/rocket-pool/smartnode/bindings/network"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/types"
	rpstate "github.com/rocket-pool/smartnode/bindings/utils/state"
	rpvalidator "github.com/rocket-pool/smartnode/rocketpool/validator"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/math"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/types/eth2"
)

// Keep exit requests in the scan for seven days after the cooperative phase.
const exitRequestEnforcementWindow = 7 * 24 * time.Hour

// A minipool validator that did not exit within the cooperative exit phase
type didNotExitValidator struct {
	validatorIndex  uint64
	pubkey          types.ValidatorPubkey
	minipoolAddress common.Address
}

// Check minipool exit requests task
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

// Create check minipool exit requests task
const checkMinipoolExitRequestsColor = color.FgHiCyan

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(checkMinipoolExitRequestsColor)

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

// Check for minipool validators that did not respond to an exit request
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Check if Saturn 2 is deployed
	if !state.Saturn2Deployed {
		t.log.Println("Saturn 2 is not deployed, skipping minipool exit requests check.")
		return nil
	}

	// Log
	t.log.Println("Checking for minipool validators that did not respond to an exit request...")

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
	exitRequests, err := network.GetMinipoolExitRequests(t.rp, t.intervalSize, fromBlock, toBlock, exitAddresses, opts)
	if err != nil {
		return err
	}
	if len(exitRequests) == 0 {
		return nil
	}

	// Index the minipool details by validator pubkey
	minipoolDetailsByPubkey := make(map[types.ValidatorPubkey]*rpstate.NativeMinipoolDetails, len(state.MinipoolDetails))
	for i := range state.MinipoolDetails {
		minipoolDetailsByPubkey[state.MinipoolDetails[i].Pubkey] = &state.MinipoolDetails[i]
	}

	validatorsToProve := []didNotExitValidator{}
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

		minipoolDetails, exists := minipoolDetailsByPubkey[request.Pubkey]
		if !exists {
			t.log.Printlnf("Validator %d does not belong to a known minipool", validatorIndex)
			continue
		}

		// If the minipool belongs to this node, cooperate signing and submitting a voluntary exit
		if minipoolDetails.NodeAddress == nodeAccount.Address {
			t.log.Printlnf("Minipool %s (validator %d) belongs to this node; submitting a voluntary exit", minipoolDetails.MinipoolAddress.Hex(), validatorIndex)
			err := t.exitOwnMinipool(minipoolDetails, status)
			if err != nil {
				t.log.Printlnf("Error exiting minipool %s: %s", minipoolDetails.MinipoolAddress.Hex(), err.Error())
			}
			continue
		}

		// Enforcing other operators' exit requests is an opt-in duty.
		if !t.cfg.Smartnode.EnableEnforcerTasks.Value.(bool) {
			t.log.Println("Skipping checks on minipool exit requests as the enforcer role is not enabled")
			continue
		}

		// Skip requests within the cooperative exit phase
		deadline := time.Unix(int64(request.RequestTimestamp), 0).Add(cooperativeExitPhase)
		if time.Now().Before(deadline) {
			continue
		}

		// Delegates from version 4 support a forced exit request, so the
		// did-not-exit path only applies to older delegates
		if minipoolDetails.Version >= 4 {
			t.log.Printlnf("Minipool %s (validator %d) uses delegate version %d; submitting ForceExit", minipoolDetails.MinipoolAddress.Hex(), validatorIndex, minipoolDetails.Version)
			err := t.forceExitMinipool(minipoolDetails)
			if err != nil {
				t.log.Printlnf("Error force-exiting minipool %s: %s", minipoolDetails.MinipoolAddress.Hex(), err.Error())
			}
			continue
		}

		validatorsToProve = append(validatorsToProve, didNotExitValidator{
			validatorIndex:  validatorIndex,
			pubkey:          request.Pubkey,
			minipoolAddress: request.MinipoolAddress,
		})
	}

	// Check if there are any validators to prove
	if len(validatorsToProve) == 0 {
		return nil
	}

	beaconState, err := services.GetBeaconState(t.bc)
	if err != nil {
		return err
	}

	for _, validator := range validatorsToProve {

		// Log
		t.log.Printlnf("The validator %d (minipool %s) did not exit within the cooperative exit phase", validator.validatorIndex, validator.minipoolAddress.Hex())

		err := t.proveDidNotExit(beaconState, state, validator)
		// dont return if there was an error, just log it so we can continue with the next validator
		if err != nil {
			t.log.Printlnf("Error proving validator %d did not exit: %s", validator.validatorIndex, err.Error())
		}
	}

	// Return
	return nil

}

// Sign and broadcast the voluntary exit for a minipool validator belonging to this node
func (t *Task) exitOwnMinipool(mpd *rpstate.NativeMinipoolDetails, status beacon.ValidatorStatus) error {

	// Check the minipool status
	if mpd.Status != types.Staking {
		return fmt.Errorf("minipool %s is not in staking status", mpd.MinipoolAddress.Hex())
	}

	// Get the validator private key
	validatorKey, err := t.w.GetValidatorKeyByPubkey(mpd.Pubkey)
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
	t.log.Printlnf("Successfully submitted a voluntary exit for validator %s (minipool %s).", status.Index, mpd.MinipoolAddress.Hex())

	// Return
	return nil
}

func (t *Task) forceExitMinipool(mpd *rpstate.NativeMinipoolDetails) error {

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
	gasInfo, err := network.EstimateForceMinipoolExitGas(t.rp, mpd.MinipoolAddress, opts)
	if err != nil {
		return fmt.Errorf("could not estimate the gas required to force exit minipool %s: %w", mpd.MinipoolAddress.Hex(), err)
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

	// Force exit the minipool via rocketNetworkExit
	hash, err := network.ForceMinipoolExit(t.rp, mpd.MinipoolAddress, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully submitted ForceMinipoolExit for minipool %s.", mpd.MinipoolAddress.Hex())

	// Return
	return nil
}

func (t *Task) proveDidNotExit(beaconState eth2.BeaconState, state *state.NetworkStateIndex, validator didNotExitValidator) error {

	t.log.Printlnf("[STARTED] Crafting a did-not-exit proof. This process can take several seconds and is CPU and memory intensive. If you don't see a [FINISHED] log entry your system may not have enough resources to perform this operation.")

	validatorProof, slotTimestamp, slotProof, err := services.GetValidatorProof(t.c, 0, t.w, state.BeaconConfig, validator.pubkey, beaconState)
	if err != nil {
		t.log.Printlnf("[ERROR] There was an error during the proof creation process: %s", err.Error())
		return err
	}

	t.log.Printlnf("[FINISHED] The did-not-exit proof for validator %d has been successfully created (exit epoch %d at slot %d).", validator.validatorIndex, validatorProof.Validator.ExitEpoch, slotProof.Slot)

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasInfo, err := network.EstimatePenaliseMinipoolGas(t.rp, validator.minipoolAddress, slotTimestamp, validatorProof, slotProof, opts)
	if err != nil {
		t.log.Printlnf("Could not estimate the gas required to penalise minipool %s: %s", validator.minipoolAddress.Hex(), err.Error())
		return err
	}
	gas := big.NewInt(int64(gasInfo.Safe))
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

	// Penalise the minipool for failing to exit within the cooperative phase
	hash, err := network.PenaliseMinipool(t.rp, validator.minipoolAddress, slotTimestamp, validatorProof, slotProof, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully penalised minipool %s (validator %d) for not exiting.", validator.minipoolAddress.Hex(), validator.validatorIndex)

	// Return
	return nil
}
