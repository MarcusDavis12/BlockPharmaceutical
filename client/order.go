package client

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	gethmath "github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"

	b "blockpharma/contracts/bindings"
)

// Order kinds, matching Prescriptions.Kind.
const (
	KindPrescription  uint8 = 0
	KindHospitalOrder uint8 = 1
)

// Order is a prescriber's off-chain order.
type Order struct {
	Kind              uint8          `json:"kind"`
	Prescriber        common.Address `json:"prescriber"`
	PharmacyID        uint32         `json:"pharmacyId"`
	ProductID         common.Hash    `json:"productId"`
	Doses             uint32         `json:"doses"`
	ValidFrom         uint64         `json:"validFrom"`
	ExpiresAt         uint64         `json:"expiresAt"`
	PatientCommitment common.Hash    `json:"patientCommitment"`
}

// SignedOrder is the private file a prescriber hands to a pharmacy.
type SignedOrder struct {
	Order     Order         `json:"order"`
	Signature hexutil.Bytes `json:"signature"`
	Patient   SealedRecord  `json:"patient"`
}

// Binding converts to the contract's struct.
func (o Order) Binding() b.PrescriptionsOrder {
	return b.PrescriptionsOrder{
		Kind: o.Kind, Prescriber: o.Prescriber, PharmacyId: o.PharmacyID, ProductId: o.ProductID,
		Doses: o.Doses, ValidFrom: o.ValidFrom, ExpiresAt: o.ExpiresAt, PatientCommitment: o.PatientCommitment,
	}
}

// Digest is the EIP-712 hash that the prescriber signs, and the order's ID.
func (o Order) Digest(chainID uint64, prescriptions common.Address) (common.Hash, error) {
	td := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": {
				{Name: "name", Type: "string"}, {Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"}, {Name: "verifyingContract", Type: "address"},
			},
			"Order": {
				{Name: "kind", Type: "uint8"}, {Name: "prescriber", Type: "address"},
				{Name: "pharmacyId", Type: "uint32"}, {Name: "productId", Type: "bytes32"},
				{Name: "doses", Type: "uint32"}, {Name: "validFrom", Type: "uint64"},
				{Name: "expiresAt", Type: "uint64"}, {Name: "patientCommitment", Type: "bytes32"},
			},
		},
		PrimaryType: "Order",
		Domain: apitypes.TypedDataDomain{
			Name: "BlockPharmaceutical Orders", Version: "1",
			ChainId:           (*gethmath.HexOrDecimal256)(new(big.Int).SetUint64(chainID)),
			VerifyingContract: prescriptions.Hex(),
		},
		Message: apitypes.TypedDataMessage{
			"kind":       new(big.Int).SetUint64(uint64(o.Kind)),
			"prescriber": o.Prescriber.Hex(),
			"pharmacyId": new(big.Int).SetUint64(uint64(o.PharmacyID)),
			"productId":  o.ProductID.Hex(),
			"doses":      new(big.Int).SetUint64(uint64(o.Doses)),
			"validFrom":  new(big.Int).SetUint64(o.ValidFrom),
			"expiresAt":  new(big.Int).SetUint64(o.ExpiresAt),

			"patientCommitment": o.PatientCommitment.Hex(),
		},
	}
	hash, _, err := apitypes.TypedDataAndHash(td)
	return common.BytesToHash(hash), err
}

// SignOrder signs with the prescriber's key.
func SignOrder(o Order, key *ecdsa.PrivateKey, chainID uint64, prescriptions common.Address) ([]byte, error) {
	if crypto.PubkeyToAddress(key.PublicKey) != o.Prescriber {
		return nil, errors.New("key does not belong to the prescriber named in the order")
	}
	digest, err := o.Digest(chainID, prescriptions)
	if err != nil {
		return nil, err
	}
	sig, err := crypto.Sign(digest[:], key)
	if err != nil {
		return nil, err
	}
	sig[64] += 27
	return sig, nil
}

// CheckOffChain verifies what the chain cannot see: that the private patient
// record is the one the prescriber signed for.
func (s SignedOrder) CheckOffChain() error {
	if err := s.Patient.Check(); err != nil {
		return fmt.Errorf("patient record: %w", err)
	}
	if s.Patient.Commitment != s.Order.PatientCommitment {
		return errors.New("patient record is not the one named in the order")
	}
	return nil
}
