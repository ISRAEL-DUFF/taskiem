package api

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/app"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// Business apps, what a workflow that answers a command does on the way
// (docs/spec/business-apps.md §9.5; the app@1 connector): it asks the
// company's own system, asks the person for their PIN with the company, or
// asks them to pay. Who is asking is read from the request that started the
// run, never from the step's input: a run nobody's command started asks
// nothing of anyone.
//
// An ask is kept on the request, as one the company's system makes is
// (person_apps_turns.go, person_apps_pay.go), so its card is the same one;
// what the person answers wakes the run with a signal instead of going to
// the company's system (engine/expansion/appask.go).

// appStepsKey names the numbers of what steps ask, made from the step's own
// key: tried again, a step asks under the same number.
var appStepsKey = uuid.MustParse("6d0b9f2e-4f0a-4c9b-9a55-0c8f7b1f2a41")

func appStepID(key string) uuid.UUID { return uuid.NewSHA1(appStepsKey, []byte(key)) }

// appStepErr is a step that cannot be done, however often it is tried.
func appStepErr(format string, args ...any) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), effects.ErrFatal)
}

// appRunFor is the request a run answers, and whose it is.
type appRunFor struct {
	req             uuid.UUID
	who             appWho
	customer, state string
	turn            int
	command         string
	a               *personApp
	// within: the run is of a workflow another one uses.
	within bool
	// paid: they paid in it, so what it asks the company is asked for hours.
	paid bool
	// left: they paid, and have the app no more, or it is not live. What
	// was paid for is still asked of the company, for the person it knows by
	// its own number and no more (as tellAppPaid does).
	left bool
}

// AppAction does one action of the app@1 connector (app.Ops).
func (s *Server) AppAction(ctx context.Context, c app.Call) (map[string]any, error) {
	if c.Action == "payment" {
		return s.appStepPayment(ctx, c)
	}
	if c.Action == "collect" {
		return s.appStepCollect(ctx, c)
	}
	f, err := s.appRunRequest(ctx, c)
	if err != nil {
		return nil, err
	}
	if f.within && c.Action != "call" {
		return nil, appStepErr("this step asks the person, so it works only in the workflow their command starts, not in one that workflow uses")
	}
	switch c.Action {
	case "call":
		return s.appStepCall(ctx, c, f)
	case "ask_pin":
		return s.appStepPin(ctx, c, f)
	case "ask_to_pay":
		return s.appStepPay(ctx, c, f)
	}
	return nil, appStepErr("your app has no step %q", c.Action)
}

// appRunRequest finds whose command a run answers.
func (s *Server) appRunRequest(ctx context.Context, c app.Call) (*appRunFor, error) {
	f := &appRunFor{}
	var person, space *uuid.UUID
	var paid bool
	var was *personApp
	err := s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		// The receipt is written as the run starts; the request learns its
		// run's number a moment later. A run that goes on from a failed one,
		// and one a workflow uses, answer the same request.
		var key string
		if err := tx.QueryRow(ctx, `WITH RECURSIVE up (id, within, n) AS (
				SELECT $2::uuid, false, 0
				UNION ALL SELECT r.parent_run_id, up.within OR r.parent_step IS NOT NULL, up.n + 1 FROM up JOIN runs r ON r.id = up.id WHERE r.parent_run_id IS NOT NULL AND up.n < 20)
			SELECT t.dedup_key, up.within FROM up JOIN trigger_receipts t ON t.tenant_id = $1 AND t.run_id = up.id AND t.trigger_id LIKE 'customer_tool/%' AND t.dedup_key LIKE 'app-request:%' ORDER BY up.n LIMIT 1`,
			c.Tenant, c.Run).Scan(&key, &f.within); err != nil {
			return err
		}
		req, err := uuid.Parse(strings.TrimPrefix(key, "app-request:"))
		if err != nil {
			return err
		}
		f.req = req
		if err := tx.QueryRow(ctx, `SELECT person_id, COALESCE(customer_id, ''), state, turn, command FROM app_requests WHERE id = $1 AND tenant_id = $2`, req, c.Tenant).Scan(&person, &f.customer, &f.state, &f.turn, &f.command); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT taskiem_app_request_space($1, $2), EXISTS (SELECT 1 FROM app_payments WHERE request_id = $2 AND tenant_id = $1 AND state = 'paid')`, c.Tenant, req).Scan(&space, &paid); err != nil || !paid || c.Action != "call" {
			return err
		}
		f.paid = true
		was, err = liveAppTx(ctx, tx, c.Tenant, f.customer)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, appStepErr("this step works only in a workflow that a person started with a command of your app")
	}
	if err != nil {
		return nil, err
	}
	gone := appStepErr("the person removed your app")
	left := func(why error) (*appRunFor, error) {
		if was == nil {
			return nil, why
		}
		f.a, f.left = was, true
		return f, nil
	}
	if person != nil {
		f.who.person = *person
	}
	if person == nil || space == nil {
		return left(gone)
	}
	if err := s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		var err error
		f.who, err = s.appWhoAsked(ctx, tx, c.Tenant, f.req, *person, *space)
		return err
	}); err != nil {
		return nil, err
	}
	f.who.lang = s.chooseLang(ctx, *space, webAddr(f.who.reader()), "").Tag
	apps, err := s.personApps(ctx, *person)
	if err != nil {
		return nil, err
	}
	for i := range apps {
		if apps[i].Tenant == c.Tenant {
			f.a = &apps[i]
		}
	}
	if f.a == nil {
		return left(gone)
	}
	if f.a.Status != "live" {
		return left(appStepErr("your app is not live now"))
	}
	return f, nil
}

// --- Ask your system ---

var appAskWord = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,23}$`)

func (s *Server) appStepCall(ctx context.Context, c app.Call, f *appRunFor) (map[string]any, error) {
	ask, _ := c.Input["ask"].(string)
	if !appAskWord.MatchString(ask) {
		return nil, appStepErr("what is asked is a word of your own, up to 24 small letters, digits and dashes (get-balance)")
	}
	with, _ := c.Input["with"].(map[string]any)
	reads, _ := c.Input["reads"].(bool)
	pin, _ := c.Input["pin"].(string)
	j := &appJob{id: appStepID(c.Key), cmd: bizapps.Command{Name: ask}, reads: reads, input: with, pin: pin, turn: 1}
	if pin != "" {
		// The phone locked it for one number, and this is the request that
		// has it.
		asked, ok := bizapps.PinFor(pin)
		id, isID := bizapps.ParseRequestID(asked)
		if !ok || !isID || f.a.Doc.Pin == nil || bizapps.CheckPIN(pin, f.a.Doc.Pin.Key, bizapps.RequestID(id, false)) != nil {
			return nil, appStepErr("that is not a PIN an Ask for their PIN step gave")
		}
		j.id = id
	}
	var account *appOwn
	in := func(fn func(pgx.Tx) error) error { return s.tenantTx(ctx, c.Tenant, fn) }
	if !f.left {
		var err error
		if account, err = s.appOwnOf(ctx, f.who, f.a); err != nil {
			return nil, err
		}
		in = func(fn func(pgx.Tx) error) error {
			return s.appDoorTx(ctx, f.who.person, c.Tenant, "app.use", map[string]any{"reads": "true"}, fn)
		}
	}
	sum := sha256.Sum256([]byte(c.Key))
	ref, twice := "step:"+hex.EncodeToString(sum[:16]), false
	if err := in(func(tx pgx.Tx) error {
		var err error
		if f.left {
			j.cust, err = s.appCustomerLeft(ctx, tx, c.Tenant, f.customer, "en")
		} else {
			j.cust, err = s.appCustomerTx(ctx, tx, f.who, f.a, account)
		}
		if err != nil {
			return err
		}
		if j.conn, err = loadAppConn(ctx, tx, c.Tenant); err != nil {
			return err
		}
		sent, err := s.sealAppBody(ctx, tx, c.Tenant, j.cust.ID, orEmpty(with))
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, command, state, reads, input, ref, tries) VALUES ($1, $2, $3, $4, $5, 'call', $6, 'working', $7, $8, $9, 1)
			ON CONFLICT (id) DO UPDATE SET state = 'working', tries = app_requests.tries + 1, ended_at = NULL WHERE app_requests.ref = EXCLUDED.ref`,
			j.id, c.Tenant, uuidOrNil(f.who.person), j.cust.ID, f.a.Version, ask, reads, sent, ref)
		twice = err == nil && tag.RowsAffected() == 0
		return err
	}); err != nil {
		return nil, err
	}
	if twice {
		return nil, appStepErr("that PIN was used already: ask for it again for each thing it is for")
	}
	res, t, err := s.sendApp(ctx, f.a, j.conn, bizapps.Call{ID: bizapps.RequestID(j.id, false), Timeout: bizapps.CommandTimeout, Request: bizapps.Request{
		Kind: bizapps.KindCall, Command: ask, Input: orEmpty(with), First: bizapps.RequestID(f.req, false), Customer: j.cust, Channel: "app", Mode: bizapps.ModeLive, Pin: pin}}, reads)
	if err != nil {
		return nil, err
	}
	state := "done"
	switch {
	case t != nil && t.Maybe && !reads:
		state = "unknown"
	case t != nil:
		state = "trouble"
	case res.Reply.Sorry != nil:
		state = "sorry"
	}
	if t != nil {
		j.got, j.status = res.Got, res.Status
	}
	if err := s.tenantTx(context.WithoutCancel(ctx), c.Tenant, func(tx pgx.Tx) error {
		return s.keepAppAnswer(ctx, tx, c.Tenant, j, state, res.Reply, t, res.Took)
	}); err != nil {
		return nil, err
	}
	switch {
	case t != nil && !f.paid && (t.Kind == bizapps.Refused || t.Kind == bizapps.Nonsense):
		return nil, appStepErr("your system could not be asked for %s: %s", ask, t.Why)
	case t != nil:
		// Once they paid, whatever it answers is asked again (paidRetry): a
		// key being changed, or a minute of a bad answer, loses nobody's money.
		return nil, fmt.Errorf("your system could not be asked for %s: %s: %w", ask, t.Why, effects.ErrRetryable)
	case res.Reply.Sorry != nil:
		return map[string]any{"ok": false, "data": map[string]any{}, "sorry": res.Reply.Sorry.Text}, nil
	}
	data := map[string]any{}
	if res.Reply.Called != nil {
		data = orEmpty(res.Reply.Called.Data)
	}
	return map[string]any{"ok": true, "data": data}, nil
}

func orEmpty(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

// --- Ask for their PIN ---

// appRunBusyTx says why a run may not ask the person something now; its
// request is locked.
func appRunBusyTx(ctx context.Context, tx pgx.Tx, req uuid.UUID) (turn int, err error) {
	var state, now string
	var paid bool
	if err := tx.QueryRow(ctx, `SELECT state, `+appStateNow+`, turn, EXISTS (SELECT 1 FROM app_payments y WHERE y.request_id = app_requests.id) FROM app_requests WHERE id = $1 FOR UPDATE`, req).Scan(&state, &now, &turn, &paid); err != nil {
		return 0, err
	}
	switch {
	case paid:
		return 0, appStepErr("the person was asked to pay already, and after that a workflow asks them for nothing else")
	case state == "needs" && now == "expired": // they never answered the last one
	case state != "working":
		return 0, appStepErr("the person is being asked something else, or stopped waiting")
	}
	return turn, nil
}

func (s *Server) appStepPin(ctx context.Context, c app.Call, f *appRunFor) (map[string]any, error) {
	if f.a.Doc.Pin == nil || f.a.Doc.Connection == nil {
		return nil, appStepErr("your app does not say it has a PIN; add it under Your app, Connection")
	}
	what, _ := c.Input["for"].(string)
	if what = strings.Join(strings.Fields(what), " "); what == "" {
		return nil, appStepErr("say what the PIN is for")
	}
	id := appStepID(c.Key)
	err := s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		var env map[string]any
		var was appNeeds
		if err := tx.QueryRow(ctx, `SELECT needs FROM app_requests WHERE id = $1 AND state = 'needs' FOR UPDATE`, f.req).Scan(&env); err == nil && s.openSealed(ctx, tx, c.Tenant, env, &was) && was.Run != nil && *was.Run == id {
			return nil // asked, by an earlier try of this step
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		// Or asked by one, and answered since.
		var answered bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM trigger_receipts WHERE tenant_id = $1 AND trigger_id = $2 AND dedup_key = $3)`, c.Tenant, "signal/prod/"+expansion.SignalPinGiven, id.String()).Scan(&answered); err != nil || answered {
			return err
		}
		turn, err := appRunBusyTx(ctx, tx, f.req)
		if err != nil {
			return err
		}
		j := &appJob{id: f.req, turn: turn + 1, cust: bizapps.Customer{ID: f.customer}}
		return s.keepNeedTx(ctx, tx, c.Tenant, j, "needs", appNeeds{Pin: &bizapps.PinAsk{For: cutRunes(what, 120)}, Run: &id}, nil, 0)
	})
	return map[string]any{"ask": id.String()}, err
}

// wakeAppRun tells a run what the person answered.
func (s *Server) wakeAppRun(ctx context.Context, tenant uuid.UUID, event, ask string, said map[string]any) error {
	_, _, err := s.Store.DeliverSignalOnce(context.WithoutCancel(ctx), tenant, "prod", event, ask, ask, said)
	return err
}

// resumeAppRun gives a workflow the PIN it asked for, and waits a little for
// what it says next. The PIN stays locked: only the company's system opens
// it.
func (s *Server) resumeAppRun(ctx context.Context, a *personApp, j *appJob, card appCard) (appCard, error) {
	ctx = context.WithoutCancel(ctx)
	run, err := s.appRunOf(ctx, a.Tenant, "app-request:"+j.id.String())
	if err == nil && run == uuid.Nil {
		err = errAppRequestGone
	}
	if err == nil {
		err = s.wakeAppRun(ctx, a.Tenant, expansion.SignalPinGiven, j.stepAsk.String(), map[string]any{"given": true, "pin": j.pin})
	}
	if err != nil {
		// It never heard: the PIN may be given again.
		if e := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'needs', needs = $2, turn = turn - 1, needs_at = now(), ended_at = NULL WHERE id = $1 AND state = 'working' AND turn = $3`, j.id, j.needed, j.turn)
			return err
		}); e != nil {
			s.Logger.Warn("apps: asking for a PIN again", "err", e)
		}
		return card, err
	}
	card.State = "working"
	return s.waitAppRun(ctx, a, j, run, card)
}

// --- Ask them to pay ---

func (s *Server) appStepPay(ctx context.Context, c app.Call, f *appRunFor) (map[string]any, error) {
	if !f.a.Doc.Pays {
		return nil, appStepErr("your app does not say people can pay you in it; turn that on under Your app, Connection")
	}
	what, _ := c.Input["for"].(string)
	ref, _ := c.Input["ref"].(string)
	amount, ok := wholeNumber(c.Input["amount_kobo"])
	what = strings.Join(strings.Fields(what), " ")
	switch {
	case !ok || amount < bizapps.MinPayKobo || amount > bizapps.MaxPayKobo:
		return nil, appStepErr("the amount is a whole number of kobo, from ₦1 to %s", naira(bizapps.MaxPayKobo))
	case what == "" || len([]rune(what)) > 40:
		return nil, appStepErr("say what the payment is for, in up to 40 letters")
	case !bizapps.GoodPayRef(ref):
		return nil, appStepErr("%q cannot be your number for a payment: up to 64 letters, digits, dots, dashes, colons, slashes or underscores", ref)
	}
	wait, err := expansion.PayWait(c.Input)
	if err != nil {
		return nil, appStepErr("%s", err)
	}
	if _, _, ok, err := s.youPaysWalletOf(ctx, c.Tenant); err != nil {
		return nil, err
	} else if !ok {
		return nil, appStepErr("your business has no Taskiem wallet to be paid into; open one under Receive money")
	}
	id := appStepID(c.Key)
	var let []uuid.UUID
	err = s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		if err := lockAppPayRef(ctx, tx, c.Tenant, f.customer, ref); err != nil {
			return err
		}
		var asked, paid bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_payments WHERE id = $1), EXISTS (SELECT 1 FROM app_payments WHERE tenant_id = $2 AND customer_id = $3 AND ref = $4 AND state = 'paid')`, id, c.Tenant, f.customer, ref).Scan(&asked, &paid); err != nil || asked {
			return err
		}
		if paid {
			return appStepErr("this person has paid for %s; give each payment a number of its own", ref)
		}
		turn, err := appRunBusyTx(ctx, tx, f.req)
		if err != nil {
			return err
		}
		if let, err = letAppPayGo(ctx, tx, `tenant_id = $1 AND customer_id = $2 AND ref = $3`, c.Tenant, f.customer, ref); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO app_payments (id, tenant_id, person_id, customer_id, request_id, run_id, turn, command, language, ref, what_for, amount_kobo, until)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now() + $13::interval)`,
			id, c.Tenant, f.who.person, f.customer, f.req, c.Run, min(turn+1, bizapps.MaxTurns+1), f.command, string(f.who.lang), ref, what, amount, wait.String()); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE app_requests SET state = 'paying', needs = NULL, needs_at = now(), turn = turn + 1, ended_at = NULL WHERE id = $1`, f.req)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.wakeLetGo(ctx, c.Tenant, let)
	return s.appStepPayment(ctx, app.Call{Tenant: c.Tenant, Input: map[string]any{"payment": bizapps.PaymentID(id)}})
}

func wholeNumber(v any) (int64, bool) {
	raw, err := json.Marshal(v)
	if err != nil {
		return 0, false
	}
	var n json.Number
	if json.Unmarshal(raw, &n) != nil {
		return 0, false
	}
	if i, err := n.Int64(); err == nil {
		return i, true
	}
	x, err := n.Float64()
	return int64(x), err == nil && x == float64(int64(x))
}

// appStepPayment is how a payment stands, from what is kept of it.
func (s *Server) appStepPayment(ctx context.Context, c app.Call) (map[string]any, error) {
	number, _ := c.Input["payment"].(string)
	var y appPayRow
	err := s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		var err error
		y, err = appPaymentOf(ctx, tx, c.Tenant, number, "")
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, appStepErr("no payment of yours has the number %q", number)
	}
	if err != nil {
		return nil, err
	}
	out := map[string]any{"payment": bizapps.PaymentID(y.ID), "ref": y.Ref, "paid": false, "status": "expired"}
	switch {
	case y.State == "paid":
		out["paid"], out["status"], out["amount_kobo"], out["paid_at"] = true, "paid", *y.Paid, y.PaidAt.UTC().Format(time.RFC3339)
	case y.State == "declined":
		out["status"] = "declined"
	case y.State == "asked" && time.Now().Before(y.Until):
		out["status"] = "asked"
	}
	return out, nil
}

// tellAppRunPaid is telling the company of a payment a workflow of its own
// asked for: the workflow goes on.
func (s *Server) tellAppRunPaid(ctx context.Context, y appPayRow) error {
	if err := s.wakeAppRun(ctx, y.Tenant, expansion.SignalPaid, bizapps.PaymentID(y.ID), map[string]any{"paid": true}); err != nil {
		return err
	}
	return s.tenantTx(ctx, y.Tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE app_payments SET told_at = now(), why = NULL WHERE id = $1 AND told_at IS NULL`, y.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'working', ended_at = now() WHERE id = $1 AND state = 'paying'`, y.Request)
		return err
	})
}

// endAppRun keeps what a workflow answered once it was paid, if it is over;
// the request's state then.
func (s *Server) endAppRun(ctx context.Context, y appPayRow) (string, error) {
	reply, t, ended, err := s.appToolReply(ctx, y.Tenant, y.Customer, *y.Run, false)
	if errors.Is(err, pgx.ErrNoRows) {
		return "trouble", nil // let go since: what it said was never read
	}
	if err != nil || !ended {
		return "working", err
	}
	end := "done"
	if t != nil {
		end = "trouble"
	}
	var failed *appPayRow
	err = s.tenantTx(ctx, y.Tenant, func(tx pgx.Tx) error {
		var state string
		if err := tx.QueryRow(ctx, `SELECT state FROM app_requests WHERE id = $1 FOR UPDATE`, y.Request).Scan(&state); err != nil || state != "working" {
			return err
		}
		if t != nil {
			failed = &y
		}
		return s.keepAppAnswer(ctx, tx, y.Tenant, &appJob{id: y.Request, cust: bizapps.Customer{ID: y.Customer}}, end, reply, t, 0)
	})
	if err == nil {
		s.alarmPaidRun(ctx, failed, "")
	}
	return end, err
}

// failedPaidTx is the payment made in a request whose workflow did not
// finish; nil when nothing was paid.
func failedPaidTx(ctx context.Context, tx pgx.Tx, req uuid.UUID) (*appPayRow, error) {
	y, err := scanAppPay(tx.QueryRow(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE request_id = $1 AND state = 'paid' ORDER BY paid_at DESC LIMIT 1`, req))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // nothing was paid
	}
	return &y, err
}

// alarmPaidRun tells the business, and Taskiem's people, that a workflow
// stopped after the person paid: the money came, and nobody knows that
// anything was given for it.
func (s *Server) alarmPaidRun(ctx context.Context, y *appPayRow, name string) {
	if y == nil || y.Paid == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	if err := moneywatch.Raise(ctx, s.Store.Pool, moneywatch.Alarm{Kind: moneywatch.AppUntold, Ref: y.ID.String(), Tenant: &y.Tenant, AmountKobo: y.Paid,
		Detail: map[string]string{"app": cmp.Or(name, "The company"), "payment": bizapps.PaymentID(y.ID), "company_ref": y.Ref, "why": "the workflow they paid in stopped before it finished"}}); err != nil {
		s.Logger.Error("apps: a workflow stopped after a payment, and the alarm was not kept", "payment", y.ID, "err", err)
	}
	s.background(ctx, "app paid run failed", func(ctx context.Context) {
		s.tellOwnersAt(ctx, y.Tenant, "A payment in your app needs you", fmt.Sprintf("%s for %s (%s) is in your wallet, and the workflow that takes it from there stopped. Give them what they paid for, or send the money back.", invoicing.Naira(*y.Paid), y.For, y.Ref), "/app?tab=payments")
	})
}

// wakeLetGo tells workflows that wait for payments let go that they will
// not come.
func (s *Server) wakeLetGo(ctx context.Context, tenant uuid.UUID, payments []uuid.UUID) {
	for _, id := range payments {
		if err := s.wakeAppRun(ctx, tenant, expansion.SignalPaid, bizapps.PaymentID(id), map[string]any{"paid": false}); err != nil {
			s.Logger.Warn("apps: a workflow was not told its payment was let go; it stops waiting by itself", "payment", id, "err", err)
		}
	}
}

// appRunLate reports money that came for a payment a workflow asked for
// after the workflow stopped waiting: nothing is to be given for it any
// more, so it goes back.
func appRunLate(ctx context.Context, tx pgx.Tx, y appPayRow, now time.Time) (bool, error) {
	if y.Run == nil {
		return false, nil
	}
	if y.State != "asked" || now.After(y.Until.Add(expansion.PayGrace-30*time.Second)) {
		return true, nil
	}
	return appRunOver(ctx, tx, *y.Run)
}

// appRunOver reports whether a run ended, or was cancelled, and none that
// goes on from it is still going.
func appRunOver(ctx context.Context, tx pgx.Tx, run uuid.UUID) (bool, error) {
	var going bool
	err := tx.QueryRow(ctx, `WITH RECURSIVE on_ (id, status, n) AS (
			SELECT id, status, 0 FROM runs WHERE id = $1
			UNION ALL SELECT r.id, r.status, on_.n + 1 FROM on_ JOIN runs r ON r.parent_run_id = on_.id AND r.forked_from_seq IS NOT NULL WHERE on_.n < 20)
		SELECT EXISTS (SELECT 1 FROM on_ WHERE status NOT IN ('completed', 'failed', 'cancelled'))`, run).Scan(&going)
	return !going, err
}

// --- its card ---

// appRunAsks draws what a run asks of the person now, if it asks anything.
func (s *Server) appRunAsks(ctx context.Context, a *personApp, req uuid.UUID, card *appCard) (bool, error) {
	var state string
	var need appNeeds
	var pay *appPayRow
	j := &appJob{id: req}
	if err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		var env map[string]any
		if err := tx.QueryRow(ctx, `SELECT `+appStateNow+`, turn, tries, needs FROM app_requests WHERE id = $1`, req).Scan(&state, &j.turn, &j.tries, &env); err != nil {
			return err
		}
		switch state {
		case "needs":
			if !s.openSealed(ctx, tx, a.Tenant, env, &need) {
				state = ""
			}
		case "paying":
			y, err := scanAppPay(tx.QueryRow(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE request_id = $1 ORDER BY created_at DESC LIMIT 1`, req))
			if err != nil {
				return err
			}
			pay = &y
		}
		return nil
	}); err != nil {
		return false, err
	}
	switch {
	case pay != nil:
		card.View, card.State, card.Turn, card.Help, card.Answer = "pay", "asked", 0, &a.Doc.Help, nil
		if a.Held {
			card.State = "held"
		}
		card.Pay = a.payOut(pay.ID, pay.Amount, pay.For, pay.Until)
	case need.Pin != nil && need.Run != nil && a.Doc.Pin != nil:
		card.View, card.State, card.Turn, card.Help = "pin", "needs", appCardTurn(j.tries, j.turn), nil
		card.Pin = a.pinOut(j, need.Pin)
		card.Pin.Request = bizapps.RequestID(*need.Run, false)
	default:
		return false, nil
	}
	return true, nil
}

// appStepCollect asks for one payment of a repeated payment whose payments
// the company starts (person_apps_repeat_routes.go).
func (s *Server) appStepCollect(ctx context.Context, c app.Call) (map[string]any, error) {
	in := appCollectIn{}
	in.Agreement, _ = c.Input["agreement"].(string)
	in.Ref, _ = c.Input["ref"].(string)
	in.For, _ = c.Input["for"].(string)
	in.On, _ = c.Input["on"].(string)
	var ok bool
	if in.AmountKobo, ok = wholeNumber(c.Input["amount_kobo"]); !ok {
		return nil, appStepErr("the amount is a whole number of kobo")
	}
	if c.Environment != "prod" {
		return nil, appStepErr("a repeated payment is asked for only by a workflow that is live")
	}
	var out bizRepeatOut
	err := s.tenantTx(ctx, c.Tenant, func(tx pgx.Tx) error {
		var err error
		out, err = s.collectTx(ctx, tx, c.Tenant, in)
		return err
	})
	var said customerSendErr
	if errors.As(err, &said) {
		return nil, appStepErr("%s", said.msg)
	}
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	m := map[string]any{}
	return m, json.Unmarshal(raw, &m)
}
