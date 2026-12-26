package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// Pay from wallet on a linked supplier's bill, in the chat
// (docs/spec/invoices-and-money-log.md §6.7; the drawing's phone 2): the
// owner, or anyone who may pay money and holds the role that approves
// paying bills, pays at once with their PIN; anyone else sends it for
// approval, as Pay always did (startBillPay, the pay-linked-bill
// workflow). The money goes the way the business set paying bills up:
// from its payments account, or Taskiem's wallet, to the supplier's
// standing account, carrying the bill's token so the supplier's matching
// counts it towards their invoice, whose receipt then comes into the chat
// for both sides.
//
// "At once" is the workflow's own approval, decided by the payer's PIN:
// the run is started and, once it reaches its sign-off, the payer's vote
// is cast with the PIN as its step-up (payNowVote). The approval's rules
// still hold: where it needs a second person (a business with more than
// one approver forbidding self-approval), the payment waits for them.

// billPayNowStep is the pay-linked-bill workflow's sign-off.
const billPayNowStep = "approve_payment"

// mayPayBillNow says whether p pays a bill at once (wallet_now) rather
// than sending it for approval (wallet_approval): money.pay, and the role
// that approves paying bills (an owner holds every role).
func mayPayBillNow(p *Principal, st billPaySettings) bool {
	if p == nil || p.UserID == uuid.Nil || p.KeyID != uuid.Nil || !p.Can(PermMoneyPay) {
		return false
	}
	role := st.ApproverRole
	if role == "" {
		role = "owner"
	}
	return slices.Contains(p.Roles, "owner") || slices.Contains(p.Roles, role)
}

type billPayNowIn struct {
	// PIN confirms paying at once up to ₦100,000; not needed to send it
	// for approval.
	PIN string `json:"pin"`
	// Fingerprint: the phone's signature of the bill's challenge
	// (POST /v1/bills/{id}/pay-now/fingerprint), up to ₦500,000.
	Fingerprint *billFingerprintIn `json:"fingerprint,omitempty"`
	// Passkey: an assertion for money.pay on bill:<id>, any amount.
	Passkey *credentialJSON `json:"passkey,omitempty"`
	// AmountKobo is a part payment, where the supplier takes parts; empty
	// pays what is left.
	AmountKobo int64 `json:"amount_kobo"`
	// Route is the route the sheet showed (pay_now.route): one that is
	// not the route now is refused (409 route_changed), so nothing goes a
	// way, or with a fee, the payer was not shown.
	Route string `json:"route,omitempty"`
}

type billPayNowOut struct {
	// State: paid (wallet to wallet: the supplier's wallet has it), paying
	// (confirmed: by bank, or a transfer not made yet; the bill tells how
	// it ends), failed (wallet to wallet, refused: reason says why;
	// nothing left the wallet) or approval (sent to Approvers to approve).
	//
	// setup_approval: paying bills from the wallet was set up by this
	// first payment and waits for a second person to approve publishing it
	// (four eyes): nothing was paid, Approvers are those who may.
	State   string             `json:"state"`
	Payment *links.BillPayment `json:"payment,omitempty"`
	RunID   *uuid.UUID         `json:"run_id,omitempty"`
	// Route: wallet or bank.
	Route string `json:"route"`
	// Reason: why it failed, in words.
	Reason string `json:"reason,omitempty"`
	// Approvers are the first names of those who may approve it (state
	// approval): "Sent to Tunde to approve".
	Approvers []string `json:"approvers,omitempty"`
	// TurnedOn: this first payment turned paying bills from the wallet on
	// (set it up, or upgraded it to wallet to wallet): "Change it in
	// Money › Bills".
	TurnedOn bool `json:"turned_on,omitempty"`
	// Since: when the setup asked for a second person (setup_approval).
	Since *time.Time `json:"since,omitempty"`
}

// billPayState is the state a payment paid at once reads as.
func billPayState(pay links.BillPayment) string {
	switch pay.Status {
	case "paid":
		if pay.Route == "wallet" {
			return "paid"
		}
	case "failed", "rejected":
		return "failed"
	}
	return "paying"
}

// payBillNow is POST /v1/bills/{id}/pay-now {pin | fingerprint | passkey,
// amount_kobo?, route?}, with an Idempotency-Key: Pay from wallet on a
// bill. One who may pay it at once confirms it in the sheet (PIN up to
// ₦100,000, fingerprint up to ₦500,000, passkey above), never sent to
// Approvals; wallet to wallet the answer waits a moment for the transfer
// (state paid). A repeat answers the payment it started: the key is held
// from the first request's start until its payment is written (a repeat
// at the same moment waits for it, and its PIN is not tried again).
func (s *Server) payBillNow(w http.ResponseWriter, r *http.Request) {
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	release, err := s.holdKey(r.Context(), "bill-pay-now:"+principalFrom(r.Context()).TenantID.String()+":"+key)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	defer release()
	var in billPayNowIn
	if r.ContentLength != 0 {
		if err := decodeBody(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if in.Route != "" && in.Route != "wallet" && in.Route != "bank" {
		s.fail(w, r, fmt.Errorf("%w: route is wallet or bank", errBadRequest))
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	var st billPaySettings
	var b links.Bill
	var again *billPayNowOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if st, err = billPaySettingsTx(ctx, tx); err != nil {
			return err
		}
		if b, err = links.GetBillTx(ctx, tx, chi.URLParam(r, "id")); err != nil {
			return err
		}
		// Again: the payment this key started; else, the payment this
		// person started on it, still under way.
		x, err := links.PaymentByKeyTx(ctx, tx, "bill-pay-now:"+key)
		if err != nil {
			return err
		}
		if x == nil {
			list, err := links.PaymentsOfBillTx(ctx, tx, b.ID)
			if err != nil {
				return err
			}
			for i := range list {
				if list[i].Status == "pending" && list[i].CreatedBy == p.ActorType()+":"+p.Actor() && list[i].RunID != nil && time.Since(list[i].CreatedAt) < 10*time.Minute {
					x = &list[i]
					break
				}
			}
		}
		if x == nil {
			return nil
		}
		if err := billFailedWordsTx(ctx, tx, x); err != nil {
			return err
		}
		again = billPayAgain(p, st, x)
		return nil
	}); err != nil {
		s.fail(w, r, billErr(err))
		return
	}
	if again != nil {
		writeJSON(w, http.StatusOK, again)
		return
	}
	// Paying bills waits for a second person already: nothing to confirm.
	if st.Waiting && !st.Off {
		s.billSetupWaiting(w, r, st, "wallet")
		return
	}
	// Paying bills as the first payment will make it (bill_pay_on.go):
	// the way told, and who pays at once, before it is made so.
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if st.Off {
			return errBillPayOff
		}
		st, err = s.billPayAsUsed(ctx, tx, p.TenantID, st)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	now := mayPayBillNow(p, st)
	amount := in.AmountKobo
	if amount == 0 {
		amount = b.DueKobo
	}
	route := s.billRouteOf(ctx, p.TenantID, b, st, false)
	if in.Route != "" && in.Route != route.Route {
		// The sheet showed another way (a wallet opened or closed since):
		// shown again, with its fee, before anything goes.
		route = s.billRouteOf(ctx, p.TenantID, b, st, true)
		writeJSON(w, http.StatusConflict, map[string]any{"error": "How this bill is paid changed: " + route.Note, "code": "route_changed", "pay_now": route})
		return
	}
	method := ""
	if now {
		var ok bool
		if method, ok = s.billPayStepUp(w, r, b, in, amount); !ok {
			return
		}
	}
	// Confirmed: the payment goes (or is sent for approval) even if the
	// person goes away meanwhile.
	r = r.WithContext(context.WithoutCancel(ctx))
	ctx = r.Context()
	// First use: paying bills is set up (or upgraded to wallet to wallet)
	// now, once, as one setup however many taps come at once. Where
	// publishing it needs a second person, nothing is paid: the bill waits
	// for them.
	st, turnedOn, err := s.ensureBillPay(r, billPayChange{}, false)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if st.Waiting {
		s.billSetupWaiting(w, r, st, route.Route)
		return
	}
	if now != mayPayBillNow(p, st) {
		// The approver changed meanwhile: the payment is sent for approval.
		now = false
	}
	if r2 := s.billRouteOf(ctx, p.TenantID, b, st, false); r2.Route != route.Route {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "How this bill is paid changed: " + r2.Note, "code": "route_changed", "pay_now": r2})
		return
	}
	state := "approval"
	if now {
		state = "paying"
	}
	via := billPayVia{ConfirmedWith: method, Key: "bill-pay-now:" + key, CloseTransfer: true}
	if route.Route == "wallet" {
		via.Wallet = route.wallet
	}
	var bill links.Bill
	pay, err := s.startBillPayVia(ctx, p.TenantID, b.ID.String(), in.AmountKobo, p.ActorType()+":"+p.Actor(), p.Actor(), via,
		func(tx pgx.Tx, b links.Bill, pay links.BillPayment) error {
			bill = b
			return auditTx(r, tx, "bill.pay_now", b.Reference, map[string]any{"amount_kobo": pay.AmountKobo, "payment": pay.ID, "state": state, "key": key,
				"route": pay.Route, "step_up": method})
		})
	if errors.Is(err, links.ErrKeyUsed) {
		// Started with this key already (by a server that lost its hold):
		// that payment is the answer.
		var x *links.BillPayment
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			if x, err = links.PaymentByKeyTx(ctx, tx, "bill-pay-now:"+key); err != nil || x == nil {
				return err
			}
			return billFailedWordsTx(ctx, tx, x)
		}); err == nil && x != nil {
			writeJSON(w, http.StatusOK, billPayAgain(p, st, x))
			return
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := billPayNowOut{State: state, Payment: &pay, RunID: pay.RunID, Route: pay.Route, TurnedOn: turnedOn}
	if now {
		// The bill's open account number is closed once this payment is
		// paid, never before (closeBillTransfers): one that fails or is
		// rejected leaves it open.
		step := billPayNowStep
		if pay.Route == "wallet" {
			step = billWalletStep
		}
		user, roles, run := p.UserID, append([]string(nil), p.Roles...), *pay.RunID
		if !s.billVote(ctx, p.TenantID, run, step, user, roles, method, bill.Reference) {
			s.background(ctx, "bill paid now", func(ctx context.Context) {
				s.payNowVote(ctx, p.TenantID, run, step, user, roles, method, bill.Reference)
			})
		}
		if pay.Route == "wallet" {
			// Wallet to wallet is made at once: the answer waits a moment
			// for it, and the supplier's line is written at once after.
			if x, err := s.billPayAwait(ctx, p.TenantID, pay.ID); err == nil {
				out.Payment, out.State, out.Reason = &x, billPayState(x), x.Reason
			}
			if out.State == "paid" {
				// Paid: the account number open for the bill is closed now
				// (its card says not to send to it); money that still comes
				// into it is kept as credit, with a credit note.
				s.closeBillTransfers(ctx, p.TenantID)
				s.background(ctx, "bill paid wallet to wallet", func(ctx context.Context) {
					if _, err := s.walletTransfersInOf(ctx, p.TenantID); err != nil {
						s.warn("bills: the supplier's line, wallet to wallet; the sweep tries again", "bill", bill.Reference, "err", err)
					}
				})
			}
		}
	} else {
		out.Approvers = s.billApprovers(ctx, p.TenantID, st)
	}
	s.diaryChange(ctx, p, buyerStepWords("pay", bill.Reference, bill.SupplierName, pay.AmountKobo))
	writeJSON(w, http.StatusAccepted, out)
}

// billSetupWaiting answers Pay from wallet while paying bills waits for a
// second person to approve publishing it (four eyes): nothing paid, whom
// it waits for, since when.
func (s *Server) billSetupWaiting(w http.ResponseWriter, r *http.Request, st billPaySettings, route string) {
	out := billPayNowOut{State: "setup_approval", Route: route}
	if err := s.tx(r, func(tx pgx.Tx) error {
		wait, err := s.billSetupWaitOf(r.Context(), tx, st)
		if wait != nil {
			out.Approvers, out.Since = wait.Approvers, &wait.Since
		}
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, out)
}

// billPayAgain is the answer to a repeat of a payment already started.
func billPayAgain(p *Principal, st billPaySettings, x *links.BillPayment) *billPayNowOut {
	out := &billPayNowOut{State: billPayState(*x), Payment: x, RunID: x.RunID, Route: x.Route, Reason: x.Reason}
	if !mayPayBillNow(p, st) && x.Status == "pending" {
		out.State = "approval"
	}
	return out
}

// errKeyBusy: a request with the same Idempotency-Key is still being
// answered, for longer than a repeat waits.
var errKeyBusy = fmt.Errorf("%w: a request with this Idempotency-Key is still under way; try again in a moment", errConflict)

// holdKey holds key (a session advisory lock, on a connection of its own)
// until release is called: a second request with the same key waits for
// the first to be answered, up to half a minute. The lock is let go
// before the connection goes back to the pool, or the connection is
// closed.
func (s *Server) holdKey(ctx context.Context, key string) (func(), error) {
	conn, err := s.Store.Pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		var got bool
		if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1, 1))`, key).Scan(&got); err != nil {
			conn.Release()
			return nil, err
		}
		if got {
			break
		}
		if time.Now().After(deadline) {
			conn.Release()
			return nil, errKeyBusy
		}
		select {
		case <-ctx.Done():
			conn.Release()
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return func() {
		c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, err := conn.Exec(c, `SELECT pg_advisory_unlock(hashtextextended($1, 1))`, key); err != nil {
			// Never back to the pool holding it.
			_ = conn.Conn().Close(c)
		}
		conn.Release()
	}, nil
}

// billPayPin checks the payer's PIN for paying a bill at once, counted
// with the approvals' tries as a payment's PIN is (payments_pin.go): over
// the PIN's one-payment limit it is the passkey's, in Approvals.
func (s *Server) billPayPin(r *http.Request, b links.Bill, in billPayNowIn) error {
	ctx := r.Context()
	p := principalFrom(ctx)
	if in.PIN == "" {
		return refusePay(http.StatusBadRequest, "pin", "Enter your PIN to pay from your wallet.")
	}
	if _, err := s.pinForPay(ctx, p.UserID); err != nil {
		return err
	}
	t, err := s.tryPin(ctx, p.UserID, in.PIN)
	switch {
	case err != nil:
		return err
	case t.None:
		return refusePay(http.StatusForbidden, "no_pin", "You have no PIN set. Use your passkey.")
	case t.LockedUntil != nil:
		return refusePay(http.StatusForbidden, "pin_locked", "Your PIN is locked after too many wrong tries: use your passkey instead.")
	}
	if t.Right {
		return nil
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := auditTx(r, tx, "bill.pay_now.pin.fail", b.Reference, map[string]any{"failures": t.Failures}); err != nil || !t.NowLocked {
			return err
		}
		return auditTx(r, tx, "bill.pay_now.pin.locked", b.Reference, map[string]any{"minutes": int(waPinWindow.Minutes())})
	}); err != nil {
		return err
	}
	if t.NowLocked {
		return refusePay(http.StatusForbidden, "pin_locked", "Too many wrong PINs: your PIN is locked for 15 minutes. Use your passkey instead.")
	}
	return refusePay(http.StatusForbidden, "pin_wrong", fmt.Sprintf("That PIN is not right. %d tries left.", waPinMaxFailures-t.Failures))
}

// billPayerVote is the payer's own approval of a bill's run, confirmed in
// the sheet with method (pin, fingerprint, passkey).
func billPayerVote(ctx context.Context, tenant, run uuid.UUID, step string, user uuid.UUID, roles []string, method, reference string) runtime.Vote {
	return runtime.Vote{UserID: user, Roles: roles, Decision: "approved", Channel: "api", StepUp: billVoteStepUp(method),
		Audit: func(tx pgx.Tx, res runtime.VoteResult) error {
			raw, _ := json.Marshal(map[string]any{"decision": "approved", "result": res.Status, "step_up": method, "pay_now": reference, "self_approved": res.SelfApproved})
			_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'approval.decide', $3, $4)`, tenant, user.String(), run.String()+"/"+step, raw)
			return err
		}}
}

// voteRefused says whether an approval's rules refused a vote (another
// person must approve, a step-up is missing, it was decided or closed):
// left to them, never tried again.
func voteRefused(err error) bool {
	return errors.Is(err, runtime.ErrNotAllowed) || errors.Is(err, runtime.ErrAlreadyDecided) || errors.Is(err, runtime.ErrApprovalClosed) ||
		errors.Is(err, runtime.ErrStepUpRequired)
}

// billVote casts the payer's approval at once, when the run's sign-off
// is open already (wallet to wallet it is the run's first step): true
// when it was cast, or refused by the approval's rules (left to them);
// false when the sign-off is not open yet or the vote failed otherwise
// (the caller tries again in the background: payNowVote).
func (s *Server) billVote(ctx context.Context, tenant, run uuid.UUID, step string, user uuid.UUID, roles []string, method, reference string) bool {
	ref := runtime.RunRef{ID: run, TenantID: tenant}
	for try := 0; try < 2; try++ {
		_, err := s.Store.VoteApproval(ctx, ref, step, billPayerVote(ctx, tenant, run, step, user, roles, method, reference))
		switch {
		case err == nil:
			return true
		case voteRefused(err):
			s.Logger.Info("bills: paid now, but the approval's rules ask for another person", "tenant", tenant, "bill", reference, "err", err)
			return true
		case !errors.Is(err, runtime.ErrNotFound):
			s.Logger.Warn("bills: casting the payer's approval failed; tried again in the background", "tenant", tenant, "bill", reference, "err", err)
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(300 * time.Millisecond):
		}
	}
	return false
}

// payNowVote casts the payer's PIN-confirmed approval of a bill's run once
// it reaches its sign-off; a vote the approval's rules refuse leaves it to
// the approvers, as Pay does.
func (s *Server) payNowVote(ctx context.Context, tenant, run uuid.UUID, step string, user uuid.UUID, roles []string, method, reference string) {
	wait := s.BillPayNowWait
	if wait <= 0 {
		wait = 2 * time.Minute
	}
	deadline := time.Now().Add(wait)
	ref := runtime.RunRef{ID: run, TenantID: tenant}
	failures := 0
	for {
		var status string
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT status FROM approvals WHERE run_id = $1 AND step_id = $2`, run, step).Scan(&status)
		})
		switch {
		case err == nil && status == "open":
			_, err = s.Store.VoteApproval(ctx, ref, step, billPayerVote(ctx, tenant, run, step, user, roles, method, reference))
			switch {
			case err == nil:
				return
			case voteRefused(err):
				s.Logger.Info("bills: paid now, but the approval's rules ask for another person", "tenant", tenant, "bill", reference, "err", err)
				return
			}
		case err == nil:
			return // decided already
		case errors.Is(err, pgx.ErrNoRows):
			err = nil // not at its sign-off yet
		}
		if err != nil {
			// Not the rules: tried again, a few times.
			failures++
			if failures >= payNowVoteTries {
				s.Logger.Error("bills: paid now, but the payer's approval could not be cast; it waits in Approvals", "tenant", tenant, "bill", reference,
					"tries", failures, "err", err)
				return
			}
			s.Logger.Warn("bills: casting the payer's approval; trying again", "tenant", tenant, "bill", reference, "try", failures, "err", err)
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			s.Logger.Warn("bills: paid now, but the run did not reach its sign-off in time; it waits in Approvals", "tenant", tenant, "bill", reference)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// payNowVoteTries is how often payNowVote tries to cast a vote that failed
// for a reason other than the approval's rules.
const payNowVoteTries = 5

// billApprovers are the first names of those who approve paying bills.
func (s *Server) billApprovers(ctx context.Context, tenant uuid.UUID, st billPaySettings) []string {
	role := st.ApproverRole
	if role == "" {
		role = "owner"
	}
	var out []string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE tenant_id = $1 AND (role = $2 OR role = 'owner')`, tenant, role)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, id := range ids {
			var name string
			if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, id).Scan(&name); err == nil && firstWord(name) != "" {
				out = append(out, firstWord(name))
			}
		}
		return nil
	}); err != nil {
		s.Logger.Warn("bills: who approves", "err", err)
	}
	return out
}

// closeBillTransfers closes, for the business's payments of bills paid
// that asked for it (Pay from wallet), the account numbers open for each
// bill's invoice, on the seller's side (entered through the link), and
// mirrors the bill so its transfer reads closed: by wallet (wallet to
// wallet) or paid (by bank, once the payout was confirmed). Only once a
// payment is paid: one that failed or was rejected leaves the number
// open. A failure leaves it open too, for the next tick (money into it is
// kept as credit all the same once the bill is paid).
func (s *Server) closeBillTransfers(ctx context.Context, tenant uuid.UUID) {
	var due []links.BillPayment
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		due, err = links.TransferToCloseTx(ctx, tx)
		return err
	}); err != nil {
		s.Logger.Warn("bills: the account numbers to close", "tenant", tenant, "err", err)
		return
	}
	for _, pay := range due {
		by := "paid"
		if pay.Route == "wallet" {
			by = "wallet"
		}
		var seller, source uuid.UUID
		var link uuid.UUID
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `SELECT source_id, link_id FROM bills WHERE id = $1`, pay.BillID).Scan(&source, &link); err != nil {
				return err
			}
			// Marked first, in the buyer's scope: the seller's alone follows.
			if err := links.MarkTransferClosedTx(ctx, tx, pay.ID); err != nil {
				return err
			}
			detail, _ := json.Marshal(map[string]any{"bill": pay.Reference, "payment": pay.ID})
			var err error
			if seller, err = links.EnterTx(ctx, tx, link, "link.bill.transfer_closed", detail, links.Actor{Type: "system", ID: "bills"}); err != nil {
				return err
			}
			return invoicing.CloseAccounts(ctx, tx, seller, &source, nil, by, "")
		})
		if err != nil {
			s.Logger.Warn("bills: closing a bill's account number", "bill", pay.Reference, "err", err)
			continue
		}
		if _, err := s.mirrorInvoice(ctx, seller, source); err != nil {
			s.Logger.Warn("bills: the bill after closing its number", "bill", pay.Reference, "err", err)
		}
	}
}
