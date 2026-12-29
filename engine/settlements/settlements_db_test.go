package settlements_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/leaks"
	"github.com/israel-duff/taskiem/engine/moneylog"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/settlements"
)

var ctx = context.Background()

const channel = "paystack/main"

// fakeRail answers the payouts and payments it is given.
type fakeRail struct {
	invoicing.CapabilityRails // what the tests do not ask of it
	list                      []any
	payments                  map[string][]any
	cut                       bool // the payouts are more than one read holds
	cutOne                    string
	err                       error
	errOne                    map[string]error // payouts whose payments cannot be read
	calls                     []map[string]any
	hears                     bool // lists no payouts, only the payments in one
}

func (f *fakeRail) rail() invoicing.Rail {
	return invoicing.Rail{Connector: "paystack", Connection: "main", Name: "Paystack",
		Caps: map[string]connector.CapabilityMap{"list_settlements": {}, "settlement_payments": {}}}
}
func (f *fakeRail) Capable(context.Context, uuid.UUID, string) ([]invoicing.Rail, error) {
	return []invoicing.Rail{f.rail()}, nil
}
func (f *fakeRail) ResolveChannel(_ context.Context, _ uuid.UUID, ch, capability string) (invoicing.Rail, error) {
	if ch != channel || f.hears && capability == "list_settlements" {
		return invoicing.Rail{}, invoicing.ErrNoRail
	}
	return f.rail(), nil
}
func (f *fakeRail) Call(_ context.Context, _ uuid.UUID, _ invoicing.Rail, capability string, in map[string]any, _ effects.KeyInput) (map[string]any, error) {
	in["_"] = capability
	f.calls = append(f.calls, in)
	if f.err != nil {
		return nil, f.err
	}
	if capability == "list_settlements" {
		return map[string]any{"settlements": f.list, "truncated": f.cut}, nil
	}
	id, _ := in["settlement_id"].(string)
	if err := f.errOne[id]; err != nil {
		return nil, err
	}
	return map[string]any{"payments": f.payments[id], "truncated": f.cutOne == id}, nil
}

type world struct {
	t    *testing.T
	env  *rt.Env
	rail *fakeRail
	r    *settlements.Reader
	now  time.Time
}

func newWorld(t *testing.T) *world {
	env := rt.New(t)
	w := &world{t: t, env: env, rail: &fakeRail{payments: map[string][]any{}}, now: time.Now().UTC().Truncate(time.Second)}
	w.connect("paystack", "main", "live")
	w.r = &settlements.Reader{Pool: env.DB.App, Rails: w.rail, Connectors: func() []string { return []string{"paystack"} }, Now: func() time.Time { return w.now }}
	return w
}

func (w *world) connect(connector, name string, mode any) {
	w.t.Helper()
	w.exec(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode)
		VALUES (gen_random_uuid(), $1, 'prod', $2, $3, 'api_key', 'active', $4)`, connector, name, mode)
}

// exec runs q as the database's owner; $1 is the tenant.
func (w *world) exec(q string, args ...any) {
	w.t.Helper()
	if _, err := w.env.DB.Admin.Exec(ctx, q, append([]any{w.env.Tenant}, args...)...); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) sources() []settlements.Source {
	w.t.Helper()
	var out []settlements.Source
	w.in(func(tx pgx.Tx) (err error) {
		out, err = settlements.Sources(ctx, tx, w.env.Tenant)
		return err
	})
	return out
}

func (w *world) in(fn func(pgx.Tx) error) {
	w.t.Helper()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, fn); err != nil {
		w.t.Fatal(err)
	}
}

// look reads again, some hours later.
func (w *world) look() error {
	w.now = w.now.Add(4 * time.Hour)
	return w.r.Look(ctx, w.env.Tenant, channel)
}

func (w *world) sale(ref string, kobo int64, ago time.Duration) {
	w.t.Helper()
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	if _, err := log.RecordEvent(ctx, w.env.Tenant, "prod", "paystack", "main", "payment.received",
		map[string]any{"payment_id": ref, "amount_kobo": kobo, "paid_at": time.Now().Add(-ago).UTC().Format(time.RFC3339)}); err != nil {
		w.t.Fatal(err)
	}
}

func payout(id, status string, gross, fee, net int64, at time.Time) map[string]any {
	return map[string]any{"settlement_id": id, "status": status, "gross_kobo": gross, "fee_kobo": fee, "net_kobo": net, "currency": "NGN", "settled_at": at.UTC().Format(time.RFC3339)}
}

func pay(ref string, kobo int64, ago time.Duration) map[string]any {
	return map[string]any{"reference": ref, "amount_kobo": kobo, "fee_kobo": kobo / 100, "occurred_at": time.Now().Add(-ago).UTC().Format(time.RFC3339)}
}

func (w *world) list() []settlements.Settlement {
	w.t.Helper()
	var out []settlements.Settlement
	w.in(func(tx pgx.Tx) (err error) {
		out, _, err = settlements.List(ctx, tx, w.env.Tenant, settlements.LateBefore(time.Now()), nil, 50)
		return err
	})
	return out
}

func (w *world) held() []settlements.Held {
	w.t.Helper()
	var out []settlements.Held
	w.in(func(tx pgx.Tx) (err error) {
		out, err = settlements.HeldNow(ctx, tx, w.env.Tenant)
		return err
	})
	return out
}

// open are the open payout leaks, by kind.
func (w *world) open() map[string]int64 {
	w.t.Helper()
	if _, err := (&leaks.Detector{Pool: w.env.DB.App}).Tenant(ctx, w.env.Tenant); err != nil {
		w.t.Fatal(err)
	}
	out := map[string]int64{}
	w.in(func(tx pgx.Tx) error {
		list, err := leaks.List(ctx, tx, w.env.Tenant, "open", 50)
		for _, l := range list {
			switch l.Kind {
			case "payout_late", "payout_missing", "not_paid_out", "fee":
				out[l.Kind] += l.AmountKobo
			}
		}
		return err
	})
	return out
}

const dayLong = 24 * time.Hour

func TestPayoutsAreKeptAndCheckedAgainstTheSales(t *testing.T) {
	w := newWorld(t)
	w.sale("A", 1000000, 12*dayLong)
	w.sale("B", 2000000, 3*dayLong)
	w.sale("LEFT", 500000, 11*dayLong) // in no payout, though B, days newer, is
	w.sale("NEW", 700000, time.Hour)   // held
	w.rail.list = []any{
		payout("1", "paid", 1000000, 10000, 990000, time.Now().Add(-11*dayLong)),
		payout("2", "paid", 2000000, 20000, 1880000, time.Now().Add(-2*dayLong)), // ₦1,000 taken back
	}
	w.rail.payments["1"] = []any{pay("A", 1000000, 12*dayLong)}
	w.rail.payments["2"] = []any{pay("B", 2000000, 3*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	got := w.list()
	if len(got) != 2 || got[0].PayID != "2" || got[0].Name != "Paystack" || got[0].TakenKobo != 100000 || got[0].Payments != 1 || got[0].Unheard != 0 || got[0].Late {
		t.Fatalf("payouts %+v", got)
	}
	if h := w.held(); len(h) != 1 || h[0].Kobo != 1200000 || h[0].Payments != 2 {
		t.Errorf("held %+v", h)
	}
	if o := w.open(); len(o) != 1 || o["not_paid_out"] != 500000 {
		t.Errorf("leaks %v", o)
	}
	// Payments are linked to the log.
	w.in(func(tx pgx.Tx) error {
		_, pays, err := settlements.Get(ctx, tx, w.env.Tenant, got[0].ID, time.Now())
		if err == nil && (len(pays) != 1 || pays[0].EntryID == nil) {
			t.Errorf("payments %+v", pays)
		}
		return err
	})
	// The payout that has it comes: nothing is left out, and the leak
	// closes by itself.
	w.rail.list = append(w.rail.list, payout("3", "paid", 500000, 5000, 495000, time.Now()))
	w.rail.payments["3"] = []any{pay("LEFT", 500000, 11*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); len(o) != 0 {
		t.Errorf("leaks after it came %v", o)
	}
	if h := w.held(); len(h) != 1 || h[0].Kobo != 700000 {
		t.Errorf("held %+v", h)
	}
	// Charged above the rate agreed, as the payout says: the payments
	// carry no fee of their own.
	w.in(func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO money_fee_rates (tenant_id, channel, percent_bp) VALUES ($1, $2, 50)`, w.env.Tenant, channel)
		return err
	})
	if o := w.open(); o["fee"] != 5000+10000+2500 {
		t.Errorf("overcharged: %v", o)
	}
	// Nothing here is money in.
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_entries WHERE tenant_id = $1`, w.env.Tenant).Scan(&n); err != nil || n != 4 {
		t.Errorf("%d entries %v", n, err)
	}
}

func TestLateFailedAndMissingPayouts(t *testing.T) {
	w := newWorld(t)
	old := payout("1", "pending", 100000, 0, 100000, time.Now().Add(-12*dayLong))
	w.rail.list = []any{old, payout("2", "pending", 200000, 0, 200000, time.Now()), payout("3", "unknown", 300000, 0, 300000, time.Now().Add(-12*dayLong))}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); len(o) != 1 || o["payout_late"] != 100000 {
		t.Fatalf("late: %v", o)
	}
	// Paid after all: the leak closes. Then the owner says it never came.
	old["status"] = "paid"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); len(o) != 0 {
		t.Fatalf("paid since: %v", o)
	}
	ids := map[string]uuid.UUID{}
	for _, s := range w.list() {
		ids[s.PayID] = s.ID
	}
	say := func(id uuid.UUID, missing bool) (err error) {
		w.in(func(tx pgx.Tx) error {
			err = settlements.SayMissing(ctx, tx, w.env.Tenant, id, missing, "user:ada", time.Now())
			return nil
		})
		return err
	}
	if err := say(ids["2"], true); !errors.Is(err, settlements.ErrNotPaid) {
		t.Errorf("one not paid yet said to be missing: %v", err)
	}
	if err := say(uuid.New(), true); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("no such payout: %v", err)
	}
	if err := say(ids["1"], true); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); len(o) != 1 || o["payout_missing"] != 100000 {
		t.Errorf("missing: %v", o)
	}
	// Read again, it stays said; taken back, the leak closes.
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); o["payout_missing"] != 100000 {
		t.Errorf("forgotten at a read: %v", o)
	}
	if err := say(ids["1"], false); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); len(o) != 0 {
		t.Errorf("taken back: %v", o)
	}
	old["status"] = "failed"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); o["payout_late"] != 100000 {
		t.Errorf("failed: %v", o)
	}
}

// A payout read only in part, or a read that failed, never says a sale is
// held or left out.
func TestNothingIsSaidOnHalfARead(t *testing.T) {
	w := newWorld(t)
	w.sale("A", 1000000, 12*dayLong)
	w.rail.err = errors.New("no answer")
	if err := w.look(); err == nil {
		t.Fatal("a failure is not said")
	}
	if h := w.held(); len(h) != 0 {
		t.Errorf("held after a failure: %+v", h)
	}
	w.rail.err = nil
	w.rail.list = []any{payout("1", "paid", 9000000, 0, 9000000, time.Now().Add(-dayLong))}
	w.rail.payments["1"] = []any{pay("Z", 2000000, dayLong)}
	w.rail.cutOne = "1"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if h, o := w.held(), w.open(); len(h) != 0 || len(o) != 0 {
		t.Errorf("held %+v, leaks %v", h, o)
	}
}

// A connection is read once in three hours, whoever asks, and a payment
// moves only from a payout that failed.
func TestReadOnceAndPaymentsMoveFromAFailedPayout(t *testing.T) {
	w := newWorld(t)
	one := payout("1", "paid", 100000, 0, 100000, time.Now().Add(-2*dayLong))
	w.rail.list = []any{one}
	w.rail.payments["1"] = []any{pay("A", 100000, 3*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	n := len(w.rail.calls)
	if err := w.r.Look(ctx, w.env.Tenant, channel); err != nil || len(w.rail.calls) != n {
		t.Errorf("read again at once: %d calls, %v", len(w.rail.calls)-n, err)
	}
	if err := w.look(); err != nil || len(w.rail.calls) != n+1 {
		t.Errorf("an unchanged payout's payments read again: %d calls, %v", len(w.rail.calls)-n, err)
	}
	w.rail.list = append(w.rail.list, payout("2", "paid", 100000, 0, 100000, time.Now().Add(-dayLong)))
	w.rail.payments["2"] = w.rail.payments["1"]
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	of := func() map[string]int {
		m := map[string]int{}
		for _, s := range w.list() {
			m[s.PayID] = s.Payments
		}
		return m
	}
	if m := of(); m["1"] != 1 || m["2"] != 0 {
		t.Errorf("in two payouts: %v", m)
	}
	one["status"] = "failed"
	w.rail.list[1].(map[string]any)["status"] = "pending"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if m := of(); m["1"] != 0 || m["2"] != 1 {
		t.Errorf("after the first failed: %v", m)
	}
}

// A rail that lists no payouts says each as it pays it: heard twice it is
// one, its payments are read, and nothing is said of what it holds.
func TestHeardPayouts(t *testing.T) {
	w := newWorld(t)
	w.rail.hears = true
	w.sale("A", 1000000, 12*dayLong)
	w.sale("B", 2000000, 3*dayLong)
	for range 2 {
		w.in(func(tx pgx.Tx) error {
			return settlements.Heard(ctx, tx, w.env.Tenant, channel, "Monnify", map[string]any{"settlement_id": "S1", "net_kobo": int64(1980000)}, time.Now())
		})
	}
	w.rail.payments["S1"] = []any{pay("B", 2000000, 3*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	got := w.list()
	if len(got) != 1 || got[0].Name != "Paystack" || got[0].Status != "paid" || got[0].NetKobo != 1980000 || got[0].Payments != 1 {
		t.Fatalf("heard: %+v", got)
	}
	if h, o := w.held(), w.open(); len(h) != 0 || len(o) != 0 {
		t.Errorf("held %+v, leaks %v", h, o)
	}
}

// Money put in the business's balance with the company is not said to have
// reached its bank, nor asked about there.
func TestPaidToTheBalance(t *testing.T) {
	w := newWorld(t)
	one := payout("1", "paid", 100000, 0, 100000, time.Now().Add(-dayLong))
	one["destination"] = "balance"
	w.rail.list = []any{one}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	got := w.list()
	if len(got) != 1 || got[0].Destination != "balance" {
		t.Fatalf("%+v", got)
	}
	w.in(func(tx pgx.Tx) error {
		if err := settlements.SayMissing(ctx, tx, w.env.Tenant, got[0].ID, true, "user:ada", time.Now()); !errors.Is(err, settlements.ErrNotPaid) {
			t.Errorf("said missing: %v", err)
		}
		return nil
	})
}

// Businesses that do not use Money are passed over, however many: they do
// not hold back the ones that do.
func TestBusinessesWithoutMoneyHoldNobodyBack(t *testing.T) {
	w := newWorld(t)
	other := uuid.New()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenants (id, name, plan_id) VALUES ($1, 'No Money', gen_random_uuid())`, []any{other}},
		{`INSERT INTO business_areas (tenant_id, area, enabled, updated_by) VALUES ($1, 'money', false, 'test')`, []any{other}},
		{`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode)
			SELECT gen_random_uuid(), $1, 'prod', 'paystack', 'c' || n, 'api_key', 'active', 'live' FROM generate_series(1, 250) n`, []any{other}},
		{`INSERT INTO money_settlement_reads (tenant_id, channel, last_run_at) VALUES ($1, 'paystack/main', now() - interval '4 hours')`, []any{w.env.Tenant}},
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.r.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if len(w.rail.calls) != 1 {
		t.Errorf("%d reads, want this business's one", len(w.rail.calls))
	}
}

func TestTargets(t *testing.T) {
	w := newWorld(t)
	w.connect("paystack", "trial", "test")
	w.connect("slack", "main", nil)
	// Not live, disconnected, or read an hour ago: not due.
	for _, q := range []string{
		`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode) VALUES (gen_random_uuid(), $1, 'dev', 'paystack', 'dev', 'api_key', 'active', 'live')`,
		`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode) VALUES (gen_random_uuid(), $1, 'prod', 'paystack', 'gone', 'api_key', 'disabled', 'live')`,
		`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode) VALUES (gen_random_uuid(), $1, 'prod', 'paystack', 'read', 'api_key', 'active', 'live')`,
		`INSERT INTO money_settlement_reads (tenant_id, channel, last_run_at) VALUES ($1, 'paystack/read', now() - interval '1 hour')`,
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, q, w.env.Tenant); err != nil {
			t.Fatal(err)
		}
	}
	var due []string
	if err := w.env.DB.App.QueryRow(ctx, `SELECT array_agg(channel) FROM taskiem_money_settlement_targets('{paystack}')`).Scan(&due); err != nil || len(due) != 1 || due[0] != channel {
		t.Errorf("due: %v %v", due, err)
	}
	if err := w.r.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if len(w.rail.calls) != 1 {
		t.Errorf("%d reads: %v", len(w.rail.calls), w.rail.calls)
	}
}

// One payout whose payments cannot be read says so, and holds up neither
// those before it nor what is known of the sales it cannot have.
func TestOnePayoutThatCannotBeRead(t *testing.T) {
	w := newWorld(t)
	w.sale("OLD", 1000000, 20*dayLong)
	w.sale("LEFT", 500000, 19*dayLong)
	w.sale("B", 2000000, 9*dayLong)
	w.sale("MAYBE", 300000, 2*dayLong) // it may be in the one not read
	w.rail.list = []any{
		payout("1", "paid", 1000000, 0, 1000000, time.Now().Add(-18*dayLong)),
		payout("2", "paid", 2000000, 0, 2000000, time.Now().Add(-8*dayLong)),
		payout("BAD", "paid", 900000, 0, 900000, time.Now().Add(-dayLong)),
	}
	w.rail.payments["1"] = []any{pay("OLD", 1000000, 20*dayLong)}
	w.rail.payments["2"] = []any{pay("B", 2000000, 9*dayLong)}
	w.rail.errOne = map[string]error{"BAD": fmt.Errorf("404: %w", effects.ErrFatal)}
	for i := range 3 {
		if err := w.look(); err != nil {
			t.Fatal(err)
		}
		of := map[string]settlements.Settlement{}
		for _, s := range w.list() {
			of[s.PayID] = s
		}
		if of["1"].Payments != 1 || of["2"].Payments != 1 || of["1"].Listed != "whole" {
			t.Fatalf("the others: %+v", of)
		}
		if want := map[bool]string{true: "no", false: "whole"}[i == 2]; of["BAD"].Listed != want {
			t.Errorf("look %d: listed %q, want %q", i, of["BAD"].Listed, want)
		}
	}
	if h, o := w.held(), w.open(); len(h) != 1 || h[0].Kobo != 500000 || o["not_paid_out"] != 500000 {
		t.Errorf("held %+v, leaks %v", h, o)
	}
	w.in(func(tx pgx.Tx) error {
		src, err := settlements.Sources(ctx, tx, w.env.Tenant)
		if len(src) != 1 || src[0].LastOKAt == nil || src[0].Failing || src[0].Unlisted != 1 {
			t.Errorf("sources %+v", src)
		}
		return err
	})
	w.rail.errOne = nil
	w.rail.payments["BAD"] = []any{pay("OTHER", 900000, 2*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if h := w.held(); len(h) != 1 || h[0].Kobo != 800000 {
		t.Errorf("held once it is read: %+v", h)
	}
}

// A company that answers for no payout, where it cannot be asked for a list
// of them, is failing.
func TestNoPayoutCanBeRead(t *testing.T) {
	w := newWorld(t)
	w.rail.hears, w.rail.err = true, fmt.Errorf("system busy: %w", effects.ErrRetryable)
	for i := range 5 {
		w.in(func(tx pgx.Tx) error {
			return settlements.Heard(ctx, tx, w.env.Tenant, channel, "Monnify", map[string]any{"settlement_id": fmt.Sprint("S", i), "net_kobo": int64(1000)}, time.Now())
		})
	}
	if err := w.look(); err == nil || len(w.rail.calls) != 3 {
		t.Errorf("%v after %d calls", err, len(w.rail.calls))
	}
}

// One payout with more payments than a read holds silences only the sales
// it could have.
func TestACutOffPayoutSilencesOnlyItsOwnSales(t *testing.T) {
	w := newWorld(t)
	w.sale("A", 1000000, 28*dayLong)
	w.sale("INCUT", 400000, 24*dayLong)
	w.sale("LEFT", 500000, 15*dayLong)
	w.sale("B", 2000000, 3*dayLong)
	w.rail.list = []any{
		payout("1", "paid", 1000000, 0, 1000000, time.Now().Add(-27*dayLong)),
		payout("CUT", "paid", 9000000, 0, 9000000, time.Now().Add(-22*dayLong)),
		payout("2", "paid", 2000000, 0, 2000000, time.Now().Add(-2*dayLong)),
	}
	w.rail.payments["1"] = []any{pay("A", 1000000, 28*dayLong)}
	w.rail.payments["CUT"] = []any{pay("Z", 2000000, 23*dayLong)}
	w.rail.payments["2"] = []any{pay("B", 2000000, 3*dayLong)}
	w.rail.cutOne = "CUT"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if h, o := w.held(), w.open(); len(h) != 1 || h[0].Kobo != 500000 || o["not_paid_out"] != 500000 {
		t.Errorf("held %+v, leaks %v", h, o)
	}
	for _, s := range w.list() {
		if want := map[bool]string{true: "partly", false: "whole"}[s.PayID == "CUT"]; s.Listed != want {
			t.Errorf("%s: listed %q", s.PayID, s.Listed)
		}
	}
}

// A payout leak stays open while Taskiem cannot see that its cause is gone,
// closes when it is, and opens again when it comes back.
func TestPayoutLeaksStayUntilSeenToBeOver(t *testing.T) {
	w := newWorld(t)
	w.sale("A", 1000000, 12*dayLong)
	w.sale("LEFT", 500000, 11*dayLong)
	w.sale("B", 2000000, 3*dayLong)
	late := payout("3", "pending", 700000, 0, 700000, time.Now().Add(-12*dayLong))
	w.rail.list = []any{
		payout("1", "paid", 1000000, 0, 1000000, time.Now().Add(-11*dayLong)),
		payout("2", "paid", 2000000, 0, 2000000, time.Now().Add(-2*dayLong)), late,
	}
	w.rail.payments["1"] = []any{pay("A", 1000000, 12*dayLong)}
	w.rail.payments["2"] = []any{pay("B", 2000000, 3*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	both := func(when string) {
		t.Helper()
		if o := w.open(); o["not_paid_out"] != 500000 || o["payout_late"] != 700000 {
			t.Errorf("%s: %v", when, o)
		}
	}
	both("at first")
	// A new payout is listed and its payments are not read yet; and the
	// company is not heard of for five days.
	w.exec(`UPDATE money_settlements SET payments_read_at = NULL WHERE tenant_id = $1 AND settlement_id = '1'`)
	both("a payout not read")
	w.exec(`UPDATE money_settlements SET read_at = read_at - interval '5 days' WHERE tenant_id = $1`)
	w.exec(`UPDATE money_settlement_reads SET last_ok_at = last_ok_at - interval '5 days' WHERE tenant_id = $1`)
	both("the company not heard of")

	late["status"] = "paid"
	w.rail.payments["3"] = []any{pay("LEFT", 500000, 11*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); len(o) != 0 {
		t.Errorf("paid: %v", o)
	}
	// The company takes it back: the same payout is late again, and the
	// sale in it is in none that did not fail.
	late["status"] = "pending"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); o["payout_late"] != 700000 {
		t.Errorf("late again: %v", o)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_leak_events WHERE tenant_id = $1 AND action = 'reopened' AND by = 'system:leaks'`, w.env.Tenant).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d reopened, %v", n, err)
	}
	// One a person closed stays closed.
	w.exec(`UPDATE money_leaks SET status = 'written_off', closed_at = now(), closed_by = 'user:ada' WHERE tenant_id = $1 AND kind = 'payout_late'`)
	if o := w.open(); o["payout_late"] != 0 {
		t.Errorf("opened over a person: %v", o)
	}
}

// A failed payout is a leak until the company sends its payments again,
// also when the new one was read before the old one failed; and one said
// to be missing that then fails is one leak.
func TestAFailedPayoutSentAgain(t *testing.T) {
	w := newWorld(t)
	one := payout("1", "paid", 200000, 0, 200000, time.Now().Add(-3*dayLong))
	w.rail.list = []any{one}
	w.rail.payments["1"] = []any{pay("A", 200000, 4*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	w.in(func(tx pgx.Tx) error {
		return settlements.SayMissing(ctx, tx, w.env.Tenant, w.list()[0].ID, true, "user:ada", time.Now())
	})
	if o := w.open(); len(o) != 1 || o["payout_missing"] != 200000 {
		t.Fatalf("missing: %v", o)
	}
	two := payout("2", "paid", 200000, 0, 200000, time.Now().Add(-dayLong))
	w.rail.list = append(w.rail.list, two)
	w.rail.payments["2"] = w.rail.payments["1"]
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	delete(w.rail.payments, "2")
	one["status"] = "failed"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); len(o) != 1 || o["payout_late"] != 200000 {
		t.Errorf("failed and not sent again: %v", o)
	}
	if s := w.list()[1]; s.PayID != "1" || s.MissingAt != nil || s.SentAgain {
		t.Errorf("failed: %+v", s)
	}
	one["status"] = "paid"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	w.rail.payments["2"] = w.rail.payments["1"]
	one["status"] = "failed"
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if o := w.open(); len(o) != 0 {
		t.Errorf("sent again: %v", o)
	}
	if s := w.list()[1]; s.PayID != "1" || !s.SentAgain {
		t.Errorf("sent again: %+v", s)
	}
}

// A paid payout the company lists before its payments is asked about again,
// and until it answers its sales are not said to be held or left out.
func TestAPayoutListedBeforeItsPayments(t *testing.T) {
	w := newWorld(t)
	w.sale("A", 1000000, 12*dayLong)
	w.sale("B", 2000000, 3*dayLong)
	w.rail.list = []any{
		payout("1", "paid", 1000000, 0, 1000000, time.Now().Add(-11*dayLong)),
		payout("2", "paid", 2000000, 0, 2000000, time.Now().Add(-2*dayLong)),
		payout("NONE", "paid", 0, 0, 0, time.Now().Add(-dayLong)),
	}
	w.rail.payments["2"] = []any{pay("B", 2000000, 3*dayLong)}
	for i := range 3 {
		if err := w.look(); err != nil {
			t.Fatal(err)
		}
		if h, o := w.held(), w.open(); len(h) != 0 || len(o) != 0 {
			t.Errorf("look %d: held %+v, leaks %v", i, h, o)
		}
	}
	of := map[string]string{}
	for _, s := range w.list() {
		of[s.PayID] = s.Listed
	}
	if of["1"] != "no" || of["2"] != "whole" || of["NONE"] != "whole" { // one of nothing has none to list
		t.Errorf("listed %v", of)
	}
	if src := w.sources(); len(src) != 1 || src[0].Failing || src[0].Unlisted != 1 {
		t.Errorf("sources %+v", src)
	}
	w.rail.payments["1"] = []any{pay("A", 1000000, 12*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if got := w.list()[2]; got.PayID != "1" || got.Listed != "whole" || got.Payments != 1 {
		t.Errorf("once it lists them: %+v", got)
	}
}

// A failed payout is known to be sent again when one of its payments was
// refunded in between, or when the company lists none for it and pays the
// same amount later; and nothing is said before that is known.
func TestAFailedPayoutSentAgainInPart(t *testing.T) {
	w := newWorld(t)
	day := func(n int) time.Time { return time.Now().Add(-time.Duration(n) * dayLong) }
	w.rail.list = []any{
		payout("F1", "failed", 600000, 0, 600000, day(20)),
		payout("P1", "paid", 400000, 0, 400000, day(18)),
		payout("F2", "failed", 700000, 0, 700000, day(12)), // lists none
		payout("P2", "paid", 700000, 0, 700000, day(10)),
		payout("F3", "failed", 900000, 0, 900000, day(6)), // lists none, and P3 has a sale made since
		payout("P3", "paid", 900000, 0, 900000, day(4)),
	}
	w.rail.payments["F1"] = []any{pay("A", 200000, 21*dayLong), pay("B", 200000, 21*dayLong), pay("REFUNDED", 200000, 21*dayLong)}
	w.rail.payments["P1"] = []any{pay("A", 200000, 21*dayLong), pay("B", 200000, 21*dayLong)}
	w.rail.payments["P2"] = []any{pay("C", 700000, 13*dayLong)}
	w.rail.payments["P3"] = []any{pay("D", 900000, 5*dayLong)}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	for _, s := range w.list() {
		if want := s.PayID == "F1" || s.PayID == "F2"; s.SentAgain != want {
			t.Errorf("%s sent again: %v", s.PayID, s.SentAgain)
		}
	}
	if o := w.open(); len(o) != 1 || o["payout_late"] != 900000 {
		t.Errorf("leaks %v", o)
	}
	// Not read yet, neither the failed one nor one after it: not told of.
	for _, id := range []string{"F3", "P3"} {
		w.exec(`DELETE FROM money_leaks WHERE tenant_id = $1`)
		w.exec(`UPDATE money_settlements SET payments_read_at = CASE WHEN settlement_id <> $2 THEN now() END WHERE tenant_id = $1`, id)
		if o := w.open(); len(o) != 0 {
			t.Errorf("%s not read yet: %v", id, o)
		}
	}
}

// Of a company no longer connected, nothing is said to be held or on its
// way, a late payout is not one to chase, and the page is told so.
func TestADisconnectedCompany(t *testing.T) {
	w := newWorld(t)
	w.sale("NEW", 700000, time.Hour)
	w.rail.list = []any{payout("1", "pending", 500000, 0, 500000, time.Now().Add(-12*dayLong))}
	if err := w.look(); err != nil {
		t.Fatal(err)
	}
	if h, o := w.held(), w.open(); len(h) != 1 || o["payout_late"] != 500000 {
		t.Fatalf("connected: held %+v, leaks %v", h, o)
	}
	if src := w.sources(); len(src) != 1 || !src[0].Connected {
		t.Errorf("connected: %+v", src)
	}
	w.exec(`UPDATE money_settlement_reads SET failures = 3 WHERE tenant_id = $1`)
	w.exec(`DELETE FROM connections WHERE tenant_id = $1 AND connector = 'paystack'`)
	if h, o := w.held(), w.open(); len(h) != 0 || len(o) != 0 {
		t.Errorf("disconnected: held %+v, leaks %v", h, o)
	}
	if s := w.list()[0]; s.Status != "unknown" || s.Late {
		t.Errorf("the payout: %+v", s)
	}
	if src := w.sources(); len(src) != 1 || src[0].Connected || src[0].Failing || src[0].LastOKAt == nil {
		t.Errorf("disconnected: %+v", src)
	}
	var note string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT note FROM money_leaks WHERE tenant_id = $1 AND kind = 'payout_late'`, w.env.Tenant).Scan(&note); err != nil || note != "Paystack is not connected now, so Taskiem cannot see whether it paid this" {
		t.Errorf("why it closed: %q %v", note, err)
	}
	// Connected again under another name: the old one is not told of.
	w.connect("paystack", "second", "live")
	if src := w.sources(); len(src) != 0 {
		t.Errorf("connected again: %+v", src)
	}
	w.connect("paystack", "main", "live")
	if h, o := w.held(), w.open(); len(h) != 1 || o["payout_late"] != 500000 {
		t.Errorf("connected as before: held %+v, leaks %v", h, o)
	}
}
