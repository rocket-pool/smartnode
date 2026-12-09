package a

import (
	"math/big"

	"github.com/rocket-pool/smartnode/shared/units"
	"github.com/shopspring/decimal"
)

func flagged(w, x units.Wei, p *units.Wei, d decimal.Decimal) {
	w.Add(x)         // want `result of Wei.Add is discarded`
	p.Add(x)         // want `result of Wei.Add is discarded`
	(w.Add)(x)       // want `result of Wei.Add is discarded`
	w.Neg()          // want `result of Wei.Neg is discarded`
	d.Add(d)         // want `result of Decimal.Add is discarded`
	w.Decimal.Add(d) // want `result of Decimal.Add is discarded`
}

func allowed(w, x units.Wei, b *big.Int) {
	w = w.Add(x)
	_ = w.Add(x)
	sum := w.Add(x)
	_ = sum
	w.UnmarshalText(nil) // pointer receiver: may modify w
	w.Print()            // no result
	b.Add(b, b)          // big.Int is mutable
	defer w.Add(x)
}
