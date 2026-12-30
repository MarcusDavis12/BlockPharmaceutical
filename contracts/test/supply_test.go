package contracts_test

import (
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"

	"blockpharma/client"
)

func TestBondsUnlockOnlyWhenDispensed(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 1)
	e.handoff(c.m, c.d, ids)
	e.handoff(c.d, c.p, ids)
	all := []org{c.m, c.d, c.p}
	for _, o := range all {
		e.eq("locked while in stock", e.account(o).Locked, usd(2))
	}
	e.dispense(c.p, c.doc, ids[0], 60)
	for _, o := range all {
		e.eq("locked while partly dispensed", e.account(o).Locked, usd(2))
	}
	tx, err := e.SupplyChain.SignOut(c.p.worker, ids, c.d.id, usd(0))
	e.refuse("UnitOpened", tx, err)
	e.dispense(c.p, c.doc, ids[0], 40)
	e.unitStatus(ids[0], dispensed)
	for _, o := range all {
		e.eq("released", e.account(o).Locked, usd(0))
	}
	o, sig := e.order(c.doc, c.p, 1)
	tx, err = e.SupplyChain.Dispense(c.p.worker, ids[0], 1, o.Binding(), sig)
	e.refuse("WrongStatus", tx, err)
}

func TestHandoffRules(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 2)
	one := ids[:1]

	tx, err := e.SupplyChain.Commission(c.d.worker, ndc, 1, [][32]byte{hash1})
	e.refuse("WrongRole", tx, err)
	tx, err = e.SupplyChain.Commission(c.m.worker, ndc, 1, [][32]byte{client.SerialHash("1")})
	e.refuse("UnitExists", tx, err)
	tx, err = e.SupplyChain.SignOut(c.d.worker, one, c.p.id, usd(0))
	e.refuse("NotCustodian", tx, err)
	tx, err = e.SupplyChain.SignOut(c.m.worker, one, c.lab.id, usd(0))
	e.refuse("RouteNotAllowed", tx, err)
	tx, err = e.SupplyChain.SignOut(c.m.worker, one, c.m.id, usd(0))
	e.refuse("RouteNotAllowed", tx, err)
	tx, err = e.SupplyChain.SignOut(c.m.worker, nil, c.d.id, usd(0))
	e.refuse("BadBatch", tx, err)

	e.ok(e.SupplyChain.SignOut(c.m.worker, one, c.d.id, usd(0)))
	tx, err = e.SupplyChain.SignIn(c.p.worker, one)
	e.refuse("NotRecipient", tx, err)
	tx, err = e.SupplyChain.EndHandoff(c.p.worker, one)
	e.refuse("NotRecipient", tx, err)
	e.ok(e.SupplyChain.EndHandoff(c.d.worker, one)) // recipient refuses
	u, err := e.SupplyChain.GetUnit(nil, one[0])
	e.must(err)
	if u.Custodian != c.m.id || u.Status != inStock {
		t.Fatal("refused unit did not go back to the sender")
	}
	e.eq("refusing costs nothing", e.account(c.d).Locked, usd(0))

	// Duplicate IDs in one batch fail rather than double count.
	tx, err = e.SupplyChain.SignOut(c.m.worker, [][32]byte{one[0], one[0]}, c.d.id, usd(0))
	e.refuse("WrongStatus", tx, err)

	e.ok(e.Registry.SetSuspended(e.gov, c.d.id, true))
	tx, err = e.SupplyChain.SignOut(c.m.worker, one, c.d.id, usd(0))
	e.refuse("NotOperational", tx, err)
	e.ok(e.Registry.SetSuspended(e.gov, c.d.id, false))

	// Returns go back up without a second lock.
	e.handoff(c.m, c.d, one)
	e.handoff(c.d, c.p, one)
	e.handoff(c.p, c.d, one)
	e.handoff(c.d, c.m, one)
	e.eq("one lock per handler", e.account(c.d).Locked, usd(2))
	e.eq("two units", e.account(c.m).Locked, usd(4))
}

func TestUnbondedCompanyCannotTrade(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	bare := e.org(pharmacy, retail, 1_000, 999)
	ids := e.commission(c.m, 100, 1)
	tx, err := e.SupplyChain.SignOut(c.m.worker, ids, bare.id, usd(0))
	e.refuse("NotOperational", tx, err)
}

func TestExcessVolumeCostsBothSides(t *testing.T) {
	e := newEnv(t)
	c := e.chain() // pharmacy expected level: 1,000 doses
	e.fund(c.p.admin, c.p.id, 1_000_000)
	normal := e.commission(c.m, 1_000, 1)
	e.handoff(c.m, c.d, normal)
	e.handoff(c.d, c.p, normal)
	e.eq("no surcharge at the level", e.account(c.p).Locked, usd(20))

	extra := e.commission(c.m, 1_000, 1)
	e.handoff(c.m, c.d, extra)
	e.ok(e.SupplyChain.SignOut(c.d.worker, extra, c.p.id, usd(199)))
	tx, err := e.SupplyChain.SignIn(c.p.worker, extra)
	e.refuse("SurchargeAboveLimit", tx, err)
	e.ok(e.SupplyChain.EndHandoff(c.p.worker, extra))
	e.handoff(c.d, c.p, extra)
	// 1,000 excess doses x $0.02 x 5 x (2,000 used / 1,000 expected) = $200.
	e.eq("pharmacy", e.account(c.p).Locked, usd(240))
	e.eq("shipper", e.account(c.d).Locked, usd(240))
	e.eq("manufacturer is not charged", e.account(c.m).Locked, usd(40))

	// The refused attempt above must not have counted as volume.
	st, err := e.Policy.Status(nil, c.p.id)
	e.must(err)
	if st.Usage.Int64() != 2_000 || st.Expected.Int64() != 1_000 {
		t.Fatalf("usage %s, expected %s", st.Usage, st.Expected)
	}
}

func TestHospiceException(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	h := e.org(pharmacy, hospice, 1_000, 5_000)
	ids := e.commission(c.m, 1_000, 3)
	e.handoff(c.m, h, ids)
	e.eq("three times the level without surcharge", e.account(h).Locked, usd(60))
}

func TestExpectedLevelRule(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	expected := func() int64 {
		st, err := e.Policy.Status(nil, c.p.id)
		e.must(err)
		return st.Expected.Int64()
	}
	month := 30 * 24 * time.Hour
	ids := e.commission(c.m, 1_000, 1)
	e.handoff(c.m, c.p, ids)
	st, err := e.Policy.Status(nil, c.p.id)
	e.must(err)
	if st.Usage.Int64() != 1_000 {
		t.Fatal("usage", st.Usage)
	}
	e.dispense(c.p, c.doc, ids[0], 1_000)
	e.warp(month)
	if got := expected(); got != 1_100 {
		t.Fatalf("growth is capped at 10%%: got %d", got)
	}
	// Half way into the next period, half of last period's receipts still count.
	e.warp(month / 2)
	st, err = e.Policy.Status(nil, c.p.id)
	e.must(err)
	if u := st.Usage.Int64(); u < 499 || u > 501 {
		t.Fatalf("sliding usage: %d", u)
	}
	e.warp(month / 2)
	if got := expected(); got != 990 {
		t.Fatalf("falls 10%% with nothing dispensed: got %d", got)
	}
	e.warp(100 * month)
	if got := expected(); got != 500 {
		t.Fatalf("floor is half the approved volume: got %d", got)
	}
	e.ok(e.Registry.SetMonthlyDoses(e.gov, c.p.id, 4_000))
	if got := expected(); got != 2_000 {
		t.Fatalf("follows the approved volume: got %d", got)
	}
}

func TestPrescriptionChecks(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	other := e.org(pharmacy, retail, 1_000, 5_000)
	hosp := e.org(pharmacy, hospital, 1_000, 5_000)
	ids := e.commission(c.m, 100, 2)
	e.handoff(c.m, c.p, ids[:1])
	e.handoff(c.m, hosp, ids[1:])

	try := func(want string, ph org, unit [32]byte, doses uint32, edit func(*client.Order), signer org) {
		t.Helper()
		o, _ := e.order(c.doc, ph, 30)
		if edit != nil {
			edit(&o)
		}
		if signer.key == nil {
			signer = c.doc
		}
		digest, err := o.Digest(1337, e.Deployment.Prescriptions)
		e.must(err)
		sig, err := crypto.Sign(digest[:], signer.key)
		e.must(err)
		sig[64] += 27
		tx, err := e.SupplyChain.Dispense(ph.worker, unit, doses, o.Binding(), sig)
		if want == "" {
			e.ok(tx, err)
		} else {
			e.refuse(want, tx, err)
		}
	}
	u := ids[0]
	try("BadSignature", c.p, u, 1, nil, c.p)
	try("NotAPrescriber", c.p, u, 1, func(o *client.Order) { o.Prescriber = c.p.worker.From }, c.p)
	try("WrongPharmacy", c.p, u, 1, func(o *client.Order) { o.PharmacyID = other.id }, org{})
	try("WrongProduct", c.p, u, 1, func(o *client.Order) { o.ProductID = hash1 }, org{})
	try("NotValidNow", c.p, u, 1, func(o *client.Order) { o.ExpiresAt = o.ValidFrom + 1 }, org{})
	try("NotValidNow", c.p, u, 1, func(o *client.Order) { o.ValidFrom += 5000 }, org{})
	try("ValidityTooLong", c.p, u, 1, func(o *client.Order) { o.ExpiresAt += 181 * 86400 }, org{})
	try("ExceedsOrder", c.p, u, 31, nil, org{})
	try("NotAHospital", c.p, u, 1, func(o *client.Order) { o.Kind = client.KindHospitalOrder }, org{})
	try("NotEnoughDoses", c.p, u, 101, nil, org{})
	try("NotEnoughDoses", c.p, u, 0, nil, org{})
	try("", hosp, ids[1], 30, func(o *client.Order) { o.Kind = client.KindHospitalOrder }, org{})

	// An order cannot be reused past its dose count.
	o, sig := e.order(c.doc, c.p, 30)
	e.ok(e.SupplyChain.Dispense(c.p.worker, u, 20, o.Binding(), sig))
	tx, err := e.SupplyChain.Dispense(c.p.worker, u, 11, o.Binding(), sig)
	e.refuse("ExceedsOrder", tx, err)
	tx, err = e.Prescriptions.Revoke(c.p.worker, o.Binding())
	e.refuse("NotAPrescriber", tx, err)
	e.ok(e.Prescriptions.Revoke(c.doc.worker, o.Binding()))
	tx, err = e.SupplyChain.Dispense(c.p.worker, u, 10, o.Binding(), sig)
	e.refuse("IsRevoked", tx, err)

	// Only the supply chain contract can use up an order.
	tx, err = e.Prescriptions.Consume(c.p.worker, o.Binding(), sig, c.p.id, ndc, 1)
	e.refuse("NotSupplyChain", tx, err)

	// A removed prescriber's outstanding orders stop working.
	o, sig = e.order(c.doc, c.p, 5)
	e.ok(e.Registry.RemoveWorker(c.doc.admin, c.doc.worker.From))
	tx, err = e.SupplyChain.Dispense(c.p.worker, u, 5, o.Binding(), sig)
	e.refuse("NotAPrescriber", tx, err)
}

func TestPatientsServedWhenPharmacyBondFalls(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 2)
	e.handoff(c.m, c.p, ids[:1])
	e.ok(e.Vault.RequestWithdrawal(c.p.admin, c.p.id, usd(4_500)))
	tx, err := e.SupplyChain.SignOut(c.m.worker, ids[1:], c.p.id, usd(0))
	e.refuse("NotOperational", tx, err)
	e.dispense(c.p, c.doc, ids[0], 100)
}

func TestRetirement(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 100, 1)
	e.handoff(c.m, c.d, ids)
	tx, err := e.SupplyChain.ConfirmRetirement(c.lab.worker, ids[0], hash1)
	e.refuse("WrongStatus", tx, err)
	e.ok(e.SupplyChain.RequestRetirement(c.d.worker, ids[0], hash1))
	tx, err = e.SupplyChain.ConfirmRetirement(c.d.worker, ids[0], hash1)
	e.refuse("WrongRole", tx, err)
	e.ok(e.SupplyChain.CancelRetirement(c.d.worker, ids[0]))
	e.ok(e.SupplyChain.RequestRetirement(c.d.worker, ids[0], hash1))
	e.ok(e.SupplyChain.ConfirmRetirement(c.lab.worker, ids[0], hash1))
	e.unitStatus(ids[0], retired)
	e.eq("manufacturer released", e.account(c.m).Locked, big.NewInt(0))
	e.eq("distributor released", e.account(c.d).Locked, big.NewInt(0))
}

func TestFullBatchFitsInABlock(t *testing.T) {
	e := newEnv(t)
	c := e.chain()
	ids := e.commission(c.m, 1, 100)
	e.handoff(c.m, c.d, ids)
	e.handoff(c.d, c.p, ids)
}
