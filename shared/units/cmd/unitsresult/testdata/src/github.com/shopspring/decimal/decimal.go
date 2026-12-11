// Package decimal is a minimal stand-in for github.com/shopspring/decimal.
package decimal

type Decimal struct{ v int64 }

func (d Decimal) Add(o Decimal) Decimal { return Decimal{d.v + o.v} }
func (d Decimal) Neg() Decimal          { return Decimal{-d.v} }
func (d Decimal) String() string        { return "" }
