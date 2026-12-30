package app

import (
	"maps"

	corevm "github.com/ethereum/go-ethereum/core/vm"

	clienthelpers "cosmossdk.io/client/v2/helpers"

	serverconfig "github.com/cosmos/cosmos-sdk/server/config"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	evmserverconfig "github.com/cosmos/evm/server/config"
	"github.com/cosmos/evm/utils"
	feemarkettypes "github.com/cosmos/evm/x/feemarket/types"
	evmtypes "github.com/cosmos/evm/x/vm/types"
)

const (
	// Name is the application and binary name.
	Name = "blockpharmad"
	// Bech32Prefix is the prefix of Cosmos-style account addresses.
	Bech32Prefix = "bpharm"
	// BaseDenom is the 18-decimal gas and staking token.
	BaseDenom = "apharm"
	// DisplayDenom is the human-readable unit of BaseDenom.
	DisplayDenom = "pharm"
	// EVMChainID is the default EIP-155 chain ID.
	EVMChainID uint64 = 7235711
	// BlockMaxGas is the consensus block gas limit written to new genesis files.
	BlockMaxGas = 60_000_000
)

var maccPerms = map[string][]string{
	authtypes.FeeCollectorName:          nil,
	distrtypes.ModuleName:               nil,
	stakingtypes.BondedPoolName:         {authtypes.Burner, authtypes.Staking},
	stakingtypes.NotBondedPoolName:      {authtypes.Burner, authtypes.Staking},
	stakingtypes.KeyRotationFeePoolName: {authtypes.Burner},
	govtypes.ModuleName:                 {authtypes.Burner},
	evmtypes.ModuleName:                 {authtypes.Minter, authtypes.Burner},
	feemarkettypes.ModuleName:           nil,
}

// ModuleAccountPermissions returns a copy of the module account permissions.
func ModuleAccountPermissions() map[string][]string { return maps.Clone(maccPerms) }

// blockedAddresses lists accounts that must not receive ordinary transfers.
func blockedAddresses() map[string]bool {
	blocked := make(map[string]bool)
	for name := range maccPerms {
		blocked[authtypes.NewModuleAddress(name).String()] = true
	}
	for _, addr := range corevm.PrecompiledAddressesOsaka {
		blocked[utils.Bech32StringFromHexAddress(addr.Hex())] = true
	}
	return blocked
}

// SetBech32Prefixes applies the chain's address prefixes to the SDK config.
func SetBech32Prefixes(cfg *sdk.Config) {
	cfg.SetBech32PrefixForAccount(Bech32Prefix, Bech32Prefix+sdk.PrefixPublic)
	val := Bech32Prefix + sdk.PrefixValidator + sdk.PrefixOperator
	cfg.SetBech32PrefixForValidator(val, val+sdk.PrefixPublic)
	cons := Bech32Prefix + sdk.PrefixValidator + sdk.PrefixConsensus
	cfg.SetBech32PrefixForConsensusNode(cons, cons+sdk.PrefixPublic)
}

// DefaultNodeHome returns the default node directory.
func DefaultNodeHome() string {
	home, err := clienthelpers.GetNodeHomeDirectory("." + Name)
	if err != nil {
		panic(err)
	}
	return home
}

// ServerConfig is the schema of app.toml.
type ServerConfig struct {
	serverconfig.Config

	EVM     evmserverconfig.EVMConfig
	JSONRPC evmserverconfig.JSONRPCConfig
	TLS     evmserverconfig.TLSConfig
}

// ServerConfigTemplate is the template of app.toml.
const ServerConfigTemplate = serverconfig.DefaultConfigTemplate + evmserverconfig.DefaultEVMConfigTemplate

// DefaultServerConfig returns node defaults: JSON-RPC on localhost with only
// the public read/submit namespaces enabled.
func DefaultServerConfig() ServerConfig {
	srv := serverconfig.DefaultConfig()
	srv.MinGasPrices = "0" + BaseDenom
	evm := evmserverconfig.DefaultEVMConfig()
	evm.EVMChainID = EVMChainID
	rpc := evmserverconfig.DefaultJSONRPCConfig()
	rpc.Enable = true
	rpc.API = []string{"eth", "net", "web3"}
	return ServerConfig{Config: *srv, EVM: *evm, JSONRPC: *rpc, TLS: *evmserverconfig.DefaultTLSConfig()}
}
