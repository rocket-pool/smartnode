package main

import (
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var exampleDir = filepath.Join("testdata", "example")

func TestParseTag(t *testing.T) {
	tests := map[string]tag{
		"a.b()":                          {contract: "a", method: "b"},
		"a@F.b( )":                       {contract: "a", addressField: "F", method: "b"},
		"a.b(F, 1,-2 , true, false)":     {contract: "a", method: "b", args: []argument{{fieldArgument, "F"}, {integerArgument, "1"}, {integerArgument, "-2"}, {boolArgument, "true"}, {boolArgument, "false"}}},
		"a.b('x, (y)', '', 'true', 'F')": {contract: "a", method: "b", args: []argument{{stringArgument, "x, (y)"}, {stringArgument, ""}, {stringArgument, "true"}, {stringArgument, "F"}}},
	}
	for text, want := range tests {
		got, err := parseTag(text)
		if err != nil {
			t.Errorf("%s: %v", text, err)
		} else if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", text, got, want)
		}
	}
	for _, text := range []string{"", "a", "a.b", "a.b(", "b()", "a@.b()", "a.b(,)", "a.b(1,)", "a.b('x)", "a.b('x' y)", "a.b(1.5)", "a.b(F.G)", "a.b(c())", "a.b() "} {
		if got, err := parseTag(text); err == nil {
			t.Errorf("%q: got %+v, want an error", text, got)
		}
	}
}

// Every line with a want comment must be reported, and no others
const invalidStructs = `package structs

import (
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/shared/units"
)

type Invalid struct {
	Amount   units.Wei
	Number   uint64
	Negative int64
	Platform int
	Wait     time.Duration
	Text     string
	Address  common.Address
	Read     uint64 ~evm:"exampleValues.getNumber()"~

	Syntax           uint64         ~evm:"exampleValues.getNumber"~                // want "invalid evm tag"
	Malformed        uint64         ~evm:exampleValues.getNumber()~                // want "malformed struct tags"
	Contract         uint64         ~evm:"nope.getNumber()"~                       // want "unknown contract nope"
	Method           uint64         ~evm:"exampleValues.nope()"~                   // want "has no method nope"
	Transaction      uint64         ~evm:"exampleValues.setNumber(1)"~             // want "isn't a view method"
	Overload         uint64         ~evm:"exampleValues.pick(1)"~                  // want "is overloaded, use one of PickAddress, PickNumber"
	InstanceField    uint64         ~evm:"exampleItem@Nope.getID()"~               // want "the struct has no field Nope"
	InstanceType     uint64         ~evm:"exampleItem@Number.getID()"~             // want "Number is a uint64, not a common.Address"
	TooFew           uint64         ~evm:"exampleValues.echoNumber()"~             // want "takes 1 arguments, got 0"
	TooMany          uint64         ~evm:"exampleValues.getNumber(1)"~             // want "takes 0 arguments, got 1"
	UnknownField     uint64         ~evm:"exampleValues.echoNumber(Nope)"~         // want "argument 1 of exampleValues.echoNumber: the struct has no field Nope"
	Dependent        uint64         ~evm:"exampleValues.echoNumber(Read)"~         // want "Dependent can't depend on Read, which is read in the same batch"
	Itself           uint64         ~evm:"exampleValues.echoNumber(Itself)"~       // want "Itself can't depend on Itself"
	FieldType        uint64         ~evm:"exampleValues.echoNumber(Text)"~         // want "Text is a string, which can't be used as a uint256"
	NegativeField    uint64         ~evm:"exampleValues.echoNumber(Negative)"~     // want "Negative is a int64, which can't be used as a uint256"
	PlatformField    uint64         ~evm:"exampleValues.echoNumber(Platform)"~     // want "Platform is a int, which can't be used as a uint256"
	DurationField    *big.Int       ~evm:"exampleValues.echoSigned(Wait)"~         // want "Wait is a time.Duration, which can't be used as a int256"
	NarrowField      uint32         ~evm:"exampleValues.echoSmall(Number)"~        // want "Number is a uint64, which can't be used as a uint32"
	WeiToSmall       uint32         ~evm:"exampleValues.echoSmall(Amount)"~        // want "Amount is a units.Wei, which can't be used as a uint32"
	SecondArgument   uint64         ~evm:"exampleValues.add(1, Text)"~             // want "argument 2 of exampleValues.add"
	LiteralType      uint64         ~evm:"exampleValues.echoNumber('1')"~          // want "1 can't be used as a uint256"
	LiteralBool      bool           ~evm:"exampleValues.echoFlag(1)"~              // want "1 can't be used as a bool"
	LiteralNegative  uint64         ~evm:"exampleValues.echoNumber(-1)"~           // want "-1 can't be used as a uint256"
	LiteralRange     uint32         ~evm:"exampleValues.echoSmall(4294967296)"~    // want "4294967296 can't be used as a uint32"
	LiteralLarge     *big.Int       ~evm:"exampleValues.echoNumber(99999999999999999999)"~ // want "too large for a literal"
	ResultType       string         ~evm:"exampleValues.getNumber()"~              // want "returns a *big.Int, which can't be converted to string"
	ResultSigned     int64          ~evm:"exampleValues.getNumber()"~              // want "can't be converted to int64"
	ResultPlatform   uint           ~evm:"exampleValues.getNumber()"~              // want "can't be converted to uint"
	ResultFloat      float64        ~evm:"exampleValues.getNumber()"~              // want "can't be converted to float64"
	ResultNarrow     uint16         ~evm:"exampleValues.getSmall()"~               // want "returns a uint32, which can't be converted to uint16"
	ResultSmallTime  time.Time      ~evm:"exampleValues.getSmall()"~               // want "returns a uint32, which can't be converted to time.Time"
	ResultBytes      string         ~evm:"exampleValues.getData()"~                // want "returns a []byte, which can't be converted to string"
	ResultHashLength [20]byte       ~evm:"exampleValues.getHash()"~                // want "returns a [32]byte"
	ResultHash       common.Address ~evm:"exampleValues.getHash()"~                // want "returns a [32]byte, which can't be converted to common.Address"
	ResultStruct     Item           ~evm:"exampleValues.getPoint()"~               // want "returns a ExampleValuesPoint, which can't be converted to Item"
	Undefined        Nope           ~evm:"exampleValues.getNumber()"~              // want "the type of the field is undefined"
}

type Generic[T any] struct { // the error is for its first field
	Value uint64 ~evm:"exampleValues.getNumber()"~ // want "can't have type parameters"
}
`

func TestInvalidStructs(t *testing.T) {
	source := strings.ReplaceAll(invalidStructs, "~", "`")
	dir, err := filepath.Abs(filepath.Join(exampleDir, "structs"))
	if err != nil {
		t.Fatal(err)
	}
	g, err := newGenerator(exampleDir, exampleDir)
	if err != nil {
		t.Fatal(err)
	}
	g.files[filepath.Join(dir, "invalid.go")] = []byte(source)
	_, err = g.generateStructs(dir)
	if err == nil {
		t.Fatal("expected errors")
	}

	reported := make(map[string]string)
	for _, line := range strings.Split(err.Error(), "\n") {
		location, message, _ := strings.Cut(line, ": ")
		if _, duplicate := reported[location]; duplicate {
			t.Errorf("more than one error for %s", location)
		}
		reported[location] = message
	}
	want := regexp.MustCompile(`// want "(.*)"$`)
	for i, line := range strings.Split(source, "\n") {
		location := fmt.Sprintf("invalid.go:%d", i+1)
		message, ok := reported[location]
		delete(reported, location)
		match := want.FindStringSubmatch(line)
		switch {
		case match == nil && ok:
			t.Errorf("unexpected error for %s: %s", line, message)
		case match != nil && !strings.Contains(message, match[1]):
			t.Errorf("got %q for %s", message, line)
		}
	}
	for location, message := range reported {
		t.Errorf("unexpected error in %s: %s", location, message)
	}
}

func TestPackageErrors(t *testing.T) {
	g, err := newGenerator(exampleDir, exampleDir)
	if err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct{ dir, want string }{
		"no tags":         {"network", "has no structs with evm tags"},
		"no such package": {"abi", "abi"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := g.generateStructs(filepath.Join(exampleDir, test.dir)); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got %v, want an error containing %q", err, test.want)
			}
		})
	}
}

func TestGeneratorErrors(t *testing.T) {
	const registry = `[{"name":"getAddress","type":"function","stateMutability":"view","inputs":[{"name":"_key","type":"bytes32"}],"outputs":[{"type":"address"}]}]`
	for name, test := range map[string]struct {
		abis   map[string]string
		config string
		want   string
	}{
		"valid":           {map[string]string{"storage": registry, "values": testABI}, "values: {names: {set(uint256): SetAmount, set(address): SetAddress}}", ""},
		"no registry":     {map[string]string{}, "", "found 0"},
		"two registries":  {map[string]string{"storage": registry, "other": registry}, "", "found 2: [other storage]"},
		"no ABI":          {map[string]string{"storage": registry}, "nope: {}", "nope, which has no ABI"},
		"unknown setting": {map[string]string{"storage": registry}, "storage: {artifact: a.json}", "artifact"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for contract, content := range test.abis {
				if err := writeFile(abiPath(dir, contract), []byte(content)); err != nil {
					t.Fatal(err)
				}
			}
			if err := writeFile(filepath.Join(dir, "bindings.yml"), []byte(test.config)); err != nil {
				t.Fatal(err)
			}
			_, err := newGenerator(dir, exampleDir)
			if test.want == "" {
				if err != nil {
					t.Error(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got %v, want an error containing %q", err, test.want)
			}
		})
	}
}
