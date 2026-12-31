package api_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	deskconn "github.com/israel-duff/taskiem/connectors/desk"
	ridersconn "github.com/israel-duff/taskiem/connectors/riders"
	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/phoneindex"
)

// deskWorld is a shop with the desk on, its form's workflow set up, and
// Bisi in sales.
func deskWorld(t *testing.T) (*dispatchWorld, *client, *client) {
	t.Helper()
	w, ada := newDispatchWorld(t, "Ada Stores")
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
	return w, ada, addMember(t, w.world, ada, "bisi", "sales")
}

func (w *dispatchWorld) deskRider(t *testing.T, ada *client, name, phone string) string {
	t.Helper()
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, phone, loc.Query().Get("text"))
	return ada.must(201, "POST", "/v1/riders", map[string]any{"name": name, "phone": phone, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
}

// notified is how many people have a notice in the bell of this group.
func (w *dispatchWorld) notified(t *testing.T, group string) (n int) {
	t.Helper()
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND group_key LIKE $2`, w.biz, group).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// An order taken from a WooCommerce shop goes on as the shop's does: paid
// there later, nothing is due at the door; cancelled there, or one the
// desk cannot take, the managers are told and nothing is lost quietly.
func TestDeskWooAfterwards(t *testing.T) {
	w, ada, bisi := deskWorld(t)
	made := ada.must(201, "POST", "/v1/desk/inbound", map[string]any{"name": "My shop", "kind": "woocommerce"})
	path, secret := "/v1/in/orders/"+made["hook"].(map[string]any)["id"].(string), made["secret"].(string)
	send := func(id int, status, paid, phone string) map[string]any {
		t.Helper()
		body := []byte(fmt.Sprintf(`{"id": %d, "number": "SHOP-%d", "status": %q, "currency": "NGN", "total": "25000.00", "shipping_total": "0",
			"date_paid": %s, "customer_note": "Call before you come",
			"billing": {"first_name": "Bola", "last_name": "Ade", "phone": %q, "address_1": "12 Admiralty Way", "city": "Lekki"},
			"line_items": [{"name": "Smart Ear Cleaner", "quantity": 1, "total": "25000.00"}]}`, id, id, status, paid, phone))
		m := hmac.New(sha256.New, []byte(secret))
		m.Write(body)
		req, _ := http.NewRequest("POST", w.base+path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-WC-Webhook-Signature", base64.StdEncoding.EncodeToString(m.Sum(nil)))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != 200 {
			t.Fatalf("%d %s: %d %v", id, status, res.StatusCode, out)
		}
		return out
	}
	ref := send(1, "processing", "null", "0803 123 4567")["reference"].(string)
	w.env.Drain(t)
	// The desk shows what the buyer wrote, and that they pay at the door.
	got := bisi.must(200, "GET", "/v1/desk/orders/"+ref, nil)
	if got["buyer"].(map[string]any)["message"] != "Call before you come" || got["order"].(map[string]any)["paid"] != false {
		t.Fatalf("on the desk: %v", got)
	}
	if out := send(1, "processing", `"2026-12-01T10:00:00"`, "0803 123 4567"); out["reference"] != ref || out["new"] != false {
		t.Fatalf("paid in the shop: %v", out)
	}
	o := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any)
	if o["paid_at"] == nil || o["payment"] != "none" {
		t.Fatalf("the order after it was paid: %v", o)
	}
	if e := bisi.must(200, "GET", "/v1/desk/orders/"+ref, nil)["order"].(map[string]any); e["paid"] != true {
		t.Fatalf("the desk after it was paid: %v", e)
	}
	// Cancelled there: not cancelled here by itself, and told once however
	// often the shop says it.
	for range 2 {
		send(1, "cancelled", "null", "0803 123 4567")
	}
	if n := w.notified(t, "inbound-gone:"+ref); n != 1 {
		t.Fatalf("%d told that it was cancelled in the shop", n)
	}
	// One never taken, cancelled, is nobody's news; a number the desk
	// cannot call is.
	if out := send(2, "cancelled", "null", "0803 123 4567"); out["taken"] != false {
		t.Fatalf("a cancelled order never taken: %v", out)
	}
	if n := w.notified(t, "inbound-%"); n != 1 {
		t.Fatalf("%d told in all", n)
	}
	send(3, "processing", "null", "+44 20 7946 0958")
	if n := w.notified(t, "inbound-refused:%"); n != 1 {
		t.Fatalf("%d told of an order that did not come in", n)
	}
}

// A file of orders as people's sheets write them: several items of one
// order on rows of their own, semicolons, a phone without its first 0,
// and a ref used again for another buyer.
func TestDeskFileAsPeopleWriteIt(t *testing.T) {
	w, ada, _ := deskWorld(t)
	file := "\xef\xbb\xbfName;Phone;Address;Area;Item;Quantity;Price;Delivery;Paid;Ref\n" +
		"Ngozi Eze;8051112222;7 Allen Avenue;Ikeja;Ear cleaner;2;22500;1500;no;1\n" +
		"Ngozi Eze;8051112222;7 Allen Avenue;Ikeja;Phone case;1;5000;1500;no;1\n" +
		"Tunde Ojo;08052223333;9 Bode Thomas;Surulere;Ear cleaner;1;25000;;yes;1\n" +
		"Bad Half;08053334444;1 Marina;Yaba;Ear cleaner;1;25000;;;2\n" +
		"Bad Half;08053334444;1 Marina;Yaba;Ear cleaner;none;25000;;;2\n"
	st, got := ada.rawPost(t, "/v1/desk/orders/import", "text/csv", []byte(file))
	if st != 200 || got["imported"] != float64(2) || len(got["problems"].([]any)) != 2 {
		t.Fatalf("the file: %d %v", st, got)
	}
	var totals string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT string_agg(total_kobo || ':' || jsonb_array_length(basket) || ':' || payment, ' ' ORDER BY total_kobo) FROM storefront_orders WHERE tenant_id = $1 AND outside_source = 'file'`, w.biz).Scan(&totals); err != nil {
		t.Fatal(err)
	}
	if totals != "2500000:1:none 5150000:2:on_delivery" {
		t.Fatalf("the orders: %s", totals)
	}
	if st, got := ada.rawPost(t, "/v1/desk/orders/import", "text/csv", []byte(file)); st != 200 || got["imported"] != float64(0) || got["already"] != float64(2) {
		t.Fatalf("the file again: %d %v", st, got)
	}
	if st, got := ada.rawPost(t, "/v1/desk/orders/import", "text/csv", []byte(strings.Replace(file, "Eze;8051112222;7 Allen Avenue;Ikeja;Ear cleaner;2;22500;1500;no", "Eze;8051112222;7 Allen Avenue;Ikeja;Ear cleaner;2;22500;1500;yes", 1))); st != 200 || got["already"] != float64(2) {
		t.Fatalf("the file, paid since: %d %v", st, got)
	}
	var due int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM storefront_orders WHERE tenant_id = $1 AND paid_at IS NULL`, w.biz).Scan(&due); err != nil || due != 0 {
		t.Fatalf("%d not paid after the file said so: %v", due, err)
	}
}

// Orders nobody can call: with nobody in sales at work, and held for a
// blocked number, the managers are told once; an order a manager gives by
// hand goes out though its number is blocked.
func TestDeskManagersAreTold(t *testing.T) {
	w, ada, bisi := deskWorld(t)
	ctx := context.Background()
	w.phone = "+2348031112222"
	ada.must(200, "POST", "/v1/desk/blocked", map[string]any{"phone": "0803 111 2222"})
	ref := w.submit(t, "none")
	w.env.Drain(t)
	for range 2 {
		if err := w.srv.DeskTick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if n := w.notified(t, "%"+ref+"%"); n != 1 {
		t.Fatalf("%d told of a held order", n)
	}
	id := bisi.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	ada.must(200, "POST", "/v1/desk/orders/"+ref+"/give", map[string]any{"to": id})
	if e := bisi.must(200, "GET", "/v1/desk/orders/"+ref, nil)["order"].(map[string]any); e["holder_id"] != id || e["released"] != true {
		t.Fatalf("given by hand: %v", e)
	}
	bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
}

// A rider with two orders at the same step who types a word is asked
// which, never taken at the first; the word with the order's number is
// that one.
func TestRiderIsAskedWhich(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	const musa = "+2348031110001"
	w.deskRider(t, ada, "Musa Bello", musa)
	var refs []string
	var ids []uuid.UUID
	for range 2 {
		ref := w.order(t, "none")
		ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{})
		ds := ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any)
		id := uuid.MustParse(ds[0].(map[string]any)["id"].(string))
		if _, err := w.srv.Dispatch.Press(context.Background(), w.biz, id, dispatch.Accept); err != nil {
			t.Fatal(err)
		}
		refs, ids = append(refs, ref), append(ids, id)
	}
	status := func(i int) (s string) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT status FROM deliveries WHERE id = $1`, ids[i]).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	w.whatsapp(t, musa, "picked up")
	if status(0) != "accepted" || status(1) != "accepted" {
		t.Fatalf("one was taken without asking: %s %s", status(0), status(1))
	}
	if m := w.graph.Last(t, musa); !strings.Contains(m.Text, refs[0]) || !strings.Contains(m.Text, refs[1]) || len(m.Buttons) != 2 {
		t.Fatalf("asked which: %+v", m)
	}
	w.whatsapp(t, musa, "picked up "+refs[1])
	if status(0) != "accepted" || status(1) != "picked_up" {
		t.Fatalf("the one named: %s %s", status(0), status(1))
	}
	// One left at that step: the word alone is it.
	w.whatsapp(t, musa, "picked up")
	if status(0) != "picked_up" {
		t.Fatalf("the only one left: %s", status(0))
	}
}

// The rider's business takes the cash, or says why it could not deliver,
// from its own order, and the shop is told; and a fee the rider's cash
// covers says that nothing went to their bank.
func TestLinkedRiderCashAndCouldNot(t *testing.T) {
	w, ada, bisi := deskWorld(t)
	musaBiz := w.tenant(t, "Musa Rides", "musa@rides.test")
	musaBiz.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	ada.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, musaBiz), "role": "supplier"})
	link := musaBiz.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	musaBiz.must(200, "POST", "/v1/links/"+link+"/accept", nil)
	w.srv.WaitBackground()
	rid := w.deskRider(t, ada, "Musa Bello", "+2348031110021")
	ada.must(200, "PATCH", "/v1/riders/"+rid, map[string]any{"link_id": link})
	out := func(payment string) (ref, oid string) {
		t.Helper()
		ref = w.submit(t, payment)
		w.env.Drain(t)
		bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/answer", map[string]any{"answer": "confirmed"})
		w.env.Drain(t)
		for _, x := range musaBiz.must(200, "GET", "/v1/trade-orders", nil)["orders"].([]any) {
			if o := x.(map[string]any); o["reference"] == ref {
				oid = o["id"].(string)
			}
		}
		if oid == "" {
			t.Fatalf("%s did not reach the rider's business", ref)
		}
		for _, s := range []string{"accept", "picked_up", "arrived"} {
			musaBiz.must(200, "POST", "/v1/trade-orders/"+oid+"/"+s, nil)
		}
		return ref, oid
	}
	ref, oid := out("on_delivery")
	if got := musaBiz.must(200, "POST", "/v1/trade-orders/"+oid+"/cash", nil)["order"].(map[string]any); got["status"] != "delivered" {
		t.Fatalf("cash received: %v", got["status"])
	}
	if o := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any); o["status"] != "completed" {
		t.Fatalf("the shop's order: %v", o["status"])
	}
	ds := ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any)
	if x := ds[0].(map[string]any); x["paid_how"] != "cash" {
		t.Fatalf("the delivery: %v", x)
	}
	// Musa owes ₦6,500 and earned ₦1,000: the fee comes off it.
	if c := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/confirm", map[string]any{}); c["net_kobo"] != float64(0) || c["delivery"].(map[string]any)["fee_paid"] != "owed" {
		t.Fatalf("confirmed: %v", c)
	}

	ref, oid = out("on_delivery")
	musaBiz.must(400, "POST", "/v1/trade-orders/"+oid+"/could_not", map[string]any{"reason": "because"})
	musaBiz.must(200, "POST", "/v1/trade-orders/"+oid+"/could_not", map[string]any{"reason": "no_money"})
	if e := bisi.must(200, "GET", "/v1/desk/orders/"+ref, nil)["order"].(map[string]any); e["delivery"] != "failed" || e["delivery_reason"] != "no_money" {
		t.Fatalf("back with its sales person: %v", e)
	}
	if got := musaBiz.must(200, "GET", "/v1/trade-orders/"+oid, nil)["order"].(map[string]any); got["status"] == "arrived" {
		t.Fatalf("the rider's order after: %v", got["status"])
	}
	// The only rider there is may be asked to try it again.
	bisi.must(200, "POST", "/v1/desk/orders/"+ref+"/delivery", map[string]any{"action": "try_again"})
	ds = ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any)
	if len(ds) != 2 {
		t.Fatalf("offered again: %v", ds)
	}
}

// An area the business no longer delivers to goes from a rider who had
// it, and does not stop their other details being saved.
func TestRiderKeepsKnownAreas(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	r := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Bayo", "phone": "08031234567", "zones": []string{"Lekki"}})
	id := r["rider"].(map[string]any)["id"].(string)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE riders SET zones = '{Lekki,Ajah}' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	got := ada.must(200, "PATCH", "/v1/riders/"+id, map[string]any{"name": "Bayo Ade", "zones": []string{"Lekki", "Ajah"}})["rider"].(map[string]any)
	if got["name"] != "Bayo Ade" || fmt.Sprint(got["zones"]) != "[Lekki]" {
		t.Fatalf("saved: %v", got)
	}
	// None of them left: said, not turned into every area.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE riders SET zones = '{Ajah}' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if out := ada.must(400, "PATCH", "/v1/riders/"+id, map[string]any{"zones": []string{"Ajah"}}); !strings.Contains(fmt.Sprint(out["error"]), "no longer deliver to Ajah") {
		t.Fatalf("none left: %v", out)
	}
}
