package units

import (
	"math/big"

	"github.com/shopspring/decimal"
)

// ratioExp is the number of fractional digits a Ratio carries. Contracts store
// ratios as 1e18 fixed-point integers, so this is also the scale used by
// RatioFromWei and Ratio.ToWei.
const ratioExp int32 = 18

// Ratio is a dimensionless fraction, e.g. 0.05 for 5%.
//
// It is not an amount of value and deliberately does not implement Unit, so it
// can't be accidentally added to, or printed as, an amount of ETH.
type Ratio struct {
	decimal.Decimal
}

// NewRatio constructs a Ratio of numerator/denominator, rounded to 18 places.
func NewRatio(numerator int64, denominator int64) Ratio {
	return Ratio{decimal.NewFromInt(numerator).DivRound(decimal.NewFromInt(denominator), ratioExp)}
}

// RatioFromWei converts a 1e18 fixed-point integer, as stored on chain, into a Ratio.
func RatioFromWei(value Wei) Ratio {
	return Ratio{value.Shift(-ratioExp)}
}

// RatioFromBigInt converts a 1e18 fixed-point integer, as stored on chain, into a Ratio.
func RatioFromBigInt(value *big.Int) Ratio {
	return RatioFromWei(NewWei(value))
}

// ToWei converts the Ratio to its 1e18 fixed-point on-chain representation.
func (r Ratio) ToWei() Wei {
	return Wei{r.Decimal.Shift(ratioExp).Round(0)}
}

// BigInt returns the 1e18 fixed-point on-chain representation.
func (r Ratio) BigInt() *big.Int {
	return r.ToWei().BigInt()
}

// Percent returns the ratio scaled by 100, e.g. 5 for a Ratio of 0.05.
func (r Ratio) Percent() decimal.Decimal {
	return r.Shift(2)
}

// Of returns value*r, truncated to a whole wei. This matches the usual Solidity
// fixed-point pattern of value * ratio / 1e18.
func (r Ratio) Of(value Wei) Wei {
	return Wei{value.Decimal.Mul(r.Decimal).Truncate(0)}
}

func (r Ratio) Add(other Ratio) Ratio {
	return Ratio{r.Decimal.Add(other.Decimal).Round(ratioExp)}
}

func (r Ratio) Sub(other Ratio) Ratio {
	return Ratio{r.Decimal.Sub(other.Decimal).Round(ratioExp)}
}

func (r Ratio) Mul(other Ratio) Ratio {
	return Ratio{r.Decimal.Mul(other.Decimal).Round(ratioExp)}
}

func (r Ratio) Cmp(other Ratio) int {
	return r.Decimal.Cmp(other.Decimal)
}

// Truncate drops (without rounding) all digits past the given number of decimal places.
func (r Ratio) Truncate(places int32) Ratio {
	return Ratio{r.Decimal.Truncate(places)}
}

func (r *Ratio) UnmarshalText(text []byte) error {
	if err := r.Decimal.UnmarshalText(text); err != nil {
		return err
	}
	r.Decimal = r.Round(ratioExp)
	return nil
}
