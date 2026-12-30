package api_test

import (
	"context"
	"math"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	deskconn "github.com/israel-duff/taskiem/connectors/desk"
	ridersconn "github.com/israel-duff/taskiem/connectors/riders"
	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/publicweb"
)

// TestDeskFunnel (ecommerce §10.5): Profit's way from a visit to
// delivered, per form and per source: the visits the public host counted
// by their day, the orders that came by theirs, and what is confirmed and
// delivered of them now; orders from other tools left out; the period
// starts no earlier than the day visits began to be counted; a desk
// manager sees it, a sales person does not.
func TestDeskFunnel(t *testing.T) {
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
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	ada.must(200, "POST", "/v1/desk/forms", map[string]any{"replace": true})
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	const musa = "+2348031110001"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})
	ada.must(200, "POST", "/v1/desk/sources", map[string]any{"name": "IG ad 1", "word": "ig-ad1"})

	var form uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM storefront_actions WHERE storefront_id = $1 AND kind = 'order' AND builtin`, w.sf.ID).Scan(&form); err != nil {
		t.Fatal(err)
	}
	var today time.Time
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (now() AT TIME ZONE 'Africa/Lagos')::date`).Scan(&today); err != nil {
		t.Fatal(err)
	}
	began := func(day time.Time) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `CREATE OR REPLACE FUNCTION taskiem_form_visits_began() RETURNS date LANGUAGE sql STABLE SET search_path = public, pg_temp AS 'SELECT DATE ''`+day.Format(time.DateOnly)+`'''`); err != nil {
			t.Fatal(err)
		}
	}
	funnel := func(c *client, days string) map[string]any {
		t.Helper()
		return c.must(200, "GET", "/v1/desk/profit?days="+days, nil)["funnel"].(map[string]any)
	}
	counts := func(what string, m map[string]any, want ...float64) {
		t.Helper()
		var got []float64
		for _, k := range []string{"visits", "orders", "answered", "confirmed", "delivered"} {
			got = append(got, m[k].(float64))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: visits, orders, answered, confirmed, delivered %v, want %v (%v)", what, got, want, m)
			}
		}
	}
	row := func(rows any, key string) map[string]any {
		t.Helper()
		for _, r := range rows.([]any) {
			if r.(map[string]any)["key"] == key {
				return r.(map[string]any)
			}
		}
		t.Fatalf("no row %q in %v", key, rows)
		return nil
	}

	// Counting began today: set, not left to the day the migrated test
	// database was made (taskiem_form_visits_began keeps the day its
	// migration ran, which a database made before midnight is not).
	began(today)
	// Before anything: the day counting began, the form on the desk with
	// nothing yet, and no rate (never 0%).
	f := funnel(ada, "7")
	if f["began"] != today.Format(time.DateOnly) || len(f["forms"].([]any)) != 1 || len(f["sources"].([]any)) != 0 {
		t.Fatalf("empty: %v", f)
	}
	counts("empty form", row(f["forms"], form.String()), 0, 0, 0, 0, 0)
	if r := row(f["forms"], form.String()); len(r["rates"].(map[string]any)) != 0 || r["label"] == "" || r["front"] != nil {
		t.Fatalf("the shop's form: %v", r)
	}

	// Visits, as the public host writes them: 10 from the advert, 5 from
	// no link; and, ten days ago, 7 (written by hand: the public role
	// counts only about today).
	write := publicweb.DBWriteVisits(w.env.DB.PublicPool(t, 1))
	if err := write(ctx, []publicweb.VisitCount{
		{VisitKey: publicweb.VisitKey{Storefront: w.sf.ID, Action: form, Source: "ig-ad1", Day: today}, N: 10},
		{VisitKey: publicweb.VisitKey{Storefront: w.sf.ID, Source: "", Day: today}, N: 5},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO form_visits (tenant_id, action_id, source, day, visits) VALUES ($1, $2, 'ig-ad1', $3, 7)`,
		w.biz, form, today.AddDate(0, 0, -10)); err != nil {
		t.Fatal(err)
	}

	answer := func(ref, a string) {
		t.Helper()
		w.env.Drain(t)
		body := map[string]any{"answer": a}
		if a == "cancelled" {
			body["reason"] = "changed_mind"
		}
		bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", body)
		w.env.Drain(t)
	}
	deliver := func(ref string) {
		t.Helper()
		ds := ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any)
		if len(ds) == 0 {
			t.Fatalf("%s was not offered", ref)
		}
		id := uuid.MustParse(ds[len(ds)-1].(map[string]any)["id"].(string))
		for _, a := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Cash} {
			if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, a); err != nil {
				t.Fatalf("%s: %v", a, err)
			}
		}
	}
	// From the advert: delivered, confirmed, cancelled; from no link: one
	// waiting to be called.
	w.source = "ig-ad1"
	a := w.submit(t, "on_delivery")
	answer(a, "confirmed")
	deliver(a)
	answer(w.submit(t, "on_delivery"), "confirmed")
	answer(w.submit(t, "on_delivery"), "cancelled")
	w.source = ""
	w.submit(t, "on_delivery")
	w.env.Drain(t)
	// An order from a file never visited a form: on Profit, not here.
	if st, got := ada.rawPost(t, "/v1/desk/orders/import", "text/csv", []byte("Name,Phone,Address,Area,Item,Quantity,Price,Ref\nNgozi Eze,0805 111 2222,7 Allen Avenue,Lekki,Jollof rice,1,25000,F-1\n")); st != 200 || got["imported"] != float64(1) {
		t.Fatalf("the file: %d %v", st, got)
	}
	w.env.Drain(t)

	if p := ada.must(200, "GET", "/v1/desk/profit?days=7", nil)["profit"].(map[string]any); p["total"].(map[string]any)["orders"] != float64(5) {
		t.Fatalf("Profit's orders: %v", p["total"])
	}
	f = funnel(ada, "7")
	counts("in all", f["total"].(map[string]any), 15, 4, 3, 2, 1)
	counts("the form", row(f["forms"], form.String()), 15, 4, 3, 2, 1)
	ad := row(f["sources"], "ig-ad1")
	counts("the advert", ad, 10, 3, 3, 2, 1)
	if ad["name"] != "IG ad 1" {
		t.Fatalf("the advert's name: %v", ad)
	}
	near := func(v any, want float64) bool { x, ok := v.(float64); return ok && math.Abs(x-want) < 1e-9 }
	if r := ad["rates"].(map[string]any); !near(r["ordered"], 0.3) || !near(r["confirmation"], 2.0/3) || !near(r["success"], 1.0/3) {
		t.Fatalf("the advert's rates: %v", r)
	}
	counts("no link", row(f["sources"], ""), 5, 1, 0, 0, 0)
	for _, r := range f["sources"].([]any) {
		if r.(map[string]any)["key"] == "file" {
			t.Fatalf("an order from a file in the funnel: %v", r)
		}
	}

	// The visits of ten days ago are of 30 days, not 7, once counting
	// began before them.
	began(today.AddDate(0, 0, -20))
	counts("30 days", funnel(ada, "30")["total"].(map[string]any), 22, 4)
	counts("7 days", funnel(ada, "7")["total"].(map[string]any), 15, 4)
	// Counting began after the period's first day: the period starts there.
	began(today)
	if f := funnel(ada, "30"); !strings.HasPrefix(f["from"].(string), today.Format(time.DateOnly)) {
		t.Fatalf("from %v, want the day counting began", f["from"])
	}
	counts("from the day it began", funnel(ada, "30")["total"].(map[string]any), 15, 4)
	// Counting begins tomorrow: nothing yet.
	began(today.AddDate(0, 0, 1))
	counts("not yet", funnel(ada, "30")["total"].(map[string]any), 0, 0)
	began(today)

	// More orders than visits: no "of visits, ordered".
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE form_visits SET visits = 1 WHERE source = 'ig-ad1' AND day = $1`, today); err != nil {
		t.Fatal(err)
	}
	ad = row(funnel(ada, "7")["sources"], "ig-ad1")
	if ad["over"] != true || ad["rates"].(map[string]any)["ordered"] != nil {
		t.Fatalf("more orders than visits: %v", ad)
	}

	// A desk manager without the business's money sees it; a sales person
	// does not.
	ada.must(201, "PUT", "/v1/roles/desk_lead", map[string]any{"permissions": []string{"desk.work", "desk.manage"}})
	chidi := addMember(t, w.world, ada, "chidi", "desk_lead")
	counts("Chidi", funnel(chidi, "7")["total"].(map[string]any), 6, 4)
	bisi.must(403, "GET", "/v1/desk/profit", nil)
}
