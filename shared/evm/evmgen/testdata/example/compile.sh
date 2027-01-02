#!/bin/sh
# Compiles Example.sol and regenerates the example bindings. Requires solc 0.8.18, set SOLC if it isn't in the path.
set -e
cd "$(dirname "$0")"
"${SOLC:-solc}" --optimize --combined-json abi,bin Example.sol | python3 -c '
import json, sys
for name, contract in json.load(sys.stdin)["contracts"].items():
    with open("artifacts/" + name.split(":")[1] + ".json", "w") as f:
        json.dump({"abi": contract["abi"], "bytecode": "0x" + contract["bin"]}, f, indent=2)
        f.write("\n")
'
go run ../.. -dir . -out . -artifacts artifacts
go generate ./structs
