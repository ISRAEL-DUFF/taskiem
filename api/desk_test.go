package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	deskconn "github.com/israel-duff/taskiem/connectors/desk"
	ridersconn "github.com/israel-duff/taskiem/connectors/riders"
	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// TestOrderDesk (e-commerce E0): the area is off until turned on; an
// order form put on the desk gives each order to one sales person; that
// person alone sees it and the buyer's details, and their Confirmed is
// the order's acceptance, their Cancelled its decline; a manager sees
// every order and gives one to somebody else; a sales person's session
// reaches the desk and nothing else.
func TestOrderDesk(t *testing.T) {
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
	// Off: the desk is not there, and a form cannot be put on it.
	if e := ada.must(404, "GET", "/v1/desk/orders", nil); e["area_off"] != "ecommerce" {
		t.Fatalf("off: %v", e)
	}
	ada.must(404, "POST", "/v1/desk/forms", map[string]any{})
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	if on := areaState(t, ada); !on["ecommerce"] || !on["stock"] || !on["money"] {
		t.Fatalf("areas: %v", on)
	}
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	chika := addMember(t, w.world, ada, "chika", "sales")
	vic := addMember(t, w.world, ada, "vic", "viewer")

	// The form's workflow is the business's own: not replaced unasked.
	if e := ada.must(409, "POST", "/v1/desk/forms", map[string]any{}); e["code"] != "replaces_workflow" {
		t.Fatalf("own workflow: %v", e)
	}
	forms := ada.must(200, "GET", "/v1/desk/forms", nil)["forms"].([]any)
	if len(forms) != 1 || forms[0].(map[string]any)["on_desk"] != false {
		t.Fatalf("forms: %v", forms)
	}
	on := ada.must(200, "POST", "/v1/desk/forms", map[string]any{"replace": true})
	if on["on_desk"] != true || on["workflow_id"] == nil {
		t.Fatalf("on the desk: %v", on)
	}
	if again := ada.must(200, "POST", "/v1/desk/forms", map[string]any{}); again["workflow_id"] != on["workflow_id"] {
		t.Fatalf("again: %v", again)
	}
	var triggers int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM triggers WHERE type = 'storefront' AND environment = 'prod' AND tenant_id = $1`, w.biz).Scan(&triggers); err != nil || triggers != 1 {
		t.Fatalf("the form starts %d workflows: %v", triggers, err)
	}
	people := ada.must(200, "GET", "/v1/desk/people", nil)["people"].([]any)
	if len(people) != 2 {
		t.Fatalf("people: %v", people)
	}

	// An order from a link with a source word goes to one of the two.
	w.source = "ig-ad1"
	ref := w.submit(t, "none")
	w.env.Drain(t)
	mine := func(c *client) []any { return c.must(200, "GET", "/v1/desk/orders", nil)["orders"].([]any) }
	holder, other := bisi, chika
	if len(mine(bisi)) == 0 {
		holder, other = chika, bisi
	}
	got := mine(holder)
	if len(got) != 1 || len(mine(other)) != 0 {
		t.Fatalf("held by one: %v / %v", got, mine(other))
	}
	entry := got[0].(map[string]any)
	if entry["reference"] != ref || entry["state"] != "new" || entry["source"] != "ig-ad1" || entry["total_kobo"] != float64(650000) {
		t.Fatalf("entry: %v", entry)
	}
	for _, k := range []string{"buyer", "customer", "phone", "name"} {
		if _, ok := entry[k]; ok {
			t.Fatalf("the list carries %q: %v", k, entry)
		}
	}
	if all := ada.must(200, "GET", "/v1/desk/orders", nil); len(all["orders"].([]any)) != 1 || all["manages"] != true {
		t.Fatalf("a manager sees every order: %v", all)
	}
	// The other sales person is told nothing of it.
	other.must(404, "GET", "/v1/desk/orders/"+ref, nil)
	other.must(404, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
	other.must(403, "POST", "/v1/desk/orders/"+ref+"/give", map[string]any{"to": nil})
	other.must(403, "GET", "/v1/desk/people", nil)
	vic.must(403, "GET", "/v1/desk/orders", nil)
	// The holder opens the buyer's details: audited once.
	for range 2 {
		d := holder.must(200, "GET", "/v1/desk/orders/"+ref, nil)
		if b := d["buyer"].(map[string]any); b["name"] != "Bola Ade" || b["phone"] == "" || b["address"] != "12 Admiralty Way" {
			t.Fatalf("buyer: %v", d)
		}
	}
	var opened int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'desk.details'`, w.biz).Scan(&opened); err != nil || opened != 1 {
		t.Fatalf("%d details audits: %v", opened, err)
	}

	// A sales person's session is the desk and nothing else.
	if me := holder.must(200, "GET", "/v1/me", nil); me["sales_only"] != true {
		t.Fatalf("me: %v", me)
	}
	for _, path := range []string{"/v1/storefront/orders", "/v1/storefront/orders/" + ref, "/v1/workflows", "/v1/settings/areas", "/v1/desk/forms", "/v1/desk/people"} {
		if code, e := holder.do("GET", path, nil); code != 403 {
			t.Fatalf("%s: %d %v", path, code, e)
		}
	}
	if e := holder.must(403, "GET", "/v1/storefront/orders", nil); e["sales_only"] != true {
		t.Fatalf("refusal: %v", e)
	}
	if me := ada.must(200, "GET", "/v1/me", nil); me["sales_only"] != false {
		t.Fatalf("the owner's me: %v", me)
	}

	// Confirmed is the order's acceptance.
	holder.must(400, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "maybe"})
	holder.must(400, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "cancelled"})
	if a := holder.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})["order"].(map[string]any); a["state"] != "confirmed" {
		t.Fatalf("answer: %v", a)
	}
	w.env.Drain(t)
	if o := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any); o["status"] != "accepted" || o["source"] != "ig-ad1" {
		t.Fatalf("order after Confirmed: %v %v", o["status"], o["source"])
	}
	holder.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
	holder.must(409, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "cancelled", "reason": "price"})
	ada.must(409, "POST", "/v1/desk/orders/"+ref+"/give", map[string]any{"to": nil})

	// The next order goes to the one with fewer; the manager gives it to
	// the first, whose Cancelled declines it.
	w.source = ""
	ref2 := w.submit(t, "none")
	w.env.Drain(t)
	if got := mine(other); len(got) != 1 || got[0].(map[string]any)["reference"] != ref2 {
		t.Fatalf("rotation: %v", got)
	}
	holderID := holder.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	ada.must(400, "POST", "/v1/desk/orders/"+ref2+"/give", map[string]any{"to": uuid.NewString()})
	if g := ada.must(200, "POST", "/v1/desk/orders/"+ref2+"/give", map[string]any{"to": holderID})["order"].(map[string]any); g["holder_id"] != holderID {
		t.Fatalf("given: %v", g)
	}
	other.must(404, "GET", "/v1/desk/orders/"+ref2, nil)
	if got := holder.must(200, "GET", "/v1/desk/orders?state=new", nil)["orders"].([]any); len(got) != 1 {
		t.Fatalf("new for the holder: %v", got)
	}
	holder.must(400, "POST", "/v1/desk/orders/"+ref2+"/answer", map[string]any{"answer": "cancelled", "reason": "because"})
	holder.must(200, "POST", "/v1/desk/orders/"+ref2+"/answer", map[string]any{"answer": "cancelled", "reason": "changed_mind"})
	w.env.Drain(t)
	if o := ada.must(200, "GET", "/v1/storefront/orders/"+ref2, nil)["order"].(map[string]any); o["status"] != "declined" {
		t.Fatalf("order after Cancelled: %v", o["status"])
	}

	// Off again: hidden, nothing deleted; on again, the orders are there.
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": false}, "confirm": true})
	holder.must(404, "GET", "/v1/desk/orders", nil)
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	if got := ada.must(200, "GET", "/v1/desk/orders", nil)["orders"].([]any); len(got) != 2 {
		t.Fatalf("back on: %v", got)
	}
}

// TestDeskAtWork (e-commerce E1): two sales people share ten orders
// evenly; one answers from WhatsApp, the other through the API; Not
// reached brings an order back after an hour, then three, then the next
// morning, then lapses it; Not now keeps it for a day; an order nobody
// opens passes on; one nobody answers lapses; someone clocked out is
// given nothing.
func TestDeskAtWork(t *testing.T) {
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
	// Ten in the morning in Lagos, on a day of its own.
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	w.srv.BriefingClock = func() time.Time { return now }
	// The desk stamps an order with the database's clock; the test's clock
	// is days ahead of it, so what was just stamped is moved to the test's.
	stamp := func() {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET given_at = CASE WHEN given_at < '2026-12-08' THEN $2 ELSE given_at END,
			waiting_since = CASE WHEN waiting_since < '2026-12-08' THEN $2 ELSE waiting_since END WHERE tenant_id = $1`, w.biz, now); err != nil {
			t.Fatal(err)
		}
	}
	tick := func() {
		t.Helper()
		stamp()
		if err := w.srv.DeskTick(ctx); err != nil {
			t.Fatal(err)
		}
		stamp()
		w.env.Drain(t)
	}
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	ada.must(200, "POST", "/v1/desk/forms", map[string]any{"replace": true})
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	chika := addMember(t, w.world, ada, "chika", "sales")
	id := func(c *client) string {
		return c.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	}
	bisiID, chikaID := id(bisi), id(chika)

	// A sales person links their own WhatsApp, though confined to the desk.
	const bisiWA = "+2348020000077"
	bisi.must(202, "POST", "/v1/me/whatsapp", map[string]any{"number": bisiWA, "password": testPassword})
	bisi.must(200, "POST", "/v1/me/whatsapp/verify", map[string]any{"code": codeRe.FindString(w.graph.Last(t, bisiWA).Text)})
	w.whatsapp(t, bisiWA, "hello")

	// Ten orders: five each.
	for range 10 {
		w.submit(t, "none")
		w.env.Drain(t)
	}
	held := func(c *client, q string) []string {
		t.Helper()
		var out []string
		for _, o := range c.must(200, "GET", "/v1/desk/orders"+q, nil)["orders"].([]any) {
			out = append(out, o.(map[string]any)["reference"].(string))
		}
		return out
	}
	if b, c := held(bisi, ""), held(chika, ""); len(b) != 5 || len(c) != 5 {
		t.Fatalf("shared %d and %d", len(b), len(c))
	}
	status := func(ref string) string {
		t.Helper()
		return ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any)["status"].(string)
	}

	// Chika opens each of hers, so none is passed on as unopened.
	for _, ref := range held(chika, "") {
		chika.must(200, "GET", "/v1/desk/orders/"+ref, nil)
	}

	// The sweep sends Bisi her cards on WhatsApp, each once.
	before := len(w.graph.Sent(bisiWA))
	tick()
	cards := w.graph.Sent(bisiWA)[before:]
	if len(cards) != 5 {
		t.Fatalf("%d cards", len(cards))
	}
	card := cards[0]
	if !strings.Contains(card.Text, "New order ") || !strings.Contains(card.Text, "Bola Ade, +234") || !strings.Contains(card.Text, "2 × Jollof rice, ₦6,500, Lekki.") ||
		!strings.Contains(card.Text, "https://wa.me/234") || len(card.Buttons) != 3 || card.Buttons[0].Title != "Confirmed" || card.Buttons[1].Title != "Not reached" || card.Buttons[2].Title != "More" {
		t.Fatalf("card: %+v", card)
	}
	tick()
	if n := len(w.graph.Sent(bisiWA)); n != before+5 {
		t.Fatalf("cards sent again: %d", n-before-5)
	}
	var shown int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'desk.details'`, w.biz).Scan(&shown); err != nil || shown != 10 {
		t.Fatalf("%d details audits for ten cards (five on WhatsApp, five in the Taskiem chat): %v", shown, err)
	}
	refOf := func(s whatsapptest.Sent) string { return strings.TrimPrefix(s.Buttons[0].ID, "dsk:ok:") }

	// A button pressed is the order opened.
	w.press(t, bisiWA, cards[4].Buttons[2].ID)

	// Confirmed, from WhatsApp.
	r0 := refOf(cards[0])
	if got := w.press(t, bisiWA, cards[0].Buttons[0].ID); len(got) != 1 || !strings.Contains(got[0].Text, "Confirmed "+r0) {
		t.Fatalf("confirmed: %+v", got)
	}
	w.env.Drain(t)
	if s := status(r0); s != "accepted" {
		t.Fatalf("after Confirmed in chat: %s", s)
	}
	if got := w.press(t, bisiWA, cards[0].Buttons[1].ID); len(got) != 1 || !strings.Contains(got[0].Text, "answered already") {
		t.Fatalf("again: %+v", got)
	}

	// Cancelled, by More, Cancelled, a reason on the second page.
	r1 := refOf(cards[1])
	more := w.press(t, bisiWA, cards[1].Buttons[2].ID)
	if len(more) != 1 || len(more[0].Buttons) != 2 || more[0].Buttons[0].Title != "Not now" || more[0].Buttons[1].Title != "Cancelled" {
		t.Fatalf("more: %+v", more)
	}
	why := w.press(t, bisiWA, more[0].Buttons[1].ID)
	if len(why) != 1 || len(why[0].Buttons) != 3 || why[0].Buttons[2].Title != "Another reason" {
		t.Fatalf("why: %+v", why)
	}
	why = w.press(t, bisiWA, why[0].Buttons[2].ID)
	if len(why) != 1 || why[0].Buttons[0].Title != "Wrong number" {
		t.Fatalf("second page: %+v", why)
	}
	if got := w.press(t, bisiWA, why[0].Buttons[0].ID); len(got) != 1 || !strings.Contains(got[0].Text, "Cancelled "+r1) {
		t.Fatalf("cancelled: %+v", got)
	}
	w.env.Drain(t)
	if s := status(r1); s != "declined" {
		t.Fatalf("after Cancelled in chat: %s", s)
	}

	// Not now, tomorrow: kept, and back in the morning.
	r2 := refOf(cards[2])
	later := w.press(t, bisiWA, w.press(t, bisiWA, cards[2].Buttons[2].ID)[0].Buttons[0].ID)
	if len(later) != 1 || len(later[0].Buttons) != 3 || later[0].Buttons[0].Title != "Tomorrow" {
		t.Fatalf("later: %+v", later)
	}
	if got := w.press(t, bisiWA, later[0].Buttons[0].ID); len(got) != 1 || !strings.Contains(got[0].Text, r2+" comes back to you tomorrow morning") {
		t.Fatalf("not now: %+v", got)
	}

	// Not reached: an hour, three hours, the next morning, then lapsed.
	r3 := refOf(cards[3])
	nr := cards[3].Buttons[1].ID
	if got := w.press(t, bisiWA, nr); len(got) != 1 || !strings.Contains(got[0].Text, r3+" comes back to you at 11:00 am") {
		t.Fatalf("not reached: %+v", got)
	}
	if got := held(bisi, "?waiting=true"); len(got) != 2 {
		t.Fatalf("put aside: %v", got)
	}
	if got := held(bisi, "?waiting=false"); len(got) != 1 {
		t.Fatalf("to call now: %v", got)
	}
	before = len(w.graph.Sent(bisiWA))
	tick()
	if n := len(w.graph.Sent(bisiWA)) - before; n != 0 {
		t.Fatalf("%d cards before the hour", n)
	}
	now = now.Add(61 * time.Minute)
	tick()
	back := w.graph.Sent(bisiWA)[before:]
	if len(back) != 1 || !strings.Contains(back[0].Text, "Call again: "+r3) || !strings.Contains(back[0].Text, "Not reached 1 time so far.") {
		t.Fatalf("brought back: %+v", back)
	}
	if got := w.press(t, bisiWA, nr); !strings.Contains(got[0].Text, "at 2:01 pm") {
		t.Fatalf("second: %+v", got)
	}
	now = now.Add(3*time.Hour + time.Minute)
	tick()
	if got := w.press(t, bisiWA, nr); !strings.Contains(got[0].Text, "tomorrow morning") {
		t.Fatalf("third: %+v", got)
	}
	// Chika, through the API: the same four answers.
	mine := held(chika, "")
	chika.must(400, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now"})
	chika.must(400, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now", "day": "2026-12-08"})
	chika.must(400, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now", "day": "2027-03-01"})
	kept := chika.must(200, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now", "day": "2026-12-11"})["order"].(map[string]any)
	if kept["state"] != "new" || kept["call_why"] != "not_now" || kept["call_at"] != "2026-12-11T07:00:00Z" {
		t.Fatalf("kept: %v", kept)
	}
	if out := chika.must(200, "POST", "/v1/desk/orders/"+mine[1]+"/answer", map[string]any{"answer": "not_reached"}); out["lapsed"] != false || out["order"].(map[string]any)["attempts"] != float64(1) {
		t.Fatalf("not reached: %v", out)
	}
	chika.must(200, "POST", "/v1/desk/orders/"+mine[2]+"/answer", map[string]any{"answer": "confirmed"})
	bisi.must(404, "POST", "/v1/desk/orders/"+mine[3]+"/answer", map[string]any{"answer": "not_reached"})
	w.env.Drain(t)
	if s := status(mine[2]); s != "accepted" {
		t.Fatalf("Chika's Confirmed: %s", s)
	}

	// The next morning both come back: the one kept for the day, and the
	// one not reached three times.
	now = time.Date(2026, 12, 9, 7, 5, 0, 0, time.UTC)
	before = len(w.graph.Sent(bisiWA))
	tick()
	if n := len(w.graph.Sent(bisiWA)) - before; n != 2 {
		t.Fatalf("%d cards in the morning", n)
	}
	if got := w.press(t, bisiWA, nr); len(got) != 1 || !strings.Contains(got[0].Text, "lapsed as never reached") {
		t.Fatalf("fourth: %+v", got)
	}
	w.env.Drain(t)
	if s := status(r3); s != "declined" {
		t.Fatalf("never reached: %s", s)
	}
	if e := bisi.must(200, "GET", "/v1/desk/orders/"+r3, nil)["order"].(map[string]any); e["state"] != "cancelled" || e["reason"] != "never_reached" || e["attempts"] != float64(4) {
		t.Fatalf("lapsed entry: %v", e)
	}

	// Two new orders, one each, that nobody opens: each passes to the
	// other once thirty minutes are gone in the working day, the manager
	// is told, and with only two on the desk they do not pass back.
	now = time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)
	holder := func(ref string) string {
		t.Helper()
		h, _ := ada.must(200, "GET", "/v1/desk/orders/"+ref, nil)["order"].(map[string]any)["holder_id"].(string)
		return h
	}
	fresh := []string{w.submit(t, "none"), w.submit(t, "none")}
	w.env.Drain(t)
	first := []string{holder(fresh[0]), holder(fresh[1])}
	tick()
	if holder(fresh[0]) != first[0] {
		t.Fatal("passed on at once")
	}
	now = now.Add(31 * time.Minute)
	tick()
	for i, ref := range fresh {
		if h := holder(ref); h == first[i] || h == "" {
			t.Fatalf("%s was not passed on: %s", ref, h)
		}
	}
	var notices int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND group_key LIKE 'desk-passed:%'`, w.biz).Scan(&notices); err != nil || notices == 0 {
		t.Fatalf("the manager was not told: %d %v", notices, err)
	}
	passedTo := []string{holder(fresh[0]), holder(fresh[1])}
	now = now.Add(40 * time.Minute)
	tick()
	if holder(fresh[0]) != passedTo[0] || holder(fresh[1]) != passedTo[1] {
		t.Fatal("passed back")
	}
	// Not at night.
	night := w.submit(t, "none")
	w.env.Drain(t)
	nightWith := holder(night)
	now = time.Date(2026, 12, 9, 22, 0, 0, 0, time.UTC)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET given_at = $2 WHERE reference = $1`, night, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	tick()
	if holder(night) != nightWith {
		t.Fatal("passed on at night")
	}

	// Someone clocked out is given nothing while the desk's people clock in.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO staff_clock (id, tenant_id, user_id, in_at, in_how) VALUES (gen_random_uuid(), $1, $2, now(), 'web')`, w.biz, chikaID); err != nil {
		t.Fatal(err)
	}
	for _, p := range ada.must(200, "GET", "/v1/desk/people", nil)["people"].([]any) {
		x := p.(map[string]any)
		if (x["id"] == chikaID) != (x["in"] == true) || (x["id"] == bisiID) != (x["away"] == true) {
			t.Fatalf("clocked in: %v", x)
		}
	}
	was := len(held(bisi, "?state=new"))
	for range 3 {
		w.submit(t, "none")
		w.env.Drain(t)
	}
	if got := len(held(bisi, "?state=new")); got != was {
		t.Fatalf("someone clocked out was given %d orders", got-was)
	}

	// Three days with no answer: what is to call lapses; what is put aside
	// for a day does not.
	stamp()
	now = now.Add(73 * time.Hour)
	tick()
	// The one kept for a day came back in this sweep: its three days start now.
	if got := held(ada, "?state=new&waiting=false"); len(got) != 1 || got[0] != mine[0] {
		t.Fatalf("still waiting after three days: %v (kept for a day: %s)", got, mine[0])
	}
	var unanswered int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM desk_orders WHERE tenant_id = $1 AND reason = 'unanswered'`, w.biz).Scan(&unanswered); err != nil || unanswered < 4 {
		t.Fatalf("lapsed as unanswered: %d %v", unanswered, err)
	}
}
