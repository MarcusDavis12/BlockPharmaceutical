package contracts_test

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"

	"blockpharma/client"
	b "blockpharma/contracts/bindings"
)

const (
	manufacturer uint8 = iota + 1
	distributor
	pharmacy
	prescriber
	lab
)

const (
	retail uint8 = iota + 1
	hospital
	hospice
	cancerCenter
)

const (
	inStock uint8 = iota + 1
	inTransit
	retirementRequested
	dispensed
	retired
	condemned
	retirementConfirmed
)

const (
	caseOpen uint8 = iota + 1
	caseContested
	caseUpheld
	caseRejected
	caseVoided
)

var (
	ndc   = client.ProductID("00000-0001-01")
	terms = crypto.Keccak256Hash([]byte("terms"))
	fund  = common.HexToAddress("0x00000000000000000000000000000000000fEED1")
	hash1 = crypto.Keccak256Hash([]byte("evidence"))
)

// autoMine mines each transaction as soon as it is sent and fails unless it
// succeeded. The pool updates asynchronously, so one block may not be enough.
type autoMine struct {
	simulated.Client
	sim *simulated.Backend
}

func (a autoMine) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	if err := a.Client.SendTransaction(ctx, tx); err != nil {
		return err
	}
	for range 200 {
		a.sim.Commit()
		if r, err := a.TransactionReceipt(ctx, tx.Hash()); err == nil {
			if r.Status != types.ReceiptStatusSuccessful {
				return fmt.Errorf("transaction %s reverted", tx.Hash())
			}
			return nil
		}
		time.Sleep(5 * time.Millisecond)
	}
	return fmt.Errorf("transaction %s was never mined", tx.Hash())
}

type env struct {
	*client.Contracts
	t       *testing.T
	sim     *simulated.Backend
	backend autoMine
	gov     *bind.TransactOpts
	usd     *b.DevUSD
	keys    []*ecdsa.PrivateKey
	next    int
	serial  int
}

type org struct {
	id            uint32
	admin, worker *bind.TransactOpts
	key           *ecdsa.PrivateKey // the worker's
}

func usd(n int64) *big.Int { return new(big.Int).Mul(big.NewInt(n), big.NewInt(1_000_000)) }

func newEnv(t *testing.T) *env {
	t.Helper()
	t.Parallel()
	alloc := types.GenesisAlloc{}
	e := &env{t: t}
	for range 40 {
		k, err := crypto.GenerateKey()
		e.must(err)
		e.keys = append(e.keys, k)
		alloc[crypto.PubkeyToAddress(k.PublicKey)] = types.Account{Balance: new(big.Int).Lsh(big.NewInt(1), 100)}
	}
	e.sim = simulated.NewBackend(alloc, simulated.WithBlockGasLimit(60_000_000))
	t.Cleanup(func() { _ = e.sim.Close() })
	e.backend = autoMine{e.sim.Client(), e.sim}
	_, e.gov = e.actor()

	addr, _, token, err := b.DeployDevUSD(e.gov, e.backend, e.gov.From)
	e.must(err)
	e.usd = token
	cfg := client.DefaultConfig()
	cfg.Token, cfg.TreatmentFund, cfg.TermsHash = addr, fund, terms
	d, err := client.Deploy(context.Background(), e.gov, e.backend, 1337, cfg)
	e.must(err)
	e.Contracts, err = client.Bind(d, e.backend)
	e.must(err)
	// Begin at the start of a volume period so window arithmetic is exact.
	period := int64(cfg.PeriodSeconds)
	e.warp(time.Duration(period-e.now()%period) * time.Second)
	return e
}

func (e *env) must(err error) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(client.Explain(err))
	}
}

func (e *env) ok(_ *types.Transaction, err error) {
	e.t.Helper()
	e.must(err)
}

// refuse asserts that a call reverts with the named custom error.
func (e *env) refuse(name string, _ *types.Transaction, err error) {
	e.t.Helper()
	var ce *client.ContractError
	if !errors.As(client.Explain(err), &ce) || ce.Name != name {
		e.t.Fatalf("want error %s, got %v", name, client.Explain(err))
	}
}

func (e *env) actor() (*ecdsa.PrivateKey, *bind.TransactOpts) {
	k := e.keys[e.next]
	e.next++
	auth, err := bind.NewKeyedTransactorWithChainID(k, big.NewInt(1337))
	e.must(err)
	return k, auth
}

func (e *env) now() int64 {
	h, err := e.backend.HeaderByNumber(context.Background(), nil)
	e.must(err)
	return int64(h.Time)
}

func (e *env) warp(d time.Duration) {
	e.t.Helper()
	// The pool drops mined transactions a moment after the block, and the
	// simulator refuses to move time until it has.
	err := e.sim.AdjustTime(d)
	for range 200 {
		if err == nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
		err = e.sim.AdjustTime(d)
	}
	e.must(err)
	e.sim.Commit()
}

// org admits a company, joins it, adds one worker and posts a bond.
func (e *env) org(role, facility uint8, doses uint64, bond int64) org {
	e.t.Helper()
	_, admin := e.actor()
	key, worker := e.actor()
	e.ok(e.Registry.AdmitOrg(e.gov, role, facility, admin.From, doses, hash1))
	id, err := e.Registry.OrgCount(nil)
	e.must(err)
	e.ok(e.Registry.JoinNetwork(admin, id, terms))
	e.ok(e.Registry.InviteWorker(admin, id, worker.From))
	e.ok(e.Registry.AcceptInvite(worker, id))
	if bond > 0 {
		e.fund(admin, id, bond)
	}
	return org{id, admin, worker, key}
}

func (e *env) fund(from *bind.TransactOpts, id uint32, amount int64) {
	e.t.Helper()
	e.ok(e.usd.Mint(e.gov, from.From, usd(amount)))
	e.ok(e.usd.Approve(from, e.Deployment.Vault, usd(amount)))
	e.ok(e.Vault.Deposit(from, id, usd(amount)))
}

// commission makes n units of the given size and returns their IDs.
func (e *env) commission(m org, doses uint32, n int) [][32]byte {
	e.t.Helper()
	var serials, ids [][32]byte
	for range n {
		e.serial++
		s := client.SerialHash(fmt.Sprint(e.serial))
		id, err := e.SupplyChain.UnitIdOf(nil, m.id, s)
		e.must(err)
		serials, ids = append(serials, s), append(ids, id)
	}
	e.ok(e.SupplyChain.Commission(m.worker, ndc, doses, serials))
	return ids
}

func (e *env) handoff(from, to org, ids [][32]byte) {
	e.t.Helper()
	e.ok(e.SupplyChain.SignOut(from.worker, ids, to.id, usd(1_000_000)))
	e.ok(e.SupplyChain.SignIn(to.worker, ids))
}

func (e *env) order(doc, ph org, doses uint32) (client.Order, []byte) {
	e.t.Helper()
	rec, err := client.Seal([]byte(`{"name":"test"}`))
	e.must(err)
	now := uint64(e.now())
	o := client.Order{
		Prescriber: doc.worker.From, PharmacyID: ph.id, ProductID: ndc, Doses: doses,
		ValidFrom: now - 1, ExpiresAt: now + 30*86400, PatientCommitment: rec.Commitment,
	}
	return o, e.sign(o, doc)
}

func (e *env) sign(o client.Order, doc org) []byte {
	e.t.Helper()
	sig, err := client.SignOrder(o, doc.key, 1337, e.Deployment.Prescriptions)
	e.must(err)
	return sig
}

func (e *env) dispense(ph, doc org, id [32]byte, doses uint32) {
	e.t.Helper()
	o, sig := e.order(doc, ph, doses)
	e.ok(e.SupplyChain.Dispense(ph.worker, id, doses, o.Binding(), sig))
}

func (e *env) account(o org) b.BondVaultAccount {
	e.t.Helper()
	a, err := e.Vault.Account(nil, o.id)
	e.must(err)
	return a
}

func (e *env) eq(what string, got, want *big.Int) {
	e.t.Helper()
	if got.Cmp(want) != 0 {
		e.t.Fatalf("%s: got %s, want %s", what, client.FormatAmount(got, 6), client.FormatAmount(want, 6))
	}
}

func (e *env) unitStatus(id [32]byte, want uint8) {
	e.t.Helper()
	u, err := e.SupplyChain.GetUnit(nil, id)
	e.must(err)
	if u.Status != want {
		e.t.Fatalf("unit status: got %d, want %d", u.Status, want)
	}
}

func (e *env) caseStatus(id int64, want uint8) b.ReportsCase {
	e.t.Helper()
	c, err := e.Reports.GetCase(nil, big.NewInt(id))
	e.must(err)
	if c.Status != want {
		e.t.Fatalf("case status: got %d, want %d", c.Status, want)
	}
	return c
}

// lab admits a lab with the minimum bond.
func (e *env) lab() org {
	e.t.Helper()
	return e.org(lab, 0, 0, 10_000)
}

// mine adds empty blocks, so that a requested draw can be settled.
func (e *env) mine(n int) {
	for range n {
		e.sim.Commit()
	}
}

// draw settles a case's lab draw.
func (e *env) draw(id *big.Int) {
	e.t.Helper()
	e.mine(2)
	e.ok(e.Reports.DrawLab(e.gov, id))
}

// contest disputes a case and settles its lab draw.
func (e *env) contest(by *bind.TransactOpts, id *big.Int) {
	e.t.Helper()
	e.ok(e.Reports.Contest(by, id))
	e.draw(id)
}

// retire asks for units to be retired and settles the lab draw.
func (e *env) retire(holder org, ids [][32]byte) uint32 {
	e.t.Helper()
	e.ok(e.SupplyChain.RequestRetirement(holder.worker, ids, hash1))
	id, err := e.SupplyChain.RetirementCount(nil)
	e.must(err)
	if e.retirement(id, 0).Status == drawing {
		e.mine(2)
		e.ok(e.SupplyChain.DrawRetirementLab(e.gov, id))
	}
	return id
}

const (
	drawing uint8 = iota + 1
	assigned
	confirmedRetirement
	rejectedRetirement
)

// retirement reads a request and, unless want is 0, checks its status.
func (e *env) retirement(id uint32, want uint8) b.SupplyChainRetirement {
	e.t.Helper()
	r, err := e.SupplyChain.GetRetirement(nil, id)
	e.must(err)
	if want != 0 && r.Status != want {
		e.t.Fatalf("retirement status: got %d, want %d", r.Status, want)
	}
	return r
}

type chain struct{ m, d, p, doc, lab org }

func (e *env) chain() chain {
	return chain{
		m: e.org(manufacturer, 0, 100_000, 60_000), d: e.org(distributor, 0, 100_000, 60_000),
		p: e.org(pharmacy, retail, 1_000, 5_000), doc: e.org(prescriber, 0, 10_000, 2_500), lab: e.lab(),
	}
}
