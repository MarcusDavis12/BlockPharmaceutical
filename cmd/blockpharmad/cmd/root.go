// Package cmd holds the node's commands.
package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/ethereum/go-ethereum/common"
	"github.com/spf13/cast"
	"github.com/spf13/cobra"

	"cosmossdk.io/log/v2"
	confixcmd "cosmossdk.io/tools/confix/cmd"

	cmtcfg "github.com/cometbft/cometbft/config"
	cmtcli "github.com/cometbft/cometbft/libs/cli"
	dbm "github.com/cosmos/cosmos-db"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	clientcfg "github.com/cosmos/cosmos-sdk/client/config"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/pruning"
	"github.com/cosmos/cosmos-sdk/client/rpc"
	"github.com/cosmos/cosmos-sdk/client/snapshot"
	sdkserver "github.com/cosmos/cosmos-sdk/server"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	authcmd "github.com/cosmos/cosmos-sdk/x/auth/client/cli"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/genutil"
	genutilcli "github.com/cosmos/cosmos-sdk/x/genutil/client/cli"
	genutiltypes "github.com/cosmos/cosmos-sdk/x/genutil/types"

	evmclient "github.com/cosmos/evm/client"
	"github.com/cosmos/evm/crypto/hd"
	evmserver "github.com/cosmos/evm/server"
	srvflags "github.com/cosmos/evm/server/flags"

	"blockpharma/app"
)

// NewRootCmd builds the node's root command.
func NewRootCmd() *cobra.Command {
	temp := app.New(log.NewNopLogger(), dbm.NewMemDB(), true, simtestutil.EmptyAppOptions{})
	clientCtx := client.Context{}.
		WithCodec(temp.AppCodec()).
		WithInterfaceRegistry(temp.InterfaceRegistry()).
		WithTxConfig(temp.TxConfig()).
		WithLegacyAmino(temp.LegacyAmino()).
		WithInput(os.Stdin).
		WithAccountRetriever(authtypes.AccountRetriever{}).
		WithBroadcastMode(flags.FlagBroadcastMode).
		WithHomeDir(app.DefaultNodeHome()).
		WithViper("").
		WithKeyringOptions(hd.EthSecp256k1Option()).
		WithLedgerHasProtobuf(true)

	root := &cobra.Command{
		Use:           app.Name,
		Short:         "BlockPharmaceutical chain node",
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SetOut(cmd.OutOrStdout())
			cmd.SetErr(cmd.ErrOrStderr())
			ctx, err := client.ReadPersistentCommandFlags(clientCtx.WithCmdContext(cmd.Context()), cmd.Flags())
			if err != nil {
				return err
			}
			if ctx, err = clientcfg.ReadFromClientConfig(ctx); err != nil {
				return err
			}
			if err := client.SetCmdClientContextHandler(ctx, cmd); err != nil {
				return err
			}
			return sdkserver.InterceptConfigsPreRunHandler(cmd, app.ServerConfigTemplate, app.DefaultServerConfig(), cometConfig())
		},
	}

	home := app.DefaultNodeHome()
	creator := func(l log.Logger, d dbm.DB, o servertypes.AppOptions) servertypes.Application { return newApp(l, d, o) }
	genesis := genutilcli.Commands(temp.TxConfig(), temp.BasicModuleManager, home)
	genesis.AddCommand(allowDeployerCmd(home))
	root.AddCommand(
		initCmd(temp, home),
		genesis,
		localnetCmd(temp),
		cmtcli.NewCompletionCmd(root, true),
		confixcmd.ConfigCommand(),
		pruning.Cmd(creator, home),
		snapshot.Cmd(creator),
		evmclient.KeyCommands(home, true),
		sdkserver.StatusCommand(),
		queryCmd(),
		txCmd(),
	)
	evmserver.AddCommands(root, evmserver.NewDefaultStartOptions(newApp, home), export, func(*cobra.Command) {})
	if _, err := srvflags.AddTxFlags(root); err != nil {
		panic(err)
	}

	opts := temp.AutoCliOpts()
	if ctx, err := clientcfg.ReadFromClientConfig(clientCtx); err == nil {
		clientCtx = ctx
	}
	opts.ClientCtx = clientCtx
	if err := opts.EnhanceRootCommand(root); err != nil {
		panic(err)
	}
	return root
}

// cometConfig routes gossip through the application mempool, which the EVM
// transaction pool requires.
func cometConfig() *cmtcfg.Config {
	cfg := cmtcfg.DefaultConfig()
	cfg.Mempool.Type = cmtcfg.MempoolTypeApp
	return cfg
}

// initCmd wraps the SDK command to write this chain's genesis defaults.
func initCmd(temp *app.App, home string) *cobra.Command {
	cmd := genutilcli.InitCmd(temp.BasicModuleManager, home)
	inner := cmd.RunE
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if err := inner(cmd, args); err != nil {
			return err
		}
		return editGenesis(sdkserver.GetServerContextFromCmd(cmd).Config.GenesisFile(), func(gs app.GenesisState) error {
			app.CustomizeGenesis(temp.AppCodec(), gs)
			return nil
		})
	}
	return cmd
}

func allowDeployerCmd(home string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "allow-deployer [0x address]",
		Short: "Allow an address to deploy contracts (deployment is closed by default)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !common.IsHexAddress(args[0]) {
				return errors.New("expected a 0x address")
			}
			return editGenesis(sdkserver.GetServerContextFromCmd(cmd).Config.GenesisFile(), func(gs app.GenesisState) error {
				return app.AllowDeployer(client.GetClientContextFromCmd(cmd).Codec, gs, common.HexToAddress(args[0]))
			})
		},
	}
	cmd.Flags().String(flags.FlagHome, home, "node home directory")
	return cmd
}

func editGenesis(file string, edit func(app.GenesisState) error) error {
	doc, err := genutiltypes.AppGenesisFromFile(file)
	if err != nil {
		return err
	}
	if err := doc.ValidateAndComplete(); err != nil {
		return err
	}
	var gs app.GenesisState
	if err := json.Unmarshal(doc.AppState, &gs); err != nil {
		return err
	}
	if err := edit(gs); err != nil {
		return err
	}
	if doc.AppState, err = json.MarshalIndent(gs, "", "  "); err != nil {
		return err
	}
	doc.Consensus.Params.Block.MaxGas = app.BlockMaxGas
	return genutil.ExportGenesisFile(doc, file)
}

func queryCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "query", Aliases: []string{"q"}, Short: "Query the chain", RunE: client.ValidateCmd}
	cmd.AddCommand(
		rpc.QueryEventForTxCmd(), rpc.ValidatorCommand(), authcmd.QueryTxsByEventsCmd(),
		authcmd.QueryTxCmd(), sdkserver.QueryBlockCmd(), sdkserver.QueryBlockResultsCmd(),
	)
	cmd.PersistentFlags().String(flags.FlagChainID, "", "network chain ID")
	return cmd
}

func txCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "tx", Short: "Send Cosmos transactions", RunE: client.ValidateCmd}
	cmd.AddCommand(
		authcmd.GetSignCommand(), authcmd.GetMultiSignCommand(), authcmd.GetValidateSignaturesCommand(),
		authcmd.GetBroadcastCommand(), authcmd.GetEncodeCommand(), authcmd.GetDecodeCommand(), authcmd.GetSimulateCmd(),
	)
	cmd.PersistentFlags().String(flags.FlagChainID, "", "network chain ID")
	return cmd
}

func newApp(logger log.Logger, db dbm.DB, opts servertypes.AppOptions) evmserver.Application {
	chainID, err := chainID(opts)
	if err != nil {
		panic(err)
	}
	if cast.ToUint64(opts.Get(srvflags.EVMChainID)) == 0 {
		panic("evm.evm-chain-id is not set in app.toml")
	}
	return app.New(logger, db, true, opts, append(sdkserver.DefaultBaseappOptions(opts), baseapp.SetChainID(chainID))...)
}

func export(
	logger log.Logger, db dbm.DB, height int64, forZeroHeight bool,
	jailAllowed []string, opts servertypes.AppOptions, modules []string,
) (servertypes.ExportedApp, error) {
	chainID, err := chainID(opts)
	if err != nil {
		return servertypes.ExportedApp{}, err
	}
	a := app.New(logger, db, height == -1, opts, baseapp.SetChainID(chainID))
	if height != -1 {
		if err := a.LoadHeight(height); err != nil {
			return servertypes.ExportedApp{}, err
		}
	}
	return a.ExportAppStateAndValidators(forZeroHeight, jailAllowed, modules)
}

func chainID(opts servertypes.AppOptions) (string, error) {
	if id := cast.ToString(opts.Get(flags.FlagChainID)); id != "" {
		return id, nil
	}
	doc, err := genutiltypes.AppGenesisFromFile(filepath.Join(cast.ToString(opts.Get(flags.FlagHome)), "config", "genesis.json"))
	if err != nil {
		return "", err
	}
	return doc.ChainID, nil
}
