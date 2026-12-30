package client

import (
	"context"

	ethereum "github.com/ethereum/go-ethereum"
)

// PaddedGas adds 25% to gas estimates. Some calls cost slightly more if they
// land in a later block, for example when a volume period rolls over.
type PaddedGas struct{ Backend }

// EstimateGas implements bind.ContractTransactor.
func (p PaddedGas) EstimateGas(ctx context.Context, msg ethereum.CallMsg) (uint64, error) {
	gas, err := p.Backend.EstimateGas(ctx, msg)
	return gas + gas/4, err
}
