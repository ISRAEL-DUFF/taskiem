package api_test

import (
	"context"
	"strings"
	"testing"
)

// A shared basket for pickup from a business with two pickup points (busy
// day, phase 7): the holder says where, until then the basket says so; the
// order goes to the place chosen.
func TestBasketPickupPlace(t *testing.T) {
	ctx := context.Background()
	w := newJoinedWorld(t)
	ada, _ := w.many(t, "+2348031161011", "Ada Obi")
	bola, bolaID := w.many(t, "+2348031161012", "Bola Ade")
	adaChat := chatWith(t, ada, bolaID)
	send(t, ada, adaChat, "Lunch?")
	bolaChat := requestOf(t, bola)
	bola.must(200, "POST", "/v1/me/people/"+bolaChat+"/accept", nil)

	set := w.owner.must(200, "GET", "/v1/order-settings", nil)
	main := set["places"].([]any)[0].(map[string]any)["id"].(string)
	w.owner.must(200, "PUT", "/v1/order-places/"+main, map[string]any{"pickup": true})
	lekki := w.owner.must(201, "POST", "/v1/order-places", map[string]any{"name": "Lekki shop", "address": "4 Admiralty Way", "pickup": true})["places"].([]any)[1].(map[string]any)["id"].(string)

	b := bola.must(201, "POST", "/v1/me/baskets", map[string]any{"business_id": w.biz, "chat_id": bolaChat})["basket"].(map[string]any)
	id := b["id"].(string)
	if pp, _ := b["shop"].(map[string]any)["pickup_places"].([]any); len(pp) != 2 {
		t.Fatalf("two pickup points: %v", b["shop"])
	}
	ids := shopIDs(t, bola, id)
	mine(t, bola, id, line(ids["Chapman"], 2))
	got := bola.must(200, "PUT", "/v1/me/baskets/"+id, map[string]any{"fulfilment": "pickup"})
	if !strings.Contains(strings.Join(anyStrings(got["problems"]), " "), "Choose where you'll pick it up.") {
		t.Fatalf("no place chosen: %v", got["problems"])
	}
	got = bola.must(200, "PUT", "/v1/me/baskets/"+id, map[string]any{"pickup_place_id": lekki})
	if got["pickup_place_id"] != lekki || strings.Contains(strings.Join(anyStrings(got["problems"]), " "), "pick it up") {
		t.Fatalf("Lekki chosen: %v", got)
	}
	bola.must(200, "POST", "/v1/me/baskets/"+id+"/close", nil)
	placed := bola.must(200, "POST", "/v1/me/baskets/"+id+"/place", map[string]any{"payment": "all"})
	ref := placed["order"].(map[string]any)["reference"].(string)
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	var place string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT place_id::text FROM storefront_orders WHERE reference = $1`, ref).Scan(&place); err != nil {
		t.Fatal(err)
	}
	if place != lekki {
		t.Fatalf("the basket's order went to %s, not Lekki", place)
	}
}
