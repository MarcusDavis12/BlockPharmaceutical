package app_test

import (
	"os"
	"testing"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/ethereum/go-ethereum/common"
	ethparams "github.com/ethereum/go-ethereum/params"

	"cosmossdk.io/log/v2"

	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"

	evmtypes "github.com/cosmos/evm/x/vm/types"

	"blockpharma/app"
)

func TestMain(m *testing.M) {
	app.SetBech32Prefixes(sdk.GetConfig())
	os.Exit(m.Run())
}

func TestDefaultGenesis(t *testing.T) {
	a := app.New(log.NewNopLogger(), dbm.NewMemDB(), true, simtestutil.EmptyAppOptions{})
	gs := app.GenesisState(a.DefaultGenesis())
	if err := a.BasicModuleManager.ValidateGenesis(a.AppCodec(), a.TxConfig(), gs); err != nil {
		t.Fatal(err)
	}
	for _, absent := range []string{"ibc", "transfer", "erc20", "authz", "mint", "vesting"} {
		if _, ok := gs[absent]; ok {
			t.Errorf("module %q should not be on this chain", absent)
		}
	}
	read := func() evmtypes.Params {
		var evm evmtypes.GenesisState
		a.AppCodec().MustUnmarshalJSON(gs[evmtypes.ModuleName], &evm)
		return evm.Params
	}
	var evm evmtypes.GenesisState
	a.AppCodec().MustUnmarshalJSON(gs[evmtypes.ModuleName], &evm)
	if len(evm.Preinstalls) != 1 || common.HexToAddress(evm.Preinstalls[0].Address) != ethparams.HistoryStorageAddress {
		t.Error("past block hashes are not stored, so lab draws would be predictable")
	}
	p := read()
	if len(p.ActiveStaticPrecompiles) != 0 {
		t.Error("stateful precompiles are active")
	}
	if p.AccessControl.Create.AccessType != evmtypes.AccessTypePermissioned || len(p.AccessControl.Create.AccessControlList) != 0 {
		t.Error("contract deployment is open by default")
	}

	op := common.HexToAddress("0x00000000000000000000000000000000000000aA")
	for range 2 { // twice: must not duplicate
		if err := app.AllowDeployer(a.AppCodec(), gs, op); err != nil {
			t.Fatal(err)
		}
	}
	if l := read().AccessControl.Create.AccessControlList; len(l) != 1 || common.HexToAddress(l[0]) != op {
		t.Errorf("deployer list: %v", l)
	}
	if err := app.AllowDeployer(a.AppCodec(), gs, common.Address{}); err == nil {
		t.Error("zero deployer accepted")
	}
}
