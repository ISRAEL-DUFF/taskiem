package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// Business apps, paying (docs/spec/business-apps.md §14, phase A3;
// docs/contracts/app-v1.md, "Being paid"). A company's system answers pay;
// the person pays on Taskiem's own payment screen, from their wallet as any
// order or invoice is paid (you_pays.go, kind app) or into an account
// number made for this one payment; and the company is told, under one
// number, until it answers.
//
// The money and the telling are two things. That the money came is written
// in the same transaction as the company's line of money in; telling the
// company is a column of that row (tell_next_at), read by a round every 15
// seconds. So a server stopped at any point between paid and told loses
// nothing, and a company that hears the same number twice answers as it did
// the first time.

// appPayOut is a payment on its card.
type appPayOut struct {
	ID         uuid.UUID `json:"id"`
	AmountKobo int64     `json:"amount_kobo"`
	For        string    `json:"for"`
	// To is the company's registered name, as Taskiem's people checked it.
	To    string    `json:"to"`
	Until time.Time `json:"until"`
	// FromWallet: the person's own Taskiem wallet can pay it now.
	FromWallet bool       `json:"from_wallet,omitempty"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	// How: wallet or transfer. Payment is the person's own payment, for its
	// receipt (wallet only).
	How     string     `json:"how,omitempty"`
	Payment *uuid.UUID `json:"payment,omitempty"`
	// Late: it came after the time was over, or after a Not now.
	Late bool `json:"late,omitempty"`
	// BackKobo is what was sent back of it.
	BackKobo int64 `json:"back_kobo,omitempty"`
	// Inside a business (business_apps_inside_pay.go): MayPay is whether who
	// reads the card may pay from its wallet, AskedBy who asked the app,
	// PaidBy who sent the payment, WaitsFor the owners it waits for, and
	// ApprovedBy the one who approved it.
	Shop       bool     `json:"shop,omitempty"`
	MayPay     bool     `json:"may_pay,omitempty"`
	AskedBy    string   `json:"asked_by,omitempty"`
	PaidBy     string   `json:"paid_by,omitempty"`
	WaitsFor   []string `json:"waits_for,omitempty"`
	ApprovedBy string   `json:"approved_by,omitempty"`
}

// askToPay draws a payment a company's system asked for, and keeps it.
func (s *Server) askToPay(ctx context.Context, a *personApp, j *appJob, res bizapps.Result, card appCard) (appCard, error) {
	p := res.Reply.Pay
	wrong := func(why string) (appCard, error) {
		return s.settleApp(ctx, a, j, res, &bizapps.Trouble{Kind: bizapps.Nonsense, Why: why}, card)
	}
	if j.home {
		return wrong("the home card asked to be paid; ask in a command the person chose")
	}
	if _, _, ok, err := s.youPaysWalletOf(ctx, a.Tenant); err != nil {
		return card, err
	} else if !ok {
		return wrong("it asked to be paid, and your business has no Taskiem wallet to be paid into. Open one under Receive money")
	}
	now := time.Now()
	id, until := uuid.Must(uuid.NewV7()), p.Until(now).UTC()
	j.turn = max(j.turn, 1)
	var ans *bizapps.Answer
	if res.Reply.Answer != nil {
		// Beside a payment there is only paying it, or not.
		x := *res.Reply.Answer
		x.Buttons = nil
		ans = &x
	}
	paid := false
	var let []uuid.UUID
	err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		if err := lockAppPayRef(ctx, tx, a.Tenant, j.cust.ID, p.Ref); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_payments WHERE tenant_id = $1 AND customer_id = $2 AND ref = $3 AND state = 'paid')`, a.Tenant, j.cust.ID, p.Ref).Scan(&paid); err != nil || paid {
			return err
		}
		var err error
		if let, err = letAppPayGo(ctx, tx, `tenant_id = $1 AND customer_id = $2 AND ref = $3`, a.Tenant, j.cust.ID, p.Ref); err != nil {
			return err
		}
		// Let go while it was being asked (the app removed): nothing to pay.
		var gone bool
		if err := tx.QueryRow(ctx, `SELECT state = 'cancelled' OR person_id IS NULL FROM app_requests WHERE id = $1 FOR UPDATE`, j.id).Scan(&gone); err != nil {
			return err
		} else if gone {
			return errAppNotAdded
		}
		if _, err := tx.Exec(ctx, `INSERT INTO app_payments (id, tenant_id, person_id, customer_id, request_id, turn, command, language, ref, what_for, amount_kobo, until)
			SELECT $1, $2, person_id, $3, id, $4, $5, $6, $7, $8, $9, $10 FROM app_requests WHERE id = $11`,
			id, a.Tenant, j.cust.ID, j.turn+1, j.cmd.Name, cmp.Or(j.cust.Language, "en"), p.Ref, p.For, p.AmountKobo, until, j.id); err != nil {
			return err
		}
		var body map[string]any // its photo is found there
		if ans != nil {
			var err error
			if body, err = s.sealAppBody(ctx, tx, a.Tenant, j.cust.ID, bizapps.Reply{Answer: ans}); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `UPDATE app_requests SET state = 'paying', answer = $4, needs = NULL, needs_at = now(), wait_until = NULL, turn = $2, took_ms = $3, trouble = NULL, why = NULL, ended_at = NULL WHERE id = $1`,
			j.id, j.turn, res.Took.Milliseconds(), body)
		return err
	})
	if err != nil {
		return card, err
	}
	s.wakeLetGo(ctx, a.Tenant, let)
	if paid {
		return wrong("it asked to be paid for " + p.Ref + ", which this person has paid. Give each payment a number of its own")
	}
	card.View, card.State, card.Turn, card.Answer, card.Help = "pay", "asked", 0, ans, &a.Doc.Help
	if a.Held {
		card.State = "held"
	}
	card.Pay = a.payOut(id, p.AmountKobo, p.For, until)
	return card, nil
}

func (a *personApp) payOut(id uuid.UUID, amount int64, what string, until time.Time) *appPayOut {
	return &appPayOut{ID: id, AmountKobo: amount, For: what, To: cmp.Or(strOr(a.CheckedAs), a.Business), Until: until.UTC()}
}

// lockAppPayRef has one thing at a time done about a company's own number
// for one person.
func lockAppPayRef(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customer, ref string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "app-pay:"+tenant.String()+":"+customer+":"+ref)
	return err
}

// letAppPayGo closes what waits to be paid, where cond says, with the
// requests they came from; those a workflow waits for are given, to wake it
// (wakeLetGo).
func letAppPayGo(ctx context.Context, tx pgx.Tx, cond string, args ...any) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `WITH gone AS (UPDATE app_payments SET state = 'cancelled' WHERE state = 'asked' AND `+cond+` RETURNING id, request_id, run_id),
		done AS (UPDATE app_requests SET state = 'cancelled', ended_at = now() WHERE id IN (SELECT request_id FROM gone) AND state = 'paying')
		SELECT id FROM gone WHERE run_id IS NOT NULL`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

// --- paying it from the wallet (you_pays.go) ---

// errPaysTheirs: of a business, somebody else asked for it. What they, or an
// owner, made ready of it stays (youPaysFresh).
var errPaysTheirs = refusePay(http.StatusForbidden, "not_yours", "Only who asked for this, or an owner, can pay it.")

// youPaysApp is a payment an app the person added asked for.
type youPaysApp struct {
	PaymentID uuid.UUID `json:"payment_id"`
	// agreed: it is one of a repeated payment they agreed to, made by the
	// round (person_apps_repeat.go) and by nobody else.
	agreed bool
}

func youAppKey(id uuid.UUID) string { return "app:" + id.String() }

// youPaysAppOf is what an app asked the person to pay: to the company's
// Taskiem wallet, never to an account the company names.
func (s *Server) youPaysAppOf(ctx context.Context, person uuid.UUID, in youPaysApp, noWallet bool) (youPaysTarget, error) {
	t := youPaysTarget{kind: "app", reference: in.PaymentID.String(), key: youAppKey(in.PaymentID)}
	var tenant uuid.UUID
	var state, what string
	var until time.Time
	var run *uuid.UUID
	var agreed bool
	var by *uuid.UUID
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT y.tenant_id, y.state, y.what_for, y.until, y.run_id, y.amount_kobo, p.day_limit_kobo, y.agreement_id IS NOT NULL, (SELECT r.asked_by FROM app_requests r WHERE r.id = y.request_id) FROM app_payments y
			JOIN person_apps p ON p.person_id = y.person_id AND p.tenant_id = y.tenant_id WHERE y.id = $1 AND y.person_id = $2`, in.PaymentID, person).
			Scan(&tenant, &state, &what, &until, &run, &t.amount, &t.dayLimit, &agreed, &by)
	}); err != nil {
		return t, err // none of theirs, or its app removed: not found
	}
	if agreed != in.agreed {
		return t, errPaysNotFound
	}
	if at := appInsideOf(ctx); at != nil && !at.owner {
		// Of a business: who asked for it pays it, or an owner.
		if !at.uses(tenant) {
			return t, errAppNotYours
		}
		if by != nil && *by != at.user {
			return t, errPaysTheirs
		}
	}
	over := time.Now().After(until)
	if run != nil && state == "asked" && !over {
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			var err error
			over, err = appRunOver(ctx, tx, *run)
			return err
		}); err != nil {
			return t, err
		}
	}
	apps, err := s.personApps(ctx, person)
	if err != nil {
		return t, err
	}
	var a *personApp
	for i := range apps {
		if apps[i].Tenant == tenant {
			a = &apps[i]
		}
	}
	switch {
	case a == nil:
		return t, errPaysNotFound
	case state == "paid":
		return t, errPaysPaid
	case state != "asked":
		return t, refusePays(http.StatusConflict, "closed", "you.pays.app_gone", "app", a.Doc.Name)
	case over:
		return t, refusePays(http.StatusConflict, "closed", "you.pays.app_over", "app", a.Doc.Name)
	case a.Status != "live":
		return t, refusePays(http.StatusConflict, "area_off", "you.pays.app_off", "app", a.Doc.Name)
	case a.Held:
		return t, refusePays(http.StatusConflict, "area_off", "you.pays.app_held", "app", a.Doc.Name)
	}
	t.business, t.title = &tenant, clipRunes(what+", "+a.Doc.Name, 200)
	t.note = clipRunes(t.title, 80)
	t.app = a.Doc.Name
	if !noWallet {
		number, bank, ok, err := s.youPaysWalletOf(ctx, tenant)
		if err != nil {
			return t, err
		}
		if ok {
			t.number, t.bank, t.wallet = number, bank, true
			return t, nil
		}
	}
	return t, refusePays(http.StatusConflict, "no_account", "you.pays.app_wallet", "app", a.Doc.Name)
}

// youAppDayTx refuses a payment to an app over the most the person lets it
// be paid in a day, in their money space's scope: with what they paid it
// today, this one aside.
func youAppDayTx(ctx context.Context, tx pgx.Tx, payment, business uuid.UUID, app string, amount, limit int64) error {
	var today int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(p.amount_kobo), 0) FROM you_pays y JOIN payments p ON p.id = y.payment_id
		WHERE y.kind = 'app' AND y.business_id = $1 AND p.id <> $2 AND p.status IN ('sending', 'waiting_ok', 'paid', 'unknown')
		AND p.confirmed_at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'`, business, payment).Scan(&today); err != nil {
		return err
	}
	if today+amount <= limit {
		return nil
	}
	return refusePays(http.StatusConflict, "app_day_limit", "you.pays.app_day", "app", app, "limit", invoicing.Naira(limit), "today", invoicing.Naira(today))
}

// youAppFitsTx is youAppDayTx of a payment being confirmed; nil when it is
// not to an app.
func youAppFitsTx(ctx context.Context, tx pgx.Tx, x payment) error {
	var business *uuid.UUID
	var limit *int64
	var title string
	err := tx.QueryRow(ctx, `SELECT business_id, day_limit_kobo, title FROM you_pays WHERE payment_id = $1 AND kind = 'app'`, x.ID).Scan(&business, &limit, &title)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (business == nil || limit == nil) {
		return nil
	}
	if err != nil {
		return err
	}
	name := title[strings.LastIndex(title, ", ")+1:]
	return youAppDayTx(ctx, tx, x.ID, *business, strings.TrimSpace(name), x.AmountKobo, *limit)
}

// --- the money came ---

// appPayRow is a payment as it is kept.
type appPayRow struct {
	ID       uuid.UUID
	Tenant   uuid.UUID
	Person   *uuid.UUID
	Customer string
	Request  uuid.UUID
	Turn     int
	Command  string
	Language string
	Ref      string
	For      string
	Amount   int64
	State    string
	Until    time.Time
	PaidAt   *time.Time
	Paid     *int64
	How      *string
	Entry    *uuid.UUID
	Late     bool
	Tries    int
	NextAt   *time.Time
	ToldAt   *time.Time
	Alerted  *time.Time
	GaveUp   *time.Time
	// LateAt: the person and Taskiem's people were told it is not answered.
	LateAt  *time.Time
	Why     *string
	Created time.Time
	// Run is the workflow that asked for it, when one did
	// (person_apps_steps.go).
	Run *uuid.UUID
	// Agreement is the repeated payment it is one of (person_apps_repeat.go).
	Agreement *uuid.UUID
}

const appPayCols = `id, tenant_id, person_id, customer_id, request_id, turn, command, language, ref, what_for, amount_kobo, state, until, paid_at, paid_kobo, paid_how, entry_id, late,
	tell_tries, tell_next_at, told_at, alerted_at, gave_up_at, why, created_at, run_id, late_at, agreement_id`

func scanAppPay(row pgx.Row) (appPayRow, error) {
	var y appPayRow
	err := row.Scan(&y.ID, &y.Tenant, &y.Person, &y.Customer, &y.Request, &y.Turn, &y.Command, &y.Language, &y.Ref, &y.For, &y.Amount, &y.State, &y.Until, &y.PaidAt, &y.Paid, &y.How, &y.Entry, &y.Late,
		&y.Tries, &y.NextAt, &y.ToldAt, &y.Alerted, &y.GaveUp, &y.Why, &y.Created, &y.Run, &y.LateAt, &y.Agreement)
	return y, err
}

// appPaidTx counts money that came for a payment an app asked for, in the
// company's scope, once for each line of its money log: the payment is
// paid, and the company is due to be told, in this transaction. Money that
// came a second time, or short, goes back. payer is the person's own
// payment, when their wallet made it.
func (s *Server) appPaidTx(ctx context.Context, tx pgx.Tx, tenant, id, entry uuid.UUID, amount int64, how string, payer *uuid.UUID) (string, error) {
	if err := moneylog.LockEntry(ctx, tx, entry); err != nil {
		return "", err
	}
	y, err := scanAppPay(tx.QueryRow(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE id = $1 AND tenant_id = $2`, id, tenant))
	if err != nil {
		return "", err
	}
	if err := lockAppPayRef(ctx, tx, tenant, y.Customer, y.Ref); err != nil {
		return "", err
	}
	if y.Agreement != nil { // before its payment, as everything that changes both does
		if _, err := tx.Exec(ctx, `SELECT 1 FROM app_agreements WHERE id = $1 FOR UPDATE`, *y.Agreement); err != nil {
			return "", err
		}
	}
	if y, err = scanAppPay(tx.QueryRow(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE id = $1 FOR UPDATE`, id)); err != nil {
		return "", err
	}
	var going, twice bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_payment_refunds WHERE tenant_id = $1 AND entry_id = $2),
		EXISTS (SELECT 1 FROM app_payments WHERE tenant_id = $1 AND customer_id = $3 AND ref = $4 AND state = 'paid')`, tenant, entry, y.Customer, y.Ref).Scan(&going, &twice); err != nil {
		return "", err
	}
	if going || y.Entry != nil && *y.Entry == entry {
		return "counted", nil // heard again
	}
	now := time.Now()
	over, err := appRunLate(ctx, tx, y, now)
	if err != nil {
		return "", err
	}
	reason := ""
	switch {
	case twice:
		reason = "twice"
	case amount < y.Amount:
		reason = "wrong_amount"
	case over:
		reason = "late"
	}
	if reason != "" {
		if _, err := matching.ExplainTx(ctx, tx, tenant, entry, matching.Explain{Reason: matching.ReasonNotOurs, Note: cutRunes(map[string]string{"twice": "Paid twice in your app: ", "wrong_amount": "Less than your app asked for: ", "late": "Paid too late in your app: "}[reason]+y.For, 120)}, "system:app", now); err != nil {
			return "", err
		}
		_, err := tx.Exec(ctx, `INSERT INTO app_payment_refunds (id, tenant_id, payment_id, ref, amount_kobo, entry_id, reason) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			uuid.Must(uuid.NewV7()), tenant, id, "taskiem:"+entry.String(), amount, entry, reason)
		return "counted", err
	}
	late := y.State != "asked" || now.After(y.Until)
	if _, err := tx.Exec(ctx, `UPDATE app_payments SET state = 'paid', paid_at = now(), paid_kobo = $2, paid_how = $3, entry_id = $4, payer_payment = $5, late = $6, tell_next_at = now() WHERE id = $1`,
		id, amount, how, entry, payer, late); err != nil {
		return "", err
	}
	if y.Agreement != nil {
		if err := s.repeatPaidTx(ctx, tx, y); err != nil {
			return "", err
		}
	}
	// Another asked for under the same number since: paid with this one.
	if _, err := letAppPayGo(ctx, tx, `tenant_id = $1 AND customer_id = $2 AND ref = $3`, tenant, y.Customer, y.Ref); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'paying', ended_at = NULL WHERE id = $1 AND state = 'cancelled'`, y.Request); err != nil {
		return "", err
	}
	if _, err := matching.ExplainTx(ctx, tx, tenant, entry, matching.Explain{Reason: matching.ReasonSale, Note: cutRunes("Paid in your app: "+y.For+" ("+y.Ref+")", 120)}, "system:app", now); err != nil {
		return "", err
	}
	raw, _ := json.Marshal(map[string]any{"door": "app", "customer": y.Customer, "payment": bizapps.PaymentID(id), "amount_kobo": amount, "how": how})
	_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'app', 'app.paid', $2, $3)`, tenant, y.Customer, raw)
	return "counted", err
}

// appMoneyIn counts money that came by transfer into a payment's own
// account number (matching.Matcher.AppPaid).
func (s *Server) appMoneyIn(ctx context.Context, tenant, id, entry uuid.UUID, amount int64) error {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if _, err := s.appPaidTx(ctx, tx, tenant, id, entry, amount, "transfer", nil); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE customer_invoice_accounts SET status = 'paid', updated_at = now() WHERE tenant_id = $1 AND app_payment_id = $2 AND status = 'open'`, tenant, id)
		return err
	}); err != nil {
		return err
	}
	s.background(ctx, "app paid", func(ctx context.Context) { s.tellAppPaidNow(ctx, tenant, id) })
	return nil
}

// appReceived is a payment the invoices' checker found in a payment's own
// account number: its line written, as the provider's own event would.
func (s *Server) appReceived(ctx context.Context, tenant, id uuid.UUID, r invoicing.Received) error {
	if s.Invoices == nil || s.Invoices.MoneyLog == nil {
		return nil // counted when the provider's event is heard and matched
	}
	var entry uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		entry, _, err = s.Invoices.MoneyLog.RecordTx(ctx, tx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: r.Connection,
			Reference: r.PaymentID, Event: "payment.received", AmountKobo: &r.AmountKobo, Source: "lookup"})
		return err
	}); err != nil {
		return err
	}
	return s.appMoneyIn(ctx, tenant, id, entry, r.AmountKobo)
}

// --- telling the company ---

// appTellHold is how long one telling holds a payment: longer than a
// company's system is waited for, so two servers never tell it together.
const appTellHold = bizapps.CommandTimeout + 15*time.Second

// RunAppMoney tells companies of payments they have not answered for, and
// sends back what goes back; how many it dealt with.
func (s *Server) RunAppMoney(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT what, tenant_id, id FROM taskiem_app_money_due(50)`)
	if err != nil {
		return 0, err
	}
	type due struct {
		What       string
		Tenant, ID uuid.UUID
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return 0, err
	}
	// Each on its own, a few together: one company that is slow holds up
	// nobody else's.
	errs := make([]error, len(list))
	lane := make(chan struct{}, 8)
	done := make(chan struct{})
	for i, d := range list {
		go func() {
			lane <- struct{}{}
			defer func() { <-lane; done <- struct{}{} }()
			switch d.What {
			case "tell":
				errs[i] = s.tellAppPaid(ctx, d.Tenant, d.ID)
			case "hold":
				errs[i] = s.lookAppHold(ctx, d.Tenant)
			case "repeat":
				errs[i] = s.doRepeat(ctx, d.Tenant, d.ID)
			case "over":
				errs[i] = s.lookAgreement(ctx, d.Tenant, d.ID)
			case "event":
				errs[i] = s.tellAgreement(ctx, d.Tenant, d.ID)
			default:
				errs[i] = s.sendAppRefund(ctx, d.Tenant, d.ID)
			}
			if errs[i] != nil {
				s.warn("apps: a payment, tried again later", "what", d.What, "tenant", d.Tenant, "id", d.ID, "err", errs[i])
			}
		}()
	}
	for range list {
		<-done
	}
	return len(list), errors.Join(errs...)
}

// tellAppPaidNow is tellAppPaid for the moment it was paid; what it cannot
// do, the round does.
func (s *Server) tellAppPaidNow(ctx context.Context, tenant, id uuid.UUID) {
	if err := s.tellAppPaid(ctx, tenant, id); err != nil {
		s.warn("apps: telling a company it was paid; tried again soon", "tenant", tenant, "id", id, "err", err)
	}
}

// tellAppPaid tells a company of one payment, if it is due to be told.
func (s *Server) tellAppPaid(ctx context.Context, tenant, id uuid.UUID) error {
	ctx = context.WithoutCancel(ctx)
	var y appPayRow
	var a *personApp
	var conn *appConnRow
	cust := bizapps.Customer{}
	var on *time.Time // of a repeated payment, its day
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		if y, err = scanAppPay(tx.QueryRow(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE id = $1 AND tenant_id = $2 AND state = 'paid' AND told_at IS NULL AND gave_up_at IS NULL AND tell_next_at <= now()
			FOR UPDATE SKIP LOCKED`, id, tenant)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app_payments SET tell_tries = tell_tries + 1, tell_next_at = now() + $2::interval WHERE id = $1`, id, appTellHold.String()); err != nil {
			return err
		}
		if a, err = liveAppTx(ctx, tx, tenant, y.Customer); errors.Is(err, pgx.ErrNoRows) {
			a = nil // no app of theirs any more: told to nobody, and alerted
		} else if err != nil {
			return err
		}
		// Whose it is by the company's own number for it (ref), and the id it
		// knows them by; no more, and whether they still have the app or not.
		if cust, err = s.appCustomerLeft(ctx, tx, tenant, y.Customer, y.Language); err != nil {
			return err
		}
		if y.Agreement != nil {
			if err := tx.QueryRow(ctx, `SELECT on_day FROM app_agreement_payments WHERE payment_id = $1`, id).Scan(&on); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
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
	if y.Run != nil {
		return s.tellAppRunPaid(ctx, y)
	}
	var res bizapps.Result
	t := &bizapps.Trouble{Kind: bizapps.Down, Why: "there is no live app to tell"}
	if a != nil && a.Doc.Connection == nil && y.Agreement != nil {
		// A company with no system reads it on its page; there is nobody to
		// tell.
		return s.appPaidTold(ctx, y, a, res)
	}
	if a != nil {
		q := bizapps.Request{Kind: bizapps.KindPaid, Command: y.Command, Turn: y.Turn, First: bizapps.RequestID(y.Request, false), Customer: cust, Channel: "app", Mode: bizapps.ModeLive, Paid: y.told()}
		if y.Agreement != nil {
			// A request of its own, not a turn of one the person made.
			q.Turn, q.First, q.Paid.Agreement = 0, "", bizapps.AgreementID(*y.Agreement)
			if on != nil {
				q.Paid.On = on.Format(time.DateOnly)
			}
		}
		if res, t, err = s.sendApp(ctx, a, conn, bizapps.Call{ID: bizapps.TurnID(y.Request, false, y.Turn), Timeout: bizapps.CommandTimeout, Request: q}, false); err != nil {
			t = &bizapps.Trouble{Kind: bizapps.Down, Why: "it could not be told just now"}
			s.warn("apps: telling a company it was paid", "tenant", tenant, "id", id, "err", err)
		}
	}
	if t != nil {
		return s.appPaidUntold(ctx, y, a, t)
	}
	return s.appPaidTold(ctx, y, a, res)
}

// appCustomerLeft is a customer as the company knows them, whether they
// still have its app or not: its own id for them, and the account they
// brought.
func (s *Server) appCustomerLeft(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customer, language string) (bizapps.Customer, error) {
	cust := bizapps.Customer{ID: customer, Language: language}
	var env map[string]any
	var tie appTie
	if err := tx.QueryRow(ctx, `SELECT account FROM app_customers WHERE tenant_id = $1 AND customer_id = $2`, tenant, customer).Scan(&env); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return cust, err
	}
	if env != nil && s.openSealed(ctx, tx, tenant, env, &tie) {
		cust.Account = tie.Account
	}
	return cust, nil
}

func (y *appPayRow) told() *bizapps.Paid {
	return &bizapps.Paid{Ref: y.Ref, Payment: bizapps.PaymentID(y.ID), AmountKobo: *y.Paid, At: y.PaidAt, Late: y.Late}
}

// appPaidTold keeps what a company said to a payment.
func (s *Server) appPaidTold(ctx context.Context, y appPayRow, a *personApp, res bizapps.Result) error {
	first := false
	if err := s.tenantTx(ctx, y.Tenant, func(tx pgx.Tx) error {
		var why any
		if res.Reply.Wait != nil {
			why = res.Reply.Wait.Text
		}
		tag, err := tx.Exec(ctx, `UPDATE app_payments SET told_at = now(), why = $2 WHERE id = $1 AND told_at IS NULL`, y.ID, why)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		first = true
		return s.keepAppPaidAnswer(ctx, tx, y, res.Reply, res.Took)
	}); err != nil || !first {
		return err
	}
	s.appHeard(ctx, y.Tenant)
	// They were told it was being checked, or paid by transfer from another
	// app and went away: told now.
	if y.Person != nil && y.Agreement == nil && (deref(y.How) == "transfer" || time.Since(*y.PaidAt) > bizapps.PayChecking) {
		s.tellPayer(ctx, y.Tenant, *y.Person, y.Request, a.Doc.Name+" answered you", "Open Taskiem to read it.", "app:"+a.Handle)
	}
	if y.Person != nil {
		s.chatRequestLater(ctx, *y.Person, y.Tenant, y.Request, "")
	}
	return nil
}

// keepAppPaidAnswer ends the request a payment came from with what the
// company said once it was paid; or has it wait for the answer it promised.
func (s *Server) keepAppPaidAnswer(ctx context.Context, tx pgx.Tx, y appPayRow, reply bizapps.Reply, took time.Duration) error {
	var state string
	if err := tx.QueryRow(ctx, `SELECT state FROM app_requests WHERE id = $1 FOR UPDATE`, y.Request).Scan(&state); errors.Is(err, pgx.ErrNoRows) || err == nil && state != "paying" {
		return nil
	} else if err != nil {
		return err
	}
	j := &appJob{id: y.Request, turn: y.Turn, cust: bizapps.Customer{ID: y.Customer}}
	if reply.Wait != nil {
		at := reply.Wait.Until(time.Now()).UTC()
		return s.keepNeedTx(ctx, tx, y.Tenant, j, "waiting", appNeeds{}, &at, took)
	}
	end := "done"
	if reply.Sorry != nil {
		end = "sorry"
	}
	return s.keepAppAnswer(ctx, tx, y.Tenant, j, end, reply, nil, took)
}

// appPaidUntold has a payment told again later; and, as it goes on, the
// company's own people, then the person and Taskiem's, told that it was not
// answered, and payments to it held (§14.2; person_apps_hold.go).
func (s *Server) appPaidUntold(ctx context.Context, y appPayRow, a *personApp, t *bizapps.Trouble) error {
	since := time.Since(*y.PaidAt)
	alert, late, over := since >= bizapps.PayAlert && y.Alerted == nil, since >= bizapps.PayLate && y.LateAt == nil, since >= bizapps.PayTellFor
	next := time.Now().Add(bizapps.PayTellAfter(y.Tries + 1))
	for _, by := range []time.Duration{bizapps.PayAlert, bizapps.PayHoldAfter, bizapps.PayLate, bizapps.PayTellFor} {
		if at := y.PaidAt.Add(by); at.After(time.Now()) && at.Before(next) {
			next = at
		}
	}
	name := "The company"
	if a != nil {
		name = a.Doc.Name
	}
	if late {
		// Before it is written that they were told, so that a server stopped in between raises it
		// the next time (one alarm a payment).
		if err := moneywatch.Raise(ctx, s.Store.Pool, moneywatch.Alarm{Kind: moneywatch.AppUntold, Ref: y.ID.String(), Tenant: &y.Tenant, AmountKobo: y.Paid,
			Detail: map[string]string{"app": name, "payment": bizapps.PaymentID(y.ID), "company_ref": y.Ref, "why": cutRunes(t.Why, 200)}}); err != nil {
			return err
		}
	}
	mine := false
	if err := s.tenantTx(ctx, y.Tenant, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE app_payments SET tell_next_at = $2, why = $3, alerted_at = CASE WHEN $4 THEN now() ELSE alerted_at END, gave_up_at = CASE WHEN $5 THEN now() END, late_at = CASE WHEN $6 THEN now() ELSE late_at END WHERE id = $1 AND told_at IS NULL AND gave_up_at IS NULL`,
			y.ID, next, cutRunes(t.Why, 500), alert, over, late)
		mine = err == nil && tag.RowsAffected() > 0
		return err
	}); err != nil || !mine {
		return err
	}
	amount := invoicing.Naira(*y.Paid)
	if alert {
		s.tellOwnersAt(ctx, y.Tenant, "A payment in your app is not answered", fmt.Sprintf("%s for %s (%s) is in your wallet, and your system has not said it has it: %s. We keep asking.", amount, y.For, y.Ref, t.Why), "/app?tab=payments")
	}
	if since >= bizapps.PayHoldAfter {
		if err := s.lookAppHold(ctx, y.Tenant); err != nil {
			return err
		}
	}
	if late && y.Person != nil {
		s.tellPayer(ctx, y.Tenant, *y.Person, y.Request, name+" has not confirmed your payment", "It has your money, and we keep asking it. Open Taskiem for your receipt, or talk to "+name+".", "app-pay:"+y.ID.String())
		s.chatRequestLater(ctx, *y.Person, y.Tenant, y.Request, "")
	}
	return nil
}

// declineApp is Not now: nothing is paid, and the company is told.
func (s *Server) declineApp(ctx context.Context, who appWho, a *personApp, req uuid.UUID) error {
	var y appPayRow
	var conn *appConnRow
	busy, err := s.appPayBusy(ctx, who, req)
	if err != nil {
		return err
	}
	if busy {
		// Inside a business it may only wait for an owner's OK: taken back.
		if back, err := s.withdrawAppPay(ctx, who, req); err != nil {
			return err
		} else if back {
			busy = false
		}
	}
	if busy {
		return customerSendErr{http.StatusConflict, "Your payment is on its way."}
	}
	if err := s.appDoorTx(ctx, who.person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
		var err error
		if y, err = scanAppPay(tx.QueryRow(ctx, `UPDATE app_payments SET state = 'declined' WHERE request_id = $1 AND state = 'asked' RETURNING `+appPayCols, req)); errors.Is(err, pgx.ErrNoRows) {
			return customerSendErr{http.StatusConflict, "That was answered already."}
		} else if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'cancelled', ended_at = now() WHERE id = $1 AND state = 'paying'`, req); err != nil {
			return err
		}
		conn, err = loadAppConn(ctx, tx, a.Tenant)
		return err
	}); err != nil {
		return err
	}
	if y.Run != nil {
		return s.wakeAppRun(ctx, a.Tenant, expansion.SignalPaid, bizapps.PaymentID(y.ID), map[string]any{"paid": false})
	}
	s.background(ctx, "app pay declined", func(ctx context.Context) {
		if _, t, err := s.sendApp(ctx, a, conn, bizapps.Call{ID: bizapps.TurnID(y.Request, false, y.Turn), Timeout: bizapps.CommandTimeout, Request: bizapps.Request{
			Kind: bizapps.KindStopped, Command: y.Command, Turn: y.Turn, First: bizapps.RequestID(y.Request, false), Customer: bizapps.Customer{ID: y.Customer, Language: y.Language}, Channel: "app", Mode: bizapps.ModeLive,
			Paid: &bizapps.Paid{Ref: y.Ref}}}, true); err != nil || t != nil {
			s.Logger.Info("apps: a company did not hear that a payment was declined; it stops waiting by itself", "tenant", a.Tenant)
		}
	})
	return nil
}

// appPayBusy says whether the payment a request asked for is on its way
// from the person's wallet, or left it.
func (s *Server) appPayBusy(ctx context.Context, who appWho, req uuid.UUID) (bool, error) {
	var id uuid.UUID
	if err := db.InPersonTx(ctx, s.Store.Pool, who.person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app_payments WHERE request_id = $1 AND person_id = $2 ORDER BY created_at DESC LIMIT 1`, req, who.person).Scan(&id)
	}); errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	busy := ""
	err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		var err error
		busy, err = youPaysBusyTx(ctx, tx, youAppKey(id))
		return err
	})
	return busy != "", err
}

// appTransferLeast is the least time a transfer is given: one that comes
// late may be sent back.
const appTransferLeast = 3 * time.Minute

// appPayTransfer is POST /v1/me/app-payments/{id}/transfer: an account
// number made for this one payment, for who pays from their bank.
func (s *Server) appPayTransfer(w http.ResponseWriter, r *http.Request) {
	ctx, who := r.Context(), s.appWhoOf(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.personFail(w, r, errAppRequestGone)
		return
	}
	t, err := s.youPaysAppOf(ctx, who.person, youPaysApp{PaymentID: id}, false)
	if err != nil {
		s.payFail(w, r, youPaysErr(err))
		return
	}
	if s.Invoices == nil || !s.limiter("app-transfer:"+who.person.String(), 10*time.Second, 6).Allow() {
		s.personFail(w, r, errAppBusy)
		return
	}
	busy := ""
	var name string
	var until time.Time
	if err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		var err error
		busy, err = youPaysBusyTx(ctx, tx, t.key)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if busy != "" {
		s.payFail(w, r, errPaysBusy)
		return
	}
	if err := db.InPersonTx(ctx, s.Store.Pool, who.person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT u.name, y.until FROM users u, app_payments y WHERE u.id = $1 AND y.id = $2`, who.person, id).Scan(&name, &until)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if time.Until(until) < appTransferLeast {
		s.personFail(w, r, customerSendErr{http.StatusConflict, "There is too little time left for a transfer. Pay from your Taskiem wallet, or ask again."})
		return
	}
	acc, err := s.Invoices.IssueForApp(ctx, *t.business, id, invoicing.AppTransfer{AmountKobo: t.amount, Description: t.note, Payer: map[string]any{"name": cmp.Or(name, "Customer")},
		Minutes: int(time.Until(until).Minutes())})
	if err != nil || !acc.Open(time.Now()) {
		if err != nil && !errors.Is(err, invoicing.ErrNoRail) && !errors.Is(err, invoicing.ErrLimit) {
			s.warn("apps: an account number for a payment", "business", t.business, "err", err)
		}
		s.personFail(w, r, customerSendErr{http.StatusConflict, "There is no account number for this just now. Pay from your Taskiem wallet, or try again later."})
		return
	}
	// The number may live longer than what it is for.
	ends := until.UTC()
	if acc.ExpiresAt != nil && acc.ExpiresAt.Before(ends) {
		ends = *acc.ExpiresAt
	}
	writeJSON(w, http.StatusOK, map[string]any{"account_number": acc.AccountNumber, "bank_name": acc.BankName, "account_name": acc.AccountName, "amount_kobo": acc.AmountKobo, "expires_at": ends})
}

// --- its card, as it stands ---

// fillAppPays puts on each card of a payment how it stands now. keep is
// told of one that ended with what the company said, to be kept so.
func (s *Server) fillAppPays(ctx context.Context, p *Principal, cards []*appCard) (map[*appCard]bool, error) {
	ended := map[*appCard]bool{}
	if len(cards) == 0 {
		return ended, nil
	}
	ids := make([]uuid.UUID, 0, len(cards))
	keys := make([]string, 0, len(cards))
	for _, c := range cards {
		ids, keys = append(ids, c.Pay.ID), append(keys, youAppKey(c.Pay.ID))
	}
	type stands struct {
		appPayRow
		req  string
		wait *time.Time
		by   *uuid.UUID
	}
	ctx, person, err := s.customerOfChat(ctx, p)
	if err != nil {
		return ended, err
	}
	names, err := s.insideNames(ctx, appWho{person: person, space: p.TenantID})
	if err != nil {
		return ended, err
	}
	now := map[uuid.UUID]stands{}
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE id = ANY ($1) AND person_id = $2`, ids, person)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (appPayRow, error) { return scanAppPay(r) })
		if err != nil {
			return err
		}
		for _, y := range list {
			x := stands{appPayRow: y}
			if err := tx.QueryRow(ctx, `SELECT state, wait_until, asked_by FROM app_requests WHERE id = $1`, y.Request).Scan(&x.req, &x.wait, &x.by); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			now[y.ID] = x
		}
		return nil
	}); err != nil {
		return ended, err
	}
	type mine struct {
		state   string
		payment uuid.UUID
		at      time.Time
	}
	own := map[string]mine{}
	if err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT target, state, payment_id, COALESCE(live_at, created_at) FROM you_pays WHERE target = ANY ($1) AND state IN ('live', 'paid')`, keys)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var m mine
			if err := rows.Scan(&k, &m.state, &m.payment, &m.at); err != nil {
				return err
			}
			own[k] = m
		}
		return rows.Err()
	}); err != nil {
		return ended, err
	}
	wallet, looked := false, false
	// Whose apps are not paid now, once one is asked.
	var held map[uuid.UUID]bool
	for _, c := range cards {
		x, ok := now[c.Pay.ID]
		m := own[youAppKey(c.Pay.ID)]
		if m.payment != uuid.Nil {
			c.Pay.Payment = &m.payment
		}
		c.Pay.FromWallet = false
		if !p.you {
			if err := s.fillAppPayInside(ctx, p, c, m.payment); err != nil {
				return ended, err
			}
			if x.by != nil {
				c.Pay.AskedBy = names[*x.by]
			}
		}
		back := ok && x.State != "paid" && s.appPayBack(ctx, x.appPayRow, c)
		switch {
		case !ok:
			c.State = "expired"
		case x.State == "paid":
			s.fillAppPaid(ctx, c, x.appPayRow, x.req, x.wait, ended)
		case back && m.state == "paid":
			c.State = "expired" // it came, and was not counted
		case m.state == "paid":
			// Out of their wallet, and not yet written down at the company's.
			c.State, c.Pay.PaidAt, c.Pay.How = "telling", &m.at, "wallet"
		case m.state == "live":
			if c.State = "paying"; len(c.Pay.WaitsFor) > 0 {
				c.State = "approval"
			}
		case x.State != "asked":
			c.State = x.State
		case time.Now().After(x.Until), x.Run != nil && s.appPayRunOver(ctx, x.appPayRow):
			c.State = "expired"
		default:
			if held == nil {
				apps, err := s.personApps(ctx, person)
				if err != nil {
					return ended, err
				}
				held = map[uuid.UUID]bool{}
				for i := range apps {
					held[apps[i].Tenant] = apps[i].Held
				}
			}
			if held[x.Tenant] {
				c.State = "held"
				continue
			}
			if c.State = "asked"; !looked {
				if looked = true; p.you {
					wallet = s.youWalletReady(ctx, person)
				} else if _, _, wallet, err = s.youPaysWalletOf(ctx, p.TenantID); err != nil {
					return ended, err
				}
			}
			c.Pay.FromWallet = wallet && (p.you || c.Pay.MayPay)
		}
	}
	return ended, nil
}

// appPayRunOver reports that the workflow that asked for a payment stopped.
func (s *Server) appPayRunOver(ctx context.Context, y appPayRow) (over bool) {
	if err := s.tenantTx(ctx, y.Tenant, func(tx pgx.Tx) error {
		var err error
		over, err = appRunOver(ctx, tx, *y.Run)
		return err
	}); err != nil {
		s.Logger.Warn("apps: reading whether a workflow still waits", "err", err)
		return false
	}
	return over
}

// appPayBack says on the card that money came for a payment that was never
// counted, and went back, or goes; false when none did.
func (s *Server) appPayBack(ctx context.Context, y appPayRow, c *appCard) bool {
	var amount int64
	var reason, state string
	err := s.tenantTx(ctx, y.Tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT amount_kobo, reason, state FROM app_payment_refunds WHERE payment_id = $1 AND reason <> 'company' ORDER BY created_at DESC LIMIT 1`, y.ID).Scan(&amount, &reason, &state)
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			s.Logger.Warn("apps: reading what went back", "err", err)
		}
		return false
	}
	why := map[string]string{"late": "It came too late", "wrong_amount": "It was not the whole amount", "twice": "It was paid already"}[reason]
	wallet := "your wallet"
	if c.Pay.Shop {
		wallet = "the business wallet"
	}
	switch state {
	case "sent":
		c.Note, c.Pay.BackKobo = why+", so "+invoicing.Naira(amount)+" went back to "+wallet+".", amount
	case "by_hand":
		c.Note = why + ". " + c.Name + " is to send " + invoicing.Naira(amount) + " back to you."
	default:
		c.Note = why + ", so " + invoicing.Naira(amount) + " is on its way back to " + wallet + "."
	}
	return true
}

func (s *Server) fillAppPaid(ctx context.Context, c *appCard, y appPayRow, req string, wait *time.Time, ended map[*appCard]bool) {
	c.Pay.PaidAt, c.Pay.How, c.Pay.AmountKobo, c.Pay.Late = y.PaidAt, deref(y.How), *y.Paid, y.Late
	goes, went := false, false
	if y.Run != nil && y.ToldAt != nil {
		// A workflow asked for it, and goes on now that it is paid.
		if req == "working" {
			var err error
			if req, err = s.endAppRun(ctx, y); err != nil {
				s.Logger.Warn("apps: reading a workflow's answer to a payment", "err", err)
			}
		}
		goes, went = req == "working", req == "trouble"
	}
	var env map[string]any
	if err := s.tenantTx(ctx, y.Tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo), 0) FROM app_payment_refunds WHERE payment_id = $1 AND reason = 'company' AND state = 'sent'`, y.ID).Scan(&c.Pay.BackKobo); err != nil {
			return err
		}
		if c.State == "paid" || y.ToldAt == nil || req == "waiting" || goes || went {
			return nil
		}
		if err := tx.QueryRow(ctx, `SELECT answer FROM app_requests WHERE id = $1`, y.Request).Scan(&env); err != nil {
			return err
		}
		c.Answer, c.Sorry, c.Buttons = nil, "", nil // what it said it would do
		if r := s.openAppReply(ctx, tx, y.Tenant, env); r != nil {
			c.reply(*r)
			c.View = "pay"
		}
		return nil
	}); err != nil {
		s.Logger.Warn("apps: reading how a payment stands", "err", err)
		return
	}
	switch {
	case goes:
		if c.State = "telling"; time.Since(*y.PaidAt) > bizapps.PayChecking {
			c.State = "checking"
		}
	case went:
		ended[c] = c.State != "untold"
		c.State = "untold"
	case y.ToldAt != nil && req == "waiting":
		c.State, c.Note, c.Until, c.Answer = "later", strOr(y.Why), wait, nil
	case y.ToldAt != nil:
		if c.State == "later" {
			c.Note, c.Until = "", nil
		}
		ended[c] = c.State != "paid"
		c.State = "paid"
	case y.GaveUp != nil:
		c.State = "untold"
	default:
		if c.State = "telling"; time.Since(*y.PaidAt) > bizapps.PayChecking {
			c.State = "checking"
		}
		if y.NextAt != nil && time.Now().After(*y.NextAt) {
			s.background(ctx, "app paid", func(ctx context.Context) { s.tellAppPaidNow(ctx, y.Tenant, y.ID) })
		}
	}
}

// appPayWords is a payment's card in words.
func (c *appCard) appPayWords() []string {
	amount := invoicing.Naira(c.Pay.AmountKobo)
	switch c.State {
	case "asked":
		out := []string{amount + " for " + c.Pay.For + ", to " + c.Pay.To + "."}
		if c.Answer != nil {
			out = append(out, c.Answer.Words())
		}
		return append(out, "Update Taskiem to pay it.")
	case "held":
		return []string{c.Name + " isn’t receiving payments right now. You have not been charged.", "You wanted to pay " + amount + " for " + c.Pay.For + "."}
	case "approval":
		return []string{"We have asked " + strings.Join(c.Pay.WaitsFor, " or ") + " to approve " + amount + " for " + c.Pay.For + ".", "Nothing is paid yet."}
	case "paying":
		return []string{"Your payment of " + amount + " is on its way."}
	case "checking":
		return []string{"You paid " + amount + " for " + c.Pay.For + ".", c.Name + " has your money and has not confirmed it yet. We keep asking. You will not pay twice."}
	case "telling", "later":
		return []string{"You paid " + amount + " for " + c.Pay.For + ".", cmp.Or(c.Note, "We are asking "+c.Name+" to confirm it. You will not pay twice.")}
	case "paid":
		out := []string{"You paid " + amount + " for " + c.Pay.For + "."}
		if c.Sorry != "" {
			out = append(out, c.Sorry)
		} else if c.Answer != nil {
			out = append(out, c.Answer.Words())
		}
		return out
	case "untold":
		return []string{"You paid " + amount + " for " + c.Pay.For + ", and " + c.Name + " has not confirmed it. Talk to " + c.Name + "."}
	case "declined":
		return []string{"Not paid: " + amount + " for " + c.Pay.For + "."}
	}
	out := []string{"This is not to be paid any more: " + amount + " for " + c.Pay.For + "."}
	if c.Note != "" {
		out = append(out, c.Note)
	}
	return out
}
