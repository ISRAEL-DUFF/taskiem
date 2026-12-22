package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// The price a buyer is shown is the one shown to the person who drafted
// the order, kept on the line as it is drafted. A draft made at ₦20 is
// not sent at ₦9,000 unseen after the supplier raised its list: the send
// is refused with what the order now comes to, a run is refused each
// time, and a person sends it once they have that total: by sending
// again after the refusal put it to them, or by saying the total.
func TestDraftIsSentOnlyAtPricesAPersonSaw(t *testing.T) {
	for _, way := range []string{"sends again", "says the total"} {
		t.Run(way, func(t *testing.T) {
			x := newSellersItemWorld(t, 1, true)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
			drainLinked(t, x.w.world)
			po := x.draftNoPrice(t, "old", 3)
			drafted := x.buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any)
			if l := drafted["lines"].([]any)[0].(map[string]any); l["shown_kobo"] != float64(2000) {
				t.Fatalf("the draft's line keeps the price its drafter was shown: %v", l["shown_kobo"])
			}
			x.price(900000) // the supplier raises its list to ₦9,000
			drainLinked(t, x.w.world)

			code, out := x.buyer.do("POST", "/v1/stock/purchases/"+po+"/send", nil)
			if code != 409 || out["code"] != "prices_moved" || out["total_kobo"] != float64(2700000) {
				t.Fatalf("a draft made at ₦60 sent after the list was raised: %d %v", code, out)
			}
			// A run saw nothing, however often it asks.
			tenant := uuid.MustParse(tenantOf(t, x.buyer))
			for range 2 {
				err := db.InTenantTx(context.Background(), x.w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
					_, err := x.w.srv.Purchases.SendTx(context.Background(), tx, tenant, uuid.MustParse(po), "workflow:"+uuid.NewString())
					return err
				})
				if err == nil || !strings.Contains(err.Error(), "prices changed") {
					t.Fatalf("a run sent a draft whose prices moved: %v", err)
				}
			}
			// Nor does a person the new total was never put to, or one who
			// says another total.
			other := x.secondOwner(t)
			if way == "sends again" {
				x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)
			} else {
				if code, out := other.do("POST", "/v1/stock/purchases/"+po+"/send", map[string]any{"total_kobo": 6000}); code != 409 || out["total_kobo"] != float64(2700000) {
					t.Fatalf("sent at a total it does not come to: %d %v", code, out)
				}
				other.must(200, "POST", "/v1/stock/purchases/"+po+"/send", map[string]any{"total_kobo": 2700000})
			}
			drainLinked(t, x.w.world)
			ref := drafted["reference"].(string)
			x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
			drainLinked(t, x.w.world)
			if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || p["status"] != "confirmed" || p["total_kobo"] != float64(2700000) {
				t.Fatalf("sent at the price seen, and accepted at it: the seller's %v, the buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
			}
		})
	}
}

// A person the new total was not put to does not send on another
// person's refusal.
func TestAnotherPersonIsShownTheMovedTotalThemselves(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	drainLinked(t, x.w.world)
	po := x.draftNoPrice(t, "old", 3)
	x.price(900000)
	drainLinked(t, x.w.world)
	if code, _ := x.buyer.do("POST", "/v1/stock/purchases/"+po+"/send", nil); code != 409 {
		t.Fatalf("the first send: %d", code)
	}
	other := x.secondOwner(t)
	if code, out := other.do("POST", "/v1/stock/purchases/"+po+"/send", nil); code != 409 || out["code"] != "prices_moved" {
		t.Fatalf("a person the total was not put to sent it: %d %v", code, out)
	}
	other.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)
}
