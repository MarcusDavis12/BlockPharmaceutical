package client

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/rpc"

	b "blockpharma/contracts/bindings"
)

// ContractError is a decoded Solidity custom error.
type ContractError struct {
	Name string
	Args []string
	Err  error
}

func (e *ContractError) Error() string {
	return fmt.Sprintf("contract refused: %s(%s)", e.Name, strings.Join(e.Args, ", "))
}

func (e *ContractError) Unwrap() error { return e.Err }

var customErrors = func() map[[4]byte]abi.Error {
	out := map[[4]byte]abi.Error{}
	for _, m := range []*bind.MetaData{
		b.MemberRegistryMetaData, b.BondVaultMetaData, b.VolumePolicyMetaData, b.PrescriptionsMetaData,
		b.SupplyChainMetaData, b.ReportsMetaData, b.LabDrawMetaData, b.DevUSDMetaData,
	} {
		parsed, err := m.GetAbi()
		if err != nil {
			panic(err)
		}
		for _, e := range parsed.Errors {
			out[[4]byte(e.ID[:4])] = e
		}
	}
	return out
}()

// Explain turns raw revert data into a ContractError when it can.
func Explain(err error) error {
	var de rpc.DataError
	if !errors.As(err, &de) {
		return err
	}
	hex, ok := de.ErrorData().(string)
	if !ok {
		return err
	}
	data, decodeErr := hexutil.Decode(hex)
	if decodeErr != nil || len(data) < 4 {
		return err
	}
	e, ok := customErrors[[4]byte(data[:4])]
	if !ok {
		return err
	}
	out := &ContractError{Name: e.Name, Err: err}
	if values, unpackErr := e.Inputs.Unpack(data[4:]); unpackErr == nil {
		for i, v := range values {
			if h, isHash := v.([32]byte); isHash {
				v = hexutil.Encode(h[:])
			}
			out.Args = append(out.Args, fmt.Sprintf("%s=%v", e.Inputs[i].Name, v))
		}
	}
	return out
}
