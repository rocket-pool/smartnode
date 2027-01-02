package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const structsDirective = "//go:generate go run github.com/rocket-pool/smartnode/shared/evm/evmgen -structs ."

var evmTag = regexp.MustCompile("`[^`\n]*\\b" + tagKey + `:"\w+[.@]`)

// The generated files must match the ABIs, bindings.yml and struct tags
func TestGeneratedFilesAreCurrent(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	out := filepath.Join(root, "bindingsgen")
	g, err := newGenerator(".", out)
	if err != nil {
		t.Fatal(err)
	}
	checkFiles(t, g.files)
	checkStale(t, out, g.files)

	packages := 0
	for _, source := range []string{"addons", "bindings", "rocketpool", "rocketpool-cli", "shared", "treegen"} {
		err := filepath.WalkDir(filepath.Join(root, source), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.IsDir() {
				return err
			}
			if entry.Name() == "testdata" || path == filepath.Join(root, "shared", "evm") {
				return filepath.SkipDir
			}
			tagged, directives, err := findStructs(path)
			if err != nil {
				return err
			}
			if tagged && directives != 1 {
				t.Errorf("%s has structs with evm tags, so one of its files needs this line:\n%s", path, structsDirective)
			}
			if directives == 0 {
				return nil
			}
			packages++
			t.Run(filepath.ToSlash(strings.TrimPrefix(path, root+string(filepath.Separator))), func(t *testing.T) {
				t.Parallel()
				checkStructs(t, g, path)
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if packages == 0 {
		t.Error("found no packages with structs")
	}
}

// This shows how changes to the generator affect its output: review the diff after running go generate in
// testdata/example/structs
func TestExampleFilesAreCurrent(t *testing.T) {
	g, err := newGenerator(exampleDir, exampleDir)
	if err != nil {
		t.Fatal(err)
	}
	checkFiles(t, g.files)
	checkStructs(t, g, filepath.Join(exampleDir, "structs"))
}

// findStructs returns whether the source files in a directory have evm tags, and how many directives to generate code for them
func findStructs(dir string) (tagged bool, directives int, err error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return false, 0, err
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return false, 0, err
		}
		tagged = tagged || evmTag.Match(content)
		directives += strings.Count("\n"+string(content), "\n"+structsDirective+"\n")
	}
	return tagged, directives, nil
}

func checkStructs(t *testing.T, g *generator, dir string) {
	t.Helper()
	content, err := g.generateStructs(dir)
	if err != nil {
		t.Fatal(err)
	}
	checkFiles(t, map[string][]byte{filepath.Join(dir, structsFile): content})
}

func checkFiles(t *testing.T, files map[string][]byte) {
	t.Helper()
	for path, want := range files {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Error(err)
		} else if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date, run make bindings", path)
		}
	}
}

// Files of contracts whose ABI was removed have to be deleted by hand
func checkStale(t *testing.T, out string, files map[string][]byte) {
	t.Helper()
	err := filepath.WalkDir(out, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && files[path] == nil {
			t.Errorf("%s isn't generated anymore, delete it", path)
		}
		return err
	})
	if err != nil {
		t.Error(err)
	}
}

func TestRefreshABIs(t *testing.T) {
	artifacts, dir := t.TempDir(), t.TempDir()
	const view = `{"name":"get","type":"function","stateMutability":"view","inputs":[],"outputs":[{"type":"uint256"}]}`
	for path, content := range map[string]string{
		"node/RocketNode.sol/RocketNode.json":     `{"abi":[` + view + `],"bytecode":"0x6000"}`,
		"node/RocketNode.sol/RocketNode.dbg.json": `{}`,
		"RocketBase.sol/RocketBase.json":          `{"abi":[` + view + `],"bytecode":"0x"}`,
		"SafeMath.sol/SafeMath.json":              `{"abi":[],"bytecode":"0x6000"}`,
		"helper/Mock.sol/Mock.json":               `{"abi":[` + view + `],"bytecode":"0x6000"}`,
	} {
		if err := writeFile(filepath.Join(artifacts, path), []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	// Isn't in the artifacts
	if err := writeFile(abiPath(dir, "oldToken"), []byte("[]")); err != nil {
		t.Fatal(err)
	}
	if err := refreshABIs(dir, artifacts); err != nil {
		t.Fatal(err)
	}
	abis, err := filepath.Glob(abiPath(dir, "*"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{abiPath(dir, "oldToken"), abiPath(dir, "rocketNode")}; !slices.Equal(abis, want) {
		t.Errorf("got %v, want %v", abis, want)
	}
}

const testABI = `[
	{"name":"get","type":"function","stateMutability":"view","inputs":[{"name":"_id","type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"flag","type":"function","stateMutability":"view","inputs":[],"outputs":[{"type":"bool"}]},
	{"name":"set","type":"function","stateMutability":"nonpayable","inputs":[{"name":"_a","type":"uint256"}],"outputs":[]},
	{"name":"set","type":"function","stateMutability":"nonpayable","inputs":[{"name":"_a","type":"address"}],"outputs":[]}
]`

func TestConfigErrors(t *testing.T) {
	names := map[string]string{"set(uint256)": "SetAmount", "set(address)": "SetAddress"}
	tests := map[string]struct {
		contract Contract
		want     string
	}{
		"valid":               {Contract{Names: names, Types: map[string]map[string]string{"get": {"return": "wei"}, "set(uint256)": {"a": "wei"}}}, ""},
		"unnamed overload":    {Contract{}, "needs an entry in names"},
		"unknown name":        {Contract{Names: map[string]string{"set(uint256)": "A", "set(address)": "B", "nope()": "C"}}, "unknown methods"},
		"unknown method":      {Contract{Names: names, Types: map[string]map[string]string{"nope": {"return": "wei"}}}, "unknown methods"},
		"unknown parameter":   {Contract{Names: names, Types: map[string]map[string]string{"get": {"nope": "wei"}}}, "unknown values"},
		"unknown type":        {Contract{Names: names, Types: map[string]map[string]string{"get": {"return": "furlongs"}}}, "unknown type"},
		"wei must be uint256": {Contract{Names: names, Types: map[string]map[string]string{"flag": {"return": "wei"}}}, "can't be converted"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, _, _, err := generateContract("testContract", "testcontract", test.contract, []byte(testABI))
			if test.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want an error containing %q", err, test.want)
			}
		})
	}
}

func TestKeywordParameters(t *testing.T) {
	const keywordABI = `[{"name":"set","type":"function","stateMutability":"nonpayable","inputs":[{"name":"_type","type":"string"},{"name":"_id","type":"uint256"}],"outputs":[]}]`
	_, calls, _, err := generateContract("testContract", "testcontract", Contract{}, []byte(keywordABI))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(calls), "Set(typeArg string, id *big.Int) evm.Tx") {
		t.Errorf("unexpected parameters:\n%s", calls)
	}
}
