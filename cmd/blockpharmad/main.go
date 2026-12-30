// Command blockpharmad runs a BlockPharmaceutical chain node.
package main

import (
	"fmt"
	"os"

	svrcmd "github.com/cosmos/cosmos-sdk/server/cmd"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"blockpharma/app"
	"blockpharma/cmd/blockpharmad/cmd"
)

func main() {
	app.SetBech32Prefixes(sdk.GetConfig())
	root := cmd.NewRootCmd()
	if err := svrcmd.Execute(root, "BLOCKPHARMAD", app.DefaultNodeHome()); err != nil {
		fmt.Fprintln(root.ErrOrStderr(), err)
		os.Exit(1)
	}
}
