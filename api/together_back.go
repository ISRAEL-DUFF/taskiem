package api

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// Money a group gives back (docs/spec/pay-together.md §7.1): each payment
// whole, to the wallet it came from and to no other, once. It is owed
// (together_backs) in the transaction that decides it, with its move in the
// bill's ledger, so from then on it is nobody's to spend; and it is sent from
// there, now and by the round every 15 seconds (RunTogetherMoney) until it
// has gone.
//
// Asked of the wallet under one key, it goes once however often it is asked.
// After an answer that never came it is asked again under the same key, or
// looked up; only a clear refusal, which moved nothing, makes a new key. What
// cannot go now waits and goes by itself: a limit, a hold, too little there.
// What can never go (the payer's wallet is closed), or nobody can say of
// whether it went, is stuck, for a person at Taskiem (an alarm). It is never
// given to the group, or to Taskiem.

// togetherBackHold is how long one sending holds a return.
const togetherBackHold = 2 * time.Minute

// togetherBackSlow is how long a return may wait before a person at Taskiem
// is told of it.
const togetherBackSlow = 24 * time.Hour

// togetherBack is a payment that goes back.
type togetherBack struct {
	ID, Together, Share, Payment uuid.UUID
	Person                       *uuid.UUID
	// To is the money space it came from.
	To      uuid.UUID
	Amount  int64
	Reason  string
	Title   string
	Entry   uuid.UUID
	Attempt int
	Tries   int
	AskedAt *time.Time
	Created time.Time
}

// oweTogetherBackTx owes x back, whose bill the caller holds: the return and
// its move, which the database refuses if the bill does not hold that much.
func oweTogetherBackTx(ctx context.Context, tx pgx.Tx, space uuid.UUID, x togetherBack) (uuid.UUID, error) {
	id := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO together_backs (id, tenant_id, together_id, share_id, payment_id, person_id, to_tenant, amount_kobo, reason) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		id, space, x.Together, x.Share, x.Payment, x.Person, x.To, x.Amount, x.Reason); err != nil {
		return id, err
	}
	_, err := tx.Exec(ctx, `INSERT INTO together_moves (id, tenant_id, together_id, direction, amount_kobo, share_id, payment_id, back_id) VALUES ($1, $2, $3, 'back', $4, $5, $6, $7)`,
		uuid.Must(uuid.NewV7()), space, x.Together, x.Amount, x.Share, x.Payment, id)
	return id, err
}

// sendTogetherBacksNow sends returns just owed, in the background; the round
// sends what this does not.
func (s *Server) sendTogetherBacksNow(ctx context.Context, space uuid.UUID, ids []uuid.UUID) {
	if len(ids) == 0 {
		return
	}
	s.background(ctx, "together back", func(ctx context.Context) {
		for _, id := range ids {
			if err := s.sendTogetherBack(ctx, space, id); err != nil {
				s.warn("together: giving money back; tried again soon", "space", space, "back", id, "err", err)
			}
		}
	})
}

// RunTogetherMoney does what is due with groups' money: bills whose group is
// gone or was closed end, as do those nobody decided on; money owed back and
// bills agreed to go; a day passed makes a bill short; and what happened is
// told. Answers how many it did.
// It runs whatever the switch says.
func (s *Server) RunTogetherMoney(ctx context.Context) (int, error) {
	type due struct {
		What      string
		Space, ID uuid.UUID
	}
	rows, err := s.Store.Pool.Query(ctx, `SELECT what, tenant_id, id FROM taskiem_together_due(50)`)
	if err != nil {
		return 0, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range list {
		switch d.What {
		case "gone":
			err = s.endTogetherBy(ctx, d.Space, d.ID, "group_gone", nil)
		case "closed":
			err = s.endTogetherBy(ctx, d.Space, d.ID, "group_closed", nil)
		case "back":
			err = s.sendTogetherBack(ctx, d.Space, d.ID)
		case "out":
			err = s.sendTogetherOut(ctx, d.Space, d.ID)
		case "undone":
			err = s.undoTogetherOut(ctx, d.Space, d.ID)
		case "short":
			err = s.shortTogether(ctx, d.Space, d.ID)
		case "silence":
			err = s.silentTogether(ctx, d.Space, d.ID)
		case "admin":
			err = s.adminTogether(ctx, d.Space, d.ID)
		case "remind":
			err = s.dayTogether(ctx, d.Space, d.ID)
		case "news":
			err = s.tellTogether(ctx, d.Space, d.ID)
		default:
			err = errors.New("nobody knows what this is")
		}
		if err != nil {
			s.warn("together: money due; tried again soon", "what", d.What, "space", d.Space, "id", d.ID, "err", err)
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

// togetherBackPlace is where a return goes from and to, as they stand now.
type togetherBackPlace struct {
	From, To string
	// Wait says why it cannot go now; Closed, that it never can.
	Wait   string
	Closed bool
}

// togetherBackPlaceOf reads the wallets of a return. iswallet takes money
// into a wallet that is frozen or closed without a word, so who it goes to is
// looked at here first (§3.2).
func (s *Server) togetherBackPlaceOf(ctx context.Context, space, to uuid.UUID) (togetherBackPlace, error) {
	read := func(t uuid.UUID) (wallet, mode, status string, err error) {
		err = s.tenantTx(ctx, t, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT COALESCE(r.wallet_id, ''), COALESCE(r.mode, ''), t.status FROM tenants t LEFT JOIN receive_money r ON r.tenant_id = t.id AND r.environment = 'prod' WHERE t.id = $1`, t).
				Scan(&wallet, &mode, &status)
		})
		return wallet, mode, status, err
	}
	var p togetherBackPlace
	from, m1, st1, err := read(space)
	if err != nil {
		return p, err
	}
	dest, m2, st2, err := read(to)
	if err != nil {
		return p, err
	}
	p.From, p.To = from, dest
	switch {
	case st2 == "deleted" || dest == "" || from == "" || m1 != m2:
		p.Closed = true
	case st1 != "active":
		p.Wait = "the group's wallet is on hold"
	case st2 != "active":
		p.Wait = "the payer's wallet is on hold"
	}
	return p, nil
}

// sendTogetherBack sends one return due, wallet to wallet, once.
func (s *Server) sendTogetherBack(ctx context.Context, space, id uuid.UUID) error {
	ctx = context.WithoutCancel(ctx)
	x := togetherBack{ID: id}
	hold := ""
	err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT k.together_id, k.share_id, k.payment_id, k.person_id, k.to_tenant, k.amount_kobo, k.reason, k.attempt, k.tries, k.asked_at, k.created_at, t.title, m.entry_id
			FROM together_backs k JOIN togethers t ON t.id = k.together_id JOIN together_moves m ON m.payment_id = k.payment_id AND m.direction = 'in'
			WHERE k.id = $1 AND k.tenant_id = $2 AND k.state IN ('due', 'waiting') AND k.next_at <= now() FOR UPDATE OF k SKIP LOCKED`, id, space).
			Scan(&x.Together, &x.Share, &x.Payment, &x.Person, &x.To, &x.Amount, &x.Reason, &x.Attempt, &x.Tries, &x.AskedAt, &x.Created, &x.Title, &x.Entry); err != nil {
			return err
		}
		held, err := payouts.Check(ctx, tx, space, true)
		if err != nil {
			return err
		}
		if held != nil {
			hold = "payments are on hold"
		}
		wait := max(togetherBackHold, min(time.Minute<<min(x.Tries, 6), time.Hour))
		_, err = tx.Exec(ctx, `UPDATE together_backs SET tries = tries + 1, next_at = now() + $2::interval WHERE id = $1`, id, wait.String())
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // sent, or another is sending it
	}
	if err != nil {
		return err
	}
	place, err := s.togetherBackPlaceOf(ctx, space, x.To)
	if err != nil {
		return err
	}
	if hold == "" {
		hold = place.Wait
	}
	asked := x.AskedAt != nil
	if !asked {
		switch {
		case hold != "":
			return s.togetherBackWaits(ctx, space, x, hold)
		case place.Closed:
			return s.togetherBackStuck(ctx, space, x, "the wallet it came from is closed")
		}
	}
	rails := s.accountRails()
	if rails == nil {
		return errors.New("no payments accounts here")
	}
	rl, err := rails.ResolveChannel(ctx, space, "iswallet/"+secrets.PlatformName, "pay_wallet")
	if err != nil {
		return err
	}
	if !asked {
		if have, ok := s.payBalance(ctx, space, rl); ok && have < x.Amount {
			return s.togetherBackWaits(ctx, space, x, "the group's wallet holds less than this")
		}
		now := time.Now()
		if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE together_backs SET asked_at = $2, state = 'due', why = NULL WHERE id = $1`, id, now)
			return err
		}); err != nil {
			return err
		}
		x.AskedAt = &now
	}
	in := map[string]any{"source": place.From, "wallet_id": place.To, "amount_kobo": x.Amount, "currency": "NGN", "narration": cutRunes("Money back: "+x.Title, 80)}
	key := effects.KeyInput{TenantID: space.String(), Seed: "together-back:" + id.String(), StepID: "back", AttemptGroup: x.Attempt}
	var out map[string]any
	switch {
	case asked && (hold != "" || place.Closed):
		// Asked for before, and not to be sent now: only what became of it.
		if out, err = rails.Look(ctx, space, rl, "pay_wallet", in, key); errors.Is(err, connector.ErrNotFound) {
			if place.Closed {
				return s.togetherBackStuck(ctx, space, x, "the wallet it came from is closed")
			}
			// Under the same key still: should it only now be on its way to
			// the bank, asking again later is the same transfer.
			return s.togetherBackKept(ctx, space, x, hold, false)
		} else if err != nil {
			return s.togetherBackUnknown(ctx, space, x, err)
		}
	case asked:
		out, err = rails.CallAgain(ctx, space, rl, "pay_wallet", in, key, *x.AskedAt)
	default:
		out, err = rails.Call(ctx, space, rl, "pay_wallet", in, key)
	}
	if err != nil && !errors.Is(err, effects.ErrFatal) && time.Since(*x.AskedAt) >= refundUnknownFor {
		// Long asked, and never said: its records say whether it went.
		found, lost := rails.Look(ctx, space, rl, "pay_wallet", in, key)
		switch {
		case lost == nil:
			out, err = found, nil
		case errors.Is(lost, connector.ErrNotFound):
			return s.togetherBackWaits(ctx, space, x, "the bank did not answer")
		default:
			return s.togetherBackUnknown(ctx, space, x, lost)
		}
	}
	switch {
	case errors.Is(err, effects.ErrFatal):
		// Refused, and nothing moved: a limit, too little there, a wallet that
		// cannot send just now. It waits, and is asked for anew.
		s.warn("together: a return was refused; it waits", "space", space, "back", id, "err", err)
		return s.togetherBackWaits(ctx, space, x, togetherBackRefusedWords(err))
	case err != nil:
		return err
	}
	e, ok := moneylog.FromPayout(runtime.WalletTransferChannel, in, out)
	if !ok {
		return errors.New("a return's answer did not say it was made")
	}
	e.Kind, e.Corrects = "refund", &x.Entry
	if err := db.InTenantTxRetry(ctx, s.Store.Pool, []uuid.UUID{space}, false, func(tx pgx.Tx) error { return s.togetherBackSentTx(ctx, tx, space, x, e, place.To) }); err != nil {
		return err
	}
	if _, err := s.walletTransfersInOf(ctx, space); err != nil {
		s.warn("together: the payer's line of a return; the sweep tries again", "space", space, "err", err)
	}
	return nil
}

// togetherBackRefusedWords is why iswallet refused a return, for staff: its
// limits by the codes it sends (EXCEEDS_SINGLE_TXN_LIMIT,
// EXCEEDS_DAILY_LIMIT, CLIENT_LIMIT_EXCEEDED).
func togetherBackRefusedWords(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "LIMIT"):
		return "the group's wallet reached its limit for now"
	case strings.Contains(msg, "INSUFFICIENT_FUNDS"):
		return "the group's wallet holds less than this"
	}
	return "the bank refused it"
}

// togetherBackWaits keeps a return that surely did not go for later, with
// why, to be asked for under a new key if it was asked for.
func (s *Server) togetherBackWaits(ctx context.Context, space uuid.UUID, x togetherBack, why string) error {
	return s.togetherBackKept(ctx, space, x, why, true)
}

// togetherBackKept keeps a return for later, with why; anew: what was asked
// for is over, and it is next asked for under a new key. One that waits a day
// is told to a person at Taskiem.
func (s *Server) togetherBackKept(ctx context.Context, space uuid.UUID, x togetherBack, why string, anew bool) error {
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE together_backs SET state = 'waiting', why = $2, attempt = attempt + CASE WHEN $3 AND asked_at IS NOT NULL THEN 1 ELSE 0 END,
			asked_at = CASE WHEN $3 THEN NULL ELSE asked_at END WHERE id = $1 AND state IN ('due', 'waiting')`, x.ID, cutRunes(why, 300), anew)
		return err
	}); err != nil {
		return err
	}
	if time.Since(x.Created) < togetherBackSlow {
		return nil
	}
	return s.togetherBackAlarm(ctx, space, x, why)
}

// togetherBackUnknown is a return asked for whose end nobody can say: it is
// looked up again later, and after refundGiveUp it is stuck, for a person. It
// is never sent again by itself.
func (s *Server) togetherBackUnknown(ctx context.Context, space uuid.UUID, x togetherBack, err error) error {
	if time.Since(*x.AskedAt) < refundGiveUp {
		return fmt.Errorf("what became of a return asked for before is not known yet: %w", err)
	}
	return s.togetherBackStuck(ctx, space, x, "the bank never said whether it went")
}

// togetherBackStuck leaves a return to a person at Taskiem, with an alarm
// (raised first, so that a server stopped in between raises it next time).
func (s *Server) togetherBackStuck(ctx context.Context, space uuid.UUID, x togetherBack, why string) error {
	if err := s.togetherBackAlarm(ctx, space, x, why); err != nil {
		return err
	}
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE together_backs SET state = 'stuck', why = $2 WHERE id = $1 AND state IN ('due', 'waiting')`, x.ID, cutRunes(why, 300))
		return err
	})
}

func (s *Server) togetherBackAlarm(ctx context.Context, space uuid.UUID, x togetherBack, why string) error {
	return moneywatch.Raise(ctx, s.Store.Pool, moneywatch.Alarm{Kind: moneywatch.GroupBack, Ref: x.ID.String(), Tenant: &space, AmountKobo: &x.Amount,
		Detail: map[string]string{"why": cutRunes(why, 200), "payment": x.Payment.String(), "to": x.To.String()}})
}

// togetherBackSentTx records a return that went (tx: in the group's money
// space), once: its money out, the line it gives back, the transfer for the
// payer's own line, the share returned; and the bill, with the last of them.
func (s *Server) togetherBackSentTx(ctx context.Context, tx pgx.Tx, space uuid.UUID, x togetherBack, e moneylog.Entry, to string) error {
	// The line, then the bill: as a share is counted (togetherPaidTx).
	if err := moneylog.LockEntry(ctx, tx, x.Entry); err != nil {
		return err
	}
	b, err := togetherTx(ctx, tx, space, x.Together, true)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE together_backs SET state = 'sent', sent_at = now(), payout_ref = $2, why = NULL WHERE id = $1 AND state <> 'sent'`, x.ID, e.Reference)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	out, _, err := s.moneyLog().RecordTx(ctx, tx, space, e)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, space, e.Reference, to, x.Amount); err != nil {
		return err
	}
	if err := s.matcher().TakeBackTx(ctx, tx, space, x.Entry, out, x.Amount, nil); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE together_shares SET state = 'returned', returned_at = now() WHERE id = $1 AND payment_id = $2 AND state = 'returning'`, x.Share, x.Payment); err != nil {
		return err
	}
	if b.State == togetherReturning {
		if _, err := tx.Exec(ctx, `UPDATE togethers SET state = 'returned', state_since = now() WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM together_shares WHERE together_id = $1 AND state = 'returning')`, b.ID); err != nil {
			return err
		}
	}
	return groupMoneyAuditTx(ctx, tx, space, uuid.Nil, "together.back", x.Together.String(), map[string]any{"amount_kobo": x.Amount, "reason": x.Reason, "payment": x.Payment})
}
