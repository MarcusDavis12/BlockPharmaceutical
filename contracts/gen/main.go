// Command gen turns solc's combined JSON into Go bindings.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/abigen"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: gen <combined.json> <output dir>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(in, outDir string) error {
	raw, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	var combined struct {
		Contracts map[string]struct {
			ABI json.RawMessage `json:"abi"`
			Bin string          `json:"bin"`
		} `json:"contracts"`
	}
	if err := json.Unmarshal(raw, &combined); err != nil {
		return err
	}
	var paths []string
	for path := range combined.Contracts {
		if strings.HasPrefix(path, "src/") || strings.HasPrefix(path, "dev/") || strings.HasSuffix(path, ":IERC20Metadata") {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	var names, abis, bins []string
	for _, path := range paths {
		c := combined.Contracts[path]
		names = append(names, path[strings.LastIndex(path, ":")+1:])
		abis = append(abis, string(c.ABI))
		bins = append(bins, c.Bin)
	}
	code, err := abigen.Bind(names, abis, bins, make([]map[string]string, len(names)), "bindings", nil, nil)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, "bindings.go"), []byte(code), 0o644)
}
