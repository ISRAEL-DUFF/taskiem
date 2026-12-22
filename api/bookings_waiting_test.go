package api_test

import (
	"fmt"
	"testing"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/templates"
)

// bookable gives a business one service, an hour long, open every day,
// with bookings taken and nothing paid online.
func bookable(t *testing.T, owner *client) {
	t.Helper()
	tbl := owner.must(201, "POST", "/v1/tables", map[string]any{"name": "services", "columns": []map[string]any{
		{"name": "name", "type": "text", "required": true}, {"name": "price", "type": "number"}, {"name": "minutes", "type": "integer"}}})["id"].(string)
	owner.must(201, "POST", "/v1/tables/"+tbl+"/rows", map[string]any{"row": map[string]any{"name": "Hair braiding", "price": "8000", "minutes": 60}}, "Idempotency-Key", "s1")
	every := []any{}
	for range 7 {
		every = append(every, []any{map[string]any{"open": "08:00", "close": "18:00"}})
	}
	owner.must(200, "PUT", "/v1/storefront/bookings", map[string]any{"services_table": tbl,
		"services_columns": map[string]any{"name": "name", "price": "price", "duration": "minutes"}, "availability": map[string]any{"days": every}})
	tpl, _ := templates.Default().Get("storefront-booking")
	def, err := tpl.Instantiate(map[string]any{}, "Bookings")
	if err != nil {
		t.Fatal(err)
	}
	publishFlow(t, owner, string(def))
	owner.must(200, "PUT", "/v1/storefront/actions/booking", map[string]any{"enabled": true, "payment": "none"})
}

// A person booking through the door may have only so many bookings with
// a business that are neither paid for nor confirmed: the next is turned
// away and holds no time.
func TestAPersonHoldsOnlySoManyUnansweredBookings(t *testing.T) {
	w := newDoorShopWorld(t)
	bookable(t, w.owner)
	tolu, _ := w.personIn(t, "+2348031110009")
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	svc := tolu.must(200, "GET", "/v1/me/chats/"+id+"/services", nil)["services"].([]any)[0].(map[string]any)["id"].(string)
	times := tolu.must(200, "GET", "/v1/me/chats/"+id+"/services/"+svc+"/times", nil)
	second := times["days"].([]any)[1].(string)
	free := tolu.must(200, "GET", "/v1/me/chats/"+id+"/services/"+svc+"/times?day="+second, nil)["times"].([]any)
	if len(free) <= storefront.HeldByPerson {
		t.Fatalf("free times: %d", len(free))
	}
	for i := range storefront.HeldByPerson {
		tolu.must(201, "POST", "/v1/me/chats/"+id+"/bookings", map[string]any{"service_id": svc, "start": free[i]}, "Idempotency-Key", fmt.Sprint("b", i))
	}
	next := free[storefront.HeldByPerson]
	if e := tolu.must(429, "POST", "/v1/me/chats/"+id+"/bookings", map[string]any{"service_id": svc, "start": next}, "Idempotency-Key", "b-more"); e["code"] != "bookings_waiting" {
		t.Fatalf("one booking more: %v", e)
	}
	// The time it asked for is still free, for anyone.
	still := false
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+id+"/services/"+svc+"/times?day="+second, nil)["times"].([]any) {
		still = still || x == next
	}
	if !still {
		t.Fatal("a refused booking held its time")
	}
	// One of the first sent again is still itself.
	tolu.must(200, "POST", "/v1/me/chats/"+id+"/bookings", map[string]any{"service_id": svc, "start": free[0]}, "Idempotency-Key", "b0")
}

// A linked business likewise: nine bookings waiting with the other
// business, and no more until one is answered.
func TestALinkedBusinessHoldsOnlySoManyUnansweredBookings(t *testing.T) {
	w := shopWorld(t)
	withLinkedOrders(w.world)
	if err := w.env.Registry.Register(sfconn.New(w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	seller.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "dangote-salon", "draft": map[string]any{"name": "Dangote Stores"}})
	bookable(t, seller)
	svc := buyer.must(200, "GET", "/v1/link-chats/"+link+"/services", nil)["services"].([]any)[0].(map[string]any)["id"].(string)
	times := buyer.must(200, "GET", "/v1/link-chats/"+link+"/services/"+svc+"/times", nil)
	second := times["days"].([]any)[1].(string)
	free := buyer.must(200, "GET", "/v1/link-chats/"+link+"/services/"+svc+"/times?day="+second, nil)["times"].([]any)
	if len(free) <= storefront.HeldByBusiness {
		t.Fatalf("free times: %d", len(free))
	}
	for i := range storefront.HeldByBusiness {
		buyer.must(201, "POST", "/v1/link-chats/"+link+"/bookings", map[string]any{"service_id": svc, "start": free[i], "phone": "0803 123 4567"}, "Idempotency-Key", fmt.Sprint("b", i))
	}
	if e := buyer.must(429, "POST", "/v1/link-chats/"+link+"/bookings", map[string]any{"service_id": svc, "start": free[storefront.HeldByBusiness], "phone": "0803 123 4567"},
		"Idempotency-Key", "b-more"); e["code"] != "bookings_waiting" {
		t.Fatalf("one booking more: %v", e)
	}
}
