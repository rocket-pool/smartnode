// unitsresult reports discarded results of shared/units and decimal arithmetic,
// e.g. `total.Add(x)` where `total = total.Add(x)` was meant.
//
// Usage: go run ./shared/units/cmd/unitsresult ./...
package main

import "golang.org/x/tools/go/analysis/singlechecker"

func main() {
	singlechecker.Main(Analyzer)
}
