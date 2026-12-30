#!/usr/bin/env bash
# Compile the contracts and regenerate the Go bindings in contracts/bindings.
# Needs solc 0.8.39 (set SOLC to use a specific binary) and Go.
set -euo pipefail
cd "$(dirname "$0")/../contracts"
SOLC="${SOLC:-solc}"
"$SOLC" --version | grep -q '0\.8\.39' || { echo "solc 0.8.39 is required" >&2; exit 1; }
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT
"$SOLC" --base-path . --allow-paths . '@openzeppelin/contracts/=lib/openzeppelin/' \
  --optimize --optimize-runs 200 --evm-version cancun --metadata-hash none \
  --combined-json abi,bin src/*.sol dev/*.sol > "$out/combined.json"
cd ..
go run ./contracts/gen "$out/combined.json" contracts/bindings
