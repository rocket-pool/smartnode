package state

import (
	"fmt"
	"log"
	"math"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/utils/multicall"
	"github.com/rocket-pool/smartnode/shared/units"
)

const (
	megapoolValidatorsBatchSize int = 200
	megapoolBatchSize           int = 100
)

type NativeMegapoolDetails struct {
	Address                  common.Address `json:"address"`
	DelegateAddress          common.Address `json:"delegate"`
	EffectiveDelegateAddress common.Address `json:"effectiveDelegateAddress"`
	Deployed                 bool           `json:"deployed"`
	ValidatorCount           uint32         `json:"validatorCount"`
	ActiveValidatorCount     uint32         `json:"activeValidatorCount"`
	LockedValidatorCount     uint32         `json:"lockedValidatorCount"`
	NodeDebt                 units.Wei      `json:"nodeDebt"`
	RefundValue              units.Wei      `json:"refundValue"`
	DelegateExpiry           uint64         `json:"delegateExpiry"`
	DelegateExpired          bool           `json:"delegateExpired"`
	NodeExpressTicketCount   uint64         `json:"nodeExpressTicketCount"`
	UseLatestDelegate        bool           `json:"useLatestDelegate"`
	AssignedValue            units.Wei      `json:"assignedValue"`
	NodeBond                 units.Wei      `json:"nodeBond"`
	UserCapital              units.Wei      `json:"userCapital"`
	BondRequirement          units.Wei      `json:"bondRequirement"`
	EthBalance               units.Wei      `json:"ethBalance"`
	LastDistributionTime     uint64         `json:"lastDistributionTime"`
	PendingRewards           units.Wei      `json:"pendingRewards"`
	NodeQueuedBond           units.Wei      `json:"nodeQueuedBond"`
}

// Get the normalized bond per 32 eth validator
// This is used in treegen to calculate attestation scores
// NodeBond only holds the bond of validators that were assigned funds (the bond of queued validators is in
// NodeQueuedBond), but ActiveValidatorCount also counts the validators still in the deposit queue, so those
// must be excluded from the divisor
func (m *NativeMegapoolDetails) GetMegapoolBondNormalized(queuedValidatorCount uint32) units.Wei {
	if m.ActiveValidatorCount <= queuedValidatorCount {
		return units.Wei{}
	}
	return m.NodeBond.Div(units.WeiFromUint64(uint64(m.ActiveValidatorCount - queuedValidatorCount)))
}

// Get all megapool validators using batched multicalls
func GetAllMegapoolValidators(rp *rocketpool.RocketPool, contracts *NetworkContracts) ([]megapool.MegapoolValidatorInfo, error) {
	opts := &bind.CallOpts{
		BlockNumber: contracts.ElBlockNumber,
	}

	if contracts.Multicaller == nil {
		return nil, fmt.Errorf("multicaller is nil")
	}
	if contracts.RocketMegapoolManager == nil {
		return nil, fmt.Errorf("RocketMegapoolManager contract is nil")
	}
	if contracts.RocketStorage == nil {
		return nil, fmt.Errorf("RocketStorage contract is nil")
	}

	// Capture values from contracts before launching goroutines
	multicallerAddress := contracts.Multicaller.ContractAddress
	megapoolManagerContract := contracts.RocketMegapoolManager
	storageContract := contracts.RocketStorage

	megapoolValidatorsCount, err := megapool.GetValidatorCount(rp, opts)
	if err != nil {
		return nil, err
	}

	count := int(megapoolValidatorsCount)
	validators := make([]megapool.MegapoolValidatorInfo, count)

	var wg errgroup.Group
	wg.SetLimit(threadLimit)
	for i := 0; i < count; i += megapoolValidatorsBatchSize {
		i := i
		m := min(i+megapoolValidatorsBatchSize, count)

		wg.Go(func() error {
			mc, err := multicall.NewMultiCaller(rp.Client, multicallerAddress)
			if err != nil {
				return err
			}
			var dummy *big.Int
			for j := i; j < m; j++ {
				err = mc.AddCall(megapoolManagerContract, &dummy, "getValidatorInfo", big.NewInt(int64(j)))
				if err != nil {
					return fmt.Errorf("error adding validator info call for global index %d: %w", j, err)
				}
			}
			responses, err := mc.Execute(true, opts)
			if err != nil {
				// A megapool pinned to an expired delegate makes the manager's getValidatorInfo fail for its validators
				// (see getMegapoolValidatorsFromMegapools), so read this batch from the megapools directly
				log.Printf("megapool validator multicall failed for global indices [%d, %d), falling back to direct megapool reads: %v", i, m, err)
				if directErr := getMegapoolValidatorsFromMegapools(rp, multicallerAddress, storageContract, i, m, validators, opts); directErr != nil {
					return fmt.Errorf("error executing megapool validator multicall: %w (reading the batch from the megapools directly also failed: %s)", err, directErr.Error())
				}
				return nil
			}
			for idx, response := range responses {
				if !response.Status {
					return fmt.Errorf("megapool validator call failed for global index %d", i+idx)
				}
				validators[i+idx], err = unpackValidatorInfoFromGlobalIndex(megapoolManagerContract, response.ReturnDataRaw)
				if err != nil {
					return fmt.Errorf("error unpacking validator info for global index %d: %w", i+idx, err)
				}
			}
			return nil
		})
	}
	if err := wg.Wait(); err != nil {
		return nil, fmt.Errorf("error getting megapool validators: %w", err)
	}

	return validators, nil
}

var validatorIdMask = big.NewInt(math.MaxUint32)

func megapoolValidatorSetKey(index int) common.Hash {
	return crypto.Keccak256Hash([]byte("megapool.validator.set"), common.LeftPadBytes(big.NewInt(int64(index)).Bytes(), 32))
}

func decodeMegapoolValidatorSetEntry(entry *big.Int) (common.Address, uint32, error) {
	if entry == nil || entry.Sign() <= 0 || entry.BitLen() > 256 {
		return common.Address{}, 0, fmt.Errorf("invalid megapool validator set entry: %v", entry)
	}
	// The entry is (uint160(megapool) << 96) | validatorId
	megapoolAddress := common.BigToAddress(new(big.Int).Rsh(entry, 96))
	if megapoolAddress == (common.Address{}) {
		return common.Address{}, 0, fmt.Errorf("megapool validator set entry has zero megapool address: %v", entry)
	}
	validatorId := uint32(new(big.Int).And(entry, validatorIdMask).Uint64())
	return megapoolAddress, validatorId, nil
}

// Get the megapool validators with global indices [start, end) from their megapools instead of the manager.
// The manager's getValidatorInfo reads the megapool with a static call. A megapool pinned to an expired
// delegate upgrades itself on every call, which can't happen inside a static call, so the manager's call fails
// (and burns almost all remaining gas in the multicall) for all of that megapool's validators. A direct call to
// the megapool still works. The megapool address and validator ID come from the manager's validator set entry.
func getMegapoolValidatorsFromMegapools(rp *rocketpool.RocketPool, multicallerAddress common.Address, storageContract *rocketpool.Contract, start int, end int, validators []megapool.MegapoolValidatorInfo, opts *bind.CallOpts) error {
	if storageContract == nil {
		return fmt.Errorf("RocketStorage contract is nil")
	}
	mc, err := multicall.NewMultiCaller(rp.Client, multicallerAddress)
	if err != nil {
		return err
	}
	entries := make([]*big.Int, end-start)
	for index := start; index < end; index++ {
		key := megapoolValidatorSetKey(index)
		err = mc.AddCall(storageContract, &entries[index-start], "getUint", [32]byte(key))
		if err != nil {
			return fmt.Errorf("error adding validator set entry call for global index %d: %w", index, err)
		}
	}
	_, err = mc.FlexibleCall(true, opts)
	if err != nil {
		return fmt.Errorf("error getting megapool validator set entries: %w", err)
	}

	mc, err = multicall.NewMultiCaller(rp.Client, multicallerAddress)
	if err != nil {
		return err
	}
	megapoolContracts := make(map[common.Address]*rocketpool.Contract)
	var dummy *big.Int
	for index := start; index < end; index++ {
		megapoolAddress, validatorId, err := decodeMegapoolValidatorSetEntry(entries[index-start])
		if err != nil {
			return fmt.Errorf("megapool validator set entry for global index %d: %w", index, err)
		}
		contract, exists := megapoolContracts[megapoolAddress]
		if !exists {
			mp, err := megapool.NewMegaPoolV1(rp, megapoolAddress, opts)
			if err != nil {
				return fmt.Errorf("error creating megapool contract for %s: %w", megapoolAddress.Hex(), err)
			}
			contract = mp.GetContract()
			megapoolContracts[megapoolAddress] = contract
		}
		validators[index].MegapoolAddress = megapoolAddress
		validators[index].ValidatorId = validatorId
		err = mc.AddCall(contract, &dummy, "getValidatorInfoAndPubkey", validatorId)
		if err != nil {
			return fmt.Errorf("error adding validator info call for global index %d: %w", index, err)
		}
	}
	responses, err := mc.Execute(true, opts)
	if err != nil {
		return fmt.Errorf("error executing megapool validator multicall: %w", err)
	}
	for k, response := range responses {
		index := start + k
		if !response.Status {
			return fmt.Errorf("megapool validator call failed for global index %d", index)
		}
		validator, err := unpackValidatorInfoAndPubkey(megapoolContracts[validators[index].MegapoolAddress], response.ReturnDataRaw)
		if err != nil {
			return fmt.Errorf("error unpacking validator info for global index %d: %w", index, err)
		}
		validator.MegapoolAddress = validators[index].MegapoolAddress
		validator.ValidatorId = validators[index].ValidatorId
		validators[index] = validator
	}
	return nil
}

// Manually unpack a getValidatorInfo response (nested structs don't work with UnpackIntoInterface)
func unpackValidatorInfoFromGlobalIndex(contract *rocketpool.Contract, data []byte) (megapool.MegapoolValidatorInfo, error) {
	iface, err := contract.ABI.Unpack("getValidatorInfo", data)
	if err != nil {
		return megapool.MegapoolValidatorInfo{}, err
	}

	src := iface[1].(struct {
		LastAssignmentTime uint32 `json:"lastAssignmentTime"`
		LastRequestedValue uint32 `json:"lastRequestedValue"`
		LastRequestedBond  uint32 `json:"lastRequestedBond"`
		DepositValue       uint32 `json:"depositValue"`

		Staked      bool `json:"staked"`
		Exited      bool `json:"exited"`
		InQueue     bool `json:"inQueue"`
		InPrestake  bool `json:"inPrestake"`
		ExpressUsed bool `json:"expressUsed"`
		Dissolved   bool `json:"dissolved"`
		Exiting     bool `json:"exiting"`
		Locked      bool `json:"locked"`

		ExitBalance uint64 `json:"exitBalance"`
		LockedTime  uint64 `json:"lockedTime"`
	})

	var validator megapool.MegapoolValidatorInfo
	validator.Pubkey = iface[0].([]byte)
	validator.ValidatorInfo.LastAssignmentTime = src.LastAssignmentTime
	validator.ValidatorInfo.LastRequestedValue = src.LastRequestedValue
	validator.ValidatorInfo.LastRequestedBond = src.LastRequestedBond
	validator.ValidatorInfo.DepositValue = src.DepositValue
	validator.ValidatorInfo.Staked = src.Staked
	validator.ValidatorInfo.Exited = src.Exited
	validator.ValidatorInfo.InQueue = src.InQueue
	validator.ValidatorInfo.InPrestake = src.InPrestake
	validator.ValidatorInfo.ExpressUsed = src.ExpressUsed
	validator.ValidatorInfo.Dissolved = src.Dissolved
	validator.ValidatorInfo.Exiting = src.Exiting
	validator.ValidatorInfo.Locked = src.Locked
	validator.ValidatorInfo.ExitBalance = src.ExitBalance
	validator.ValidatorInfo.LockedTime = src.LockedTime
	validator.MegapoolAddress = iface[2].(common.Address)
	validator.ValidatorId = iface[3].(uint32)

	return validator, nil
}

// Get all validators for a single megapool, via its own local index -- unlike
// GetAllMegapoolValidators, which walks the network-wide global index on RocketMegapoolManager.
func GetNodeMegapoolValidators(rp *rocketpool.RocketPool, contracts *NetworkContracts, megapoolAddress common.Address) ([]megapool.MegapoolValidatorInfo, error) {
	opts := &bind.CallOpts{
		BlockNumber: contracts.ElBlockNumber,
	}

	if contracts.Multicaller == nil {
		return nil, fmt.Errorf("multicaller is nil")
	}

	mp, err := megapool.NewMegaPoolV1(rp, megapoolAddress, opts)
	if err != nil {
		return nil, fmt.Errorf("error creating megapool contract for %s: %w", megapoolAddress.Hex(), err)
	}

	validatorCount, err := mp.GetValidatorCount(opts)
	if err != nil {
		return nil, fmt.Errorf("error getting validator count for megapool %s: %w", megapoolAddress.Hex(), err)
	}

	count := int(validatorCount)
	validators := make([]megapool.MegapoolValidatorInfo, count)
	if count == 0 {
		return validators, nil
	}

	// Capture values before launching goroutines
	multicallerAddress := contracts.Multicaller.ContractAddress
	megapoolContract := mp.GetContract()

	var wg errgroup.Group
	wg.SetLimit(threadLimit)
	for i := 0; i < count; i += megapoolValidatorsBatchSize {
		i := i
		m := min(i+megapoolValidatorsBatchSize, count)

		wg.Go(func() error {
			mc, err := multicall.NewMultiCaller(rp.Client, multicallerAddress)
			if err != nil {
				return err
			}
			var dummy *big.Int
			for j := i; j < m; j++ {
				err = mc.AddCall(megapoolContract, &dummy, "getValidatorInfoAndPubkey", uint32(j))
				if err != nil {
					return fmt.Errorf("error adding validator info call for local index %d: %w", j, err)
				}
			}
			responses, err := mc.Execute(true, opts)
			if err != nil {
				return fmt.Errorf("error executing megapool validator multicall for %s: %w", megapoolAddress.Hex(), err)
			}
			for idx, response := range responses {
				if !response.Status {
					return fmt.Errorf("megapool validator call failed for local index %d", i+idx)
				}
				validator, err := unpackValidatorInfoAndPubkey(megapoolContract, response.ReturnDataRaw)
				if err != nil {
					return fmt.Errorf("error unpacking validator info for local index %d: %w", i+idx, err)
				}
				validator.MegapoolAddress = megapoolAddress
				validator.ValidatorId = uint32(i + idx)
				validators[i+idx] = validator
			}
			return nil
		})
	}
	if err := wg.Wait(); err != nil {
		return nil, fmt.Errorf("error getting megapool validators for %s: %w", megapoolAddress.Hex(), err)
	}

	return validators, nil
}

// Manually unpack a getValidatorInfoAndPubkey response (nested structs don't work with UnpackIntoInterface)
func unpackValidatorInfoAndPubkey(contract *rocketpool.Contract, data []byte) (megapool.MegapoolValidatorInfo, error) {
	iface, err := contract.ABI.Unpack("getValidatorInfoAndPubkey", data)
	if err != nil {
		return megapool.MegapoolValidatorInfo{}, err
	}

	src := iface[0].(struct {
		LastAssignmentTime uint32 `json:"lastAssignmentTime"`
		LastRequestedValue uint32 `json:"lastRequestedValue"`
		LastRequestedBond  uint32 `json:"lastRequestedBond"`
		DepositValue       uint32 `json:"depositValue"`

		Staked      bool `json:"staked"`
		Exited      bool `json:"exited"`
		InQueue     bool `json:"inQueue"`
		InPrestake  bool `json:"inPrestake"`
		ExpressUsed bool `json:"expressUsed"`
		Dissolved   bool `json:"dissolved"`
		Exiting     bool `json:"exiting"`
		Locked      bool `json:"locked"`

		ExitBalance uint64 `json:"exitBalance"`
		LockedTime  uint64 `json:"lockedTime"`
	})

	var validator megapool.MegapoolValidatorInfo
	validator.Pubkey = iface[1].([]byte)
	validator.ValidatorInfo.LastAssignmentTime = src.LastAssignmentTime
	validator.ValidatorInfo.LastRequestedValue = src.LastRequestedValue
	validator.ValidatorInfo.LastRequestedBond = src.LastRequestedBond
	validator.ValidatorInfo.DepositValue = src.DepositValue
	validator.ValidatorInfo.Staked = src.Staked
	validator.ValidatorInfo.Exited = src.Exited
	validator.ValidatorInfo.InQueue = src.InQueue
	validator.ValidatorInfo.InPrestake = src.InPrestake
	validator.ValidatorInfo.ExpressUsed = src.ExpressUsed
	validator.ValidatorInfo.Dissolved = src.Dissolved
	validator.ValidatorInfo.Exiting = src.Exiting
	validator.ValidatorInfo.Locked = src.Locked
	validator.ValidatorInfo.ExitBalance = src.ExitBalance
	validator.ValidatorInfo.LockedTime = src.LockedTime

	return validator, nil
}

// Get multiple megapool details at once using batched multicalls
func GetBulkMegapoolDetails(rp *rocketpool.RocketPool, contracts *NetworkContracts, megapoolAddresses []common.Address) (map[common.Address]NativeMegapoolDetails, error) {
	opts := &bind.CallOpts{
		BlockNumber: contracts.ElBlockNumber,
	}

	count := len(megapoolAddresses)
	result := make(map[common.Address]NativeMegapoolDetails, count)
	if count == 0 {
		return result, nil
	}

	if contracts.Multicaller == nil {
		return nil, fmt.Errorf("multicaller is nil")
	}

	// Capture values from contracts before launching goroutines
	multicallerAddress := contracts.Multicaller.ContractAddress
	megapoolFactory := contracts.RocketMegapoolFactory
	nodeDeposit := contracts.RocketNodeDeposit

	megapoolDetails := make([]NativeMegapoolDetails, count)
	lastDistributionTimes := make([]*big.Int, count)
	delegateExpiries := make([]*big.Int, count)

	// Get all ETH balances in a single batch
	balances, err := contracts.BalanceBatcher.GetEthBalances(megapoolAddresses, opts)
	if err != nil {
		return nil, fmt.Errorf("error getting megapool balances: %w", err)
	}

	// Create megapool contract bindings (ABI is cached after the first call)
	megaContracts := make([]*rocketpool.Contract, count)
	for i, addr := range megapoolAddresses {
		megapoolDetails[i].Address = addr
		megapoolDetails[i].Deployed = true
		megapoolDetails[i].EthBalance = balances[i]

		mega, err := megapool.NewMegaPoolV1(rp, addr, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating megapool contract for %s: %w", addr.Hex(), err)
		}
		megaContracts[i] = mega.GetContract()
	}

	// Round 1: all independent fields from every megapool in batched multicalls
	var wg errgroup.Group
	wg.SetLimit(threadLimit)
	for i := 0; i < count; i += megapoolBatchSize {
		i := i
		m := min(i+megapoolBatchSize, count)

		wg.Go(func() error {
			mc, err := multicall.NewMultiCaller(rp.Client, multicallerAddress)
			if err != nil {
				return err
			}
			for j := i; j < m; j++ {
				err = addMegapoolDetailsCalls(mc, megaContracts[j], &megapoolDetails[j], &lastDistributionTimes[j])
				if err != nil {
					return fmt.Errorf("error adding megapool details calls: %w", err)
				}
			}
			_, err = mc.FlexibleCall(true, opts)
			if err != nil {
				return fmt.Errorf("error executing megapool r1 multicall: %w", err)
			}
			return nil
		})
	}
	if err := wg.Wait(); err != nil {
		return nil, fmt.Errorf("error getting megapool details r1: %w", err)
	}

	// Convert intermediate big.Int values from round 1
	for i := range megapoolDetails {
		if lastDistributionTimes[i] != nil {
			megapoolDetails[i].LastDistributionTime = lastDistributionTimes[i].Uint64()
		}
	}

	// Round 2: dependent fields (delegate expiry from DelegateAddress, bond requirement from ActiveValidatorCount)
	var wg2 errgroup.Group
	wg2.SetLimit(threadLimit)
	for i := 0; i < count; i += megapoolBatchSize {
		i := i
		m := min(i+megapoolBatchSize, count)

		wg2.Go(func() error {
			mc, err := multicall.NewMultiCaller(rp.Client, multicallerAddress)
			if err != nil {
				return err
			}
			callCount := 0
			for j := i; j < m; j++ {
				if megapoolDetails[j].DelegateExpired {
					continue
				}
				err = mc.AddCall(megapoolFactory, &delegateExpiries[j], "getDelegateExpiry", megapoolDetails[j].DelegateAddress)
				if err != nil {
					return fmt.Errorf("error adding delegate expiry call for megapool %s: %w", megapoolDetails[j].Address.Hex(), err)
				}
				err = mc.AddCall(nodeDeposit, &megapoolDetails[j].BondRequirement, "getBondRequirement", big.NewInt(int64(megapoolDetails[j].ActiveValidatorCount)))
				if err != nil {
					return fmt.Errorf("error adding bond requirement call for megapool %s: %w", megapoolDetails[j].Address.Hex(), err)
				}
				callCount += 2
			}
			if callCount == 0 {
				return nil
			}
			_, err = mc.FlexibleCall(true, opts)
			if err != nil {
				return fmt.Errorf("error executing megapool r2 multicall: %w", err)
			}
			return nil
		})
	}
	if err := wg2.Wait(); err != nil {
		return nil, fmt.Errorf("error getting megapool details r2: %w", err)
	}

	// Convert intermediate values and build result map
	for i := range megapoolDetails {
		if delegateExpiries[i] != nil {
			megapoolDetails[i].DelegateExpiry = delegateExpiries[i].Uint64()
		}
		result[megapoolDetails[i].Address] = megapoolDetails[i]
	}

	return result, nil
}

// Add all independent multicall entries for a single megapool's details
func addMegapoolDetailsCalls(mc *multicall.MultiCaller, megaContract *rocketpool.Contract, details *NativeMegapoolDetails, lastDistributionTime **big.Int) error {
	allErrors := make([]error, 0)
	addCall := func(contract *rocketpool.Contract, out any, method string, args ...any) {
		allErrors = append(allErrors, mc.AddCall(contract, out, method, args...))
	}

	addCall(megaContract, &details.EffectiveDelegateAddress, "getEffectiveDelegate")
	addCall(megaContract, &details.DelegateAddress, "getDelegate")
	addCall(megaContract, &details.DelegateExpired, "getDelegateExpired")
	addCall(megaContract, lastDistributionTime, "getLastDistributionTime")
	addCall(megaContract, &details.NodeDebt, "getDebt")
	addCall(megaContract, &details.PendingRewards, "getPendingRewards")
	addCall(megaContract, &details.RefundValue, "getRefundValue")
	addCall(megaContract, &details.ValidatorCount, "getValidatorCount")
	addCall(megaContract, &details.ActiveValidatorCount, "getActiveValidatorCount")
	addCall(megaContract, &details.LockedValidatorCount, "getLockedValidatorCount")
	addCall(megaContract, &details.UseLatestDelegate, "getUseLatestDelegate")
	addCall(megaContract, &details.AssignedValue, "getAssignedValue")
	addCall(megaContract, &details.NodeBond, "getNodeBond")
	addCall(megaContract, &details.UserCapital, "getUserCapital")
	addCall(megaContract, &details.NodeQueuedBond, "getNodeQueuedBond")
	for _, err := range allErrors {
		if err != nil {
			return fmt.Errorf("error adding megapool details calls: %w", err)
		}
	}
	return nil
}
