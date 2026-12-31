package defendchallengeperformancetask

import (
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/rocketpool/task"
	log "github.com/rocket-pool/smartnode/shared/logger"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/units"
)

func TestOnlyDefensesIgnoreGasThreshold(t *testing.T) {
	// A zero threshold declines every other automatic transaction
	gas := rpgas.AutoTxGas{Threshold: units.NewGwei(0), MaxFee: units.NewGwei(10).ToWei().BigInt(), MaxPriorityFee: units.NewGwei(1).ToWei().BigInt()}
	logger := log.NewColorLogger(0)
	limits := gaslimit.Limits{Estimated: 100_000, Safe: 150_000}
	tk := New(&task.Services{Gas: gas, Saturn2Deployed: true}).(*Task)

	ok, err := tk.defenseGas.Apply(&bind.TransactOpts{}, limits, &logger)
	if err != nil || !ok {
		t.Fatalf("defense Apply = %v, %v; want the defense sent", ok, err)
	}
	// Finalisations and bond settlements still wait for gas to come down
	ok, err = tk.Gas.Apply(&bind.TransactOpts{}, limits, &logger)
	if err != nil || ok {
		t.Fatalf("Apply = %v, %v; want declined", ok, err)
	}
}
