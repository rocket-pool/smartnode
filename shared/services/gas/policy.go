package gas

import (
	"github.com/ethereum/go-ethereum/accounts/abi/bind"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
)

// Policy decides the fees and gas limit of a transaction a daemon sends on its own.
type Policy interface {
	// Apply prints the gas info and sets the fee caps and gas limit on opts.
	// It returns false if the transaction should not be sent.
	Apply(opts *bind.TransactOpts, limits gaslimit.Limits, logger *log.ColorLogger) (bool, error)
}
