package contracts_test

import (
	"context"
	"testing"

	"blockpharma/client"
)

func (e *env) usage(ph org) int64 {
	e.t.Helper()
	st, err := e.Policy.Status(nil, ph.id)
	e.must(err)
	return st.Usage.Int64()
}

// labs returns the one with the given ID first and the others after it.
func (e *env) find(id uint32, all ...org) (found org, others []org) {
	e.t.Helper()
	for _, o := range all {
		if o.id == id {
			found = o
		} else {
			others = append(others, o)
		}
	}
	if found.id == 0 {
		e.t.Fatalf("no lab %d", id)
	}
	return found, others
}

// --- drawing a lab ---

func TestLabDrawUsesAFutureBlock(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	e.ok(e.Reports.ReportVolume(c.p.worker, c.d.id, hash1))
	tx, err := e.Reports.DrawLab(e.gov, one)
	e.refuse("WrongStatus", tx, err)
	e.ok(e.Reports.Contest(c.d.worker, one))
	head, err := e.backend.BlockNumber(context.Background())
	e.must(err)
	cs := e.caseStatus(1, caseContested)
	if cs.Lab != 0 || cs.DrawBlock <= head-1 {
		t.Fatalf("lab %d, draw block %d, head %d", cs.Lab, cs.DrawBlock, head)
	}
	tx, err = e.Reports.ReassignLab(c.p.worker, one)
	e.refuse("DrawPending", tx, err)
	e.draw(one)
	if e.caseStatus(1, caseContested).Lab != c.lab.id {
		t.Fatal("lab not drawn")
	}
	tx, err = e.Reports.DrawLab(e.gov, one)
	e.refuse("NoDrawPending", tx, err)
}

func TestStaleCaseDrawStartsAgain(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	e.ok(e.Reports.ReportVolume(c.p.worker, c.d.id, hash1))
	e.ok(e.Reports.Contest(c.d.worker, one))
	before := e.caseStatus(1, caseContested).DrawBlock
	e.mine(260)
	e.ok(e.Reports.DrawLab(e.gov, one))
	cs := e.caseStatus(1, caseContested)
	if cs.Lab != 0 || cs.DrawBlock <= before || cs.LabAttempts != 0 {
		t.Fatalf("no new draw: %+v", cs)
	}
	e.draw(one)
	e.ok(e.Reports.Rule(c.lab.worker, one, false, 0, hash1))
}

func TestLabNeverJudgesItsOwnReport(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	e.fund(c.lab.admin, c.lab.id, 1_000)
	e.ok(e.Reports.ReportVolume(c.lab.worker, c.d.id, hash1))
	e.contest(c.d.worker, one)
	if got := e.caseStatus(1, caseContested).Lab; got != 0 {
		t.Fatalf("drew lab %d", got)
	}
	other := e.lab()
	e.warp(14 * day)
	e.ok(e.Reports.ReassignLab(e.gov, one))
	e.draw(one)
	if got := e.caseStatus(1, caseContested).Lab; got != other.id {
		t.Fatalf("drew lab %d, want %d", got, other.id)
	}
}

func TestOnlyActiveBondedLabsAreDrawn(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	e.ok(e.Registry.SetSuspended(e.gov, c.lab.id, true))
	e.org(lab, 0, 0, 9_999)
	good := e.lab()
	e.ok(e.Reports.ReportVolume(c.p.worker, c.d.id, hash1))
	e.contest(c.d.worker, one)
	if got := e.caseStatus(1, caseContested).Lab; got != good.id {
		t.Fatalf("drew lab %d, want %d", got, good.id)
	}
	// An assigned lab cannot take its bond and leave.
	e.ok(e.Vault.RequestWithdrawal(good.admin, good.id, usd(10_000)))
	e.warp(14 * day)
	tx, err := e.Vault.Withdraw(good.admin, good.id, good.admin.From)
	e.refuse("ClaimsOpen", tx, err)
	e.ok(e.Reports.Rule(good.worker, one, false, 0, hash1))
	e.ok(e.Vault.Withdraw(good.admin, good.id, good.admin.From))
}

func TestLabFeeIsTheSameEitherWay(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	e.ok(e.Reports.ReportVolume(c.p.worker, c.d.id, hash1))
	e.contest(c.d.worker, one)
	e.ok(e.Reports.Rule(c.lab.worker, one, true, c.d.id, hash1))
	e.eq("fee when upheld", e.account(c.lab).Total, usd(10_150))
	e.eq("reporter's share is untouched", e.account(c.p).Total, usd(5_000+1_800))
	treatment, err := e.Vault.TreatmentBalance(nil)
	e.must(err)
	e.eq("treatment gets the rest", treatment, usd(6_000-1_800-150))
}

// --- retirement ---

func TestRetirement(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 2)
	e.handoff(c.m, c.d, ids)
	tx, err := e.SupplyChain.RequestRetirement(c.m.worker, ids, hash1)
	e.refuse("NotCustodian", tx, err)
	tx, err = e.SupplyChain.RequestRetirement(c.d.worker, [][32]byte{ids[0], ids[0]}, hash1)
	e.refuse("WrongStatus", tx, err)
	r := e.retire(c.d, ids)
	e.eq("fee locked", e.account(c.d).Locked, usd(154))
	tx, err = e.SupplyChain.RuleRetirement(c.d.worker, r, true, hash1)
	e.refuse("NotAssignedLab", tx, err)
	e.ok(e.SupplyChain.RuleRetirement(c.lab.worker, r, true, hash1))
	e.eq("fee paid", e.account(c.lab).Total, usd(10_150))
	e.eq("by the holder", e.account(c.d).Total, usd(59_850))
	e.eq("bonds stay locked", e.account(c.m).Locked, usd(4))
	e.unitStatus(ids[0], retirementConfirmed)
	tx, err = e.SupplyChain.FinalizeRetirement(c.d.worker, r)
	e.refuse("TooEarly", tx, err)
	e.warp(14 * day)
	e.ok(e.SupplyChain.FinalizeRetirement(c.d.worker, r))
	e.unitStatus(ids[1], retired)
	e.eq("manufacturer released", e.account(c.m).Locked, usd(0))
	e.eq("distributor released", e.account(c.d).Locked, usd(0))
	tx, err = e.SupplyChain.FinalizeRetirement(c.d.worker, r)
	e.refuse("NothingToFinalize", tx, err)
}

func TestHolderCannotShopForALab(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	all := []org{c.lab, e.lab(), e.lab(), e.lab()}
	ids := e.commission(c.m, 100, 2)
	first := e.retire(c.m, ids[:1])
	l, others := e.find(e.retirement(first, assigned).Lab, all...)
	tx, err := e.SupplyChain.RuleRetirement(others[0].worker, first, true, hash1)
	e.refuse("NotAssignedLab", tx, err)
	e.ok(e.SupplyChain.RuleRetirement(l.worker, first, false, hash1))
	e.unitStatus(ids[0], inStock)

	// Asking again goes straight back to the same lab, without a draw.
	for range 3 {
		e.ok(e.SupplyChain.RequestRetirement(c.m.worker, ids[:1], hash1))
		id, err := e.SupplyChain.RetirementCount(nil)
		e.must(err)
		if got := e.retirement(id, assigned).Lab; got != l.id {
			t.Fatalf("moved from lab %d to %d", l.id, got)
		}
		e.ok(e.SupplyChain.RuleRetirement(l.worker, id, false, hash1))
	}
	// Nor can other units ride along to a lab the holder already knows.
	tx, err = e.SupplyChain.RequestRetirement(c.m.worker, ids, hash1)
	e.refuse("DifferentLabs", tx, err)
}

func TestLapsedRetirementDrawNeedsGovernance(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 1)
	e.ok(e.SupplyChain.RequestRetirement(c.m.worker, ids, hash1))
	e.mine(2)
	tx, err := e.SupplyChain.AssignLapsedRetirement(e.gov, 1, c.lab.id)
	e.refuse("DrawNotLapsed", tx, err)
	e.mine(260)
	tx, err = e.SupplyChain.DrawRetirementLab(c.m.worker, 1)
	e.refuse("DrawLapsed", tx, err)
	tx, err = e.SupplyChain.AssignLapsedRetirement(c.m.worker, 1, c.lab.id)
	e.refuse("OwnableUnauthorizedAccount", tx, err)
	tx, err = e.SupplyChain.AssignLapsedRetirement(e.gov, 1, c.d.id)
	e.refuse("WrongRole", tx, err)
	e.ok(e.SupplyChain.AssignLapsedRetirement(e.gov, 1, c.lab.id))
	e.ok(e.SupplyChain.RuleRetirement(c.lab.worker, 1, true, hash1))
}

func TestSilentRetirementLabIsReplaced(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	lab2 := e.lab()
	ids := e.commission(c.m, 100, 1)
	r := e.retire(c.m, ids)
	l, others := e.find(e.retirement(r, assigned).Lab, c.lab, lab2)
	tx, err := e.SupplyChain.ReassignRetirementLab(c.m.worker, r)
	e.refuse("TooEarly", tx, err)
	e.warp(14 * day)
	e.ok(e.SupplyChain.ReassignRetirementLab(c.m.worker, r))
	e.eq("missed deadline", e.account(l).Total, usd(9_850))
	if e.account(l).Holds != 0 {
		t.Fatal("hold left")
	}
	e.mine(2)
	e.ok(e.SupplyChain.DrawRetirementLab(c.m.worker, r))
	if got := e.retirement(r, assigned).Lab; got != others[0].id {
		t.Fatalf("drew lab %d, want %d", got, others[0].id)
	}
	u, err := e.SupplyChain.GetUnit(nil, ids[0])
	e.must(err)
	if u.RetirementLab != others[0].id {
		t.Fatal("unit still tied to the silent lab")
	}
}

func TestReportTakesUnitOutOfItsRequest(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 2)
	r := e.retire(c.m, ids)
	e.ok(e.Reports.ReportUnit(c.d.worker, missing, ids[0], 0, hash1))
	e.ok(e.SupplyChain.RuleRetirement(c.lab.worker, r, true, hash1))
	e.unitStatus(ids[0], inStock)
	e.unitStatus(ids[1], retirementConfirmed)
}

func TestFalseRetirementCostsHolderAndLab(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	all := []org{c.lab, e.lab()}
	ids := e.commission(c.m, 100, 2)
	r := e.retire(c.m, ids)
	l, others := e.find(e.retirement(r, assigned).Lab, all...)
	e.ok(e.SupplyChain.RuleRetirement(l.worker, r, true, hash1))

	e.ok(e.Reports.ReportUnit(c.d.worker, missing, ids[0], 0, hash1))
	e.contest(c.m.worker, one)
	if got := e.caseStatus(1, caseContested).Lab; got != others[0].id {
		t.Fatalf("drew lab %d, want %d", got, others[0].id)
	}
	e.warp(14 * day)
	e.ok(e.SupplyChain.FinalizeRetirement(c.m.worker, r)) // the other unit only
	e.unitStatus(ids[0], retirementConfirmed)
	e.unitStatus(ids[1], retired)
	e.ok(e.Reports.Rule(others[0].worker, one, true, c.m.id, hash1))
	e.unitStatus(ids[0], condemned)
	e.eq("holder pays", e.account(c.m).Total, usd(60_000-150-1_000))
	e.eq("first lab pays", e.account(l).Total, usd(10_000+150-1_000))
	e.eq("second lab is paid", e.account(others[0]).Total, usd(10_150))
}

func TestRejectedChallengeLetsRetirementFinish(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	all := []org{c.lab, e.lab()}
	ids := e.commission(c.m, 100, 1)
	r := e.retire(c.m, ids)
	l, others := e.find(e.retirement(r, assigned).Lab, all...)
	e.ok(e.SupplyChain.RuleRetirement(l.worker, r, true, hash1))
	e.ok(e.Reports.ReportUnit(c.d.worker, missing, ids[0], 0, hash1))
	e.contest(c.m.worker, one)
	e.ok(e.Reports.Rule(others[0].worker, one, false, 0, hash1))
	e.warp(14 * day)
	e.ok(e.SupplyChain.FinalizeRetirement(c.m.worker, r))
	e.unitStatus(ids[0], retired)
	e.eq("lab keeps its bond", e.account(l).Total, usd(10_150))
}

func TestConcededChallengeDoesNotCostTheLab(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 1)
	r := e.retire(c.m, ids)
	e.ok(e.SupplyChain.RuleRetirement(c.lab.worker, r, true, hash1))
	e.ok(e.Reports.ReportUnit(c.d.worker, missing, ids[0], 0, hash1))
	e.ok(e.Reports.Concede(c.m.admin, one))
	e.eq("lab", e.account(c.lab).Total, usd(10_150))
}

func TestLabLeavingCannotConfirm(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	r := e.retire(c.m, e.commission(c.m, 100, 1))
	e.ok(e.Vault.RequestWithdrawal(c.lab.admin, c.lab.id, usd(1)))
	tx, err := e.SupplyChain.RuleRetirement(c.lab.worker, r, true, hash1)
	e.refuse("NotOperational", tx, err)
	e.ok(e.SupplyChain.RuleRetirement(c.lab.worker, r, false, hash1))
}

func TestChallengeWindowFitsInWithdrawalDelay(t *testing.T) {
	e := newEnv(t)
	cfg := client.DefaultConfig()
	cfg.Token, cfg.TreatmentFund, cfg.TermsHash = e.Deployment.Token, fund, terms
	cfg.ChallengeWindowSeconds = cfg.WithdrawalDelaySeconds + 1
	if _, err := client.Deploy(context.Background(), e.gov, e.backend, 1337, cfg); err == nil {
		t.Fatal("deployed with a challenge window labs can outrun")
	}
	rules, err := e.SupplyChain.RetirementRules(nil)
	e.must(err)
	rules.ChallengeWindow = cfg.ChallengeWindowSeconds
	tx, err := e.SupplyChain.SetRetirementRules(e.gov, rules)
	e.refuse("InvalidParameter", tx, err)
}

// --- prescribers ---

func TestPrescriberNeedsABond(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	bare := e.org(prescriber, 0, 1_000, 1_249)
	ids := e.commission(c.m, 100, 1)
	e.handoff(c.m, c.p, ids)
	o, sig := e.order(bare, c.p, 100)
	tx, err := e.SupplyChain.Dispense(c.p.worker, ids[0], 100, o.Binding(), sig)
	e.refuse("PrescriberNotBonded", tx, err)
	e.fund(bare.admin, bare.id, 1) // half the minimum is enough
	e.ok(e.SupplyChain.Dispense(c.p.worker, ids[0], 100, o.Binding(), sig))
}

func TestPrescriberCanBeReported(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 1)
	e.handoff(c.m, c.p, ids)
	e.ok(e.Reports.ReportVolume(c.p.worker, c.doc.id, hash1))
	e.ok(e.Reports.Concede(c.doc.admin, one))
	e.eq("minimum penalty", e.account(c.doc).Total, usd(1_500))
	e.dispense(c.p, c.doc, ids[0], 100) // one penalty does not cut patients off
}

func TestExcessPrescribingDoesNotRaiseTheLevel(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	mill := e.org(prescriber, 0, 300, 2_500)
	ids := e.commission(c.m, 1_000, 1)
	e.handoff(c.m, c.p, ids)
	e.dispense(c.p, mill, ids[0], 200)
	e.dispense(c.p, mill, ids[0], 800)
	p, err := e.Policy.PrescriberStatus(nil, mill.id)
	e.must(err)
	if p.Prescribed != 1_000 || p.Approved != 300 {
		t.Fatalf("%+v", p)
	}
	st, err := e.Policy.Status(nil, c.p.id)
	e.must(err)
	if st.Dispensed != 300 {
		t.Fatalf("counted %d doses, want 300", st.Dispensed)
	}
	e.warp(30 * day)
	st, err = e.Policy.Status(nil, c.p.id)
	e.must(err)
	if st.Expected.Int64() != 900 {
		t.Fatalf("level %s, want 900", st.Expected)
	}
	p, err = e.Policy.PrescriberStatus(nil, mill.id)
	e.must(err)
	if p.Prescribed != 0 {
		t.Fatal("count did not restart")
	}
}

// --- returns ---

func TestReturnsDoNotCountAsReceived(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 500, 2)
	e.handoff(c.m, c.d, ids)
	e.handoff(c.d, c.p, ids)
	e.ok(e.SupplyChain.SignOut(c.p.worker, ids[:1], c.d.id, usd(0)))
	if got := e.usage(c.p); got != 1_000 {
		t.Fatalf("usage %d before the distributor signs", got)
	}
	e.ok(e.SupplyChain.SignIn(c.d.worker, ids[:1]))
	if got := e.usage(c.p); got != 500 {
		t.Fatalf("usage %d after one return", got)
	}
	e.handoff(c.d, c.p, ids[:1])
	e.eq("no surcharge on the second delivery", e.account(c.p).Locked, usd(20))

	// Next period, a return comes off the period the doses arrived in.
	e.warp(30 * day)
	e.handoff(c.p, c.d, ids[:1])
	if got := e.usage(c.p); got < 499 || got > 500 {
		t.Fatalf("usage %d after a return across the boundary", got)
	}
	// Much later the receipt no longer counts, and the return changes nothing.
	e.warp(90 * day)
	e.handoff(c.p, c.d, ids[1:])
	if got := e.usage(c.p); got != 0 {
		t.Fatalf("usage %d after an old return", got)
	}
}
