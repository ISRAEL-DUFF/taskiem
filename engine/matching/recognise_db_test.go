package matching_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneyreport"
)

// Money in recognised on its own (docs/spec/money-in-not-for-an-invoice.md
// §4, phase 4).

// owner makes a person an owner (or, with role, another member) of the
// business, with their own money space on You; answers the money space.
func (w *world) personWithSpace(role string) (user, space uuid.UUID) {
	w.t.Helper()
	user = uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, $2, 'Ada Obi')`, user, user.String()+"@own.test"); err != nil {
		w.t.Fatal(err)
	}
	if role != "" {
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, $3)`, w.env.Tenant, user, role); err != nil {
			w.t.Fatal(err)
		}
	}
	space = w.env.DB.SeedTenant(w.t, nil).ID
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_spaces (user_id, tenant_id) VALUES ($1, $2)`, user, space); err != nil {
		w.t.Fatal(err)
	}
	return user, space
}

// businessWallet gives the business its Taskiem wallet.
func (w *world) businessWallet() string {
	w.t.Helper()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO wallet_accounts (tenant_id, account_key, wallet_id, mode) VALUES ($1, $2, 'W-BIZ', 'live')
		ON CONFLICT DO NOTHING`, w.env.Tenant, strings.Repeat("ab", 32)); err != nil {
		w.t.Fatal(err)
	}
	return "W-BIZ"
}

// walletIn is a transfer from payer's wallet into the business's, heard as
// its wallet-to-wallet line, then looked at by matching.
func (w *world) walletIn(payer uuid.UUID, id string, kobo int64) uuid.UUID {
	w.t.Helper()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo) VALUES ($1, $2, $3, $4)`,
		payer, id, w.businessWallet(), kobo); err != nil {
		w.t.Fatal(err)
	}
	at := time.Now()
	e, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.WalletTransferIn("iswallet/taskiem", id, kobo, "Ada Obi", "9000000001", &at))
	if err != nil {
		w.t.Fatal(err)
	}
	w.tick()
	return e
}

func (w *world) tick() {
	w.t.Helper()
	if err := w.m.Tick(ctx); err != nil {
		w.t.Fatal(err)
	}
}

// paid is money in from a payer (by name and paying account).
func (w *world) paid(ref string, kobo int64, name, account string) uuid.UUID {
	w.t.Helper()
	e, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "paystack/main", Reference: ref,
		AmountKobo: &kobo, Source: "event", Event: "payment.received", PayerName: name, PayerAccount: account})
	if err != nil {
		w.t.Fatal(err)
	}
	w.tick()
	return e
}

// explanations are an entry's explanations, undone ones too.
func (w *world) explanations(entry uuid.UUID) []matching.Explanation {
	w.t.Helper()
	var out []matching.Explanation
	w.in(func(tx pgx.Tx) error {
		var err error
		out, err = matching.ExplanationsOf(ctx, tx, w.env.Tenant, entry)
		return err
	})
	return out
}

// suggested is what To match offers for an entry.
func (w *world) suggested(entry uuid.UUID) *matching.Recognised {
	w.t.Helper()
	list := w.unmatched()
	w.in(func(tx pgx.Tx) error { return w.m.Suggest(ctx, tx, w.env.Tenant, list) })
	for _, p := range list {
		if p.EntryID == entry {
			return p.Recognised
		}
	}
	return nil
}

func (w *world) audited(target uuid.UUID) string {
	w.t.Helper()
	var how string
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT actor_id || ' ' || (detail->>'how') FROM audit_log WHERE tenant_id = $1 AND action = 'money.explain' AND target = $2`,
		w.env.Tenant, target.String()).Scan(&how)
	return how
}

// ourAccount saves a bank account of the business, marked as ours (or not).
func (w *world) ourAccount(number string, ours bool) uuid.UUID {
	w.t.Helper()
	id := uuid.New()
	w.in(func(tx pgx.Tx) error {
		env, err := w.env.Vault.SealTx(ctx, tx, w.env.Tenant, "account_number", number)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO saved_objects (id, tenant_id, name, title, kind, details, sealed, hint, ours, ours_by, ours_at)
			VALUES ($1, $2, $3, 'Our GTBank', 'bank_account', '{"bank_name": "Guaranty Trust Bank"}', $4, 'GTBank ••'||right($5, 4), $6, 'user:ada', now())`,
			id, w.env.Tenant, "gt-"+number[6:], env, number, ours)
		return err
	})
	return id
}

// The owner's own wallet on You: Owner's money, said why, audited; a
// staff member's, someone who is no member, and money that could be owed
// are not marked (the last is suggested); Undo never marks it again.
func TestRecogniseOwnersWallet(t *testing.T) {
	w := newWorld(t)
	_, owner := w.personWithSpace("owner")
	_, staff := w.personWithSpace("staff")
	_, stranger := w.personWithSpace("")

	e := w.walletIn(owner, "T-1", 5000000)
	got := w.explanations(e)
	if len(got) != 1 || got[0].Reason != matching.ReasonOwnerMoney || got[0].How != "recognised" || got[0].By != matching.ByRecognised ||
		got[0].Why != "From the owner's own wallet on You" || got[0].ByName != matching.NameTaskiem || got[0].AmountKobo != 5000000 {
		t.Fatalf("the owner's wallet: %+v", got)
	}
	if s, left := w.state(e); s != "explained" || left != 0 {
		t.Errorf("state: %s %d", s, left)
	}
	if a := w.audited(got[0].ID); a != "system:recognised recognised" {
		t.Errorf("audit: %q", a)
	}
	for name, payer := range map[string]uuid.UUID{"staff": staff, "stranger": stranger} {
		x := w.walletIn(payer, "T-"+name, 5000000)
		if got := w.explanations(x); len(got) != 0 {
			t.Errorf("%s's wallet marked: %+v", name, got)
		}
		if r := w.suggested(x); r != nil {
			t.Errorf("%s's wallet suggested: %+v", name, r)
		}
	}

	// Could be owed: an invoice of the same amount sent before.
	w.invoice("Bola Stores", 2500000)
	owed := w.walletIn(owner, "T-2", 2500000)
	if got := w.explanations(owed); len(got) != 0 {
		t.Fatalf("money that could be owed was marked: %+v", got)
	}

	// Undone: back in To match, never marked again.
	if _, err := w.m.UndoExplanation(ctx, w.env.Tenant, got[0].ID, "user:ada"); err != nil {
		t.Fatal(err)
	}
	w.tick()
	if s, left := w.state(e); s != "unmatched" || left != 5000000 {
		t.Errorf("after undo: %s %d", s, left)
	}
	if got := w.explanations(e); len(got) != 1 || got[0].UndoneAt == nil {
		t.Errorf("marked again after undo: %+v", got)
	}
	// Offered instead, on To match.
	if r := w.suggested(e); r == nil || r.Reason != matching.ReasonOwnerMoney || r.WhatItWas != "Owner's money" {
		t.Errorf("suggested after undo: %+v", r)
	}
}

// Another business of the same owner: suggested as From our own account,
// never marked.
func TestRecogniseOwnersOtherBusiness(t *testing.T) {
	w := newWorld(t)
	user, _ := w.personWithSpace("owner")
	other := w.env.DB.SeedTenant(t, nil).ID
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, other, user); err != nil {
		t.Fatal(err)
	}
	e := w.walletIn(other, "T-SIS", 700000)
	if got := w.explanations(e); len(got) != 0 {
		t.Fatalf("marked: %+v", got)
	}
	if r := w.suggested(e); r == nil || r.Reason != matching.ReasonOwnTransfer || r.Why != "From another business of the same owner" {
		t.Errorf("suggested: %+v", r)
	}
}

// The switch off: nothing marked, nothing suggested.
func TestRecogniseSwitchOff(t *testing.T) {
	w := newWorld(t)
	_, owner := w.personWithSpace("owner")
	w.in(func(tx pgx.Tx) error {
		return matching.SetRecognise(ctx, tx, w.env.Tenant, false, "user:ada", time.Now())
	})
	e := w.walletIn(owner, "T-OFF", 900000)
	if got := w.explanations(e); len(got) != 0 {
		t.Fatalf("marked with the switch off: %+v", got)
	}
	if r := w.suggested(e); r != nil {
		t.Errorf("suggested with the switch off: %+v", r)
	}
	w.in(func(tx pgx.Tx) error {
		on, err := matching.RecogniseOn(ctx, tx, w.env.Tenant)
		if on || err != nil {
			t.Errorf("on %v %v", on, err)
		}
		return err
	})
}

// Our own accounts: one saved and marked as ours, and the one the business
// withdraws to; one saved but not marked is not ours. Money already in To
// match when an account is marked is only suggested (Q6).
func TestRecogniseOwnAccounts(t *testing.T) {
	w := newWorld(t)
	w.ourAccount("0123456789", true)
	notOurs := w.ourAccount("0987654321", false)
	conn := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type) VALUES ($1, $2, 'prod', 'iswallet', 'own', 'none')`,
		conn, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO receive_money (tenant_id, connection_id, mode, wallet_id, owner_type, account_reference, created_by,
			payout_bank_code, payout_account_number, payout_account_name)
		VALUES ($1, $2, 'live', 'W-OWN', 'client_end_user_business', 'REF-OWN', 'user:ada', '058', '1112223334', 'ADA FOODS')`, w.env.Tenant, conn); err != nil {
		t.Fatal(err)
	}

	saved := w.paid("OWN-A", 300000, "ADA FOODS LTD", "0123456789")
	withdraw := w.paid("OWN-W", 400000, "ADA FOODS LTD", "111-222-3334")
	other := w.paid("OWN-X", 500000, "ADA FOODS LTD", "0987654321")
	for entry, why := range map[uuid.UUID]string{saved: "From an account you saved as yours", withdraw: "From the account you withdraw to"} {
		got := w.explanations(entry)
		if len(got) != 1 || got[0].Reason != matching.ReasonOwnTransfer || got[0].Why != why || got[0].How != "recognised" {
			t.Errorf("%s: %+v", why, got)
		}
	}
	if got := w.explanations(other); len(got) != 0 {
		t.Fatalf("an account not marked as ours: %+v", got)
	}

	// Marked now: the money already in To match is only offered.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE saved_objects SET ours = true WHERE id = $1`, notOurs); err != nil {
		t.Fatal(err)
	}
	w.tick()
	if got := w.explanations(other); len(got) != 0 {
		t.Fatalf("old money marked: %+v", got)
	}
	if r := w.suggested(other); r == nil || r.Reason != matching.ReasonOwnTransfer || r.Why != "From an account you saved as yours" {
		t.Errorf("old money suggested: %+v", r)
	}
	// New money from it is marked.
	if got := w.explanations(w.paid("OWN-Y", 500000, "ADA FOODS LTD", "0987654321")); len(got) != 1 {
		t.Errorf("new money: %+v", got)
	}
}

// payout is a settled payout of the business to account (as pay_bank
// records it), on day.
func (w *world) payout(ref string, kobo int64, account string, at time.Time) uuid.UUID {
	w.t.Helper()
	id, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "out", Kind: "payout", Status: "settled", Channel: "iswallet/taskiem", Reference: ref,
		AmountKobo: &kobo, Source: "step", Event: "payout.settled", OccurredAt: &at})
	if err != nil {
		w.t.Fatal(err)
	}
	w.in(func(tx pgx.Tx) error {
		return moneylog.RememberPayoutTo(ctx, tx, w.env.Vault, w.env.Tenant, ref, account, "058")
	})
	return id
}

// line is a money-in line of an uploaded statement.
func (w *world) line(ref string, kobo int64, at time.Time) uuid.UUID {
	w.t.Helper()
	id, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "statement", Status: "settled", Channel: "gtbank/current", Reference: ref,
		AmountKobo: &kobo, Source: "upload", OccurredAt: &at})
	if err != nil {
		w.t.Fatal(err)
	}
	w.tick()
	return id
}

// A statement line paired with exactly one payout of the same amount to
// our own account within three days: From our own account, the journal
// cancelling the two; two payouts that fit, or one too far, leave it for a
// person (the two suggested).
func TestRecognisePairedOwnTransfer(t *testing.T) {
	w := newWorld(t)
	w.ourAccount("0123456789", true)
	day := time.Now().Add(-48 * time.Hour)
	out := w.payout("PO-1", 2000000, "0123456789", day)
	w.payout("PO-ELSE", 2000000, "5555555555", day) // to someone else's account
	in := w.line("ST-1", 2000000, day.Add(24*time.Hour))
	got := w.explanations(in)
	if len(got) != 1 || got[0].Reason != matching.ReasonOwnTransfer || got[0].PairedPayout == nil || *got[0].PairedPayout != out ||
		!strings.HasPrefix(got[0].Why, "The same amount as the ₦20,000 sent to our own account on ") {
		t.Fatalf("paired: %+v", got)
	}
	// The payout is paired once: another line of the same amount is not.
	again := w.line("ST-2", 2000000, day.Add(30*time.Hour))
	if got := w.explanations(again); len(got) != 0 {
		t.Errorf("a payout paired twice: %+v", got)
	}

	// The journal: the payout debited to Transfers between own accounts,
	// the line credited to it; debits equal credits.
	var buf bytes.Buffer
	w.in(func(tx pgx.Tx) error {
		return moneyreport.ExportJournal(ctx, tx, w.env.Tenant, day.Add(-72*time.Hour), time.Now().Add(time.Hour), &buf)
	})
	var debit, credit int
	for _, l := range strings.Split(buf.String(), "\n") {
		if strings.Contains(l, out.String()) && strings.Contains(l, "Transfers between own accounts,20000.00,") {
			debit++
		}
		if strings.Contains(l, in.String()) && strings.Contains(l, "Transfers between own accounts,,20000.00") {
			credit++
		}
	}
	if debit != 1 || credit != 1 {
		t.Errorf("journal: debit %d credit %d\n%s", debit, credit, buf.String())
	}

	// Two payouts that fit: left for a person, suggested.
	p2 := w.payout("PO-2", 3000000, "0123456789", day)
	w.payout("PO-3", 3000000, "0123456789", day.Add(time.Hour))
	two := w.line("ST-3", 3000000, day.Add(24*time.Hour))
	if got := w.explanations(two); len(got) != 0 {
		t.Fatalf("two payouts fit, marked: %+v", got)
	}
	if r := w.suggested(two); r == nil || r.Reason != matching.ReasonOwnTransfer || r.PairedPayout != nil || r.Why != "The same amount as 2 payouts to our own accounts" {
		t.Errorf("two payouts: %+v", r)
	}
	// Explained by a person naming one payout: paired.
	x, err := w.m.Explain(ctx, w.env.Tenant, two, matching.Explain{Reason: matching.ReasonOwnTransfer, Payout: ptr(p2)}, "user:ada")
	if err != nil || x.PairedPayout == nil {
		t.Fatalf("explained with the payout: %+v %v", x, err)
	}
	if _, err := w.m.Explain(ctx, w.env.Tenant, again, matching.Explain{Reason: matching.ReasonOwnTransfer, Payout: ptr(p2)}, "user:ada"); refused(err) != "paired" {
		t.Errorf("paired twice: %v", err)
	}
	if _, err := w.m.Explain(ctx, w.env.Tenant, again, matching.Explain{Reason: matching.ReasonOwnTransfer, Payout: &in}, "user:ada"); refused(err) != "not_a_payout" {
		t.Errorf("not a payout: %v", err)
	}

	// Too far apart: not paired.
	w.payout("PO-4", 4000000, "0123456789", day.Add(-5*24*time.Hour))
	if got := w.explanations(w.line("ST-4", 4000000, day.Add(24*time.Hour))); len(got) != 0 {
		t.Errorf("five days apart, paired: %+v", got)
	}
}

// Payers' rules: by account, marked with the rule's reason and counted; by
// name alone, marked unless the name is an open customer's (then
// suggested); stopped, nothing more is marked; undone, the rule is still
// open (an owner is offered to stop it); refused without a payer.
func TestRecogniseRules(t *testing.T) {
	w := newWorld(t)
	first := w.paid("R-1", 1000000, "MAMA BISI", "2223334445")
	var rule matching.InRule
	w.in(func(tx pgx.Tx) error {
		var err error
		if _, err = matching.ExplainTx(ctx, tx, w.env.Tenant, first, matching.Explain{Reason: matching.ReasonLoan, Note: "From Mama Bisi"}, "user:owner", time.Now()); err != nil {
			return err
		}
		rule, err = w.m.MakeRuleTx(ctx, tx, w.env.Tenant, first, matching.Explain{Reason: matching.ReasonLoan, Note: "From Mama Bisi"}, "user:owner", time.Now())
		return err
	})
	if rule.By != "account" || rule.Payer != "MAMA BISI" || rule.PayerAccount != "••4445" || rule.WhatItWas != "A loan: From Mama Bisi" || rule.Times != 0 {
		t.Fatalf("rule: %+v", rule)
	}
	next := w.paid("R-2", 600000, "Bisi Mama", "2223334445")
	got := w.explanations(next)
	if len(got) != 1 || got[0].How != "rule" || got[0].By != matching.ByRule || got[0].Reason != matching.ReasonLoan || got[0].Note != "From Mama Bisi" ||
		got[0].RuleID == nil || *got[0].RuleID != rule.ID || !got[0].RuleOpen || got[0].Why != "You said to always treat money from this payer as a loan" {
		t.Fatalf("by the rule: %+v", got)
	}
	if a := w.audited(got[0].ID); a != "system:rule rule" {
		t.Errorf("audit: %q", a)
	}
	w.in(func(tx pgx.Tx) error {
		list, err := w.m.RulesTx(ctx, tx, w.env.Tenant, false)
		if err != nil || len(list) != 1 || list[0].Times != 1 {
			t.Errorf("rules: %+v %v", list, err)
		}
		return err
	})
	// Undone: the rule still marks money; the page offers to stop it.
	undone, err := w.m.UndoExplanation(ctx, w.env.Tenant, got[0].ID, "user:owner")
	if err != nil || !undone.RuleOpen || undone.UndoneAt == nil {
		t.Fatalf("undone: %+v %v", undone, err)
	}
	// A new rule for the same payer stops the one before.
	var second matching.InRule
	w.in(func(tx pgx.Tx) error {
		var err error
		second, err = w.m.MakeRuleTx(ctx, tx, w.env.Tenant, first, matching.Explain{Reason: matching.ReasonOther, Words: "School fees refund"}, "user:owner", time.Now())
		return err
	})
	w.in(func(tx pgx.Tx) error {
		list, err := w.m.RulesTx(ctx, tx, w.env.Tenant, true)
		if err != nil || len(list) != 2 || list[0].ID != second.ID || list[1].StoppedAt == nil || list[1].Times != 0 {
			t.Errorf("rules after a second: %+v %v", list, err)
		}
		return err
	})
	if got := w.explanations(w.paid("R-3", 50000, "MAMA BISI", "2223334445")); len(got) != 1 || got[0].WhatItWas != "School fees refund" {
		t.Errorf("by the second rule: %+v", got)
	}
	// Stopped: nothing more is marked; stopping again is refused.
	w.in(func(tx pgx.Tx) error {
		r, err := w.m.StopRuleTx(ctx, tx, w.env.Tenant, second.ID, "user:owner", time.Now())
		if err != nil || r.StoppedAt == nil || r.Times != 1 {
			t.Errorf("stopped: %+v %v", r, err)
		}
		return err
	})
	w.in(func(tx pgx.Tx) error {
		_, err := w.m.StopRuleTx(ctx, tx, w.env.Tenant, second.ID, "user:owner", time.Now())
		if refused(err) != "stopped" {
			t.Errorf("stopped twice: %v", err)
		}
		return nil
	})
	if got := w.explanations(w.paid("R-4", 70000, "MAMA BISI", "2223334445")); len(got) != 0 {
		t.Errorf("marked after stopping: %+v", got)
	}

	// By name alone (no account from the rail).
	named := w.paid("N-1", 120000, "Kola Adeyemi", "")
	w.in(func(tx pgx.Tx) error {
		r, err := w.m.MakeRuleTx(ctx, tx, w.env.Tenant, named, matching.Explain{Reason: matching.ReasonOwnerMoney}, "user:owner", time.Now())
		if err == nil && r.By != "name" {
			t.Errorf("by name: %+v", r)
		}
		return err
	})
	if got := w.explanations(w.paid("N-2", 130000, "ADEYEMI KOLA", "")); len(got) != 1 || got[0].How != "rule" {
		t.Errorf("by name: %+v", got)
	}
	// A customer with something open (an invoice sent long ago, so
	// nothing is suggested for it) has that name: suggested instead.
	old := w.invoice("Kola Adeyemi", 9900000)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE customer_invoices SET sent_at = now() - interval '90 days' WHERE id = $1`, old.ID); err != nil {
		t.Fatal(err)
	}
	clash := w.paid("N-3", 140000, "Kola Adeyemi", "")
	if got := w.explanations(clash); len(got) != 0 {
		t.Errorf("a customer's name marked: %+v", got)
	}
	if r := w.suggested(clash); r == nil || r.RuleID == nil || r.Reason != matching.ReasonOwnerMoney {
		t.Errorf("a customer's name suggested: %+v", r)
	}

	// No payer: refused.
	none := w.paid("NP-1", 10000, "", "")
	w.in(func(tx pgx.Tx) error {
		_, err := w.m.MakeRuleTx(ctx, tx, w.env.Tenant, none, matching.Explain{Reason: matching.ReasonLoan}, "user:owner", time.Now())
		if refused(err) != "no_payer" {
			t.Errorf("no payer: %v", err)
		}
		return nil
	})
}

// Words typed before for the same payer are offered, never marked; words
// can be hidden from the quick choices and shown again.
func TestRecogniseWordsBefore(t *testing.T) {
	w := newWorld(t)
	first := w.paid("W-1", 80000, "ACME SUPPLIES", "4445556667")
	if _, err := w.explain(first, matching.Explain{Reason: matching.ReasonOther, Words: "Money back from a supplier"}); err != nil {
		t.Fatal(err)
	}
	next := w.paid("W-2", 90000, "ACME SUPPLIES", "4445556667")
	if got := w.explanations(next); len(got) != 0 {
		t.Fatalf("marked: %+v", got)
	}
	if r := w.suggested(next); r == nil || r.Reason != matching.ReasonOther || r.Words != "Money back from a supplier" || r.Why != "What you said this payer's money was last time" {
		t.Errorf("suggested: %+v", r)
	}
	w.in(func(tx pgx.Tx) error {
		hid, err := matching.HideWords(ctx, tx, w.env.Tenant, "  money BACK from a supplier", true)
		if err != nil || !hid.Hidden {
			t.Errorf("hidden: %+v %v", hid, err)
		}
		quick, _ := matching.QuickWords(ctx, tx, w.env.Tenant, 20)
		all, _ := matching.AllWords(ctx, tx, w.env.Tenant)
		if len(quick) != 0 || len(all) != 1 || !all[0].Hidden {
			t.Errorf("quick %+v all %+v", quick, all)
		}
		if _, err := matching.HideWords(ctx, tx, w.env.Tenant, "never typed", true); err == nil {
			t.Error("unknown words hidden")
		}
		if _, err := matching.HideWords(ctx, tx, w.env.Tenant, "Money back from a supplier", false); err != nil {
			return err
		}
		quick, err = matching.QuickWords(ctx, tx, w.env.Tenant, 20)
		if len(quick) != 1 {
			t.Errorf("shown again: %+v", quick)
		}
		return err
	})
}
