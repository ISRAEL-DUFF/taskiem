package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/lookback"
	"github.com/israel-duff/taskiem/engine/moneycheck"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

// The daily check of Taskiem's records (docs/operator-console.md#records):
// every wallet's day at iswallet against its money log, and what Paystack
// took for Taskiem's plans against Taskiem's own payments. It moves no money
// and records none, but for reading a wallet's missed payments back.

const (
	recordsEvery = 10 * time.Minute
	recordsAtOne = 50 // wallets taken at once
	// recordsRound is how long a round goes on taking more, and
	// recordsDown how many in a row that cannot be looked at end it: the
	// company is down, and the next round tries.
	recordsRound = 8 * time.Minute
	recordsDown  = 5
	// recordsFrom is the hour in Lagos yesterday is looked at from, when
	// what was late has come.
	recordsFrom = 4

	fromIswallet = "iswallet"
	fromPaystack = "paystack"
)

// runRecords looks at yesterday, a few wallets at a time.
func (s *Server) runRecords(ctx context.Context) {
	if s.receiveMode() == "" && s.planLister() == nil {
		return
	}
	s.jobBegan(ctx, jobwatch.Records)
	every(ctx, recordsEvery, func() {
		err := s.CheckRecords(ctx, time.Now())
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("ops: checking records", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Records, err)
	})
}

// planLister is Paystack, where Taskiem is paid through it and it lists what
// it took.
func (s *Server) planLister() billing.Lister {
	if !s.Billing.On() {
		return nil
	}
	l, _ := s.Billing.Providers[fromPaystack].(billing.Lister)
	return l
}

// recordsCheck is one wallet's day, or Paystack's.
type recordsCheck struct {
	Day    time.Time
	Source string
	Tenant *uuid.UUID
	Wallet string
	Mode   string
}

// CheckRecords looks at what is due, the day before now's first. One that
// cannot be looked at does not stop the others.
func (s *Server) CheckRecords(ctx context.Context, now time.Time) error {
	at := now.In(moneycheck.Lagos)
	day := at.AddDate(0, 0, -1)
	if at.Hour() < recordsFrom {
		day = at.AddDate(0, 0, -2)
	}
	down, until := 0, time.Now().Add(recordsRound)
	for more := true; more && down < recordsDown && time.Now().Before(until); {
		list, err := s.recordsDue(ctx, day)
		if err != nil {
			return err
		}
		more = len(list) == recordsAtOne
		for _, x := range list {
			state, err := s.lookRecords(ctx, x)
			if err != nil {
				return err
			}
			if down++; state != "failed" {
				down = 0
			}
			if down == recordsDown {
				break
			}
		}
	}
	return s.raiseRecords(ctx)
}

// recordsDue takes the next to look at.
func (s *Server) recordsDue(ctx context.Context, day time.Time) (list []recordsCheck, err error) {
	err = platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		list, err = opsRows[recordsCheck](ctx, tx, `SELECT day, source, tenant_id, wallet_id, mode FROM taskiem_money_checks_due($1::date, $2, $3, $4)`,
			day.Format(time.DateOnly), s.receiveMode(), s.planLister() != nil, recordsAtOne)
		return err
	})
	return list, err
}

// raiseRecords raises one alarm for a day whose every wallet was looked at
// and something still does not agree.
func (s *Server) raiseRecords(ctx context.Context) error {
	type wrong struct {
		Day          time.Time
		Source       string
		Differ, Fail int64
		Kobo         int64
	}
	var list []wrong
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsRows[wrong](ctx, tx, `SELECT * FROM taskiem_money_checks_wrong()`)
		return err
	}); err != nil {
		return err
	}
	for _, x := range list {
		day := x.Day.Format(time.DateOnly)
		a := moneywatch.Alarm{Kind: moneywatch.RecordsDiffer, Ref: x.Source + ":" + day, Detail: map[string]string{"day": day, "source": x.Source}}
		if x.Differ > 0 {
			a.Detail["differ"] = fmt.Sprint(x.Differ)
		}
		if x.Fail > 0 {
			a.Detail["not_checked"] = fmt.Sprint(x.Fail)
		}
		if x.Differ > 0 {
			a.AmountKobo = &x.Kobo
		}
		if err := moneywatch.Raise(ctx, s.Store.Pool, a); err != nil {
			return err
		}
	}
	return nil
}

// lookRecords looks at one and keeps what it found: its state, agrees,
// differs or failed.
func (s *Server) lookRecords(ctx context.Context, x recordsCheck) (string, error) {
	var sums moneycheck.Sums
	var found []moneycheck.Difference
	var err error
	if x.Source == fromPaystack {
		sums, found, err = s.checkPlans(ctx, x)
	} else {
		sums, found, err = s.checkWallet(ctx, x)
		// What came in and is not here is read back, as every 15 minutes, and
		// looked at again.
		if err == nil && slices.ContainsFunc(found, func(d moneycheck.Difference) bool { return d.In && d.What == moneycheck.NotHere }) {
			if l := s.looker(); l != nil {
				from, _ := moneycheck.Day(x.Day)
				if _, e := l.ReadBack(ctx, lookback.Target{Tenant: *x.Tenant, Channel: moneylog.WalletChannel, Account: x.Wallet}, from); e == nil {
					sums, found, err = s.checkWallet(ctx, x)
				}
			}
		}
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	state := "agrees"
	var fault *string
	switch {
	case err != nil:
		why := recordsFault(err)
		state, fault, found = "failed", &why, nil
		s.Logger.Warn("ops: checking records", "source", x.Source, "day", x.Day.Format(time.DateOnly), "err", err)
	case len(found) > 0:
		state = "differs"
	}
	total := moneycheck.Off(found)
	if len(found) > 50 {
		found = found[:50]
	}
	fj, err := json.Marshal(nonNil(found))
	if err != nil {
		return "", err
	}
	sj, err := json.Marshal(sums)
	if err != nil {
		return "", err
	}
	return state, platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT taskiem_money_check_done($1::date, $2, $3, $4, $5, $6, $7, $8)`, x.Day.Format(time.DateOnly), x.Source, x.Tenant, state, sj, fj, total, fault)
		return err
	})
}

var errManyRecords = errors.New("more payments than can be listed at once")

// recordsFault is why a day could not be looked at, as a kind.
func recordsFault(err error) string {
	m := opsHTTPStatus.FindStringSubmatch(err.Error())
	switch {
	case errors.Is(err, errManyRecords):
		return "many"
	case m != nil && (m[1] == "401" || m[1] == "403"), errors.Is(err, errNoBanks):
		return "key"
	case errors.Is(err, effects.ErrRetryable), m != nil && (m[1][0] == '5' || m[1] == "429"):
		return "down"
	}
	return "other"
}

// checkWallet compares a wallet's day at iswallet with its money log.
func (s *Server) checkWallet(ctx context.Context, x recordsCheck) (moneycheck.Sums, []moneycheck.Difference, error) {
	var none moneycheck.Sums
	from, to := moneycheck.Day(x.Day)
	since, until := from.AddDate(0, 0, -1), to.AddDate(0, 0, 1)
	list, err := s.walletListed(ctx, x, since, until)
	if err != nil {
		return none, nil, err
	}
	var ours []moneycheck.Item
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{*x.Tenant}, func(tx pgx.Tx) (err error) {
		ours, err = moneycheck.ReadOurs(ctx, tx, *x.Tenant, since, until)
		return err
	}); err != nil {
		return none, nil, err
	}
	type back struct {
		Kobo int64
		At   time.Time
	}
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		sent, err := opsRows[back](ctx, tx, `SELECT * FROM taskiem_ops_wallet_returned($1, $2, $3)`, x.Wallet, since, until)
		for _, b := range sent {
			ours = append(ours, moneycheck.Item{Kobo: b.Kobo, At: b.At}) // told only when iswallet has it
		}
		return err
	}); err != nil {
		return none, nil, err
	}
	sums, found := moneycheck.Compare(moneycheck.Wallet(list), ours, from, to, false)
	return sums, found, nil
}

// walletListed is what iswallet lists for a wallet between two times; where
// that is more than one list holds, half of the time and then the other.
func (s *Server) walletListed(ctx context.Context, x recordsCheck, from, to time.Time) ([]any, error) {
	out, err := s.ownKeyAction(ctx, x.Wallet, x.Mode, "list_transactions", map[string]any{"wallet_id": x.Wallet, "from": from.UTC().Format(time.RFC3339), "to": to.UTC().Format(time.RFC3339)}, "", 0, time.Time{})
	if err != nil {
		return nil, err
	}
	list, _ := out["transactions"].([]any)
	if more, _ := out["truncated"].(bool); !more {
		return list, nil
	}
	half := from.Add(to.Sub(from) / 2).Truncate(time.Second)
	if to.Sub(from) < time.Minute {
		return nil, errManyRecords
	}
	first, err := s.walletListed(ctx, x, from, half)
	if err != nil {
		return nil, err
	}
	then, err := s.walletListed(ctx, x, half, to)
	if err != nil {
		return nil, err
	}
	// One on the second between them is in both.
	id := func(v any) string { m, _ := v.(map[string]any); t, _ := m["txn_id"].(string); return t }
	had := map[string]bool{}
	for _, t := range first {
		had[id(t)] = true
	}
	for _, t := range then {
		if k := id(t); k == "" || !had[k] {
			first = append(first, t)
		}
	}
	return first, nil
}

// checkPlans compares what Paystack took for Taskiem's plans on a day with
// Taskiem's payments. What Paystack took under a reference that is not
// Taskiem's is another business of the same account, and is left out.
func (s *Server) checkPlans(ctx context.Context, x recordsCheck) (moneycheck.Sums, []moneycheck.Difference, error) {
	var none moneycheck.Sums
	l := s.planLister()
	if l == nil {
		return none, nil, errors.New("not configured")
	}
	from, to := moneycheck.Day(x.Day)
	since, until := from.AddDate(0, 0, -1), to.AddDate(0, 0, 1)
	took, err := l.List(ctx, since, until)
	if err != nil {
		return none, nil, err
	}
	theirs, refs := []moneycheck.Item{}, []string{}
	for _, t := range took {
		if _, ok := billing.TenantOfReference(t.Reference); ok && t.Status == billing.TxSuccess {
			theirs, refs = append(theirs, moneycheck.Item{In: true, Kobo: t.AmountKobo, Refs: []string{t.Reference}, At: t.At, Sure: true}), append(refs, t.Reference)
		}
	}
	type paid struct {
		Tenant uuid.UUID
		Ref    string
		Kobo   int64
		Status string
		At     *time.Time
	}
	var payers []uuid.UUID
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT * FROM taskiem_ops_plan_payers($1, $2, $3)`, fromPaystack, refs, until)
		if err != nil {
			return err
		}
		payers, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	}); err != nil {
		return none, nil, err
	}
	var list []paid
	for _, id := range payers {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{id}, func(tx pgx.Tx) error {
			own, err := opsRows[paid](ctx, tx, `SELECT tenant_id, reference, amount_kobo, status, verified_at FROM billing_payments
				WHERE tenant_id = $1 AND provider = $2 AND (reference = ANY ($3) OR status = 'success' AND verified_at >= $4 AND verified_at < $5)`, id, fromPaystack, refs, from, to)
			list = append(list, own...)
			return err
		}); err != nil {
			return none, nil, err
		}
	}
	whose := map[string]uuid.UUID{}
	ours := []moneycheck.Item{}
	for _, p := range list {
		whose[p.Ref] = p.Tenant
		// One paid the wrong amount is known (its business is told so), but no
		// plan was paid with it: it is a difference until someone deals with it.
		if p.At == nil || p.Status != "success" && p.Status != "mismatch" {
			continue
		}
		ours = append(ours, moneycheck.Item{In: true, Kobo: p.Kobo, Refs: []string{p.Ref}, At: *p.At, Sure: true})
	}
	sums, found := moneycheck.Compare(theirs, ours, from, to, true)
	kept := []moneycheck.Difference{}
	for _, d := range found {
		if d.What == moneycheck.NotThere {
			// Begun long before it was paid, so not in the days listed: asked
			// for by its reference.
			t, err := s.Billing.Providers[fromPaystack].Verify(ctx, d.Ref)
			if err != nil {
				return none, nil, err
			}
			if t.Status == billing.TxSuccess && t.AmountKobo == d.Kobo {
				continue
			}
		}
		if id, ok := whose[d.Ref]; ok {
			d.Tenant = &id
		} else if id, ok := billing.TenantOfReference(d.Ref); ok {
			d.Tenant = &id
		}
		kept = append(kept, d)
	}
	return sums, kept, nil
}

// --- the page ---

func (s *Server) opsRecordRoutes(r chi.Router) {
	r.Get("/records", s.opsRecords)
	r.Post("/records/check", s.opsRecordsCheck)
}

type opsRecordsDay struct {
	Day          time.Time `json:"-"`
	Source       string    `json:"source"`
	Looked       int64     `json:"looked"`
	Agree        int64     `json:"agree"`
	Differ       int64     `json:"differ"`
	Failed       int64     `json:"failed"`
	Waiting      int64     `json:"waiting"`
	Kobo         int64     `json:"kobo"`
	TheirIn      int64     `json:"their_in"`
	TheirInKobo  int64     `json:"their_in_kobo"`
	OurIn        int64     `json:"our_in"`
	OurInKobo    int64     `json:"our_in_kobo"`
	TheirOut     int64     `json:"their_out"`
	TheirOutKobo int64     `json:"their_out_kobo"`
	OurOut       int64     `json:"our_out"`
	OurOutKobo   int64     `json:"our_out_kobo"`
}

// opsRecordsWrong is a wallet's day, or Paystack's, that does not agree or
// could not be looked at.
type opsRecordsWrong struct {
	Day    time.Time       `json:"-"`
	Source string          `json:"source"`
	Tenant *uuid.UUID      `json:"tenant_id"`
	Name   *string         `json:"tenant_name"` // null for a person's own wallet
	Person *uuid.UUID      `json:"person"`
	Wallet string          `json:"-"`
	Mode   string          `json:"-"`
	State  string          `json:"state"`
	Found  json.RawMessage `json:"found"`
	Kobo   int64           `json:"kobo"`
	Fault  *string         `json:"fault"`
	At     *time.Time      `json:"checked_at"`
	Again  bool            `json:"again"` // it is looked at again by itself
}

const opsRecordsWrongSQL = `SELECT * FROM taskiem_ops_money_checks_wrong($1::date, $2, $3)`

func (s *Server) opsRecords(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	type day struct {
		Day string `json:"day"`
		opsRecordsDay
	}
	type wrong struct {
		Day string `json:"day"`
		opsRecordsWrong
	}
	days, bad := []day{}, []wrong{}
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		ds, err := opsRows[opsRecordsDay](ctx, tx, `SELECT * FROM taskiem_ops_money_checks(14)`)
		if err != nil {
			return err
		}
		for _, d := range ds {
			days = append(days, day{d.Day.Format(time.DateOnly), d})
		}
		ws, err := opsRows[opsRecordsWrong](ctx, tx, opsRecordsWrongSQL, nil, nil, nil)
		for _, x := range ws {
			bad = append(bad, wrong{x.Day.Format(time.DateOnly), x})
		}
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"days": days, "wrong": bad, "iswallet": s.receiveMode() != "", "paystack": s.planLister() != nil})
}

// opsRecordsCheck looks at one again now.
func (s *Server) opsRecordsCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Day    string     `json:"day"`
		Source string     `json:"source"`
		Tenant *uuid.UUID `json:"tenant_id"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if _, err := time.Parse(time.DateOnly, req.Day); err != nil {
		writeErr(w, http.StatusBadRequest, "say which day")
		return
	}
	target := req.Day + "/" + req.Source
	if req.Tenant != nil {
		target += "/" + req.Tenant.String()
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.records.check", target) {
		return
	}
	ctx := r.Context()
	var list []opsRecordsWrong
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsRows[opsRecordsWrong](ctx, tx, opsRecordsWrongSQL, req.Day, req.Source, req.Tenant)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if len(list) == 0 {
		writeErr(w, http.StatusNotFound, "that day was not checked")
		return
	}
	x := list[0]
	state, err := s.lookRecords(ctx, recordsCheck{Day: x.Day, Source: x.Source, Tenant: x.Tenant, Wallet: x.Wallet, Mode: x.Mode})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	detail := map[string]any{"state": state, "was": x.State}
	if x.Tenant != nil && x.Person == nil {
		detail["tenant"] = x.Tenant
	}
	if err := ops.Audit(ctx, s.Store.Pool, operatorFrom(ctx).Actor(), "money.records.check", strings.TrimSpace(target), detail); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": state})
}
