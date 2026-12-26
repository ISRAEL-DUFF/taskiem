package api_test

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/templates"
)

// marketBody is the body of POST /v1/discover/items (or home) asking what
// query says, written as a query string for short: near=lat,lng, numbers
// and open_now as JSON.
func marketBody(t *testing.T, query string) map[string]any {
	t.Helper()
	q, err := url.ParseQuery(query)
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]any{}
	for k := range q {
		v := q.Get(k)
		switch k {
		case "near":
			la, ln, _ := strings.Cut(v, ",")
			lat, _ := strconv.ParseFloat(la, 64)
			lng, _ := strconv.ParseFloat(ln, 64)
			body[k] = map[string]any{"lat": lat, "lng": lng}
		case "min_kobo", "max_kobo", "offset":
			n, _ := strconv.Atoi(v)
			body[k] = n
		case "open_now":
			body[k] = v == "true"
		default:
			body[k] = v
		}
	}
	return body
}

// marketItems reads POST /v1/discover/items as c.
func marketItems(t *testing.T, c *client, query string) ([]map[string]any, bool) {
	t.Helper()
	out := c.must(200, "POST", "/v1/discover/items", marketBody(t, query))
	items := []map[string]any{}
	for _, it := range out["items"].([]any) {
		items = append(items, it.(map[string]any))
	}
	return items, out["more"] == true
}

// marketNames is the items' names, in order.
func marketNames(t *testing.T, c *client, query string) []string {
	t.Helper()
	items, _ := marketItems(t, c, query)
	out := []string{}
	for _, it := range items {
		out = append(out, it["item"].(map[string]any)["name"].(string))
	}
	return out
}

func marketItem(items []map[string]any, name string) (map[string]any, map[string]any) {
	for _, it := range items {
		if x := it["item"].(map[string]any); x["name"] == name {
			return x, it["business"].(map[string]any)
		}
	}
	return nil, nil
}

// marketShop makes a business with a published page selling items (name
// and price in naira), its profile's area and category, and its place.
func (w *doorShopWorld) marketShop(t *testing.T, name, email, slug, area, category string, lat, lng float64, open bool, items ...map[string]any) *client {
	t.Helper()
	c := w.tenant(t, name, email)
	verifyPhone(t, w.world, c, "phone") // publishing asks for it; not checked
	c.must(200, "PUT", "/v1/storefront", map[string]any{"slug": slug, "draft": map[string]any{"name": name, "hours": hoursOpen(open)}})
	table := c.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "products"})["table_id"].(string)
	for i, it := range items {
		c.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": it}, "Idempotency-Key", fmt.Sprintf("%s-%d", slug, i))
	}
	c.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	// Held for review (no verified business), then approved.
	if sf := c.must(200, "POST", "/v1/storefront/publish", nil); sf["status"] != "in_review" {
		t.Fatalf("publish: %v", sf)
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE storefronts SET status = 'published' WHERE tenant_id = $1`, tenantUUID(t, c)); err != nil {
		t.Fatal(err)
	}
	c.must(200, "PUT", "/v1/business-profile", map[string]any{"area": area, "categories": []string{category}})
	c.must(200, "PUT", "/v1/settings/discover", map[string]any{"location": map[string]any{"lat": lat, "lng": lng}})
	return c
}

// The market (taskiem-for-everyone §10.1): products and services of the
// businesses shown in Discover, read across businesses through the narrow
// definers. Each filter and sort; a service's minutes and next free time;
// delivery areas; the shield; a page that is not published, a listing
// turned off, a suspended page and a business the person reported never
// show; a change to a shop shows after one sweep; the first screen's rows,
// Book and Open near you, and its fallback to anywhere.
func TestDiscoverMarket(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	withChatLinks(w.world)
	mamas := w.owner

	// Mama's Kitchen (checked: its phone and business are verified) in
	// Yaba, food, with a third dish that has a photo, a description and a
	// category, and a service to book; it delivers to Yaba.
	mamas.must(200, "PUT", "/v1/business-profile", map[string]any{"area": "Yaba", "categories": []string{"food"}})
	mamas.must(200, "PUT", "/v1/settings/discover", map[string]any{"location": map[string]any{"lat": 6.509, "lng": 3.378}})
	sf := mamas.must(200, "GET", "/v1/storefront", nil)
	table := sf["catalogue_table"].(string)
	for _, col := range []string{"description", "category"} {
		if s, out := mamas.do("POST", "/v1/tables/"+table+"/columns", map[string]any{"name": col, "type": "text"}); s != 200 && s != 201 {
			t.Fatalf("a %s column: %d %v", col, s, out)
		}
	}
	cols := sf["catalogue_columns"].(map[string]any)
	cols["description"], cols["category"] = "description", "category"
	mamas.must(200, "PUT", "/v1/storefront", map[string]any{"slug": sf["slug"], "draft": sf["draft"], "catalogue_table": table, "catalogue_columns": cols})
	dodo := mamas.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Fried plantain", "price": 800, "available": true,
		"description": "Sweet ripe dodo, fried golden\nServed hot", "category": "Sides"}}, "Idempotency-Key", "dodo")["rows"].([]any)[0].(map[string]any)["id"]
	if s, m := mamas.rawPost(t, "/v1/storefront/catalogue/rows/"+jsonNum(dodo)+"/photo", "image/jpeg", photo(t)); s != 200 {
		t.Fatalf("photo: %d %v", s, m)
	}
	mamas.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	svcTable := mamas.must(201, "POST", "/v1/tables", map[string]any{"name": "services", "columns": []map[string]any{
		{"name": "name", "type": "text", "required": true}, {"name": "price", "type": "number"}, {"name": "minutes", "type": "integer"}}})["id"].(string)
	mamas.must(201, "POST", "/v1/tables/"+svcTable+"/rows", map[string]any{"row": map[string]any{"name": "Small chops tray", "price": "8000", "minutes": 60}}, "Idempotency-Key", "s1")
	every := []any{}
	for range 7 {
		every = append(every, []any{map[string]any{"open": "08:00", "close": "18:00"}})
	}
	mamas.must(200, "PUT", "/v1/storefront/bookings", map[string]any{"services_table": svcTable,
		"services_columns": map[string]any{"name": "name", "price": "price", "duration": "minutes"}, "availability": map[string]any{"days": every}})
	tpl, _ := templates.Default().Get("storefront-booking")
	def, err := tpl.Instantiate(map[string]any{}, "Bookings")
	if err != nil {
		t.Fatal(err)
	}
	publishFlow(t, mamas, string(def))
	mamas.must(200, "PUT", "/v1/storefront/actions/booking", map[string]any{"enabled": true, "payment": "none"})
	mamas.must(200, "POST", "/v1/storefront/publish", nil)

	// Ade Fashion in Ikeja, further away, closed now, not checked (only
	// its phone is verified).
	ade := w.marketShop(t, "Ade Fashion", "ade@ade.test", "ade-fashion", "Ikeja", "fashion", 6.601, 3.351, false,
		map[string]any{"name": "Ankara dress", "price": 12000, "available": true}, map[string]any{"name": "Lace top", "price": 9000, "available": true},
		map[string]any{"name": "Old stock", "price": 100, "available": false})
	adeID := tenantUUID(t, ade)

	// Bisi Bakes: listed, but its page is not published: none of its items.
	bisi := w.tenant(t, "Bisi Bakes", "bisi@bisi.test")
	bisi.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "bisi-bakes", "draft": map[string]any{"name": "Bisi Bakes", "hours": hoursOpen(true)}})
	bt := bisi.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "products"})["table_id"].(string)
	bisi.must(201, "POST", "/v1/tables/"+bt+"/rows", map[string]any{"row": map[string]any{"name": "Birthday cake", "price": 15000, "available": true}})
	bisi.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	bisi.must(200, "PUT", "/v1/settings/discover", map[string]any{"listed": true, "category": "food", "area": "Yaba", "hours": hoursOpen(true)})
	w.discoverTick(t)
	if st := bisi.must(200, "GET", "/v1/settings/discover", nil); st["shown"] != true {
		t.Fatalf("Bisi's listing: %v", st)
	}

	tolu, _ := w.personIn(t, "+2348031110041")
	bayo, _ := w.personIn(t, "+2348031110042")
	chidi, _ := w.personIn(t, "+2348031110043")
	ask := func() func() *client { // spread the reads over people (each one's search limit)
		i := 0
		people := []*client{tolu, bayo, chidi}
		return func() *client { i++; return people[i%len(people)] }
	}()

	// Everything: products and services of the published pages only, not
	// the unavailable one; with no place, those with a photo first.
	all, more := marketItems(t, ask(), "")
	if len(all) != 6 || more {
		t.Fatalf("every item: %v %v", marketNames(t, ask(), ""), more)
	}
	if first := all[0]["item"].(map[string]any); first["name"] != "Fried plantain" {
		t.Fatalf("those with a photo first: %v", first)
	}
	dodoOut, mamaOut := marketItem(all, "Fried plantain")
	photoOut, _ := dodoOut["photo"].(map[string]any)
	if dodoOut["kind"] != "product" || dodoOut["price_kobo"] != float64(80000) || dodoOut["line"] != "Sweet ripe dodo, fried golden" ||
		photoOut["320"] == nil || photoOut["800"] == nil || dodoOut["few_left"] != false || dodoOut["minutes"] != nil {
		t.Fatalf("a product: %v", dodoOut)
	}
	if mamaOut["name"] != "Mama's Kitchen" || mamaOut["area"] != "Yaba" || mamaOut["open_now"] != true || mamaOut["checked"] != true || mamaOut["km"] != nil {
		t.Fatalf("its business: %v", mamaOut)
	}
	if _, adeOut := marketItem(all, "Ankara dress"); adeOut["checked"] != false || adeOut["open_now"] != false || adeOut["id"] != adeID.String() {
		t.Fatalf("Ade: %v", adeOut)
	}
	svc, _ := marketItem(all, "Small chops tray")
	if svc["kind"] != "service" || svc["minutes"] != float64(60) || svc["price_kobo"] != float64(800000) || svc["next_free"] == nil {
		t.Fatalf("a service: %v", svc)
	}
	if next, err := time.Parse(time.RFC3339, svc["next_free"].(string)); err != nil || !next.After(time.Now()) || next.After(time.Now().Add(72*time.Hour)) {
		t.Fatalf("the next free time: %v %v", svc["next_free"], err)
	}
	for _, n := range []string{"Birthday cake", "Old stock"} {
		if x, _ := marketItem(all, n); x != nil {
			t.Fatalf("%s is in the market: %v", n, x)
		}
	}
	// The search and a profile say who is checked too.
	if r := discoverResults(t, ask(), map[string]any{"q": "Mama"}); len(r) != 1 || r[0]["checked"] != true {
		t.Fatalf("the search's shield: %v", r)
	}
	if p := ask().must(200, "GET", "/v1/discover/"+adeID.String(), nil); p["checked"] != false {
		t.Fatalf("a profile's shield: %v", p)
	}

	// Kind.
	if got := marketNames(t, ask(), "kind=service"); !sameNames(got, "Small chops tray") {
		t.Fatalf("services: %v", got)
	}
	if got := marketNames(t, ask(), "kind=product&sort=price_up"); !sameNames(got, "Fried plantain", "Chapman", "Jollof rice", "Lace top", "Ankara dress") {
		t.Fatalf("products by price up: %v", got)
	}
	ask().must(400, "POST", "/v1/discover/items", marketBody(t, "kind=rental"))
	// Words: an item's name (a plural finds it), description and category,
	// and its business's name.
	for q, want := range map[string][]string{"jollof": {"Jollof rice"}, "dresses": {"Ankara dress"}, "dodo": {"Fried plantain"},
		"sides": {"Fried plantain"}, "ade": {"Lace top", "Ankara dress"}, "chops": {"Small chops tray"}, "08031234567": {}} {
		if got := marketNames(t, ask(), "sort=price_up&q="+url.QueryEscape(q)); !sameNames(got, want...) {
			t.Fatalf("q=%s: %v", q, got)
		}
	}
	// Category, area, price range, delivery area, open now.
	if got := marketNames(t, ask(), "category=fashion&sort=price_down"); !sameNames(got, "Ankara dress", "Lace top") {
		t.Fatalf("fashion: %v", got)
	}
	ask().must(400, "POST", "/v1/discover/items", marketBody(t, "category=cakes"))
	if got := marketNames(t, ask(), "area=ikeja&sort=price_up"); !sameNames(got, "Lace top", "Ankara dress") {
		t.Fatalf("in Ikeja: %v", got)
	}
	if got := marketNames(t, ask(), "min_kobo=100000&max_kobo=900000&sort=price_up"); !sameNames(got, "Chapman", "Jollof rice", "Small chops tray", "Lace top") {
		t.Fatalf("between 1,000 and 9,000 naira: %v", got)
	}
	ask().must(400, "POST", "/v1/discover/items", marketBody(t, "min_kobo=-1"))
	if got := marketNames(t, ask(), "delivers_to=YABA&sort=price_up"); !sameNames(got, "Fried plantain", "Chapman", "Jollof rice") {
		t.Fatalf("delivered to Yaba: %v", got)
	}
	if got := marketNames(t, ask(), "delivers_to=Ikeja"); len(got) != 0 {
		t.Fatalf("delivered to Ikeja: %v", got)
	}
	if got := marketNames(t, ask(), "open_now=true&kind=product&sort=price_down"); !sameNames(got, "Jollof rice", "Chapman", "Fried plantain") {
		t.Fatalf("open now: %v", got)
	}
	// Near: how far, the nearest first by default; nearest needs a place.
	near, _ := marketItems(t, ask(), "near=6.600,3.350&kind=product")
	if len(near) != 5 || near[0]["business"].(map[string]any)["name"] != "Ade Fashion" || near[4]["business"].(map[string]any)["name"] != "Mama's Kitchen" {
		t.Fatalf("near Ikeja: %v", near)
	}
	if km := near[0]["business"].(map[string]any)["km"]; km == nil || km.(float64) > 1 {
		t.Fatalf("how far: %v", km)
	}
	if got := marketNames(t, ask(), "near=6.509,3.378&sort=price_down&kind=product"); !sameNames(got, "Ankara dress", "Lace top", "Jollof rice", "Chapman", "Fried plantain") {
		t.Fatalf("price down with a place: %v", got)
	}
	ask().must(400, "POST", "/v1/discover/items", marketBody(t, "near=91,3"))
	ask().must(400, "POST", "/v1/discover/items", marketBody(t, "sort=cheapest"))
	// A place is never in an address: the reads are POSTs.
	if st, _ := ask().do("GET", "/v1/discover/items?near=6.5,3.3", nil); st == 200 {
		t.Fatalf("GET items: %d", st)
	}
	if st, _ := ask().do("GET", "/v1/discover/home", nil); st == 200 {
		t.Fatalf("GET home: %d", st)
	}

	// A change to a shop shows after one sweep.
	mamas.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Moi moi", "price": 700, "available": true}}, "Idempotency-Key", "moi")
	mamas.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	if got := marketNames(t, ask(), "q=moi"); len(got) != 0 {
		t.Fatalf("before the sweep: %v", got)
	}
	w.discoverTick(t)
	if got := marketNames(t, ask(), "q=moi"); !sameNames(got, "Moi moi") {
		t.Fatalf("after the sweep: %v", got)
	}

	// A business the person reported never shows to them; others still
	// see it.
	tolu.must(202, "POST", "/v1/discover/"+adeID.String()+"/report", map[string]any{"reason": "other", "note": "Not what it says"})
	if got := marketNames(t, tolu, "category=fashion"); len(got) != 0 {
		t.Fatalf("reported, to the reporter: %v", got)
	}
	if got := marketNames(t, bayo, "category=fashion"); len(got) != 2 {
		t.Fatalf("reported, to another: %v", got)
	}

	// A suspended page leaves the market at once, and comes back.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefronts SET status = 'suspended', suspended_at = now(), status_before_suspension = status WHERE tenant_id = $1`, adeID); err != nil {
		t.Fatal(err)
	}
	if got := marketNames(t, ask(), "category=fashion"); len(got) != 0 {
		t.Fatalf("a suspended page: %v", got)
	}
	w.discoverTick(t)
	if got := marketNames(t, ask(), "category=fashion"); len(got) != 0 {
		t.Fatalf("a suspended page after the sweep: %v", got)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefronts SET status = 'published', suspended_at = NULL, status_before_suspension = NULL WHERE tenant_id = $1`, adeID); err != nil {
		t.Fatal(err)
	}
	w.discoverTick(t)
	if got := marketNames(t, bayo, "category=fashion"); len(got) != 2 {
		t.Fatalf("back: %v", got)
	}
	// A listing turned off leaves with its market.
	ade.must(200, "PUT", "/v1/settings/discover", map[string]any{"listed": false})
	if got := marketNames(t, bayo, "category=fashion"); len(got) != 0 {
		t.Fatalf("turned off: %v", got)
	}
	var left int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM market_items WHERE tenant_id = $1`, adeID).Scan(&left); err != nil || left != 0 {
		t.Fatalf("rows left: %d %v", left, err)
	}
	ade.must(200, "PUT", "/v1/settings/discover", map[string]any{"default": true})

	// The first screen in Yaba: Food's row (3 or more products, at most 3
	// from one business), Book, and
	// Mama's open near; in Ikeja Fashion has only 2 products, so no row,
	// and Ade is closed: nothing, so anywhere.
	home := ask().must(200, "POST", "/v1/discover/home", marketBody(t, "area=Yaba&near=6.509,3.378"))
	rows := home["rows"].([]any)
	if home["scope"] != "area" || home["area"] != "Yaba" || len(rows) != 1 {
		t.Fatalf("home in Yaba: %v", home)
	}
	food := rows[0].(map[string]any)
	if food["key"] != "food" || food["name"] != "Food and drinks" || len(food["items"].([]any)) != 3 {
		t.Fatalf("the food row: %v", food)
	}
	book := home["book"].([]any)
	if len(book) != 1 || book[0].(map[string]any)["item"].(map[string]any)["name"] != "Small chops tray" {
		t.Fatalf("the book row: %v", book)
	}
	open := home["open_near"].([]any)
	if len(open) != 2 || open[0].(map[string]any)["name"] != "Mama's Kitchen" || open[0].(map[string]any)["checked"] != true {
		t.Fatalf("open near: %v", open)
	}
	if open[1].(map[string]any)["name"] != "Bisi Bakes" {
		t.Fatalf("open near, those with no place after: %v", open)
	}
	home = ask().must(200, "POST", "/v1/discover/home", marketBody(t, "area=Ikeja"))
	if home["scope"] != "anywhere" || home["area"] != nil || len(home["rows"].([]any)) != 1 || len(home["book"].([]any)) != 1 {
		t.Fatalf("nothing in Ikeja, so anywhere: %v", home)
	}
	ask().must(400, "POST", "/v1/discover/home", map[string]any{"near": "1"})

	// Pages of 20.
	bulk := []map[string]any{}
	for i := range 23 {
		bulk = append(bulk, map[string]any{"name": fmt.Sprintf("Rice bag %02d", i), "price": 1000 + i, "available": true})
	}
	w.marketShop(t, "Bulk Store", "bulk@bulk.test", "bulk-store", "Surulere", "wholesale", 6.5, 3.36, true, bulk...)
	w.discoverTick(t)
	page, more := marketItems(t, ask(), "category=wholesale&sort=price_up")
	if len(page) != 20 || !more || page[0]["item"].(map[string]any)["name"] != "Rice bag 00" {
		t.Fatalf("the first page: %d %v", len(page), more)
	}
	page, more = marketItems(t, ask(), "category=wholesale&sort=price_up&offset=20")
	if len(page) != 3 || more || page[0]["item"].(map[string]any)["name"] != "Rice bag 20" {
		t.Fatalf("the second page: %d %v", len(page), more)
	}
	ask().must(400, "POST", "/v1/discover/items", marketBody(t, "offset=201"))
	// Wholesale has 23 from one business: its row anywhere has 3.
	home = ask().must(200, "POST", "/v1/discover/home", nil)
	found := false
	for _, r := range home["rows"].([]any) {
		if r := r.(map[string]any); r["key"] == "wholesale" {
			found = len(r["items"].([]any)) == 3
		}
	}
	if !found || home["scope"] != "anywhere" {
		t.Fatalf("the wholesale row: %v", home)
	}
}
