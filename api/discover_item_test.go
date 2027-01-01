package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/templates"
)

// itemPage reads GET /v1/discover/{business}/items/{item}?kind= as c.
func itemPage(t *testing.T, c *client, business, kind, item string) map[string]any {
	t.Helper()
	return c.must(200, "GET", "/v1/discover/"+business+"/items/"+item+"?kind="+kind, nil)
}

// openBooking turns on the page's Book (its workflow and action).
func openBooking(t *testing.T, c *client) {
	t.Helper()
	tpl, _ := templates.Default().Get("storefront-booking")
	def, err := tpl.Instantiate(map[string]any{}, "Bookings")
	if err != nil {
		t.Fatal(err)
	}
	publishFlow(t, c, string(def))
	c.must(200, "PUT", "/v1/storefront/actions/booking", map[string]any{"enabled": true, "payment": "none"})
}

// everyDay is booking hours of 08:00 to 18:00 every day.
func everyDay() map[string]any {
	days := []any{}
	for range 7 {
		days = append(days, []any{map[string]any{"open": "08:00", "close": "18:00"}})
	}
	return map[string]any{"days": days}
}

func rowID(out map[string]any) string {
	return jsonNum(out["rows"].([]any)[0].(map[string]any)["id"])
}

// An item's page and a service's free times in Discover without a chat
// (taskiem-for-everyone §10.1): a product's whole description, every
// photo, its sizes, how it is had and more of the business's items; a
// service's photo, minutes, next free time and the areas it comes to; the
// free times equal the chat's Book sheet's; a booking moves the market's
// next free time at the sweep; comes to you set from the services table's
// columns and from the front items editor, shown in the market and the
// page; ordering a size and booking a time from the market's item ids in
// the chat; and not found for an unknown item, a business the person
// reported, a listing turned off, a page not published or suspended.
func TestDiscoverItemPage(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	withChatLinks(w.world)
	mamas := w.owner
	mamasID := w.biz.String()
	mamas.must(200, "PUT", "/v1/business-profile", map[string]any{"area": "Yaba", "categories": []string{"food"}})
	mamas.must(200, "PUT", "/v1/settings/discover", map[string]any{"location": map[string]any{"lat": 6.509, "lng": 3.378}})

	// The catalogue takes descriptions, categories and sizes: an Ankara
	// top in S and M (M dearer), with two photos.
	sf := mamas.must(200, "GET", "/v1/storefront", nil)
	table := sf["catalogue_table"].(string)
	for _, col := range []string{"description", "category", "variant_of", "variant", "choices"} {
		if s, out := mamas.do("POST", "/v1/tables/"+table+"/columns", map[string]any{"name": col, "type": "text"}); s != 200 && s != 201 {
			t.Fatalf("a %s column: %d %v", col, s, out)
		}
	}
	cols := sf["catalogue_columns"].(map[string]any)
	for _, col := range []string{"description", "category", "variant_of", "variant", "choices"} {
		cols[col] = col
	}
	mamas.must(200, "PUT", "/v1/storefront", map[string]any{"slug": sf["slug"], "draft": sf["draft"], "catalogue_table": table, "catalogue_columns": cols})
	top := rowID(mamas.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Ankara top", "price": 9000, "available": true,
		"description": "Hand-sewn Ankara top\nCotton, made in Yaba\nWash cold", "category": "Tops",
		"choices": `[{"name":"Size","values":["S","M"]}]`}}, "Idempotency-Key", "top"))
	small := rowID(mamas.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Ankara top S", "price": 9000, "available": true,
		"variant_of": top, "variant": `{"Size":"S"}`}}, "Idempotency-Key", "top-s"))
	medium := rowID(mamas.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Ankara top M", "price": 9500, "available": true,
		"variant_of": top, "variant": `{"Size":"M"}`}}, "Idempotency-Key", "top-m"))
	for i := range 2 {
		if s, m := mamas.rawPost(t, "/v1/storefront/catalogue/rows/"+top+"/photo?add=1", "image/jpeg", photoN(t, i)); s != 200 {
			t.Fatalf("photo %d: %d %v", i, s, m)
		}
	}
	mamas.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)

	// A service from the made services table (it has Comes to you and
	// Travels to), with a photo, that comes to Yaba and Surulere.
	svcTable := mamas.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "services"})["table_id"].(string)
	if s, out := mamas.do("POST", "/v1/tables/"+svcTable+"/columns", map[string]any{"name": "photo", "type": "text"}); s != 200 && s != 201 {
		t.Fatalf("a photo column: %d %v", s, out)
	}
	s, media := mamas.rawPost(t, "/v1/storefront/media", "image/jpeg", photoN(t, 2))
	if s != 201 {
		t.Fatalf("media: %d %v", s, media)
	}
	svc := rowID(mamas.must(201, "POST", "/v1/tables/"+svcTable+"/rows", map[string]any{"row": map[string]any{"name": "Home cooking class", "price": 20000,
		"duration_minutes": 60, "capacity": 1, "comes_to_you": true, "travels_to": "Yaba, Surulere\nyaba", "photo": media["id"]}}, "Idempotency-Key", "svc"))
	mamas.must(200, "PUT", "/v1/storefront/bookings", map[string]any{"services_table": svcTable, "services_columns": map[string]any{"name": "name", "price": "price",
		"price_unit": "naira", "duration": "duration_minutes", "capacity": "capacity", "photo": "photo", "comes_to_you": "comes_to_you", "travels_to": "travels_to"},
		"availability": map[string]any{"days": everyDay()["days"]}})
	openBooking(t, mamas)
	mamas.must(200, "POST", "/v1/storefront/publish", nil)
	w.discoverTick(t)

	tolu, _ := w.personIn(t, "+2348031110051")
	bayo, _ := w.personIn(t, "+2348031110052")
	chidi, _ := w.personIn(t, "+2348031110053")

	// The market: the service comes to you, with its photo; the top is a
	// product (its sizes are not tiles).
	tiles, _ := marketItems(t, tolu, "kind=service")
	svcTile, _ := marketItem(tiles, "Home cooking class")
	if svcTile == nil || svcTile["comes_to_you"] != true || svcTile["photo"] == nil || svcTile["id"] != svc {
		t.Fatalf("the service's tile: %v", tiles)
	}
	// Delivers to an area: products whose shop delivers there (Yaba, its
	// only zone), and a service that comes to you there.
	if got := marketNames(t, tolu, "delivers_to=surulere"); !sameNames(got, "Home cooking class") {
		t.Fatalf("delivers to Surulere: %v", got)
	}
	if got := marketNames(t, tolu, "delivers_to=Yaba"); !contains(got, "Home cooking class") || !contains(got, "Jollof rice") {
		t.Fatalf("delivers to Yaba: %v", got)
	}
	if got := marketNames(t, tolu, "delivers_to=Ikeja"); len(got) != 0 {
		t.Fatalf("delivers to Ikeja: %v", got)
	}
	tiles, _ = marketItems(t, tolu, "kind=product&q=ankara")
	topTile, _ := marketItem(tiles, "Ankara top")
	if len(tiles) != 1 || topTile["id"] != top || topTile["comes_to_you"] != false {
		t.Fatalf("the top's tile: %v", tiles)
	}

	// The product's page.
	page := itemPage(t, tolu, mamasID, "product", top)
	biz, item := page["business"].(map[string]any), page["item"].(map[string]any)
	if biz["name"] != "Mama's Kitchen" || biz["area"] != "Yaba" || biz["open_now"] != true || biz["checked"] != true || biz["has_shop"] != true ||
		biz["has_book"] != true || biz["chat"] != nil || biz["km"] != nil || biz["line"] == "" {
		t.Fatalf("the business: %v", biz)
	}
	if item["kind"] != "product" || item["name"] != "Ankara top" || item["description"] != "Hand-sewn Ankara top\nCotton, made in Yaba\nWash cold" ||
		item["price_kobo"] != float64(900000) || item["category"] != "Tops" || item["available"] != true || item["open"] != true || item["comes_to_you"] != false {
		t.Fatalf("the product: %v", item)
	}
	photos := item["photos"].([]any)
	if len(photos) != 2 || photos[0].(map[string]any)["800"] == nil || photos[1].(map[string]any)["320"] == nil {
		t.Fatalf("every photo: %v", photos)
	}
	sizes := item["sizes"].([]any)
	if len(sizes) != 2 || len(item["choices"].([]any)) != 1 {
		t.Fatalf("the sizes: %v", item)
	}
	for _, x := range sizes {
		z := x.(map[string]any)
		want := map[string]any{small: float64(900000), medium: float64(950000)}[z["id"].(string)]
		if want == nil || z["price_kobo"] != want || z["available"] != true {
			t.Fatalf("a size: %v", z)
		}
	}
	d := page["delivery"].(map[string]any)
	zones := d["zones"].([]any)
	if d["pickup"] != true || d["delivery"] != true || len(zones) != 1 || zones[0].(map[string]any)["name"] != "Yaba" ||
		zones[0].(map[string]any)["fee_kobo"] != float64(100000) || d["payment"] != "none" {
		t.Fatalf("the delivery: %v", d)
	}
	more := page["more"].([]any)
	if len(more) != 3 {
		t.Fatalf("more: %v", more)
	}
	// The two other products first, then the service.
	for i, x := range more {
		m := x.(map[string]any)
		if mi := m["item"].(map[string]any); mi["id"] == top && mi["kind"] == "product" || m["business"].(map[string]any)["name"] != "Mama's Kitchen" {
			t.Fatalf("more, not the item itself: %v", more)
		}
		if mi := m["item"].(map[string]any); (i < 2) != (mi["kind"] == "product") {
			t.Fatalf("more, the same kind first: %v", more)
		}
	}
	// Without a kind: a product first.
	if p := itemPage(t, tolu, mamasID, "", top); p["item"].(map[string]any)["name"] != "Ankara top" {
		t.Fatalf("no kind: %v", p["item"])
	}

	// The service's page: its photo, minutes, the areas it comes to, and
	// its next free time, the first its free times give.
	page = itemPage(t, tolu, mamasID, "service", svc)
	item = page["item"].(map[string]any)
	if item["kind"] != "service" || item["name"] != "Home cooking class" || item["minutes"] != float64(60) || item["price_kobo"] != float64(2000000) ||
		item["comes_to_you"] != true || !reflect.DeepEqual(item["travels_to"], []any{"Yaba", "Surulere"}) || len(item["photos"].([]any)) != 1 ||
		item["open"] != true || item["next_free"] == nil || page["delivery"] != nil {
		t.Fatalf("the service: %v", page)
	}
	times := tolu.must(200, "GET", "/v1/discover/"+mamasID+"/services/"+svc+"/times", nil)
	if first := times["times"].([]any); len(first) == 0 || first[0] != item["next_free"] || times["service"].(map[string]any)["minutes"] != float64(60) {
		t.Fatalf("the next free time is the first free time: %v %v", times, item["next_free"])
	}

	// The free times equal the chat's Book sheet's, for the first day and
	// another.
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": mamasID, "from": "discover"})["id"].(string)
	days := times["days"].([]any)
	if len(days) < 2 {
		t.Fatalf("the days: %v", times)
	}
	for _, day := range []string{"", days[1].(string)} {
		q := ""
		if day != "" {
			q = "?day=" + day
		}
		inChat := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/services/"+svc+"/times"+q, nil)
		inDiscover := tolu.must(200, "GET", "/v1/discover/"+mamasID+"/services/"+svc+"/times"+q, nil)
		if !reflect.DeepEqual(inChat, inDiscover) {
			t.Fatalf("day %q: the chat's %v, Discover's %v", day, inChat, inDiscover)
		}
	}
	tolu.must(404, "GET", "/v1/discover/"+mamasID+"/services/9999/times", nil)
	tolu.must(400, "GET", "/v1/discover/"+mamasID+"/services/"+svc+"/times?day=soon", nil)
	// The page now names the person's chat.
	if p := itemPage(t, tolu, mamasID, "product", top); p["business"].(map[string]any)["chat"] != chat {
		t.Fatalf("the chat: %v", p["business"])
	}

	// Ordering from the market's tile, in the chat: the tile's item id
	// gives the page, whose size id is the order's line.
	sizeM := ""
	for _, x := range itemPage(t, tolu, mamasID, topTile["kind"].(string), topTile["id"].(string))["item"].(map[string]any)["sizes"].([]any) {
		if z := x.(map[string]any); z["variant"].(map[string]any)["Size"] == "M" {
			sizeM = z["id"].(string)
		}
	}
	order := tolu.must(201, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": []any{map[string]any{"item_id": sizeM, "quantity": 2}},
		"fulfilment": "delivery", "zone": "Yaba", "address": "12 Herbert Macaulay Way"}, "Idempotency-Key", "market-order")["order"].(map[string]any)
	if order["kind"] != "order" || order["total_kobo"] != float64(2*950000+100000) {
		t.Fatalf("the order: %v", order)
	}

	// Booking the first free time from the market's tile, in the chat:
	// the market keeps the old next free time until the sweep, then the
	// next one.
	before := svcTile["next_free"]
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM discover_dirty`); err != nil {
		t.Fatal(err)
	}
	booked := tolu.must(201, "POST", "/v1/me/chats/"+chat+"/bookings", map[string]any{"service_id": svcTile["id"], "start": before},
		"Idempotency-Key", "market-booking")["booking"].(map[string]any)
	if booked["service_id"] != svc {
		t.Fatalf("the booking: %v", booked)
	}
	var marked int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM discover_dirty WHERE tenant_id = $1`, w.biz).Scan(&marked); err != nil || marked != 1 {
		t.Fatalf("the booking marks the sweep: %d %v", marked, err)
	}
	w.discoverTick(t)
	tiles, _ = marketItems(t, bayo, "kind=service")
	after, _ := marketItem(tiles, "Home cooking class")
	b0, _ := time.Parse(time.RFC3339, before.(string))
	b1, err := time.Parse(time.RFC3339, fmt.Sprint(after["next_free"]))
	if err != nil || !b1.After(b0) {
		t.Fatalf("the next free time after the booking: %v, before %v", after["next_free"], before)
	}
	if again := itemPage(t, bayo, mamasID, "service", svc)["item"].(map[string]any); again["next_free"] != after["next_free"] {
		t.Fatalf("the page's next free time: %v, the market's %v", again["next_free"], after["next_free"])
	}

	// Not found: an unknown item, a product asked for as a service, a
	// business the person reported (others still see it), a listing
	// turned off, a page not published and a suspended page.
	tolu.must(404, "GET", "/v1/discover/"+mamasID+"/items/9999", nil)
	tolu.must(404, "GET", "/v1/discover/"+mamasID+"/items/"+top+"?kind=service", nil)
	tolu.must(404, "GET", "/v1/discover/"+mamasID+"/items/"+small+"?kind=product", nil) // a size is not a page
	tolu.must(400, "GET", "/v1/discover/"+mamasID+"/items/"+top+"?kind=rental", nil)
	tolu.must(404, "GET", "/v1/discover/not-a-business/items/"+top, nil)
	chidi.must(202, "POST", "/v1/discover/"+mamasID+"/report", map[string]any{"reason": "other", "note": "Not what it says"})
	if e := chidi.must(404, "GET", "/v1/discover/"+mamasID+"/items/"+top, nil); e["error"] != "You reported this business, so its products and services are not shown to you." {
		t.Fatalf("to the one who reported it: %v", e)
	}
	chidi.must(404, "GET", "/v1/discover/"+mamasID+"/services/"+svc+"/times", nil)
	itemPage(t, bayo, mamasID, "product", top)
	mamas.must(200, "PUT", "/v1/settings/discover", map[string]any{"listed": false})
	bayo.must(404, "GET", "/v1/discover/"+mamasID+"/items/"+top, nil)
	mamas.must(200, "PUT", "/v1/settings/discover", map[string]any{"default": true})
	itemPage(t, bayo, mamasID, "product", top)
	for _, st := range []string{
		`UPDATE storefronts SET status = 'closed' WHERE tenant_id = $1`,
		`UPDATE storefronts SET status = 'suspended', suspended_at = now(), status_before_suspension = 'published' WHERE tenant_id = $1`,
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, st, w.biz); err != nil {
			t.Fatal(err)
		}
		bayo.must(404, "GET", "/v1/discover/"+mamasID+"/items/"+top, nil)
		bayo.must(404, "GET", "/v1/discover/"+mamasID+"/items/"+svc+"?kind=service", nil)
		bayo.must(404, "GET", "/v1/discover/"+mamasID+"/services/"+svc+"/times", nil)
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefronts SET status = 'published', suspended_at = NULL, status_before_suspension = NULL WHERE tenant_id = $1`, w.biz); err != nil {
			t.Fatal(err)
		}
	}
	// A look leaves nothing in the business's chain.
	var looks int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'customer.look'`, w.biz).Scan(&looks); err != nil || looks != 0 {
		t.Fatalf("looks in the chain: %d %v", looks, err)
	}

	// Comes to you from the front items editor: a business with services
	// only, whose home front lists them.
	kemi := w.tenant(t, "Kemi Cuts", "kemi@kemi.test")
	verifyPhone(t, w.world, kemi, "phone")
	kemi.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "kemi-cuts", "draft": map[string]any{"name": "Kemi Cuts", "hours": hoursOpen(true)}})
	kt := kemi.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "services"})["table_id"].(string)
	cut := rowID(kemi.must(201, "POST", "/v1/tables/"+kt+"/rows", map[string]any{"row": map[string]any{"name": "Barbing", "price": 3000, "duration_minutes": 45}},
		"Idempotency-Key", "cut"))
	ksf := kemi.must(200, "GET", "/v1/storefront", nil)
	kemi.must(200, "PUT", "/v1/storefront/bookings", map[string]any{"services_table": kt, "services_columns": ksf["services_columns"],
		"availability": map[string]any{"days": everyDay()["days"]}})
	openBooking(t, kemi)
	kemi.must(200, "POST", "/v1/storefront/publish", nil)
	kemiID := tenantUUID(t, kemi)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefronts SET status = 'published' WHERE tenant_id = $1`, kemiID); err != nil {
		t.Fatal(err)
	}
	kemi.must(200, "PUT", "/v1/business-profile", map[string]any{"area": "Lekki", "categories": []string{"beauty"}})
	w.discoverTick(t)
	tiles, _ = marketItems(t, bayo, "q=barbing")
	if x, _ := marketItem(tiles, "Barbing"); x == nil || x["comes_to_you"] != false {
		t.Fatalf("Kemi's service before: %v", tiles)
	}
	var home string
	for _, f := range kemi.must(200, "GET", "/v1/storefront/fronts", nil)["fronts"].([]any) {
		if f := f.(map[string]any); home == "" {
			home = f["id"].(string)
		}
	}
	listed := kemi.must(200, "GET", "/v1/storefront/fronts/"+home+"/items", nil)
	if takes := listed["takes"].(map[string]any); takes["comes_to_you"] != true || takes["travels_to"] != true {
		t.Fatalf("the list takes comes to you: %v", takes)
	}
	kemi.must(200, "PATCH", "/v1/storefront/fronts/"+home+"/items/"+cut, map[string]any{"comes_to_you": true, "travels_to": []string{"Lekki", "Ajah", "lekki"}})
	kemi.must(400, "PATCH", "/v1/storefront/fronts/"+home+"/items/"+cut, map[string]any{"travels_to": []string{"Lekki, Ajah"}})
	w.discoverTick(t)
	tiles, _ = marketItems(t, bayo, "q=barbing")
	if x, _ := marketItem(tiles, "Barbing"); x == nil || x["comes_to_you"] != true {
		t.Fatalf("Kemi's service after: %v", tiles)
	}
	page = itemPage(t, bayo, kemiID.String(), "service", cut)
	if item := page["item"].(map[string]any); item["comes_to_you"] != true || !reflect.DeepEqual(item["travels_to"], []any{"Lekki", "Ajah"}) {
		t.Fatalf("Kemi's service page: %v", item)
	}
	if page["more"] == nil || len(page["more"].([]any)) != 0 {
		t.Fatalf("Kemi has nothing more: %v", page["more"])
	}
	// The owner's copy of the services says it too.
	svcs := kemi.must(200, "GET", "/v1/storefront/services", nil)["items"].([]any)
	raw, _ := json.Marshal(svcs)
	if len(svcs) != 1 || svcs[0].(map[string]any)["comes_to_you"] != true {
		t.Fatalf("the services copy: %s", raw)
	}
}
