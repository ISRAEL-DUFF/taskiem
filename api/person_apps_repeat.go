package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// Business apps, repeated payments (docs/spec/business-apps.md §14.5;
// docs/contracts/app-v1.md, "Repeated payments"). A company asks a person to
// agree once; each later payment goes from their Taskiem wallet by itself:
// on its date, when Taskiem starts it, or when the company's system asks
// for it, up to what was agreed.
//
// What makes that safe is here and not at the company: a payment is never
// over what the person said yes to with their PIN, never a second one of the
// same month, never before they were told a day ahead (and could skip it),
// and never after the last day. The person stops it with one press.
//
// Each payment is a row that says what is to be done about it next, and
// when (next_at); the round that tells companies of payments does it
// (RunAppMoney). So a server that stops at any point loses nothing and pays
// nothing twice: the money goes the way of any payment in an app, whose
// number is paid once (you_pays.target).

// agreementRow is a repeated payment as it is kept.
type agreementRow struct {
	ID       uuid.UUID
	Tenant   uuid.UUID
	Person   *uuid.UUID
	Customer string
	Request  uuid.UUID
	Command  string
	Language string
	Plan     string
	Handle   string
	App      string
	Company  string
	Ref      string
	bizapps.RepeatTerms
	State     string
	Created   time.Time
	Until     time.Time
	AgreedAt  *time.Time
	With      *string
	Joined    *time.Time
	EndsOn    *time.Time
	EndedAt   *time.Time
	EndedWhy  *string
	Price     *int64
	PriceFrom *time.Time
	PriceWhy  *string
	PriceOK   *bool
	PriceTold *time.Time
	// PriceWas is the price before this one, and Since the day this one
	// started.
	PriceWas *int64
	Since    *time.Time
	// SayKept: the company keeps the old price after all, and the person is
	// to be told.
	SayKept bool
}

const agreementCols = `g.id, g.tenant_id, g.person_id, g.customer_id, g.request_id, g.command, g.language, g.plan, g.handle, g.app_name, g.company, g.ref, g.what_for, g.starts, g.amount_kobo, g.every, g.months, g.pay_day, g.first_is, g.first_kobo,
	g.state, g.created_at, g.until, g.agreed_at, g.agreed_with, g.joined_on, g.ends_on, g.ended_at, g.ended_why, g.price_kobo, g.price_from, g.price_why, g.price_ok, g.price_told_at, g.price_was_kobo, g.price_since, g.say_kept`

func scanAgreement(row pgx.Row) (agreementRow, error) {
	var g agreementRow
	err := row.Scan(&g.ID, &g.Tenant, &g.Person, &g.Customer, &g.Request, &g.Command, &g.Language, &g.Plan, &g.Handle, &g.App, &g.Company, &g.Ref, &g.For, &g.By, &g.AmountKobo, &g.Every, &g.Months, &g.Day, &g.First, &g.FirstKobo,
		&g.State, &g.Created, &g.Until, &g.AgreedAt, &g.With, &g.Joined, &g.EndsOn, &g.EndedAt, &g.EndedWhy, &g.Price, &g.PriceFrom, &g.PriceWhy, &g.PriceOK, &g.PriceTold, &g.PriceWas, &g.Since, &g.SayKept)
	return g, err
}

// repeatRow is one payment of a repeated payment.
type repeatRow struct {
	ID        uuid.UUID
	Tenant    uuid.UUID
	Agreement uuid.UUID
	Seq       int
	On        time.Time
	Amount    int64
	For       string
	Ref       *string
	State     string
	ToldAt    *time.Time
	PayAt     *time.Time
	TryUntil  *time.Time
	Tries     int
	NextAt    *time.Time
	Payment   *uuid.UUID
	Why       *string
	ClosedAt  *time.Time
}

const repeatCols = `d.id, d.tenant_id, d.agreement_id, d.seq, d.on_day, d.amount_kobo, d.what_for, d.ref, d.state, d.told_at, d.pay_at, d.try_until, d.tries, d.next_at, d.payment_id, d.why, d.closed_at`

func (d *repeatRow) dest() []any {
	return []any{&d.ID, &d.Tenant, &d.Agreement, &d.Seq, &d.On, &d.Amount, &d.For, &d.Ref, &d.State, &d.ToldAt, &d.PayAt, &d.TryUntil, &d.Tries, &d.NextAt, &d.Payment, &d.Why, &d.ClosedAt}
}

// atOnce: it is the payment made as they agreed, not one they are told of.
func (d *repeatRow) atOnce() bool { return d.Seq == 0 && d.Ref == nil }

// Why a payment was not made.
const (
	repeatNoMoney  = "no_money"
	repeatLimit    = "limit"
	repeatNoWallet = "no_wallet"
	repeatHeld     = "not_receiving"
	repeatNot      = "not_possible"
)

// --- days ---

// dayOf is the day it is in Nigeria, as a date with no time.
func dayOf(t time.Time) time.Time {
	t = t.In(lagos())
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// dayAt is an hour of a day in Nigeria.
func dayAt(day time.Time, hour int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, lagos())
}

const (
	repeatHour  = 9 // when people are told, and payments go
	repeatFrom  = 7 // nobody is told earlier, or
	repeatTill  = 21
	repeatCheck = time.Minute
)

// repeatTellAt is when a person is told of a payment of a day: the morning
// before it, or as soon as it is an hour for that.
func repeatTellAt(on, now time.Time) time.Time {
	at := dayAt(on.AddDate(0, 0, -1), repeatHour)
	if at.After(now) {
		return at
	}
	switch l := now.In(lagos()); {
	case l.Hour() < repeatFrom:
		return dayAt(l, repeatHour)
	case l.Hour() >= repeatTill:
		return dayAt(l.AddDate(0, 0, 1), repeatHour)
	}
	return now
}

// on is the amount of a payment of a day: the new price, from its day and
// only once the person agreed; of a day before this price started, the one
// before it.
func (g *agreementRow) on(day time.Time) int64 {
	if g.priced(day) && g.PriceOK != nil && *g.PriceOK {
		return *g.Price
	}
	if g.Since != nil && day.Before(*g.Since) {
		return *g.PriceWas
	}
	return g.AmountKobo
}

// priced: a new price is asked for from that day, or before it.
func (g *agreementRow) priced(day time.Time) bool {
	return g.Price != nil && !day.Before(*g.PriceFrom)
}

// priceStarts is when a new price starts, and until when a yes to it may be
// given.
func (g *agreementRow) priceStarts() time.Time { return dayAt(*g.PriceFrom, repeatHour) }

// most is the most one payment of it may be.
func (g *agreementRow) most() int64 { return max(g.AmountKobo, g.FirstKobo) }

// --- as it is shown ---

// appAgreeOut is a repeated payment on its card and its page.
type appAgreeOut struct {
	// Inside a business: its owners alone agree, stop and skip (MayAgree).
	Shop     bool      `json:"shop,omitempty"`
	MayAgree bool      `json:"may_agree,omitempty"`
	ID       uuid.UUID `json:"id"`
	Handle   string    `json:"handle"`
	App      string    `json:"app"`
	// Colour is its mark's, while they still have the app.
	Colour string `json:"colour,omitempty"`
	For    string `json:"for"`
	// To is the company's registered name.
	To string `json:"to"`
	// By: date (Taskiem starts each payment) or ask (the company asks for
	// each, and AmountKobo is the most of one).
	By         string `json:"by"`
	AmountKobo int64  `json:"amount_kobo"`
	// Every is week, month or term; Often and On the same in words: "Every
	// month", "on the 15th".
	Every string `json:"every"`
	Often string `json:"often"`
	On    string `json:"on,omitempty"`
	// State: asked, held (the app is not open now), agreed,
	// ended, declined, cancelled or expired.
	State string `json:"state"`
	// First is the payment made as they agree, and the days it is for.
	First *appRepeatOut `json:"first,omitempty"`
	// Now is the payment being dealt with: told of, being made, tried again
	// or skipped. Next is the one after it, or the next one.
	Now  *appRepeatOut `json:"now,omitempty"`
	Next *appRepeatOut `json:"next,omitempty"`
	// Last is its last day.
	Last  string     `json:"last"`
	Until *time.Time `json:"until,omitempty"`
	// Slow: asked, and the company's system confirms nothing now; they may
	// agree, and its first payment may take longer.
	Slow bool `json:"slow,omitempty"`
	// Waiting: agreed, and its payments wait, for the company's system
	// confirms nothing now or its app is not open.
	Waiting   bool       `json:"waiting,omitempty"`
	AgreedAt  *time.Time `json:"agreed_at,omitempty"`
	With      string     `json:"agreed_with,omitempty"`
	PaidKobo  int64      `json:"paid_kobo,omitempty"`
	PaidTimes int        `json:"paid_times,omitempty"`
	// LastPaid is the day of the last one that was paid.
	LastPaid string     `json:"last_paid,omitempty"`
	EndedAt  *time.Time `json:"ended_at,omitempty"`
	EndedWhy string     `json:"ended_why,omitempty"`
	// Price is a new one the company asks for.
	Price *appPriceOut `json:"price,omitempty"`
	// Payments, the latest first: on its own page only.
	Payments []appRepeatOut `json:"payments,omitempty"`
}

// appPriceOut is a new price.
type appPriceOut struct {
	AmountKobo int64  `json:"amount_kobo"`
	From       string `json:"from"`
	Why        string `json:"why,omitempty"`
	// Agreed: nil until they say so, or do not; a lower one needs no yes.
	Agreed *bool `json:"agreed,omitempty"`
	// Before is the last day of the price they have.
	Before string `json:"before"`
	// Started: it is what they pay now (on the card that asked for it).
	Started bool `json:"started,omitempty"`
	// Kept: the company asked for another and took it back, and this is the
	// price they pay as before. Over: this one is not asked for any more.
	Kept bool `json:"kept,omitempty"`
	Over bool `json:"over,omitempty"`
}

// appRepeatOut is one payment.
type appRepeatOut struct {
	ID         *uuid.UUID `json:"id,omitempty"`
	On         string     `json:"on"`
	AmountKobo int64      `json:"amount_kobo"`
	For        string     `json:"for,omitempty"`
	// State: planned, told, paying, unpaid (tried again until TryUntil),
	// skipped, paid, missed or cancelled.
	State string `json:"state,omitempty"`
	// Covers is the last day it pays for.
	Covers   string `json:"covers,omitempty"`
	TryUntil string `json:"try_until,omitempty"`
	// Why it was not paid: no_money, limit, no_wallet, not_receiving or
	// not_possible.
	Why string `json:"why,omitempty"`
	// Payment is the person's own payment, for its receipt.
	Payment *uuid.UUID `json:"payment,omitempty"`
	PaidAt  *time.Time `json:"paid_at,omitempty"`
	Skip    bool       `json:"can_skip,omitempty"`
	Undo    bool       `json:"can_undo,omitempty"`
}

func dayOut(t time.Time) string { return t.Format(time.DateOnly) }

// out is an agreement as it is shown, with no payments yet.
func (g *agreementRow) out(now time.Time) *appAgreeOut {
	joined := dayOf(now)
	if g.Joined != nil {
		joined = *g.Joined
	}
	w := g.Words(joined)
	o := &appAgreeOut{ID: g.ID, Handle: g.Handle, App: g.App, For: g.For, To: g.Company, By: g.By, AmountKobo: g.AmountKobo, Every: g.Every, Often: w.Often, On: w.On, State: g.State,
		Last: dayOut(g.Ends(joined)), AgreedAt: g.AgreedAt, With: deref(g.With), EndedAt: g.EndedAt, EndedWhy: deref(g.EndedWhy)}
	switch g.State {
	case "active":
		o.State = "agreed"
	case "asked":
		u := g.Until.UTC()
		if o.Until = &u; now.After(g.Until) {
			o.State = "expired"
		}
	}
	if n := g.FirstPayment(joined); n > 0 {
		o.First = &appRepeatOut{On: dayOut(joined), AmountKobo: n, Covers: dayOut(g.Covers(joined, 0))}
	}
	if dates := g.Dates(joined); g.By == bizapps.ByDate && len(dates) > 1 {
		o.Next = &appRepeatOut{On: dayOut(dates[1]), AmountKobo: g.on(dates[1])}
	}
	if g.State == "active" && g.Price != nil {
		o.Price = &appPriceOut{AmountKobo: *g.Price, From: dayOut(*g.PriceFrom), Why: deref(g.PriceWhy), Agreed: g.PriceOK, Before: dayOut(g.PriceFrom.AddDate(0, 0, -1))}
	}
	return o
}

// paidRepeat is a payment with how its money went.
type paidRepeat struct {
	repeatRow
	payer  *uuid.UUID
	paidAt *time.Time
	paid   *int64
}

func (g *agreementRow) repeatOut(d *paidRepeat, now time.Time) appRepeatOut {
	id := d.ID
	o := appRepeatOut{ID: &id, On: dayOut(d.On), AmountKobo: d.Amount, For: d.For, State: d.State, Covers: dayOut(g.Covers(*g.Joined, d.Seq)), Why: deref(d.Why), Payment: d.payer, PaidAt: d.paidAt}
	if d.State == "paid" {
		o.Why = ""
		if d.paid != nil {
			o.AmountKobo = *d.paid
		}
	}
	if d.State == "unpaid" && d.TryUntil != nil {
		o.TryUntil = dayOut(dayOf(*d.TryUntil))
	}
	if g.State == "active" && d.ClosedAt == nil {
		o.Skip = !d.atOnce() && (d.State == "planned" || d.State == "told" || d.State == "unpaid")
		o.Undo = d.State == "skipped" && now.Before(*d.PayAt)
	}
	return o
}

// shows puts on an agreement what became of its payments, the latest last;
// all puts each of them on it.
func (g *agreementRow) shows(o *appAgreeOut, list []paidRepeat, now time.Time, all bool) {
	if g.Joined == nil {
		return
	}
	var open *paidRepeat
	last := 0
	for i := range list {
		d := &list[i]
		last = max(last, d.Seq)
		if d.State == "paid" {
			o.PaidTimes++
			o.LastPaid = dayOut(d.On)
			if d.paid != nil {
				o.PaidKobo += *d.paid
			}
		}
		if d.ClosedAt == nil {
			open = d
		}
		if d.atOnce() && o.First != nil {
			*o.First = g.repeatOut(d, now)
		}
	}
	if all {
		o.Payments = []appRepeatOut{}
		for i := range slices.Backward(list) {
			o.Payments = append(o.Payments, g.repeatOut(&list[i], now))
		}
	}
	if o.Next = nil; g.State != "active" {
		return
	}
	n := last + 1
	if open != nil {
		x := g.repeatOut(open, now)
		if open.State == "planned" {
			if g.By == bizapps.ByDate {
				x.AmountKobo = g.on(open.On)
			}
			o.Next = &x
			return
		}
		o.Now = &x
	}
	if dates := g.Dates(*g.Joined); g.By == bizapps.ByDate && n < len(dates) {
		o.Next = &appRepeatOut{On: dayOut(dates[n]), AmountKobo: g.on(dates[n])}
	}
}

// agreementsOf are a person's repeated payments, those cond names, as they
// stand now.
func (s *Server) agreementsOf(ctx context.Context, person uuid.UUID, all bool, cond string, args ...any) ([]agreementRow, []*appAgreeOut, error) {
	now := s.appNow()
	var list []agreementRow
	paid := map[uuid.UUID][]paidRepeat{}
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.person_id = $1 AND `+cond+` ORDER BY g.created_at DESC LIMIT 200`, append([]any{person}, args...)...)
		if err != nil {
			return err
		}
		if list, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (agreementRow, error) { return scanAgreement(r) }); err != nil || len(list) == 0 {
			return err
		}
		ids := make([]uuid.UUID, 0, len(list))
		for i := range list {
			ids = append(ids, list[i].ID)
		}
		rows, err = tx.Query(ctx, `SELECT `+repeatCols+`, y.payer_payment, y.paid_at, y.paid_kobo FROM app_agreement_payments d LEFT JOIN app_payments y ON y.id = d.payment_id
			WHERE d.person_id = $1 AND d.agreement_id = ANY ($2) ORDER BY d.seq, d.created_at`, person, ids)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d paidRepeat
			if err := rows.Scan(append(d.dest(), &d.payer, &d.paidAt, &d.paid)...); err != nil {
				return err
			}
			paid[d.Agreement] = append(paid[d.Agreement], d)
		}
		return rows.Err()
	}); err != nil || len(list) == 0 {
		return nil, nil, err
	}
	apps, err := s.personApps(ctx, person)
	if err != nil {
		return nil, nil, err
	}
	in := appInsideOf(ctx)
	if in != nil {
		list = slices.DeleteFunc(list, func(g agreementRow) bool { return !in.uses(g.Tenant) })
	}
	off, slow := map[uuid.UUID]bool{}, map[uuid.UUID]bool{} // answering nobody; confirming nothing
	colour := map[uuid.UUID]string{}
	for i := range apps {
		off[apps[i].Tenant], slow[apps[i].Tenant] = apps[i].Status != "live", apps[i].Held
		colour[apps[i].Tenant] = apps[i].Doc.Colour
	}
	out := make([]*appAgreeOut, 0, len(list))
	for i := range list {
		g := &list[i]
		o := g.out(now)
		g.shows(o, paid[g.ID], now, all)
		o.Colour = colour[g.Tenant]
		switch is, has := off[g.Tenant]; {
		case o.State == "asked" && !has:
			o.State = "cancelled"
		case o.State == "asked" && is:
			o.State = "held"
		case o.State == "asked":
			o.Slow = slow[g.Tenant]
		case o.State == "agreed":
			o.Waiting = is || slow[g.Tenant]
		}
		if in != nil {
			o.Shop, o.MayAgree = true, in.owner
			if !in.owner {
				o.mayNot()
			}
			if !in.pays {
				o.noReceipts()
			}
		}
		out = append(out, o)
	}
	return list, out, nil
}

// --- asking ---

// offerPlan asks a person to agree to a repeated payment of the app's own
// document, for a command that offers one: a company with no system has
// this done for it.
func (s *Server) offerPlan(ctx context.Context, a *personApp, j *appJob, card appCard) (appCard, error) {
	p, ok := a.Doc.Plan(j.cmd.Plan)
	if !ok {
		card.View, card.Trouble = "trouble", "gone"
		return card, nil
	}
	// One of a plan at a time: what they have is shown, not asked again.
	var has *uuid.UUID
	if err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id FROM app_agreements WHERE tenant_id = $1 AND customer_id = $2 AND plan = $3 AND state = 'active' ORDER BY created_at DESC LIMIT 1`, a.Tenant, j.cust.ID, p.Name).Scan(&has)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE app_requests SET state = 'done', ended_at = now() WHERE id = $1 AND state = 'working'`, j.id)
		return err
	}); err != nil {
		return card, err
	}
	if has != nil {
		card.View, card.Agree = "agree", &appAgreeOut{ID: *has}
		return card, nil
	}
	ref := "app-" + strings.ReplaceAll(j.id.String(), "-", "")[20:]
	return s.askToAgree(ctx, a, j, bizapps.AgreeAsk{Plan: p.Name, Ref: ref, RepeatTerms: p.RepeatTerms}, 0, card)
}

// askToAgree draws a repeated payment a person is asked to agree to, and
// keeps it. It has a life of its own: the request it came from is over.
func (s *Server) askToAgree(ctx context.Context, a *personApp, j *appJob, q bizapps.AgreeAsk, took time.Duration, card appCard) (appCard, error) {
	ctx = context.WithoutCancel(ctx)
	wrong := func(why string) (appCard, error) {
		return s.settleApp(ctx, a, j, bizapps.Result{Took: took}, &bizapps.Trouble{Kind: bizapps.Nonsense, Why: why}, card)
	}
	if j.home {
		return wrong("the home card asked for a repeated payment; ask in a command the person chose")
	}
	if _, _, ok, err := s.youPaysWalletOf(ctx, a.Tenant); err != nil {
		return card, err
	} else if !ok {
		return wrong("it asked for a repeated payment, and your business has no Taskiem wallet to be paid into. Open one under Receive money")
	}
	now := s.appNow()
	g := agreementRow{ID: uuid.Must(uuid.NewV7()), Tenant: a.Tenant, Ref: q.Ref, RepeatTerms: q.RepeatTerms, State: "asked", Until: q.Until(now).UTC(), Handle: a.Handle, App: a.Doc.Name, Company: cmp.Or(strOr(a.CheckedAs), a.Business)}
	has := false
	err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		if err := lockAppPayRef(ctx, tx, a.Tenant, j.cust.ID, "agree:"+q.Ref); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_agreements WHERE tenant_id = $1 AND customer_id = $2 AND ref = $3 AND state = 'active')`, a.Tenant, j.cust.ID, q.Ref).Scan(&has); err != nil || has {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app_agreements SET state = 'cancelled' WHERE tenant_id = $1 AND customer_id = $2 AND ref = $3 AND state = 'asked'`, a.Tenant, j.cust.ID, q.Ref); err != nil {
			return err
		}
		// Let go while it was being asked (the app removed): nothing to agree to.
		var gone bool
		if err := tx.QueryRow(ctx, `SELECT state = 'cancelled' OR person_id IS NULL FROM app_requests WHERE id = $1 FOR UPDATE`, j.id).Scan(&gone); err != nil {
			return err
		} else if gone {
			return errAppNotAdded
		}
		if _, err := tx.Exec(ctx, `INSERT INTO app_agreements (id, tenant_id, person_id, customer_id, request_id, command, language, plan, handle, app_name, company, ref, what_for, starts, amount_kobo, every, months, pay_day, first_is, first_kobo, created_at, until)
			SELECT $1, $2, person_id, $3, id, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $20, $21 FROM app_requests WHERE id = $19`,
			g.ID, a.Tenant, j.cust.ID, j.cmd.Name, cmp.Or(j.cust.Language, "en"), q.Plan, g.Handle, g.App, cutRunes(g.Company, 200), g.Ref, g.For, g.By, g.AmountKobo, g.Every, g.Months, g.Day, g.First, g.FirstKobo, j.id, now, g.Until); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'done', needs = NULL, wait_until = NULL, took_ms = $2, trouble = NULL, why = NULL, ended_at = now() WHERE id = $1`, j.id, took.Milliseconds())
		return err
	})
	if err != nil {
		return card, err
	}
	if has {
		return wrong("it asked for a repeated payment for " + q.Ref + ", which this person has agreed to. Give each a number of its own")
	}
	card.View, card.State, card.Turn, card.Help, card.Agree = "agree", "", 0, &a.Doc.Help, g.out(now)
	card.Agree.Slow = a.Held
	return card, nil
}

// --- the yes ---

var errAgreementGone = customerSendErr{http.StatusNotFound, "We could not find that repeated payment."}

// myAgreement is one of the person's repeated payments, with its app; nil
// when they removed it.
func (s *Server) myAgreement(ctx context.Context, person uuid.UUID, id string) (agreementRow, *personApp, error) {
	gid, err := uuid.Parse(id)
	if err != nil {
		return agreementRow{}, nil, errAgreementGone
	}
	var g agreementRow
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		var err error
		g, err = scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = $1 AND g.person_id = $2`, gid, person))
		return err
	}); errors.Is(err, pgx.ErrNoRows) {
		return g, nil, errAgreementGone
	} else if err != nil {
		return g, nil, err
	}
	a, err := s.appOfPerson(ctx, person, g.Tenant)
	return g, a, err
}

// appOfPerson is an app the person has, by its business; nil when they do
// not.
func (s *Server) appOfPerson(ctx context.Context, person, tenant uuid.UUID) (*personApp, error) {
	apps, err := s.personApps(ctx, person)
	if err != nil {
		return nil, err
	}
	for i := range apps {
		if apps[i].Tenant == tenant {
			return &apps[i], nil
		}
	}
	return nil, nil
}

// agreeable refuses a yes that cannot be given now, in words; amount is the
// most one payment may come to, and first what is paid at once.
func (s *Server) agreeable(ctx context.Context, p *Principal, a *personApp, app string, amount, first int64) error {
	switch {
	case a == nil:
		return refusePays(http.StatusConflict, "closed", "you.pays.app_gone", "app", app)
	case a.Status != "live":
		return refusePays(http.StatusConflict, "area_off", "you.pays.app_off", "app", a.Doc.Name)
	case p.youHeld != "":
		return youSpaceOpen(map[string]string{"on_hold": "suspended"}[p.youHeld])
	case amount > a.DayLimit:
		return refusePays(http.StatusConflict, "app_day_limit", "you.pays.app_over_day", "app", a.Doc.Name, "limit", invoicing.Naira(a.DayLimit), "amount", invoicing.Naira(amount))
	}
	if _, _, ok, err := s.youPaysWalletOf(ctx, a.Tenant); err != nil {
		return err
	} else if !ok {
		return refusePays(http.StatusConflict, "no_account", "you.pays.app_wallet", "app", a.Doc.Name)
	}
	if !p.you {
		if _, _, ok, err := s.youPaysWalletOf(ctx, p.TenantID); err != nil {
			return err
		} else if !ok {
			return errShopWallet
		}
	}
	if has, known, err := s.walletHas(ctx, p.TenantID); err != nil {
		return err
	} else if known && has < first {
		return refusePay(http.StatusConflict, "short", shortWords(has, first, nil))
	}
	return nil
}

// walletHas is what is in a person's wallet, when its provider says;
// refused when they have none.
func (s *Server) walletHas(ctx context.Context, space uuid.UUID) (int64, bool, error) {
	rl, err := s.payRail(ctx, space)
	if err != nil {
		return 0, false, err
	}
	if rl == nil {
		return 0, false, errNoWallet
	}
	n, ok := s.payBalance(ctx, space, *rl)
	return n, ok, nil
}

// agreeIn is how a yes to a repeated payment is confirmed: as a payment is,
// or with the phone's signature of the words agreementChallenge gave it.
type agreeIn struct {
	confirmIn
	Fingerprint *youFingerprintIn `json:"fingerprint"`
}

// agreeProof holds a yes to the person's PIN, within the PIN's own limits,
// their fingerprint, within its own, or their passkey. It answers the request itself when it is not given yet.
func (s *Server) agreeProof(w http.ResponseWriter, r *http.Request, target string, amount int64, in agreeIn) (string, bool) {
	ctx, p := r.Context(), principalFrom(r.Context())
	if in.Fingerprint != nil {
		_, err := s.agreeFingerprintFits(ctx, p, amount)
		if err == nil {
			err = s.youFingerprintProof(ctx, p, youProofIn{Fingerprint: in.Fingerprint, target: fingerprintTarget(target)}, amount)
		}
		if err != nil {
			s.payFail(w, r, err)
			return "", false
		}
		return payStepUpFingerprint, true
	}
	if in.Pin != "" && (in.Passkey != nil || in.TOTP != "") {
		writeErr(w, http.StatusBadRequest, "confirm with a passkey or a PIN, not both")
		return "", false
	}
	var left int64
	var why map[string]any
	if in.Passkey == nil {
		var err error
		left, err = s.agreePinFits(ctx, p, amount)
		var pr payRefused
		switch {
		case p.AuthMethod == miniAppMethod && errors.As(err, &pr):
			s.payFail(w, r, refusePay(http.StatusForbidden, "in_taskiem", pinInTelegram(pr.code, pr.msg)))
			return "", false
		case err == nil && in.Pin != "":
			if err := s.pinRight(r, p, in.Pin, target); err != nil {
				s.payFail(w, r, err)
				return "", false
			}
			return payStepUpPIN, true
		case err == nil && in.TOTP == "":
			f, _, err := s.factorsOf(ctx, p.TenantID, p.UserID)
			if err != nil {
				s.fail(w, r, err)
				return "", false
			}
			methods, msg := []string{payStepUpPIN}, "confirm with your PIN"
			if f.Passkey && p.AuthMethod != miniAppMethod {
				methods, msg = []string{"passkey", payStepUpPIN}, "confirm with your passkey, or your PIN"
			}
			writeJSON(w, http.StatusForbidden, map[string]any{"error": msg, "step_up": "required", "methods": methods, "operation": payOpConfirm, "target": target, "pin_limit_kobo": left})
			return "", false
		case err == nil:
		case in.Pin != "" || !errors.As(err, &pr):
			s.payFail(w, r, err)
			return "", false
		default:
			why = map[string]any{"pin_why": pr.code, "pin_words": pr.msg}
		}
	}
	return s.payPasskey(w, r, stepUpProof{TOTP: in.TOTP, Passkey: in.Passkey}, payOpConfirm, target, "Payments", "paying", why)
}

// agreePinFits is what the person's PIN may still pay today, when it may say
// yes to this much.
func (s *Server) agreePinFits(ctx context.Context, p *Principal, amount int64) (left int64, err error) {
	if _, err := s.pinForPay(ctx, p.UserID); err != nil {
		return 0, err
	}
	err = s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		today, err := pinPaidTodayTx(ctx, tx, p.UserID)
		if err != nil {
			return err
		}
		left, err = pinFits(payment{AmountKobo: amount}, "", today)
		return err
	})
	return left, err
}

// agreeTo is the person's yes, once proved: it starts today, and its first
// payment goes now.
func (s *Server) agreeTo(ctx context.Context, person uuid.UUID, a *personApp, id uuid.UUID, method string) error {
	ctx = context.WithoutCancel(ctx)
	now := s.appNow()
	var first *uuid.UUID
	if err := s.appDoorTx(ctx, person, a.Tenant, "app.use", nil, func(tx pgx.Tx) error {
		g, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = $1 AND g.person_id = $2 FOR UPDATE`, id, person))
		switch {
		case err != nil:
			return err
		case g.State != "asked":
			return errAgreedBefore
		case now.After(g.Until):
			return refusePays(http.StatusConflict, "closed", "you.pays.app_over", "app", a.Doc.Name)
		}
		joined := dayOf(now)
		g.Joined, g.State = &joined, "active"
		if _, err := tx.Exec(ctx, `UPDATE app_agreements SET state = 'active', agreed_at = $2, agreed_with = $3, joined_on = $4, ends_on = $5, agreed_by = $6 WHERE id = $1`, id, now, method, joined, g.Ends(joined), appInsideUser(ctx)); err != nil {
			return err
		}
		if err := setAgreementLook(ctx, tx, &g); err != nil {
			return err
		}
		if err := sayAgreementTx(ctx, tx, &g, bizapps.AgreedYes, "", nil); err != nil {
			return err
		}
		if n := g.FirstPayment(joined); n > 0 {
			d := uuid.Must(uuid.NewV7())
			first = &d
			if _, err := tx.Exec(ctx, `INSERT INTO app_agreement_payments (id, tenant_id, agreement_id, person_id, seq, on_day, amount_kobo, what_for, state, told_at, pay_at, try_until, next_at)
				VALUES ($1, $2, $3, $4, 0, $5, $6, $7, 'told', $8, $8, $9, now())`, d, a.Tenant, id, person, joined, n, g.For, now, now.Add(bizapps.RepeatTries)); err != nil {
				return err
			}
		}
		raw, _ := json.Marshal(map[string]any{"door": "app", "agreement": bizapps.AgreementID(id), "ref": g.Ref, "amount_kobo": g.AmountKobo, "by": g.By, "every": g.Every, "step_up": method})
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'app', 'app.agreed', $2, $3)`, a.Tenant, g.Customer, raw)
		return err
	}); err != nil {
		return err
	}
	if first != nil {
		if err := s.doRepeat(ctx, a.Tenant, *first); err != nil {
			s.warn("apps: the first payment of a repeated one; tried again soon", "tenant", a.Tenant, "id", *first, "err", err)
		}
	}
	s.background(ctx, "app agreed", func(ctx context.Context) { s.tellAgreements(ctx, a.Tenant, id) })
	return nil
}

var errAgreedBefore = refusePay(http.StatusConflict, "closed", "That was answered already.")

// setAgreementLook has the round look at an agreement when nothing else of
// it does: to tell of a new price, as it starts, and after its last day.
func setAgreementLook(ctx context.Context, tx pgx.Tx, g *agreementRow) error {
	var at *time.Time
	if g.By == bizapps.ByAsk {
		t := dayAt(g.Ends(*g.Joined).AddDate(0, 0, 1), 0)
		at = &t
	}
	if g.SayKept {
		t := time.Now()
		at = &t
	}
	if g.Price != nil {
		t := g.priceStarts()
		if g.PriceTold == nil {
			t = time.Now() // the person is told of it first
		}
		if at == nil || t.Before(*at) {
			at = &t
		}
	}
	_, err := tx.Exec(ctx, `UPDATE app_agreements SET look_at = $2 WHERE id = $1`, g.ID, at)
	return err
}

// --- it ends ---

// endAgreementsTx ends the agreements cond names ($2 on are its own), with
// every payment of them not yet on its way; those only asked for are let go
// when the app is. The company is told, but of what it did itself.
func endAgreementsTx(ctx context.Context, tx pgx.Tx, why, cond string, args ...any) error {
	all := append([]any{why}, args...)
	rows, err := tx.Query(ctx, `UPDATE app_agreements SET state = 'ended', ended_at = now(), ended_why = $1, look_at = NULL WHERE state = 'active' AND `+cond+` RETURNING id`, all...)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	if why == bizapps.EndedRemoved || why == bizapps.EndedClosed {
		if _, err := tx.Exec(ctx, `UPDATE app_agreements SET state = 'cancelled' WHERE $1::text <> '' AND state = 'asked' AND `+cond, all...); err != nil {
			return err
		}
	}
	if len(ids) == 0 {
		return nil
	}
	const open = `agreement_id = ANY ($1) AND closed_at IS NULL AND state IN ('planned', 'told', 'unpaid', 'skipped')`
	if _, err := letAppPayGo(ctx, tx, `id IN (SELECT payment_id FROM app_agreement_payments WHERE `+open+`)`, ids); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET state = CASE WHEN state = 'skipped' THEN state ELSE 'cancelled' END, closed_at = now(), next_at = NULL WHERE `+open, ids); err != nil {
		return err
	}
	if why == bizapps.EndedCompany || why == bizapps.EndedClosed {
		return nil
	}
	_, err = tx.Exec(ctx, `INSERT INTO app_agreement_events (id, tenant_id, agreement_id, what, why, amount_kobo) SELECT gen_random_uuid(), tenant_id, id, 'ended', $2, amount_kobo FROM app_agreements WHERE id = ANY ($1)`, ids, why)
	return err
}

// sayAgreementTx has the company told something of an agreement; d is the
// payment it is about.
func sayAgreementTx(ctx context.Context, tx pgx.Tx, g *agreementRow, what, why string, d *repeatRow) error {
	amount := g.AmountKobo
	var on *time.Time
	var ref *string
	if d != nil {
		amount, on, ref = d.Amount, &d.On, d.Ref
	}
	_, err := tx.Exec(ctx, `INSERT INTO app_agreement_events (id, tenant_id, agreement_id, what, why, amount_kobo, on_day, payment_ref) VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8)`,
		uuid.Must(uuid.NewV7()), g.Tenant, g.ID, what, why, amount, on, ref)
	return err
}

// --- telling the company ---

// tellAgreements tells a company what waits to be told of one agreement,
// now; what it cannot, the round does.
func (s *Server) tellAgreements(ctx context.Context, tenant, agreement uuid.UUID) {
	for range 4 {
		var id uuid.UUID
		err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT id FROM (SELECT id, next_at FROM app_agreement_events WHERE agreement_id = $1 AND next_at IS NOT NULL ORDER BY n LIMIT 1) e WHERE next_at <= now()`, agreement).Scan(&id)
		})
		if err == nil {
			err = s.tellAgreement(ctx, tenant, id)
		} else if errors.Is(err, pgx.ErrNoRows) {
			return
		}
		if err != nil {
			s.warn("apps: telling a company of a repeated payment; tried again soon", "tenant", tenant, "err", err)
			return
		}
	}
}

// tellAgreement tells a company one thing that became of an agreement, if
// it is due; until it answers.
func (s *Server) tellAgreement(ctx context.Context, tenant, id uuid.UUID) error {
	ctx = context.WithoutCancel(ctx)
	var g agreementRow
	var a *personApp
	var conn *appConnRow
	var cust bizapps.Customer
	e := bizapps.Agreement{}
	var on *time.Time
	var tries int
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var agreement uuid.UUID
		err := tx.QueryRow(ctx, `SELECT agreement_id, what, COALESCE(why, ''), amount_kobo, on_day, COALESCE(payment_ref, ''), created_at, tries FROM app_agreement_events WHERE id = $1 AND tenant_id = $2 AND next_at <= now() FOR UPDATE SKIP LOCKED`, id, tenant).
			Scan(&agreement, &e.What, &e.Why, &e.AmountKobo, &on, &e.PaymentRef, &e.At, &tries)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app_agreement_events SET tries = tries + 1, next_at = now() + $2::interval WHERE id = $1`, id, appTellHold.String()); err != nil {
			return err
		}
		if g, err = scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = $1`, agreement)); err != nil {
			return err
		}
		if a, err = liveAppTx(ctx, tx, tenant, g.Customer); errors.Is(err, pgx.ErrNoRows) {
			a = nil
		} else if err != nil {
			return err
		}
		if cust, err = s.appCustomerLeft(ctx, tx, tenant, g.Customer, g.Language); err != nil {
			return err
		}
		conn, err = loadAppConn(ctx, tx, tenant)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // told, or another server is telling it
	}
	if err != nil {
		return err
	}
	done := func(trouble any) error {
		return s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE app_agreement_events SET next_at = NULL, trouble = $2, told_at = CASE WHEN $2::text IS NULL THEN now() END WHERE id = $1`, id, trouble)
			return err
		})
	}
	if a == nil || a.Doc.Connection == nil {
		return done(nil) // no system to tell: its page says it
	}
	e.ID, e.Ref, e.Plan, e.At = bizapps.AgreementID(g.ID), g.Ref, g.Plan, e.At.UTC()
	if g.EndsOn != nil {
		e.Last = dayOut(*g.EndsOn)
	}
	if on != nil {
		e.On = dayOut(*on)
	}
	_, t, err := s.sendApp(ctx, a, conn, bizapps.Call{ID: bizapps.RequestID(id, false), Timeout: bizapps.CommandTimeout,
		Request: bizapps.Request{Kind: bizapps.KindAgreement, Customer: cust, Channel: "app", Mode: bizapps.ModeLive, Agreement: &e}}, false)
	switch {
	case err != nil:
		return err
	case t == nil, t.Kind == bizapps.Nonsense:
		return done(nil) // it has it, whatever it said to it
	case time.Since(e.At) >= bizapps.PayTellFor:
		return done(cutRunes(t.Why, 500))
	}
	return s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app_agreement_events SET next_at = now() + $2::interval, trouble = $3 WHERE id = $1`, id, bizapps.PayTellAfter(tries+1).String(), cutRunes(t.Why, 500))
		return err
	})
}
