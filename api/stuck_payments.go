package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Stuck payments (docs/runbooks/stuck-withdrawals.md; taskiem payments):
// a payment whose end nobody knows, out of a person's own wallet or a
// business's. A business can settle one whose run still waits on its run's
// page (POST /v1/runs/{id}/steps/{step}/resolve); one whose run ended, and
// all of a money space, which has no members, only Taskiem's staff can.
//
// The payment company is always asked first, by the key the payment was
// sent under, and its answer decides. Only for a payment out of a Taskiem
// wallet, which iswallet took and itself does not know the end of, may a
// person say, in words kept with it, what someone at iswallet told them: a
// business's own payment company answers the business, not us.

// StuckPayment is one of them.
type StuckPayment struct {
	Run    uuid.UUID
	Tenant uuid.UUID
	// Person is whose wallet it is, for a money space; Business the
	// business's name, for a business.
	Person   uuid.UUID
	Business string
	// State: parked (it may or may not have left; its run waits) or unknown
	// (the payment company took it, and the bank never said how it went).
	State string
	// Kind: withdrawal, payment, purchase, or other (a run stopped at
	// something else, which this does not settle). A business's also bill (to
	// a linked business), payout (by a workflow of its own) and many (a list
	// of people paid at once).
	Kind       string
	AmountKobo int64
	To         string // the bank and the account's last four digits
	At         time.Time

	payment uuid.UUID // a payment's, a purchase's or a bill's
}

// Name says what it is, and never who was paid: "withdrawal, ₦5,000 to
// GTBank ••6789 (Ada Obi Stores)".
func (x *StuckPayment) Name() string {
	out := x.Kind
	if x.Kind == "many" {
		out = "payments to several people"
	}
	if x.AmountKobo > 0 {
		out += ", " + invoicing.Naira(x.AmountKobo)
	}
	if x.To != "" && x.Kind != "many" {
		out += " to " + x.To
	}
	if x.Business != "" {
		out += " (" + x.Business + ")"
	}
	return out
}

// What the payment company says of one.
const (
	StuckPaid     = "paid"       // the money arrived
	StuckNotPaid  = "not_paid"   // it never left, or came back
	StuckOnItsWay = "on_its_way" // it took it and does not know the end yet
	StuckNoAnswer = "no_answer"  // it could not say: nothing may be settled
)

// StuckCheck is a stuck payment and what the payment company (Provider)
// says of it now.
type StuckCheck struct {
	StuckPayment
	Verdict string
	// Says is its answer in words.
	Says     string
	Provider string

	step   string
	answer *runtime.ProviderAnswer
}

// ErrStuckPayment is a stuck payment that may not be settled so: the words
// say why.
var ErrStuckPayment = errors.New("not settled")

func stuckRefused(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrStuckPayment, fmt.Sprintf(format, a...))
}

// notFoundAfter is how long after a payment was last sent "there is no
// record of it" is believed: a request still on its way there would be
// recorded after it was asked.
const notFoundAfter = 15 * time.Minute

// StuckPayments lists the payments whose end nobody knows, the oldest
// first: people's and businesses'.
func (s *Server) StuckPayments(ctx context.Context) ([]StuckPayment, error) {
	return s.stuckPayments(ctx, nil)
}

func (s *Server) stuckPayments(ctx context.Context, run *uuid.UUID) ([]StuckPayment, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, user_id, run_id, state FROM taskiem_ops_stuck_payments($1)`, run)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (StuckPayment, error) {
		var x StuckPayment
		return x, row.Scan(&x.Tenant, &x.Person, &x.Run, &x.State)
	})
	if err != nil {
		return nil, err
	}
	for i := range list {
		x := &list[i]
		if err := s.tenantTx(ctx, x.Tenant, func(tx pgx.Tx) error { return x.fillTx(ctx, tx) }); err != nil {
			return nil, err
		}
	}
	theirs, err := s.stuckBusinessPayments(ctx, run)
	if err != nil {
		return nil, err
	}
	list = append(list, theirs...)
	slices.SortStableFunc(list, func(a, b StuckPayment) int { return a.At.Compare(b.At) })
	return list, nil
}

// stuckBusinessPayments are the businesses': of the runs that wait for a
// person, those that stopped at a payment; and of the withdrawals whose run
// ended, those the money log has no end of.
func (s *Server) stuckBusinessPayments(ctx context.Context, run *uuid.UUID) ([]StuckPayment, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, run_id, state FROM taskiem_ops_stuck_business_payments($1)`, run)
	if err != nil {
		return nil, err
	}
	of := map[uuid.UUID][]StuckPayment{}
	var x StuckPayment
	if _, err := pgx.ForEachRow(rows, []any{&x.Tenant, &x.Run, &x.State}, func() error {
		of[x.Tenant] = append(of[x.Tenant], x)
		return nil
	}); err != nil {
		return nil, err
	}
	var out []StuckPayment
	for tenant, list := range of {
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			// Most runs that wait for a person stopped at something else.
			var parked []uuid.UUID
			for _, x := range list {
				if x.State == "parked" {
					parked = append(parked, x.Run)
				}
			}
			rows, err := tx.Query(ctx, `SELECT DISTINCT run_id FROM run_events WHERE tenant_id = $1 AND run_id = ANY ($2) AND type = 'StepScheduled'
				AND (payload->'capability'->>'uses' = ANY ($3) OR payload_ref IS NOT NULL)`, tenant, parked, runtime.PayoutCapabilities())
			if err != nil {
				return err
			}
			pays, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil {
				return err
			}
			// A test of a workflow pays nobody.
			rows, err = tx.Query(ctx, `SELECT id FROM runs WHERE tenant_id = $1 AND id = ANY ($2) AND environment <> 'prod'`, tenant, runsOf(list))
			if err != nil {
				return err
			}
			tests, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil {
				return err
			}
			list = slices.DeleteFunc(list, func(x StuckPayment) bool {
				return x.State == "parked" && !slices.Contains(pays, x.Run) || slices.Contains(tests, x.Run)
			})
			for i := range list {
				if err := list[i].fillBusinessTx(ctx, tx); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return nil, err
		}
		for _, x := range list {
			keep, err := s.stuckAtPayment(ctx, &x)
			if err != nil {
				return nil, err
			}
			if keep {
				out = append(out, x)
			}
		}
	}
	return out, nil
}

func runsOf(list []StuckPayment) []uuid.UUID {
	out := make([]uuid.UUID, len(list))
	for i, x := range list {
		out[i] = x.Run
	}
	return out
}

// stuckAtPayment reads what a business's run was paying from the run
// itself, and answers whether that is what is stuck.
func (s *Server) stuckAtPayment(ctx context.Context, x *StuckPayment) (bool, error) {
	if x.State == "unknown" && x.payment != uuid.Nil {
		return true, nil // its own row says so
	}
	steps, err := s.Store.SentPayments(ctx, runtime.RunRef{ID: x.Run, TenantID: x.Tenant})
	if err != nil {
		// Shown all the same: a payment nobody can read is no less stuck.
		s.Logger.Warn("stuck payments: reading a run", "tenant", x.Tenant, "run", x.Run, "err", err)
		return true, nil
	}
	st := stuckStep(x.State, steps)
	if st == nil {
		return false, nil
	}
	if x.payment != uuid.Nil {
		return true, nil
	}
	if st.Many {
		x.Kind = "many"
	}
	x.AmountKobo = st.AmountKobo
	if x.To = "a bank account"; x.Kind == "withdrawal" {
		x.To = "its bank"
	}
	if st.Last4 != "" {
		x.To += " ••" + st.Last4
	}
	if x.State == "parked" {
		return true, nil
	}
	if st.Status == "failed" {
		return false, nil
	}
	var ended bool
	err = s.tenantTx(ctx, x.Tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND kind = 'payout' AND reference = $2)`, x.Tenant, st.PayoutID).Scan(&ended)
	})
	return !ended, err
}

// stuckStep is the payment step a stuck run stopped at: the one that is
// parked, or for a run that ended, the last sent.
func stuckStep(state string, steps []runtime.SentStep) *runtime.SentStep {
	var at *runtime.SentStep
	for i, st := range steps {
		if st.Parked || state != "parked" {
			at = &steps[i]
		}
	}
	return at
}

// fillBusinessTx reads what a business's payment is, in the business.
func (x *StuckPayment) fillBusinessTx(ctx context.Context, tx pgx.Tx) error {
	var own bool
	if err := tx.QueryRow(ctx, `SELECT t.name, COALESCE(r.started_at, now()), EXISTS (SELECT 1 FROM receive_money m WHERE m.tenant_id = r.tenant_id AND r.workflow_id IN (m.withdraw_workflow_id, m.sweep_workflow_id))
		-- Its run may be gone: they are kept as long as the plan keeps them.
		FROM tenants t LEFT JOIN runs r ON r.tenant_id = t.id AND r.id = $2 WHERE t.id = $1`, x.Tenant, x.Run).Scan(&x.Business, &x.At, &own); err != nil {
		return err
	}
	if x.Kind = "payout"; own {
		x.Kind = "withdrawal"
		return nil
	}
	var bank, last4 string
	err := tx.QueryRow(ctx, `SELECT id, CASE kind WHEN 'bill' THEN 'purchase' ELSE 'payment' END, amount_kobo, COALESCE(confirmed_at, created_at), COALESCE(bank_name, ''), COALESCE(last4, '')
			FROM payments WHERE tenant_id = $1 AND run_id = $2
		UNION ALL SELECT p.id, 'bill', p.amount_kobo, p.created_at, CASE WHEN p.route = 'wallet' THEN 'a Taskiem wallet' ELSE COALESCE(b.pay_bank_name, '') END, right(p.account_number, 4)
			FROM bill_payments p JOIN bills b ON b.id = p.bill_id WHERE p.tenant_id = $1 AND p.run_id = $2 LIMIT 1`, x.Tenant, x.Run).
		Scan(&x.payment, &x.Kind, &x.AmountKobo, &x.At, &bank, &last4)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if bank == "" {
		bank = "a bank account"
	}
	if x.To = bank; last4 != "" {
		x.To += " ••" + last4
	}
	return err
}

// fillTx reads what the payment is, in its money space.
func (x *StuckPayment) fillTx(ctx context.Context, tx pgx.Tx) error {
	to := func(bank, last4 string) string {
		if bank == "" {
			bank = "their bank"
		}
		if last4 != "" {
			bank += " ••" + last4
		}
		return bank
	}
	sp, err := scanYouSpend(tx.QueryRow(ctx, `SELECT `+youSpendCols+` FROM money_space_spends WHERE tenant_id = $1 AND run_id = $2`, x.Tenant, x.Run))
	if err != nil {
		return err
	}
	if sp != nil {
		n := sp.To.AccountNumber
		x.Kind, x.AmountKobo, x.At, x.To = "withdrawal", sp.Amount, sp.At, to(sp.To.Bank, n[max(0, len(n)-4):])
		return nil
	}
	var bank, last4 string
	err = tx.QueryRow(ctx, `SELECT id, CASE kind WHEN 'bill' THEN 'purchase' ELSE 'payment' END, amount_kobo, COALESCE(confirmed_at, created_at), COALESCE(bank_name, ''), COALESCE(last4, '')
		FROM payments WHERE tenant_id = $1 AND run_id = $2`, x.Tenant, x.Run).Scan(&x.payment, &x.Kind, &x.AmountKobo, &x.At, &bank, &last4)
	if errors.Is(err, pgx.ErrNoRows) {
		x.Kind = "other"
		return tx.QueryRow(ctx, `SELECT started_at FROM runs WHERE id = $1`, x.Run).Scan(&x.At)
	}
	x.To = to(bank, last4)
	return err
}

// CheckStuckPayment asks the payment company what became of a stuck payment. It
// changes nothing.
func (s *Server) CheckStuckPayment(ctx context.Context, run uuid.UUID) (*StuckCheck, error) {
	list, err := s.stuckPayments(ctx, &run)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, stuckRefused("no stuck payment has the run %s: it may have been settled meanwhile", run)
	}
	c := &StuckCheck{StuckPayment: list[0]}
	ref := runtime.RunRef{ID: c.Run, TenantID: c.Tenant}
	steps, err := s.Store.SentPayments(ctx, ref)
	if err != nil {
		return nil, err
	}
	if st := stuckStep(c.State, steps); st != nil {
		c.step = st.Step
	}
	if c.step == "" || c.Kind == "other" {
		return nil, stuckRefused("the run %s did not stop at a payment", run)
	}
	if c.answer, err = s.stuckWorker().AskProvider(ctx, ref, c.step); err != nil {
		if errors.Is(err, runtime.ErrNoReconcile) {
			return nil, stuckRefused("the payment company cannot be asked what became of it%s", c.theirOwn())
		}
		return nil, err
	}
	a := c.answer
	c.Provider = a.Provider
	by, back := c.Provider, "in the wallet"
	if !c.wallet() {
		back = "back with " + by
	}
	status, _ := a.Payout["status"].(string)
	id, _ := a.Payout["payout_id"].(string)
	switch {
	case a.Error != "":
		c.Verdict, c.Says = StuckNoAnswer, by+" could not say: "+a.Error
	case a.Found && status == "settled":
		c.Verdict, c.Says = StuckPaid, by+" paid it ("+id+")"
	case a.Found && status == "failed":
		c.Verdict, c.Says = StuckNotPaid, by+" took it, and it failed or came back: the money is "+back+" ("+id+")"
	case a.Found && c.Kind == "many":
		// What became of each is the workflow's to read.
		c.Verdict, c.Says = StuckOnItsWay, by+" took the list of payments"
	case a.Found:
		c.Verdict, c.Says = StuckOnItsWay, by+" took it ("+id+") and does not know how it ended yet"
	case c.State != "parked":
		// It answered this payment once, so having no record now is not
		// saying that nothing left.
		c.Verdict, c.Says = StuckNoAnswer, by+" took this payment before, and now has no record of it"
	case time.Since(a.SentAt) < notFoundAfter:
		c.Verdict, c.Says = StuckNoAnswer, fmt.Sprintf("%s has no record of it, but it was sent only %s ago: ask again after %s", by,
			time.Since(a.SentAt).Round(time.Minute), notFoundAfter)
	default:
		c.Verdict, c.Says = StuckNotPaid, by+" has no record of it: nothing was sent"
	}
	return c, nil
}

// wallet reports whether it went out of a Taskiem wallet, which iswallet
// answers us about.
func (c *StuckCheck) wallet() bool {
	return c.Business == "" || c.answer != nil && c.answer.Channel == moneylog.WalletChannel
}

// theirOwn says that the business can settle it, where it can.
func (x *StuckPayment) theirOwn() string {
	if x.Business != "" && x.State == "parked" {
		return ": the business settles it on its run's page"
	}
	return ""
}

func (s *Server) stuckWorker() *runtime.Worker {
	w := &runtime.Worker{Store: s.Store, Registry: s.Registry, Egress: s.Egress, Logger: s.Logger, ID: "stuck-payments"}
	if s.Vault != nil {
		w.Connections = s.Vault
	}
	return w
}

// SettleStuckPayment asks the payment company again and settles the
// payment with its answer, answering what it was settled with. note is why,
// and by who settled it ("cli:<user>"); both are kept in the person's or
// the business's audit chain and the platform's, before anything changes.
//
// told is what someone at iswallet said (StuckPaid or StuckNotPaid), and
// is taken only for a payment out of a Taskiem wallet that iswallet took,
// whose run has ended, and whose end its own records do not say; note then
// says who told them. "" otherwise.
//
// A parked payment the company took and does not know the end of goes on
// waiting for the bank, as any payment on its way does.
func (s *Server) SettleStuckPayment(ctx context.Context, run uuid.UUID, note, by, told string) (*StuckCheck, error) {
	note = strings.TrimSpace(note)
	if note == "" || utf8.RuneCountInString(note) > 500 {
		return nil, stuckRefused("say why, in at most 500 characters")
	}
	c, err := s.CheckStuckPayment(ctx, run)
	if err != nil {
		return nil, err
	}
	if told, err = c.mayBeSettled(told); err != nil {
		return c, err
	}
	verdict := c.Verdict
	if told != "" {
		verdict = told
	}
	detail := map[string]any{"run_id": c.Run, "kind": c.Kind, "amount_kobo": c.AmountKobo, "state": c.State, "settled": verdict, "provider": c.Provider, "records": c.Verdict, "note": note}
	if told != "" {
		detail["told"] = true
	}
	if err := ops.Audit(ctx, s.Store.Pool, by, "payment.settle", c.Tenant.String(), detail); err != nil {
		return c, err
	}
	ref := runtime.RunRef{ID: c.Run, TenantID: c.Tenant}
	switch {
	case c.State == "parked" && c.answer.Found:
		err = s.stuckWorker().SettleFound(ctx, ref, c.answer, note, by)
	case c.State == "parked":
		err = s.Store.ResolveStep(ctx, ref, c.step, runtime.ResolveFailed, nil, note, by)
	case c.Business != "" && c.Kind == "withdrawal":
		err = s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
			if err := s.stuckWorker().RecordEndedPayoutTx(ctx, tx, c.answer, verdict == StuckPaid); err != nil {
				return err
			}
			return stuckAuditTx(ctx, tx, c, verdict, note, by)
		})
	case c.Kind == "bill":
		err = s.settleUnknownBill(ctx, c, verdict, note, by)
	case c.Kind == "withdrawal":
		err = s.settleUnknownWithdrawal(ctx, c, verdict, note, by)
	default:
		err = s.settleUnknownPayment(ctx, c, verdict, note, by)
	}
	c.Verdict = verdict
	if err == nil && c.Business != "" {
		s.tellStuckSettled(ctx, c)
	}
	return c, err
}

// tellStuckSettled tells a business's owners how a payment of theirs that
// Taskiem's staff settled ended: only owners, since it may be one only they
// see. One that waits for the bank again is told by its workflow.
func (s *Server) tellStuckSettled(ctx context.Context, c *StuckCheck) {
	key := map[string]string{StuckPaid: "ops.settled.paid", StuckNotPaid: "ops.settled.not_paid"}[c.Verdict]
	if key == "" {
		return
	}
	s.tellPeopleSent(ctx, c.Tenant, func(tx pgx.Tx) ([]uuid.UUID, error) { return ownersTx(ctx, tx) }, "settled:"+c.Run.String(), "/runs/"+c.Run.String(),
		func(l lang.Tag) (string, string) {
			amount := tr(l, "ops.settled.some")
			if c.AmountKobo > 0 {
				amount = invoicing.Naira(c.AmountKobo)
			}
			return tr(l, "ops.settled.title"), tr(l, key, "amount", amount, "to", whatsapp.SafeText(c.To), "provider", c.Provider)
		}, nil, nil)
}

// settleUnknownBill records how a payment of a linked business's bill whose
// run ended went, as its workflow would have.
func (s *Server) settleUnknownBill(ctx context.Context, c *StuckCheck, verdict, note, by string) error {
	status := "paid"
	if verdict != StuckPaid {
		status = "failed"
	}
	if err := s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		p, err := links.FinishBillPaymentTx(ctx, tx, c.payment, status, "")
		if err != nil {
			return err
		}
		if p.Status != status {
			return stuckRefused("it is %s already", p.Status)
		}
		if status == "paid" {
			if err := s.stuckWorker().RecordEndedPayoutTx(ctx, tx, c.answer, true); err != nil {
				return err
			}
		}
		if err := s.stuckPaidTx(ctx, tx, c); err != nil {
			return err
		}
		return stuckAuditTx(ctx, tx, c, verdict, note, by)
	}); err != nil {
		return err
	}
	// Paid from its wallet: the bill's account number is closed now.
	s.closeBillTransfers(ctx, c.Tenant)
	return nil
}

// mayBeSettled refuses, saying why, when what its records say now does not
// settle it; and answers what of told still counts, "" when they say
// the same.
func (c *StuckCheck) mayBeSettled(told string) (string, error) {
	switch {
	case told != "" && told != StuckPaid && told != StuckNotPaid:
		return "", stuckRefused("what iswallet told you is paid or not_paid, not %q", told)
	case c.Verdict == StuckNoAnswer:
		return "", stuckRefused("%s", c.Says)
	case told != "" && told == c.Verdict:
		return "", nil
	case !c.wallet() && (told != "" || c.Verdict == StuckOnItsWay && c.State != "parked"):
		return "", stuckRefused("%s. It is the business's own account there, so the business asks them; settle it once their records say", c.Says)
	case told != "" && (c.Verdict != StuckOnItsWay || c.State == "parked"):
		return "", stuckRefused("what you were told is not what %s's records say: %s", c.Provider, c.Says)
	case c.Verdict == StuckOnItsWay && c.State != "parked" && told == "":
		return "", stuckRefused("%s: ask them, then say what they told you", c.Says)
	}
	return told, nil
}

// settleUnknownWithdrawal records how a withdrawal whose run ended before
// anyone knew went, with its line in the money log, and tells the person,
// who was told it was being checked.
func (s *Server) settleUnknownWithdrawal(ctx context.Context, c *StuckCheck, verdict, note, by string) error {
	var words, key string
	err := s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		sp, err := scanYouSpend(tx.QueryRow(ctx, `SELECT `+youSpendCols+` FROM money_space_spends WHERE tenant_id = $1 AND run_id = $2 AND outcome = 'unknown' FOR UPDATE`, c.Tenant, c.Run))
		if err != nil {
			return err
		}
		if sp == nil {
			return stuckRefused("someone settled it meanwhile")
		}
		outcome := "paid"
		words, key = withdrawPaidWords(sp), sp.Key
		if verdict != StuckPaid {
			outcome, words = "failed", withdrawBackWords(sp)
		}
		if _, err := tx.Exec(ctx, `UPDATE money_space_spends SET outcome = $3, outcome_words = $4, told_at = now() WHERE tenant_id = $1 AND key = $2`,
			c.Tenant, sp.Key, outcome, words); err != nil {
			return err
		}
		if err := s.stuckPaidTx(ctx, tx, c); err != nil {
			return err
		}
		return stuckAuditTx(ctx, tx, c, verdict, note, by)
	})
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(key))
	if _, err := s.PersonPusher().PushPerson(ctx, c.Person, chatlinks.PersonPush{Title: "Withdrawal", Body: words, Link: "/you/wallet", Tag: "withdraw:" + hex.EncodeToString(sum[:8])}); err != nil {
		s.Logger.Warn("stuck payments: telling the person", "run", c.Run, "err", err)
	}
	return nil
}

// settleUnknownPayment is the same for a payment or a purchase: ended as
// its workflow ends one, which tells the person.
func (s *Server) settleUnknownPayment(ctx context.Context, c *StuckCheck, verdict, note, by string) error {
	status, reason := "paid", ""
	if verdict != StuckPaid {
		status, reason = "failed", "The bank did not take it, and the money is back in your wallet."
		if c.Kind == "purchase" {
			reason = "It was not delivered, and the money is back in your wallet."
		}
		if !c.wallet() {
			reason = strings.Replace(reason, "in your wallet", "with "+c.Provider, 1)
		}
	}
	o := &payOps{s: s}
	if token, _ := c.answer.Payout["token"].(string); token != "" && status == "paid" {
		if err := o.Bill(ctx, c.Tenant, c.Run, c.payment, token, ""); err != nil {
			return err
		}
	}
	out, err := o.Finish(ctx, c.Tenant, c.Run, c.payment, status, "", "", reason, nil, "")
	if err != nil {
		return err
	}
	if out["status"] != status {
		return stuckRefused("it is %v already", out["status"])
	}
	return s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		if c.Business != "" && status == "paid" {
			if err := s.stuckWorker().RecordEndedPayoutTx(ctx, tx, c.answer, true); err != nil {
				return err
			}
		}
		if err := s.stuckPaidTx(ctx, tx, c); err != nil {
			return err
		}
		return stuckAuditTx(ctx, tx, c, verdict, note, by)
	})
}

// stuckPaidTx writes the payment's line in the money log when the company's
// own records say it was paid (its event would have, had it come).
func (s *Server) stuckPaidTx(ctx context.Context, tx pgx.Tx, c *StuckCheck) error {
	return s.stuckWorker().RecordFoundPayoutTx(ctx, tx, c.answer)
}

func stuckAuditTx(ctx context.Context, tx pgx.Tx, c *StuckCheck, verdict, note, by string) error {
	_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', $2, 'payment.settle', $3, jsonb_build_object('settled', $4::text, 'records', $5::text, 'note', $6::text, 'provider', $7::text))`,
		c.Tenant, by, c.Run.String(), verdict, c.Verdict, note, c.Provider)
	return err
}

// withdrawToWords names a withdrawal's bank account: "GTBank ••6789".
func withdrawToWords(sp *youSpend) string {
	dest := sp.To.Bank
	if dest == "" {
		dest = "your bank"
	}
	if n := sp.To.AccountNumber; len(n) >= 4 {
		dest += " ••" + n[len(n)-4:]
	}
	return dest
}

// withdrawPaidWords and withdrawBackWords tell the person a withdrawal was
// paid, or that the bank did not take it.
func withdrawPaidWords(sp *youSpend) string {
	return invoicing.Naira(sp.Amount) + " sent to " + withdrawToWords(sp) + "."
}

func withdrawBackWords(sp *youSpend) string {
	return invoicing.Naira(sp.Amount) + " did not reach " + withdrawToWords(sp) + ": the bank did not take it, and the money is back in your wallet."
}
