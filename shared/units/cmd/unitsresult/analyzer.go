package main

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const doc = `report discarded results of units and decimal arithmetic

The types in shared/units, and the shopspring decimal.Decimal they wrap, are
immutable values: x.Add(y) returns the sum and leaves x unchanged. Code ported
from *big.Int, where x.Add(x, y) modifies x in place, can silently drop the
result. This reports any call to a value-receiver method of those types whose
results are discarded. Assign the result instead, e.g. x = x.Add(y).`

// Packages whose types are immutable values.
var immutablePkgs = map[string]bool{
	"github.com/rocket-pool/smartnode/shared/units": true,
	"github.com/shopspring/decimal":                 true,
}

var Analyzer = &analysis.Analyzer{
	Name:     "unitsresult",
	Doc:      doc,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	insp.Preorder([]ast.Node{(*ast.ExprStmt)(nil)}, func(n ast.Node) {
		call, ok := ast.Unparen(n.(*ast.ExprStmt).X).(*ast.CallExpr)
		if !ok {
			return
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return
		}
		selection := pass.TypesInfo.Selections[sel]
		if selection == nil || selection.Kind() != types.MethodVal {
			return
		}
		fn, ok := selection.Obj().(*types.Func)
		if !ok || fn.Pkg() == nil || !immutablePkgs[fn.Pkg().Path()] {
			return
		}
		sig := fn.Signature()
		if sig.Results().Len() == 0 {
			return
		}
		// A pointer receiver may modify the value (e.g. UnmarshalText)
		if _, isPtr := sig.Recv().Type().(*types.Pointer); isPtr {
			return
		}
		recv := selection.Recv()
		if ptr, ok := recv.(*types.Pointer); ok {
			recv = ptr.Elem()
		}
		named, ok := types.Unalias(recv).(*types.Named)
		if !ok || named.Obj().Pkg() == nil || !immutablePkgs[named.Obj().Pkg().Path()] {
			return
		}
		pass.Reportf(call.Pos(), "result of %s.%s is discarded: %s is immutable, so assign the result (x = x.%s(...))",
			named.Obj().Name(), fn.Name(), named.Obj().Name(), fn.Name())
	})
	return nil, nil
}
