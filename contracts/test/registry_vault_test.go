package contracts_test

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"blockpharma/client"
	b "blockpharma/contracts/bindings"
)

func TestMembership(t *testing.T) {
	e := newEnv(t)
	p := e.org(pharmacy, retail, 1000, 0)
	q := e.org(pharmacy, hospital, 1000, 0)
	_, outsider := e.actor()

	tx, err := e.Registry.AdmitOrg(outsider, pharmacy, retail, outsider.From, 1, hash1)
	e.refuse("OwnableUnauthorizedAccount", tx, err)
	tx, err = e.Registry.AdmitOrg(e.gov, pharmacy, 0, outsider.From, 1, hash1)
	e.refuse("InvalidOrg", tx, err)
	tx, err = e.Registry.AdmitOrg(e.gov, distributor, 0, outsider.From, 0, hash1)
	e.refuse("InvalidOrg", tx, err)
	tx, err = e.Registry.JoinNetwork(p.admin, p.id, terms)
	e.refuse("AlreadyJoined", tx, err)

	tx, err = e.Registry.AcceptInvite(outsider, p.id)
	e.refuse("NotInvited", tx, err)
	tx, err = e.Registry.InviteWorker(q.admin, p.id, outsider.From)
	e.refuse("NotOrgAdmin", tx, err)

	// A worker ID stays with one company even after removal.
	tx, err = e.Registry.RemoveWorker(q.admin, p.worker.From)
	e.refuse("NotOrgAdmin", tx, err)
	e.ok(e.Registry.RemoveWorker(p.admin, p.worker.From))
	_, callErr := e.Registry.OrgOfWorker(nil, p.worker.From)
	e.refuse("NotAWorker", nil, callErr)
	e.ok(e.Registry.InviteWorker(q.admin, q.id, p.worker.From))
	tx, err = e.Registry.AcceptInvite(p.worker, q.id)
	e.refuse("WorkerElsewhere", tx, err)

	// Admin handover needs both sides.
	e.ok(e.Registry.ProposeAdmin(p.admin, p.id, outsider.From))
	tx, err = e.Registry.AcceptAdmin(q.admin, p.id)
	e.refuse("NotOrgAdmin", tx, err)
	e.ok(e.Registry.AcceptAdmin(outsider, p.id))
	tx, err = e.Registry.InviteWorker(p.admin, p.id, p.worker.From)
	e.refuse("NotOrgAdmin", tx, err)

	err = e.Registry.RenounceOwnership(&bind.CallOpts{From: e.gov.From})
	e.refuse("CannotRenounce", nil, err)
}

func TestJoinRequiresCurrentTerms(t *testing.T) {
	e := newEnv(t)
	_, admin := e.actor()
	e.ok(e.Registry.AdmitOrg(e.gov, lab, 0, admin.From, 0, hash1))
	e.ok(e.Registry.SetTerms(e.gov, hash1))
	tx, err := e.Registry.JoinNetwork(admin, 1, terms)
	e.refuse("TermsMismatch", tx, err)
	e.ok(e.Registry.JoinNetwork(admin, 1, hash1))
}

func TestBondScalesWithVolume(t *testing.T) {
	e := newEnv(t)
	small := e.org(pharmacy, retail, 1_000, 0)
	big_ := e.org(pharmacy, retail, 500_000, 0)
	min, err := e.Vault.MinimumBond(nil, small.id)
	e.must(err)
	e.eq("small pharmacy pays the floor", min, usd(1_000))
	min, err = e.Vault.MinimumBond(nil, big_.id)
	e.must(err)
	e.eq("large pharmacy pays by volume", min, usd(50_000))

	e.fund(big_.admin, big_.id, 49_999)
	ok, err := e.Vault.IsBonded(nil, big_.id)
	e.must(err)
	if ok {
		t.Fatal("bonded one dollar short")
	}
	e.fund(big_.admin, big_.id, 1)
	if ok, err = e.Vault.IsBonded(nil, big_.id); err != nil || !ok {
		t.Fatal("not bonded at the minimum", err)
	}
}

func TestWithdrawal(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	e.commission(c.m, 100, 10) // locks $20

	tx, err := e.Vault.RequestWithdrawal(c.m.worker, c.m.id, usd(1))
	e.refuse("NotOrgAdmin", tx, err)
	tx, err = e.Vault.RequestWithdrawal(c.m.admin, c.m.id, usd(59_981))
	e.refuse("InsufficientBond", tx, err)
	e.ok(e.Vault.RequestWithdrawal(c.m.admin, c.m.id, usd(59_980)))

	// The amount stops counting at once, so the company cannot act on it.
	tx, err = e.SupplyChain.Commission(c.m.worker, ndc, 1, [][32]byte{hash1})
	e.refuse("NotOperational", tx, err)
	tx, err = e.Vault.Withdraw(c.m.admin, c.m.id, c.m.admin.From)
	e.refuse("WithdrawalNotReady", tx, err)

	// An open claim blocks payout even after the delay.
	e.ok(e.Reports.ReportVolume(c.d.worker, c.m.id, hash1))
	e.ok(e.Reports.Contest(c.m.worker, big.NewInt(1)))
	e.warp(15 * 24 * time.Hour)
	tx, err = e.Vault.Withdraw(c.m.admin, c.m.id, c.m.admin.From)
	e.refuse("ClaimsOpen", tx, err)
	e.ok(e.Reports.Rule(c.lab.worker, big.NewInt(1), false, 0, hash1))

	e.ok(e.Vault.Withdraw(c.m.admin, c.m.id, c.m.admin.From))
	got, err := e.usd.BalanceOf(nil, c.m.admin.From)
	e.must(err)
	e.eq("paid out", got, usd(59_980))
	e.eq("left locked", e.account(c.m).Total, usd(20))
}

func TestVaultModulesAreFixed(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	tx, err := e.Vault.SetModules(e.gov, e.gov.From, e.gov.From)
	e.refuse("ModulesAlreadySet", tx, err)
	tx, err = e.Vault.Slash(e.gov, c.m.id, usd(1), 0, big.NewInt(0))
	e.refuse("NotModule", tx, err)
	tx, err = e.Vault.Unlock(c.m.admin, c.m.id, usd(1))
	e.refuse("NotModule", tx, err)
	tx, err = e.SupplyChain.SetReports(e.gov, e.gov.From)
	e.refuse("AlreadySet", tx, err)
	tx, err = e.Policy.SetSupplyChain(e.gov, e.gov.From)
	e.refuse("AlreadySet", tx, err)
	tx, err = e.Prescriptions.SetSupplyChain(e.gov, e.gov.From)
	e.refuse("AlreadySet", tx, err)
}

func TestDeployHandsOverToGovernance(t *testing.T) {
	e := newEnv(t)
	_, gov := e.actor()
	cfg := client.DefaultConfig()
	cfg.Token, cfg.TreatmentFund, cfg.TermsHash, cfg.Governance = e.Deployment.Token, fund, terms, gov.From
	d, err := client.Deploy(context.Background(), e.gov, e.backend, 1337, cfg)
	e.must(err)
	for _, addr := range []common.Address{d.Registry, d.Vault, d.Policy, d.SupplyChain, d.Reports} {
		own, err := b.NewMemberRegistry(addr, e.backend) // any Ownable2Step ABI
		e.must(err)
		e.ok(own.AcceptOwnership(gov))
		owner, err := own.Owner(&bind.CallOpts{})
		e.must(err)
		if owner != gov.From {
			t.Fatalf("%s not handed over", addr)
		}
	}
}

func TestPickLab(t *testing.T) {
	e := newEnv(t)
	pick := func(seed int64, except uint32) uint32 {
		t.Helper()
		id, err := e.Registry.PickLab(nil, big.NewInt(seed), except)
		e.must(err)
		return id
	}
	if pick(1, 0) != 0 {
		t.Fatal("picked a lab when there is none")
	}
	l1, l2, l3 := e.org(lab, 0, 0, 0), e.org(lab, 0, 0, 0), e.org(lab, 0, 0, 0)
	e.ok(e.Registry.SetSuspended(e.gov, l1.id, true))
	seen := map[uint32]int{}
	for seed := range int64(10) {
		seen[pick(seed, 0)]++
	}
	if seen[l1.id] != 0 || seen[l2.id] != 5 || seen[l3.id] != 5 {
		t.Fatalf("uneven or suspended pick: %v", seen)
	}
	if pick(0, l2.id) != l3.id || pick(1, l2.id) != l3.id {
		t.Fatal("previous lab picked again")
	}
	e.ok(e.Registry.SetSuspended(e.gov, l3.id, true))
	if pick(0, l2.id) != l2.id {
		t.Fatal("sole lab not reused")
	}
}
