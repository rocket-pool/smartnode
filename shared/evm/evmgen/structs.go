package main

import (
	"cmp"
	"errors"
	"fmt"
	"go/format"
	"go/types"
	"maps"
	"math/big"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"golang.org/x/tools/go/packages"
)

const (
	// The struct tag that describes the call a field is read with
	tagKey = "evm"
	// The file that is generated in packages containing tagged structs
	structsFile = "evm_gen.go"
)

// generateStructs generates an AddCalls method for every struct with evm tags in a package
func (c *generator) generateStructs(packageDir string) ([]byte, error) {
	packageDir, err := filepath.Abs(packageDir)
	if err != nil {
		return nil, err
	}
	// The contract packages may not have been written yet
	overlay := make(map[string][]byte)
	for path, content := range c.files {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		overlay[absolute] = content
	}
	loaded, err := loadPackage(packageDir, overlay)
	if err != nil {
		return nil, err
	}

	// Go through the structs in the order they are declared
	scope := loaded.Types.Scope()
	var objects []types.Object
	for _, name := range scope.Names() {
		if object, ok := scope.Lookup(name).(*types.TypeName); ok && !object.IsAlias() {
			objects = append(objects, object)
		}
	}
	slices.SortFunc(objects, func(a, b types.Object) int {
		left, right := loaded.Fset.Position(a.Pos()), loaded.Fset.Position(b.Pos())
		return cmp.Or(cmp.Compare(left.Filename, right.Filename), cmp.Compare(left.Offset, right.Offset))
	})

	g := &structGenerator{pkg: loaded.Types, contracts: c.contracts, registryPath: c.registryPath, imports: make(map[string]string)}
	var errs []error
	for _, object := range objects {
		structType, ok := object.Type().Underlying().(*types.Struct)
		if !ok {
			continue
		}
		for _, err := range g.writeStruct(object, structType) {
			position := loaded.Fset.Position(err.field.Pos())
			errs = append(errs, fmt.Errorf("%s:%d: %s.%s: %w", filepath.Base(position.Filename), position.Line, object.Name(), err.field.Name(), err.err))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	if g.body.Len() == 0 {
		return nil, fmt.Errorf("%s has no structs with %s tags", packageDir, tagKey)
	}
	return g.render()
}

func loadPackage(dir string, overlay map[string][]byte) (*packages.Package, error) {
	// Ignore what was generated before, it may be out of date
	name, err := packageName(dir)
	if err != nil {
		return nil, err
	}
	overlay = maps.Clone(overlay)
	overlay[filepath.Join(dir, structsFile)] = []byte("package " + name + "\n")

	loaded, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
			packages.NeedExportFile | packages.NeedTypes | packages.NeedTypesSizes | packages.NeedSyntax | packages.NeedTypesInfo,
		Dir:     dir,
		Overlay: overlay,
	}, ".")
	if err != nil {
		return nil, err
	}
	if len(loaded) != 1 || loaded[0].Types == nil {
		return nil, fmt.Errorf("error loading the package in %s", dir)
	}
	for _, err := range loaded[0].Errors {
		// Other errors are expected, since functions can use the methods that are about to be generated.
		// If one of them affects a tagged field, that field's type is invalid.
		if err.Kind == packages.ParseError {
			return nil, err
		}
	}
	return loaded[0], nil
}

func packageName(dir string) (string, error) {
	loaded, err := packages.Load(&packages.Config{Mode: packages.NeedName, Dir: dir}, ".")
	if err != nil {
		return "", err
	}
	if len(loaded) != 1 || loaded[0].Name == "" {
		return "", fmt.Errorf("no package in %s", dir)
	}
	return loaded[0].Name, nil
}

type structGenerator struct {
	pkg          *types.Package
	contracts    map[string]*contractInfo
	registryPath string
	body         strings.Builder
	// Names of imported packages, by path
	imports map[string]string
}

type fieldError struct {
	field *types.Var
	err   error
}

// writeStruct writes the AddCalls method of a struct, if it has any tags
func (g *structGenerator) writeStruct(object types.Object, structType *types.Struct) []fieldError {
	var errs []fieldError
	var statements strings.Builder
	usesRegistry := false
	for i := range structType.NumFields() {
		field := structType.Field(i)
		text, ok := reflect.StructTag(structType.Tag(i)).Lookup(tagKey)
		if !ok {
			// Lookup also fails if the tags are malformed
			if strings.Contains(structType.Tag(i), tagKey+":") {
				errs = append(errs, fieldError{field, fmt.Errorf("malformed struct tags: %s", structType.Tag(i))})
			}
			continue
		}
		if field.Type() == types.Typ[types.Invalid] {
			errs = append(errs, fieldError{field, fmt.Errorf("the type of the field is undefined, or its package has errors")})
			continue
		}
		parsed, err := parseTag(text)
		if err != nil {
			errs = append(errs, fieldError{field, err})
			continue
		}
		call, err := g.call(structType, field, parsed)
		if err != nil {
			errs = append(errs, fieldError{field, err})
			continue
		}
		usesRegistry = usesRegistry || parsed.addressField == ""
		fmt.Fprintf(&statements, "\tevm.Add(batch, &d.%s, %s)\n", field.Name(), call)
	}
	if len(errs) > 0 || statements.Len() == 0 {
		return errs
	}
	if named, ok := object.Type().(*types.Named); ok && named.TypeParams().Len() > 0 {
		return []fieldError{{structType.Field(0), fmt.Errorf("structs with %s tags can't have type parameters", tagKey)}}
	}

	contracts := "contracts"
	if !usesRegistry {
		contracts = "_"
	}
	fmt.Fprintf(&g.body, "\n// AddCalls queues the calls that populate the tagged fields of %[1]s\nfunc (d *%[1]s) AddCalls(batch *%[2]sBatch, %[3]s *%[4]sContracts) {\n%[5]s}\n",
		object.Name(), g.importName(evmPackage, "evm"), contracts, g.importName(g.registryPath, registryPackage), statements.String())
	return nil
}

// call returns an expression for the call that a tag describes, converted to the type of the field
func (g *structGenerator) call(structType *types.Struct, field *types.Var, parsed tag) (string, error) {
	contract, ok := g.contracts[parsed.contract]
	if !ok {
		return "", fmt.Errorf("unknown contract %s", parsed.contract)
	}
	method, err := contract.method(parsed.method)
	if err != nil {
		return "", err
	}
	if !method.view {
		return "", fmt.Errorf("%s.%s isn't a view method", parsed.contract, parsed.method)
	}

	var receiver string
	if parsed.addressField == "" {
		receiver = "contracts." + abi.ToCamelCase(parsed.contract)
	} else {
		address, err := g.input(structType, field, parsed.addressField)
		if err != nil {
			return "", err
		}
		if g.typeName(address.Type()) != "common.Address" {
			return "", fmt.Errorf("%s is a %s, not a common.Address", address.Name(), g.typeName(address.Type()))
		}
		receiver = fmt.Sprintf("%sAt(d.%s)", g.importName(contract.importPath, contract.pkg), address.Name())
	}

	if len(parsed.args) != len(method.params) {
		return "", fmt.Errorf("%s.%s takes %d arguments, got %d", parsed.contract, parsed.method, len(method.params), len(parsed.args))
	}
	var args []string
	for i, arg := range parsed.args {
		expression, err := g.argument(structType, field, arg, method.params[i])
		if err != nil {
			return "", fmt.Errorf("argument %d of %s.%s: %w", i+1, parsed.contract, parsed.method, err)
		}
		args = append(args, expression)
	}

	expression := fmt.Sprintf("%s.%s(%s)", receiver, method.goName, strings.Join(args, ", "))
	converted, ok := g.convertResult(expression, method.result, field.Type(), contract)
	if !ok {
		return "", fmt.Errorf("%s.%s returns a %s, which can't be converted to %s", parsed.contract, parsed.method, method.result, g.typeName(field.Type()))
	}
	return converted, nil
}

// input finds a field that a tag refers to
func (g *structGenerator) input(structType *types.Struct, user *types.Var, name string) (*types.Var, error) {
	for i := range structType.NumFields() {
		field := structType.Field(i)
		if field.Name() != name {
			continue
		}
		if _, ok := reflect.StructTag(structType.Tag(i)).Lookup(tagKey); ok {
			return nil, fmt.Errorf("%s can't depend on %s, which is read in the same batch", user.Name(), name)
		}
		return field, nil
	}
	return nil, fmt.Errorf("the struct has no field %s", name)
}

// argument returns an expression for an argument, as the type of the parameter
func (g *structGenerator) argument(structType *types.Struct, user *types.Var, arg argument, param paramInfo) (string, error) {
	mismatch := fmt.Errorf("%s can't be used as a %s", arg.text, param.abiType.String())
	isInteger := param.abiType.T == abi.UintTy || param.abiType.T == abi.IntTy
	switch arg.kind {
	case stringArgument:
		if param.goType != "string" {
			return "", mismatch
		}
		return strconv.Quote(arg.text), nil

	case boolArgument:
		if param.goType != "bool" {
			return "", mismatch
		}
		return arg.text, nil

	case integerArgument:
		value, _ := new(big.Int).SetString(arg.text, 10)
		if !isInteger || !fits(value, param.abiType) {
			return "", mismatch
		}
		if param.goType != "*big.Int" && param.goType != "units.Wei" {
			return arg.text, nil
		}
		if !value.IsInt64() {
			return "", fmt.Errorf("%s is too large for a literal, use a field", arg.text)
		}
		expression := fmt.Sprintf("%sNewInt(%s)", g.importName("math/big", "big"), arg.text)
		if param.goType == "units.Wei" {
			expression = fmt.Sprintf("%sNewWei(%s)", g.importName(unitsPackage, "units"), expression)
		}
		return expression, nil
	}

	field, err := g.input(structType, user, arg.text)
	if err != nil {
		return "", err
	}
	expression := "d." + field.Name()
	fieldType := g.typeName(field.Type())
	mismatch = fmt.Errorf("%s is a %s, which can't be used as a %s", arg.text, fieldType, param.abiType.String())
	if fieldType == param.goType {
		return expression, nil
	}
	if isInteger {
		if param.goType == "units.Wei" && fieldType == "*big.Int" {
			return fmt.Sprintf("%sNewWei(%s)", g.importName(unitsPackage, "units"), expression), nil
		}
		if param.goType == "*big.Int" && fieldType == "units.Wei" {
			return expression + ".BigInt()", nil
		}
		bits, signed, ok := integerSize(field.Type())
		if !ok || fieldType == "time.Duration" || (signed && param.abiType.T == abi.UintTy) || (!signed && param.abiType.T == abi.IntTy && bits >= param.abiType.Size) || bits > param.abiType.Size {
			return "", mismatch
		}
		if param.goType == "*big.Int" {
			bigName := g.importName("math/big", "big")
			if signed {
				return fmt.Sprintf("%sNewInt(int64(%s))", bigName, expression), nil
			}
			return fmt.Sprintf("new(%sInt).SetUint64(uint64(%s))", bigName, expression), nil
		}
		if param.goType == "units.Wei" {
			return "", mismatch
		}
		return fmt.Sprintf("%s(%s)", param.goType, expression), nil
	}
	if underlying(field.Type()) == param.goType {
		return fmt.Sprintf("%s(%s)", param.goType, expression), nil
	}
	return "", mismatch
}

// convertResult wraps a call so that it returns the type of a field, if there is a sensible conversion
func (g *structGenerator) convertResult(call string, result string, fieldType types.Type, contract *contractInfo) (string, bool) {
	target := g.typeName(fieldType)
	if result == target {
		return call, true
	}
	// Structs that are returned by a contract are declared in its package
	if result == strings.TrimPrefix(target, contract.pkg+".") && target != result && namedIn(fieldType, contract.importPath) {
		return call, true
	}

	if result == "units.Wei" {
		if target == "units.Eth" {
			return fmt.Sprintf("evm.Map(%s, %sWei.ToEth)", call, g.importName(unitsPackage, "units")), true
		}
		call = fmt.Sprintf("evm.Map(%s, %sWei.BigInt)", call, g.importName(unitsPackage, "units"))
		result = "*big.Int"
		if target == result {
			return call, true
		}
	}

	bits, signed, isInteger := integerSize(fieldType)
	switch {
	case result == "*big.Int":
		switch {
		case target == "units.Wei":
			return fmt.Sprintf("evm.Map(%s, %sNewWei)", call, g.importName(unitsPackage, "units")), true
		case target == "units.Eth":
			unitsName := g.importName(unitsPackage, "units")
			return fmt.Sprintf("evm.Map(evm.Map(%s, %sNewWei), %sWei.ToEth)", call, unitsName, unitsName), true
		case target == "time.Time":
			return fmt.Sprintf("evm.TryMap(%s, evm.ToTime)", call), true
		case target == "time.Duration":
			return fmt.Sprintf("evm.TryMap(%s, evm.ToDuration)", call), true
		case isInteger && !signed:
			return fmt.Sprintf("evm.TryMap(%s, evm.ToUint[%s])", call, g.useType(fieldType)), true
		}

	case result == "[]byte":
		if array, ok := fieldType.Underlying().(*types.Array); ok && types.Identical(array.Elem(), types.Typ[types.Uint8]) {
			return fmt.Sprintf("evm.TryMap(%s, func(value []byte) (result %s, err error) {\nerr = evm.CopyBytes(result[:], value)\nreturn result, err\n})", call, g.useType(fieldType)), true
		}

	case isInteger && target != "time.Duration":
		resultBits, resultSigned, ok := integerSizeByName(result)
		if ok && resultSigned == signed && resultBits <= bits {
			return g.castResult(call, result, fieldType), true
		}
	}
	// Other types with the same representation, like a [32]byte to a common.Hash
	if underlying(fieldType) == result && !isInteger {
		return g.castResult(call, result, fieldType), true
	}
	return "", false
}

func (g *structGenerator) castResult(call string, result string, fieldType types.Type) string {
	name := g.useType(fieldType)
	return fmt.Sprintf("evm.Map(%s, func(value %s) %s { return %s(value) })", call, result, name, name)
}

// typeName returns the name of a type the way the generated bindings refer to it.
// Packages with the same name are told apart by adding the path to the ones that the bindings don't use.
func (g *structGenerator) typeName(t types.Type) string {
	return types.TypeString(types.Unalias(t), func(pkg *types.Package) string {
		switch pkg.Path() {
		case g.pkg.Path():
			return ""
		case commonPackage, unitsPackage, "time", "math/big":
			return pkg.Name()
		}
		for _, contract := range g.contracts {
			if contract.importPath == pkg.Path() {
				return pkg.Name()
			}
		}
		return pkg.Path()
	})
}

// useType returns the name of a type for use in the generated code, and imports its package
func (g *structGenerator) useType(t types.Type) string {
	return types.TypeString(types.Unalias(t), func(pkg *types.Package) string {
		if pkg.Path() == g.pkg.Path() {
			return ""
		}
		return strings.TrimSuffix(g.importName(pkg.Path(), pkg.Name()), ".")
	})
}

// importName imports a package, and returns its name followed by a period
func (g *structGenerator) importName(importPath string, name string) string {
	if existing, ok := g.imports[importPath]; ok {
		return existing + "."
	}
	unique := name
	for i := 2; slices.Contains(slices.Collect(maps.Values(g.imports)), unique) || unique == "contracts" || unique == "batch"; i++ {
		unique = name + strconv.Itoa(i)
	}
	g.imports[importPath] = unique
	return unique + "."
}

func (g *structGenerator) render() ([]byte, error) {
	var groups [3][]string
	for importPath, name := range g.imports {
		line := strconv.Quote(importPath)
		if path.Base(importPath) != name {
			line = name + " " + line
		}
		switch {
		case !strings.Contains(importPath, "."):
			groups[0] = append(groups[0], line)
		case strings.HasPrefix(importPath, modulePath+"/"):
			groups[2] = append(groups[2], line)
		default:
			groups[1] = append(groups[1], line)
		}
	}
	var blocks []string
	for _, group := range groups {
		if len(group) > 0 {
			slices.SortFunc(group, func(a, b string) int { return cmp.Compare(a[strings.Index(a, `"`):], b[strings.Index(b, `"`):]) })
			blocks = append(blocks, strings.Join(group, "\n"))
		}
	}
	return format.Source([]byte(generatedHeader + "package " + g.pkg.Name() + "\n\nimport (\n" + strings.Join(blocks, "\n\n") + "\n)\n" + g.body.String()))
}

func namedIn(t types.Type, importPath string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == importPath
}

func underlying(t types.Type) string {
	return types.TypeString(t.Underlying(), nil)
}

func fits(value *big.Int, t abi.Type) bool {
	if t.T == abi.UintTy {
		return value.Sign() >= 0 && value.BitLen() <= t.Size
	}
	limit := new(big.Int).Lsh(big.NewInt(1), uint(t.Size-1))
	return value.Cmp(limit) < 0 && value.Cmp(new(big.Int).Neg(limit)) >= 0
}

func integerSize(t types.Type) (bits int, signed bool, ok bool) {
	basic, isBasic := t.Underlying().(*types.Basic)
	if !isBasic {
		return 0, false, false
	}
	return integerSizeByName(basic.Name())
}

// integerSizeByName returns the size of fixed size integers. int and uint depend on the platform, so they aren't supported.
func integerSizeByName(name string) (bits int, signed bool, ok bool) {
	switch name {
	case "uint8", "byte":
		return 8, false, true
	case "uint16":
		return 16, false, true
	case "uint32":
		return 32, false, true
	case "uint64":
		return 64, false, true
	case "int8":
		return 8, true, true
	case "int16":
		return 16, true, true
	case "int32", "rune":
		return 32, true, true
	case "int64":
		return 64, true, true
	}
	return 0, false, false
}
