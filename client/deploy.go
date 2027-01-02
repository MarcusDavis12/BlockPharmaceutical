// Package client deploys and talks to the BlockPharmaceutical contracts.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	b "blockpharma/contracts/bindings"
)

// Backend is what the client needs from an Ethereum JSON-RPC connection.
type Backend interface {
	bind.ContractBackend
	bind.DeployBackend
}

// Config holds the economic and timing rules set at deployment. Money is in
// whole-token decimals ("0.02"), so it reads as dollars.
type Config struct {
	Token         common.Address `json:"token"`         // dollar-pegged ERC-20
	Governance    common.Address `json:"governance"`    // zero keeps the deployer
	TreatmentFund common.Address `json:"treatmentFund"` // receives penalties
	TermsHash     common.Hash    `json:"termsHash"`     // keccak256 of the member terms

	ManufacturerFloor  string `json:"manufacturerFloor"`
	DistributorFloor   string `json:"distributorFloor"`
	PharmacyFloor      string `json:"pharmacyFloor"`
	PrescriberFloor    string `json:"prescriberFloor"`
	LabFloor           string `json:"labFloor"`
	BondPerMonthlyDose string `json:"bondPerMonthlyDose"`
	LockPerDose        string `json:"lockPerDose"`
	ExcessMultiplier   int64  `json:"excessMultiplier"`

	ReportStake           string `json:"reportStake"`
	MinPenalty            string `json:"minPenalty"`
	UnitPenaltyMultiplier int64  `json:"unitPenaltyMultiplier"`
	VolumePenaltyBps      int64  `json:"volumePenaltyBps"`
	RewardBps             int64  `json:"rewardBps"`
	LabFee                string `json:"labFee"` // per case or retirement request

	PeriodSeconds          uint64 `json:"periodSeconds"`
	WithdrawalDelaySeconds uint64 `json:"withdrawalDelaySeconds"`
	ResponseWindowSeconds  uint64 `json:"responseWindowSeconds"`
	RulingWindowSeconds    uint64 `json:"rulingWindowSeconds"`
	ChallengeWindowSeconds uint64 `json:"challengeWindowSeconds"` // after a retirement; at most the withdrawal delay
}

// DefaultConfig returns starting values. They are engineering defaults, not the
// result of economic modelling: review them before handling real money.
func DefaultConfig() Config {
	const day = 24 * 60 * 60
	return Config{
		ManufacturerFloor: "50000", DistributorFloor: "25000", PharmacyFloor: "1000",
		PrescriberFloor: "2500", LabFloor: "10000",
		BondPerMonthlyDose: "0.10", LockPerDose: "0.02", ExcessMultiplier: 5,
		ReportStake: "250", MinPenalty: "1000", UnitPenaltyMultiplier: 10,
		VolumePenaltyBps: 1000, RewardBps: 3000, LabFee: "150",
		PeriodSeconds: 30 * day, WithdrawalDelaySeconds: 14 * day,
		ResponseWindowSeconds: 3 * day, RulingWindowSeconds: 14 * day, ChallengeWindowSeconds: 14 * day,
	}
}

// Rates are a Config's economic values in token base units.
type Rates struct {
	ManufacturerFloor, DistributorFloor, PharmacyFloor *big.Int
	PrescriberFloor, LabFloor                          *big.Int
	BondPerMonthlyDose, LockPerDose, ExcessMultiplier  *big.Int
	Retirement                                         b.SupplyChainRetirementRules
	Reports                                            b.ReportsParams
}

// Rates converts the config's decimal amounts.
func (c Config) Rates(decimals uint8) (Rates, error) {
	var errs []error
	amount := func(s string) *big.Int {
		n, err := ParseAmount(s, decimals)
		errs = append(errs, err)
		return n
	}
	r := Rates{
		ManufacturerFloor: amount(c.ManufacturerFloor), DistributorFloor: amount(c.DistributorFloor),
		PharmacyFloor: amount(c.PharmacyFloor), BondPerMonthlyDose: amount(c.BondPerMonthlyDose),
		PrescriberFloor: amount(c.PrescriberFloor), LabFloor: amount(c.LabFloor),
		LockPerDose: amount(c.LockPerDose), ExcessMultiplier: big.NewInt(c.ExcessMultiplier),
		Reports: b.ReportsParams{
			Stake: amount(c.ReportStake), MinPenalty: amount(c.MinPenalty),
			UnitPenaltyMultiplier: big.NewInt(c.UnitPenaltyMultiplier),
			VolumePenaltyBps:      big.NewInt(c.VolumePenaltyBps), RewardBps: big.NewInt(c.RewardBps),
			LabFee:         amount(c.LabFee),
			ResponseWindow: c.ResponseWindowSeconds, RulingWindow: c.RulingWindowSeconds,
		},
		Retirement: b.SupplyChainRetirementRules{
			Fee: amount(c.LabFee), RulingWindow: c.RulingWindowSeconds, ChallengeWindow: c.ChallengeWindowSeconds,
		},
	}
	return r, errors.Join(errs...)
}

// Deployment records contract addresses.
type Deployment struct {
	ChainID       uint64         `json:"chainId"`
	Block         uint64         `json:"block"`
	Token         common.Address `json:"token"`
	TokenDecimals uint8          `json:"tokenDecimals"`
	Registry      common.Address `json:"registry"`
	Vault         common.Address `json:"vault"`
	Policy        common.Address `json:"policy"`
	Prescriptions common.Address `json:"prescriptions"`
	SupplyChain   common.Address `json:"supplyChain"`
	Reports       common.Address `json:"reports"`
}

// Save writes the deployment as JSON.
func (d Deployment) Save(path string) error {
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// LoadDeployment reads a file written by Save.
func LoadDeployment(path string) (Deployment, error) {
	var d Deployment
	raw, err := os.ReadFile(path)
	if err != nil {
		return d, err
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return d, fmt.Errorf("%s: %w", path, err)
	}
	if d.Registry == (common.Address{}) || d.SupplyChain == (common.Address{}) {
		return d, fmt.Errorf("%s: not a deployment file", path)
	}
	return d, nil
}

// Contracts bundles the bound contracts of one deployment.
type Contracts struct {
	Deployment
	Token         *b.IERC20Metadata
	Registry      *b.MemberRegistry
	Vault         *b.BondVault
	Policy        *b.VolumePolicy
	Prescriptions *b.Prescriptions
	SupplyChain   *b.SupplyChain
	Reports       *b.Reports
}

// Bind connects a deployment to a backend.
func Bind(d Deployment, backend bind.ContractBackend) (*Contracts, error) {
	c := &Contracts{Deployment: d}
	var errs [7]error
	c.Token, errs[0] = b.NewIERC20Metadata(d.Token, backend)
	c.Registry, errs[1] = b.NewMemberRegistry(d.Registry, backend)
	c.Vault, errs[2] = b.NewBondVault(d.Vault, backend)
	c.Policy, errs[3] = b.NewVolumePolicy(d.Policy, backend)
	c.Prescriptions, errs[4] = b.NewPrescriptions(d.Prescriptions, backend)
	c.SupplyChain, errs[5] = b.NewSupplyChain(d.SupplyChain, backend)
	c.Reports, errs[6] = b.NewReports(d.Reports, backend)
	return c, errors.Join(errs[:]...)
}

// Wait blocks until a transaction is mined and fails if it reverted.
func Wait(ctx context.Context, backend bind.DeployBackend, tx *types.Transaction) (*types.Receipt, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		if r, err := backend.TransactionReceipt(ctx, tx.Hash()); err == nil && r != nil {
			if r.Status != types.ReceiptStatusSuccessful {
				return r, fmt.Errorf("transaction %s reverted", tx.Hash())
			}
			return r, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("transaction %s not mined: %w", tx.Hash(), ctx.Err())
		case <-ticker.C:
		}
	}
}

// Deploy deploys and wires all contracts. If cfg.Governance is set, ownership is
// offered to it and takes effect when it calls acceptOwnership on each contract.
func Deploy(ctx context.Context, auth *bind.TransactOpts, backend Backend, chainID uint64, cfg Config) (Deployment, error) {
	d := Deployment{ChainID: chainID, Token: cfg.Token}
	if cfg.Token == (common.Address{}) || cfg.TreatmentFund == (common.Address{}) || cfg.TermsHash == (common.Hash{}) {
		return d, errors.New("token, treatmentFund and termsHash are required")
	}
	token, err := b.NewIERC20Metadata(cfg.Token, backend)
	if err != nil {
		return d, err
	}
	if d.TokenDecimals, err = token.Decimals(&bind.CallOpts{Context: ctx}); err != nil {
		return d, fmt.Errorf("read decimals of token %s: %w", cfg.Token, err)
	}
	if cfg.ChallengeWindowSeconds > cfg.WithdrawalDelaySeconds {
		return d, errors.New("challengeWindowSeconds must not exceed withdrawalDelaySeconds, or a lab could withdraw before its finding is overturned")
	}
	r, err := cfg.Rates(d.TokenDecimals)
	if err != nil {
		return d, err
	}

	owner := auth.From
	do := func(name string, send func() (*types.Transaction, error)) error {
		tx, err := send()
		if err != nil {
			return fmt.Errorf("%s: %w", name, Explain(err))
		}
		receipt, err := Wait(ctx, backend, tx)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if d.Block == 0 {
			d.Block = receipt.BlockNumber.Uint64()
		}
		return nil
	}

	var (
		registry *b.MemberRegistry
		vault    *b.BondVault
		policy   *b.VolumePolicy
		rx       *b.Prescriptions
		supply   *b.SupplyChain
		reports  *b.Reports
	)
	steps := []struct {
		name string
		send func() (*types.Transaction, error)
	}{
		{"deploy registry", func() (tx *types.Transaction, err error) {
			d.Registry, tx, registry, err = b.DeployMemberRegistry(auth, backend, owner, cfg.TermsHash)
			return
		}},
		{"deploy vault", func() (tx *types.Transaction, err error) {
			d.Vault, tx, vault, err = b.DeployBondVault(auth, backend, owner, d.Registry, cfg.Token, cfg.TreatmentFund, cfg.WithdrawalDelaySeconds)
			return
		}},
		{"deploy volume policy", func() (tx *types.Transaction, err error) {
			d.Policy, tx, policy, err = b.DeployVolumePolicy(auth, backend, owner, d.Registry, cfg.PeriodSeconds)
			return
		}},
		{"deploy prescriptions", func() (tx *types.Transaction, err error) {
			d.Prescriptions, tx, rx, err = b.DeployPrescriptions(auth, backend, d.Registry, d.Vault)
			return
		}},
		{"deploy supply chain", func() (tx *types.Transaction, err error) {
			d.SupplyChain, tx, supply, err = b.DeploySupplyChain(auth, backend, owner, d.Registry, d.Vault, d.Policy,
				d.Prescriptions, r.LockPerDose, r.ExcessMultiplier, r.Retirement)
			return
		}},
		{"deploy reports", func() (tx *types.Transaction, err error) {
			d.Reports, tx, reports, err = b.DeployReports(auth, backend, owner, d.Registry, d.Vault, d.SupplyChain, r.Reports)
			return
		}},
		{"set bond rates", func() (*types.Transaction, error) {
			return vault.SetBondRates(auth, r.ManufacturerFloor, r.DistributorFloor, r.PharmacyFloor, r.PrescriberFloor, r.LabFloor, r.BondPerMonthlyDose)
		}},
		{"wire vault", func() (*types.Transaction, error) { return vault.SetModules(auth, d.SupplyChain, d.Reports) }},
		{"wire volume policy", func() (*types.Transaction, error) { return policy.SetSupplyChain(auth, d.SupplyChain) }},
		{"wire prescriptions", func() (*types.Transaction, error) { return rx.SetSupplyChain(auth, d.SupplyChain) }},
		{"wire supply chain", func() (*types.Transaction, error) { return supply.SetReports(auth, d.Reports) }},
	}
	for _, s := range steps {
		if err := do(s.name, s.send); err != nil {
			return d, err
		}
	}
	if gov := cfg.Governance; gov != (common.Address{}) && gov != owner {
		for name, transfer := range map[string]func(*bind.TransactOpts, common.Address) (*types.Transaction, error){
			"registry": registry.TransferOwnership, "vault": vault.TransferOwnership, "policy": policy.TransferOwnership,
			"supply chain": supply.TransferOwnership, "reports": reports.TransferOwnership,
		} {
			if err := do("offer "+name+" to governance", func() (*types.Transaction, error) { return transfer(auth, gov) }); err != nil {
				return d, err
			}
		}
	}
	return d, nil
}

// SupplyChainEvent decodes all fields of a supply chain event, indexed or not.
func (c *Contracts) SupplyChainEvent(out map[string]any, name string, l types.Log) error {
	parsed, err := b.SupplyChainMetaData.GetAbi()
	if err != nil {
		return err
	}
	return bind.NewBoundContract(c.Deployment.SupplyChain, *parsed, nil, nil, nil).UnpackLogIntoMap(out, name, l)
}
