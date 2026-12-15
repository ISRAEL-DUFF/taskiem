package api_test

import (
	"strings"
	"testing"
)

// A business's page in Find a business (GET /v1/explore/{business}): its
// card, and what its Discover listing already shows the public (Their
// shop, Book, its page, its hours and whether it is open now, its address
// and map), each left out when it has none; nothing beyond the card for a
// business that turned Discover off; the same 404 for one Explore may not
// show us, and for ourselves.
func TestExploreProfile(t *testing.T) {
	w := newDoorShopWorld(t)
	withChatLinks(w.world)
	mamas := w.owner // a published storefront with a shop, open all day
	mamas.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	mamas.must(200, "PUT", "/v1/business-profile", map[string]any{"area": "Yaba", "categories": []string{"food"}, "tagline": "Home cooking"})
	// Its page gives an address (the catalogue kept as it is).
	sf := mamas.must(200, "GET", "/v1/storefront", nil)
	draft := sf["draft"].(map[string]any)
	draft["address"] = "3 Montgomery Road, Yaba"
	mamas.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mamas-kitchen", "draft": draft,
		"catalogue_table": sf["catalogue_table"], "catalogue_columns": sf["catalogue_columns"]})
	mamas.must(200, "POST", "/v1/storefront/publish", nil)

	// Findable, but turned Discover off: its card, nothing of a listing.
	funke := w.tenant(t, "Funke Prints", "funke@prints.test")
	funke.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	funke.must(200, "PUT", "/v1/settings/discover", map[string]any{"listed": false})
	// Not findable, not linked: never shown.
	hidden := w.tenant(t, "Hidden Stores", "h@hidden.test")
	w.discoverTick(t)

	bayo := w.tenant(t, "Bayo Supplies", "bayo@supplies.test")
	mamasID, funkeID, hiddenID, bayoID := tenantOf(t, mamas), tenantOf(t, funke), tenantOf(t, hidden), tenantOf(t, bayo)

	p := bayo.must(200, "GET", "/v1/explore/"+mamasID, nil)
	card := p["card"].(map[string]any)
	if card["business"] != mamasID || card["name"] != "Mama's Kitchen" || card["state"] != "none" || card["area"] != "Yaba" {
		t.Fatalf("its card: %v", card)
	}
	if p["listed"] != true || p["has_shop"] != true || !strings.Contains(p["shop"].(string), "mamas-kitchen") {
		t.Fatalf("Their shop and its page: %v", p)
	}
	if p["address"] != "3 Montgomery Road, Yaba" || !strings.HasPrefix(p["map_link"].(string), "https://www.google.com/maps/") {
		t.Fatalf("where they are: %v", p)
	}
	hours, _ := p["hours"].(map[string]any)
	if days, _ := hours["days"].([]any); len(days) != 7 || p["open_now"] != true || !strings.HasPrefix(p["line"].(string), "Open now") {
		t.Fatalf("its hours: %v %v %v", p["hours"], p["open_now"], p["line"])
	}
	if _, ok := p["has_book"]; ok {
		t.Fatalf("no services: no Book: %v", p)
	}

	// Discover off: the card alone, every listing field left out.
	p = bayo.must(200, "GET", "/v1/explore/"+funkeID, nil)
	if p["card"].(map[string]any)["name"] != "Funke Prints" {
		t.Fatalf("Funke's card: %v", p)
	}
	for _, k := range []string{"listed", "has_shop", "has_book", "shop", "hours", "open_now", "line", "address", "map_link"} {
		if v, ok := p[k]; ok {
			t.Errorf("Discover off, yet %s = %v", k, v)
		}
	}

	// Not findable, ourselves, not an id: the same 404.
	for _, id := range []string{hiddenID, bayoID, "not-a-business"} {
		bayo.must(404, "GET", "/v1/explore/"+id, nil)
	}
}
