package api_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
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
	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/phoneindex"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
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
	// The desk's workflow offers riders itself: deliveries are on, and
	// turning them on leaves the form on the desk.
	if d := ada.must(200, "GET", "/v1/dispatch/workflow", nil); d["on"] != true || d["workflow_id"] != on["workflow_id"] {
		t.Fatalf("deliveries with the form on the desk: %v", d)
	}
	if d := ada.must(200, "POST", "/v1/dispatch/workflow", map[string]any{"replace": true}); d["on"] != true || d["workflow_id"] != on["workflow_id"] {
		t.Fatalf("deliveries turned on with the form on the desk: %v", d)
	}
	if f := ada.must(200, "GET", "/v1/desk/forms", nil)["forms"].([]any); f[0].(map[string]any)["on_desk"] != true {
		t.Fatalf("taken off the desk: %v", f)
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
	if _, ok := entry["source_name"]; ok {
		t.Fatalf("a word with no name is sent as the word alone: %v", entry)
	}
	// Once the business names the word, the sales person holding the order
	// reads the name too, though they may not list the sources.
	ada.must(200, "POST", "/v1/desk/sources", map[string]any{"name": "Instagram ad 1", "word": "ig-ad1"})
	holder.must(403, "GET", "/v1/desk/sources", nil)
	if e := mine(holder)[0].(map[string]any); e["source"] != "ig-ad1" || e["source_name"] != "Instagram ad 1" {
		t.Fatalf("the source's name to the sales person: %v", e)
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
	// Their own pay is theirs, whatever screen they work (never refused as
	// another screen); the payroll itself is not.
	if st, e := holder.do("GET", "/v1/payroll/me", nil); st == 403 {
		t.Fatalf("their own pay: %d %v", st, e)
	}
	holder.must(403, "GET", "/v1/payroll", nil)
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
	// Ten in the morning in Lagos, on a Tuesday years ahead, so the real
	// date never reaches it.
	now := time.Date(2031, 12, 9, 9, 0, 0, 0, time.UTC)
	w.srv.BriefingClock = func() time.Time { return now }
	// The desk stamps an order with the database's clock; the test's clock
	// is days ahead of it, so what was just stamped is moved to the test's.
	stamp := func() {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET given_at = CASE WHEN given_at < '2031-12-01' THEN $2 ELSE given_at END,
			waiting_since = CASE WHEN waiting_since < '2031-12-01' THEN $2 ELSE waiting_since END,
			created_at = CASE WHEN created_at < '2031-12-01' THEN $2 ELSE created_at END WHERE tenant_id = $1`, w.biz, now); err != nil {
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
	chika.must(400, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now", "day": "2031-12-09"})
	chika.must(400, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now", "day": "2027-03-01"})
	kept := chika.must(200, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now", "day": "2031-12-12"})["order"].(map[string]any)
	if kept["state"] != "new" || kept["call_why"] != "not_now" || kept["call_at"] != "2031-12-12T07:00:00Z" {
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
	now = time.Date(2031, 12, 10, 7, 5, 0, 0, time.UTC)
	before = len(w.graph.Sent(bisiWA))
	tick()
	if n := len(w.graph.Sent(bisiWA)) - before; n != 2 {
		t.Fatalf("%d cards in the morning", n)
	}
	// The fourth ends it, so it is asked first.
	if got := w.press(t, bisiWA, nr); len(got) != 1 || !strings.Contains(got[0].Text, "was not reached 3 times already") || got[0].Buttons[0].ID != "dsk:nrx:"+r3 {
		t.Fatalf("not asked first: %+v", got)
	}
	if s := status(r3); s != "received" {
		t.Fatalf("ended before the answer: %s", s)
	}
	if got := w.press(t, bisiWA, "dsk:nrx:"+r3); len(got) != 1 || !strings.Contains(got[0].Text, "lapsed as never reached") {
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
	now = time.Date(2031, 12, 10, 9, 0, 0, 0, time.UTC)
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
	now = time.Date(2031, 12, 10, 22, 0, 0, 0, time.UTC)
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

	// The order's workflow waits fifteen days for its answer: Not now keeps
	// an order no later than eleven days after it came, and one fourteen
	// days old lapses, put aside or not.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET created_at = $3 WHERE tenant_id = $1 AND reference = $2`, w.biz, mine[0], now.Add(-5*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	day := func(n int) string { return now.In(lagosTZ(t)).AddDate(0, 0, n).Format("2006-01-02") }
	if e := chika.must(400, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now", "day": day(8)}); !strings.Contains(fmt.Sprint(e["error"]), "waits on the desk 14 days at most") {
		t.Fatalf("Not now past the order's last day: %v", e)
	}
	chika.must(200, "POST", "/v1/desk/orders/"+mine[0]+"/answer", map[string]any{"answer": "not_now", "day": day(5)})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET created_at = $3 WHERE tenant_id = $1 AND reference = $2`, w.biz, mine[0], now.Add(-desk.MaxAge-time.Minute)); err != nil {
		t.Fatal(err)
	}
	// The sweep without the stamp, which would make the order new again.
	if err := w.srv.DeskTick(ctx); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	if e := ada.must(200, "GET", "/v1/desk/orders/"+mine[0], nil)["order"].(map[string]any); e["state"] != "cancelled" || e["reason"] != "unanswered" {
		t.Fatalf("fourteen days old: %v", e)
	}
	if s := status(mine[0]); s != "declined" {
		t.Fatalf("fourteen days old, the order: %s", s)
	}

	// Chika opens an order and then leaves the desk: the next sweep gives
	// it to Bisi, and the managers are told.
	gone := w.submit(t, "none")
	w.env.Drain(t)
	if h := holder(gone); h != chikaID {
		t.Fatalf("given to %s, not Chika", h)
	}
	chika.must(200, "GET", "/v1/desk/orders/"+gone, nil)
	ada.must(204, "DELETE", "/v1/members/"+chikaID+"/roles/sales", nil)
	tick()
	if h := holder(gone); h != bisiID {
		t.Fatalf("held by %q after Chika left", h)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND group_key = $2`, w.biz, "desk-left:"+gone).Scan(&notices); err != nil || notices == 0 {
		t.Fatalf("the managers were not told Chika's order was given on: %d %v", notices, err)
	}
}

// TestDeskOutcomes (e-commerce E2): a rider's Could not deliver, with a
// reason, brings the order back to the sales person who confirmed it, who
// tries again or closes it; two failures close it after a day unless a
// manager sends it out; the same order sent twice is one order; a blocked
// number's order is held and released; a number whose orders were not
// taken before is marked.
func TestDeskOutcomes(t *testing.T) {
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
	w.srv.Dispatch.CouldNot = w.srv.DeskCouldNot
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	ada.must(200, "POST", "/v1/desk/forms", map[string]any{"replace": true})
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	bisiID := bisi.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	tick := func() {
		t.Helper()
		if err := w.srv.DeskTick(ctx); err != nil {
			t.Fatal(err)
		}
		w.env.Drain(t)
	}
	entry := func(c *client, ref string) map[string]any {
		t.Helper()
		return c.must(200, "GET", "/v1/desk/orders/"+ref, nil)["order"].(map[string]any)
	}
	status := func(ref string) string {
		t.Helper()
		return ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any)["status"].(string)
	}
	refs := func(c *client, q string) []string {
		t.Helper()
		var out []string
		for _, o := range c.must(200, "GET", "/v1/desk/orders"+q, nil)["orders"].([]any) {
			out = append(out, o.(map[string]any)["reference"].(string))
		}
		return out
	}

	// Musa taps in and is a rider of the business.
	const musa = "+2348031110001"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})

	// An order confirmed at the desk goes out with Musa, who cannot deliver it.
	out := func(ref string) uuid.UUID {
		t.Helper()
		ds := ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any)
		var last map[string]any
		for _, d := range ds {
			if d.(map[string]any)["status"] == "offered" {
				last = d.(map[string]any)
			}
		}
		if last == nil {
			t.Fatalf("%s is not offered: %v", ref, ds)
		}
		id := uuid.MustParse(last["id"].(string))
		for _, a := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Arrived} {
			if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, a); err != nil {
				t.Fatalf("%s: %v", a, err)
			}
		}
		return id
	}
	ref := w.submit(t, "none")
	w.env.Drain(t)
	bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
	w.env.Drain(t)
	id := out(ref)
	if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, "failed:because"); err == nil {
		t.Fatal("a reason nobody offers was taken")
	}
	if tap, err := w.srv.Dispatch.Press(ctx, w.biz, id, dispatch.Failed); err != nil || tap.Moved {
		t.Fatalf("asked why: %+v %v", tap, err)
	}
	// The reasons reach Musa's chat as buttons, three and three; he taps one.
	w.tick(t)
	var refused string
	var asked int
	for _, m := range w.graph.Sent(musa) {
		if strings.Contains(m.Text, "why could you not deliver it?") || strings.Contains(m.Text, "Or one of these") {
			asked++
			if len(m.Buttons) != 3 {
				t.Fatalf("reasons: %+v", m)
			}
		}
		for _, b := range m.Buttons {
			if b.Title == "Refused the goods" {
				refused = b.ID
			}
		}
	}
	if asked != 2 || refused == "" {
		t.Fatalf("asked %d times, the button %q", asked, refused)
	}
	if got := w.press(t, musa, refused); len(got) == 0 || !strings.Contains(got[len(got)-1].Text, "is marked not delivered") {
		t.Fatalf("after the reason: %+v", got)
	}
	var how, why string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, failed_reason FROM deliveries WHERE id = $1`, id).Scan(&how, &why); err != nil || how != "failed" || why != "refused" {
		t.Fatalf("could not deliver: %s %s %v", how, why, err)
	}
	w.env.Drain(t)
	if s := status(ref); s != "accepted" {
		t.Fatalf("the order after a failed delivery: %s", s)
	}
	if e := entry(bisi, ref); e["delivery"] != "failed" || e["delivery_reason"] != "refused" || e["delivery_tries"] != float64(1) {
		t.Fatalf("back with its sales person: %v", e)
	}
	if got := refs(bisi, "?only=failed"); len(got) != 1 || got[0] != ref {
		t.Fatalf("the failed list: %v", got)
	}
	// Try again: offered to Musa again; it fails again.
	bisi.must(400, "POST", "/v1/desk/orders/"+ref+"/delivery", map[string]any{"action": "later"})
	if e := bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/delivery", map[string]any{"action": "try_again"})["order"].(map[string]any); e["delivery"] != nil {
		t.Fatalf("out again: %v", e)
	}
	id2 := out(ref)
	if id2 == id {
		t.Fatal("the same delivery again")
	}
	if _, err := w.srv.Dispatch.Press(ctx, w.biz, id2, dispatch.FailedFor+"unreachable"); err != nil {
		t.Fatal(err)
	}
	if e := entry(bisi, ref); e["delivery"] != "failed" || e["delivery_tries"] != float64(2) {
		t.Fatalf("twice: %v", e)
	}
	var managersTold int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND group_key = $2`, w.biz, "desk-failed:"+ref+":2").Scan(&managersTold); err != nil || managersTold == 0 {
		t.Fatalf("the managers were not told of the second failure: %d %v", managersTold, err)
	}
	// Twice is the sales person's limit; a manager may still send it out,
	// and after a day with no word it closes.
	bisi.must(400, "POST", "/v1/desk/orders/"+ref+"/delivery", map[string]any{"action": "try_again"})
	tick()
	if s := status(ref); s != "accepted" {
		t.Fatalf("closed at once: %s", s)
	}
	w.srv.BriefingClock = func() time.Time { return time.Now().Add(25 * time.Hour) }
	tick()
	w.srv.BriefingClock = nil
	if s := status(ref); s != "cancelled" {
		t.Fatalf("after a day: %s", s)
	}
	if e := entry(bisi, ref); e["delivery"] != "closed" {
		t.Fatalf("closed: %v", e)
	}

	// Another: it fails once, kept for tomorrow, then closed by its sales person.
	ref = w.submit(t, "none")
	w.env.Drain(t)
	bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
	w.env.Drain(t)
	if _, err := w.srv.Dispatch.Press(ctx, w.biz, out(ref), dispatch.FailedFor+"another_day"); err != nil {
		t.Fatal(err)
	}
	day := time.Now().In(time.FixedZone("WAT", 3600)).AddDate(0, 0, 1).Format("2006-01-02")
	kept := bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/delivery", map[string]any{"action": "try_again", "day": day})["order"].(map[string]any)
	if kept["delivery"] != "retry" || kept["retry_at"] == nil {
		t.Fatalf("kept for tomorrow: %v", kept)
	}
	// Not before its morning; then it goes out. (Tomorrow morning is
	// anything from eight to thirty-two hours away, by the time of day.)
	tick()
	if e := entry(bisi, ref); e["delivery"] != "retry" {
		t.Fatalf("out before its day: %v", e)
	}
	due, err := time.Parse(time.RFC3339, kept["retry_at"].(string))
	if err != nil {
		t.Fatal(err)
	}
	w.srv.BriefingClock = func() time.Time { return due.Add(time.Minute) }
	tick()
	w.srv.BriefingClock = nil
	if _, err := w.srv.Dispatch.Press(ctx, w.biz, out(ref), dispatch.FailedFor+"no_money"); err != nil {
		t.Fatal(err)
	}
	bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/delivery", map[string]any{"action": "close"})
	if s := status(ref); s != "cancelled" {
		t.Fatalf("closed by its sales person: %s", s)
	}

	// A close kept whose cancel failed: the sweep cancels the order.
	ref = w.submit(t, "none")
	w.env.Drain(t)
	bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
	w.env.Drain(t)
	if _, err := w.srv.Dispatch.Press(ctx, w.biz, out(ref), dispatch.FailedFor+"no_money"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET delivery = 'closed' WHERE tenant_id = $1 AND reference = $2`, w.biz, ref); err != nil {
		t.Fatal(err)
	}
	if s := status(ref); s != "accepted" {
		t.Fatalf("before the sweep: %s", s)
	}
	tick()
	if s := status(ref); s != "cancelled" {
		t.Fatalf("a closed order the sweep left open: %s", s)
	}

	// Paid in full when ordered, then closed: the money is due back
	// (ecommerce decision 9), by the sales person's close and by the sweep
	// when the decision after a close did not happen.
	paidClosed := func() string {
		t.Helper()
		r := w.submit(t, "none")
		w.env.Drain(t)
		bisi.must(200, "POST", "/v1/desk/orders/"+r+"/answer", map[string]any{"answer": "confirmed"})
		w.env.Drain(t)
		if _, err := w.srv.Dispatch.Press(ctx, w.biz, out(r), dispatch.FailedFor+"not_home"); err != nil {
			t.Fatal(err)
		}
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET status = 'paid', paid_at = now(), paid_kobo = total_kobo WHERE tenant_id = $1 AND reference = $2`, w.biz, r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	ref = paidClosed()
	bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/delivery", map[string]any{"action": "close"})
	if s := status(ref); s != "refund_due" {
		t.Fatalf("a paid order closed: %s, not refund due", s)
	}
	ref = paidClosed()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET delivery = 'closed' WHERE tenant_id = $1 AND reference = $2`, w.biz, ref); err != nil {
		t.Fatal(err)
	}
	tick()
	if s := status(ref); s != "refund_due" {
		t.Fatalf("a paid order closed, left by the sweep: %s", s)
	}

	// Cash taken at the door is never Could not deliver.
	ref = w.submit(t, "none")
	w.env.Drain(t)
	bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
	w.env.Drain(t)
	cashID := out(ref)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE deliveries SET paid_how = 'cash' WHERE id = $1`, cashID); err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{dispatch.Failed, dispatch.FailedFor + "refused"} {
		if _, err := w.srv.Dispatch.Press(ctx, w.biz, cashID, a); !errors.Is(err, dispatch.ErrMove) {
			t.Fatalf("%s after the cash: %v", a, err)
		}
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM deliveries WHERE id = $1`, cashID).Scan(&how); err != nil || how != "arrived" {
		t.Fatalf("after the cash: %s %v", how, err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE deliveries SET paid_how = NULL WHERE id = $1`, cashID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.Dispatch.Press(ctx, w.biz, cashID, dispatch.FailedFor+"refused"); err != nil {
		t.Fatal(err)
	}

	// The same order sent twice: marked, with the same person, and
	// confirming one closes the other.
	w.phone = "+2348031112222"
	b1 := w.submit(t, "none")
	w.env.Drain(t)
	b2 := w.submit(t, "none")
	w.env.Drain(t)
	if e := entry(bisi, b2); e["hold"] != "again" || e["hold_ref"] != b1 || e["holder_id"] != bisiID {
		t.Fatalf("the same order again: %v", e)
	}
	if got := refs(bisi, "?waiting=false"); got[len(got)-1] != b2 {
		t.Fatalf("a marked order is not at the bottom: %v", got)
	}
	bisi.must(200, "POST", "/v1/desk/orders/"+b2+"/answer", map[string]any{"answer": "confirmed"})
	w.env.Drain(t)
	if e := entry(bisi, b1); e["state"] != "cancelled" || e["reason"] != "duplicate" {
		t.Fatalf("the other one: %v", e)
	}
	if s1, s2 := status(b1), status(b2); s1 != "declined" || s2 != "accepted" {
		t.Fatalf("orders: %s %s", s1, s2)
	}

	// The blocked list: from an order, kept without the number.
	bisi.must(403, "POST", "/v1/desk/orders/"+b2+"/block", map[string]any{})
	ada.must(200, "POST", "/v1/desk/orders/"+b2+"/block", map[string]any{"note": "never pays"})
	list := ada.must(200, "GET", "/v1/desk/blocked", nil)["blocked"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["reference"] != b2 || list[0].(map[string]any)["note"] != "never pays" {
		t.Fatalf("blocked: %v", list)
	}
	for k := range list[0].(map[string]any) {
		if strings.Contains(k, "phone") || strings.Contains(k, "hash") {
			t.Fatalf("the list carries %q", k)
		}
	}
	bisi.must(403, "GET", "/v1/desk/blocked", nil)
	// The blocked number's next order is taken, held, and given to nobody.
	b3 := w.submit(t, "none")
	w.env.Drain(t)
	tick()
	if e := entry(ada, b3); e["hold"] != "blocked" || e["holder_id"] != nil || e["state"] != "new" {
		t.Fatalf("held: %v", e)
	}
	if got := refs(ada, "?only=held"); len(got) != 1 || got[0] != b3 {
		t.Fatalf("the held list: %v", got)
	}
	// Held is not to call: it stays out of To call and To call back.
	for _, q := range []string{"?waiting=false", "?waiting=true"} {
		if got := refs(ada, q); slices.Contains(got, b3) {
			t.Fatalf("a held order in %s: %v", q, got)
		}
	}
	bisi.must(404, "GET", "/v1/desk/orders/"+b3, nil)
	// Released: it goes to a sales person at the next sweep.
	bisi.must(403, "POST", "/v1/desk/orders/"+b3+"/release", nil)
	if e := ada.must(200, "POST", "/v1/desk/orders/"+b3+"/release", nil)["order"].(map[string]any); e["released"] != true {
		t.Fatalf("released: %v", e)
	}
	tick()
	if e := entry(bisi, b3); e["holder_id"] != bisiID || e["hold"] != "blocked" {
		t.Fatalf("given after release: %v", e)
	}
	if got := refs(ada, "?only=held"); len(got) != 0 {
		t.Fatalf("still held: %v", got)
	}
	// Taken off the list, and put back by its number.
	ada.must(204, "DELETE", "/v1/desk/blocked/"+list[0].(map[string]any)["id"].(string), nil)
	ada.must(404, "DELETE", "/v1/desk/blocked/"+list[0].(map[string]any)["id"].(string), nil)
	ada.must(400, "POST", "/v1/desk/blocked", map[string]any{"phone": "hello"})
	ada.must(200, "POST", "/v1/desk/blocked", map[string]any{"phone": "0803 111 2222"})
	bisi.must(200, "POST", "/v1/desk/orders/"+b3+"/answer", map[string]any{"answer": "cancelled", "reason": "fake"})
	b4 := w.submit(t, "none")
	w.env.Drain(t)
	if e := entry(ada, b4); e["hold"] != "blocked" {
		t.Fatalf("blocked by its number: %v", e)
	}

	// The same order again, let through by a manager, is an order of its
	// own: confirming the first does not close it. A third sent again is
	// closed with the first.
	w.phone = "+2348031114444"
	p1 := w.submit(t, "none")
	w.env.Drain(t)
	p2 := w.submit(t, "none")
	w.env.Drain(t)
	p3 := w.submit(t, "none")
	w.env.Drain(t)
	if e := entry(bisi, p3); e["hold"] != "again" || e["hold_ref"] != p1 {
		t.Fatalf("the third: %v", e)
	}
	ada.must(200, "POST", "/v1/desk/orders/"+p2+"/release", nil)
	bisi.must(200, "POST", "/v1/desk/orders/"+p1+"/answer", map[string]any{"answer": "confirmed"})
	w.env.Drain(t)
	if e := entry(bisi, p2); e["state"] != "new" {
		t.Fatalf("a released order was closed with its pair: %v", e)
	}
	if e := entry(bisi, p3); e["state"] != "cancelled" || e["reason"] != "duplicate" {
		t.Fatalf("the third was left open: %v", e)
	}
	bisi.must(200, "POST", "/v1/desk/orders/"+p2+"/answer", map[string]any{"answer": "cancelled", "reason": "changed_mind"})
	w.env.Drain(t)

	// An answer whose workflow was not told is told by the sweep.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET signalled_at = NULL WHERE tenant_id = $1 AND reference = $2`, w.biz, p2); err != nil {
		t.Fatal(err)
	}
	tick()
	var untold int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM desk_orders WHERE tenant_id = $1 AND state <> 'new' AND signalled_at IS NULL`, w.biz).Scan(&untold); err != nil || untold != 0 {
		t.Fatalf("%d answers not told: %v", untold, err)
	}

	// An owner who clocks in for the shop does not make the sales people
	// look clocked out.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO staff_clock (id, tenant_id, user_id, in_at, in_how)
		SELECT gen_random_uuid(), $1, m.user_id, now(), 'web' FROM memberships m WHERE m.tenant_id = $1 AND m.role = 'owner' LIMIT 1`, w.biz); err != nil {
		t.Fatal(err)
	}
	for _, p := range ada.must(200, "GET", "/v1/desk/people", nil)["people"].([]any) {
		if p.(map[string]any)["away"] != false {
			t.Fatalf("away because the owner clocks in: %v", p)
		}
	}

	// Two orders not taken before mark the third.
	w.phone = "+2348031113333"
	for range 2 {
		r := w.submit(t, "none")
		w.env.Drain(t)
		bisi.must(200, "POST", "/v1/desk/orders/"+r+"/answer", map[string]any{"answer": "cancelled", "reason": "fake"})
		w.env.Drain(t)
	}
	c3 := w.submit(t, "none")
	w.env.Drain(t)
	if e := entry(bisi, c3); e["hold"] != "not_taken" || e["hold_count"] != float64(2) || e["holder_id"] != bisiID {
		t.Fatalf("not taken before: %v", e)
	}
	var held int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM desk_events WHERE tenant_id = $1 AND kind = 'held'`, w.biz).Scan(&held); err != nil || held != 6 {
		t.Fatalf("%d held events: %v", held, err)
	}
}

// TestAgentsStock (e-commerce E3): stock sent to a rider is on the way
// until they say it arrived, then theirs; what did not arrive is a stock
// loss; an order goes to the rider who holds the goods, and delivering it
// lowers what they hold; a count that comes up short is a loss against
// them; with nobody holding enough, the order waits and the owner is told.
func TestAgentsStock(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	ctx := context.Background()
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	bisi := addMember(t, w.world, ada, "bisi", "sales")

	// Thirty of the thing the shop's order form sells (its row is "1").
	item := uuid.New()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO stock_items (id, tenant_id, name, unit, created_by) VALUES ($1, $2, 'Jollof rice', 'pack', 'test')`, item, w.biz); err != nil {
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
	count := func() int64 {
		t.Helper()
		var n int64
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count FROM stock_items WHERE id = $1`, item).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Two riders for Lekki, both tapped in.
	const musa, tunde = "+2348031110001", "+2348031110002"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	rider := map[string]string{}
	for phone, name := range map[string]string{musa: "Musa Bello", tunde: "Tunde Ojo"} {
		// Each taps in by a link of their own: it works once.
		loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
		w.whatsapp(t, phone, loc.Query().Get("text"))
		rider[phone] = ada.must(201, "POST", "/v1/riders", map[string]any{"name": name, "phone": phone, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
	}
	view := func() (map[string]map[string]any, map[string]any, []any) {
		t.Helper()
		v := ada.must(200, "GET", "/v1/desk/agents", nil)
		holds := map[string]map[string]any{}
		for _, a := range v["agents"].([]any) {
			x := a.(map[string]any)
			if hs := x["holdings"].([]any); len(hs) == 1 {
				holds[x["id"].(string)] = hs[0].(map[string]any)
			}
		}
		return holds, v["items"].([]any)[0].(map[string]any), v["sendings"].([]any)
	}
	if _, it, _ := view(); it["count"] != float64(30) || it["shelf"] != float64(30) || it["item"] != "Jollof rice" {
		t.Fatalf("the shelf: %v", it)
	}
	bisi.must(403, "GET", "/v1/desk/agents", nil)

	// Twenty sent to Musa: on the way, off the shelf, the count unchanged.
	send := map[string]any{"rider_id": rider[musa], "stock_item_id": item, "quantity": 20, "carrier": "GIG", "waybill": "W-1"}
	sent := ada.must(201, "POST", "/v1/desk/agents/sendings", send)["sending"].(map[string]any)
	w.srv.WaitBackground()
	holds, it, open := view()
	if it["shelf"] != float64(10) || it["count"] != float64(30) || len(open) != 1 || holds[rider[musa]]["on_way"] != float64(20) || holds[rider[musa]]["count"] != float64(0) {
		t.Fatalf("on the way: %v %v %v", holds, it, open)
	}
	send["quantity"] = 11
	ada.must(400, "POST", "/v1/desk/agents/sendings", send)
	send["quantity"] = 0
	ada.must(400, "POST", "/v1/desk/agents/sendings", send)
	// Musa is told in his chat, and says it arrived.
	card := w.graph.Last(t, musa)
	if !strings.Contains(card.Text, "has sent you 20 × Jollof rice") || !strings.Contains(card.Text, "GIG, waybill W-1") || len(card.Buttons) != 2 || card.Buttons[0].Title != "It arrived" {
		t.Fatalf("the card: %+v", card)
	}
	// Somebody else's tap on Musa's button is refused.
	if got := w.press(t, tunde, card.Buttons[0].ID); len(got) != 1 || strings.Contains(got[0].Text, "are with you now") {
		t.Fatalf("another rider's tap: %+v", got)
	}
	if got := w.press(t, musa, card.Buttons[0].ID); len(got) != 1 || !strings.Contains(got[0].Text, "20 × Jollof rice are with you now") {
		t.Fatalf("arrived: %+v", got)
	}
	if got := w.press(t, musa, card.Buttons[0].ID); len(got) != 1 || !strings.Contains(got[0].Text, "answered already") {
		t.Fatalf("again: %+v", got)
	}
	if holds, it, open := view(); holds[rider[musa]]["count"] != float64(20) || holds[rider[musa]]["on_way"] != float64(0) || it["shelf"] != float64(10) || len(open) != 0 {
		t.Fatalf("arrived: %v %v %v", holds, it, open)
	}
	ada.must(409, "POST", "/v1/desk/agents/sendings/"+sent["id"].(string)+"/arrived", map[string]any{})

	// Five to Tunde: not all came; the business records three; two are lost.
	send["rider_id"], send["quantity"] = rider[tunde], 5
	five := ada.must(201, "POST", "/v1/desk/agents/sendings", send)["sending"].(map[string]any)["id"].(string)
	w.srv.WaitBackground()
	if c := w.graph.Last(t, tunde); len(c.Buttons) != 2 {
		t.Fatalf("Tunde's card: %+v (all: %+v)", c, w.graph.Sent(tunde))
	}
	if got := w.press(t, tunde, w.graph.Last(t, tunde).Buttons[1].ID); len(got) != 1 || !strings.Contains(got[0].Text, "will check how many came") {
		t.Fatalf("not all came: %+v", got)
	}
	var notices int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND group_key = $2`, w.biz, "desk-stock:"+five).Scan(&notices); err != nil || notices == 0 {
		t.Fatalf("the managers were not told: %d %v", notices, err)
	}
	ada.must(400, "POST", "/v1/desk/agents/sendings/"+five+"/arrived", map[string]any{"arrived": 6})
	if s := ada.must(200, "POST", "/v1/desk/agents/sendings/"+five+"/arrived", map[string]any{"arrived": 3})["sending"].(map[string]any); s["status"] != "short" || s["arrived"] != float64(3) {
		t.Fatalf("short: %v", s)
	}
	if holds, it, _ := view(); holds[rider[tunde]]["count"] != float64(3) || holds[rider[tunde]]["lost"] != float64(2) || it["count"] != float64(28) || it["shelf"] != float64(5) || count() != 28 {
		t.Fatalf("after the loss: %v %v", holds, it)
	}
	// Two come back from Tunde: he holds one, the shelf seven.
	back := map[string]any{"stock_item_id": item, "quantity": 2}
	ada.must(400, "POST", "/v1/desk/agents/"+rider[tunde]+"/return", back)
	ada.must(200, "POST", "/v1/desk/agents/"+rider[tunde]+"/return", back, "Idempotency-Key", "back-1")
	ada.must(400, "POST", "/v1/desk/agents/"+rider[tunde]+"/return", map[string]any{"stock_item_id": item, "quantity": 5}, "Idempotency-Key", "back-2")
	if holds, it, _ := view(); holds[rider[tunde]]["count"] != float64(1) || it["shelf"] != float64(7) || count() != 28 {
		t.Fatalf("after the return: %v %v", holds, it)
	}

	// An order of two goes to Musa, who holds enough, not to Tunde, who
	// holds one; Delivered lowers what Musa holds.
	ref := w.order(t, "none")
	offered := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{})
	if offered["status"] != "offered" || offered["rider"] != "Musa Bello" {
		t.Fatalf("offered: %v", offered)
	}
	id := uuid.MustParse(offered["delivery"].(map[string]any)["id"].(string))
	for _, a := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Arrived, dispatch.Delivered} {
		if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, a); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
	}
	if holds, _, _ := view(); holds[rider[musa]]["count"] != float64(18) {
		t.Fatalf("after the delivery: %v", holds)
	}

	// Musa's stock is counted: twelve where eighteen were thought. Six are
	// a loss against him, and off the item's count.
	ada.must(400, "POST", "/v1/desk/agents/"+rider[musa]+"/count", map[string]any{"stock_item_id": item, "counted": 19}, "Idempotency-Key", "count-0")
	if out := ada.must(200, "POST", "/v1/desk/agents/"+rider[musa]+"/count", map[string]any{"stock_item_id": item, "counted": 12}, "Idempotency-Key", "count-1"); out["lost"] != float64(6) {
		t.Fatalf("counted: %v", out)
	}
	if holds, it, _ := view(); holds[rider[musa]]["count"] != float64(12) || holds[rider[musa]]["lost"] != float64(6) || it["count"] != float64(22) || count() != 22 {
		t.Fatalf("after the count: %v %v", holds, it)
	}

	// With nobody in the area holding enough, the order waits for the
	// owner, who is told who is short.
	if out := ada.must(200, "POST", "/v1/desk/agents/"+rider[musa]+"/count", map[string]any{"stock_item_id": item, "counted": 1}, "Idempotency-Key", "count-2"); out["lost"] != float64(11) {
		t.Fatalf("counted again: %v", out)
	}
	ref = w.order(t, "none")
	if out := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{}); out["status"] != "no_rider" {
		t.Fatalf("nobody holds enough: %v", out)
	}
}

// TestAgentsRemittance (e-commerce E4): a rider who keeps their fee from
// the cash owes each order's cash less the fee; one transfer in the
// business's money log is offered for what they owe and, confirmed once,
// clears five orders; their statement then says nothing is owed; fees
// kept are not paid again.
func TestAgentsRemittance(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	ctx := context.Background()
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	const musa = "+2348031110001"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	rider := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
	agent := func() map[string]any {
		t.Helper()
		for _, a := range ada.must(200, "GET", "/v1/desk/agents", nil)["agents"].([]any) {
			if a.(map[string]any)["id"] == rider {
				return a.(map[string]any)
			}
		}
		t.Fatal("no such agent")
		return nil
	}
	statement := func() (map[string]any, []any) {
		t.Helper()
		v := ada.must(200, "GET", "/v1/desk/agents/"+rider+"/statement?days=7", nil)
		return v["statement"].(map[string]any), v["transfers"].([]any)
	}
	deliver := func() string {
		t.Helper()
		ref := w.order(t, "on_delivery")
		offered := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{})
		id := uuid.MustParse(offered["delivery"].(map[string]any)["id"].(string))
		for _, a := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Cash} {
			if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, a); err != nil {
				t.Fatalf("%s: %v", a, err)
			}
		}
		return ref
	}

	// Without the setting, the whole cash is owed and the fee is due.
	deliver()
	if a := agent(); a["keeps_fee"] != false || a["owed_kobo"] != float64(650000) {
		t.Fatalf("the whole cash owed: %v", a)
	}
	// Cash handed in, the request sent twice: recorded once.
	ada.must(200, "POST", "/v1/desk/agents/"+rider+"/remit", map[string]any{"amount_kobo": 300000, "how": "cash"}, "Idempotency-Key", "cash-1")
	if again := ada.must(200, "POST", "/v1/desk/agents/"+rider+"/remit", map[string]any{"amount_kobo": 300000, "how": "cash"}, "Idempotency-Key", "cash-1"); again["owed_kobo"] != float64(350000) {
		t.Fatalf("cash sent twice: %v", again)
	}
	// The same from the Pay riders page.
	for range 2 {
		if left := ada.must(200, "POST", "/v1/riders/"+rider+"/remit", map[string]any{"amount_kobo": 100000, "how": "cash"}, "Idempotency-Key", "page-1"); left["owed_kobo"] != float64(250000) {
			t.Fatalf("cash sent twice from Pay riders: %v", left)
		}
	}
	ada.must(200, "POST", "/v1/desk/agents/"+rider+"/remit", map[string]any{"amount_kobo": 250000, "how": "cash"}, "Idempotency-Key", "cash-2")
	ada.must(400, "PATCH", "/v1/desk/agents/"+rider, map[string]any{})
	ada.must(404, "PATCH", "/v1/desk/agents/"+uuid.NewString(), map[string]any{"keeps_fee": true})
	ada.must(200, "PATCH", "/v1/desk/agents/"+rider, map[string]any{"keeps_fee": true})

	// Five orders of ₦6,500 each, his fee ₦1,000: he owes ₦5,500 an order.
	var kept string
	for range 5 {
		kept = deliver()
	}
	if a := agent(); a["keeps_fee"] != true || a["owed_kobo"] != float64(5*550000) {
		t.Fatalf("net of fees: %v", a)
	}
	st, offered := statement()
	if st["delivered"] != float64(6) || st["collected_kobo"] != float64(6*650000) || st["kept_kobo"] != float64(5*100000) || st["fees_due_kobo"] != float64(100000) ||
		st["sent_back_kobo"] != float64(650000) || st["owed_kobo"] != float64(5*550000) || st["owed_orders"] != float64(5) || st["keeps_fee"] != true || len(offered) != 0 {
		t.Fatalf("statement: %v %v", st, offered)
	}
	// The fees he kept are not due again: only the first delivery's.
	if lines := ada.must(200, "GET", "/v1/riders/pay", nil)["lines"].([]any); len(lines) != 1 || lines[0].(map[string]any)["fees_kobo"] != float64(100000) {
		t.Fatalf("fees due: %v", lines)
	}

	// His one transfer for the five, and another that is too much.
	mlog := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	in := func(ref string, kobo int64) string {
		t.Helper()
		id, _, err := mlog.Record(ctx, w.biz, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "bank/main", Reference: ref,
			AmountKobo: &kobo, Source: "entered", Description: "Transfer from MUSA BELLO", EnteredBy: "test"})
		if err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	in("TRF-BIG", 9000000)
	his := in("TRF-MUSA", 5*550000)
	_, offered = statement()
	if len(offered) != 1 || offered[0].(map[string]any)["entry_id"] != his || offered[0].(map[string]any)["exact"] != true {
		t.Fatalf("offered: %v", offered)
	}
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	bisi.must(403, "POST", "/v1/desk/agents/"+rider+"/remit", map[string]any{"entry_id": his})
	out := ada.must(200, "POST", "/v1/desk/agents/"+rider+"/remit", map[string]any{"entry_id": his})
	if out["owed_kobo"] != float64(0) || out["counted_kobo"] != float64(5*550000) {
		t.Fatalf("one transfer for five orders: %v", out)
	}
	// Counted once: the same transfer again counts nothing.
	ada.must(400, "POST", "/v1/desk/agents/"+rider+"/remit", map[string]any{"entry_id": his})
	st, offered = statement()
	if st["owed_kobo"] != float64(0) || st["owed_orders"] != float64(0) || st["sent_back_kobo"] != float64(650000+5*550000) || len(offered) != 0 {
		t.Fatalf("nothing owed: %v %v", st, offered)
	}
	var settled int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM rider_remittances WHERE tenant_id = $1 AND settled_at IS NOT NULL`, w.biz).Scan(&settled); err != nil || settled != 6 {
		t.Fatalf("%d orders cleared: %v", settled, err)
	}

	// Confirming a delivery whose fee he kept pays him nothing more.
	ada.must(200, "POST", "/v1/storefront/orders/"+kept+"/confirm", map[string]any{"how": "bank"})
	var fees, net int64
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT p.fees_kobo, p.net_kobo FROM rider_payouts p JOIN deliveries d ON d.payout_id = p.id
		JOIN storefront_orders o ON o.id = d.order_id WHERE o.reference = $1`, kept).Scan(&fees, &net); err != nil || fees != 0 || net != 0 {
		t.Fatalf("a kept fee paid again: fees %d net %d %v", fees, net, err)
	}

	// The statement goes to his chat, and says nothing is owed.
	if sent := ada.must(200, "POST", "/v1/desk/agents/"+rider+"/statement/send?days=7", nil); sent["sent"] != true {
		t.Fatalf("sent: %v", sent)
	}
	said := w.graph.Last(t, musa).Text
	for _, want := range []string{"Your last 7 days:", "Delivered 6. Cash you collected: ₦39,000.", "Kept as your fees: ₦5,000.", "Sent back: ₦34,000.", "You owe nothing. Thank you."} {
		if !strings.Contains(said, want) {
			t.Fatalf("the statement in chat lacks %q: %s", want, said)
		}
	}
	ada.must(400, "GET", "/v1/desk/agents/"+rider+"/statement?days=5", nil)
}

// TestDeskProfit (e-commerce E5): each figure of the Profit page against a
// fixed set of orders; commission only for an order delivered and paid; a
// sales person sees their own figures and nothing else; cost and profit
// only for those who may see the business's money; the morning's line.
func TestDeskProfit(t *testing.T) {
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
	// Accepted orders take their goods from stock, as the server has it.
	w.orders.Moves = &stock.Stock{Pool: w.env.DB.App}
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	ada.must(200, "POST", "/v1/desk/forms", map[string]any{"replace": true})
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	bisiID := bisi.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)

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

	// A source with a word made from its name, and what was spent on it today.
	src := ada.must(200, "POST", "/v1/desk/sources", map[string]any{"name": "Facebook Dec"})["source"].(map[string]any)
	if src["word"] != "facebook-dec" || src["name"] != "Facebook Dec" {
		t.Fatalf("the source: %v", src)
	}
	ada.must(400, "POST", "/v1/desk/sources", map[string]any{"name": "???"})
	today := time.Now().In(lagosTZ(t)).Format("2006-01-02")
	ada.must(404, "POST", "/v1/desk/sources/nobody/spend", map[string]any{"day": today, "amount_kobo": 100})
	ada.must(400, "POST", "/v1/desk/sources/facebook-dec/spend", map[string]any{"day": today, "amount_kobo": 0})
	ada.must(200, "POST", "/v1/desk/sources/facebook-dec/spend", map[string]any{"day": today, "amount_kobo": 990000})
	// Said again for the day, it replaces.
	ada.must(200, "POST", "/v1/desk/sources/facebook-dec/spend", map[string]any{"day": today, "amount_kobo": 150000})
	if v := ada.must(200, "GET", "/v1/desk/sources", nil); len(v["sources"].([]any)) != 1 || len(v["spend"].([]any)) != 1 || v["spend"].([]any)[0].(map[string]any)["amount_kobo"] != float64(150000) {
		t.Fatalf("sources: %v", v)
	}

	// Everyone earns five percent of what the buyer paid.
	ada.must(400, "PUT", "/v1/desk/commission", map[string]any{"rules": []map[string]any{{"user_id": nil, "kind": "percent", "value": 10001}}})
	ada.must(400, "PUT", "/v1/desk/commission", map[string]any{"rules": []map[string]any{{"user_id": uuid.NewString(), "kind": "amount", "value": 100}}})
	ada.must(200, "PUT", "/v1/desk/commission", map[string]any{"rules": []map[string]any{{"user_id": nil, "kind": "percent", "value": 500}}})

	deliver := func(ref string, last string) {
		t.Helper()
		ds := ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any)
		if len(ds) == 0 {
			t.Fatalf("%s was not offered", ref)
		}
		id := uuid.MustParse(ds[len(ds)-1].(map[string]any)["id"].(string))
		for _, a := range []string{dispatch.Accept, dispatch.PickedUp, last} {
			if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, a); err != nil {
				t.Fatalf("%s: %v", a, err)
			}
		}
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
	// From the source: one delivered and paid in cash, one confirmed and
	// still out, one cancelled.
	w.source = "facebook-dec"
	paid := w.submit(t, "on_delivery")
	answer(paid, "confirmed")
	deliver(paid, dispatch.Cash)
	out := w.submit(t, "on_delivery")
	answer(out, "confirmed")
	answer(w.submit(t, "on_delivery"), "cancelled")
	// From nowhere: delivered, and nothing paid for it.
	w.source = ""
	free := w.submit(t, "none")
	answer(free, "confirmed")
	deliver(free, dispatch.Arrived)
	ds := ada.must(200, "GET", "/v1/storefront/orders/"+free+"/deliveries", nil)["deliveries"].([]any)
	if _, err := w.srv.Dispatch.Press(ctx, w.biz, uuid.MustParse(ds[len(ds)-1].(map[string]any)["id"].(string)), dispatch.Delivered); err != nil {
		t.Fatal(err)
	}

	figures := func(m map[string]any, keys ...string) []float64 {
		out := make([]float64, len(keys))
		for i, k := range keys {
			out[i], _ = m[k].(float64)
		}
		return out
	}
	all := []string{"orders", "confirmed", "delivered", "sales_kobo", "goods_kobo", "delivery_kobo", "adverts_kobo", "commission_kobo", "made_kobo"}
	same := func(what string, m map[string]any, want ...float64) {
		t.Helper()
		if got := figures(m, all...); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: %v, want %v (%v)", what, got, want, m)
		}
	}
	byKey := func(rows any, key string) map[string]any {
		t.Helper()
		for _, r := range rows.([]any) {
			if r.(map[string]any)["key"] == key {
				return r.(map[string]any)
			}
		}
		t.Fatalf("no row %q in %v", key, rows)
		return nil
	}
	v := ada.must(200, "GET", "/v1/desk/profit?days=7", nil)
	p := v["profit"].(map[string]any)
	if v["costs"] != true || p["no_cost"] != float64(0) {
		t.Fatalf("costs: %v %v", v["costs"], p["no_cost"])
	}
	// Sales ₦6,500 (one paid). Goods 2 × 2 × ₦1,000. Delivery 2 × ₦1,000.
	// Adverts ₦1,500. Commission 5% of ₦6,500. Made is what is left.
	same("the total", p["total"].(map[string]any), 4, 3, 2, 650000, 400000, 200000, 150000, 32500, -132500)
	product := byKey(p["products"], "1")
	same("the product", product, 4, 3, 2, 500000, 400000, 0, 0, 0, 100000)
	if product["name"] != "Jollof rice" || product["units"] != float64(4) {
		t.Fatalf("the product: %v", product)
	}
	person := byKey(p["people"], bisiID)
	same("Bisi", person, 4, 3, 2, 650000, 400000, 200000, 0, 32500, 17500)
	if person["name"] == "" {
		t.Fatalf("Bisi has no name: %v", person)
	}
	same("Lekki", byKey(p["states"], "Lekki"), 4, 3, 2, 650000, 400000, 200000, 0, 32500, 17500)
	agent := byKey(p["agents"], rider)
	same("Musa", agent, 0, 0, 2, 650000, 400000, 200000, 0, 32500, 17500)
	if agent["name"] != "Musa Bello" {
		t.Fatalf("the agent: %v", agent)
	}
	fb := byKey(p["sources"], "facebook-dec")
	same("the source", fb, 3, 2, 1, 650000, 200000, 100000, 150000, 32500, 167500)
	if fb["name"] != "Facebook Dec" {
		t.Fatalf("the source: %v", fb)
	}
	same("no source", byKey(p["sources"], ""), 1, 1, 1, 0, 200000, 100000, 0, 0, -300000)

	// How the desk is doing (§10.1), of the orders that came: four, all
	// answered, three confirmed, two delivered; the one still out is
	// refused at the door.
	deliver(out, dispatch.FailedFor+"refused")
	w.env.Drain(t)
	p = ada.must(200, "GET", "/v1/desk/profit?days=7", nil)["profit"].(map[string]any)
	cameKeys := []string{"answered", "confirmed", "delivered", "sent_out", "refused", "failed"}
	came := func(what string, m map[string]any, want ...float64) {
		t.Helper()
		if got := figures(m["came"].(map[string]any), cameKeys...); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s came: %v, want %v (%v)", what, got, want, m["came"])
		}
	}
	rates := func(what string, m map[string]any, want map[string]float64) {
		t.Helper()
		got := map[string]float64{}
		for k, v := range m["rates"].(map[string]any) {
			got[k] = math.Round(v.(float64)*1000) / 1000
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s rates: %v, want %v", what, got, want)
		}
	}
	total := p["total"].(map[string]any)
	came("in all", total, 4, 3, 2, 3, 1, 1)
	rates("in all", total, map[string]float64{"confirmation": 0.75, "delivery": 0.667, "success": 0.5, "refusal": 0.333})
	musaRow := byKey(p["agents"], rider)
	came("Musa", musaRow, 0, 3, 2, 3, 1, 1)
	rates("Musa", musaRow, map[string]float64{"delivery": 0.667, "refusal": 0.333})
	if fr := musaRow["fail_reasons"].([]any); len(fr) != 1 || fr[0].(map[string]any)["reason"] != "refused" || fr[0].(map[string]any)["share"] != float64(1) {
		t.Fatalf("why Musa's failed: %v", musaRow["fail_reasons"])
	}
	if fr := byKey(p["states"], "Lekki")["fail_reasons"].([]any); len(fr) != 1 || fr[0].(map[string]any)["count"] != float64(1) {
		t.Fatalf("why Lekki's failed: %v", fr)
	}
	if cr := p["cancel_reasons"].([]any); len(cr) != 1 || cr[0].(map[string]any)["reason"] != "changed_mind" || cr[0].(map[string]any)["share"] != float64(1) {
		t.Fatalf("why cancelled: %v", p["cancel_reasons"])
	}
	if fr := p["fail_reasons"].([]any); len(fr) != 1 || fr[0].(map[string]any)["reason"] != "refused" {
		t.Fatalf("why failed: %v", p["fail_reasons"])
	}
	// The source's adverts: ₦1,500 for 3 orders that came and 1 delivered,
	// which sold ₦6,500 and made ₦1,675.
	ads, _ := byKey(p["sources"], "facebook-dec")["ads"].(map[string]any)
	if got := figures(ads, "per_order_kobo", "per_delivered_kobo", "sales_per_naira_kobo", "made_per_naira_kobo"); !reflect.DeepEqual(got, []float64{50000, 150000, 433, 112}) {
		t.Fatalf("the source's adverts: %v", ads)
	}
	if _, ok := byKey(p["sources"], "")["ads"]; ok {
		t.Fatal("advert figures for a source nothing was spent on")
	}

	// A rule of Bisi's own: ₦500 an order delivered and paid, so once.
	ada.must(200, "PUT", "/v1/desk/commission", map[string]any{"rules": []map[string]any{
		{"user_id": nil, "kind": "percent", "value": 500}, {"user_id": bisiID, "kind": "amount", "value": 50000}}})
	if rules := ada.must(200, "GET", "/v1/desk/commission", nil); len(rules["rules"].([]any)) != 2 || len(rules["people"].([]any)) != 1 {
		t.Fatalf("rules: %v", rules)
	}
	p = ada.must(200, "GET", "/v1/desk/profit?days=7", nil)["profit"].(map[string]any)
	if got := p["total"].(map[string]any)["commission_kobo"]; got != float64(50000) {
		t.Fatalf("an amount, once: %v", got)
	}

	// Bisi sees her own figures, and not the page.
	bisi.must(403, "GET", "/v1/desk/profit", nil)
	bisi.must(403, "GET", "/v1/desk/sources", nil)
	bisi.must(403, "GET", "/v1/desk/commission", nil)
	if mine := bisi.must(200, "GET", "/v1/desk/profit/mine?days=7", nil)["mine"].(map[string]any); mine["orders"] != float64(4) || mine["confirmed"] != float64(3) ||
		mine["delivered"] != float64(2) || mine["commission_kobo"] != float64(50000) || len(mine) != 4 {
		t.Fatalf("Bisi's own: %v", mine)
	}

	// A manager of the desk who may not see the business's money: the
	// counts and the sales, no costs, and no setting what people earn.
	ada.must(201, "PUT", "/v1/roles/desk_lead", map[string]any{"permissions": []string{"desk.work", "desk.manage"}})
	chidi := addMember(t, w.world, ada, "chidi", "desk_lead")
	cv := chidi.must(200, "GET", "/v1/desk/profit?days=7", nil)
	if cv["costs"] != false {
		t.Fatalf("costs for one who may not see money: %v", cv["costs"])
	}
	same("without costs", cv["profit"].(map[string]any)["total"].(map[string]any), 4, 3, 2, 650000, 0, 0, 0, 0, 0)
	// The rates and reasons are theirs; what adverts brought is money.
	cp := cv["profit"].(map[string]any)
	came("without costs", cp["total"].(map[string]any), 4, 3, 2, 3, 1, 1)
	if _, ok := byKey(cp["sources"], "facebook-dec")["ads"]; ok {
		t.Fatal("advert figures for one who may not see money")
	}
	if _, ok := cp["total"].(map[string]any)["ads"]; ok || len(cp["cancel_reasons"].([]any)) != 1 {
		t.Fatalf("without costs: %v", cp)
	}
	chidi.must(403, "PUT", "/v1/desk/commission", map[string]any{"rules": []map[string]any{}})
	chidi.must(403, "GET", "/v1/desk/commission", nil)
	chidi.must(403, "POST", "/v1/desk/sources/facebook-dec/spend", map[string]any{"day": today, "amount_kobo": 100})
	// Removing a source drops its spending with it: not theirs to do either.
	chidi.must(403, "DELETE", "/v1/desk/sources/facebook-dec", nil)
	if len(chidi.must(200, "GET", "/v1/desk/sources", nil)["spend"].([]any)) != 0 {
		t.Fatal("spending shown to one who may not see money")
	}

	// The morning briefing (§10.3), for the day: the owner's whole, the
	// manager's without money, Bisi's own; nothing of the day for a day
	// with nothing. (A Sunday is a weekly report, each figure against an
	// empty week before.)
	id := func(c *client) uuid.UUID {
		return uuid.MustParse(c.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string))
	}
	now := time.Now()
	day := now.In(lagosTZ(t))
	label, mine, was, wasMoney := "*Orders yesterday:* ", "*Yesterday, yours:* ", "", ""
	if day.Weekday() == time.Sunday {
		label, mine, was, wasMoney = "*Orders last week:* ", "*Last week, yours:* ", " (was 0)", " (was ₦0)"
	}
	brief := func(c *client, money bool, d time.Time) []string {
		t.Helper()
		lines, err := w.srv.DeskBriefing(ctx, lang.EN, w.biz, id(c), d, now, money)
		if err != nil {
			t.Fatal(err)
		}
		return lines
	}
	rateWas := ""
	if was != "" {
		rateWas = ", was 0"
	}
	counts := "4 orders" + was + " · 3 confirmed (75%" + rateWas + ") · 2 delivered" + was
	owner := brief(ada, true, day)
	if len(owner) < 2 || !strings.HasPrefix(owner[0], label+counts+" · ₦6,500 sales"+wasMoney+" · ") || !strings.HasPrefix(owner[1], "*Adverts:* ₦1,500 spent") {
		t.Fatalf("the owner's briefing: %q", owner)
	}
	if got := brief(chidi, false, day); len(got) == 0 || got[0] != label+counts || strings.Contains(strings.Join(got, "\n"), "₦") {
		t.Fatalf("the manager's briefing: %q", got)
	}
	if got := brief(bisi, false, day); !slices.Equal(got, []string{mine +
		"4 orders given to you" + was + " · 3 confirmed" + was + " · 2 delivered" + was + " · ₦500 commission" + wasMoney}) {
		t.Fatalf("Bisi's briefing: %q", got)
	}
	if day.Weekday() != time.Wednesday { // three days before is not a Sunday
		for _, line := range brief(ada, true, day.AddDate(0, 0, -3)) {
			if strings.HasPrefix(line, "*Orders yesterday:*") {
				t.Fatalf("a day with nothing: %q", line)
			}
		}
	}

	// And in their chats: the morning's summary at 07:00 tomorrow carries
	// it at its top; Bisi's is hers alone, with the desk's link.
	const adaWA, bisiWA = "+2348020000091", "+2348020000092"
	for _, x := range []struct {
		c      *client
		number string
	}{{ada, adaWA}, {bisi, bisiWA}} {
		x.c.must(202, "POST", "/v1/me/whatsapp", map[string]any{"number": x.number, "password": testPassword})
		x.c.must(200, "POST", "/v1/me/whatsapp/verify", map[string]any{"code": codeRe.FindString(w.graph.Last(t, x.number).Text)})
		w.whatsapp(t, x.number, "hello")
	}
	tomorrow := time.Date(day.Year(), day.Month(), day.Day(), 7, 5, 0, 0, lagosTZ(t)).AddDate(0, 0, 1)
	dg := &moneydigest.Digester{Pool: w.env.DB.App, Channels: []string{"whatsapp"}, PublicURL: "https://taskiem.test", Now: func() time.Time { return tomorrow }}
	for range 2 {
		if _, err := dg.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		if err := w.srv.WhatsAppTick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	morning := func(number, has string) []string {
		var out []string
		for _, m := range w.graph.Sent(number) {
			if strings.Contains(m.Text, has) {
				out = append(out, m.Text)
			}
		}
		return out
	}
	if got := morning(adaWA, counts); len(got) != 1 || !strings.HasPrefix(got[0], "[Ada Stores] "+owner[0]+"\n") {
		t.Fatalf("the owner's morning: %q", got)
	}
	if got := morning(bisiWA, "given to you"); len(got) != 1 || !strings.Contains(got[0], "Your desk: ") || !strings.HasSuffix(got[0], "/desk") || strings.Contains(got[0], "Money page") {
		t.Fatalf("Bisi's morning: %q", got)
	}

	// A source taken away: its spending goes, its orders keep their word.
	spend := ada.must(200, "GET", "/v1/desk/sources", nil)["spend"].([]any)[0].(map[string]any)["id"].(string)
	ada.must(204, "DELETE", "/v1/desk/sources/spend/"+spend, nil)
	ada.must(404, "DELETE", "/v1/desk/sources/spend/"+spend, nil)
	ada.must(204, "DELETE", "/v1/desk/sources/facebook-dec", nil)
	p = ada.must(200, "GET", "/v1/desk/profit?days=7", nil)["profit"].(map[string]any)
	if fb := byKey(p["sources"], "facebook-dec"); fb["adverts_kobo"] != float64(0) || fb["orders"] != float64(3) || fb["name"] != "facebook-dec" {
		t.Fatalf("after the source went: %v", fb)
	}

	// The desk's times, the average order, the extra and the codes
	// (§10.2), with the orders' times set two days back, in Lagos: first
	// call and time to confirm in working hours, a rider's delivery time
	// by the clock.
	lagos := lagosTZ(t)
	y, mo, d := time.Now().In(lagos).AddDate(0, 0, -2).Date()
	at := func(day, h, m int) *time.Time { x := time.Date(y, mo, d+day, h, m, 0, 0, lagos); return &x }
	var cancelled string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT reference FROM desk_orders WHERE tenant_id = $1 AND state = 'cancelled'`, w.biz).Scan(&cancelled); err != nil {
		t.Fatal(err)
	}
	for _, o := range []struct {
		ref                    string
		came, opened, answered *time.Time
		accepted, deliveredAt  *time.Time
		code                   string
	}{
		// Opened in 10 minutes, confirmed in 40; with Musa 90 minutes.
		{paid, at(0, 9, 0), at(0, 9, 10), at(0, 9, 40), at(0, 10, 0), at(0, 11, 30), "SAVE10"},
		// Came at 19:50, never opened, confirmed at 08:30 the next day: 40
		// minutes of the working day.
		{out, at(0, 19, 50), nil, at(1, 8, 30), nil, nil, "SAVE10"},
		// Opened in an hour, cancelled: no time to confirm.
		{cancelled, at(0, 10, 0), at(0, 11, 0), at(0, 11, 30), nil, nil, ""},
		// Opened in 5 minutes, confirmed in 65; with Musa 20 minutes.
		{free, at(0, 12, 0), at(0, 12, 5), at(0, 13, 5), at(0, 13, 0), at(0, 13, 20), ""},
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE desk_orders SET created_at = $3, opened_at = $4, answered_at = $5 WHERE tenant_id = $1 AND reference = $2`,
			w.biz, o.ref, o.came, o.opened, o.answered); err != nil {
			t.Fatal(err)
		}
		if o.accepted != nil {
			if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE deliveries x SET accepted_at = $3, delivered_at = $4 FROM storefront_orders o
				WHERE o.id = x.order_id AND o.tenant_id = $1 AND o.reference = $2 AND x.status = 'delivered'`, w.biz, o.ref, o.accepted, o.deliveredAt); err != nil {
				t.Fatal(err)
			}
		}
		if o.code != "" {
			if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET discount_code = $3, discount_kobo = 65000 WHERE tenant_id = $1 AND reference = $2`, w.biz, o.ref, o.code); err != nil {
				t.Fatal(err)
			}
		}
	}
	// The paid order took the form's extra: a case for ₦1,000.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET basket = basket || '[{"id": "2", "name": "Case", "quantity": 1, "price_kobo": 100000, "line_kobo": 100000, "extra": true}]'::jsonb
		WHERE tenant_id = $1 AND reference = $2`, w.biz, paid); err != nil {
		t.Fatal(err)
	}
	median := func(what string, m any, minutes, of float64) {
		t.Helper()
		got, _ := m.(map[string]any)
		if got["minutes"] != minutes || got["of"] != of {
			t.Fatalf("%s: %v, want %v minutes of %v", what, m, minutes, of)
		}
	}
	p = ada.must(200, "GET", "/v1/desk/profit?days=7", nil)["profit"].(map[string]any)
	total = p["total"].(map[string]any)
	times := total["times"].(map[string]any)
	// First calls 10, 40, 60 and 5 minutes; confirmed in 40, 40 and 65.
	median("first call", times["first_call"], 25, 4)
	median("time to confirm", times["confirm"], 40, 3)
	median("delivery", times["delivery"], 55, 2)
	bisiTimes := byKey(p["people"], bisiID)["times"].(map[string]any)
	median("Bisi's first call", bisiTimes["first_call"], 25, 4)
	median("Bisi's time to confirm", bisiTimes["confirm"], 40, 3)
	median("Musa's delivery time", byKey(p["agents"], rider)["times"].(map[string]any)["delivery"], 55, 2)
	// Sales ₦6,500 over two delivered.
	if total["average_kobo"] != float64(325000) || total["discount_kobo"] != float64(130000) {
		t.Fatalf("average and discounts: %v %v", total["average_kobo"], total["discount_kobo"])
	}
	// One of the four orders for the product took the extra.
	if x, _ := byKey(p["products"], "1")["extra"].(map[string]any); x["took"] != float64(1) || x["of"] != float64(4) || x["share"] != 0.25 || x["added_kobo"] != float64(100000) {
		t.Fatalf("the extra: %v", x)
	}
	// SAVE10: two orders, ₦1,300 off, one of the two confirmed delivered.
	code := byKey(p["codes"], "SAVE10")
	if code["orders"] != float64(2) || code["discount_kobo"] != float64(130000) || code["rates"].(map[string]any)["delivery"] != 0.5 {
		t.Fatalf("the code: %v", code)
	}
	if len(p["codes"].([]any)) != 1 {
		t.Fatalf("codes: %v", p["codes"])
	}
	// A manager who may not see money sees the times and the codes too.
	cp = chidi.must(200, "GET", "/v1/desk/profit?days=7", nil)["profit"].(map[string]any)
	median("first call without costs", cp["total"].(map[string]any)["times"].(map[string]any)["first_call"], 25, 4)
	if len(cp["codes"].([]any)) != 1 {
		t.Fatalf("codes without costs: %v", cp["codes"])
	}
	// A sales person's own figures stay as they were.
	if mine := bisi.must(200, "GET", "/v1/desk/profit/mine?days=7", nil)["mine"].(map[string]any); len(mine) != 4 {
		t.Fatalf("Bisi's own: %v", mine)
	}
}

// TestDeskCodes (e-commerce E6): a business's discount codes; an order
// that used one keeps the code and what came off, and is counted under
// the code's source; a code used up, switched off or past its day is no
// longer offered to the public page, and an order that did not go ahead
// gives its use back.
func TestDeskCodes(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	ctx := context.Background()
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	bisi.must(403, "GET", "/v1/desk/codes", nil)
	ada.must(200, "POST", "/v1/desk/sources", map[string]any{"name": "Tunde"})

	for _, bad := range []map[string]any{
		{"code": "a b", "kind": "percent", "value": 1000},
		{"code": "SAVE10", "kind": "half", "value": 1000},
		{"code": "SAVE10", "kind": "percent", "value": 10001},
		{"code": "SAVE10", "kind": "amount", "value": 0},
		{"code": "SAVE10", "kind": "percent", "value": 1000, "last_day": "soon"},
		{"code": "SAVE10", "kind": "percent", "value": 1000, "max_uses": 0},
		{"code": "SAVE10", "kind": "percent", "value": 1000, "source": "nobody"},
	} {
		ada.must(400, "POST", "/v1/desk/codes", bad)
	}
	made := ada.must(200, "POST", "/v1/desk/codes", map[string]any{"code": " save10 ", "kind": "percent", "value": 1000, "max_uses": 1, "source": "tunde"})["code"].(map[string]any)
	if made["code"] != "SAVE10" || made["active"] != true || made["uses"] != float64(0) || made["max_uses"] != float64(1) || made["source"] != "tunde" {
		t.Fatalf("the code: %v", made)
	}
	usable := func(code string) bool {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM taskiem_public_discount($1, $2)`, w.sf.ID, code).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	if !usable("save10") || usable("NOPE") {
		t.Fatal("what the public page is told")
	}

	// An order that used it: ₦500 off ₦5,000 of goods, the fee untouched.
	w.code, w.off = "SAVE10", 50000
	ref := w.order(t, "on_delivery")
	ord := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any)
	if ord["total_kobo"] != float64(600000) || ord["discount_kobo"] != float64(50000) || ord["discount_code"] != "SAVE10" || ord["source"] != "tunde" {
		t.Fatalf("the order: %v", ord)
	}
	codes := ada.must(200, "GET", "/v1/desk/codes", nil)["codes"].([]any)
	if len(codes) != 1 || codes[0].(map[string]any)["uses"] != float64(1) {
		t.Fatalf("codes: %v", codes)
	}
	// Used up: the page is no longer offered it.
	if usable("SAVE10") {
		t.Fatal("a code used up is still offered")
	}
	// An order that comes with the code after its last use (the page, or
	// the check before the order is taken in, saw one left): the code is
	// asked again as the order is kept, takes nothing off, and the buyer
	// is asked, as for a price that moved.
	late := w.submit(t, "on_delivery")
	lo := ada.must(200, "GET", "/v1/storefront/orders/"+late, nil)["order"].(map[string]any)
	if pc, _ := lo["price_change"].(map[string]any); lo["status"] != "price_changed" || pc == nil || pc["total_kobo"] != float64(650000) || pc["discount_kobo"] != nil {
		t.Fatalf("an order with a code used up: %v", lo)
	}
	// The buyer never answers it.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET status = 'expired' WHERE tenant_id = $1 AND reference = $2`, w.biz, late); err != nil {
		t.Fatal(err)
	}
	w.code, w.off = "", 0
	// The order does not go ahead: its use comes back.
	if _, err := w.orders.Decide(ctx, w.biz, ref, "decline", "The buyer changed their mind", "user:ada"); err != nil {
		t.Fatal(err)
	}
	if !usable("SAVE10") {
		t.Fatal("a cancelled order still uses the code up")
	}
	// Switched off, then past its last day.
	ada.must(200, "POST", "/v1/desk/codes", map[string]any{"code": "SAVE10", "kind": "percent", "value": 1000, "active": false})
	if usable("SAVE10") {
		t.Fatal("a code switched off is still offered")
	}
	ada.must(200, "POST", "/v1/desk/codes", map[string]any{"code": "SAVE10", "kind": "percent", "value": 1000, "last_day": "2020-01-31"})
	if usable("SAVE10") {
		t.Fatal("a code past its last day is still offered")
	}
	ada.must(204, "DELETE", "/v1/desk/codes/SAVE10", nil)
	ada.must(404, "DELETE", "/v1/desk/codes/SAVE10", nil)

	w.srv.PublicHosts = []string{"shops.test"} // the page is published again
	// More on the form: its extra and whether it takes codes are set from
	// the desk, the form's other settings left as they are. A commitment
	// needs buyers who may pay at the door.
	ada.must(400, "PUT", "/v1/desk/forms/more", map[string]any{"action_id": nil, "commitment_kobo": 100000})
	ada.must(400, "PUT", "/v1/desk/forms/more", map[string]any{"action_id": nil, "extra": map[string]any{"item": "1", "price_kobo": 5}})
	ada.must(409, "PUT", "/v1/desk/forms/more", map[string]any{"action_id": uuid.NewString(), "codes": true})
	bisi.must(403, "PUT", "/v1/desk/forms/more", map[string]any{"action_id": nil, "codes": true})
	// An extra shows under packages: the form gets them.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_actions SET form = '{"type":"object","properties":{"pack":{"type":"object","x-form":{"widget":"packages","list":"products","item":"1","packages":[{"qty":1,"price_kobo":500000}]}}}}' WHERE tenant_id = $1 AND kind = 'order' AND builtin`, w.biz); err != nil {
		t.Fatal(err)
	}
	more := ada.must(200, "PUT", "/v1/desk/forms/more", map[string]any{"action_id": nil, "codes": true,
		"extra": map[string]any{"item": "1", "price_kobo": 300000, "label": "Add one more"}})["forms"].([]any)[0].(map[string]any)
	if more["codes"] != true || more["extra"].(map[string]any)["price_kobo"] != float64(300000) || more["commitment_kobo"] != float64(0) {
		t.Fatalf("more on the form: %v", more)
	}
	if got := ada.must(200, "GET", "/v1/desk/forms", nil)["forms"].([]any)[0].(map[string]any); got["codes"] != true || got["label"] != more["label"] {
		t.Fatalf("the form after: %v", got)
	}
	cleared := ada.must(200, "PUT", "/v1/desk/forms/more", map[string]any{"action_id": nil})["forms"].([]any)[0].(map[string]any)
	if cleared["codes"] != false || cleared["extra"] != nil {
		t.Fatalf("cleared: %v", cleared)
	}
	// The order keeps what came off.
	if ord := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any); ord["discount_kobo"] != float64(50000) {
		t.Fatalf("after the code went: %v", ord)
	}
}

// TestOrderCommitment (e-commerce E6): a form that asks a commitment of
// buyers who pay on delivery. The order waits for it, goes ahead once it
// is paid, still unpaid; the rider takes the rest at the door, and owes
// that and no more.
func TestOrderCommitment(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	ctx := context.Background()
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_actions SET options = options || '{"pay_on_delivery": true, "commitment_kobo": 100000}'::jsonb
		WHERE tenant_id = $1 AND kind = 'order' AND builtin`, w.biz); err != nil {
		t.Fatal(err)
	}
	const musa = "+2348031110001"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	rider := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
	order := func(ref string) map[string]any {
		t.Helper()
		return ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any)
	}
	mlog := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	n := 0
	pay := func(ref string, kobo int64) {
		t.Helper()
		n++
		entry, _, err := mlog.Record(ctx, w.biz, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "bank/main", Reference: fmt.Sprintf("TRF-%d", n),
			AmountKobo: &kobo, Source: "entered", Description: "Transfer from BOLA ADE", EnteredBy: "test"})
		if err != nil {
			t.Fatal(err)
		}
		var c storefront.Counted
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) (err error) {
			c, err = w.orders.CountPayment(ctx, tx, w.biz, ref, storefront.PaymentIn{EntryID: &entry, AmountKobo: kobo, How: "manual", By: "user:ada", Reasons: []string{"seen in the bank"}})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if err := w.orders.Paid(ctx, w.biz, c); err != nil {
			t.Fatal(err)
		}
		w.env.Drain(t)
	}

	// Ordered to pay on delivery: it waits for ₦1,000 of its ₦6,500, and
	// the payment page is made for that part.
	page := &commitPay{}
	w.orders.Payments = page
	ref := w.submit(t, "on_delivery")
	w.env.Drain(t)
	if len(page.asked) != 1 || page.asked[0] != 100000 {
		t.Fatalf("what the payment page charges: %v", page.asked)
	}
	if o := order(ref); o["status"] != "awaiting_payment" || o["payment"] != "on_delivery" || o["commitment_kobo"] != float64(100000) || o["run_id"] != nil {
		t.Fatalf("waiting for its commitment: %v", o)
	}
	// Part of it: still waiting.
	pay(ref, 40000)
	if o := order(ref); o["status"] != "awaiting_payment" || o["paid_kobo"] != float64(40000) {
		t.Fatalf("part of the commitment: %v", o)
	}
	// The rest of it: the order goes ahead, not yet paid.
	pay(ref, 60000)
	o := order(ref)
	if o["status"] != "received" || o["paid_at"] != nil || o["paid_kobo"] != float64(100000) || o["run_id"] == nil {
		t.Fatalf("committed: %v", o)
	}
	if _, err := w.orders.Decide(ctx, w.biz, ref, "accept", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	offered := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{})
	id := uuid.MustParse(offered["delivery"].(map[string]any)["id"].(string))
	for _, a := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Cash} {
		if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, a); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
	}
	// The rider took the rest, ₦5,500, and owes that.
	if o := order(ref); o["paid_at"] == nil || o["paid_kobo"] != float64(650000) {
		t.Fatalf("paid at the door: %v", o)
	}
	owes := float64(-1)
	for _, a := range ada.must(200, "GET", "/v1/desk/agents", nil)["agents"].([]any) {
		if x := a.(map[string]any); x["id"] == rider {
			owes = x["owed_kobo"].(float64)
		}
	}
	if owes != 550000 {
		t.Fatalf("what the rider owes: %v", owes)
	}

	// An order not paid at the door asks no commitment.
	if o := order(w.submit(t, "none")); o["status"] != "received" || o["commitment_kobo"] != nil {
		t.Fatalf("not paid at the door: %v", o)
	}
}

// commitPay is a payment provider that keeps what each page was made for.
type commitPay struct{ asked []int64 }

func (p *commitPay) Create(_ context.Context, _ uuid.UUID, _ string, r storefront.PaymentRequest) (string, string, error) {
	p.asked = append(p.asked, r.AmountKobo)
	return "https://pay.test/page", "pay-" + strconv.Itoa(len(p.asked)), nil
}
func (p *commitPay) Verify(context.Context, uuid.UUID, string, string) (string, int64, error) {
	return "pending", 0, nil
}
func (p *commitPay) Refund(context.Context, uuid.UUID, string, string, string) (string, error) {
	return "pending", nil
}
func (p *commitPay) RefundPart(context.Context, uuid.UUID, string, string, int64, string) (string, error) {
	return "refunded", nil
}

// TestOrdersFromOutside (e-commerce E6): a WooCommerce order sent to a
// business's webhook reaches its desk, once however often it is sent, and
// only with the webhook's signature; a file of orders is brought in, the
// rows that cannot be read said.
func TestOrdersFromOutside(t *testing.T) {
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
	verifyPhone(t, w.world, ada, "phone", "business")
	// Off, there is nothing to give a webhook to.
	ada.must(404, "POST", "/v1/desk/inbound", map[string]any{"name": "My shop", "kind": "woocommerce"})
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	ada.must(200, "POST", "/v1/desk/forms", map[string]any{"replace": true})
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	bisi.must(403, "GET", "/v1/desk/inbound", nil)
	ada.must(400, "POST", "/v1/desk/inbound", map[string]any{"name": "My shop", "kind": "shopify"})
	ada.must(409, "POST", "/v1/desk/inbound", map[string]any{"name": "My shop", "kind": "woocommerce", "action_id": uuid.NewString()})
	made := ada.must(201, "POST", "/v1/desk/inbound", map[string]any{"name": "My shop", "kind": "woocommerce"})
	hook, secret := made["hook"].(map[string]any), made["secret"].(string)
	if !strings.HasPrefix(secret, "tsk_in_") || !strings.Contains(hook["url"].(string), "/v1/in/orders/"+hook["id"].(string)) {
		t.Fatalf("the webhook: %v", made)
	}
	// The list never shows a secret.
	if list := fmt.Sprint(ada.must(200, "GET", "/v1/desk/inbound", nil)); strings.Contains(list, secret) || !strings.Contains(list, "My shop") {
		t.Fatalf("the list: %s", list)
	}
	send := func(path string, body []byte, hdr ...string) (int, map[string]any) {
		t.Helper()
		req, _ := http.NewRequest("POST", w.base+path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	wooSign := func(body []byte, secret string) string {
		m := hmac.New(sha256.New, []byte(secret))
		m.Write(body)
		return base64.StdEncoding.EncodeToString(m.Sum(nil))
	}
	path := "/v1/in/orders/" + hook["id"].(string)
	woo := func(id int, status string) []byte {
		return []byte(fmt.Sprintf(`{"id": %d, "number": "%d", "status": %q, "currency": "NGN", "total": "46500.00", "shipping_total": "1500.00",
			"payment_method": "cod", "date_paid": null, "customer_note": "Call before you come",
			"billing": {"first_name": "Bola", "last_name": "Ade", "phone": "0803 123 4567", "email": "bola@example.com", "address_1": "12 Admiralty Way", "city": "Lekki", "state": "LA"},
			"shipping": {"first_name": "", "last_name": "", "address_1": "", "city": "", "state": ""},
			"line_items": [{"name": "Smart Ear Cleaner", "quantity": 2, "total": "45000.00", "sku": "EAR-1", "product_id": 77}]}`, id, id, status))
	}
	body := woo(1001, "processing")
	// No signature, a wrong one, and an address that is nobody's.
	if st, _ := send(path, body); st != 401 {
		t.Fatalf("no signature: %d", st)
	}
	if st, _ := send(path, body, "X-WC-Webhook-Signature", wooSign(body, "tsk_in_wrong")); st != 401 {
		t.Fatalf("a wrong signature: %d", st)
	}
	if st, _ := send("/v1/in/orders/"+uuid.NewString(), body, "X-WC-Webhook-Signature", wooSign(body, secret)); st != 404 {
		t.Fatalf("nobody's address: %d", st)
	}
	// WooCommerce's check of a new webhook's address.
	if st, out := send(path, []byte("webhook_id=7"), "Content-Type", "application/x-www-form-urlencoded"); st != 200 || out["taken"] != false {
		t.Fatalf("the check: %d %v", st, out)
	}
	// An order still waiting for its online payment is left.
	pending := woo(1000, "pending")
	if st, out := send(path, pending, "X-WC-Webhook-Signature", wooSign(pending, secret)); st != 200 || out["taken"] != false {
		t.Fatalf("a pending order: %d %v", st, out)
	}
	// Signed: the order, once, on the desk with Bisi.
	st, out := send(path, body, "X-WC-Webhook-Signature", wooSign(body, secret))
	if st != 200 || out["taken"] != true || out["new"] != true {
		t.Fatalf("the order: %d %v", st, out)
	}
	ref := out["reference"].(string)
	w.env.Drain(t)
	if st, again := send(path, body, "X-WC-Webhook-Signature", wooSign(body, secret)); st != 200 || again["new"] != false || again["reference"] != ref {
		t.Fatalf("sent again: %d %v", st, again)
	}
	ord := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any)
	line := ord["basket"].([]any)[0].(map[string]any)
	if ord["total_kobo"] != float64(4650000) || ord["payment"] != "on_delivery" || ord["zone"] != "Lekki" || ord["source"] != "woocommerce" || ord["delivery_kobo"] != float64(150000) ||
		line["name"] != "Smart Ear Cleaner" || line["quantity"] != float64(2) || line["line_kobo"] != float64(4500000) {
		t.Fatalf("the order as kept: %v", ord)
	}
	mine := bisi.must(200, "GET", "/v1/desk/orders", nil)["orders"].([]any)
	if len(mine) != 1 || mine[0].(map[string]any)["reference"] != ref {
		t.Fatalf("on the desk: %v", mine)
	}
	if got := bisi.must(200, "GET", "/v1/desk/orders/"+ref, nil); got["buyer"].(map[string]any)["phone"] != "+2348031234567" {
		t.Fatalf("the buyer: %v", got["buyer"])
	}
	if hooks := ada.must(200, "GET", "/v1/desk/inbound", nil)["hooks"].([]any); hooks[0].(map[string]any)["orders"] != float64(1) || hooks[0].(map[string]any)["last_at"] == nil {
		t.Fatalf("the webhook after: %v", hooks)
	}

	// An order still pending is left; sent again once it is paid (Order
	// updated), it is taken. The shop's own total stands: its tax is a line.
	later := woo(1002, "processing")
	later = bytes.Replace(later, []byte(`"total": "46500.00"`), []byte(`"total": "49875.00"`), 1)
	if st, out := send(path, bytes.Replace(later, []byte(`"processing"`), []byte(`"pending"`), 1), "X-WC-Webhook-Signature",
		wooSign(bytes.Replace(later, []byte(`"processing"`), []byte(`"pending"`), 1), secret)); st != 200 || out["taken"] != false {
		t.Fatalf("pending first: %d %v", st, out)
	}
	st, out = send(path, later, "X-WC-Webhook-Signature", wooSign(later, secret))
	if st != 200 || out["new"] != true {
		t.Fatalf("paid later: %d %v", st, out)
	}
	taxed := ada.must(200, "GET", "/v1/storefront/orders/"+out["reference"].(string), nil)["order"].(map[string]any)
	if lines := taxed["basket"].([]any); taxed["total_kobo"] != float64(4987500) || len(lines) != 2 || lines[1].(map[string]any)["line_kobo"] != float64(337500) {
		t.Fatalf("the shop's total with its tax: %v", taxed)
	}
	// An order the desk cannot take is answered, not failed.
	foreign := bytes.Replace(woo(1003, "processing"), []byte("0803 123 4567"), []byte("+44 20 7946 0958"), 1)
	if st, out := send(path, foreign, "X-WC-Webhook-Signature", wooSign(foreign, secret)); st != 200 || out["taken"] != false || !strings.Contains(fmt.Sprint(out["why"]), "phone") {
		t.Fatalf("a number that is not Nigerian: %d %v", st, out)
	}
	// A completed order seen for the first time (an old order edited) is
	// done, not one to call; completed, one taken before is answered.
	done := woo(900, "completed")
	if st, out := send(path, done, "X-WC-Webhook-Signature", wooSign(done, secret)); st != 200 || out["taken"] != false {
		t.Fatalf("an old completed order: %d %v", st, out)
	}
	done = woo(1001, "completed")
	if st, out := send(path, done, "X-WC-Webhook-Signature", wooSign(done, secret)); st != 200 || out["taken"] != true || out["new"] != false || out["reference"] != ref {
		t.Fatalf("a taken order completed: %d %v", st, out)
	}
	// Another shop's webhook: its own order 1001 is an order of its own.
	shop2 := ada.must(201, "POST", "/v1/desk/inbound", map[string]any{"name": "My other shop", "kind": "woocommerce"})
	path2, secret2 := "/v1/in/orders/"+shop2["hook"].(map[string]any)["id"].(string), shop2["secret"].(string)
	st, out = send(path2, body, "X-WC-Webhook-Signature", wooSign(body, secret2))
	if st != 200 || out["taken"] != true || out["new"] != true || out["reference"] == ref {
		t.Fatalf("the other shop's order 1001: %d %v", st, out)
	}
	if st, again := send(path2, body, "X-WC-Webhook-Signature", wooSign(body, secret2)); st != 200 || again["new"] != false || again["reference"] != out["reference"] {
		t.Fatalf("the other shop's order sent again: %d %v", st, again)
	}
	w.env.Drain(t)

	// The plain shape, signed with sha256=<hex>.
	plain := ada.must(201, "POST", "/v1/desk/inbound", map[string]any{"name": "My sheet", "kind": "plain"})
	pbody := []byte(`{"ref": "S-9", "name": "Chidi Obi", "phone": "08039990000", "address": "4 Akoka Road", "area": "Yaba", "paid": true,
		"delivery_kobo": 100000, "lines": [{"name": "Ear cleaner", "quantity": 1, "price_kobo": 2500000}]}`)
	m := hmac.New(sha256.New, []byte(plain["secret"].(string)))
	m.Write(pbody)
	ppath := "/v1/in/orders/" + plain["hook"].(map[string]any)["id"].(string)
	st, out = send(ppath, pbody, "X-Taskiem-Signature", "sha256="+hex.EncodeToString(m.Sum(nil)))
	if st != 200 || out["new"] != true {
		t.Fatalf("the plain shape: %d %v", st, out)
	}
	if o := ada.must(200, "GET", "/v1/storefront/orders/"+out["reference"].(string), nil)["order"].(map[string]any); o["payment"] != "none" || o["paid_at"] == nil || o["total_kobo"] != float64(2600000) {
		t.Fatalf("paid outside: %v", o)
	}
	// An order with no phone is refused, in words.
	bad := []byte(`{"ref": "S-10", "name": "No Phone", "phone": "", "lines": [{"name": "Ear cleaner", "quantity": 1, "price_kobo": 2500000}]}`)
	m = hmac.New(sha256.New, []byte(plain["secret"].(string)))
	m.Write(bad)
	if st, out := send(ppath, bad, "X-Taskiem-Signature", "sha256="+hex.EncodeToString(m.Sum(nil))); st != 400 || !strings.Contains(fmt.Sprint(out["error"]), "phone") {
		t.Fatalf("no phone: %d %v", st, out)
	}

	// A file: two good rows, one that cannot be read; again, nothing twice.
	file := "Name,Phone,Address,Area,Item,Quantity,Price,Delivery,Paid,Ref\n" +
		"Ngozi Eze,0805 111 2222,7 Allen Avenue,Ikeja,Ear cleaner,2,\"22,500\",1500,no,F-1\n" +
		"Tunde Ojo,08052223333,9 Bode Thomas,Surulere,Ear cleaner,1,25000,,yes,\n" +
		"Bad Row,not a phone,1 Nowhere,Yaba,Ear cleaner,1,25000,,,F-3\n"
	st, got := ada.rawPost(t, "/v1/desk/orders/import", "text/csv", []byte(file))
	if st != 200 || got["imported"] != float64(2) || got["already"] != float64(0) || len(got["problems"].([]any)) != 1 ||
		got["problems"].([]any)[0].(map[string]any)["row"] != float64(4) {
		t.Fatalf("the file: %d %v", st, got)
	}
	w.env.Drain(t)
	if st, got := ada.rawPost(t, "/v1/desk/orders/import", "text/csv", []byte(file)); st != 200 || got["imported"] != float64(0) || got["already"] != float64(2) {
		t.Fatalf("the file again: %d %v", st, got)
	}
	if st, _ := ada.rawPost(t, "/v1/desk/orders/import", "text/csv", []byte("Name,Phone\nA,B\n")); st != 400 {
		t.Fatalf("a file without its columns: %d", st)
	}
	if n := len(bisi.must(200, "GET", "/v1/desk/orders", nil)["orders"].([]any)); n != 6 {
		t.Fatalf("%d orders on the desk, want 6", n)
	}
	var fromFile int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM storefront_orders WHERE tenant_id = $1 AND outside_source = 'file' AND total_kobo IN (4650000, 2500000)`, w.biz).Scan(&fromFile); err != nil || fromFile != 2 {
		t.Fatalf("orders from the file: %d %v", fromFile, err)
	}

	// Removed, the address takes nothing.
	ada.must(204, "DELETE", "/v1/desk/inbound/"+hook["id"].(string), nil)
	if st, _ := send(path, body, "X-WC-Webhook-Signature", wooSign(body, secret)); st != 404 {
		t.Fatalf("a removed webhook: %d", st)
	}
}

// TestAgentsCash (ecommerce §10.2): the cash with each rider by how long
// they have held it, what came back today, the owner told in the app and
// in chat once when a rider's oldest cash passes the limit, and the limit
// set only by one who manages the desk.
func TestAgentsCash(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	ctx := context.Background()
	verifyPhone(t, w.world, ada, "phone", "business")
	ada.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	w.bindWA(t, ada, "+2348039990001")
	const musa = "+2348031110001"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	rider := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
	deliver := func() string {
		t.Helper()
		ref := w.order(t, "on_delivery")
		offered := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{})
		id := uuid.MustParse(offered["delivery"].(map[string]any)["id"].(string))
		for _, a := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Cash} {
			if _, err := w.srv.Dispatch.Press(ctx, w.biz, id, a); err != nil {
				t.Fatalf("%s: %v", a, err)
			}
		}
		return ref
	}
	cash := func() map[string]any {
		t.Helper()
		return ada.must(200, "GET", "/v1/desk/agents", nil)["cash"].(map[string]any)
	}
	if c := cash(); c["late_days"] != float64(2) || len(c["riders"].([]any)) != 0 || c["in_today_kobo"] != float64(0) {
		t.Fatalf("no cash yet: %v", c)
	}
	// Two orders' cash: one taken now, one 50 hours ago.
	deliver()
	old := deliver()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE rider_remittances m SET created_at = now() - interval '50 hours' FROM deliveries x JOIN storefront_orders o ON o.id = x.order_id
		WHERE m.delivery_id = x.id AND o.reference = $1`, old); err != nil {
		t.Fatal(err)
	}
	c := cash()
	r := c["riders"].([]any)[0].(map[string]any)
	if r["rider_id"] != rider || r["under_day_kobo"] != float64(650000) || r["days_kobo"] != float64(650000) || r["over_days_kobo"] != float64(0) || r["late"] != true {
		t.Fatalf("Musa's cash: %v", r)
	}

	// The sweep tells Ada once, in the app and in her chat.
	for range 2 {
		if err := w.srv.Dispatch.Sweep(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var alertsN, chats int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.late_cash'`, w.biz).Scan(&alertsN); err != nil || alertsN != 1 {
		t.Fatalf("told %d times: %v", alertsN, err)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM whatsapp_outbox WHERE tenant_id = $1 AND kind = 'alert'`, w.biz).Scan(&chats); err != nil || chats != 1 {
		t.Fatalf("%d chat messages: %v", chats, err)
	}
	found := false
	for _, n := range notifications(t, ada) {
		if n["title"] == "Musa Bello has held ₦13,000 of your cash for 2 days" && n["link"] == "/desk/agents" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no notice for Ada: %v", notifications(t, ada))
	}

	// Cash handed in today counts in what came back today.
	ada.must(200, "POST", "/v1/desk/agents/"+rider+"/remit", map[string]any{"amount_kobo": 300000, "how": "cash"}, "Idempotency-Key", "cash-1")
	if c := cash(); c["in_today_kobo"] != float64(300000) {
		t.Fatalf("in today: %v", c)
	}

	// The limit: a desk manager's to set; a sales person may not.
	bisi := addMember(t, w.world, ada, "bisi", "sales")
	bisi.must(403, "PUT", "/v1/desk/agents/late-cash", map[string]any{"days": 3})
	bisi.must(403, "GET", "/v1/desk/agents", nil)
	ada.must(400, "PUT", "/v1/desk/agents/late-cash", map[string]any{})
	ada.must(400, "PUT", "/v1/desk/agents/late-cash", map[string]any{"days": 0})
	ada.must(400, "PUT", "/v1/desk/agents/late-cash", map[string]any{"days": 31})
	ada.must(201, "PUT", "/v1/roles/desk_lead", map[string]any{"permissions": []string{"desk.work", "desk.manage"}})
	chidi := addMember(t, w.world, ada, "chidi", "desk_lead")
	if got := chidi.must(200, "PUT", "/v1/desk/agents/late-cash", map[string]any{"days": 3}); got["late_days"] != float64(3) {
		t.Fatalf("set: %v", got)
	}
	if c := cash(); c["late_days"] != float64(3) || c["riders"].([]any)[0].(map[string]any)["late"] != false {
		t.Fatalf("a limit of 3 days: %v", c)
	}
}
