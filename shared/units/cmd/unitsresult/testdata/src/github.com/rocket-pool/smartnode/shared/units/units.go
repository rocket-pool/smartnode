// Package units is a minimal stand-in for shared/units.
package units

import "github.com/shopspring/decimal"

type Wei struct{ decimal.Decimal }

func (w Wei) Add(o Wei) Wei                    { return Wei{w.Decimal.Add(o.Decimal)} }
func (w *Wei) UnmarshalText(text []byte) error { return nil }
func (w Wei) Print()                           {}
