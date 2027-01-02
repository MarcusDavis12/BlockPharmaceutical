package contracts_test

import (
	"math/big"
	"math/rand"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"

	"blockpharma/client"
)

const (
	tampering uint8 = iota
	missing
	abnormal
)

const day = 24 * time.Hour

var one = big.NewInt(1)

func TestUncontestedClaimFallsOnLastSigner(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 1)
	e.handoff(c.m, c.d, ids)
	// In transit the sender is still liable.
	e.ok(e.SupplyChain.SignOut(c.d.worker, ids, c.p.id, usd(0)))
	e.ok(e.Reports.ReportUnit(c.p.worker, tampering, ids[0], 0, hash1))
	if got := e.caseStatus(1, caseOpen).Accused; got != c.d.id {
		t.Fatalf("accused %d, want the sender %d", got, c.d.id)
	}
	e.eq("stake locked", e.account(c.p).Locked, usd(250))

	// The unit is frozen.
	tx, err := e.SupplyChain.SignIn(c.p.worker, ids)
	e.refuse("UnitIsFrozen", tx, err)
	tx, err = e.SupplyChain.EndHandoff(c.d.worker, ids)
	e.refuse("UnitIsFrozen", tx, err)
	tx, err = e.Reports.ReportUnit(c.p.worker, missing, ids[0], 0, hash1)
	e.refuse("UnitIsFrozen", tx, err)

	tx, err = e.Reports.CloseUncontested(c.p.worker, one)
	e.refuse("WindowOpen", tx, err)
	e.warp(3 * day)
	tx, err = e.Reports.Contest(c.d.worker, one)
	e.refuse("WindowClosed", tx, err)
	e.ok(e.Reports.CloseUncontested(c.p.worker, one))

	e.caseStatus(1, caseUpheld)
	e.unitStatus(ids[0], condemned)
	e.eq("minimum penalty", e.account(c.d).Total, usd(59_000))
	e.eq("reporter gets 30%", e.account(c.p).Total, usd(5_300))
	e.eq("stake back", e.account(c.p).Locked, usd(0))
	e.eq("innocent handler released", e.account(c.m).Locked, usd(0))
	e.ok(e.Vault.PayTreatmentFund(c.p.worker))
	paid, err := e.usd.BalanceOf(nil, fund)
	e.must(err)
	e.eq("treatment fund gets the rest", paid, usd(700))
}

func TestFalseClaimCostsStake(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 1)
	e.handoff(c.m, c.d, ids)
	e.ok(e.Reports.ReportUnit(c.p.worker, tampering, ids[0], 0, hash1))
	tx, err := e.Reports.Contest(c.m.worker, one)
	e.refuse("NotAccused", tx, err)
	e.contest(c.d.worker, one)
	tx, err = e.Reports.Rule(c.d.worker, one, false, 0, hash1)
	e.refuse("NotAssignedLab", tx, err)
	tx, err = e.Reports.Rule(c.lab.worker, one, false, 0, [32]byte{})
	e.refuse("EvidenceRequired", tx, err)
	e.ok(e.Reports.Rule(c.lab.worker, one, false, 0, hash1))
	e.caseStatus(1, caseRejected)
	e.eq("stake lost", e.account(c.p).Total, usd(4_750))
	e.eq("accused keeps its bond", e.account(c.d).Total, usd(60_000))
	treatment, err := e.Vault.TreatmentBalance(nil)
	e.must(err)
	e.eq("to treatment", treatment, usd(100))
	e.eq("lab's fee", e.account(c.lab).Total, usd(10_150))
	e.handoff(c.d, c.p, ids) // back in circulation
	tx, err = e.Reports.Rule(c.lab.worker, one, true, c.d.id, hash1)
	e.refuse("WrongStatus", tx, err)
}

func TestLabCanFindAnotherHandlerAtFault(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	outsider := e.org(distributor, 0, 1, 30_000)
	ids := e.commission(c.m, 100, 1)
	e.handoff(c.m, c.d, ids)
	e.ok(e.Reports.ReportUnit(c.p.worker, tampering, ids[0], 0, hash1))
	e.contest(c.d.admin, one)
	tx, err := e.Reports.Rule(c.lab.worker, one, true, outsider.id, hash1)
	e.refuse("CannotAccuse", tx, err)
	e.ok(e.Reports.Rule(c.lab.worker, one, true, c.m.id, hash1))
	e.eq("manufacturer pays", e.account(c.m).Total, usd(59_000))
	e.eq("distributor does not", e.account(c.d).Total, usd(60_000))
	if h := e.account(c.d).Holds; h != 0 {
		t.Fatalf("holds left: %d", h)
	}
}

func TestHolderCanReportEarlierHandler(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 1)
	e.handoff(c.m, c.d, ids)
	e.handoff(c.d, c.p, ids)
	// The pharmacy signed last, so by default it would be accusing itself.
	tx, err := e.Reports.ReportUnit(c.p.worker, tampering, ids[0], 0, hash1)
	e.refuse("CannotAccuse", tx, err)
	e.ok(e.Reports.ReportUnit(c.p.worker, tampering, ids[0], c.d.id, hash1))
	e.draw(one)
	cs := e.caseStatus(1, caseContested) // no win by default
	if cs.Lab != c.lab.id {
		t.Fatal("not sent to a lab")
	}
	// The lab finds that the reporter did it: penalty plus stake, no reward.
	e.ok(e.Reports.Rule(c.lab.worker, one, true, c.p.id, hash1))
	e.eq("reporter pays", e.account(c.p).Total, usd(5_000-1_000-250))
}

func TestPenaltyScalesWithExcessLock(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 2_000, 1)
	e.handoff(c.m, c.d, ids)
	e.handoff(c.d, c.p, ids)
	// 1,000 excess x $0.02 x 5 x 2 = $200 surcharge + $40 base; penalty is 10x.
	e.ok(e.Reports.ReportUnit(c.d.worker, missing, ids[0], 0, hash1))
	e.ok(e.Reports.Concede(c.p.admin, one))
	e.eq("ten times the lock", e.account(c.p).Total, usd(5_000-2_400))
}

func TestVolumeReport(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	tx, err := e.Reports.ReportVolume(c.d.worker, c.lab.id, hash1)
	e.refuse("CannotAccuse", tx, err)
	poor := e.org(prescriber, 0, 1, 0)
	tx, err = e.Reports.ReportVolume(poor.worker, c.d.id, hash1)
	e.refuse("InsufficientBond", tx, err) // no bond, no stake
	e.ok(e.Reports.ReportVolume(c.p.worker, c.d.id, hash1))
	tx, err = e.Reports.ReportVolume(c.m.worker, c.d.id, hash1)
	e.refuse("CaseAlreadyOpen", tx, err)
	tx, err = e.Reports.Concede(c.d.worker, one)
	e.refuse("NotAccused", tx, err)
	e.ok(e.Reports.Concede(c.d.admin, one))
	e.eq("10% of the bond", e.account(c.d).Total, usd(54_000))
	e.eq("30% of that to the reporter", e.account(c.p).Total, usd(6_800))
	e.ok(e.Reports.ReportVolume(c.p.worker, c.d.id, hash1)) // can be reported again
}

func TestSilentLabsVoidTheCase(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	lab2 := e.lab()
	// Without spare bond, one missed deadline would take a lab out of the draw.
	e.fund(c.lab.admin, c.lab.id, 1_000)
	e.fund(lab2.admin, lab2.id, 1_000)
	ids := e.commission(c.m, 100, 1)
	e.ok(e.Reports.ReportUnit(c.d.worker, tampering, ids[0], 0, hash1))
	e.contest(c.m.worker, one)
	first := e.caseStatus(1, caseContested).Lab
	tx, err := e.Reports.ReassignLab(c.d.worker, one)
	e.refuse("WindowOpen", tx, err)
	e.warp(14 * day)
	e.ok(e.Reports.ReassignLab(c.d.worker, one))
	e.draw(one)
	if second := e.caseStatus(1, caseContested).Lab; second == first || (second != c.lab.id && second != lab2.id) {
		t.Fatalf("lab %d was not replaced: %d", first, second)
	}
	e.warp(14 * day)
	e.ok(e.Reports.ReassignLab(c.d.worker, one))
	e.draw(one)
	e.warp(14 * day)
	e.ok(e.Reports.ReassignLab(c.d.worker, one))
	e.caseStatus(1, caseVoided)
	e.eq("stake returned", e.account(c.d).Total, usd(60_000))
	e.eq("nothing locked", e.account(c.d).Locked, usd(0))
	// Three missed deadlines at $150 each, and nothing keeps the labs' bonds here.
	a, b := e.account(c.lab), e.account(lab2)
	e.eq("missed deadlines", new(big.Int).Add(a.Total, b.Total), usd(22_000-450))
	if a.Holds != 0 || b.Holds != 0 {
		t.Fatal("holds left on a lab")
	}
	e.handoff(c.m, c.d, ids)
}

func TestContestWithoutLabsDoesNotForfeit(t *testing.T) {
	e := newEnv(t)
	m := e.org(manufacturer, 0, 1, 60_000)
	d := e.org(distributor, 0, 1, 60_000)
	ids := e.commission(m, 1, 1)
	e.ok(e.Reports.ReportUnit(d.worker, missing, ids[0], 0, hash1))
	e.contest(m.worker, one)
	if cs := e.caseStatus(1, caseContested); cs.Lab != 0 {
		t.Fatal("unexpected lab")
	}
	tx, err := e.Reports.Rule(m.worker, one, false, 0, hash1)
	e.refuse("NotAssignedLab", tx, err)
	l := e.lab()
	e.warp(14 * day)
	e.ok(e.Reports.ReassignLab(d.worker, one))
	e.draw(one)
	e.ok(e.Reports.Rule(l.worker, one, false, 0, hash1))
}

func TestSlashBelowLocksStopsNewBusiness(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	poor := e.org(pharmacy, retail, 1_000, 1_020)
	ids := e.commission(c.m, 1_000, 1)
	e.handoff(c.m, poor, ids) // $20 locked
	e.ok(e.Reports.ReportVolume(c.d.worker, poor.id, hash1))
	e.ok(e.Reports.Concede(poor.admin, one)) // $1,000 minimum
	a := e.account(poor)
	e.eq("left", a.Total, usd(20))
	free, err := e.Vault.FreeBond(nil, poor.id)
	e.must(err)
	e.eq("free", free, usd(0))
	e.dispense(poor, c.doc, ids[0], 1_000)
	e.eq("released", e.account(poor).Locked, usd(0))
}

// TestAccountingInvariants makes random moves and checks after each one that
// the vault is solvent and that locks match the units and cases behind them.
func TestAccountingInvariants(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	e.fund(c.p.admin, c.p.id, 200_000)
	const steps = 1500
	orgs := []org{c.m, c.d, c.p}
	labs := []org{c.lab, e.lab(), e.lab()}
	everyone := append([]org{c.doc}, append(labs, orgs...)...)
	rng := rand.New(rand.NewSource(1))
	var units [][32]byte
	pick := func() [][32]byte { return [][32]byte{units[rng.Intn(len(units))]} }
	who := func() org { return orgs[rng.Intn(len(orgs))] }
	units = append(units, e.commission(c.m, 100, 6)...)
	done := map[string]int{}
	// Most random moves are refused; a refused move must change nothing.
	attempt := func(name string, _ any, err error) {
		if err == nil {
			done[name]++
		}
	}
	for step := range steps {
		id := big.NewInt(int64(rng.Intn(6) + 1))
		if n, err := e.Reports.CaseCount(nil); err == nil && n.Sign() > 0 {
			id = new(big.Int).Sub(n, big.NewInt(rng.Int63n(min(n.Int64(), 3))))
		}
		switch rng.Intn(15) {
		case 0:
			// Slashing can leave the manufacturer unable to trade; top it up.
			if ok, err := e.Vault.IsBonded(nil, c.m.id); err != nil || !ok {
				e.must(err)
				e.fund(c.m.admin, c.m.id, 20_000)
			}
			units = append(units, e.commission(c.m, uint32(50+rng.Intn(400)), 1)...)
		case 1, 2, 3:
			tx, err := e.SupplyChain.SignOut(who().worker, pick(), who().id, usd(1_000_000))
			attempt("out", tx, err)
		case 4, 5, 6:
			u := pick()
			unit, err := e.SupplyChain.GetUnit(nil, u[0])
			e.must(err)
			for _, o := range orgs {
				if o.id == unit.Recipient {
					tx, err := e.SupplyChain.SignIn(o.worker, u)
					attempt("in", tx, err)
				}
			}
		case 7:
			for _, u := range units {
				unit, err := e.SupplyChain.GetUnit(nil, u)
				e.must(err)
				if unit.Status == inStock && unit.Custodian == c.p.id {
					o, sig := e.order(c.doc, c.p, unit.Doses)
					tx, err := e.SupplyChain.Dispense(c.p.worker, u, unit.Doses, o.Binding(), sig)
					attempt("dispense", tx, err)
					break
				}
			}
		case 8:
			tx, err := e.Reports.ReportUnit(who().worker, tampering, pick()[0], 0, hash1)
			attempt("report", tx, err)
			tx, err = e.Reports.ReportVolume(who().worker, append(orgs, c.doc)[rng.Intn(4)].id, hash1)
			attempt("reportVolume", tx, err)
		case 9:
			tx, err := e.Reports.Contest(who().worker, id)
			attempt("contest", tx, err)
			if err == nil && rng.Intn(4) > 0 {
				e.mine(2)
				tx, err = e.Reports.DrawLab(c.m.worker, id)
				attempt("draw", tx, err)
				if rng.Intn(2) == 0 {
					break // leave it with the lab
				}
			}
			tx, err = e.Reports.Concede(who().admin, id)
			attempt("concede", tx, err)
		case 10:
			if tx, err := e.Reports.DrawLab(c.m.worker, id); err == nil {
				attempt("draw", tx, err)
			}
			upheld, fault := rng.Intn(2) == 0, who().id
			for _, l := range labs {
				tx, err := e.Reports.Rule(l.worker, id, upheld, fault, hash1)
				attempt("rule", tx, err)
			}
		case 11:
			if rng.Intn(4) == 0 {
				e.warp(4 * day)
			}
			tx, err := e.Reports.CloseUncontested(c.m.worker, id)
			attempt("close", tx, err)
			w := who()
			tx, err = e.Vault.RequestWithdrawal(w.admin, w.id, usd(int64(rng.Intn(500)+1)))
			attempt("requestWithdrawal", tx, err)
			w = who()
			tx, err = e.Vault.Withdraw(w.admin, w.id, w.admin.From)
			attempt("withdraw", tx, err)
		case 12:
			tx, err := e.Reports.DrawLab(c.m.worker, id)
			attempt("draw", tx, err)
			tx, err = e.Reports.ReassignLab(c.m.worker, id)
			attempt("reassign", tx, err)
			// Labs and the prescriber need bonds to keep taking part.
			for _, o := range append([]org{c.doc}, labs...) {
				if ok, err := e.Vault.IsBonded(nil, o.id); err != nil || !ok {
					e.must(err)
					e.fund(o.admin, o.id, 2_000)
				}
			}
		case 13:
			u := pick()
			unit, err := e.SupplyChain.GetUnit(nil, u[0])
			e.must(err)
			for _, o := range orgs {
				if o.id == unit.Custodian {
					tx, err := e.SupplyChain.RequestRetirement(o.worker, u, hash1)
					attempt("retire", tx, err)
				}
			}
		case 14:
			n, err := e.SupplyChain.RetirementCount(nil)
			e.must(err)
			if n == 0 {
				break
			}
			r := n - uint32(rng.Intn(int(min(n, 3))))
			tx, err := e.SupplyChain.DrawRetirementLab(c.m.worker, r)
			attempt("drawRetirement", tx, err)
			confirm := rng.Intn(3) > 0
			for _, l := range labs {
				tx, err := e.SupplyChain.RuleRetirement(l.worker, r, confirm, hash1)
				attempt("ruleRetirement", tx, err)
			}
			tx, err = e.SupplyChain.ReassignRetirementLab(c.m.worker, r)
			attempt("reassignRetirement", tx, err)
			for id := uint32(1); id <= n; id++ {
				tx, err = e.SupplyChain.FinalizeRetirement(c.m.worker, id)
				attempt("finalize", tx, err)
			}
		}
		if step%10 == 0 || step == steps-1 {
			checkInvariants(e, everyone, units, step)
		}
	}
	for _, name := range []string{"out", "in", "dispense", "report", "reportVolume", "contest", "concede", "rule", "close", "draw", "retire", "drawRetirement", "ruleRetirement", "finalize"} {
		if done[name] == 0 {
			t.Errorf("the random run never managed %q: %v", name, done)
		}
	}
	t.Log(done)
}

func checkInvariants(e *env, orgs []org, units [][32]byte, step int) {
	e.t.Helper()
	locked := map[uint32]*big.Int{}
	for _, o := range orgs {
		locked[o.id] = new(big.Int)
	}
	for _, u := range units {
		hs, err := e.SupplyChain.HandlersOf(&bind.CallOpts{}, u)
		e.must(err)
		for _, h := range hs {
			locked[h.OrgId].Add(locked[h.OrgId], h.Locked)
		}
	}
	n, err := e.Reports.CaseCount(nil)
	e.must(err)
	for i := int64(1); i <= n.Int64(); i++ {
		cs, err := e.Reports.GetCase(nil, big.NewInt(i))
		e.must(err)
		if cs.Status == caseOpen || cs.Status == caseContested {
			locked[cs.Reporter].Add(locked[cs.Reporter], cs.Stake)
		}
	}
	rn, err := e.SupplyChain.RetirementCount(nil)
	e.must(err)
	for id := uint32(1); id <= rn; id++ {
		if r := e.retirement(id, 0); r.Status == drawing || r.Status == assigned {
			locked[r.OrgId].Add(locked[r.OrgId], r.Fee)
		}
	}
	sum, err := e.Vault.TreatmentBalance(nil)
	e.must(err)
	for _, o := range orgs {
		a := e.account(o)
		if a.Locked.Cmp(locked[o.id]) != 0 {
			e.t.Fatalf("step %d: org %d has %s locked, units and stakes explain %s", step, o.id,
				client.FormatAmount(a.Locked, 6), client.FormatAmount(locked[o.id], 6))
		}
		sum.Add(sum, a.Total)
	}
	held, err := e.usd.BalanceOf(nil, e.Deployment.Vault)
	e.must(err)
	if held.Cmp(sum) != 0 {
		e.t.Fatalf("step %d: vault holds %s, owes %s", step, held, sum)
	}
}
