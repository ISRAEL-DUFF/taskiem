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
	State   string            `json:"state"`
	Payment links.BillPayment `json:"payment"`
	RunID   uuid.UUID         `json:"run_id"`
	// Route: wallet or bank.
	Route string `json:"route"`
	// Reason: why it failed, in words.
	Reason string `json:"reason,omitempty"`
	// Approvers are the first names of those who may approve it (state
	// approval): "Sent to Tunde to approve".
	Approvers []string `json:"approvers,omitempty"`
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
// (state paid). A repeat answers the payment it started.
func (s *Server) payBillNow(w http.ResponseWriter, r *http.Request) {
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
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
		if err := idemLockTx(ctx, tx, "bill-pay-now:"+p.TenantID.String()+":"+key); err != nil {
			return err
		}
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
		if x == nil || x.RunID == nil {
			return nil
		}
		if err := billFailedWordsTx(ctx, tx, x); err != nil {
			return err
		}
		again = &billPayNowOut{State: billPayState(*x), Payment: *x, RunID: *x.RunID, Route: x.Route, Reason: x.Reason}
		if !mayPayBillNow(p, st) && x.Status == "pending" {
			again.State = "approval"
		}
		return nil
	}); err != nil {
		s.fail(w, r, billErr(err))
		return
	}
	if again != nil {
		writeJSON(w, http.StatusOK, again)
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
	state := "approval"
	if now {
		state = "paying"
	}
	via := billPayVia{ConfirmedWith: method, Key: "bill-pay-now:" + key}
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
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := billPayNowOut{State: state, Payment: pay, RunID: *pay.RunID, Route: pay.Route}
	if now {
		// Paying from the wallet closes an account number open for the
		// bill: its card says not to send to it (receipts.go). Money that
		// still comes into it is kept as credit, with a credit note.
		s.closeBillTransfer(ctx, p, bill)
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
				out.Payment, out.State, out.Reason = x, billPayState(x), x.Reason
			}
			if out.State == "paid" {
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

// billVote casts the payer's approval at once, when the run's sign-off
// is open already (wallet to wallet it is the run's first step): true
// when it was cast, or refused by the approval's rules (left to them).
func (s *Server) billVote(ctx context.Context, tenant, run uuid.UUID, step string, user uuid.UUID, roles []string, method, reference string) bool {
	ref := runtime.RunRef{ID: run, TenantID: tenant}
	for try := 0; try < 2; try++ {
		_, err := s.Store.VoteApproval(ctx, ref, step, billPayerVote(ctx, tenant, run, step, user, roles, method, reference))
		switch {
		case err == nil:
			return true
		case !errors.Is(err, runtime.ErrNotFound):
			s.Logger.Info("bills: paid now, but the approval's rules ask for another person", "tenant", tenant, "bill", reference, "err", err)
			return true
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
	for {
		var status string
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT status FROM approvals WHERE run_id = $1 AND step_id = $2`, run, step).Scan(&status)
		})
		switch {
		case err == nil && status == "open":
			if _, err := s.Store.VoteApproval(ctx, ref, step, billPayerVote(ctx, tenant, run, step, user, roles, method, reference)); err != nil {
				s.Logger.Info("bills: paid now, but the approval's rules ask for another person", "tenant", tenant, "bill", reference, "err", err)
			}
			return
		case err == nil:
			return // decided already
		case !errors.Is(err, pgx.ErrNoRows):
			s.Logger.Warn("bills: paying now", "tenant", tenant, "bill", reference, "err", err)
			return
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

// closeBillTransfer closes the account numbers open for a bill's invoice,
// on the seller's side (entered through the link), and mirrors the bill so
// its transfer reads closed. A failure leaves the number open: money into
// it is then kept as credit all the same.
func (s *Server) closeBillTransfer(ctx context.Context, p *Principal, b links.Bill) {
	var seller, source uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT source_id FROM bills WHERE id = $1`, b.ID).Scan(&source); err != nil {
			return err
		}
		detail, _ := json.Marshal(map[string]any{"bill": b.Reference})
		var err error
		if seller, err = links.EnterTx(ctx, tx, b.LinkID, "link.bill.transfer_closed", detail, links.Actor{Type: p.ActorType(), ID: p.Actor()}); err != nil {
			return err
		}
		return invoicing.CloseAccounts(ctx, tx, seller, &source, nil, "wallet", "")
	})
	if err != nil {
		s.Logger.Warn("bills: closing a bill's account number", "bill", b.Reference, "err", err)
		return
	}
	if _, err := s.mirrorInvoice(ctx, seller, source); err != nil {
		s.Logger.Warn("bills: the bill after closing its number", "bill", b.Reference, "err", err)
	}
}
