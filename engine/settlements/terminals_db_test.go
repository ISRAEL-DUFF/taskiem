package settlements_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/leaks"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/settlements"
)

const opay, monie = "opay_business/main", "moniepoint_pos/shop"

// pos records what a terminal's company said of a sale.
func (w *world) pos(channel, event, ref, status string, kobo int64, at time.Time, more map[string]any) {
	w.t.Helper()
	f := map[string]any{"reference": ref, "status": status, "amount_kobo": kobo, "terminal": "T1", "method": "card", "occurred_at": at.UTC().Format(time.RFC3339)}
	for k, v := range more {
		f[k] = v
	}
	conn, name, _ := strings.Cut(channel, "/")
	if _, err := (&moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}).RecordEvent(ctx, w.env.Tenant, "prod", conn, name, event, f); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) days(before string, limit int) ([]settlements.Day, string) {
	w.t.Helper()
	var out []settlements.Day
	var next string
	w.in(func(tx pgx.Tx) (err error) {
		out, next, err = settlements.Days(ctx, tx, w.env.Tenant, before, limit)
		return err
	})
	return out, next
}

func (w *world) sales(channel, day string) []settlements.Sale {
	w.t.Helper()
	var out []settlements.Sale
	w.in(func(tx pgx.Tx) (err error) {
		out, err = settlements.SalesOn(ctx, tx, w.env.Tenant, channel, day)
		return err
	})
	return out
}

func charged(fee, settled int64) map[string]any {
	return map[string]any{"fee_kobo": fee, "settled_kobo": settled}
}

// A day on the terminals: each sale once however often it was reported,
// what the company says was charged and reached the account, cash given
// out, and nothing of a sale that did not go through.
func TestDaysOnTheTerminals(t *testing.T) {
	w := newWorld(t)
	mon := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	w.pos(opay, "pos.sale", "A", "pending", 1000000, mon, nil)
	w.pos(opay, "pos.sale", "A", "approved", 1000000, mon, charged(5000, 995000))
	w.pos(opay, "pos.sale", "B", "approved", 200000, mon.Add(time.Hour), charged(1000, 189000)) // ₦100 more taken off
	w.pos(opay, "pos.sale", "C", "declined", 700000, mon, nil)
	w.pos(opay, "pos.sale", "D", "approved", 300000, mon, charged(0, 300000))
	w.pos(opay, "pos.sale", "D", "reversed", 300000, mon, nil)
	w.pos(opay, "pos.sale", "E", "pending", 400000, mon, nil)
	w.pos(opay, "pos.sale", "LATE", "approved", 50000, mon.Add(13*time.Hour+30*time.Minute), charged(0, 50000)) // 00:30 on Tuesday in Lagos
	w.pos(monie, "pos.sale", "M", "approved", 600000, mon, nil)
	w.pos(monie, "pos.withdrawal", "W", "approved", 2000000, mon, nil)
	w.sale("ONLINE", 900000, time.Hour) // not a terminal

	got, next := w.days("", 10)
	if len(got) != 3 || next != "" {
		t.Fatalf("days %+v next %q", got, next)
	}
	if d := got[0]; d.Day != "2026-12-22" || d.Sales != 1 || d.SalesKobo != 50000 {
		t.Errorf("the day in Lagos: %+v", d)
	}
	if d := got[1]; d.Day != "2026-12-21" || d.Name != "Moniepoint" || d.Sales != 1 || d.SalesKobo != 600000 || d.Withdrawals != 1 || d.WithdrawnKobo != 2000000 || d.ReachedKobo != 2600000 || d.Untold != 2 {
		t.Errorf("Moniepoint: %+v", d)
	}
	if d := got[2]; d.Name != "OPay" || d.Sales != 2 || d.SalesKobo != 1200000 || d.FeeKobo != 6000 || d.TakenKobo != 10000 || d.ReachedKobo != 1184000 || d.Untold != 0 || d.Pending != 1 || d.Missing != 0 {
		t.Errorf("OPay: %+v", d)
	}
	if d := got[2]; d.SalesKobo+d.WithdrawnKobo-d.FeeKobo-d.TakenKobo != d.ReachedKobo {
		t.Errorf("does not add up: %+v", d)
	}
	one, next := w.days("", 1)
	if len(one) != 1 || next != "2026-12-22" {
		t.Fatalf("first page %+v next %q", one, next)
	}
	if rest, next := w.days(next, 1); len(rest) != 2 || next != "" {
		t.Errorf("second page %+v next %q", rest, next)
	}
	list := w.sales(opay, "2026-12-21")
	if len(list) != 3 || list[0].Reference != "B" || *list[0].ReachedKobo != 189000 || list[0].Name != "OPay" || *list[0].Terminal != "T1" {
		t.Errorf("sales %+v", list)
	}
}

// Someone says a sale did not reach the account: it is a leak until they
// take it back or the company reverses it.
func TestSaleSaidMissing(t *testing.T) {
	w := newWorld(t)
	at := time.Now().Add(-48 * time.Hour)
	day := at.In(time.FixedZone("WAT", 3600)).Format(time.DateOnly)
	w.pos(opay, "pos.sale", "A", "approved", 1000000, at, charged(5000, 995000))
	w.pos(opay, "pos.sale", "P", "pending", 1000000, at, nil)
	w.sale("ONLINE", 900000, time.Hour)
	say := func(id uuid.UUID, missing bool) error {
		var err error
		w.in(func(tx pgx.Tx) error {
			err = settlements.SaySaleMissing(ctx, tx, w.env.Tenant, id, missing, "user:ada", time.Now())
			return nil
		})
		return err
	}
	leaking := func() (n int64, detail string) {
		if _, err := (&leaks.Detector{Pool: w.env.DB.App}).Tenant(ctx, w.env.Tenant); err != nil {
			t.Fatal(err)
		}
		w.in(func(tx pgx.Tx) error {
			list, err := leaks.List(ctx, tx, w.env.Tenant, "open", 50)
			for _, l := range list {
				if l.Kind == "sale_missing" {
					n, detail = n+l.AmountKobo, l.Detail
				}
			}
			return err
		})
		return n, detail
	}
	ids := map[string]uuid.UUID{}
	for _, s := range w.sales(opay, day) {
		ids[s.Reference] = s.EntryID
	}
	if err := say(ids["P"], true); !errors.Is(err, settlements.ErrNotPaid) {
		t.Errorf("a sale not finished: %v", err)
	}
	if err := say(uuid.New(), true); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("no such sale: %v", err)
	}
	for range 2 {
		if err := say(ids["A"], true); err != nil {
			t.Fatal(err)
		}
	}
	if n, detail := leaking(); n != 995000 || !strings.Contains(detail, "OPay says a sale of ₦9,950 on") {
		t.Errorf("leak %d %q", n, detail)
	}
	if d, _ := w.days("", 5); len(d) != 1 || d[0].Missing != 1 {
		t.Errorf("the day %+v", d)
	}
	if err := say(ids["A"], false); err != nil {
		t.Fatal(err)
	}
	if n, _ := leaking(); n != 0 {
		t.Errorf("taken back, still %d", n)
	}
	if err := say(ids["A"], true); err != nil {
		t.Fatal(err)
	}
	w.pos(opay, "pos.sale", "A", "reversed", 1000000, at, nil)
	if n, _ := leaking(); n != 0 {
		t.Errorf("reversed, still %d", n)
	}
}

// salesRail answers list_sales, terminal by terminal.
type salesRail struct {
	invoicing.CapabilityRails // what the tests do not ask of it
	sales                     map[string][]any
	fail                      map[string]error
	most                      int // sales one read holds; 0 for any number
	asked                     []map[string]any
	// is answers get_sale, by reference, where the company has it.
	is     map[string]any
	looked []string
}

func (f *salesRail) rail() invoicing.Rail {
	return invoicing.Rail{Connector: "opay_business", Connection: "main", Name: "OPay Business (terminals)", Caps: map[string]connector.CapabilityMap{"list_sales": {}, "get_sale": {}}}
}
func (f *salesRail) Capable(context.Context, uuid.UUID, string) ([]invoicing.Rail, error) {
	return []invoicing.Rail{f.rail()}, nil
}
func (f *salesRail) ResolveChannel(_ context.Context, _ uuid.UUID, ch, capability string) (invoicing.Rail, error) {
	if ch != opay || capability != "list_sales" {
		return invoicing.Rail{}, invoicing.ErrNoRail
	}
	return f.rail(), nil
}
func (f *salesRail) Call(_ context.Context, _ uuid.UUID, _ invoicing.Rail, capability string, in map[string]any, _ effects.KeyInput) (map[string]any, error) {
	if capability == "get_sale" {
		ref, _ := in["reference"].(string)
		f.looked = append(f.looked, ref)
		if f.is[ref] == nil {
			return nil, fmt.Errorf("no such order: %w", effects.ErrFatal)
		}
		return map[string]any{"sale": f.is[ref]}, nil
	}
	f.asked = append(f.asked, in)
	serial, _ := in["terminal"].(string)
	if err := f.fail[serial]; err != nil {
		return nil, err
	}
	since, _ := time.Parse(time.RFC3339, in["since"].(string))
	until, _ := time.Parse(time.RFC3339, in["until"].(string))
	if until.Sub(since) > 6*24*time.Hour {
		return nil, errors.New("too many days")
	}
	if f.most == 0 {
		return map[string]any{"sales": f.sales[serial]}, nil
	}
	// As OPay: whole days, the first most of them.
	wat := time.FixedZone("WAT", 3600)
	first, last := since.In(wat).Format(time.DateOnly), until.In(wat).Format(time.DateOnly)
	list := []any{}
	for _, s := range f.sales[serial] {
		at, _ := time.Parse(time.RFC3339, s.(map[string]any)["occurred_at"].(string))
		if d := at.In(wat).Format(time.DateOnly); d >= first && d <= last {
			list = append(list, s)
		}
	}
	return map[string]any{"sales": list[:min(len(list), f.most)], "truncated": len(list) > f.most}, nil
}

// A sale whose notice never came is found by asking the company, once; one
// heard is not written twice; the owners are told, but not of what the
// first look finds; and a terminal handed back does not count as a
// failure.
func TestSalesAreReadBack(t *testing.T) {
	w := newWorld(t)
	f := &salesRail{sales: map[string][]any{}, fail: map[string]error{"OLD": errors.New("no account bound")}}
	r := &settlements.Reader{Pool: w.env.DB.App, Rails: f, Connectors: func() []string { return []string{"opay_business"} }, Now: func() time.Time { return w.now },
		Log: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode, created_at)
		VALUES (gen_random_uuid(), $1, 'prod', 'opay_business', 'main', 'api_key', 'active', 'live', now() - interval '20 days')`, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	at := w.now.Add(-26 * time.Hour)
	sold := func(ref string, kobo int64, at time.Time) map[string]any {
		return map[string]any{"reference": ref, "amount_kobo": kobo, "fee_kobo": int64(100), "settled_kobo": kobo - 100, "status": "approved", "occurred_at": at.UTC().Format(time.RFC3339), "method": "card"}
	}
	w.pos(opay, "pos.sale", "HEARD", "approved", 100000, at, charged(100, 99900))
	w.pos(opay, "pos.sale", "LONGAGO", "approved", 100000, w.now.Add(-19*dayLong), map[string]any{"terminal": "OLD"})
	f.sales["T1"] = []any{sold("HEARD", 100000, at), sold("FIRST", 200000, at), sold("BEFORE", 900000, w.now.Add(-25*dayLong))}
	count := func(q string) (n int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, q, w.env.Tenant).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	entries := `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND channel = 'opay_business/main'`
	told := `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'lookback_webhook_missed'`
	if err := r.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(entries); n != 3 { // HEARD, LONGAGO, FIRST; nothing from before it was connected
		t.Errorf("%d entries", n)
	}
	if n := count(told); n != 0 {
		t.Errorf("told of what the first look found")
	}
	if n := len(f.asked); n != 5 { // 20 days in four, and OLD once
		t.Errorf("%d asks: %v", n, f.asked)
	}
	var src []settlements.Source
	var payouts []settlements.Source
	w.in(func(tx pgx.Tx) (err error) {
		if src, err = settlements.TerminalSources(ctx, tx, w.env.Tenant); err != nil {
			return err
		}
		payouts, err = settlements.Sources(ctx, tx, w.env.Tenant)
		return err
	})
	if len(src) != 1 || src[0].Name != "OPay" || src[0].LastOKAt == nil || src[0].Failing || len(payouts) != 0 {
		t.Errorf("sources %+v, of payouts %+v", src, payouts)
	}

	w.now = w.now.Add(4 * time.Hour)
	f.asked = nil
	f.sales["T1"] = append(f.sales["T1"], sold("MISSED", 300000, w.now.Add(-2*time.Hour)), sold("JUSTNOW", 300000, w.now.Add(-time.Minute)))
	for range 2 {
		if err := r.Look(ctx, w.env.Tenant, opay); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(entries); n != 5 {
		t.Errorf("%d entries after the second look", n)
	}
	if n := count(told); n != 1 {
		t.Errorf("told %d times", n)
	}
	if len(f.asked) != 2 || f.asked[0]["terminal"] != "T1" {
		t.Errorf("asked again: %v", f.asked)
	}

	// More sales than one read holds: asked for a day at a time, and a day
	// still too full does not hold up the days after it.
	busy := w.now
	f.most, f.sales["T1"] = 2, nil
	for i := range 6 {
		f.sales["T1"] = append(f.sales["T1"], sold(fmt.Sprintf("BUSY%d", i), 1000, busy.Add(time.Duration(i-5)*12*time.Hour)))
	}
	w.now = w.now.Add(4 * time.Hour)
	before := count(entries)
	if err := r.Look(ctx, w.env.Tenant, opay); err != nil {
		t.Errorf("a busy terminal: %v", err)
	}
	if n := count(entries); n != before+6 {
		t.Errorf("a busy terminal: %d of 6 found", n-before)
	}
	f.most = 1
	f.sales["T1"] = append(f.sales["T1"], sold("AFTER", 1000, w.now.Add(-time.Minute)))
	w.now = w.now.Add(3 * dayLong)
	f.sales["T1"] = append(f.sales["T1"], sold("LATER", 1000, w.now.Add(-time.Minute)))
	if err := r.Look(ctx, w.env.Tenant, opay); err != nil {
		t.Errorf("a day too full: %v", err)
	}
	if n := count(entries); n < before+7 {
		t.Errorf("a day too full held up the days after it")
	}
	if n := count(`SELECT failures FROM money_terminal_reads WHERE tenant_id = $1 AND terminal = 'T1' AND last_error LIKE '%more sales%' AND last_ok_at IS NOT NULL`); n != 1 {
		t.Errorf("%d failures of a day too full", n)
	}
	f.most = 0

	// The terminal in use cannot be read: that is a failure.
	w.now = w.now.Add(4 * time.Hour)
	f.fail["T1"] = errors.New("system busy")
	if err := r.Look(ctx, w.env.Tenant, opay); err == nil || !strings.Contains(err.Error(), "T1") || strings.Contains(err.Error(), "OLD") {
		t.Errorf("failed look: %v", err)
	}
	if n := count(`SELECT failures FROM money_settlement_reads WHERE tenant_id = $1`); n != 1 {
		t.Errorf("%d failures", n)
	}
}

// opayReader reads a business's OPay terminals, connected 20 days ago.
func (w *world) opayReader(f *salesRail) *settlements.Reader {
	w.t.Helper()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode, created_at)
		VALUES (gen_random_uuid(), $1, 'prod', 'opay_business', 'main', 'api_key', 'active', 'live', now() - interval '20 days')`, w.env.Tenant); err != nil {
		w.t.Fatal(err)
	}
	return &settlements.Reader{Pool: w.env.DB.App, Rails: f, Connectors: func() []string { return []string{"opay_business"} }, Now: func() time.Time { return w.now },
		Log: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}}
}

// One terminal that cannot be read is named, and does not make the others
// look unread or be read from further back.
func TestOneTerminalThatCannotBeRead(t *testing.T) {
	w := newWorld(t)
	f := &salesRail{fail: map[string]error{"GONE": errors.New("no account bound")}}
	r := w.opayReader(f)
	at := w.now.Add(-dayLong)
	w.pos(opay, "pos.sale", "A", "approved", 1000, at, nil)
	// Its first notice, not finished, does not name the terminal.
	w.pos(opay, "pos.sale", "B", "pending", 1000, at, map[string]any{"terminal": ""})
	w.pos(opay, "pos.sale", "B", "approved", 1000, at, map[string]any{"terminal": "GONE"})
	for range 3 {
		f.asked = nil
		if err := r.Look(ctx, w.env.Tenant, opay); err != nil {
			t.Fatal(err)
		}
		w.now = w.now.Add(4 * time.Hour)
	}
	since := map[any]string{}
	for _, a := range f.asked {
		since[a["terminal"]] = a["since"].(string)
	}
	if len(f.asked) != 2 || since["T1"] < w.now.Add(-6*dayLong).UTC().Format(time.RFC3339) {
		t.Errorf("asked %v", f.asked)
	}
	w.in(func(tx pgx.Tx) error {
		src, err := settlements.TerminalSources(ctx, tx, w.env.Tenant)
		if len(src) != 1 || src[0].Failing || len(src[0].Terminals) != 1 || src[0].Terminals[0] != "Terminal GONE" {
			t.Errorf("sources %+v", src)
		}
		return err
	})
}

// OPay's list has only sales that stand. One the log has as paid that is no
// longer in it is asked about by itself; taken back, it is recorded so, and
// one OPay cannot say anything of is left as it is.
func TestASaleTakenBackWithoutANotice(t *testing.T) {
	w := newWorld(t)
	f := &salesRail{sales: map[string][]any{}, is: map[string]any{}}
	r := w.opayReader(f)
	at := w.now.Add(-23 * time.Hour)
	for _, ref := range []string{"BACK", "STANDS", "UNKNOWN", "OPEN"} {
		w.pos(opay, "pos.sale", ref, "approved", 4000000, at, charged(1000, 3999000))
	}
	w.pos(opay, "pos.sale", "YOUNG", "approved", 1000, w.now, nil)
	sale := func(ref, status string) map[string]any {
		return map[string]any{"reference": ref, "amount_kobo": int64(4000000), "status": status, "occurred_at": at.UTC().Format(time.RFC3339), "terminal": "T1"}
	}
	f.sales["T1"] = []any{sale("STANDS", "approved")}
	f.is["BACK"], f.is["OPEN"] = sale("BACK", "reversed"), sale("OPEN", "pending")
	for range 3 {
		if err := r.Look(ctx, w.env.Tenant, opay); err != nil {
			t.Fatal(err)
		}
		w.now = w.now.Add(4 * time.Hour)
	}
	if len(f.looked) != 3 { // once each at a day old
		t.Errorf("asked about %v", f.looked)
	}
	refs := map[string]bool{}
	for _, s := range w.sales(opay, at.In(time.FixedZone("WAT", 3600)).Format(time.DateOnly)) {
		refs[s.Reference] = true
	}
	if refs["BACK"] || !refs["STANDS"] || !refs["UNKNOWN"] || !refs["OPEN"] {
		t.Errorf("the day's sales %v", refs)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND title = 'OPay took back 1 sale'`, w.env.Tenant).Scan(&n); err != nil || n == 0 {
		t.Errorf("told %d times, %v", n, err)
	}
}

// A sale first heard as not finished is what its later notice says, and a
// terminal known only from the note of an entry of before is asked for its
// sales.
func TestTheLaterNoticeIsTaken(t *testing.T) {
	w := newWorld(t)
	at := w.now.Add(-48 * time.Hour)
	w.pos(opay, "pos.sale", "A", "pending", 30000, at, map[string]any{"terminal": "", "method": "transfer", "settled_kobo": int64(0)})
	w.pos(opay, "pos.sale", "A", "approved", 30000, at, map[string]any{"terminal": "POS-1", "fee_kobo": int64(100), "settled_kobo": int64(29850)})
	got := w.sales(opay, at.In(time.FixedZone("WAT", 3600)).Format(time.DateOnly))
	if len(got) != 1 || got[0].Terminal == nil || *got[0].Terminal != "POS-1" || got[0].Method == nil || *got[0].Method != "card" || got[0].ReachedKobo == nil || *got[0].ReachedKobo != 29850 {
		t.Errorf("%+v", got)
	}
	w.pos(opay, "pos.sale", "B", "pending", 30000, at, map[string]any{"settled_kobo": int64(0)})
	w.pos(opay, "pos.sale", "B", "approved", 30000, at, nil)
	for _, s := range w.sales(opay, at.In(time.FixedZone("WAT", 3600)).Format(time.DateOnly)) {
		if s.Reference == "B" && s.ReachedKobo != nil {
			t.Errorf("the first notice's nothing reached: %d", *s.ReachedKobo)
		}
	}

	f := &salesRail{}
	r := w.opayReader(f)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_entries (id, tenant_id, direction, kind, status, channel, reference, amount_kobo, currency, occurred_at, source, event, note, entry_key)
		VALUES (gen_random_uuid(), $1, 'in', 'pos_sale', 'settled', 'opay_business/main', 'BEFORE', 1000, 'NGN', now() - interval '9 days', 'event', 'pos.sale.settled', 'Terminal 2033ABCD', 'before')`, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	if err := r.Look(ctx, w.env.Tenant, opay); err != nil {
		t.Fatal(err)
	}
	asked := map[any]bool{}
	for _, a := range f.asked {
		asked[a["terminal"]] = true
	}
	if !asked["2033ABCD"] || !asked["POS-1"] {
		t.Errorf("asked %v", asked)
	}
}
