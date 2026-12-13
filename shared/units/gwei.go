package units

import (
	"github.com/shopspring/decimal"
)

func NewGwei(value uint64) Gwei {
	return Gwei{
		Decimal: decimal.NewFromUint64(value),
	}
}

func (g Gwei) ToWei() Wei {
	return Wei{g.Decimal.Shift(gweiExp - weiExp).Round(weiExp)}
}

func (g Gwei) ToEth() Eth {
	return Eth{g.Decimal.Shift(gweiExp - ethExp).Round(ethExp)}
}

func (g Gwei) ToGwei() Gwei {
	return Gwei{g.Round(gweiExp)}
}

func (g Gwei) ToMilliEth() MilliEth {
	return MilliEth{g.Decimal.Shift(gweiExp - milliEthExp).Round(milliEthExp)}
}

func (g *Gwei) UnmarshalText(text []byte) error {
	if err := g.Decimal.UnmarshalText(text); err != nil {
		return err
	}
	g.Decimal = g.Round(gweiExp)
	return nil
}

// Truncate drops (without rounding) all digits past the given number of decimal places.
func (g Gwei) Truncate(places int32) Gwei {
	return Gwei{g.Decimal.Truncate(places)}
}

// GweiFromDecimal returns an amount of Gwei from an exact decimal number of Gwei.
func GweiFromDecimal(value decimal.Decimal) Gwei {
	return Gwei{value}
}
