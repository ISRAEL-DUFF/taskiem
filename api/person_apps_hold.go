package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// Business apps, a company that does not answer for what was paid
// (docs/spec/business-apps.md §14.2). Nobody is asked to pay it more until
// it does: the rest of its app works, it is asked on about each payment, and
// once it answered them all it is paid again by itself. A week with no
// answer to any, and its app stops; only Taskiem's people let it go on.
//
// That it is held is a column of the business's app (pay_held_at). It is
// looked at after each answer, and each time one does not come; and by the
// round every ten minutes while it is held (pay_look_at), so a server that
// stopped in between leaves nobody held for nothing.

// appHoldLook is how often a held app is looked at by itself.
const appHoldLook = 10 * time.Minute

// appUnheardNote is why an app that confirmed no payment for a week was
// stopped, as taskiem_app_unheard_stop writes it.
const appUnheardNote = "It has not confirmed payments for a week."

// appUnanswered are the payments of a business its system has not answered
// for. Those a workflow asked for are Taskiem's own to tell.
const appUnanswered = `tenant_id = $1 AND state = 'paid' AND told_at IS NULL AND run_id IS NULL`

// appHeldOut is that a business's app is not paid now, for its own page.
type appHeldOut struct {
	Since time.Time `json:"since"`
	// Unanswered is how many payments its system has not answered for.
	Unanswered int `json:"unanswered"`
	// StopsAt is when its app stops if it answers for none; nil once it did.
	StopsAt *time.Time `json:"stops_at,omitempty"`
}

// appStopsAt is when a held app stops with no answer.
func appStopsAt(held time.Time, heard *time.Time) time.Time {
	if heard != nil && heard.After(held) {
		held = *heard
	}
	return held.Add(bizapps.PayStopAfter)
}

func (s *Server) appHeldTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*appHeldOut, error) {
	var held, heard, stopped *time.Time
	out := appHeldOut{}
	if err := tx.QueryRow(ctx, `SELECT pay_held_at, pay_heard_at, stopped_at, (SELECT count(*) FROM app_payments WHERE `+appUnanswered+`) FROM business_apps WHERE tenant_id = $1`, tenant).
		Scan(&held, &heard, &stopped, &out.Unanswered); err != nil || held == nil {
		return nil, err
	}
	if out.Since = held.UTC(); stopped == nil {
		at := appStopsAt(*held, heard).UTC()
		out.StopsAt = &at
	}
	return &out, nil
}

// appHeard looks at the hold of a business whose system has just answered
// for a payment.
func (s *Server) appHeard(ctx context.Context, tenant uuid.UUID) {
	ctx = context.WithoutCancel(ctx)
	held := false
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		// It answers again: what it has not answered for is asked at once.
		tag, err := tx.Exec(ctx, `UPDATE business_apps SET pay_heard_at = now() WHERE tenant_id = $1 AND pay_held_at IS NOT NULL`, tenant)
		if held = err == nil && tag.RowsAffected() > 0; !held {
			return err
		}
		return nil
	})
	if err == nil && held {
		if err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE app_payments SET tell_next_at = now() WHERE `+appUnanswered+` AND gave_up_at IS NULL AND tell_next_at > now() + $2::interval`, tenant, appTellHold.String())
			return err
		}); err == nil {
			err = s.lookAppHold(ctx, tenant)
		}
	}
	if err != nil {
		s.warn("apps: whether payments to a company are held; looked at again soon", "tenant", tenant, "err", err)
	}
}

// lookAppHold holds payments to a business that has not answered for what
// was paid, lets them go on once it has, reminds its people once a day
// between, and stops its app after a week.
func (s *Server) lookAppHold(ctx context.Context, tenant uuid.UUID) error {
	const (
		holds  = "held"
		opens  = "opened"
		says   = "reminded"
		stops  = "stopped"
		nobody = ""
	)
	did := nobody
	var n, late, old, people int
	var sum int64
	var stopAt time.Time
	name := "The company"
	type owed struct {
		Person  *uuid.UUID
		Request uuid.UUID
	}
	var whose []owed
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		did = nobody
		var status string
		var stopped bool
		var held, heard, told *time.Time
		if err := tx.QueryRow(ctx, `SELECT status, stopped_at IS NOT NULL, pay_held_at, pay_heard_at, pay_told_at FROM business_apps WHERE tenant_id = $1 FOR UPDATE`, tenant).
			Scan(&status, &stopped, &held, &heard, &told); errors.Is(err, pgx.ErrNoRows) {
			return nil
		} else if err != nil {
			return err
		}
		var doc []byte
		if err := tx.QueryRow(ctx, `SELECT v.document FROM business_apps b JOIN business_app_versions v ON v.tenant_id = b.tenant_id AND v.version = b.live_version WHERE b.tenant_id = $1`, tenant).Scan(&doc); err == nil {
			if d, err := bizapps.Parse(doc); err == nil {
				name = d.Name
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE paid_at <= $2), count(*) FILTER (WHERE paid_at <= $3), count(DISTINCT customer_id) FILTER (WHERE paid_at <= $3), COALESCE(sum(paid_kobo), 0)
			FROM app_payments WHERE `+appUnanswered, tenant, time.Now().Add(-bizapps.PayLate), time.Now().Add(-bizapps.PayHoldAfter)).Scan(&n, &late, &old, &people, &sum); err != nil {
			return err
		}
		now := time.Now()
		set := func(cols string, args ...any) error {
			_, err := tx.Exec(ctx, `UPDATE business_apps SET `+cols+` WHERE tenant_id = $1`, append([]any{tenant}, args...)...)
			return err
		}
		audit := func(what string) error {
			_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'app', $2, '', jsonb_build_object('unanswered', $3::int))`, tenant, "app.payments_"+what, n)
			return err
		}
		switch {
		case held != nil && (n == 0 || status == "closed"):
			if did = opens; stopped || status == "closed" {
				did = nobody // nobody can pay in it all the same
			}
			if err := set(`pay_held_at = NULL, pay_heard_at = NULL, pay_told_at = NULL, pay_look_at = NULL`); err != nil {
				return err
			}
			return audit(opens)
		case held == nil && !stopped && status != "closed" && (late > 0 || old >= bizapps.PayHoldMany && people >= bizapps.PayHoldPeople):
			did, stopAt = holds, appStopsAt(now, nil)
			if err := set(`pay_held_at = $2, pay_heard_at = NULL, pay_told_at = $2, pay_look_at = $3`, now, now.Add(appHoldLook)); err != nil {
				return err
			}
			return audit(holds)
		case held == nil:
			return nil
		}
		stopAt = appStopsAt(*held, heard)
		if stopped && told != nil {
			return set(`pay_look_at = $2`, now.Add(6*time.Hour))
		}
		if stopped || !now.Before(stopAt) {
			rows, err := tx.Query(ctx, `SELECT person_id, request_id FROM app_payments WHERE `+appUnanswered+` ORDER BY paid_at LIMIT 200`, tenant)
			if err != nil {
				return err
			}
			if whose, err = pgx.CollectRows(rows, pgx.RowToStructByPos[owed]); err != nil {
				return err
			}
			// pay_told_at is empty until everyone was told that it stopped, so a
			// server that stops in between tells them when it is back.
			if stopped {
				did = stops
				return set(`pay_look_at = $2`, now.Add(repeatHold))
			}
			var over bool
			if err := tx.QueryRow(ctx, `SELECT taskiem_app_unheard_stop($1)`, tenant).Scan(&over); err != nil {
				return err
			}
			if over {
				did = stops
				if err := set(`pay_told_at = NULL, pay_look_at = $2`, now.Add(repeatHold)); err != nil {
					return err
				}
				return audit(stops)
			}
		}
		if told == nil || now.Sub(*told) >= 24*time.Hour {
			did = says
			return set(`pay_told_at = $2, pay_look_at = $3`, now, now.Add(appHoldLook))
		}
		return set(`pay_look_at = $2`, now.Add(appHoldLook))
	})
	if err != nil {
		return err
	}
	waits := "1 payment"
	them := "once it is confirmed"
	if n != 1 {
		waits, them = fmt.Sprintf("%d payments", n), "once all of them are confirmed"
	}
	const at = "/app?tab=payments"
	switch did {
	case holds, says:
		title := map[string]string{holds: "Your app is not receiving payments", says: "Your app is still not receiving payments"}[did]
		s.tellOwnersAt(ctx, tenant, title, fmt.Sprintf("Your system has not confirmed %s, so nobody can pay in your app for now. Payments open again by themselves %s. If we hear nothing by %s, your app stops.", waits, them, stopAt.In(lagos()).Format("Monday 2 January")), at)
	case opens:
		s.tellOwnersGood(ctx, tenant, "Your app is receiving payments again", "Your system has confirmed all that was paid.", at)
	case stops:
		if err := moneywatch.Raise(ctx, s.Store.Pool, moneywatch.Alarm{Kind: moneywatch.AppUntold, Ref: "stopped:" + tenant.String() + ":" + stopAt.Format(time.DateOnly), Tenant: &tenant, AmountKobo: &sum,
			Detail: map[string]string{"app": name, "why": "its app was stopped: it has confirmed none of " + waits + " for a week"}}); err != nil {
			return err
		}
		s.tellOwnersAt(ctx, tenant, "Your app has stopped", fmt.Sprintf("Your system has not confirmed %s for a week, so we stopped your app. We will contact you. Confirm them, or send the money back, and we can open it again.", waits), at)
		for _, x := range whose {
			if x.Person == nil {
				continue
			}
			s.tellPayer(ctx, tenant, *x.Person, x.Request, name+" has still not confirmed your payment", "We stopped its app. It has your money: open Taskiem for your receipt, and talk to "+name+".", "app-pay:"+x.Request.String())
			s.chatRequestLater(ctx, *x.Person, tenant, x.Request, "")
		}
		return s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE business_apps SET pay_told_at = now(), pay_look_at = now() + interval '6 hours' WHERE tenant_id = $1 AND pay_told_at IS NULL AND pay_held_at IS NOT NULL`, tenant)
			return err
		})
	}
	return nil
}

// offApp is an app that answers nobody now (appCard.off). One that was
// stopped for not confirming payments says so, with what this person paid
// that it never confirmed.
func (s *Server) offApp(ctx context.Context, person uuid.UUID, a *personApp, card appCard) appCard {
	card = card.off(a)
	if a.Status != "stopped" || strOr(a.Note) != appUnheardNote {
		return card
	}
	var sum int64
	if err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE(sum(paid_kobo), 0) FROM app_payments WHERE `+appUnanswered+` AND person_id = $2`, a.Tenant, person).Scan(&sum)
	}); err != nil {
		s.Logger.Warn("apps: reading what a stopped app never confirmed", "err", err)
	}
	card.Trouble, card.Note = "unheard", ""
	if a.Doc.Help.Phone != "" {
		card.Pairs = append(card.Pairs, bizapps.Pair{Label: "Phone", Value: a.Doc.Help.Phone})
	}
	if sum > 0 {
		card.Pairs = append(card.Pairs, bizapps.Pair{Label: "Paid, not confirmed", Value: strings.TrimSuffix(invoicing.Naira(sum), ".00")})
	}
	return card
}

// askAppPayments is POST /v1/app/payments/ask: the business's system asked
// again, now, about every payment it has not answered for. Those it answers
// for are not in the list that is read next.
func (s *Server) askAppPayments(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	if !s.limiter("app-ask:"+tenant.String(), 15*time.Second, 2).Allow() {
		writeErr(w, http.StatusTooManyRequests, "It was asked just now. Wait a little.")
		return
	}
	var ids []uuid.UUID
	err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE app_connections SET ask_after = NULL WHERE tenant_id = $1`, tenant); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `UPDATE app_payments SET tell_next_at = now(), gave_up_at = NULL WHERE `+appUnanswered+` RETURNING id`, tenant)
		if err != nil {
			return err
		}
		if ids, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
			return err
		}
		return auditTx(r, tx, "app.payments_asked", "", map[string]any{"payments": len(ids)})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// The first few while they wait, one after another: one that does not
	// answer says it for the rest, which the round asks.
	for _, id := range ids[:min(len(ids), 10)] {
		if err := s.tellAppPaid(ctx, tenant, id); err != nil {
			s.fail(w, r, err)
			return
		}
		var told bool
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT told_at IS NOT NULL FROM app_payments WHERE id = $1`, id).Scan(&told)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if !told {
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"asked": len(ids)})
}
