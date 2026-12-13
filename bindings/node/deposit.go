package node

import (
	"fmt"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	rptypes "github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/units"
)

type NodeDeposit struct {
	BondAmount         units.Wei   `json:"bondAmount"`
	UseExpressTicket   bool        `json:"useExpressTicket"`
	ValidatorPubkey    []byte      `json:"validatorPubkey"`
	ValidatorSignature []byte      `json:"validatorSignature"`
	DepositDataRoot    common.Hash `json:"depositDataRoot"`
}

type Deposits []NodeDeposit

// nodeDepositABI is the ABI-encodable form of NodeDeposit. ABI encoding cannot
// handle units types nested in a struct, so it must use *big.Int.
type nodeDepositABI struct {
	BondAmount         *big.Int
	UseExpressTicket   bool
	ValidatorPubkey    []byte
	ValidatorSignature []byte
	DepositDataRoot    common.Hash
}

func (d Deposits) toABI() []nodeDepositABI {
	out := make([]nodeDepositABI, len(d))
	for i, dep := range d {
		out[i] = nodeDepositABI{
			BondAmount:         dep.BondAmount.BigInt(),
			UseExpressTicket:   dep.UseExpressTicket,
			ValidatorPubkey:    dep.ValidatorPubkey,
			ValidatorSignature: dep.ValidatorSignature,
			DepositDataRoot:    dep.DepositDataRoot,
		}
	}
	return out
}

// Estimate the gas of DepositMulti
func EstimateDepositMultiGas(rp *rocketpool.RocketPool, deposits Deposits, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, nil)
	if err != nil {
		return gaslimit.Limits{}, err
	}
	gasLimits, err := rocketNodeDeposit.GetTransactionGasInfo(opts, "depositMulti", deposits.toABI())
	if err != nil {
		return gaslimit.Limits{}, err
	}
	// Use the estimated gas limit instead of the safe gas limit so we can get closer to the 16M tx gas limit
	gasLimits.Safe = min(
		uint64(float64(gasLimits.Estimated)), rocketpool.MaxGasLimit)
	return gasLimits, nil
}

// Make multiple node deposits
func DepositMulti(rp *rocketpool.RocketPool, deposits Deposits, opts *bind.TransactOpts) (*types.Transaction, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, nil)
	if err != nil {
		return nil, err
	}
	if opts.GasLimit == 0 {
		gasLimits, err := rocketNodeDeposit.GetTransactionGasInfo(opts, "depositMulti", deposits.toABI())
		if err != nil {
			return nil, fmt.Errorf("error estimating gas for multiple node deposits: %w", err)
		}
		opts.GasLimit = min(
			uint64(float64(gasLimits.Estimated)), rocketpool.MaxGasLimit)
	}
	tx, err := rocketNodeDeposit.Transact(opts, "depositMulti", deposits.toABI())
	if err != nil {
		return nil, fmt.Errorf("error making multiple node deposits: %w", err)
	}
	return tx, nil
}

// Estimate the gas to WithdrawETH
func EstimateWithdrawEthGas(rp *rocketpool.RocketPool, nodeAccount common.Address, ethAmount units.Wei, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, nil)
	if err != nil {
		return gaslimit.Limits{}, err
	}
	return rocketNodeDeposit.GetTransactionGasInfo(opts, "withdrawEth", nodeAccount, ethAmount)
}

// Withdraw unused Ether that was staked on behalf of the node
func WithdrawEth(rp *rocketpool.RocketPool, nodeAccount common.Address, ethAmount units.Wei, opts *bind.TransactOpts) (*types.Transaction, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, nil)
	if err != nil {
		return nil, err
	}
	tx, err := rocketNodeDeposit.Transact(opts, "withdrawEth", nodeAccount, ethAmount)
	if err != nil {
		return nil, fmt.Errorf("error trying to withdraw ETH: %w", err)
	}
	return tx, nil
}

// Estimate the gas required to withdraw credit
func EstimateWithdrawCreditGas(rp *rocketpool.RocketPool, amount units.Wei, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	rocketDepositPool, err := getRocketDepositPool(rp, nil)
	if err != nil {
		return gaslimit.Limits{}, err
	}
	return rocketDepositPool.GetTransactionGasInfo(opts, "withdrawCredit", amount)
}

// Withdraws credit store on a node as rETH
func WithdrawCredit(rp *rocketpool.RocketPool, amount units.Wei, opts *bind.TransactOpts) (*types.Transaction, error) {
	rocketDepositPool, err := getRocketDepositPool(rp, nil)
	if err != nil {
		return nil, err
	}
	tx, err := rocketDepositPool.Transact(opts, "withdrawCredit", amount)
	if err != nil {
		return nil, fmt.Errorf("error withdrawing credit: %w", err)
	}
	return tx, nil
}

// Estimate the gas of DepositWithCredit
func EstimateDepositWithCreditGas(rp *rocketpool.RocketPool, bondAmount *big.Int, useExpressTicket bool, validatorPubkey rptypes.ValidatorPubkey, validatorSignature rptypes.ValidatorSignature, depositDataRoot common.Hash, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, nil)
	if err != nil {
		return gaslimit.Limits{}, err
	}
	return rocketNodeDeposit.GetTransactionGasInfo(opts, "depositWithCredit", bondAmount, useExpressTicket, validatorPubkey[:], validatorSignature[:], depositDataRoot)
}

// Make a node deposit by using the credit balance
func DepositWithCredit(rp *rocketpool.RocketPool, bondAmount *big.Int, useExpressTicket bool, validatorPubkey rptypes.ValidatorPubkey, validatorSignature rptypes.ValidatorSignature, depositDataRoot common.Hash, opts *bind.TransactOpts) (*types.Transaction, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, nil)
	if err != nil {
		return nil, err
	}
	tx, err := rocketNodeDeposit.Transact(opts, "depositWithCredit", bondAmount, useExpressTicket, validatorPubkey[:], validatorSignature[:], depositDataRoot)
	if err != nil {
		return nil, fmt.Errorf("error making node deposit with credit: %w", err)
	}
	return tx, nil
}

// Estimate the gas of CreateVacantMinipool
func EstimateCreateVacantMinipoolGas(rp *rocketpool.RocketPool, bondAmount units.Wei, minimumNodeFee units.Eth, validatorPubkey rptypes.ValidatorPubkey, salt *big.Int, expectedMinipoolAddress common.Address, currentBalance units.Wei, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, nil)
	if err != nil {
		return gaslimit.Limits{}, err
	}
	return rocketNodeDeposit.GetTransactionGasInfo(opts, "createVacantMinipool", bondAmount, minimumNodeFee.ToWei(), validatorPubkey[:], salt, expectedMinipoolAddress, currentBalance)
}

// Make a vacant minipool for solo staker migration
func CreateVacantMinipool(rp *rocketpool.RocketPool, bondAmount units.Wei, minimumNodeFee units.Eth, validatorPubkey rptypes.ValidatorPubkey, salt *big.Int, expectedMinipoolAddress common.Address, currentBalance units.Wei, opts *bind.TransactOpts) (*types.Transaction, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, nil)
	if err != nil {
		return nil, err
	}
	tx, err := rocketNodeDeposit.Transact(opts, "createVacantMinipool", bondAmount, minimumNodeFee.ToWei(), validatorPubkey[:], salt, expectedMinipoolAddress, currentBalance)
	if err != nil {
		return nil, fmt.Errorf("error creating vacant minipool: %w", err)
	}
	return tx, nil
}

// Get the amount of ETH in the node's deposit credit bank
func GetNodeDepositCredit(rp *rocketpool.RocketPool, nodeAddress common.Address, opts *bind.CallOpts) (units.Wei, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}

	creditBalance := units.Wei{}
	if err := rocketNodeDeposit.Call(opts, &creditBalance, "getNodeDepositCredit", nodeAddress); err != nil {
		return units.Wei{}, fmt.Errorf("error getting node deposit credit: %w", err)
	}
	return creditBalance, nil
}

// Get the current ETH balance for the given node operator
func GetNodeEthBalance(rp *rocketpool.RocketPool, nodeAddress common.Address, opts *bind.CallOpts) (units.Wei, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}

	creditBalance := units.Wei{}
	if err := rocketNodeDeposit.Call(opts, &creditBalance, "getNodeEthBalance", nodeAddress); err != nil {
		return units.Wei{}, fmt.Errorf("error getting node ETH balance: %w", err)
	}
	return creditBalance, nil
}

// Get the sum of the credit balance of a given node operator and their ETH balance
func GetNodeCreditAndBalance(rp *rocketpool.RocketPool, nodeAddress common.Address, opts *bind.CallOpts) (units.Wei, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}

	creditAndBalance := units.Wei{}
	if err := rocketNodeDeposit.Call(opts, &creditAndBalance, "getNodeCreditAndBalance", nodeAddress); err != nil {
		return units.Wei{}, fmt.Errorf("error getting node credit and ETH balance: %w", err)
	}
	return creditAndBalance, nil
}

// Get the sum of the amount of ETH credit currently usable by a given node operator and their balance
func GetNodeUsableCreditAndBalance(rp *rocketpool.RocketPool, nodeAddress common.Address, opts *bind.CallOpts) (units.Wei, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}

	usableCreditBalance := units.Wei{}
	if err := rocketNodeDeposit.Call(opts, &usableCreditBalance, "getNodeUsableCreditAndBalance", nodeAddress); err != nil {
		return units.Wei{}, fmt.Errorf("error getting node usable credit and ETH balance: %w", err)
	}
	return usableCreditBalance, nil
}

// Get the amount of ETH credit currently usable by a given node operator
func GetNodeUsableCredit(rp *rocketpool.RocketPool, nodeAddress common.Address, opts *bind.CallOpts) (units.Wei, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}

	usableCredit := new(units.Wei)
	if err := rocketNodeDeposit.Call(opts, usableCredit, "getNodeUsableCredit", nodeAddress); err != nil {
		return units.Wei{}, fmt.Errorf("error getting node usable credit: %w", err)
	}
	return *usableCredit, nil
}

func GetBondRequirement(rp *rocketpool.RocketPool, numValidators *big.Int, opts *bind.CallOpts) (units.Wei, error) {
	rocketNodeDeposit, err := getRocketNodeDeposit(rp, opts)
	if err != nil {
		return units.Wei{}, err
	}

	bondRequirement := units.Wei{}
	if err := rocketNodeDeposit.Call(opts, &bondRequirement, "getBondRequirement", numValidators); err != nil {
		return units.Wei{}, fmt.Errorf("error getting the bond requirement: %w", err)
	}
	return bondRequirement, nil
}

// Get contracts
var rocketNodeDepositLock sync.Mutex

func getRocketNodeDeposit(rp *rocketpool.RocketPool, opts *bind.CallOpts) (*rocketpool.Contract, error) {
	rocketNodeDepositLock.Lock()
	defer rocketNodeDepositLock.Unlock()
	return rp.GetContract("rocketNodeDeposit", opts)
}

var rocketDepositPoolLock sync.Mutex

func getRocketDepositPool(rp *rocketpool.RocketPool, opts *bind.CallOpts) (*rocketpool.Contract, error) {
	rocketDepositPoolLock.Lock()
	defer rocketDepositPoolLock.Unlock()
	return rp.GetContract("rocketDepositPool", opts)
}
