package app

import (
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	ethparams "github.com/ethereum/go-ethereum/params"

	"cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	feemarkettypes "github.com/cosmos/evm/x/feemarket/types"
	evmtypes "github.com/cosmos/evm/x/vm/types"
)

// GenesisState maps module names to their raw genesis JSON.
type GenesisState map[string]json.RawMessage

func tokens(n int64) sdk.Coin {
	return sdk.NewCoin(BaseDenom, math.NewInt(n).Mul(math.NewIntWithDecimal(1, 18)))
}

// CustomizeGenesis applies BlockPharmaceutical defaults to a module-default
// genesis: one 18-decimal token everywhere, no stateful precompiles, and
// contract deployment closed until a deployer is allowed (see AllowDeployer).
func CustomizeGenesis(cdc codec.JSONCodec, gs GenesisState) {
	var staking stakingtypes.GenesisState
	cdc.MustUnmarshalJSON(gs[stakingtypes.ModuleName], &staking)
	staking.Params.BondDenom = BaseDenom
	staking.Params.KeyRotationFee = tokens(1)
	gs[stakingtypes.ModuleName] = cdc.MustMarshalJSON(&staking)

	var gov govv1.GenesisState
	cdc.MustUnmarshalJSON(gs[govtypes.ModuleName], &gov)
	gov.Params.MinDeposit = sdk.NewCoins(tokens(10))
	gov.Params.ExpeditedMinDeposit = sdk.NewCoins(tokens(50))
	gs[govtypes.ModuleName] = cdc.MustMarshalJSON(&gov)

	var bank banktypes.GenesisState
	cdc.MustUnmarshalJSON(gs[banktypes.ModuleName], &bank)
	bank.DenomMetadata = []banktypes.Metadata{{
		Description: "Gas and staking token of the BlockPharmaceutical chain",
		DenomUnits: []*banktypes.DenomUnit{
			{Denom: BaseDenom, Exponent: 0},
			{Denom: DisplayDenom, Exponent: 18},
		},
		Base: BaseDenom, Display: DisplayDenom, Name: "Pharm", Symbol: "PHARM",
	}}
	gs[banktypes.ModuleName] = cdc.MustMarshalJSON(&bank)

	evm := evmtypes.DefaultGenesisState()
	evm.Params.EvmDenom = BaseDenom
	evm.Params.ExtendedDenomOptions = &evmtypes.ExtendedDenomOptions{ExtendedDenom: BaseDenom}
	evm.Params.ActiveStaticPrecompiles = nil
	evm.Params.AccessControl.Create = evmtypes.AccessControlType{AccessType: evmtypes.AccessTypePermissioned}
	// BLOCKHASH reads past hashes from this contract and returns zero without it,
	// which would make every lab draw predictable.
	for _, p := range evmtypes.DefaultPreinstalls {
		if common.HexToAddress(p.Address) == ethparams.HistoryStorageAddress {
			evm.Preinstalls = append(evm.Preinstalls, p)
		}
	}
	gs[evmtypes.ModuleName] = cdc.MustMarshalJSON(evm)

	gs[feemarkettypes.ModuleName] = cdc.MustMarshalJSON(feemarkettypes.DefaultGenesisState())
}

// AllowDeployer lets an address deploy contracts from genesis.
func AllowDeployer(cdc codec.JSONCodec, gs GenesisState, deployer common.Address) error {
	if deployer == (common.Address{}) {
		return fmt.Errorf("deployer address is zero")
	}
	var evm evmtypes.GenesisState
	if err := cdc.UnmarshalJSON(gs[evmtypes.ModuleName], &evm); err != nil {
		return err
	}
	list := &evm.Params.AccessControl.Create.AccessControlList
	for _, a := range *list {
		if common.HexToAddress(a) == deployer {
			return nil
		}
	}
	*list = append(*list, deployer.Hex())
	bz, err := cdc.MarshalJSON(&evm)
	if err != nil {
		return err
	}
	gs[evmtypes.ModuleName] = bz
	return nil
}
