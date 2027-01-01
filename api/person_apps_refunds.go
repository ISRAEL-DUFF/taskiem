package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// Business apps, the company's side of paying (docs/contracts/app-v1.md,
// "Being paid" and "Sending it back"): what was asked for and what became
// of it, and money sent back, out of the company's own Taskiem wallet, to
// the wallet of the person who paid and to nobody else. A refund is a row
// (app_payment_refunds) that the round of person_apps_pay.go sends; asked
// of the wallet under one key, it goes once however often it is asked.

// appPaymentOut is a payment as the company sees it.
type appPaymentOut struct {
	Payment    string    `json:"payment"`
	Ref        string    `json:"ref"`
	Request    string    `json:"request"`
	Customer   string    `json:"customer"`
	For        string    `json:"for"`
	AmountKobo int64     `json:"amount_kobo"`
	Until      time.Time `json:"until"`
	// State: asked, declined, cancelled, expired or paid.
	State    string     `json:"state"`
	PaidKobo *int64     `json:"paid_kobo,omitempty"`
	PaidAt   *time.Time `json:"paid_at,omitempty"`
	How      string     `json:"how,omitempty"`
	Late     bool       `json:"late,omitempty"`
	// Answered: when the company's system said it has it; Why is what went
	// wrong the last time it was told, while it has not.
	Answered  *time.Time     `json:"answered_at,omitempty"`
	GaveUp    *time.Time     `json:"gave_up_at,omitempty"`
	Why       string         `json:"why,omitempty"`
	Tries     int            `json:"tries"`
	Refunds   []appRefundOut `json:"refunds"`
	CreatedAt time.Time      `json:"created_at"`
}

// appRefundOut is money sent back of one.
type appRefundOut struct {
	Ref        string `json:"ref"`
	AmountKobo int64  `json:"amount_kobo"`
	// State: due, short (your wallet has too little: it goes by itself once
	// there is more), sent, or by_hand.
	State string `json:"state"`
	// Reason: company, twice (they paid twice) or wrong_amount.
	Reason    string     `json:"reason"`
	ShortKobo *int64     `json:"short_kobo,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
}

func appPaymentOutTx(ctx context.Context, tx pgx.Tx, y appPayRow) (appPaymentOut, error) {
	out := appPaymentOut{Payment: bizapps.PaymentID(y.ID), Ref: y.Ref, Request: bizapps.RequestID(y.Request, false), Customer: y.Customer, For: y.For, AmountKobo: y.Amount, Until: y.Until, State: y.State,
		PaidKobo: y.Paid, PaidAt: y.PaidAt, How: deref(y.How), Late: y.Late, Answered: y.ToldAt, GaveUp: y.GaveUp, Tries: y.Tries, CreatedAt: y.Created}
	if y.State == "asked" && time.Now().After(y.Until) {
		out.State = "expired"
	}
	if y.ToldAt == nil {
		out.Why = strOr(y.Why)
	}
	rows, err := tx.Query(ctx, `SELECT ref, amount_kobo, state, reason, short_kobo, created_at, sent_at FROM app_payment_refunds WHERE payment_id = $1 ORDER BY created_at`, y.ID)
	if err != nil {
		return out, err
	}
	out.Refunds, err = pgx.CollectRows(rows, pgx.RowToStructByPos[appRefundOut])
	out.Refunds = nonNil(out.Refunds)
	return out, err
}

// appPaymentOf is a payment of the company's by its number.
func appPaymentOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, number, lock string) (appPayRow, error) {
	id, ok := bizapps.ParsePaymentID(number)
	if !ok {
		return appPayRow{}, pgx.ErrNoRows
	}
	return scanAppPay(tx.QueryRow(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE id = $1 AND tenant_id = $2`+lock, id, tenant))
}

const errNoAppPayment = "No payment of yours has that number."

// businessAppPayment is GET /v1/app/payments/{payment}, for the company's
// own system.
func (s *Server) businessAppPayment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var out appPaymentOut
	err := s.tx(r, func(tx pgx.Tx) error {
		y, err := appPaymentOf(ctx, tx, principalFrom(ctx).TenantID, chi.URLParam(r, "payment"), "")
		if err != nil {
			return err
		}
		out, err = appPaymentOutTx(ctx, tx, y)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, errNoAppPayment)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// businessAppPayments is GET /v1/app/payments: the newest first, 50 at a
// time (before: the last one's number); open=1 those paid and not answered
// for only.
func (s *Server) businessAppPayments(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	before := uuid.Max
	if v := r.URL.Query().Get("before"); v != "" {
		id, ok := bizapps.ParsePaymentID(v)
		if !ok {
			s.fail(w, r, fmt.Errorf("%w: before is a payment's number", errBadRequest))
			return
		}
		before = id
	}
	out := []appPaymentOut{}
	var waiting int
	more := false
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE tenant_id = $1 AND id < $2 AND ($3 = false OR state = 'paid' AND told_at IS NULL) ORDER BY id DESC LIMIT 51`, tenant, before, r.URL.Query().Get("open") == "1")
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (appPayRow, error) { return scanAppPay(r) })
		if err != nil {
			return err
		}
		more = len(list) > 50
		for _, y := range list[:min(len(list), 50)] {
			x, err := appPaymentOutTx(ctx, tx, y)
			if err != nil {
				return err
			}
			out = append(out, x)
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app_payments WHERE tenant_id = $1 AND state = 'paid' AND told_at IS NULL`, tenant).Scan(&waiting)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"payments": out, "more": more, "unanswered": waiting})
}

// refundAppPayment is POST /v1/app/payments/{payment}/refund {ref,
// amount_kobo}, from the company's own system: money sent back to who paid
// it, all that is left of it when it does not say how much. The same ref
// twice is one refund.
func (s *Server) refundAppPayment(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	var in struct {
		Ref        string `json:"ref"`
		AmountKobo int64  `json:"amount_kobo"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if !bizapps.GoodPayRef(in.Ref) || strings.HasPrefix(in.Ref, "taskiem:") {
		writeErr(w, http.StatusUnprocessableEntity, "ref is your own number for this refund: up to 64 letters, digits, dots, dashes, colons, slashes or underscores.")
		return
	}
	if in.AmountKobo < 0 {
		writeErr(w, http.StatusUnprocessableEntity, "amount_kobo is how much to send back, in kobo. Leave it out to send back all of it.")
		return
	}
	var out appPaymentOut
	var id uuid.UUID
	heard := false
	err := s.tx(r, func(tx pgx.Tx) error {
		y, err := appPaymentOf(ctx, tx, tenant, chi.URLParam(r, "payment"), " FOR UPDATE")
		if err != nil {
			return err
		}
		if y.State != "paid" {
			return customerSendErr{http.StatusConflict, "That was not paid, so there is nothing to send back."}
		}
		var had int64
		err = tx.QueryRow(ctx, `SELECT amount_kobo FROM app_payment_refunds WHERE payment_id = $1 AND ref = $2`, y.ID, in.Ref).Scan(&had)
		switch {
		case err == nil && in.AmountKobo != 0 && had != in.AmountKobo:
			return customerSendErr{http.StatusConflict, "You used that ref already, for " + invoicing.Naira(had) + ". Give each refund a ref of its own."}
		case err == nil:
			out, err = appPaymentOutTx(ctx, tx, y)
			return err
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		var gone int64
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo), 0) FROM app_payment_refunds WHERE payment_id = $1 AND reason = 'company'`, y.ID).Scan(&gone); err != nil {
			return err
		}
		left := *y.Paid - gone
		amount := cmp.Or(in.AmountKobo, left)
		if left <= 0 || amount > left {
			return customerSendErr{http.StatusConflict, "Only " + invoicing.Naira(max(left, 0)) + " of it is left to send back."}
		}
		id = uuid.Must(uuid.NewV7())
		if _, err := tx.Exec(ctx, `INSERT INTO app_payment_refunds (id, tenant_id, payment_id, ref, amount_kobo, entry_id) VALUES ($1, $2, $3, $4, $5, $6)`, id, tenant, y.ID, in.Ref, amount, y.Entry); err != nil {
			return err
		}
		if err := auditTx(r, tx, "app.payment.refund", bizapps.PaymentID(y.ID), map[string]any{"amount_kobo": amount, "ref": in.Ref}); err != nil {
			return err
		}
		// All of it sent back is an answer to it: nobody waits for another.
		if y.ToldAt == nil && y.Run == nil && amount == left {
			if _, err := tx.Exec(ctx, `UPDATE app_payments SET told_at = now(), why = NULL WHERE id = $1`, y.ID); err != nil {
				return err
			}
			if err := s.keepAppPaidAnswer(ctx, tx, y, bizapps.Reply{Sorry: &bizapps.Sorry{Text: "We are sending this money back to you."}}, 0); err != nil {
				return err
			}
			now := time.Now()
			y.ToldAt, heard = &now, true
		}
		out, err = appPaymentOutTx(ctx, tx, y)
		return err
	})
	var said customerSendErr
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeErr(w, http.StatusNotFound, errNoAppPayment)
		return
	case errors.As(err, &said):
		writeErr(w, said.code, said.msg)
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	if id != uuid.Nil {
		s.background(ctx, "app refund", func(ctx context.Context) {
			if heard {
				// Its money back is no word from its system for the others; but
				// with nobody left waiting, it is not slow.
				if err := s.lookAppHold(ctx, tenant); err != nil {
					s.warn("apps: whether a company confirms payments; looked at again soon", "tenant", tenant, "err", err)
				}
			}
			if err := s.sendAppRefund(ctx, tenant, id); err != nil {
				s.warn("apps: sending money back; tried again soon", "tenant", tenant, "refund", id, "err", err)
			}
		})
	}
	writeJSON(w, http.StatusAccepted, out)
}

// appRefundRow is a refund as it is sent.
type appRefundRow struct {
	ID, Tenant, Payment, Entry uuid.UUID
	Person                     *uuid.UUID
	Amount                     int64
	Reason, State, For, Ref    string
	Attempt, Tries             int
	AskedAt                    *time.Time
}

// appRefundHold is how long one sending holds a refund.
const appRefundHold = 2 * time.Minute

// sendAppRefund sends one refund due, wallet to wallet, once. As an order's
// refund (sendOrderRefund): too little in the wallet, it waits for more and
// goes by itself; no wallet to send it to, the company sends it itself;
// held by Taskiem, it waits; asked for and never answered, it is asked
// again under the same key, so it goes once.
func (s *Server) sendAppRefund(ctx context.Context, tenant, id uuid.UUID) error {
	ctx = context.WithoutCancel(ctx)
	var x appRefundRow
	onHold := false
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT r.id, r.tenant_id, r.payment_id, r.entry_id, y.person_id, r.amount_kobo, r.reason, r.state, y.what_for, y.ref, r.attempt, r.tries, r.asked_at
			FROM app_payment_refunds r JOIN app_payments y ON y.id = r.payment_id WHERE r.id = $1 AND r.tenant_id = $2 AND r.state IN ('due', 'short') AND r.next_at <= now() FOR UPDATE OF r SKIP LOCKED`, id, tenant).
			Scan(&x.ID, &x.Tenant, &x.Payment, &x.Entry, &x.Person, &x.Amount, &x.Reason, &x.State, &x.For, &x.Ref, &x.Attempt, &x.Tries, &x.AskedAt); err != nil {
			return err
		}
		held, err := payouts.Check(ctx, tx, tenant, true)
		if err != nil {
			return err
		}
		onHold = held != nil
		wait := max(appRefundHold, min(time.Minute<<min(x.Tries, 6), time.Hour))
		_, err = tx.Exec(ctx, `UPDATE app_payment_refunds SET tries = tries + 1, next_at = now() + $2::interval WHERE id = $1`, id, wait.String())
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil || onHold && x.AskedAt == nil {
		return err // held: it goes by itself once it is not
	}
	set := func(state string, short *int64) error {
		news := false
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			// Refused by the wallet, nothing moved: asked for anew next time.
			tag, err := tx.Exec(ctx, `UPDATE app_payment_refunds SET state = $2, short_kobo = $3, asked_at = NULL, attempt = attempt + CASE WHEN asked_at IS NULL THEN 0 ELSE 1 END WHERE id = $1 AND state <> 'sent'`, id, state, short)
			news = err == nil && tag.RowsAffected() > 0 && state != x.State
			return err
		}); err != nil || !news {
			return err
		}
		what := invoicing.Naira(x.Amount) + " for " + x.For
		if state == "short" {
			s.tellOwnersAt(ctx, tenant, "A refund waits for money", "Your wallet has too little to send back "+what+". Add money, and it goes by itself.", "/app")
		} else {
			s.tellOwnersAt(ctx, tenant, "A refund for you to send", what+" could not be sent back to a Taskiem wallet. Send it to who paid yourself, from your bank or your wallet.", "/app")
		}
		return nil
	}
	space := uuid.Nil
	if x.Person != nil {
		if space, _, err = s.appSpaceOf(ctx, tenant, *x.Person); err != nil {
			return err
		}
	}
	var from, to string
	can := false
	if space != uuid.Nil {
		if from, to, can, err = s.refundWalletsOf(ctx, tenant, space); err != nil {
			return err
		}
	}
	rails := s.accountRails()
	var rl invoicing.Rail
	if can = can && rails != nil; can {
		rl, err = rails.ResolveChannel(ctx, tenant, "iswallet/"+secrets.PlatformName, "pay_wallet")
		if err != nil && !errors.Is(err, invoicing.ErrNoRail) {
			return err
		}
		can = err == nil && rl.Maps("pay_wallet")
	}
	if !can {
		if x.AskedAt != nil && (onHold || time.Since(*x.AskedAt) < refundGiveUp) {
			return errors.New("the wallet a refund went from cannot be asked how it ended just now")
		}
		return set("by_hand", nil)
	}
	again := x.AskedAt != nil
	if !again {
		if have, ok := s.payBalance(ctx, tenant, rl); ok && have < x.Amount {
			short := x.Amount - max(have, 0)
			return set("short", &short)
		}
		now := time.Now()
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE app_payment_refunds SET asked_at = now(), state = 'due' WHERE id = $1`, id)
			return err
		}); err != nil {
			return err
		}
		x.AskedAt = &now
	}
	in := map[string]any{"source": from, "wallet_id": to, "amount_kobo": x.Amount, "currency": "NGN", "narration": cutRunes("Money back: "+x.For, 80)}
	key := effects.KeyInput{TenantID: tenant.String(), Seed: "app-refund:" + id.String(), StepID: "refund", AttemptGroup: x.Attempt}
	var out map[string]any
	switch {
	case onHold:
		if out, err = rails.Look(ctx, tenant, rl, "pay_wallet", in, key); errors.Is(err, connector.ErrNotFound) {
			// It never went: it waits until payments are not held.
			return s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE app_payment_refunds SET asked_at = NULL, attempt = attempt + 1 WHERE id = $1`, id)
				return err
			})
		} else if err != nil {
			return fmt.Errorf("payments out are on hold, and what became of a refund asked for before is not known yet: %w", err)
		}
	case again:
		out, err = rails.CallAgain(ctx, tenant, rl, "pay_wallet", in, key, *x.AskedAt)
	default:
		out, err = rails.Call(ctx, tenant, rl, "pay_wallet", in, key)
	}
	if err != nil && !errors.Is(err, effects.ErrFatal) && time.Since(*x.AskedAt) >= refundUnknownFor {
		found, lost := rails.Look(ctx, tenant, rl, "pay_wallet", in, key)
		switch {
		case lost == nil:
			out, err = found, nil
		case !errors.Is(lost, connector.ErrNotFound) && time.Since(*x.AskedAt) < refundGiveUp:
			return lost
		}
	}
	switch {
	case err != nil && strings.Contains(err.Error(), "INSUFFICIENT_FUNDS"):
		have, _ := s.payBalance(ctx, tenant, rl)
		short := max(x.Amount-max(have, 0), 1)
		return set("short", &short)
	case errors.Is(err, effects.ErrFatal), err != nil && time.Since(*x.AskedAt) >= refundUnknownFor:
		s.warn("apps: a refund did not go; the company is asked to send it", "tenant", tenant, "refund", id, "err", err)
		return set("by_hand", nil)
	case err != nil:
		return err
	}
	e, ok := moneylog.FromPayout(runtime.WalletTransferChannel, in, out)
	if !ok {
		return errors.New("a refund's answer did not say it was made")
	}
	e.Kind, e.Corrects = "refund", &x.Entry
	if err := db.InTenantTxRetry(ctx, s.Store.Pool, []uuid.UUID{tenant}, false, func(tx pgx.Tx) error { return s.appRefundedTx(ctx, tx, x, e, to) }); err != nil {
		return err
	}
	if _, err := s.walletTransfersInOf(ctx, tenant); err != nil {
		s.warn("apps: the person's line of a refund; the sweep tries again", "tenant", tenant, "err", err)
	}
	return nil
}

// appRefundedTx records a refund that went, in the company's scope, once:
// its money out, what it gave back off the payment, and the transfer for
// the person's own line.
func (s *Server) appRefundedTx(ctx context.Context, tx pgx.Tx, x appRefundRow, e moneylog.Entry, to string) error {
	if err := moneylog.LockEntry(ctx, tx, x.Entry); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE app_payment_refunds SET state = 'sent', sent_at = now(), payout_ref = $2, short_kobo = NULL WHERE id = $1 AND state <> 'sent'`, x.ID, e.Reference)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	out, _, err := s.moneyLog().RecordTx(ctx, tx, x.Tenant, e)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, x.Tenant, e.Reference, to, x.Amount); err != nil {
		return err
	}
	if x.Reason != "company" {
		// Marked as money to send back when it came: it was sent.
		if _, err := tx.Exec(ctx, `UPDATE money_entry_reasons SET sent_back_entry = $3, sent_back_by = 'system:app', sent_back_at = now()
			WHERE tenant_id = $1 AND entry_id = $2 AND reason = 'not_ours' AND undoes IS NULL AND sent_back_at IS NULL`, x.Tenant, x.Entry, out); err != nil {
			return err
		}
	}
	return s.matcher().TakeBackTx(ctx, tx, x.Tenant, x.Entry, out, x.Amount, nil)
}
