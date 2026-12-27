package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/templates"
)

// exploreNames is the names of POST /v1/explore/items' items, in order,
// as c (a business) reads them.
func exploreNames(t *testing.T, c *client, query string) []string {
	t.Helper()
	out := c.must(200, "POST", "/v1/explore/items", marketBody(t, query))
	names := []string{}
	for _, it := range out["items"].([]any) {
		names = append(names, it.(map[string]any)["item"].(map[string]any)["name"].(string))
	}
	return names
}

// The market for a business (Find a business, taskiem-for-everyone
// §10.1): the market's items with Explore's rules for the business
// acting: never its own, never a business that is not findable (until we
// are linked), a suspended page or one reported by three people;
// the first rows, Supplies from the wholesale and farm categories only
// and Services for your business; an item's page with our link with the
// business and never a chat; a person's session and an unknown business
// refused.
func TestExploreMarket(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	withChatLinks(w.world)
	mamas := w.owner
	mamas.must(200, "PUT", "/v1/business-profile", map[string]any{"area": "Yaba", "categories": []string{"food"}})

	// Mama's Kitchen takes bookings: a service with free times.
	svcTable := mamas.must(201, "POST", "/v1/tables", map[string]any{"name": "services", "columns": []map[string]any{
		{"name": "name", "type": "text", "required": true}, {"name": "price", "type": "number"}, {"name": "minutes", "type": "integer"},
		{"name": "comes_to_you", "type": "boolean"}, {"name": "travels_to", "type": "text"}}})["id"].(string)
	mamas.must(201, "POST", "/v1/tables/"+svcTable+"/rows", map[string]any{"row": map[string]any{"name": "Party catering", "price": "80000", "minutes": 120,
		"comes_to_you": true, "travels_to": "Surulere, Lekki"}}, "Idempotency-Key", "s1")
	mamas.must(200, "PUT", "/v1/storefront/bookings", map[string]any{"services_table": svcTable,
		"availability": everyDay(), "services_columns": map[string]any{"name": "name", "price": "price", "duration": "minutes",
			"comes_to_you": "comes_to_you", "travels_to": "travels_to"}})
	tpl, _ := templates.Default().Get("storefront-booking")
	def, err := tpl.Instantiate(map[string]any{}, "Bookings")
	if err != nil {
		t.Fatal(err)
	}
	publishFlow(t, mamas, string(def))
	mamas.must(200, "PUT", "/v1/storefront/actions/booking", map[string]any{"enabled": true, "payment": "none"})
	mamas.must(200, "POST", "/v1/storefront/publish", nil)

	// Bayo Rice Mills (wholesale) and Tunde Farm (farm) sell supplies;
	// Ade Fashion does not; Kola Buka is the business looking.
	bayo := w.marketShop(t, "Bayo Rice Mills", "bayo@bayo.test", "bayo-rice", "Ikorodu", "wholesale", 6.62, 3.51, true,
		map[string]any{"name": "Rice, 50kg bag", "price": 78000, "available": true}, map[string]any{"name": "Palm oil, 25 litres", "price": 52000, "available": true})
	tunde := w.marketShop(t, "Tunde Farm", "tunde@tunde.test", "tunde-farm", "Yaba", "farm", 6.51, 3.38, true,
		map[string]any{"name": "Tomatoes, big basket", "price": 38000, "available": true})
	w.marketShop(t, "Ade Fashion", "ade@ade.test", "ade-fashion", "Ikeja", "fashion", 6.60, 3.35, true,
		map[string]any{"name": "Ankara dress", "price": 12000, "available": true})
	kola := w.marketShop(t, "Kola Buka", "kola@kola.test", "kola-buka", "Yaba", "food", 6.50, 3.37, true,
		map[string]any{"name": "Amala and ewedu", "price": 2500, "available": true})
	w.discoverTick(t)
	bayoID, tundeID := tenantUUID(t, bayo).String(), tenantUUID(t, tunde).String()

	// Everything but our own; the market's filters work as Discover's.
	all := exploreNames(t, kola, "")
	if len(all) != 7 || contains(all, "Amala and ewedu") {
		t.Fatalf("every item but our own: %v", all)
	}
	if !contains(exploreNames(t, mamas, ""), "Amala and ewedu") {
		t.Fatal("Kola's item to another business")
	}
	if got := exploreNames(t, kola, "category=wholesale&sort=price_up"); !sameNames(got, "Palm oil, 25 litres", "Rice, 50kg bag") {
		t.Fatalf("a category, by price: %v", got)
	}
	if got := exploreNames(t, kola, "kind=service"); !sameNames(got, "Party catering") {
		t.Fatalf("services: %v", got)
	}
	// Delivers to an area: a service that comes to you there counts.
	if got := exploreNames(t, kola, "delivers_to=SURULERE"); !sameNames(got, "Party catering") {
		t.Fatalf("a service that comes to Surulere: %v", got)
	}
	if got := exploreNames(t, kola, "delivers_to=Ikeja"); len(got) != 0 {
		t.Fatalf("an area no one comes to: %v", got)
	}
	// No near: our own place (Kola Buka's listing, in Yaba) gives km and
	// Nearest; the order asked stays.
	if got := exploreNames(t, kola, "sort=nearest"); len(got) != 7 || got[0] != "Tomatoes, big basket" {
		t.Fatalf("the nearest to our own place: %v", got)
	}
	for _, it := range kola.must(200, "POST", "/v1/explore/items", map[string]any{"category": "wholesale"})["items"].([]any) {
		if b := it.(map[string]any)["business"].(map[string]any); b["km"] == nil {
			t.Fatalf("no km from our own place: %v", it)
		}
	}
	if got := exploreNames(t, kola, "category=wholesale&sort=price_up"); !sameNames(got, "Palm oil, 25 litres", "Rice, 50kg bag") {
		t.Fatalf("our own place keeps the order asked: %v", got)
	}

	// The first rows: Supplies from wholesale and farm only, the nearest
	// first; Services for your business; nothing of Discover's open near.
	home := kola.must(200, "POST", "/v1/explore/home", map[string]any{"near": map[string]any{"lat": 6.50, "lng": 3.37}})
	rows := home["rows"].([]any)
	if home["scope"] != "anywhere" || len(rows) != 1 || len(home["open_near"].([]any)) != 0 {
		t.Fatalf("the first rows: %v", home)
	}
	supplies := rows[0].(map[string]any)
	names := []string{}
	for _, it := range supplies["items"].([]any) {
		names = append(names, it.(map[string]any)["item"].(map[string]any)["name"].(string))
	}
	if supplies["key"] != "supplies" || supplies["name"] != "Supplies" || len(names) != 3 || names[0] != "Tomatoes, big basket" || contains(names, "Ankara dress") {
		t.Fatalf("Supplies: %v", supplies)
	}
	book := home["book"].([]any)
	if len(book) != 1 || book[0].(map[string]any)["item"].(map[string]any)["name"] != "Party catering" {
		t.Fatalf("Services for your business: %v", book)
	}
	// An area with none of them: anywhere.
	if h := kola.must(200, "POST", "/v1/explore/home", map[string]any{"area": "Lekki"}); h["scope"] != "anywhere" {
		t.Fatalf("an empty area: %v", h)
	}
	if h := kola.must(200, "POST", "/v1/explore/home", map[string]any{"area": "Yaba"}); h["scope"] != "area" || len(h["rows"].([]any)) != 1 {
		t.Fatalf("Yaba: %v", h)
	}

	// An item's page: Discover's, with our link (none) and no chat.
	rice := ""
	for _, it := range kola.must(200, "POST", "/v1/explore/items", map[string]any{"q": "rice"})["items"].([]any) {
		if x := it.(map[string]any)["item"].(map[string]any); x["name"] == "Rice, 50kg bag" {
			rice = x["id"].(string)
		}
	}
	page := kola.must(200, "GET", "/v1/explore/"+bayoID+"/items/"+rice+"?kind=product", nil)
	if page["connect"] != "none" || page["business"].(map[string]any)["chat"] != nil || page["item"].(map[string]any)["name"] != "Rice, 50kg bag" ||
		page["delivery"] == nil {
		t.Fatalf("the page: %v", page)
	}
	kola.must(404, "GET", "/v1/explore/"+bayoID+"/items/nope?kind=product", nil)
	kola.must(404, "GET", "/v1/explore/"+tenantUUID(t, kola).String()+"/items/x?kind=product", nil)

	// Not findable: gone, until we are linked; then the page says so.
	bayo.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": false})
	if got := exploreNames(t, kola, "category=wholesale"); len(got) != 0 {
		t.Fatalf("not findable: %v", got)
	}
	kola.must(404, "GET", "/v1/explore/"+bayoID+"/items/"+rice+"?kind=product", nil)
	bayo.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	kola.must(201, "POST", "/v1/links", map[string]any{"business": bayoID, "role": "both"})
	l := bayo.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)
	bayo.must(200, "POST", "/v1/links/"+l["id"].(string)+"/accept", nil)
	w.srv.WaitBackground()
	bayo.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": false})
	if got := exploreNames(t, kola, "category=wholesale"); len(got) != 2 {
		t.Fatalf("linked: %v", got)
	}
	if page := kola.must(200, "GET", "/v1/explore/"+bayoID+"/items/"+rice+"?kind=product", nil); page["connect"] != "active" {
		t.Fatalf("linked page: %v", page["connect"])
	}
	if got := exploreNames(t, mamas, "category=wholesale"); len(got) != 0 {
		t.Fatalf("to a business not linked: %v", got)
	}

	// A suspended page, and one three people reported: gone.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefronts SET status = 'suspended', suspended_at = now(), status_before_suspension = status WHERE tenant_id = $1`, tundeID); err != nil {
		t.Fatal(err)
	}
	if got := exploreNames(t, kola, "category=farm"); len(got) != 0 {
		t.Fatalf("suspended: %v", got)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefronts SET status = 'published', suspended_at = NULL, status_before_suspension = NULL WHERE tenant_id = $1`, tundeID); err != nil {
		t.Fatal(err)
	}
	if got := exploreNames(t, kola, "category=farm"); len(got) != 1 {
		t.Fatalf("back: %v", got)
	}
	for n, person := range []string{"01", "01", "02", "03"} {
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO page_reports (id, tenant_id, site_id, kind, reason, status, ip_hash)
			VALUES (gen_random_uuid(), $1, $1, 'form', 'scam', 'open', decode(repeat($2, 32), 'hex'))`, tundeID, person); err != nil {
			t.Fatal(err)
		}
		// Three different people's reports take it out, not one's or two's.
		want := 1
		if n == 3 {
			want = 0
		}
		if got := exploreNames(t, kola, "category=farm"); len(got) != want {
			t.Fatalf("reported %d times: %v", n+1, got)
		}
		if in := strings.Contains(toJSON(kola.must(200, "POST", "/v1/explore/home", map[string]any{})), tundeID); in != (want == 1) {
			t.Fatalf("reported %d times, on the first page: %v", n+1, in)
		}
	}

	// A person's own session has no business: refused.
	tolu, _ := w.personIn(t, "+2348031110071")
	if s, _ := tolu.do("POST", "/v1/explore/items", map[string]any{}); s < 400 {
		t.Fatalf("a person: %d", s)
	}
	kola.must(400, "POST", "/v1/explore/items", map[string]any{"sort": "cheapest"})
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
