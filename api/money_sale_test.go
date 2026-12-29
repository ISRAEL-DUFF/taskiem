package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Record it as a sale, over the API (docs/spec/money-in-not-for-an-invoice.md
// Q9, "As built: phase 2 leftovers (server)"): a transfer recorded as the
// sale it was, in part and then the rest; the stock goes down; it is
// counted once, as a sale with no invoice (To match, the summary's Sales,
// the journal, the takings filter); the same key answers the same; undo
// gives the stock back; refusals with their codes; a waiting sale offered
// beside money of its amount and taken; the Stock area off.
func TestMoneyRecordedAsSaleAPI(t *testing.T) {
	ctx := context.Background()
	w := newTablesWorld(t)
	withStock(w.world)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Mama Put Stores", "ada@mama.test")
	viewer := addMember(t, w.world, owner, "vic", "viewer")
	tenant := uuid.MustParse(tenantOf(t, owner))
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET name = 'Ada Obi' WHERE email = 'ada@mama.test'`); err != nil {
		t.Fatal(err)
	}
	owner.must(200, "POST", "/v1/stock/setup", nil)
	rice := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 10, "unit": "bag", "price_kobo": 3000000}, "Idempotency-Key", "r")["item"].(map[string]any)["id"]
	garri := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Garri", "quantity": 5, "unit": "bag"}, "Idempotency-Key", "g")["item"].(map[string]any)["id"]
	m := &matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault}
	now := time.Now()
	if now.In(storefront.Lagos).Hour() == 23 {
		now = now.Add(-2 * time.Hour)
	}
	money := func(kind, ref string, kobo int64, at time.Time) string {
		t.Helper()
		ch := "paystack/main"
		if kind == "pos_sale" {
			ch = "moniepointpos/shop"
		}
		id, _, err := log.Record(ctx, tenant, moneylog.Entry{Direction: "in", Kind: kind, Status: "settled", Channel: ch, Reference: ref, AmountKobo: &kobo,
			OccurredAt: &at, Source: "event", Event: kind + ".ok"})
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	stockOf := func(name string) float64 {
		t.Helper()
		return itemsByName(t, owner.must(200, "GET", "/v1/stock", nil))[name]["stock"].(float64)
	}
	e := money("payment", "PSK-SOLD-1", 10000000, now)
	plain := money("payment", "PSK-PLAIN", 700000, now)
	sale := func(lines []any) map[string]any { return map[string]any{"lines": lines, "note": "Walk-in"} }
	twoRice := []any{map[string]any{"item_id": rice, "quantity": 2}}

	viewer.must(403, "POST", "/v1/money/entries/"+e+"/sale", sale(twoRice), "Idempotency-Key", "a1")
	owner.must(400, "POST", "/v1/money/entries/"+e+"/sale", sale(twoRice)) // no key
	owner.must(400, "POST", "/v1/money/entries/"+e+"/sale", map[string]any{}, "Idempotency-Key", "a0")
	owner.must(400, "POST", "/v1/money/entries/"+e+"/sale", sale([]any{map[string]any{"item_id": garri, "quantity": 1}}), "Idempotency-Key", "a0") // no price
	got := owner.must(201, "POST", "/v1/money/entries/"+e+"/sale", sale(twoRice), "Idempotency-Key", "a1")
	x, s := got["explanation"].(map[string]any), got["sale"].(map[string]any)
	if x["reason"] != "sale" || x["amount_kobo"] != float64(6000000) || x["by_name"] != "Ada Obi" || x["sale"].(map[string]any)["reference"] != s["reference"] ||
		s["status"] != "explained" || s["entry_id"] != e || s["paid_how"] != "transfer" {
		t.Fatalf("recorded: %v", got)
	}
	if again := owner.must(200, "POST", "/v1/money/entries/"+e+"/sale", sale(twoRice), "Idempotency-Key", "a1"); again["explanation"].(map[string]any)["id"] != x["id"] {
		t.Fatalf("again: %v", again)
	}
	if stockOf("Rice") != 8 {
		t.Fatalf("rice: %v", stockOf("Rice"))
	}
	if got := owner.must(409, "POST", "/v1/money/entries/"+e+"/sale", sale([]any{map[string]any{"item_id": rice, "quantity": 2}}), "Idempotency-Key", "a1x"); got["code"] != "too_much" {
		t.Fatalf("priced beyond what is left: %v", got)
	}
	if got := owner.must(409, "POST", "/v1/money/entries/"+e+"/sale", map[string]any{"lines": twoRice, "amount_kobo": 4000001}, "Idempotency-Key", "a2"); got["code"] != "too_much" {
		t.Fatalf("too much: %v", got)
	}
	// The rest: a bag of garri for ₦40,000.
	owner.must(201, "POST", "/v1/money/entries/"+e+"/sale", map[string]any{"lines": []any{map[string]any{"item_id": garri, "quantity": 1}}, "amount_kobo": 4000000},
		"Idempotency-Key", "a3")
	if got := owner.must(409, "POST", "/v1/money/entries/"+e+"/sale", sale(twoRice), "Idempotency-Key", "a4"); got["code"] != "nothing_left" {
		t.Fatalf("nothing left: %v", got)
	}
	if stockOf("Garri") != 4 {
		t.Fatalf("garri: %v", stockOf("Garri"))
	}
	for _, p := range owner.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any) {
		if p.(map[string]any)["entry_id"] == e {
			t.Fatalf("still to match: %v", p)
		}
	}
	page := viewer.must(200, "GET", "/v1/money/entries/"+e, nil)
	if page["entry"].(map[string]any)["what_it_was"] != "A sale with no invoice: Walk-in; A sale with no invoice" || len(page["explanations"].([]any)) != 2 {
		t.Fatalf("the transaction's page: %v", page)
	}

	// Counted once, as a sale: Money in by kind, the journal, the filters.
	sum := viewer.must(200, "GET", "/v1/money/summary", nil)
	if k := sum["in_by_kind"].(map[string]any); k["sales_kobo"] != float64(10000000) || k["not_explained_kobo"] != float64(700000) || sum["in_settled_kobo"] != float64(10700000) {
		t.Fatalf("summary: %v", sum)
	}
	_, _, journal := owner.rawGet(t, "/v1/money/exports/journal")
	if n := strings.Count(journal, ",Sales,"); n != 1 || !strings.Contains(journal, ",Sales,,100000.00") && !strings.Contains(journal, ",Sales,0.00,100000.00") {
		t.Fatalf("journal: %s", journal)
	}
	// The takings filter: the sale, POS money and cash takings; not plain
	// money nobody explained.
	pos := money("pos_sale", "TRM-1", 450000, now)
	cash := owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": rice, "quantity": 1}}, "paid_how": "cash"},
		"Idempotency-Key", "c1")["sale"].(map[string]any)["entry_id"]
	rows := viewer.must(200, "GET", "/v1/money/entries?movements=true&sales=all", nil)
	ids := map[any]bool{}
	for _, r := range rows["entries"].([]any) {
		ids[r.(map[string]any)["id"]] = true
	}
	if len(ids) != 3 || !ids[e] || !ids[pos] || !ids[cash] || ids[plain] || rows["totals"].(map[string]any)["in_settled_kobo"] != float64(10000000+450000+3000000) {
		t.Fatalf("sales: %v", rows)
	}
	if k := viewer.must(200, "GET", "/v1/money/summary", nil)["in_by_kind"].(map[string]any); k["sales_kobo"] != float64(10000000+450000+3000000) {
		t.Fatalf("Sales in the summary is not the filter's: %v", k)
	}
	viewer.must(400, "GET", "/v1/money/entries?movements=true&sales=some", nil)
	if st, _, csv := owner.rawGet(t, "/v1/money/exports/log?sales=all"); st != 200 || strings.Contains(csv, "PSK-PLAIN") || !strings.Contains(csv, "PSK-SOLD-1") {
		t.Fatalf("log export: %d %s", st, csv)
	}

	// Undo the first: the rice comes back; the money is left again.
	owner.must(200, "POST", "/v1/money/explanations/"+x["id"].(string)+"/undo", nil)
	if stockOf("Rice") != 8-1+2 {
		t.Fatalf("rice after undo: %v", stockOf("Rice"))
	}
	left := false
	for _, p := range owner.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any) {
		if p.(map[string]any)["entry_id"] == e && p.(map[string]any)["left_kobo"] == float64(6000000) {
			left = true
		}
	}
	if !left {
		t.Fatal("undone, not back in To match")
	}
	if got := owner.must(409, "POST", "/v1/money/explanations/"+x["id"].(string)+"/undo", nil); got["code"] != "undone" {
		t.Fatalf("undone twice: %v", got)
	}

	// A sale waiting for its money, offered beside money of its amount
	// that came later the same day, and taken.
	waiting := owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": rice, "quantity": 1}}, "amount_kobo": 2500000,
		"paid_how": "transfer"}, "Idempotency-Key", "w1")["sale"].(map[string]any)
	late := money("payment", "PSK-LATE", 2500000, now)
	var offered map[string]any
	for _, p := range owner.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any) {
		if p.(map[string]any)["entry_id"] == late {
			offered, _ = p.(map[string]any)["offered_sale"].(map[string]any)
		}
	}
	if offered == nil || offered["id"] != waiting["id"] || offered["items"] != "1 bag Rice" {
		t.Fatalf("offered: %v", offered)
	}
	if got := owner.must(409, "POST", "/v1/money/entries/"+plain+"/sale", map[string]any{"sale_id": waiting["id"]}); got["code"] != "not_free" {
		t.Fatalf("another amount: %v", got)
	}
	taken := owner.must(200, "POST", "/v1/money/entries/"+late+"/sale", map[string]any{"sale_id": waiting["id"]})["sale"].(map[string]any)
	if taken["status"] != "matched" || taken["entry_id"] != late {
		t.Fatalf("taken: %v", taken)
	}
	if got := owner.must(409, "POST", "/v1/money/entries/"+late+"/sale", map[string]any{"sale_id": waiting["id"]}); got["code"] != "sale_not_waiting" {
		t.Fatalf("taken twice: %v", got)
	}

	// Not that sale's after all: undone on the money's page, once. The sale
	// waits again, the money is back in To match, and it is not taken for
	// the sale by itself; a person may still say it is.
	counts := func(entry string) []any {
		return owner.must(200, "GET", "/v1/money/entries/"+entry, nil)["entry"].(map[string]any)["counts"].([]any)
	}
	if c := counts(late); len(c) != 1 || c[0].(map[string]any)["what"] != "sale" || c[0].(map[string]any)["can_undo"] != true || c[0].(map[string]any)["id"] != waiting["id"] {
		t.Fatalf("what it paid for: %v", c)
	}
	undo := "/v1/money/sales/" + waiting["id"].(string) + "/undo"
	addMember(t, w.world, owner, "viv", "viewer").must(403, "POST", undo, nil)
	back := owner.must(200, "POST", undo, nil)
	if x := back["sale"].(map[string]any); back["entry_id"] != late || x["status"] != "waiting" || x["entry_id"] != nil {
		t.Fatalf("undone: %v", back)
	}
	if got := owner.must(409, "POST", undo, nil); got["code"] != "not_matched" {
		t.Fatalf("undone twice: %v", got)
	}
	owner.must(404, "POST", "/v1/money/sales/"+uuid.NewString()+"/undo", nil)
	match := func() int {
		t.Helper()
		n, err := (&stock.Stock{Pool: w.env.DB.App}).MatchSales(context.Background(), tenant)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := match(); n != 0 || len(counts(late)) != 0 {
		t.Fatalf("taken back by itself: %d, %v", n, counts(late))
	}
	owner.must(200, "POST", "/v1/money/entries/"+late+"/sale", map[string]any{"sale_id": waiting["id"]})
	if n := accessAudited(t, w.world, "stock.sale_unmatched", "tenant_id = '"+tenant.String()+"'"); n != 1 {
		t.Errorf("stock.sale_unmatched audited %d times", n)
	}

	// Said wrong, the sale made of this money goes with its undo, and its
	// stock comes back: said again, the stock is not taken twice.
	wrong, had := money("pos_sale", "MNFY-WRONG", 2700000, now), stockOf("Rice")
	said := func(n int, key string) map[string]any {
		return owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": rice, "quantity": n}}, "amount_kobo": 2700000,
			"paid_how": "pos", "entry_id": wrong}, "Idempotency-Key", key)["sale"].(map[string]any)
	}
	made := said(2, "wr1")
	if got := stockOf("Rice"); got != had-2 {
		t.Fatalf("taken off: %v, had %v", got, had)
	}
	if got := owner.must(200, "POST", "/v1/money/sales/"+made["id"].(string)+"/undo", nil)["sale"].(map[string]any); got["undone_at"] == nil || stockOf("Rice") != had {
		t.Fatalf("goes with its money: %v, %v on the shelf", got, stockOf("Rice"))
	}
	said(1, "wr2")
	if got := stockOf("Rice"); got != had-1 {
		t.Errorf("said again: %v, had %v", got, had)
	}

	// Money that names an invoice is the invoice's, never a sale's of the
	// same amount; money that names nothing still goes to the sale.
	inv := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Bola", "phone": "08031230000"}, "amount_kobo": 3100000})
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE customer_invoices SET status = 'sent', sent_at = now() WHERE id = $1`, inv["id"]); err != nil {
		t.Fatal(err)
	}
	owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": rice, "quantity": 1}}, "amount_kobo": 3100000,
		"paid_how": "transfer"}, "Idempotency-Key", "w2")
	named := money("payment", "TRF/"+strings.ToLower(strings.ReplaceAll(inv["number"].(string), "-", ""))+"/RICE", 3100000, now)
	if n := match(); n != 0 || len(counts(named)) != 0 {
		t.Fatalf("a sale took the invoice's money: %d, %v", n, counts(named))
	}
	unnamed := money("payment", "PSK-NOBODY", 3100000, now)
	if n := match(); n != 1 || len(counts(unnamed)) != 1 {
		t.Fatalf("the sale's own money: %d, %v", n, counts(unnamed))
	}

	// The audit log.
	if n := accessAudited(t, w.world, "money.explain", "tenant_id = '"+tenant.String()+"'"); n != 2 {
		t.Errorf("money.explain audited %d times", n)
	}
	if n := accessAudited(t, w.world, "stock.sale_matched", "tenant_id = '"+tenant.String()+"'"); n != 2 {
		t.Errorf("stock.sale_matched audited %d times", n)
	}

	// The Stock area off: refused, with its code.
	owner.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": false}})
	if got := owner.must(409, "POST", "/v1/money/entries/"+plain+"/sale", sale(twoRice), "Idempotency-Key", "z1"); got["code"] != "stock_off" {
		t.Fatalf("stock off: %v", got)
	}
}
