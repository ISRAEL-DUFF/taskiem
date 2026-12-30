package api_test

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	deskconn "github.com/israel-duff/taskiem/connectors/desk"
	ridersconn "github.com/israel-duff/taskiem/connectors/riders"
	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/phoneindex"
	"github.com/israel-duff/taskiem/engine/stock"
)

// Phase 3 of the desk's figures (ecommerce §10.4): repeat buyers on
// Profit; how many days each product's stock lasts on the Stock page, with
// the number to be told under; each rider's days and what they lost on
// Agents; and the briefing's Stock line, each to those who may see it.
func TestDeskStockFigures(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	ctx := context.Background()
	ops := &ridersconn.Late{}
	ops.Set(w.srv.Riders)
	ops.SetDispatch(w.srv.Dispatch)
	for _, c := range []*connector.Connector{sfconn.New(w.orders), ridersconn.New(ops), deskconn.New(&desk.Desk{Pool: w.env.DB.App})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	w.srv.PhoneIndex = &phoneindex.Index{Pool: w.env.DB.App, Key: bytes.Repeat([]byte{9}, 32), Vault: w.env.Vault}
	w.orders.PhoneIndex = w.srv.PhoneIndex
	w.orders.Moves = &stock.Stock{Pool: w.env.DB.App}
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	ada.must(200, "POST", "/v1/desk/forms", map[string]any{"replace": true})
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	// A desk lead who manages the desk and may not see money or stock's
	// settings; a viewer who reads stock and may change nothing.
	ada.must(201, "PUT", "/v1/roles/desk_lead", map[string]any{"permissions": []string{"desk.manage", "desk.work"}})
	lead := addMember(t, w.world, ada, "lead", "desk_lead")
	viewer := addMember(t, w.world, ada, "viewer", "viewer")

	// Thirty of what the form sells, each costing ₦1,000.
	item := uuid.New()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO stock_items (id, tenant_id, name, unit, cost_kobo, created_by) VALUES ($1, $2, 'Jollof rice', 'pack', 100000, 'test')`, item, w.biz); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO product_stock (tenant_id, product_id, stock_item_id, uses) VALUES ($1, '1', $2, 1)`, w.biz, item); err != nil {
			return err
		}
		n := int64(30)
		_, err := stock.RecordTx(ctx, tx, w.biz, stock.Move{ItemID: item.String(), Item: "Jollof rice", Reason: stock.Received, Delta: &n, Actor: "test", Key: "first"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	const musa = "+2348031110001"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	rider := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)

	// Each order takes 2 packs; delivered ones are moved to yesterday, in
	// the 14 days' window.
	order := func(phone string) string {
		t.Helper()
		w.phone = phone
		ref := w.submit(t, "none")
		w.env.Drain(t)
		bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
		w.env.Drain(t)
		return ref
	}
	yesterday := time.Now().AddDate(0, 0, -1)
	deliver := func(ref string, at time.Time) {
		t.Helper()
		ds := ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any)
		if len(ds) == 0 {
			t.Fatalf("%s was not offered", ref)
		}
		id := uuid.MustParse(ds[len(ds)-1].(map[string]any)["id"].(string))
		for _, a := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Delivered} {
			if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, a); err != nil {
				t.Fatalf("%s: %v", a, err)
			}
		}
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE deliveries SET delivered_at = $2 WHERE id = $1`, id, at); err != nil {
			t.Fatal(err)
		}
	}
	// Phone A: two delivered, the second a repeat. Phone B: one confirmed
	// and still out, then one delivered: not a repeat (the first was not
	// delivered). Phone C: one, delivered.
	const phoneA, phoneB, phoneC = "+2348039000001", "+2348039000002", "+2348039000003"
	deliver(order(phoneA), yesterday.Add(-2*time.Hour))
	deliver(order(phoneA), yesterday)
	order(phoneB)
	deliver(order(phoneB), yesterday)
	deliver(order(phoneC), yesterday)

	rep := ada.must(200, "GET", "/v1/desk/profit?days=7", nil)["profit"].(map[string]any)["total"].(map[string]any)["repeat"].(map[string]any)
	if rep["buyers"] != float64(1) || rep["of"] != float64(4) || rep["share"] != 0.25 {
		t.Fatalf("repeat buyers: %v", rep)
	}

	// The Stock page: 30 less 5 orders of 2 is 20; 8 delivered in 14 days:
	// 35 days. Not under 5.
	days := func(c *client) map[string]any {
		t.Helper()
		v := c.must(200, "GET", "/v1/stock/days-left", nil)
		for _, x := range v["items"].([]any) {
			if x.(map[string]any)["stock_item_id"] == item.String() {
				m := x.(map[string]any)
				m["low_days"] = v["low_days"]
				return m
			}
		}
		t.Fatalf("no item: %v", v)
		return nil
	}
	if d := days(ada); d["count"] != float64(20) || d["delivered"] != float64(8) || d["days"] != float64(35) || d["low"] != nil || d["low_days"] != float64(5) {
		t.Fatalf("days left: %v", d)
	}
	// The number is changed by one who manages the shop's stock settings.
	days(viewer)
	viewer.must(403, "PUT", "/v1/stock/days-left", map[string]any{"days": 40})
	bisi.must(403, "PUT", "/v1/stock/days-left", map[string]any{"days": 40})
	ada.must(400, "PUT", "/v1/stock/days-left", map[string]any{"days": 0})
	ada.must(400, "PUT", "/v1/stock/days-left", map[string]any{"days": 61})
	ada.must(400, "PUT", "/v1/stock/days-left", map[string]any{})
	ada.must(200, "PUT", "/v1/stock/days-left", map[string]any{"days": 40})
	if d := days(ada); d["low"] != true || d["low_days"] != float64(40) {
		t.Fatalf("under 40: %v", d)
	}

	// Agents: Musa is sent 5 of which 4 arrive; at his pace (8 in 14 days)
	// they last 7 days. One lost, ₦1,000 at cost, the value only for one
	// who may see money.
	sent := ada.must(201, "POST", "/v1/desk/agents/sendings", map[string]any{"rider_id": rider, "stock_item_id": item, "quantity": 5})["sending"].(map[string]any)
	w.srv.WaitBackground()
	ada.must(200, "POST", "/v1/desk/agents/sendings/"+sent["id"].(string)+"/arrived", map[string]any{"arrived": 4})
	agent := func(c *client) map[string]any {
		t.Helper()
		for _, a := range c.must(200, "GET", "/v1/desk/agents", nil)["agents"].([]any) {
			if a.(map[string]any)["id"] == rider {
				return a.(map[string]any)
			}
		}
		t.Fatal("no Musa")
		return nil
	}
	a := agent(ada)
	dl := a["days_left"].([]any)
	if len(dl) != 1 || dl[0].(map[string]any)["count"] != float64(4) || dl[0].(map[string]any)["delivered"] != float64(8) || dl[0].(map[string]any)["days"] != float64(7) || dl[0].(map[string]any)["low"] != true {
		t.Fatalf("Musa's days: %v", dl)
	}
	if l := a["lost"].(map[string]any); l["units"] != float64(1) || l["on_way"] != float64(1) || l["value_kobo"] != float64(100000) {
		t.Fatalf("Musa lost: %v", l)
	}
	if l := agent(lead)["lost"].(map[string]any); l["units"] != float64(1) || l["value_kobo"] != nil {
		t.Fatalf("Musa lost, for the desk lead: %v", l)
	}
	if l := ada.must(200, "GET", "/v1/desk/agents/"+rider+"/statement?days=7", nil)["lost"].(map[string]any); l["units"] != float64(1) || l["value_kobo"] != float64(100000) {
		t.Fatalf("the statement's lost: %v", l)
	}
	if l := lead.must(200, "GET", "/v1/desk/agents/"+rider+"/statement?days=7", nil)["lost"].(map[string]any); l["value_kobo"] != nil {
		t.Fatalf("the statement's lost, for the desk lead: %v", l)
	}
	bisi.must(403, "GET", "/v1/desk/agents", nil)

	// The morning briefing's Stock line, for the owner (who manages stock),
	// not the desk lead nor the sales person; in Yoruba too.
	id := func(c *client) uuid.UUID {
		return uuid.MustParse(c.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string))
	}
	now := time.Now()
	brief := func(c *client, l lang.Tag) string {
		t.Helper()
		lines, err := w.srv.DeskBriefing(ctx, l, w.biz, id(c), now.In(lagosTZ(t)), now, true)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(lines, "\n")
	}
	// 19 left (one lost on the way), 8 in 14 days: 33 days.
	if got := brief(ada, lang.EN); !strings.Contains(got, "*Stock:* Jollof rice runs out in 33 days") {
		t.Fatalf("the owner's briefing: %q", got)
	}
	if got := brief(ada, lang.YO); !strings.Contains(got, "*Ọjà:* Jollof rice yóò tán ní ọjọ́ 33") {
		t.Fatalf("the owner's briefing in Yoruba: %q", got)
	}
	for _, c := range []*client{lead, bisi} {
		if got := brief(c, lang.EN); strings.Contains(got, "*Stock:*") {
			t.Fatalf("a stock line for one who does not manage stock: %q", got)
		}
	}
	// Back under the old number: nothing running out, no line.
	ada.must(200, "PUT", "/v1/stock/days-left", map[string]any{"days": 5})
	if got := brief(ada, lang.EN); strings.Contains(got, "*Stock:*") {
		t.Fatalf("nothing running out: %q", got)
	}
}
