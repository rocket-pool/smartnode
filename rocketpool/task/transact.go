package task

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
)

// Transact sends a transaction from the node account: it estimates the gas,
// applies the daemon's gas policy, sends the transaction and waits for it to
// be included. what describes the transaction in errors, as in "could not
// <what>". It returns false, with no error, if the gas policy declined.
func (s *Services) Transact(logger *log.ColorLogger, what string, estimate func(*bind.TransactOpts) (gaslimit.Limits, error), send func(*bind.TransactOpts) (common.Hash, error)) (bool, error) {
	opts, err := s.Wallet.GetNodeAccountTransactor()
	if err != nil {
		return false, err
	}
	limits, err := estimate(opts)
	if err != nil {
		return false, fmt.Errorf("could not estimate the gas to %s: %w", what, err)
	}
	if ok, err := s.Gas.Apply(opts, limits, logger); err != nil || !ok {
		return false, err
	}
	hash, err := send(opts)
	if err != nil {
		return false, fmt.Errorf("could not %s: %w", what, err)
	}
	return true, transactions.PrintAndWaitForTransaction(s.Cfg, hash, s.RP.Client, logger)
}

// TxHash adapts a send function that returns the transaction to Transact.
func TxHash(tx *types.Transaction, err error) (common.Hash, error) {
	if err != nil {
		return common.Hash{}, err
	}
	return tx.Hash(), nil
}
