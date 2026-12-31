package minipool

import (
	"context"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/logs"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/storage"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	rptypes "github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/units"
)

const (
	minipoolV4EncodedAbi string = "eJztWUtv4jAQ/iurnHvqaler3mDbnrZdBLR7qKrKiQewauzIDyiq+t93EkKAkjcE3N0e49jjbz7PjGfGD6+eWYTgXXgjwrlPgmfvzNOGGLixhviMM7PAnyFZEJ+D93aWzlcQAJtB1ekjKwLDpMD5gkyjEQocxriyL9ONmQit0d7Fw+OZJ61Zf+xuIaSotctdOFaEQjubjMFcJvvkbvC6mowzEkGEUgVax0sMKEH4cPvHWyaqGYN5KZ6r0QhwdAauAespmDFptWu47jT8woW60Un6UvJdVPFoU0hMMMMIZ3oLSLr3k5LBM5iBkYqMoQ5FZ2sZQlLopAvqkHwgx9ElvK+h4kzDxLgy5Y0AwgyEWaO73IhQQLvvYlSKTXK6gT2DRQovQL0LjLAaqpyLgPlhBRo23ZBkccH5t+/lklYTIz4JMraYot8mk8tZSyIu/eSsnLMrMwHVX96o2YSNlJwWKmaUraQXQUDx1o01OxZHu+HChzETGDDUJdNGMd8WROm94lJAeGA5rr7FCDmYEJUTlXzCiQhyOMjVufAqqSShyYWS6hQR+M/oJHroGPLktzUCGRjyfHIYXOqWXIJCKDUz9YRXk8y0lnzWFu40VHRTw85Kp2BOFNW/BV+0m2PsIhwxsZPnHVC6VAFcvbRycnHdE5tFTE0N248c/8cutSDs9MsNpr4hcpyI3iepv06opSf2S4Ryu5VrO1HyRJASkjtas7FwhacEVIbDnuymSZBdg1Nw+oC/qIM8DWV4F94Tbp1B1VNYZ+KPiWuobhjWSdEPx45xECjr32NqlV2QPE1h6oNq3Dc4WkDBvMzYWjG3yuWUSN0bV5fLgtbnsY88hjRcVnVOIBpKQ3hqibVPsS1YcQ3q2s2ZAcqlo9yA51ik2+4oOHCS9wTryfyE3Y0G9Mmbx6FaJYo5jQwp6Oqyr2xFG93xGSpPiZGqZ/1n2CwLF6tQtM12PJwpYYDeiKFVQQMhSeF9SQzpS2neSfh6niMDf1TguirRIVEQW2WwyCe7U9BaLGU7sEqB2AgNzbpPe1pUcS9pL+EKqA2gu8lTK7tEFUE7sjUnetKS6PfNs4/kRFWVtOsbsIVmjN26xTqcy/nJ77IZKL0c2Df5Xg43xoFeHWeRh7Ded283kUf3Y9/OLpTC5MG7WxIh6z6+CJgfWuTx37wSd/h89Coi6Q8zE6rInPCekgGqlkMXbh8kCez+lMXp3QFpi8LTQW01qgwLs4WPc7Ai8ziN/L9tf9VquV69YOSY/UlA9ZDmKGfJhlShdCjEtpPAVEuC6smslBOVi4xypHasbZ7GvZ+YPOMxYDmq99f7RPYSlxYOWXCcD/kuIUoKzN6y3MwGVlZn1rWxKmWn01GypE1f1KWveZEcV624FX0XYtDL0Uyv+vo7hUORXkkd0a5Wj38Bg5t8yA=="
)

type MinipoolV4 interface {
	Minipool
	EstimateReduceBondAmountGas(opts *bind.TransactOpts) (gaslimit.Limits, error)
	ReduceBondAmount(opts *bind.TransactOpts) (common.Hash, error)
	EstimatePromoteGas(opts *bind.TransactOpts) (gaslimit.Limits, error)
	Promote(opts *bind.TransactOpts) (common.Hash, error)
	GetPreMigrationBalance(opts *bind.CallOpts) (units.Wei, error)
	GetUserDistributed(opts *bind.CallOpts) (bool, error)
	EstimateDistributeBalanceGas(rewardsOnly bool, opts *bind.TransactOpts) (gaslimit.Limits, error)
	DistributeBalance(rewardsOnly bool, opts *bind.TransactOpts) (common.Hash, error)
	PrepareDistributeBalance(rewardsOnly bool, opts *bind.TransactOpts) (*types.Transaction, error)
}

// Minipool contract
type minipool_v4 struct {
	Address    common.Address
	Version    uint8
	Contract   *rocketpool.Contract
	RocketPool *rocketpool.RocketPool
}

// Fail the build if the binding stops satisfying the interface GetMinipoolAsV4 asserts at runtime
var _ MinipoolV4 = (*minipool_v4)(nil)
var _ MinipoolV3 = (*minipool_v4)(nil)

// The decoded ABI for v4 minipools
var (
	minipoolV4AbiOnce sync.Once
	minipoolV4Abi     *abi.ABI
	minipoolV4AbiErr  error
)

func getMinipoolV4Abi() (*abi.ABI, error) {
	minipoolV4AbiOnce.Do(func() {
		minipoolV4Abi, minipoolV4AbiErr = rocketpool.DecodeAbi(minipoolV4EncodedAbi)
	})
	return minipoolV4Abi, minipoolV4AbiErr
}

// Create new minipool contract
func newMinipool_v4(rp *rocketpool.RocketPool, address common.Address, opts *bind.CallOpts) (Minipool, error) {
	decodedAbi, err := getMinipoolV4Abi()
	if err != nil {
		return nil, fmt.Errorf("error decoding minipool %s ABI: %w", address, err)
	}
	contract, err := createMinipoolContractFromAbi(rp, address, decodedAbi)
	if err != nil {
		return nil, err
	}

	// Create and return
	return &minipool_v4{
		Address:    address,
		Version:    4,
		Contract:   contract,
		RocketPool: rp,
	}, nil
}

// Get the minipool as a v4 minipool if its version and methods support it.
func GetMinipoolAsV4(mp Minipool) (MinipoolV4, bool) {
	castedMp, ok := mp.(MinipoolV4)
	if ok && mp.GetVersion() >= 4 {
		return castedMp, true
	}
	return nil, false
}

// Get the contract
func (mp *minipool_v4) GetContract() *rocketpool.Contract {
	return mp.Contract
}

// Get the contract address
func (mp *minipool_v4) GetAddress() common.Address {
	return mp.Address
}

// Get the contract version
func (mp *minipool_v4) GetVersion() uint8 {
	return mp.Version
}

// Get status details
func (mp *minipool_v4) GetStatusDetails(opts *bind.CallOpts) (StatusDetails, error) {

	// Data
	var wg errgroup.Group
	var status rptypes.MinipoolStatus
	var statusBlock uint64
	var statusTime time.Time
	var isVacant bool

	// Load data
	wg.Go(func() error {
		var err error
		status, err = mp.GetStatus(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		statusBlock, err = mp.GetStatusBlock(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		statusTime, err = mp.GetStatusTime(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		isVacant, err = mp.GetVacant(opts)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return StatusDetails{}, err
	}

	// Return
	return StatusDetails{
		Status:      status,
		StatusBlock: statusBlock,
		StatusTime:  statusTime,
		IsVacant:    isVacant,
	}, nil

}
func (mp *minipool_v4) GetStatus(opts *bind.CallOpts) (rptypes.MinipoolStatus, error) {
	status := new(uint8)
	if err := mp.Contract.Call(opts, status, "getStatus"); err != nil {
		return 0, fmt.Errorf("error getting minipool %s status: %w", mp.Address.Hex(), err)
	}
	return rptypes.MinipoolStatus(*status), nil
}
func (mp *minipool_v4) GetStatusBlock(opts *bind.CallOpts) (uint64, error) {
	statusBlock := new(*big.Int)
	if err := mp.Contract.Call(opts, statusBlock, "getStatusBlock"); err != nil {
		return 0, fmt.Errorf("error getting minipool %s status changed block: %w", mp.Address.Hex(), err)
	}
	return (*statusBlock).Uint64(), nil
}
func (mp *minipool_v4) GetStatusTime(opts *bind.CallOpts) (time.Time, error) {
	statusTime := new(*big.Int)
	if err := mp.Contract.Call(opts, statusTime, "getStatusTime"); err != nil {
		return time.Unix(0, 0), fmt.Errorf("error getting minipool %s status changed time: %w", mp.Address.Hex(), err)
	}
	return time.Unix((*statusTime).Int64(), 0), nil
}
func (mp *minipool_v4) GetFinalised(opts *bind.CallOpts) (bool, error) {
	finalised := new(bool)
	if err := mp.Contract.Call(opts, finalised, "getFinalised"); err != nil {
		return false, fmt.Errorf("error getting minipool %s finalised: %w", mp.Address.Hex(), err)
	}
	return *finalised, nil
}

// Get deposit type
func (mp *minipool_v4) GetDepositType(opts *bind.CallOpts) (rptypes.MinipoolDeposit, error) {
	depositType := new(uint8)
	if err := mp.Contract.Call(opts, depositType, "getDepositType"); err != nil {
		return 0, fmt.Errorf("error getting minipool %s deposit type: %w", mp.Address.Hex(), err)
	}
	return rptypes.MinipoolDeposit(*depositType), nil
}

// Get node details
func (mp *minipool_v4) GetNodeDetails(opts *bind.CallOpts) (NodeDetails, error) {

	// Data
	var wg errgroup.Group
	var address common.Address
	var fee units.Eth
	var depositBalance units.Wei
	var refundBalance units.Wei
	var depositAssigned bool

	// Load data
	wg.Go(func() error {
		var err error
		address, err = mp.GetNodeAddress(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		fee, err = mp.GetNodeFee(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		depositBalance, err = mp.GetNodeDepositBalance(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		refundBalance, err = mp.GetNodeRefundBalance(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		depositAssigned, err = mp.GetNodeDepositAssigned(opts)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return NodeDetails{}, err
	}

	// Return
	return NodeDetails{
		Address:         address,
		Fee:             fee,
		DepositBalance:  depositBalance,
		RefundBalance:   refundBalance,
		DepositAssigned: depositAssigned,
	}, nil

}
func (mp *minipool_v4) GetNodeAddress(opts *bind.CallOpts) (common.Address, error) {
	nodeAddress := new(common.Address)
	if err := mp.Contract.Call(opts, nodeAddress, "getNodeAddress"); err != nil {
		return common.Address{}, fmt.Errorf("error getting minipool %s node address: %w", mp.Address.Hex(), err)
	}
	return *nodeAddress, nil
}
func (mp *minipool_v4) GetNodeFee(opts *bind.CallOpts) (units.Eth, error) {
	nodeFee := new(units.Wei)
	if err := mp.Contract.Call(opts, nodeFee, "getNodeFee"); err != nil {
		return units.Eth{}, fmt.Errorf("error getting minipool %s node fee: %w", mp.Address.Hex(), err)
	}
	return nodeFee.ToEth(), nil
}
func (mp *minipool_v4) GetNodeDepositBalance(opts *bind.CallOpts) (units.Wei, error) {
	nodeDepositBalance := new(units.Wei)
	if err := mp.Contract.Call(opts, nodeDepositBalance, "getNodeDepositBalance"); err != nil {
		return units.Wei{}, fmt.Errorf("error getting minipool %s node deposit balance: %w", mp.Address.Hex(), err)
	}
	return *nodeDepositBalance, nil
}
func (mp *minipool_v4) GetNodeRefundBalance(opts *bind.CallOpts) (units.Wei, error) {
	nodeRefundBalance := new(units.Wei)
	if err := mp.Contract.Call(opts, nodeRefundBalance, "getNodeRefundBalance"); err != nil {
		return units.Wei{}, fmt.Errorf("error getting minipool %s node refund balance: %w", mp.Address.Hex(), err)
	}
	return *nodeRefundBalance, nil
}
func (mp *minipool_v4) GetNodeDepositAssigned(opts *bind.CallOpts) (bool, error) {
	nodeDepositAssigned := new(bool)
	if err := mp.Contract.Call(opts, nodeDepositAssigned, "getNodeDepositAssigned"); err != nil {
		return false, fmt.Errorf("error getting minipool %s node deposit assigned status: %w", mp.Address.Hex(), err)
	}
	return *nodeDepositAssigned, nil
}
func (mp *minipool_v4) GetVacant(opts *bind.CallOpts) (bool, error) {
	isVacant := new(bool)
	if err := mp.Contract.Call(opts, isVacant, "getVacant"); err != nil {
		return false, fmt.Errorf("error getting minipool %s vacant status: %w", mp.Address.Hex(), err)
	}
	return *isVacant, nil
}
func (mp *minipool_v4) GetPreMigrationBalance(opts *bind.CallOpts) (units.Wei, error) {
	preMigrationBalance := new(units.Wei)
	if err := mp.Contract.Call(opts, preMigrationBalance, "getPreMigrationBalance"); err != nil {
		return units.Wei{}, fmt.Errorf("error getting minipool %s pre-migration balance: %w", mp.Address.Hex(), err)
	}
	return *preMigrationBalance, nil
}

// Get user deposit details
func (mp *minipool_v4) GetUserDetails(opts *bind.CallOpts) (UserDetails, error) {

	// Data
	var wg errgroup.Group
	var depositBalance units.Wei
	var depositAssigned bool
	var depositAssignedTime time.Time

	// Load data
	wg.Go(func() error {
		var err error
		depositBalance, err = mp.GetUserDepositBalance(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		depositAssigned, err = mp.GetUserDepositAssigned(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		depositAssignedTime, err = mp.GetUserDepositAssignedTime(opts)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return UserDetails{}, err
	}

	// Return
	return UserDetails{
		DepositBalance:      depositBalance,
		DepositAssigned:     depositAssigned,
		DepositAssignedTime: depositAssignedTime,
	}, nil

}
func (mp *minipool_v4) GetUserDepositBalance(opts *bind.CallOpts) (units.Wei, error) {
	userDepositBalance := new(units.Wei)
	if err := mp.Contract.Call(opts, userDepositBalance, "getUserDepositBalance"); err != nil {
		return units.Wei{}, fmt.Errorf("error getting minipool %s user deposit balance: %w", mp.Address.Hex(), err)
	}
	return *userDepositBalance, nil
}
func (mp *minipool_v4) GetUserDepositAssigned(opts *bind.CallOpts) (bool, error) {
	userDepositAssigned := new(bool)
	if err := mp.Contract.Call(opts, userDepositAssigned, "getUserDepositAssigned"); err != nil {
		return false, fmt.Errorf("error getting minipool %s user deposit assigned status: %w", mp.Address.Hex(), err)
	}
	return *userDepositAssigned, nil
}
func (mp *minipool_v4) GetUserDepositAssignedTime(opts *bind.CallOpts) (time.Time, error) {
	depositAssignedTime := new(*big.Int)
	if err := mp.Contract.Call(opts, depositAssignedTime, "getUserDepositAssignedTime"); err != nil {
		return time.Unix(0, 0), fmt.Errorf("error getting minipool %s user deposit assigned time: %w", mp.Address.Hex(), err)
	}
	return time.Unix((*depositAssignedTime).Int64(), 0), nil
}

// Estimate the gas of Refund
func (mp *minipool_v4) EstimateRefundGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "refund")
}

// Refund node ETH from the minipool
func (mp *minipool_v4) Refund(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "refund")
	if err != nil {
		return common.Hash{}, fmt.Errorf("error refunding from minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Check if the minipool's balance has already been distributed
func (mp *minipool_v4) GetUserDistributed(opts *bind.CallOpts) (bool, error) {
	distributed := new(bool)
	if err := mp.Contract.Call(opts, distributed, "getUserDistributed"); err != nil {
		return false, fmt.Errorf("error getting user distributed status for minipool %s: %w", mp.Address.Hex(), err)
	}
	return *distributed, nil
}

// Estimate the gas of DistributeBalance
func (mp *minipool_v4) EstimateDistributeBalanceGas(rewardsOnly bool, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "distributeBalance", rewardsOnly)
}

// Distribute the minipool's ETH balance to the node operator and rETH staking pool.
func (mp *minipool_v4) DistributeBalance(rewardsOnly bool, opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "distributeBalance", rewardsOnly)
	if err != nil {
		return common.Hash{}, fmt.Errorf("error processing withdrawal for minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// PrepareDistributeBalance is like DistributeBalance but forces NoSend and returns the signed transaction
// (instead of sending it). Useful for assembling Flashbots bundles.
func (mp *minipool_v4) PrepareDistributeBalance(rewardsOnly bool, opts *bind.TransactOpts) (*types.Transaction, error) {
	if opts == nil {
		opts = &bind.TransactOpts{}
	}
	opts.NoSend = true
	tx, err := mp.Contract.Transact(opts, "distributeBalance", rewardsOnly)
	if err != nil {
		return nil, fmt.Errorf("error preparing distribute tx for minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx, nil
}

// Estimate the gas of Stake
func (mp *minipool_v4) EstimateStakeGas(validatorSignature rptypes.ValidatorSignature, depositDataRoot common.Hash, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "stake", validatorSignature[:], depositDataRoot)
}

// Progress the prelaunch minipool to staking
func (mp *minipool_v4) Stake(validatorSignature rptypes.ValidatorSignature, depositDataRoot common.Hash, opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "stake", validatorSignature[:], depositDataRoot)
	if err != nil {
		return common.Hash{}, fmt.Errorf("error staking minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Estimate the gas of Dissolve
func (mp *minipool_v4) EstimateDissolveGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "dissolve")
}

// Dissolve the initialized or prelaunch minipool
func (mp *minipool_v4) Dissolve(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "dissolve")
	if err != nil {
		return common.Hash{}, fmt.Errorf("error dissolving minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Estimate the gas of Close
func (mp *minipool_v4) EstimateCloseGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "close")
}

// Withdraw node balances from the dissolved minipool and close it
func (mp *minipool_v4) Close(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "close")
	if err != nil {
		return common.Hash{}, fmt.Errorf("error closing minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Estimate the gas of Finalise
func (mp *minipool_v4) EstimateFinaliseGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "finalise")
}

// Finalise a minipool to get the RPL stake back
func (mp *minipool_v4) Finalise(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "finalise")
	if err != nil {
		return common.Hash{}, fmt.Errorf("error finalizing minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Estimate the gas of DelegateUpgrade
func (mp *minipool_v4) EstimateDelegateUpgradeGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "delegateUpgrade")
}

// Upgrade this minipool to the latest network delegate contract
func (mp *minipool_v4) DelegateUpgrade(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "delegateUpgrade")
	if err != nil {
		return common.Hash{}, fmt.Errorf("error upgrading delegate for minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Estimate the gas of SetUseLatestDelegate
func (mp *minipool_v4) EstimateSetUseLatestDelegateGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "setUseLatestDelegate", true)
}

// If set to true, will automatically use the latest delegate contract
func (mp *minipool_v4) SetUseLatestDelegate(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "setUseLatestDelegate", true)
	if err != nil {
		return common.Hash{}, fmt.Errorf("error setting use latest delegate for minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Getter for useLatestDelegate setting
func (mp *minipool_v4) GetUseLatestDelegate(opts *bind.CallOpts) (bool, error) {
	setting := new(bool)
	if err := mp.Contract.Call(opts, setting, "getUseLatestDelegate"); err != nil {
		return false, fmt.Errorf("error getting use latest delegate for minipool %s: %w", mp.Address.Hex(), err)
	}
	return *setting, nil
}

// Returns the address of the minipool's stored delegate
func (mp *minipool_v4) GetDelegate(opts *bind.CallOpts) (common.Address, error) {
	address := new(common.Address)
	if err := mp.Contract.Call(opts, address, "getDelegate"); err != nil {
		return common.Address{}, fmt.Errorf("error getting delegate for minipool %s: %w", mp.Address.Hex(), err)
	}
	return *address, nil
}

// Returns the address of the minipool's previous delegate (or address(0) if not set)
func (mp *minipool_v4) GetPreviousDelegate(opts *bind.CallOpts) (common.Address, error) {
	address := new(common.Address)
	if err := mp.Contract.Call(opts, address, "getPreviousDelegate"); err != nil {
		return common.Address{}, fmt.Errorf("error getting previous delegate for minipool %s: %w", mp.Address.Hex(), err)
	}
	return *address, nil
}

// Returns the delegate which will be used when calling this minipool taking into account useLatestDelegate setting
func (mp *minipool_v4) GetEffectiveDelegate(opts *bind.CallOpts) (common.Address, error) {
	address := new(common.Address)
	if err := mp.Contract.Call(opts, address, "getEffectiveDelegate"); err != nil {
		return common.Address{}, fmt.Errorf("error getting effective delegate for minipool %s: %w", mp.Address.Hex(), err)
	}
	return *address, nil
}

// Estimate the gas required to reduce a minipool's bond
func (mp *minipool_v4) EstimateReduceBondAmountGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "reduceBondAmount")
}

// Reduce a minipool's bond
func (mp *minipool_v4) ReduceBondAmount(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "reduceBondAmount")
	if err != nil {
		return common.Hash{}, fmt.Errorf("error reducing bond for minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Given a validator balance, calculates how much belongs to the node taking into consideration rewards and penalties
func (mp *minipool_v4) CalculateNodeShare(balance units.Wei, opts *bind.CallOpts) (units.Wei, error) {
	nodeAmount := new(units.Wei)
	if err := mp.Contract.Call(opts, nodeAmount, "calculateNodeShare", balance); err != nil {
		return units.Wei{}, fmt.Errorf("error getting minipool node portion: %w", err)
	}
	return *nodeAmount, nil
}

// Given a validator balance, calculates how much belongs to rETH users taking into consideration rewards and penalties
func (mp *minipool_v4) CalculateUserShare(balance units.Wei, opts *bind.CallOpts) (units.Wei, error) {
	userAmount := new(units.Wei)
	if err := mp.Contract.Call(opts, userAmount, "calculateUserShare", balance); err != nil {
		return units.Wei{}, fmt.Errorf("error getting minipool user portion: %w", err)
	}
	return *userAmount, nil
}

// Estimate the gas required to vote to scrub a minipool
func (mp *minipool_v4) EstimateVoteScrubGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "voteScrub")
}

// Vote to scrub a minipool
func (mp *minipool_v4) VoteScrub(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "voteScrub")
	if err != nil {
		return common.Hash{}, fmt.Errorf("error voting to scrub minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Estimate the gas required to promote a vacant minipool
func (mp *minipool_v4) EstimatePromoteGas(opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return mp.Contract.GetTransactionGasInfo(opts, "promote")
}

// Promote a vacant minipool
func (mp *minipool_v4) Promote(opts *bind.TransactOpts) (common.Hash, error) {
	tx, err := mp.Contract.Transact(opts, "promote")
	if err != nil {
		return common.Hash{}, fmt.Errorf("error promoting minipool %s: %w", mp.Address.Hex(), err)
	}
	return tx.Hash(), nil
}

// Get the data from this minipool's MinipoolPrestaked event
func (mp *minipool_v4) GetPrestakeEvent(intervalSize *big.Int, opts *bind.CallOpts) (PrestakeData, error) {

	addressFilter := []common.Address{mp.Address}
	topicFilter := [][]common.Hash{{mp.Contract.ABI.Events["MinipoolPrestaked"].ID}}

	// Grab the latest block number
	currentBlock, err := mp.RocketPool.Client.BlockNumber(context.Background())
	if err != nil {
		return PrestakeData{}, fmt.Errorf("Error getting current block %s: %w", mp.Address.Hex(), err)
	}

	// Grab the lowest block number worth querying from (should never have to go back this far in practice)
	fromBlockBig, err := storage.GetDeployBlock(mp.RocketPool)
	if err != nil {
		return PrestakeData{}, fmt.Errorf("Error getting deploy block %s: %w", mp.Address.Hex(), err)
	}

	fromBlock := fromBlockBig.Uint64()
	var log types.Log
	found := false

	// Backwards scan through blocks to find the event
	for i := currentBlock; i >= fromBlock; i -= EventScanInterval {
		from := max(i-EventScanInterval+1, fromBlock)

		fromBig := big.NewInt(0).SetUint64(from)
		toBig := big.NewInt(0).SetUint64(i)

		logs, err := logs.GetLogs(mp.RocketPool, addressFilter, topicFilter, intervalSize, fromBig, toBig, nil)
		if err != nil {
			return PrestakeData{}, fmt.Errorf("Error getting prestake logs for minipool %s: %w", mp.Address.Hex(), err)
		}

		if len(logs) > 0 {
			log = logs[0]
			found = true
			break
		}
	}

	if !found {
		// This should never happen
		return PrestakeData{}, fmt.Errorf("Error finding prestake log for minipool %s", mp.Address.Hex())
	}

	// Decode the event
	prestakeEvent := new(MinipoolPrestakeEvent)
	err = mp.Contract.Contract.UnpackLog(prestakeEvent, "MinipoolPrestaked", log)
	if err != nil {
		return PrestakeData{}, fmt.Errorf("Error unpacking prestake data: %w", err)
	}

	// Convert the event to a more useable struct
	prestakeData := PrestakeData{
		Pubkey:                rptypes.BytesToValidatorPubkey(prestakeEvent.Pubkey),
		WithdrawalCredentials: common.BytesToHash(prestakeEvent.WithdrawalCredentials),
		Amount:                units.NewWei(prestakeEvent.Amount),
		Signature:             rptypes.BytesToValidatorSignature(prestakeEvent.Signature),
		DepositDataRoot:       prestakeEvent.DepositDataRoot,
		Time:                  time.Unix(prestakeEvent.Time.Int64(), 0),
	}
	return prestakeData, nil
}
