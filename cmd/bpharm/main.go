// Command bpharm is the member client for the BlockPharmaceutical contracts.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"blockpharma/client"
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", client.Explain(err))
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	s := &session{}
	root := &cobra.Command{
		Use:           "bpharm",
		Short:         "Work with the BlockPharmaceutical supply chain contracts",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	f := root.PersistentFlags()
	f.StringVar(&s.rpcURL, "rpc", env("BPHARM_RPC", "http://127.0.0.1:8545"), "node JSON-RPC URL (BPHARM_RPC)")
	f.StringVar(&s.deployment, "deployment", env("BPHARM_DEPLOYMENT", "deployment.json"), "contract addresses file (BPHARM_DEPLOYMENT)")
	f.StringVar(&s.keyFile, "key", env("BPHARM_KEY", ""), "encrypted key file of the signer (BPHARM_KEY)")
	f.StringVar(&s.passwordFile, "password-file", env("BPHARM_PASSWORD_FILE", ""), "file holding the key password; prompts if unset (BPHARM_PASSWORD_FILE)")
	root.AddCommand(keyCmd(s), configCmd(), deployCmd(s), govCmd(s), fundCmd(s), orgCmd(s), workerCmd(s),
		bondCmd(s), unitCmd(s), rxCmd(s), retirementCmd(s), reportCmd(s))
	return root
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
