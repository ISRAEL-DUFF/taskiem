package api

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// What the server's round does about a repeated payment (RunAppMoney): it
// tells the person a day before, pays, tries again for two days when it
// could not, and makes the next one ready.

// repeatHold is how long one server has a payment to itself.
const repeatHold = 5 * time.Minute

// doRepeat does what is due to be done about one payment.
func (s *Server) doRepeat(ctx context.Context, tenant, id uuid.UUID) error {
	ctx = context.WithoutCancel(ctx)
	var g agreementRow
	var d repeatRow
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT `+repeatCols+` FROM app_agreement_payments d WHERE d.id = $1 AND d.tenant_id = $2 AND d.next_at <= now() FOR UPDATE SKIP LOCKED`, id, tenant).Scan(d.dest()...); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET next_at = now() + $2::interval WHERE id = $1`, id, repeatHold.String()); err != nil {
			return err
		}
		var err error
		g, err = scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = $1`, d.Agreement))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // done, or another server is at it
	}
	if err != nil {
		return err
	}
	switch {
	case d.State == "paying":
		return s.lookRepeat(ctx, &g, &d)
	case d.State == "paid" || d.State == "missed":
		if g.Person != nil {
			if err := s.repeatCard(ctx, &g, &d, d.State, nil); err != nil {
				return err
			}
		}
		return s.setRepeat(ctx, &d, `next_at = NULL`)
	case g.State != "active" || g.Person == nil:
		return s.setRepeat(ctx, &d, `next_at = NULL, closed_at = COALESCE(closed_at, now()), state = CASE WHEN state = 'skipped' THEN state ELSE 'cancelled' END`)
	case (d.State == "told" || d.State == "skipped") && s.appNow().Before(*d.PayAt):
		// Never before its hour, whatever woke this.
		return s.setRepeat(ctx, &d, `next_at = now() + $3::interval`, d.PayAt.Sub(s.appNow()).String())
	case d.State == "skipped":
		return s.tenantTx(ctx, tenant, func(tx pgx.Tx) error { return s.closeRepeatTx(ctx, tx, d.ID, "skipped", "") })
	}
	a, err := s.appOfPerson(ctx, *g.Person, tenant)
	if err != nil {
		return err
	}
	switch {
	case a == nil:
		return s.endAgreement(ctx, &g, bizapps.EndedRemoved, false)
	case a.Status == "closed":
		return s.endAgreement(ctx, &g, bizapps.EndedClosed, true)
	case a.Status != "live", a.Held && !d.atOnce():
		// One they agreed to just now goes: they were told, and chose.
		return s.repeatWaits(ctx, &g, &d)
	case d.State == "planned":
		return s.noticeRepeat(ctx, &g, &d)
	}
	return s.payRepeat(ctx, a, &g, &d)
}

// setRepeat changes a payment that is as it was read.
func (s *Server) setRepeat(ctx context.Context, d *repeatRow, cols string, args ...any) error {
	return s.tenantTx(ctx, d.Tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET `+cols+` WHERE id = $1 AND state = $2`, append([]any{d.ID, d.State}, args...)...)
		return err
	})
}

// repeatWaits has a payment wait while its company's system confirms
// nothing, or its app is not open: the person is told of it again before it goes; or misses it,
// once the next one's day has come.
func (s *Server) repeatWaits(ctx context.Context, g *agreementRow, d *repeatRow) error {
	now := s.appNow()
	over := g.Covers(*g.Joined, d.Seq)
	if d.atOnce() && d.TryUntil != nil && !now.Before(*d.TryUntil) || dayOf(now).After(over) {
		return s.missRepeat(ctx, g, d, repeatHeld)
	}
	if d.atOnce() {
		// They agreed to it just now: tried as any that could not be paid.
		return s.setRepeat(ctx, d, `state = 'unpaid', why = $3, next_at = now() + interval '15 minutes'`, repeatHeld)
	}
	// Told of again, it has a new time to be paid by, and maybe a new price:
	// what was tried before is let go, and it is made anew.
	return s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		if err := lockAgreementTx(ctx, tx, g); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET state = 'planned', why = NULL, payment_id = NULL, next_at = now() + interval '30 minutes' WHERE id = $1 AND state = $2`, d.ID, d.State)
		if err != nil || tag.RowsAffected() == 0 || d.Payment == nil {
			return err
		}
		_, err = letAppPayGo(ctx, tx, `id = $1`, *d.Payment)
		return err
	})
}

// lockAgreementTx reads an agreement again, to change it and its payments:
// it is locked before any of them, everywhere, so that no two wait for each
// other.
func lockAgreementTx(ctx context.Context, tx pgx.Tx, g *agreementRow) error {
	now, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = $1 FOR UPDATE`, g.ID))
	if err == nil {
		*g = now
	}
	return err
}

// noticeRepeat tells the person of a payment, the day before it. It is not
// paid before they were told, and had a day to skip it.
func (s *Server) noticeRepeat(ctx context.Context, g *agreementRow, d *repeatRow) error {
	now := s.appNow()
	if at := repeatTellAt(d.On, now); at.After(now) {
		return s.setRepeat(ctx, d, `next_at = now() + $3::interval`, at.Sub(now).String())
	}
	if g.priced(d.On) {
		if g.PriceOK == nil || !*g.PriceOK {
			// They may still agree to it, until it starts.
			if start := g.priceStarts(); now.Before(start) {
				return s.setRepeat(ctx, d, `next_at = now() + $3::interval`, start.Sub(now).String())
			}
			return s.endAgreement(ctx, g, bizapps.EndedPrice, true)
		}
		yes := false
		if err := s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
			if err := lockAgreementTx(ctx, tx, g); err != nil {
				return err
			}
			if yes = g.State == "active" && g.priced(d.On) && g.PriceOK != nil && *g.PriceOK; !yes {
				return nil
			}
			return s.newPriceTx(ctx, tx, g)
		}); err != nil {
			return err
		}
		if !yes { // another was asked for in this moment: looked at again
			return s.setRepeat(ctx, d, `next_at = now()`)
		}
	}
	switch n := g.on(d.On); {
	case g.By == bizapps.ByDate && n != d.Amount: // a price agreed to since it was made ready
		d.Amount = n
		if err := s.setRepeat(ctx, d, `amount_kobo = $3`, n); err != nil {
			return err
		}
	case g.By == bizapps.ByAsk && d.Amount > n:
		// Asked for before the most of one came down: it does not go, and the
		// company is told, to ask for one that fits.
		return s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
			if err := s.closeRepeatTx(ctx, tx, d.ID, "cancelled", ""); err != nil {
				return err
			}
			return sayAgreementTx(ctx, tx, g, bizapps.AgreedUnpaid, repeatNot, d)
		})
	}
	pay := dayAt(d.On, repeatHour)
	if day := now.Add(bizapps.RepeatNotice); day.After(pay) {
		pay = day
	}
	var has *int64
	if space, _, err := s.appSpaceOf(ctx, g.Tenant, *g.Person); err == nil && space != uuid.Nil {
		if n, ok, err := s.walletHas(ctx, space); err == nil && ok {
			has = &n
		}
	}
	// In their chat first: one told twice is better than one not told.
	if err := s.repeatCard(ctx, g, d, "notice", has); err != nil {
		return err
	}
	return s.setRepeat(ctx, d, `state = 'told', amount_kobo = $3, told_at = $4, pay_at = $5, try_until = $6, next_at = now() + $7::interval`, d.Amount, now, pay, pay.Add(bizapps.RepeatTries), pay.Sub(now).String())
}

// newPriceTx makes the new price, one they agreed to, the one they pay from
// its day. g is locked.
func (s *Server) newPriceTx(ctx context.Context, tx pgx.Tx, g *agreementRow) error {
	if _, err := tx.Exec(ctx, `UPDATE app_agreements SET price_was_kobo = amount_kobo, price_since = price_from, amount_kobo = price_kobo, price_kobo = NULL, price_from = NULL, price_why = NULL, price_ok = NULL, price_told_at = NULL WHERE id = $1 AND price_ok`, g.ID); err != nil {
		return err
	}
	was := g.AmountKobo
	g.PriceWas, g.Since, g.AmountKobo = &was, g.PriceFrom, *g.Price
	g.Price, g.PriceFrom, g.PriceWhy, g.PriceOK, g.PriceTold = nil, nil, nil, nil, nil
	return setAgreementLook(ctx, tx, g)
}

// payRepeat pays one, or has it tried again.
func (s *Server) payRepeat(ctx context.Context, a *personApp, g *agreementRow, d *repeatRow) error {
	if d.State == "unpaid" && !s.appNow().Before(*d.TryUntil) {
		return s.missRepeat(ctx, g, d, deref(d.Why))
	}
	if d.Ref != nil {
		// Its number was paid another way since the company asked for it: money
		// sent for it would only come back.
		var paid bool
		if err := s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_payments WHERE tenant_id = $1 AND customer_id = $2 AND ref = $3 AND state = 'paid')`, g.Tenant, g.Customer, *d.Ref).Scan(&paid)
		}); err != nil {
			return err
		}
		if paid {
			return s.missRepeat(ctx, g, d, repeatNot)
		}
	}
	// Claimed before any money moves: stopped or skipped in this moment, it
	// does not go; once claimed, it is on its way.
	mine := false
	if err := s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		var state string
		if err := tx.QueryRow(ctx, `SELECT state FROM app_agreements WHERE id = $1 FOR SHARE`, g.ID).Scan(&state); err != nil {
			return err
		}
		if state != "active" {
			return nil
		}
		tag, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET state = 'paying', tries = tries + 1 WHERE id = $1 AND state = $2`, d.ID, d.State)
		if mine = err == nil && tag.RowsAffected() > 0; !mine {
			return err
		}
		if d.Payment == nil {
			return repeatPaymentTx(ctx, tx, a, g, d)
		}
		return nil
	}); err != nil || !mine {
		return err
	}
	was := d.State
	d.State = "paying"
	why, err := s.sendRepeat(ctx, a, g, d)
	if err != nil {
		s.warn("apps: a repeated payment; tried again", "tenant", g.Tenant, "id", d.ID, "err", err)
		why = repeatNot
	}
	if why == "" {
		return s.setRepeat(ctx, d, `next_at = now() + $3::interval`, repeatCheck.String())
	}
	return s.repeatFailed(ctx, g, d, why, was == "unpaid")
}

// repeatPaymentTx makes the payment of one: as any an app asks for, but
// that nobody has to press.
func repeatPaymentTx(ctx context.Context, tx pgx.Tx, a *personApp, g *agreementRow, d *repeatRow) error {
	req, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	ref := deref(d.Ref)
	if ref == "" {
		// Stopped, and agreed to again the same day under the company's same
		// number: that day's was paid, or may be on its way. This is another.
		ref = bizapps.DayRef(g.Ref, d.On)
		if err := lockAppPayRef(ctx, tx, g.Tenant, g.Customer, ref); err != nil {
			return err
		}
		var before int
		if err := tx.QueryRow(ctx, `SELECT count(DISTINCT COALESCE(agreement_id, id)) FROM app_payments WHERE tenant_id = $1 AND customer_id = $2 AND (ref = $3 OR starts_with(ref, $3 || ':')) AND state <> 'cancelled' AND agreement_id IS DISTINCT FROM $4`,
			g.Tenant, g.Customer, ref, g.ID).Scan(&before); err != nil {
			return err
		}
		if before > 0 {
			ref += ":" + strconv.Itoa(before+1)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, command, state, reads, turn) VALUES ($1, $2, $3, $4, $5, 'repeat', $6, 'paying', false, 1)`,
		req, g.Tenant, g.Person, g.Customer, a.Version, g.Command); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app_payments (id, tenant_id, person_id, customer_id, request_id, turn, command, language, ref, what_for, amount_kobo, until, agreement_id) VALUES ($1, $2, $3, $4, $5, 1, $6, $7, $8, $9, $10, $11, $12)`,
		id, g.Tenant, g.Person, g.Customer, req, g.Command, g.Language, ref, d.For, d.Amount, d.TryUntil.Add(24*time.Hour), g.ID); err != nil {
		return err
	}
	d.Payment = &id
	_, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET payment_id = $2 WHERE id = $1`, d.ID, id)
	return err
}

// sendRepeat sends one payment from the person's wallet, with no PIN: they
// gave it when they agreed. Everything else holds as for any payment they
// make: their wallet's limits, the most this app may be paid in a day, what
// is in the wallet. Why says that it did not go.
func (s *Server) sendRepeat(ctx context.Context, a *personApp, g *agreementRow, d *repeatRow) (why string, err error) {
	space, p, err := s.repeatPayer(ctx, g)
	if err != nil {
		return "", err
	}
	if p == nil {
		return repeatNoWallet, nil
	}
	switch has, known, err := s.walletHas(ctx, space); {
	case errors.Is(err, errNoWallet):
		return repeatNoWallet, nil
	case err != nil:
		return "", err
	case known && has < d.Amount:
		return repeatNoMoney, nil
	}
	refused := func(err error) (string, error) {
		var pr payRefused
		if !errors.As(err, &pr) {
			return "", err
		}
		switch pr.code {
		case "short":
			return repeatNoMoney, nil
		case "app_day_limit", "over_daily_limit", "tier_limit":
			return repeatLimit, nil
		case "no_wallet", "wallet_closed", "on_hold":
			return repeatNoWallet, nil
		case "being_paid", "already_paid":
			return "", nil // it went, and this is heard of soon
		}
		s.Logger.Info("apps: a repeated payment was not made", "id", d.ID, "why", pr.code)
		return repeatNot, nil
	}
	r, err := repeatRequest(ctx, p, g)
	if err != nil {
		return "", err
	}
	ctx = r.Context()
	x, err := s.youPaysPrepare(ctx, p, youPaysReq{App: &youPaysApp{PaymentID: *d.Payment, agreed: true}}, d.Amount, "tools", "taskiem")
	if err != nil {
		return refused(err)
	}
	drop := func(err error) (string, error) {
		if e := s.youPaysDrop(ctx, space, x.ID, "It could not be paid just now."); e != nil {
			return "", errors.Join(err, e)
		}
		return refused(err)
	}
	if err := s.balanceCovers(ctx, space, x); err != nil {
		return drop(err)
	}
	// The first one goes with the proof they have just given; the rest with
	// what they agreed to.
	method := "agreement"
	if d.atOnce() && g.With != nil && s.appNow().Sub(*g.AgreedAt) < time.Hour {
		method = *g.With
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var needs string
		var err error
		if x, needs, err = confirmCheckTx(ctx, tx, p, slices.Contains(p.Roles, "owner"), x.ID, true, true); err != nil {
			return err
		}
		if needs != "" {
			return refusePay(http.StatusForbidden, "needs_ok", "This one needs their own yes.")
		}
		_, err = tx.Exec(ctx, `UPDATE payments SET confirmed_with = $2 WHERE id = $1`, x.ID, method)
		return err
	}); err != nil {
		return drop(err)
	}
	run, err := s.sendPayment(r, x, "", p, method)
	if err != nil && run == uuid.Nil {
		return drop(err) // given back, to be tried again
	}
	if err != nil {
		return "", nil //nolint:nilerr // its run has it, and its yes comes again: looked at soon
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "payment.confirm", x.ID.String(), map[string]any{"amount_kobo": x.AmountKobo, "run": run, "step_up": method, "via": "agreement", "agreement": g.ID})
	}); err != nil {
		s.Logger.Warn("apps: writing down a repeated payment", "err", err)
	}
	return "", nil
}

// repeatFailed has a payment that did not go tried again each hour, for two
// days; the person is told the first time.
func (s *Server) repeatFailed(ctx context.Context, g *agreementRow, d *repeatRow, why string, again bool) error {
	now := s.appNow()
	if !now.Before(*d.TryUntil) {
		return s.missRepeat(ctx, g, d, why)
	}
	next := min(time.Hour, d.TryUntil.Sub(now))
	if err := s.setRepeat(ctx, d, `state = 'unpaid', why = $3, next_at = now() + $4::interval`, why, next.String()); err != nil || again || g.Person == nil {
		return err
	}
	d.State, d.Why = "unpaid", &why
	var has *int64
	if why == repeatNoMoney {
		if space, _, err := s.appSpaceOf(ctx, g.Tenant, *g.Person); err == nil && space != uuid.Nil {
			if n, ok, err := s.walletHas(ctx, space); err == nil && ok {
				has = &n
			}
		}
	}
	return s.repeatCard(ctx, g, d, "unpaid", has)
}

// lookRepeat sees what became of a payment on its way. Paid, the payment
// itself says so (repeatPaidTx); this finds the one that failed.
func (s *Server) lookRepeat(ctx context.Context, g *agreementRow, d *repeatRow) error {
	if d.Payment == nil {
		return s.setRepeat(ctx, d, `state = 'unpaid', next_at = now()`)
	}
	var back bool
	if err := s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_payment_refunds WHERE payment_id = $1)`, *d.Payment).Scan(&back)
	}); err != nil {
		return err
	}
	if back {
		// It came and was not counted: its number was paid another way.
		return s.missRepeat(ctx, g, d, repeatNot)
	}
	busy := ""
	if err := s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		var err error
		busy, err = youPaysBusyTx(ctx, tx, youAppKey(*d.Payment))
		return err
	}); err != nil {
		return err
	}
	if busy != "" {
		if err := s.voteRepeat(ctx, g, d); err != nil {
			s.warn("apps: the yes of a repeated payment; given again", "tenant", g.Tenant, "id", d.ID, "err", err)
		}
		return s.setRepeat(ctx, d, `next_at = now() + $3::interval`, repeatCheck.String())
	}
	if g.State != "active" {
		// Stopped while it was on its way, and it did not go.
		return s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
			if err := lockAgreementTx(ctx, tx, g); err != nil {
				return err
			}
			if _, err := letAppPayGo(ctx, tx, `id = $1`, *d.Payment); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET state = 'cancelled', closed_at = now(), next_at = NULL WHERE id = $1 AND state = 'paying'`, d.ID)
			return err
		})
	}
	return s.repeatFailed(ctx, g, d, repeatNot, d.Tries > 1 && d.Why != nil)
}

// voteRepeat gives a payment on its way the yes its run waits for, when the
// server stopped between starting it and that.
func (s *Server) voteRepeat(ctx context.Context, g *agreementRow, d *repeatRow) error {
	if g.Person == nil {
		return nil
	}
	space, p, err := s.repeatPayer(ctx, g)
	if err != nil || p == nil {
		return err
	}
	var x payment
	waits := false
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		var err error
		x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = (SELECT payment_id FROM you_pays WHERE tenant_id = $1 AND target = $2 AND state = 'live' LIMIT 1)`, space, youAppKey(*d.Payment)))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err == nil {
			waits, err = awaitsPayerTx(ctx, tx, x, p)
		}
		return err
	}); err != nil || !waits {
		return err
	}
	r, err := repeatRequest(ctx, p, g)
	if err != nil {
		return err
	}
	return s.payerVote(r, *x.RunID, p, "agreement", "agreement")
}

// repeatRequest is a payment of an agreement as a request of p's, which is
// how any payment is made.
func repeatRequest(ctx context.Context, p *Principal, g *agreementRow) (*http.Request, error) {
	return http.NewRequestWithContext(context.WithValue(ctx, ctxKey{}, p), http.MethodPost, "/v1/me/app-agreements/"+g.ID.String(), http.NoBody)
}

// repeatPayer is who the payments of an agreement are made as, and from
// which wallet; nil when nobody can now.
func (s *Server) repeatPayer(ctx context.Context, g *agreementRow) (uuid.UUID, *Principal, error) {
	space, inside, err := s.appSpaceOf(ctx, g.Tenant, *g.Person)
	if err != nil || space == uuid.Nil {
		return uuid.Nil, nil, err
	}
	var p *Principal
	if inside {
		p, err = s.agreementPayer(ctx, g)
	} else {
		p, err = s.chatAppPrincipal(ctx, *g.Person, "agreement")
	}
	if p != nil && p.youHeld != "" {
		p = nil
	}
	return space, p, err
}

// missRepeat gives up on a payment: nothing was taken, both sides are told,
// and the next one comes on its day.
func (s *Server) missRepeat(ctx context.Context, g *agreementRow, d *repeatRow, why string) error {
	return s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		if err := lockAgreementTx(ctx, tx, g); err != nil {
			return err
		}
		if d.Payment != nil {
			if _, err := letAppPayGo(ctx, tx, `id = $1`, *d.Payment); err != nil {
				return err
			}
		}
		return s.closeRepeatTx(ctx, tx, d.ID, "missed", cmp.Or(why, repeatNot))
	})
}

// repeatPaidTx counts a payment that came as the one it is of.
func (s *Server) repeatPaidTx(ctx context.Context, tx pgx.Tx, y appPayRow) error {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM app_agreement_payments WHERE payment_id = $1`, y.ID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.closeRepeatTx(ctx, tx, id, "paid", "")
}

// closeRepeatTx ends one payment, and makes the next one ready when Taskiem
// starts them; after the last, the agreement is over.
func (s *Server) closeRepeatTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, state, why string) error {
	// The agreement first, as everything that changes both does.
	g, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = (SELECT agreement_id FROM app_agreement_payments WHERE id = $1) FOR UPDATE`, id))
	if err != nil {
		return err
	}
	var d repeatRow
	if err := tx.QueryRow(ctx, `SELECT `+repeatCols+` FROM app_agreement_payments d WHERE d.id = $1 FOR UPDATE`, id).Scan(d.dest()...); err != nil {
		return err
	}
	if d.ClosedAt != nil && state != "paid" {
		return nil
	}
	// One paid or missed is said on a card of its own, by the round; the
	// first is on the card they agreed on.
	said := state == "missed" || state == "paid" && !d.atOnce()
	if _, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET state = $2, why = NULLIF($3, ''), closed_at = now(), next_at = CASE WHEN $4 THEN now() END WHERE id = $1`, id, state, why, said); err != nil {
		return err
	}
	if g.State != "active" {
		return nil
	}
	if state == "missed" {
		if err := sayAgreementTx(ctx, tx, &g, bizapps.AgreedUnpaid, map[bool]string{true: repeatNoMoney, false: repeatNot}[why == repeatNoMoney], &d); err != nil {
			return err
		}
	}
	if g.By != bizapps.ByDate {
		return nil
	}
	dates, n := g.Dates(*g.Joined), d.Seq+1
	now := s.appNow()
	for n+1 < len(dates) && !dates[n+1].After(dayOf(now)) {
		n++ // its days went by while the last one waited
	}
	if n >= len(dates) {
		return endAgreementsTx(ctx, tx, bizapps.EndedDone, `id = $2`, g.ID)
	}
	at := repeatTellAt(dates[n], now)
	_, err = tx.Exec(ctx, `INSERT INTO app_agreement_payments (id, tenant_id, agreement_id, person_id, seq, on_day, amount_kobo, what_for, next_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now() + $9::interval)
		ON CONFLICT (agreement_id, seq) WHERE state NOT IN ('missed', 'cancelled') DO NOTHING`,
		uuid.Must(uuid.NewV7()), g.Tenant, g.ID, g.Person, n, dates[n], g.on(dates[n]), g.For, at.Sub(now).String())
	return err
}

// lookAgreement tells the person of a new price, starts it on its day, and
// ends an agreement after its last.
func (s *Server) lookAgreement(ctx context.Context, tenant, id uuid.UUID) error {
	ctx = context.WithoutCancel(ctx)
	today := dayOf(s.appNow())
	ends, price := "", false
	var g agreementRow
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		if g, err = scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = $1 AND g.tenant_id = $2 AND (g.state = 'active' OR g.say_ended) AND g.look_at <= now() FOR UPDATE SKIP LOCKED`, id, tenant)); err != nil {
			return err
		}
		if g.State != "active" {
			_, err := tx.Exec(ctx, `UPDATE app_agreements SET look_at = now() + $2::interval WHERE id = $1`, id, repeatHold.String())
			return err
		}
		if g.Price != nil && !s.appNow().Before(g.priceStarts()) {
			if g.PriceOK == nil || !*g.PriceOK {
				ends = bizapps.EndedPrice
				return nil
			}
			return s.newPriceTx(ctx, tx, &g)
		}
		if g.Price != nil && g.PriceTold == nil || g.Price == nil && g.SayKept {
			price = true
			_, err := tx.Exec(ctx, `UPDATE app_agreements SET look_at = now() + $2::interval WHERE id = $1`, id, repeatHold.String())
			return err
		}
		if g.By == bizapps.ByAsk && today.After(*g.EndsOn) {
			var open bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_agreement_payments WHERE agreement_id = $1 AND closed_at IS NULL)`, id).Scan(&open); err != nil {
				return err
			}
			if !open {
				ends = bizapps.EndedDone
				return nil
			}
			_, err := tx.Exec(ctx, `UPDATE app_agreements SET look_at = now() + interval '6 hours' WHERE id = $1`, id)
			return err
		}
		return setAgreementLook(ctx, tx, &g)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err == nil && g.State != "active" {
		return s.sayEnded(ctx, &g)
	}
	if err == nil && price && g.Person != nil {
		// On their card before it is said that they were told.
		if err := s.repeatCard(ctx, &g, nil, "price", nil); err != nil {
			return err
		}
		return s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			// Another asked for since is told of too.
			if _, err := tx.Exec(ctx, `UPDATE app_agreements SET price_told_at = CASE WHEN say_kept THEN price_told_at ELSE now() END, say_kept = false WHERE id = $1 AND price_kobo IS NOT DISTINCT FROM $2 AND price_from IS NOT DISTINCT FROM $3`, id, g.Price, g.PriceFrom); err != nil {
				return err
			}
			if err := lockAgreementTx(ctx, tx, &g); err != nil || g.State != "active" {
				return err
			}
			return setAgreementLook(ctx, tx, &g)
		})
	}
	if err != nil || ends == "" {
		return err
	}
	return s.endAgreement(ctx, &g, ends, true)
}

// endAgreement ends one, and tells the person when it was not them. One that
// ends for its new price does not when they agreed in this moment.
func (s *Server) endAgreement(ctx context.Context, g *agreementRow, why string, say bool) error {
	over := false
	if err := s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		if err := lockAgreementTx(ctx, tx, g); err != nil {
			return err
		}
		if over = g.State == "active" && (why != bizapps.EndedPrice || g.Price != nil && (g.PriceOK == nil || !*g.PriceOK) && !s.appNow().Before(g.priceStarts())); !over {
			return nil
		}
		if err := endAgreementsTx(ctx, tx, why, `id = $2`, g.ID); err != nil || !say {
			return err
		}
		return sayEndedTx(ctx, tx, g.ID)
	}); err != nil || !over {
		return err
	}
	s.background(ctx, "app agreement ended", func(ctx context.Context) { s.tellAgreements(ctx, g.Tenant, g.ID) })
	if !say {
		return nil
	}
	return s.sayEnded(ctx, g)
}

// sayEndedTx keeps that the person is to be told that an agreement ended:
// the round does it, when this server stops before it did.
func sayEndedTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE app_agreements SET say_ended = true, look_at = now() + $2::interval WHERE id = $1`, id, repeatHold.String())
	return err
}

// sayEnded tells the person that an agreement ended, until it is said.
func (s *Server) sayEnded(ctx context.Context, g *agreementRow) error {
	if g.Person != nil {
		if err := s.repeatCard(ctx, g, nil, "ended", nil); err != nil {
			return err
		}
	}
	return s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app_agreements SET say_ended = false, look_at = NULL WHERE id = $1 AND say_ended`, g.ID)
		return err
	})
}

// --- what the person is told ---

// appRepeatCard is a card about a repeated payment after it was agreed to.
type appRepeatCard struct {
	// Moment is what it was sent for: notice (the day before), unpaid, paid,
	// missed, price (a new one is asked for) or ended. How it stands now is
	// in Payment, or the agreement's own Price and State.
	Moment  string        `json:"moment"`
	Payment *appRepeatOut `json:"payment,omitempty"`
	// WalletKobo is what was in their wallet when it was sent.
	WalletKobo *int64 `json:"wallet_kobo,omitempty"`
}

// repeatCard puts a card in the person's chat, and tells their phone there
// is one.
func (s *Server) repeatCard(ctx context.Context, g *agreementRow, d *repeatRow, moment string, has *int64) error {
	a, err := s.appOfPerson(ctx, *g.Person, g.Tenant)
	if err != nil {
		return err
	}
	if a == nil {
		return nil // they removed it: nothing more is said of it
	}
	space, inside, err := s.appSpaceOf(ctx, g.Tenant, *g.Person)
	if err != nil || space == uuid.Nil {
		return err
	}
	who := appWho{person: *g.Person, space: space, lang: s.chooseLang(ctx, space, webAddr(*g.Person), "").Tag}
	card := newAppCard(a)
	card.View, card.Agree, card.Repeat = "repeat", &appAgreeOut{ID: g.ID}, &appRepeatCard{Moment: moment, WalletKobo: has}
	if d != nil {
		card.Repeat.Payment = &appRepeatOut{ID: &d.ID}
	}
	if moment == "ended" {
		card.Help = &a.Doc.Help // whom to ask why
	}
	if moment == "price" && g.Price == nil {
		today, yes := dayOut(dayOf(s.appNow())), true
		card.Agree.Price = &appPriceOut{AmountKobo: g.AmountKobo, From: today, Before: today, Agreed: &yes, Started: true, Kept: true}
	}
	if err := s.fillAgreements(ctx, *g.Person, []*appCard{&card}); err != nil {
		return err
	}
	var m TaskiemMessage
	if inside {
		m, err = s.cardToOwners(ctx, space, card)
	} else {
		m, err = s.keepAppCard(ctx, who, card)
	}
	if err == nil && !m.kept {
		err = errors.New("the chat did not keep it")
	}
	if err != nil {
		return err
	}
	// Other people see phones: never how much, nor what it is for.
	title, body := a.Doc.Name+": a payment tomorrow", "Open Taskiem to see it, or to skip it."
	switch moment {
	case "unpaid":
		title, body = a.Doc.Name+": a payment was not made", "Nothing was taken. Open Taskiem to see why."
	case "missed":
		title, body = a.Doc.Name+": a payment was missed", "Nothing was taken. Open Taskiem to read it."
	case "paid":
		title, body = "You paid "+a.Doc.Name, "It was one you agreed to. Open Taskiem for the receipt."
	case "price":
		title, body = a.Doc.Name+" has a new price", "Nothing changes unless you agree. Open Taskiem to read it."
		if g.Price != nil && *g.Price <= g.AmountKobo {
			body = "You will pay less. Open Taskiem to read it."
		}
		if g.Price == nil {
			title, body = a.Doc.Name+" keeps the old price", "You pay what you paid before. There is nothing to do."
		}
	case "ended":
		title, body = "Your payments to "+a.Doc.Name+" have ended", "Nothing more will be taken. Open Taskiem to read it."
	}
	if inside {
		return s.noticeOwners(ctx, space, title, body, "app-repeat:"+g.ID.String())
	}
	s.background(ctx, "app repeat", func(ctx context.Context) {
		s.tellYou(ctx, who.person, title, body, "/you/taskiem", "app-repeat:"+g.ID.String())
		s.chatLater(ctx, who, g.Tenant, m, "tg.app.message")
	})
	return nil
}

// fillAgreements puts on each card of a repeated payment how it stands now.
func (s *Server) fillAgreements(ctx context.Context, person uuid.UUID, cards []*appCard) error {
	if len(cards) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, c.Agree.ID)
	}
	_, list, err := s.agreementsOf(ctx, person, true, `g.id = ANY ($2)`, ids)
	if err != nil {
		return err
	}
	for _, c := range cards {
		i := slices.IndexFunc(list, func(o *appAgreeOut) bool { return o.ID == c.Agree.ID })
		if i < 0 {
			c.Agree.State = "expired"
			continue
		}
		o := *list[i]
		if c.Repeat != nil && c.Repeat.Payment != nil && c.Repeat.Payment.ID != nil {
			for j := range o.Payments {
				if *o.Payments[j].ID == *c.Repeat.Payment.ID {
					c.Repeat.Payment = &o.Payments[j]
				}
			}
		}
		if c.Repeat != nil && c.Repeat.Moment == "price" && c.Agree.Price != nil && (o.Price == nil || c.Agree.Price.Kept) {
			p := *c.Agree.Price // started, or let go: what was asked
			if p.Started = o.State == "agreed" && p.AmountKobo == o.AmountKobo; p.Started {
				p.Agreed = &p.Started
			}
			p.Over = o.State == "agreed" && !p.Started
			o.Price = &p
		}
		o.Payments = nil
		c.Agree = &o
	}
	return nil
}

// agreeUpdate is what an app too old to show the card says of it.
const agreeUpdate = "Update Taskiem to agree to it."

// agreeWords is a card of a repeated payment in words.
func (c *appCard) agreeWords() []string {
	g := c.Agree
	each := invoicing.Naira(g.AmountKobo)
	often := g.Often
	if g.On != "" {
		often += ", " + g.On
	}
	if c.View == "agree" {
		if g.By == bizapps.ByAsk {
			each = "Up to " + each
		}
		out := []string{g.For + ", to " + g.To + ".", each + ". " + often + ", until " + appDay(g.Last) + "."}
		if g.First != nil && g.First.AmountKobo > 0 {
			out = append(out, "Today: "+invoicing.Naira(g.First.AmountKobo)+".")
		}
		switch g.State {
		case "asked":
			if g.By == bizapps.ByAsk {
				out = append(out, c.Name+" asks for each payment. We refuse more than "+invoicing.Naira(g.AmountKobo)+".")
			} else {
				out = append(out, "We tell you a day before each one. You can skip one, or stop at any time.")
			}
			return append(out, agreeUpdate)
		case "held":
			return append(out, c.Name+" isn’t receiving payments right now.")
		case "agreed":
			return append(out, "You agreed to this. You can stop it at any time.")
		case "declined":
			return append(out, "You did not agree to it.")
		case "ended":
			return append(out, "This has ended. Nothing more is taken.")
		}
		return append(out, "This is over.")
	}
	d := c.Repeat.Payment
	switch {
	case c.Repeat.Moment == "price" && g.Price != nil:
		if g.Price.Kept {
			return []string{c.Name + " keeps the old price. You pay " + invoicing.Naira(g.Price.AmountKobo) + ", as before."}
		}
		out := []string{"New price: " + invoicing.Naira(g.Price.AmountKobo) + " from " + appDay(g.Price.From) + "."}
		if g.Price.Why != "" {
			out = append(out, c.Name+" says: "+g.Price.Why)
		}
		if g.Price.Started {
			return append(out, "This is what you pay now.")
		}
		if g.Price.Over {
			return append(out, "This price is off. You pay "+each+".")
		}
		if g.Price.Agreed == nil && g.State == "agreed" {
			out = append(out, "Nothing changes unless you agree. If you don't, your payments end after "+appDay(g.Price.Before)+".")
		}
		return out
	case c.Repeat.Moment == "ended" || d == nil:
		if g.EndedWhy == bizapps.EndedCompany {
			out := []string{c.Name + " ended your payments for " + g.For + ". Nothing more will be taken from your wallet."}
			if g.PaidTimes > 0 {
				out = append(out, "You paid "+timesWords(g.PaidTimes)+", "+invoicing.Naira(g.PaidKobo)+".")
			}
			return append(out, "Your plan at "+c.Name+" may end too. Ask them.")
		}
		return []string{"Your payments for " + g.For + " have ended. Nothing more is taken."}
	}
	amount := invoicing.Naira(d.AmountKobo)
	switch d.State {
	case "told", "planned":
		if g.State == "ended" {
			break
		}
		return []string{amount + " to " + c.Name + " on " + appDay(d.On) + ", for " + d.For + ".", "You agreed to this. You can skip it."}
	case "paying":
		return []string{"Your payment of " + amount + " to " + c.Name + " is on its way."}
	case "paid":
		return []string{"You paid " + amount + " for " + d.For + ", to " + appDay(d.Covers) + "."}
	case "skipped":
		return []string{"You skipped " + appDay(d.On) + ". Nothing will be taken. We have told " + c.Name + "."}
	case "unpaid":
		out := []string{amount + " was not paid. Nothing was taken."}
		if d.TryUntil != "" {
			out = append(out, "We try again until "+appDay(d.TryUntil)+", then tell you and "+c.Name+".")
		}
		return out
	case "missed":
		return []string{amount + " for " + d.For + " was not paid, and we stopped trying. Nothing was taken. We have told " + c.Name + "."}
	}
	return []string{amount + " for " + d.For + " will not be taken."}
}

// youSkipWords is "skip it" typed in the chat on You: the one payment they
// were told of, or tried and not made, is skipped; with none, or more than
// one, nothing is, and it says where they are.
func (s *Server) youSkipWords(ctx context.Context, c *chat) error {
	person := c.p.UserID
	var ids []uuid.UUID
	var on time.Time
	var app string
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT d.id, d.on_day, g.app_name FROM app_agreement_payments d JOIN app_agreements g ON g.id = d.agreement_id
			WHERE d.person_id = $1 AND d.state IN ('told', 'unpaid') AND (d.seq > 0 OR d.ref IS NOT NULL) AND d.closed_at IS NULL AND g.state = 'active' LIMIT 2`, person)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id, &on, &app); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return rows.Err()
	}); err != nil {
		return err
	}
	if len(ids) != 1 {
		return c.say(ctx, s, c.t("you.chat.skip_none"))
	}
	if _, err := s.skipPayment(ctx, person, ids[0], true); err != nil {
		return s.chatSorry(ctx, c, err)
	}
	return c.say(ctx, s, c.t("you.chat.skipped", "day", appDay(dayOut(on)), "app", app))
}
