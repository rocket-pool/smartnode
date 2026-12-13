package protocol

import (
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/dao/protocol"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Config
const (
	MegapoolSettingsContractName             string = "rocketDAOProtocolSettingsMegapool"
	MegapoolTimeBeforeDissolveSettingsPath   string = "megapool.time.before.dissolve"
	MegapoolMaximumMegapoolEthPenaltyPath    string = "maximum.megapool.eth.penalty"
	MegapoolNotifyThresholdPath              string = "notify.threshold"
	MegapoolLateNotifyFinePath               string = "late.notify.fine"
	MegapoolDissolvePenaltyPath              string = "megapool.dissolve.penalty"
	MegapoolUserDistributeDelayPath          string = "user.distribute.delay"
	MegapoolUserDistributeDelayShortfallPath string = "user.distribute.delay.shortfall"
	MegapoolPenaltyThreshold                 string = "megapool.penalty.threshold"
	MegapoolExitDeficitPath                  string = "megapool.exit.deficit"
	MegapoolPrestakeChallengePeriodPath      string = "megapool.prestake.challenge.period"
	MegapoolStakeWithoutProofEnabledPath     string = "megapool.stake.without.proof.enabled"
)

// Get the deficit threshold in wei for permissionless megapool exits (Saturn 2).
func GetMegapoolExitDeficit(rp *rocketpool.RocketPool, opts *bind.CallOpts) (*big.Int, error) {
	contract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return nil, err
	}
	value := new(*big.Int)
	if err := contract.Call(opts, value, "getExitDeficit"); err != nil {
		return nil, fmt.Errorf("error getting megapool exit deficit: %w", err)
	}
	return *value, nil
}

func ProposeMegapoolExitDeficit(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolExitDeficitPath), MegapoolSettingsContractName, MegapoolExitDeficitPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeMegapoolExitDeficitGas(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolExitDeficitPath), MegapoolSettingsContractName, MegapoolExitDeficitPath, value, blockNumber, treeNodes, opts)
}

// How long a new prestake can be challenged before staking without a state proof is allowed (stored on-chain in seconds)
func GetPrestakeChallengePeriod(rp *rocketpool.RocketPool, opts *bind.CallOpts) (time.Duration, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return 0, err
	}
	value := new(*big.Int)
	if err := megapoolSettingsContract.Call(opts, value, "getPrestakeChallengePeriod"); err != nil {
		return 0, fmt.Errorf("error getting megapool prestake challenge period value: %w", err)
	}
	return time.Duration((*value).Int64()) * time.Second, nil
}

// Proofless staking is only accepted by the megapool delegate when this is true.
func GetStakeWithoutProofEnabled(rp *rocketpool.RocketPool, opts *bind.CallOpts) (bool, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return false, err
	}
	value := new(bool)
	if err := megapoolSettingsContract.Call(opts, value, "getStakeWithoutProofEnabled"); err != nil {
		return false, fmt.Errorf("error getting megapool stake without proof enabled: %w", err)
	}
	return *value, nil
}

func ProposeStakeWithoutProofEnabled(rp *rocketpool.RocketPool, value bool, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetBool(rp, fmt.Sprintf("set %s", MegapoolStakeWithoutProofEnabledPath), MegapoolSettingsContractName, MegapoolStakeWithoutProofEnabledPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeStakeWithoutProofEnabledGas(rp *rocketpool.RocketPool, value bool, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetBoolGas(rp, fmt.Sprintf("set %s", MegapoolStakeWithoutProofEnabledPath), MegapoolSettingsContractName, MegapoolStakeWithoutProofEnabledPath, value, blockNumber, treeNodes, opts)
}

func ProposePrestakeChallengePeriod(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolPrestakeChallengePeriodPath), MegapoolSettingsContractName, MegapoolPrestakeChallengePeriodPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposePrestakeChallengePeriod(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolPrestakeChallengePeriodPath), MegapoolSettingsContractName, MegapoolPrestakeChallengePeriodPath, value, blockNumber, treeNodes, opts)
}

// How long after an assignment a watcher must wait to dissolve a megapool validator
func GetMegapoolTimeBeforeDissolve(rp *rocketpool.RocketPool, opts *bind.CallOpts) (uint64, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return 0, err
	}
	value := new(*big.Int)
	if err := megapoolSettingsContract.Call(opts, value, "getTimeBeforeDissolve"); err != nil {
		return 0, fmt.Errorf("error getting megapool time before dissolve value: %w", err)
	}
	return (*value).Uint64(), nil
}

func ProposeMegapoolTimeBeforeDissolve(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolTimeBeforeDissolveSettingsPath), MegapoolSettingsContractName, MegapoolTimeBeforeDissolveSettingsPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeMegapoolTimeBeforeDissolve(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolTimeBeforeDissolveSettingsPath), MegapoolSettingsContractName, MegapoolTimeBeforeDissolveSettingsPath, value, blockNumber, treeNodes, opts)
}

// The maximum amount a megapool can be penalised in 50,400 consecutive slots (~7 days)
func GetMaximumEthPenalty(rp *rocketpool.RocketPool, opts *bind.CallOpts) (units.Wei, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}
	value := new(units.Wei)
	if err := megapoolSettingsContract.Call(opts, value, "getMaximumEthPenalty"); err != nil {
		return units.Wei{}, fmt.Errorf("error getting megapool eth penalty value: %w", err)
	}
	return *value, nil
}

func ProposeMaximumEthPenalty(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolMaximumMegapoolEthPenaltyPath), MegapoolSettingsContractName, MegapoolMaximumMegapoolEthPenaltyPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeMaximumEthPenalty(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolMaximumMegapoolEthPenaltyPath), MegapoolSettingsContractName, MegapoolMaximumMegapoolEthPenaltyPath, value, blockNumber, treeNodes, opts)
}

// The amount of time before `withdrawable_epoch` a node operator must notify their exit
func GetNotifyThreshold(rp *rocketpool.RocketPool, opts *bind.CallOpts) (uint64, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return 0, err
	}
	value := new(*big.Int)
	if err := megapoolSettingsContract.Call(opts, value, "getNotifyThreshold"); err != nil {
		return 0, fmt.Errorf("error getting megapool notify threshold value: %w", err)
	}
	return (*value).Uint64(), nil
}

func ProposeNotifyThreshold(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolNotifyThresholdPath), MegapoolSettingsContractName, MegapoolNotifyThresholdPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeNotifyThreshold(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolNotifyThresholdPath), MegapoolSettingsContractName, MegapoolNotifyThresholdPath, value, blockNumber, treeNodes, opts)
}

// The amount a node operator is fined for notifying their exit late
func GetLateNotifyFine(rp *rocketpool.RocketPool, opts *bind.CallOpts) (units.Wei, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}
	value := new(units.Wei)
	if err := megapoolSettingsContract.Call(opts, value, "getLateNotifyFine"); err != nil {
		return units.Wei{}, fmt.Errorf("error getting megapool late notify fine value: %w", err)
	}
	return *value, nil
}

func ProposeLateNotifyFine(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolLateNotifyFinePath), MegapoolSettingsContractName, MegapoolLateNotifyFinePath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeLateNotifyFine(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolLateNotifyFinePath), MegapoolSettingsContractName, MegapoolLateNotifyFinePath, value, blockNumber, treeNodes, opts)
}

// The penalty applied to a NO for having a validator dissolved
func GetMegapoolDissolvePenalty(rp *rocketpool.RocketPool, opts *bind.CallOpts) (units.Wei, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}
	value := new(units.Wei)
	if err := megapoolSettingsContract.Call(opts, value, "getDissolvePenalty"); err != nil {
		return units.Wei{}, fmt.Errorf("error getting megapool dissolve penalty value: %w", err)
	}
	return *value, nil
}

func ProposeDissolvePenalty(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolDissolvePenaltyPath), MegapoolSettingsContractName, MegapoolDissolvePenaltyPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeDissolvePenalty(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolDissolvePenaltyPath), MegapoolSettingsContractName, MegapoolDissolvePenaltyPath, value, blockNumber, treeNodes, opts)
}

// The number of epochs a user must wait before distributing another node's megapool
func GetUserDistributeDelay(rp *rocketpool.RocketPool, opts *bind.CallOpts) (uint64, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return 0, err
	}
	value := new(*big.Int)
	if err := megapoolSettingsContract.Call(opts, value, "getUserDistributeDelay"); err != nil {
		return 0, fmt.Errorf("error getting megapool user distribute delay value: %w", err)
	}
	return (*value).Uint64(), nil
}

func ProposeUserDistributeDelay(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolUserDistributeDelayPath), MegapoolSettingsContractName, MegapoolUserDistributeDelayPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeUserDistributeDelay(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolUserDistributeDelayPath), MegapoolSettingsContractName, MegapoolUserDistributeDelayPath, value, blockNumber, treeNodes, opts)
}

// The number of epochs a user must wait before distributing another node's megapool if the distribute results in a shortfall of user funds
func GetUserDistributeDelayWithShortfall(rp *rocketpool.RocketPool, opts *bind.CallOpts) (uint64, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return 0, err
	}
	value := new(*big.Int)
	if err := megapoolSettingsContract.Call(opts, value, "getUserDistributeDelayWithShortfall"); err != nil {
		return 0, fmt.Errorf("error getting megapool user distribute delay with shortfall value: %w", err)
	}
	return (*value).Uint64(), nil
}

func ProposeUserDistributeDelayWithShortfall(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolUserDistributeDelayShortfallPath), MegapoolSettingsContractName, MegapoolUserDistributeDelayShortfallPath, value, blockNumber, treeNodes, opts)
}
func EstimateProposeUserDistributeDelayWithShortfall(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolUserDistributeDelayShortfallPath), MegapoolSettingsContractName, MegapoolUserDistributeDelayShortfallPath, value, blockNumber, treeNodes, opts)
}

// The percentage of trusted members that must vote in favour of a penalty
func GetPenaltyThreshold(rp *rocketpool.RocketPool, opts *bind.CallOpts) (units.Wei, error) {
	megapoolSettingsContract, err := getMegapoolSettingsContract(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}
	value := new(units.Wei)
	if err := megapoolSettingsContract.Call(opts, value, "getPenaltyThreshold"); err != nil {
		return units.Wei{}, fmt.Errorf("error getting megapool penalty threshold value: %w", err)
	}
	return *value, nil
}

func ProposePenaltyThreshold(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (uint64, common.Hash, error) {
	return protocol.ProposeSetUint(rp, fmt.Sprintf("set %s", MegapoolPenaltyThreshold), MegapoolSettingsContractName, MegapoolPenaltyThreshold, value, blockNumber, treeNodes, opts)
}
func EstimateProposePenaltyThreshold(rp *rocketpool.RocketPool, value *big.Int, blockNumber uint32, treeNodes []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateProposeSetUintGas(rp, fmt.Sprintf("set %s", MegapoolPenaltyThreshold), MegapoolSettingsContractName, MegapoolPenaltyThreshold, value, blockNumber, treeNodes, opts)
}

// Get contracts
var megapoolSettingsContractLock sync.Mutex

func getMegapoolSettingsContract(rp *rocketpool.RocketPool, opts *bind.CallOpts) (*rocketpool.Contract, error) {
	megapoolSettingsContractLock.Lock()
	defer megapoolSettingsContractLock.Unlock()
	return rp.GetContract(MegapoolSettingsContractName, opts)
}
