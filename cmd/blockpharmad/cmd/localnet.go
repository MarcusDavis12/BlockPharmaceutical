package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/spf13/cobra"

	"cosmossdk.io/math"

	cmtcfg "github.com/cometbft/cometbft/config"
	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/crypto/keyring"
	srvconfig "github.com/cosmos/cosmos-sdk/server/config"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/cosmos-sdk/x/genutil"
	genutiltypes "github.com/cosmos/cosmos-sdk/x/genutil/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	"github.com/cosmos/evm/crypto/hd"
	evmkeyring "github.com/cosmos/evm/crypto/keyring"

	"blockpharma/app"
)

// Ports per localnet node, all on 127.0.0.1.
const (
	portP2P = iota
	portRPC
	portJSONRPC
	portWS
	portGRPC
	portsPerNode = 10
)

func localnetCmd(temp *app.App) *cobra.Command {
	var (
		out, chain, operator string
		validators, basePort int
		blockTime            time.Duration
	)
	cmd := &cobra.Command{
		Use:   "localnet-init",
		Short: "Write config for a multi-validator network on this machine (development only)",
		Long: `Creates one home directory per validator, listening on 127.0.0.1 only.
Validator keys are stored unencrypted, so never reuse them on a real network.
Node i uses ports base+10*i: +0 P2P, +1 CometBFT RPC, +2 JSON-RPC, +3 WebSocket, +4 gRPC.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if validators < 1 || validators > 20 {
				return errors.New("--validators must be between 1 and 20")
			}
			if basePort < 1024 || basePort+validators*portsPerNode > 65535 {
				return errors.New("--base-port is out of range")
			}
			if !common.IsHexAddress(operator) {
				return errors.New("--operator must be a 0x address")
			}
			if entries, err := os.ReadDir(out); err == nil && len(entries) > 0 {
				return fmt.Errorf("%s is not empty", out)
			}
			return writeLocalnet(cmd, temp, localnet{
				dir: out, chainID: chain, operator: common.HexToAddress(operator),
				n: validators, basePort: basePort, blockTime: blockTime,
			})
		},
	}
	cmd.Flags().StringVar(&out, "output", ".localnet", "directory to create")
	cmd.Flags().StringVar(&chain, "chain-id", "blockpharma-local-1", "CometBFT chain ID")
	cmd.Flags().StringVar(&operator, "operator", "", "0x address to fund and allow to deploy contracts")
	cmd.Flags().IntVar(&validators, "validators", 4, "number of validators")
	cmd.Flags().IntVar(&basePort, "base-port", 27600, "first port to use")
	cmd.Flags().DurationVar(&blockTime, "block-time", time.Second, "target time between blocks")
	return cmd
}

type localnet struct {
	dir, chainID string
	operator     common.Address
	n, basePort  int
	blockTime    time.Duration
}

func (l localnet) home(i int) string { return filepath.Join(l.dir, "node"+strconv.Itoa(i)) }

func (l localnet) addr(i, port int) string {
	return "127.0.0.1:" + strconv.Itoa(l.basePort+i*portsPerNode+port)
}

func pharm(n int64) sdk.Coins {
	return sdk.NewCoins(sdk.NewCoin(app.BaseDenom, math.NewInt(n).Mul(math.NewIntWithDecimal(1, 18))))
}

func writeLocalnet(cmd *cobra.Command, temp *app.App, l localnet) error {
	ctx, cdc := client.GetClientContextFromCmd(cmd), temp.AppCodec()

	var peers []string
	var gentxs []json.RawMessage
	configs := make([]*cmtcfg.Config, l.n)
	accounts := []authtypes.GenesisAccount{authtypes.NewBaseAccountWithAddress(l.operator.Bytes())}
	balances := []banktypes.Balance{{Address: sdk.AccAddress(l.operator.Bytes()).String(), Coins: pharm(1_000_000)}}

	for i := range l.n {
		cfg := cometConfig()
		cfg.SetRoot(l.home(i))
		cfg.Moniker = "node" + strconv.Itoa(i)
		cfg.P2P.ListenAddress = "tcp://" + l.addr(i, portP2P)
		cfg.P2P.AddrBookStrict = false
		cfg.P2P.AllowDuplicateIP = true
		cfg.RPC.ListenAddress = "tcp://" + l.addr(i, portRPC)
		cfg.RPC.PprofListenAddress = ""
		cfg.Consensus.TimeoutCommit = l.blockTime
		cfg.Consensus.TimeoutPropose = 500 * time.Millisecond // peers are on this machine
		configs[i] = cfg
		for _, sub := range []string{"config", "data"} {
			if err := os.MkdirAll(filepath.Join(cfg.RootDir, sub), 0o700); err != nil {
				return err
			}
		}
		nodeID, valPub, err := genutil.InitializeNodeValidatorFiles(cfg)
		if err != nil {
			return err
		}
		peers = append(peers, nodeID+"@"+l.addr(i, portP2P))

		kb, err := keyring.New(sdk.KeyringServiceName(), keyring.BackendTest, cfg.RootDir, cmd.InOrStdin(), cdc, evmkeyring.Option())
		if err != nil {
			return err
		}
		rec, _, err := kb.NewMnemonic("validator", keyring.English, hd.BIP44HDPath, keyring.DefaultBIP39Passphrase, hd.EthSecp256k1)
		if err != nil {
			return err
		}
		addr, err := rec.GetAddress()
		if err != nil {
			return err
		}
		accounts = append(accounts, authtypes.NewBaseAccountWithAddress(addr))
		balances = append(balances, banktypes.Balance{Address: addr.String(), Coins: pharm(1000)})

		msg, err := stakingtypes.NewMsgCreateValidator(sdk.ValAddress(addr).String(), valPub, pharm(100)[0],
			stakingtypes.NewDescription(cfg.Moniker, "", "", "", ""),
			stakingtypes.NewCommissionRates(math.LegacyNewDecWithPrec(10, 2), math.LegacyNewDecWithPrec(20, 2), math.LegacyNewDecWithPrec(1, 2)),
			math.OneInt())
		if err != nil {
			return err
		}
		builder := ctx.TxConfig.NewTxBuilder()
		if err := builder.SetMsgs(msg); err != nil {
			return err
		}
		factory := tx.Factory{}.WithChainID(l.chainID).WithKeybase(kb).WithTxConfig(ctx.TxConfig)
		if err := tx.Sign(cmd.Context(), factory, "validator", builder, true); err != nil {
			return err
		}
		bz, err := ctx.TxConfig.TxJSONEncoder()(builder.GetTx())
		if err != nil {
			return err
		}
		gentxs = append(gentxs, bz)
	}

	gs := app.GenesisState(temp.DefaultGenesis())
	if err := app.AllowDeployer(cdc, gs, l.operator); err != nil {
		return err
	}
	var auth authtypes.GenesisState
	cdc.MustUnmarshalJSON(gs[authtypes.ModuleName], &auth)
	packed, err := authtypes.PackAccounts(accounts)
	if err != nil {
		return err
	}
	auth.Accounts = packed
	gs[authtypes.ModuleName] = cdc.MustMarshalJSON(&auth)
	var bank banktypes.GenesisState
	cdc.MustUnmarshalJSON(gs[banktypes.ModuleName], &bank)
	bank.Balances = banktypes.SanitizeGenesisBalances(balances)
	for _, b := range bank.Balances {
		bank.Supply = bank.Supply.Add(b.Coins...)
	}
	gs[banktypes.ModuleName] = cdc.MustMarshalJSON(&bank)
	gs[genutiltypes.ModuleName] = cdc.MustMarshalJSON(genutiltypes.NewGenesisState(gentxs))
	if err := temp.BasicModuleManager.ValidateGenesis(cdc, ctx.TxConfig, gs); err != nil {
		return err
	}
	state, err := json.MarshalIndent(gs, "", "  ")
	if err != nil {
		return err
	}
	params := cmttypes.DefaultConsensusParams()
	params.Block.MaxGas = app.BlockMaxGas
	doc := genutiltypes.NewAppGenesisWithVersion(l.chainID, state)
	doc.GenesisTime = time.Now().UTC()
	doc.Consensus = &genutiltypes.ConsensusGenesis{Params: params}

	srvconfig.SetConfigTemplate(app.ServerConfigTemplate)
	for i, cfg := range configs {
		var others []string
		for j, p := range peers {
			if j != i {
				others = append(others, p)
			}
		}
		cfg.P2P.PersistentPeers = strings.Join(others, ",")
		cmtcfg.WriteConfigFile(filepath.Join(cfg.RootDir, "config", "config.toml"), cfg)

		srv := app.DefaultServerConfig()
		srv.API.Enable = false
		srv.GRPC.Address = l.addr(i, portGRPC)
		srv.JSONRPC.Address = l.addr(i, portJSONRPC)
		srv.JSONRPC.WsAddress = l.addr(i, portWS)
		srvconfig.WriteConfigFile(filepath.Join(cfg.RootDir, "config", "app.toml"), srv)
		if err := genutil.ExportGenesisFile(doc, cfg.GenesisFile()); err != nil {
			return err
		}
	}
	cmd.Printf("Wrote %d validators to %s. JSON-RPC of node 0: http://%s\n", l.n, l.dir, l.addr(0, portJSONRPC))
	return nil
}
