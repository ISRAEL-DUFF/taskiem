package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// The payment a group agreed to (docs/spec/pay-together.md §5.7, §7.1): one
// for a bill, to the account or the wallet everyone saw, from the group's
// wallet, now and by the round every 15 seconds until it is over
// (RunTogetherMoney). It is asked for, asked again and looked up as money
// going back is (together_back.go): a lost answer is never sent anew.
//
// A day's limit, a hold or too little there waits, and it goes by itself. A
// clear refusal is stuck, with the money still in the group's wallet: it is
// tried again, or given back, as who asked or an admin says. It leaves the
// bill's ledger when the bank says it arrived; what is left of the fee goes
// back to who paid.

// togetherOut is a bill's payment.
type togetherOut struct {
	ID, Together uuid.UUID
	Amount       int64
	State        string
	Attempt      int
	Tries        int
	AskedAt      *time.Time
	Payout       *string
	Created      time.Time
	Title        string
	Total        int64
	Kind         string
	Name         string
	Code         *string
	Sealed       map[string]any
	ToSpace      *uuid.UUID
}

// sendTogetherTx sets bill b, which the caller holds and two agreed to, on
// its way, and answers its payment.
func sendTogetherTx(ctx context.Context, tx pgx.Tx, space uuid.UUID, b togetherRow) (uuid.UUID, error) {
	id := uuid.Must(uuid.NewV7())
	if b.PayeeKind == nil || b.Pay == nil {
		return id, errTogetherNotNow
	}
	if _, err := tx.Exec(ctx, `INSERT INTO together_outs (id, tenant_id, together_id, amount_kobo) VALUES ($1, $2, $3, $4)`, id, space, b.ID, *b.Pay); err != nil {
		return id, err
	}
	_, err := tx.Exec(ctx, `UPDATE togethers SET state = 'sending', state_since = now() WHERE id = $1`, b.ID)
	return id, err
}

func (s *Server) sendTogetherOutNow(ctx context.Context, space, id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	s.background(ctx, "together out", func(ctx context.Context) {
		if err := s.sendTogetherOut(ctx, space, id); err != nil {
			s.warn("together: paying a group's bill; tried again soon", "space", space, "out", id, "err", err)
		}
	})
}

// togetherOutViewTx says on v where bill b's payment stands, and answers
// whether it may be tried again.
func togetherOutViewTx(ctx context.Context, tx pgx.Tx, b togetherRow, v *togetherView) (bool, error) {
	var state string
	var why *string
	err := tx.QueryRow(ctx, `SELECT state, why, sent_at FROM together_outs WHERE together_id = $1`, b.ID).Scan(&state, &why, &v.SentAt)
	if err != nil {
		return false, err
	}
	if b.State == togetherStuck {
		v.StuckWhy = "refused"
		if deref(why) == "reversed" {
			v.StuckWhy = "reversed"
		}
		left, err := togetherLeftTx(ctx, tx, b.ID)
		return left >= b.Total, err
	}
	if b.State == togetherSending && state == "waiting" {
		v.Waits = map[string]string{"limit": "limit", "hold": "hold"}[deref(why)]
		if v.Waits == "" {
			v.Waits = "bank"
		}
	}
	return false, nil
}

// againTogether is POST /v1/me/groups/{id}/togethers/{together}/again: a
// payment the bank refused, tried again as it was agreed to, by who asked or
// an admin. 409 not_now.
func (s *Server) againTogether(w http.ResponseWriter, r *http.Request) {
	if !s.togetherOn() {
		s.payFail(w, r, errTogetherOff)
		return
	}
	s.doTogether(w, r, func(ctx context.Context, tx pgx.Tx, in togetherIn) (func(context.Context), error) {
		if !in.leads() {
			return nil, refusePay(http.StatusForbidden, "not_yours", "Only who asked, or an admin of the group, tries it again.")
		}
		left, err := togetherLeftTx(ctx, tx, in.bill.ID)
		if err != nil {
			return nil, err
		}
		if in.bill.State != togetherStuck || left < in.bill.Total {
			return nil, refusePay(http.StatusConflict, "not_now", "This cannot be tried again now. Look again.")
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `UPDATE together_outs SET state = 'due', why = NULL, attempt = attempt + 1, tries = 0, asked_at = NULL, payout_ref = NULL, fee_kobo = NULL, next_at = now()
			WHERE together_id = $1 AND state = 'stuck' RETURNING id`, in.bill.ID).Scan(&id); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE togethers SET state = 'sending', state_since = now() WHERE id = $1`, in.bill.ID); err != nil {
			return nil, err
		}
		return func(ctx context.Context) { s.sendTogetherOutNow(ctx, in.space, id) },
			groupMoneyAuditTx(ctx, tx, in.space, in.person, "together.again", in.bill.ID.String(), map[string]any{"total_kobo": in.bill.Total})
	})
}

// sendTogetherOut sends one payment due, once, or asks what became of one the
// bank has.
func (s *Server) sendTogetherOut(ctx context.Context, space, id uuid.UUID) error {
	ctx = context.WithoutCancel(ctx)
	var x togetherOut
	var left int64
	hold, number := false, ""
	err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT o.id, o.together_id, o.amount_kobo, o.state, o.attempt, o.tries, o.asked_at, o.payout_ref, o.created_at, t.title, t.total_kobo, t.payee_kind, t.payee_name, t.payee_code, t.payee_sealed, t.payee_tenant
			FROM together_outs o JOIN togethers t ON t.id = o.together_id
			WHERE o.id = $1 AND o.tenant_id = $2 AND o.state IN ('due', 'waiting', 'pending') AND o.next_at <= now() FOR UPDATE OF o SKIP LOCKED`, id, space)
		if err != nil {
			return err
		}
		if x, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[togetherOut]); err != nil {
			return err
		}
		if left, err = togetherLeftTx(ctx, tx, x.Together); err != nil {
			return err
		}
		held, err := payouts.Check(ctx, tx, space, true)
		if err != nil {
			return err
		}
		hold = held != nil
		if x.Kind == "bank" {
			v, err := s.Store.PII.OpenTx(ctx, tx, space, x.Sealed)
			if err != nil {
				return err
			}
			number = fmt.Sprint(v)
		}
		wait := max(togetherBackHold, min(time.Minute<<min(x.Tries, 6), time.Hour))
		if x.State == "pending" {
			wait = min(time.Minute<<min(x.Tries, 5), 30*time.Minute)
		}
		_, err = tx.Exec(ctx, `UPDATE together_outs SET tries = tries + 1, next_at = now() + $2::interval WHERE id = $1`, id, wait.String())
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // over, or another is at it
	}
	if err != nil {
		return err
	}
	rails := s.accountRails()
	if rails == nil {
		return errors.New("no payments accounts here")
	}
	capability := "pay_" + x.Kind
	rl, err := rails.ResolveChannel(ctx, space, "iswallet/"+secrets.PlatformName, capability)
	if err != nil {
		return err
	}
	if x.State == "pending" {
		out, err := rails.Call(ctx, space, rl, "get_payout", map[string]any{"payout_id": deref(x.Payout)}, effects.KeyInput{})
		if err != nil {
			return errors.Join(err, s.togetherOutSlow(ctx, space, x, "the bank does not say whether it arrived"))
		}
		out["payout_id"] = deref(x.Payout)
		return s.togetherOutSaid(ctx, space, x, rl.Channel(), "", out)
	}
	// From and to as they stand: a wallet on hold or closed is paid by nobody.
	from, to, closed := "", "", false
	if x.Kind == "wallet" {
		place, err := s.togetherBackPlaceOf(ctx, space, *x.ToSpace)
		if err != nil {
			return err
		}
		from, to, closed = place.From, place.To, place.Closed
		hold = hold || place.Wait != ""
	} else {
		place, err := s.togetherBackPlaceOf(ctx, space, space)
		if err != nil {
			return err
		}
		from = place.From
		frozen, err := s.numberFrozen(ctx, number)
		if err != nil {
			return err
		}
		hold, closed = hold || place.Wait != "" || frozen, place.Closed
	}
	asked := x.AskedAt != nil
	if !asked {
		switch {
		case closed:
			return s.togetherOutStuck(ctx, space, x, "refused")
		case hold:
			return s.togetherOutWaits(ctx, space, x, "hold", time.Time{})
		case left < x.Total:
			return s.togetherOutStuck(ctx, space, x, "short")
		}
		if have, ok := s.payBalance(ctx, space, rl); ok && have < x.Total {
			return s.togetherOutWaits(ctx, space, x, "short", time.Time{})
		}
		now := time.Now()
		if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE together_outs SET asked_at = $2, state = 'due', why = NULL WHERE id = $1`, id, now)
			return err
		}); err != nil {
			return err
		}
		x.AskedAt = &now
	}
	in := map[string]any{"source": from, "amount_kobo": x.Amount, "currency": "NGN", "narration": cutRunes(x.Title, 80)}
	if x.Kind == "wallet" {
		in["wallet_id"] = to
	} else {
		in["bank_code"], in["account_number"], in["account_name"] = deref(x.Code), number, x.Name
	}
	key := effects.KeyInput{TenantID: space.String(), Seed: "together-out:" + id.String(), StepID: "pay", AttemptGroup: x.Attempt}
	var out map[string]any
	switch {
	case asked && (hold || closed):
		// Asked for before, and not to be sent now: only what became of it.
		if out, err = rails.Look(ctx, space, rl, capability, in, key); errors.Is(err, connector.ErrNotFound) {
			return s.togetherOutKept(ctx, space, x, "hold", time.Time{}, false)
		} else if err != nil {
			return errors.Join(err, s.togetherOutSlow(ctx, space, x, "the bank never said whether it went"))
		}
	case asked:
		out, err = rails.CallAgain(ctx, space, rl, capability, in, key, *x.AskedAt)
	default:
		out, err = rails.Call(ctx, space, rl, capability, in, key)
	}
	if err != nil && !errors.Is(err, effects.ErrFatal) && time.Since(*x.AskedAt) >= refundUnknownFor {
		// Long asked, and never said: its records say whether it went. It is
		// not asked for anew by itself while nobody can say.
		found, lost := rails.Look(ctx, space, rl, capability, in, key)
		switch {
		case lost == nil:
			out, err = found, nil
		case errors.Is(lost, connector.ErrNotFound):
			return s.togetherOutWaits(ctx, space, x, "short", time.Time{})
		default:
			return errors.Join(lost, s.togetherOutSlow(ctx, space, x, "the bank never said whether it went"))
		}
	}
	switch {
	case errors.Is(err, effects.ErrFatal):
		return s.togetherOutRefused(ctx, space, x, err)
	case err != nil:
		return err
	}
	channel := rl.Channel()
	if x.Kind == "wallet" {
		channel = runtime.WalletTransferChannel
	}
	return s.togetherOutSaid(ctx, space, x, channel, to, out)
}

// togetherOutRefused is a payment iswallet refused, with nothing moved: what
// passes by itself waits (the day's limit until tomorrow), and what does not
// is stuck.
func (s *Server) togetherOutRefused(ctx context.Context, space uuid.UUID, x togetherOut, err error) error {
	code := iswallet.ErrorCode(err)
	s.warn("together: a group's payment was refused", "space", space, "out", x.ID, "code", code)
	switch code {
	case "EXCEEDS_DAILY_LIMIT":
		// Just after midnight in Lagos, when the day's limit is whole again.
		return s.togetherOutWaits(ctx, space, x, "limit", lagosMidnight(time.Now()).Add(5*time.Minute))
	case "CLIENT_LIMIT_EXCEEDED":
		return s.togetherOutWaits(ctx, space, x, "limit", time.Now().Add(time.Hour))
	case "SUBACCOUNT_SYNCING", "INSUFFICIENT_FUNDS":
		// A share that just landed is not there to send for a moment.
		return s.togetherOutWaits(ctx, space, x, "short", time.Time{})
	}
	return s.togetherOutStuck(ctx, space, x, "refused")
}

// lagosMidnight is the next midnight in Lagos.
func lagosMidnight(now time.Time) time.Time {
	l := now.In(lagosTZ)
	return time.Date(l.Year(), l.Month(), l.Day()+1, 0, 0, 0, 0, lagosTZ)
}

// togetherOutWaits keeps a payment that surely did not go for later: at, or
// when it was due next anyway. It is next asked for under a new key.
func (s *Server) togetherOutWaits(ctx context.Context, space uuid.UUID, x togetherOut, why string, at time.Time) error {
	return s.togetherOutKept(ctx, space, x, why, at, true)
}

func (s *Server) togetherOutKept(ctx context.Context, space uuid.UUID, x togetherOut, why string, at time.Time, anew bool) error {
	var next *time.Time
	if !at.IsZero() {
		next = &at
	}
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE together_outs SET state = 'waiting', why = $2, next_at = COALESCE($3, next_at), attempt = attempt + CASE WHEN $4 AND asked_at IS NOT NULL THEN 1 ELSE 0 END,
			asked_at = CASE WHEN $4 THEN NULL ELSE asked_at END WHERE id = $1 AND state IN ('due', 'waiting')`, x.ID, why, next, anew)
		return err
	}); err != nil {
		return err
	}
	return s.togetherOutSlow(ctx, space, x, "it waits: "+why)
}

// togetherOutSlow tells a person at Taskiem of a payment a day old.
func (s *Server) togetherOutSlow(ctx context.Context, space uuid.UUID, x togetherOut, why string) error {
	if time.Since(x.Created) < togetherBackSlow+12*time.Hour {
		return nil
	}
	return s.togetherOutAlarm(ctx, space, x, x.Amount, why)
}

func (s *Server) togetherOutAlarm(ctx context.Context, space uuid.UUID, x togetherOut, amount int64, why string) error {
	return moneywatch.Raise(ctx, s.Store.Pool, moneywatch.Alarm{Kind: moneywatch.GroupOut, Ref: x.ID.String(), Tenant: &space, AmountKobo: &amount,
		Detail: map[string]string{"why": cutRunes(why, 200), "bill": x.Together.String()}})
}

// togetherOutStuck is a payment that did not go, with the money where it was:
// whoever asked, or an admin, says what then.
func (s *Server) togetherOutStuck(ctx context.Context, space uuid.UUID, x togetherOut, why string) error {
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		if _, err := togetherTx(ctx, tx, space, x.Together, true); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE together_outs SET state = 'stuck', why = $2 WHERE id = $1 AND state IN ('due', 'waiting', 'pending')`, x.ID, why)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return togetherStuckTx(ctx, tx, space, x.Together, why)
	})
}

func togetherStuckTx(ctx context.Context, tx pgx.Tx, space, id uuid.UUID, why string) error {
	if _, err := tx.Exec(ctx, `UPDATE togethers SET state = 'stuck', state_since = now() WHERE id = $1`, id); err != nil {
		return err
	}
	if err := togetherNewsTx(ctx, tx, space, id, "stuck", nil, nil); err != nil {
		return err
	}
	return groupMoneyAuditTx(ctx, tx, space, uuid.Nil, "together.stuck", id.String(), map[string]any{"why": why})
}

// togetherOutSaid records what the bank says of a payment it took: on its
// way, arrived, or failed. toWallet is the wallet it went to, if one.
func (s *Server) togetherOutSaid(ctx context.Context, space uuid.UUID, x togetherOut, channel, toWallet string, out map[string]any) error {
	ref, _ := out["payout_id"].(string)
	if ref == "" {
		return errors.New("a payment's answer names no payment")
	}
	switch out["status"] {
	case "failed", "reversed":
		return s.togetherOutStuck(ctx, space, x, "refused")
	case "settled":
	default:
		if x.State == "pending" {
			return s.togetherOutSlow(ctx, space, x, "the bank does not say whether it arrived")
		}
		return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE together_outs SET state = 'pending', payout_ref = $2, why = NULL, tries = 0, next_at = now() + interval '15 seconds' WHERE id = $1 AND state IN ('due', 'waiting')`, x.ID, ref)
			return err
		})
	}
	e, ok := moneylog.FromPayout(channel, map[string]any{"amount_kobo": x.Amount, "currency": "NGN", "narration": x.Title}, out)
	if !ok {
		return errors.New("a payment's answer did not say it was made")
	}
	var fee, over int64
	if e.FeeKobo != nil {
		fee = *e.FeeKobo
	}
	var backs []uuid.UUID
	if err := db.InTenantTxRetry(ctx, s.Store.Pool, []uuid.UUID{space}, false, func(tx pgx.Tx) error {
		var err error
		backs, over, err = s.togetherOutSentTx(ctx, tx, space, x, e, fee, toWallet)
		return err
	}); err != nil {
		return err
	}
	if over > 0 {
		// The bank took more than the bill held: of other bills' money, which
		// Taskiem owes the group's wallet.
		if err := s.togetherOutAlarm(ctx, space, x, over, "the bank's fee was more than the bill left for it: put the difference back into the group's wallet"); err != nil {
			return err
		}
	}
	s.sendTogetherBacksNow(ctx, space, backs)
	if x.Kind == "wallet" {
		if _, err := s.walletTransfersInOf(ctx, space); err != nil {
			s.warn("together: the line of who was paid; the sweep tries again", "space", space, "err", err)
		}
	}
	return nil
}

// togetherOutSentTx records a payment that arrived (tx: in the group's money
// space), once: its line, its move out of the bill's ledger, the bill done,
// and what is left of the fee owed back to who paid. over is what the bank
// took beyond what the bill held.
func (s *Server) togetherOutSentTx(ctx context.Context, tx pgx.Tx, space uuid.UUID, x togetherOut, e moneylog.Entry, fee int64, toWallet string) (backs []uuid.UUID, over int64, err error) {
	if _, err := togetherTx(ctx, tx, space, x.Together, true); err != nil {
		return nil, 0, err
	}
	tag, err := tx.Exec(ctx, `UPDATE together_outs SET state = 'sent', sent_at = now(), payout_ref = $2, fee_kobo = $3, why = NULL WHERE id = $1 AND state IN ('due', 'waiting', 'pending')`, x.ID, e.Reference, fee)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, 0, err
	}
	entry, _, err := s.moneyLog().RecordTx(ctx, tx, space, e)
	if err != nil {
		return nil, 0, err
	}
	if toWallet != "" {
		if _, err := tx.Exec(ctx, `INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, space, e.Reference, toWallet, x.Amount); err != nil {
			return nil, 0, err
		}
	}
	left, err := togetherLeftTx(ctx, tx, x.Together)
	if err != nil {
		return nil, 0, err
	}
	took := min(x.Amount+fee, left)
	if _, err := tx.Exec(ctx, `INSERT INTO together_moves (id, tenant_id, together_id, direction, amount_kobo, entry_id, payout_ref) VALUES ($1, $2, $3, 'out', $4, $5, $6)`,
		uuid.Must(uuid.NewV7()), space, x.Together, took, entry, e.Reference); err != nil {
		return nil, 0, err
	}
	if backs, err = togetherChangeTx(ctx, tx, space, x.Together, left-took); err != nil {
		return nil, 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE togethers SET state = 'done', state_since = now() WHERE id = $1`, x.Together); err != nil {
		return nil, 0, err
	}
	if err := togetherNewsTx(ctx, tx, space, x.Together, "done", nil, nil); err != nil {
		return nil, 0, err
	}
	return backs, x.Amount + fee - took, groupMoneyAuditTx(ctx, tx, space, uuid.Nil, "together.sent", x.Together.String(), map[string]any{"amount_kobo": x.Amount, "fee_kobo": fee, "payout": e.Reference})
}

// togetherChangeTx owes what is left of a bill that was paid back to who paid
// it, each by the size of their share.
func togetherChangeTx(ctx context.Context, tx pgx.Tx, space, id uuid.UUID, left int64) ([]uuid.UUID, error) {
	if left <= 0 {
		return nil, nil
	}
	rows, err := tx.Query(ctx, `SELECT id, payment_id, paid_by, paid_from, amount_kobo FROM together_shares WHERE together_id = $1 AND state = 'paid' ORDER BY paid_at, id`, id)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (togetherBack, error) {
		x := togetherBack{Together: id, Reason: "change"}
		return x, r.Scan(&x.Share, &x.Payment, &x.Person, &x.To, &x.Amount)
	})
	if err != nil {
		return nil, err
	}
	amounts := make([]int64, len(list))
	for i, x := range list {
		amounts[i] = x.Amount
	}
	var backs []uuid.UUID
	for i, n := range togetherPart(left, amounts) {
		if n == 0 {
			continue
		}
		list[i].Amount = n
		b, err := oweTogetherBackTx(ctx, tx, space, list[i])
		if err != nil {
			return nil, err
		}
		backs = append(backs, b)
	}
	return backs, nil
}

// undoTogetherOut is a payment that arrived and that the bank sent back after:
// its money is the bill's again, and who asked says what then.
func (s *Server) undoTogetherOut(ctx context.Context, space, id uuid.UUID) error {
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		var x togetherOut
		var ref string
		var entry uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT together_id FROM together_outs WHERE id = $1 AND tenant_id = $2`, id, space).Scan(&x.Together); err != nil {
			return err
		}
		if _, err := togetherTx(ctx, tx, space, x.Together, true); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `SELECT o.amount_kobo, o.payout_ref, e.id FROM together_outs o JOIN money_entries e ON e.tenant_id = o.tenant_id AND e.reference = o.payout_ref AND e.status IN ('failed', 'reversed')
			WHERE o.id = $1 AND o.state = 'sent' ORDER BY e.recorded_at DESC LIMIT 1`, id).Scan(&x.Amount, &ref, &entry)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE together_outs SET state = 'stuck', why = 'reversed', sent_at = NULL WHERE id = $1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO together_moves (id, tenant_id, together_id, direction, amount_kobo, entry_id, payout_ref) VALUES ($1, $2, $3, 'undone', $4, $5, $6)`,
			uuid.Must(uuid.NewV7()), space, x.Together, x.Amount, entry, ref); err != nil {
			return err
		}
		return togetherStuckTx(ctx, tx, space, x.Together, "reversed")
	})
}
