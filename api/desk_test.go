package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	deskconn "github.com/israel-duff/taskiem/connectors/desk"
	ridersconn "github.com/israel-duff/taskiem/connectors/riders"
	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/desk"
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
