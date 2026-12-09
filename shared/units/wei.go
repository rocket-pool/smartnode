package units

import (
	"math/big"

	"github.com/shopspring/decimal"
)

var (
	OneEth Wei

	// MaxUint256 is 2^256 - 1, the largest uint256 value, e.g. for unlimited ERC-20 approvals
	MaxUint256 Wei
)

func init() {
	OneEth = Wei{Decimal: decimal.New(1, ethExp)}
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	MaxUint256 = NewWei(maxUint256)
}

func NewWei(value *big.Int) Wei {
	if value == nil {
		return Wei{Decimal: decimal.Zero}
	}
	return Wei{Decimal: decimal.NewFromBigInt(value, 0)}
}

func WeiFromUint64(value uint64) Wei {
	return Wei{Decimal: decimal.NewFromUint64(value)}
}

// BigInt returns the integer wei representation. Prefer this over relying on
// the promoted decimal.Decimal.BigInt method at call sites.
func (w Wei) BigInt() *big.Int {
	return w.Decimal.BigInt()
}

func (w Wei) ToWei() Wei {
	return Wei{w.Round(weiExp)}
}

func (w Wei) ToEth() Eth {
	return Eth{w.Decimal.Shift(weiExp - ethExp).Round(ethExp)}
}

func (w Wei) ToGwei() Gwei {
	return Gwei{w.Decimal.Shift(weiExp - gweiExp).Round(gweiExp)}
}

func (w Wei) ToMilliEth() MilliEth {
	return MilliEth{w.Decimal.Shift(weiExp - milliEthExp).Round(milliEthExp)}
}

func (w Wei) Add(other Wei) Wei {
	return Wei{w.Decimal.Add(other.Decimal)}
}

func (w Wei) Div(other Wei) Wei {
	q, _ := w.QuoRem(other.Decimal, weiExp)
	return Wei{q}
}

func (w Wei) Cmp(other Wei) int {
	return w.Decimal.Cmp(other.Decimal)
}

func (w Wei) Mul(other Wei) Wei {
	return Wei{w.Decimal.Mul(other.Decimal)}
}

func (w Wei) Sub(other Wei) Wei {
	return Wei{w.Decimal.Sub(other.Decimal)}
}

func (w *Wei) UnmarshalText(text []byte) error {
	if err := w.Decimal.UnmarshalText(text); err != nil {
		return err
	}
	w.Decimal = w.Round(weiExp)
	return nil
}
