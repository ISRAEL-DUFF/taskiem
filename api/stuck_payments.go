package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// Stuck payments out of a person's own wallet (docs/runbooks/
// stuck-withdrawals.md; taskiem payments): a withdrawal, a payment or a
// purchase on You whose end nobody knows. A business settles its own on
// its run's page (POST /v1/runs/{id}/steps/{step}/resolve); a money space
// has no members, so nobody could, and the person's money stayed "being
// checked" with nobody checking.
//
// iswallet is always asked first, by the key the payment was sent under,
// and its answer decides. Only for a payment iswallet took and itself does
// not know the end of may a person say, in words kept with it, what
// someone at iswallet told them.

// StuckPayment is one of them.
type StuckPayment struct {
	Run    uuid.UUID
	Tenant uuid.UUID
	Person uuid.UUID
	// State: parked (it may or may not have left; its run waits) or unknown
	// (iswallet took it, and the bank never said how it went).
	State string
	// Kind: withdrawal, payment, purchase, or other (a run stopped at
	// something else, which this does not settle).
	Kind       string
	AmountKobo int64
	To         string // the bank and the account's last four digits
	At         time.Time

	payment uuid.UUID // a payment's or a purchase's
}

// What iswallet says of one.
const (
	StuckPaid     = "paid"       // the money arrived
	StuckNotPaid  = "not_paid"   // it never left the wallet, or came back
	StuckOnItsWay = "on_its_way" // iswallet took it and does not know the end yet
	StuckNoAnswer = "no_answer"  // iswallet could not say: nothing may be settled
)

// StuckCheck is a stuck payment and what iswallet says of it now.
type StuckCheck struct {
	StuckPayment
	Verdict string
	// Says is iswallet's answer in words.
	Says string

	step   string
	answer *runtime.ProviderAnswer
}

// ErrStuckPayment is a stuck payment that may not be settled so: the words
// say why.
var ErrStuckPayment = errors.New("not settled")

func stuckRefused(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrStuckPayment, fmt.Sprintf(format, a...))
}

// notFoundAfter is how long after a payment was last sent "iswallet has no
// record of it" is believed: a request still on its way there would be
// recorded after it was asked.
const notFoundAfter = 15 * time.Minute

// StuckPayments lists the payments out of people's own wallets whose end
// nobody knows, the oldest first.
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
	return list, nil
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

// CheckStuckPayment asks iswallet what became of a stuck payment. It
// changes nothing.
func (s *Server) CheckStuckPayment(ctx context.Context, run uuid.UUID) (*StuckCheck, error) {
	list, err := s.stuckPayments(ctx, &run)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, stuckRefused("no stuck payment from a person's own wallet has the run %s (a business settles its own, on its run's page)", run)
	}
	c := &StuckCheck{StuckPayment: list[0]}
	ref := runtime.RunRef{ID: c.Run, TenantID: c.Tenant}
	steps, err := s.Store.SentPayments(ctx, ref)
	if err != nil {
		return nil, err
	}
	for _, st := range steps {
		// Parked: the one that is. Ended: the last sent, which ended it.
		if st.Parked || c.State != "parked" {
			c.step = st.Step
		}
	}
	if c.step == "" || c.Kind == "other" {
		return nil, stuckRefused("the run %s did not stop at a payment", run)
	}
	if c.answer, err = s.stuckWorker().AskProvider(ctx, ref, c.step); err != nil {
		if errors.Is(err, runtime.ErrNoReconcile) {
			return nil, stuckRefused("the payment's provider cannot be asked what became of it")
		}
		return nil, err
	}
	a := c.answer
	status, _ := a.Payout["status"].(string)
	id, _ := a.Payout["payout_id"].(string)
	switch {
	case a.Error != "":
		c.Verdict, c.Says = StuckNoAnswer, "iswallet could not say: "+a.Error
	case a.Found && status == "settled":
		c.Verdict, c.Says = StuckPaid, "iswallet paid it ("+id+")"
	case a.Found && status == "failed":
		c.Verdict, c.Says = StuckNotPaid, "iswallet took it, and it failed or came back: the money is in the wallet ("+id+")"
	case a.Found:
		c.Verdict, c.Says = StuckOnItsWay, "iswallet took it ("+id+") and does not know how it ended yet"
	case c.State != "parked":
		// It answered this payment once, so having no record now is not
		// iswallet saying that nothing left.
		c.Verdict, c.Says = StuckNoAnswer, "iswallet took this payment before, and now has no record of it: ask them"
	case time.Since(a.SentAt) < notFoundAfter:
		c.Verdict, c.Says = StuckNoAnswer, fmt.Sprintf("iswallet has no record of it, but it was sent only %s ago: ask again after %s",
			time.Since(a.SentAt).Round(time.Minute), notFoundAfter)
	default:
		c.Verdict, c.Says = StuckNotPaid, "iswallet has no record of it: nothing left the wallet"
	}
	return c, nil
}

func (s *Server) stuckWorker() *runtime.Worker {
	w := &runtime.Worker{Store: s.Store, Registry: s.Registry, Egress: s.Egress, Logger: s.Logger, ID: "stuck-payments"}
	if s.Vault != nil {
		w.Connections = s.Vault
	}
	return w
}

// SettleStuckPayment asks iswallet again and settles the payment with its
// answer, answering what it was settled with. note is why, and by who
// settled it ("cli:<user>"); both are kept in the person's and the
// platform's audit chains, before anything changes.
//
// told is what someone at iswallet said (StuckPaid or StuckNotPaid), and
// is taken only for a payment that iswallet took, whose run has ended, and
// whose end iswallet's own records do not say; note then says who told
// them. "" otherwise.
//
// A parked payment iswallet took and does not know the end of goes on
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
	detail := map[string]any{"run_id": c.Run, "kind": c.Kind, "amount_kobo": c.AmountKobo, "state": c.State, "settled": verdict, "iswallet": c.Verdict, "note": note}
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
	case c.Kind == "withdrawal":
		err = s.settleUnknownWithdrawal(ctx, c, verdict, note, by)
	default:
		err = s.settleUnknownPayment(ctx, c, verdict, note, by)
	}
	c.Verdict = verdict
	return c, err
}

// mayBeSettled refuses, saying why, when what iswallet says now does not
// settle it; and answers what of told still counts, "" when iswallet's own
// records say the same.
func (c *StuckCheck) mayBeSettled(told string) (string, error) {
	switch {
	case told != "" && told != StuckPaid && told != StuckNotPaid:
		return "", stuckRefused("what iswallet told you is paid or not_paid, not %q", told)
	case c.Verdict == StuckNoAnswer:
		return "", stuckRefused("%s", c.Says)
	case told != "" && told == c.Verdict:
		return "", nil
	case told != "" && (c.Verdict != StuckOnItsWay || c.State == "parked"):
		return "", stuckRefused("what you were told is not what iswallet's records say: %s", c.Says)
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
		if err := s.stuckPaidTx(ctx, tx, c); err != nil {
			return err
		}
		return stuckAuditTx(ctx, tx, c, verdict, note, by)
	})
}

// stuckPaidTx writes the payment's line in the money log when iswallet's
// own records say it was paid (its event would have, had it come).
func (s *Server) stuckPaidTx(ctx context.Context, tx pgx.Tx, c *StuckCheck) error {
	return s.stuckWorker().RecordFoundPayoutTx(ctx, tx, c.answer)
}

func stuckAuditTx(ctx context.Context, tx pgx.Tx, c *StuckCheck, verdict, note, by string) error {
	_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', $2, 'payment.settle', $3, jsonb_build_object('settled', $4::text, 'iswallet', $5::text, 'note', $6::text))`,
		c.Tenant, by, c.Run.String(), verdict, c.Verdict, note)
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
