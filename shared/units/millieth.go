package units

import (
	"github.com/shopspring/decimal"
)

func NewMilliEth(value uint64) MilliEth {
	return MilliEth{Decimal: decimal.NewFromUint64(value)}
}

func (m MilliEth) ToWei() Wei {
	return Wei{m.Decimal.Shift(milliEthExp - weiExp).Round(weiExp)}
}

func (m MilliEth) ToEth() Eth {
	return Eth{m.Decimal.Shift(milliEthExp - ethExp).Round(ethExp)}
}

func (m MilliEth) ToGwei() Gwei {
	return Gwei{m.Decimal.Shift(milliEthExp - gweiExp).Round(gweiExp)}
}

func (m MilliEth) ToMilliEth() MilliEth {
	return MilliEth{m.Round(milliEthExp)}
}

func (m *MilliEth) UnmarshalText(text []byte) error {
	if err := m.Decimal.UnmarshalText(text); err != nil {
		return err
	}
	m.Decimal = m.Round(milliEthExp)
	return nil
}
