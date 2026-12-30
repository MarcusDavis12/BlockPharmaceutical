package app

import (
	"github.com/cosmos/gogoproto/proto"
	"github.com/ethereum/go-ethereum/common"

	errorsmod "cosmossdk.io/errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	errortypes "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	evmante "github.com/cosmos/evm/ante"
	cosmosante "github.com/cosmos/evm/ante/cosmos"
	monoante "github.com/cosmos/evm/ante/evm"
	antetypes "github.com/cosmos/evm/ante/types"
	evmtypes "github.com/cosmos/evm/x/vm/types"
)

// newAnteHandler mirrors cosmos/evm's reference handler minus its IBC and
// authz decorators, because this chain has neither module.
func (app *App) newAnteHandler(maxTxGasWanted uint64) sdk.AnteHandler {
	// EVM transactions deduct fees through ante.DeductFees, which needs this set
	// even when no Cosmos transaction has run since the node started.
	if ante.FeeRecipientModule == "" {
		ante.FeeRecipientModule = authtypes.FeeCollectorName
	}
	ethereumTx := "/" + proto.MessageName(&evmtypes.ExtensionOptionsEthereumTx{})
	dynamicFeeTx := "/" + proto.MessageName(&antetypes.ExtensionOptionDynamicFeeTx{})

	return func(ctx sdk.Context, tx sdk.Tx, sim bool) (sdk.Context, error) {
		if ext, ok := tx.(ante.HasExtensionOptionsTx); ok {
			if opts := ext.GetExtensionOptions(); len(opts) > 0 {
				switch url := opts[0].GetTypeUrl(); url {
				case ethereumTx:
					return app.evmAnte(ctx, maxTxGasWanted)(ctx, tx, sim)
				case dynamicFeeTx:
					return app.cosmosAnte(ctx)(ctx, tx, sim)
				default:
					return ctx, errorsmod.Wrapf(errortypes.ErrUnknownExtensionOptions,
						"rejecting tx with unsupported extension option: %s", url)
				}
			}
		}
		return app.cosmosAnte(ctx)(ctx, tx, sim)
	}
}

func (app *App) evmAnte(ctx sdk.Context, maxTxGasWanted uint64) sdk.AnteHandler {
	evmParams := app.EVMKeeper.GetParams(ctx)
	feeParams := app.FeeMarketKeeper.GetParams(ctx)
	return sdk.ChainAnteDecorators(
		monoante.NewEVMMonoDecorator(
			app.AccountKeeper, app.FeeMarketKeeper, app.EVMKeeper, maxTxGasWanted, &evmParams, &feeParams,
		),
		evmante.NewTxListenerDecorator(app.onPendingTx),
	)
}

func (app *App) cosmosAnte(ctx sdk.Context) sdk.AnteHandler {
	feeParams := app.FeeMarketKeeper.GetParams(ctx)
	return sdk.ChainAnteDecorators(
		cosmosante.NewRejectMessagesDecorator(),
		ante.NewSetUpContextDecorator(),
		ante.NewExtensionOptionsDecorator(antetypes.HasDynamicFeeExtensionOption),
		ante.NewValidateBasicDecorator(),
		ante.NewTxTimeoutHeightDecorator(),
		ante.NewValidateMemoDecorator(app.AccountKeeper),
		cosmosante.NewMinGasPriceDecorator(&feeParams),
		ante.NewConsumeGasForTxSizeDecorator(app.AccountKeeper),
		ante.NewDeductFeeDecorator(app.AccountKeeper, app.BankKeeper, app.FeeGrantKeeper,
			monoante.NewDynamicFeeChecker(&feeParams)),
		ante.NewSetPubKeyDecorator(app.AccountKeeper),
		ante.NewValidateSigCountDecorator(app.AccountKeeper),
		ante.NewSigGasConsumeDecorator(app.AccountKeeper, evmante.SigVerificationGasConsumer),
		ante.NewSigVerificationDecorator(app.AccountKeeper, app.txConfig.SignModeHandler()),
		ante.NewIncrementSequenceDecorator(app.AccountKeeper),
	)
}

func (app *App) onPendingTx(hash common.Hash) {
	for _, listener := range app.pendingTxListeners {
		listener(hash)
	}
}

// RegisterPendingTxListener is used by the JSON-RPC server.
func (app *App) RegisterPendingTxListener(listener func(common.Hash)) {
	app.pendingTxListeners = append(app.pendingTxListeners, listener)
}
