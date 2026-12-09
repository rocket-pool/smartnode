package node

import (
	"fmt"
	"testing"
	"time"

	"github.com/rocket-pool/smartnode/shared/units"
)

func TestAnnualizedPercent(t *testing.T) {
	interval := 28 * 24 * time.Hour
	// 1 RPL on 100 RPL over 28 days = 1% * 365/28
	if got := fmt.Sprintf("%.2f", annualizedPercent(units.NewEth(1), units.NewEth(100), interval)); got != "13.04" {
		t.Errorf("APR = %s, want 13.04", got)
	}
	if got := fmt.Sprintf("%.2f", annualizedPercent(units.NewEth(1), units.Eth{}, interval)); got != "0.00" {
		t.Errorf("APR with zero principal = %s, want 0.00", got)
	}
	if got := fmt.Sprintf("%.2f", annualizedPercent(units.NewEth(1), units.NewEth(100), 0)); got != "0.00" {
		t.Errorf("APR with zero interval = %s, want 0.00", got)
	}
}
