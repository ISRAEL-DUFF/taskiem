package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/webauthn"

	"github.com/israel-duff/taskiem/api"
)

// ratingWorld is the market's shop with people who chat with it.
type ratingWorld struct {
	*doorShopWorld
	items map[string]string // the shop's item ids by name
}

func newRatingWorld(t *testing.T) *ratingWorld {
	t.Helper()
	w := newDoorShopWorld(t)
	w.owner.must(200, "PUT", "/v1/business-profile", map[string]any{"area": "Yaba", "categories": []string{"food"}})
	w.owner.must(200, "PUT", "/v1/settings/discover", map[string]any{"location": map[string]any{"lat": 6.509, "lng": 3.378}})
	w.discoverTick(t)
	return &ratingWorld{doorShopWorld: w, items: map[string]string{}}
}

// chatOf opens c's chat with the shop, and learns the shop's items.
func (w *ratingWorld) chatOf(t *testing.T, c *client) string {
	t.Helper()
	id := c.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	for _, x := range c.must(200, "GET", "/v1/me/chats/"+id+"/shop", nil)["items"].([]any) {
		w.items[x.(map[string]any)["name"].(string)] = x.(map[string]any)["id"].(string)
	}
	return id
}

// order places an order in c's chat (names, two of each) and answers its
// reference, once the business has it.
func (w *ratingWorld) order(t *testing.T, c *client, chat, key string, names ...string) string {
	t.Helper()
	lines := []any{}
	for _, n := range names {
		lines = append(lines, map[string]any{"item_id": w.items[n], "quantity": 2})
	}
	o := c.must(201, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": lines, "fulfilment": "pickup"}, "Idempotency-Key", key)["order"].(map[string]any)
	if err := w.srv.Orders.Drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	return o["reference"].(string)
}

// sql runs a statement as the admin.
func (w *ratingWorld) sql(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), q, args...); err != nil {
		t.Fatal(err)
	}
}

func (w *ratingWorld) delivered(t *testing.T, ref string) {
	t.Helper()
	w.sql(t, `UPDATE storefront_orders SET status = 'completed' WHERE reference = $1`, ref)
}

func rateBody(business int, words string, stars ...any) map[string]any {
	items := []any{}
	for i := 0; i+1 < len(stars); i += 2 {
		items = append(items, map[string]any{"item_id": stars[i], "stars": stars[i+1]})
	}
	return map[string]any{"items": items, "business_stars": business, "words": words}
}

func itemStars(r map[string]any) map[string]any {
	out := map[string]any{}
	for _, x := range r["items"].([]any) {
		it := x.(map[string]any)
		out[it["name"].(string)] = it["stars"]
	}
	return out
}

// Ratings (taskiem-for-everyone §10.1, step 5): only after an order of
// one's own was delivered; one rating per order, a second changing it, and
// no change after 30 days; averages in the market's tiles, an item's page,
// Discover's search and profile only from 3 ratings; reviews with the
// first name and initial; the business sees no name for stars alone and
// never the order; a reported rating is hidden while Taskiem's review
// queue looks, then kept (shown) or removed; and the rating is taken even
// from a person the business blocked.
func TestRatings(t *testing.T) {
	ctx := context.Background()
	w := newRatingWorld(t)
	tolu, _ := w.personIn(t, "+2348031110061")
	bayo, _ := w.personIn(t, "+2348031110062")
	tChat, bChat := w.chatOf(t, tolu), w.chatOf(t, bayo)
	jollof, chapman := w.items["Jollof rice"], w.items["Chapman"]
	path := func(chat, ref string) string { return "/v1/me/chats/" + chat + "/ratings/" + ref }

	// Not delivered yet: nothing to rate.
	ref1 := w.order(t, tolu, tChat, "r1", "Jollof rice", "Chapman")
	got := tolu.must(200, "GET", path(tChat, ref1), nil)
	if got["can_rate"] != false || !strings.Contains(got["closed"].(string), "delivered") || len(got["items"].([]any)) != 2 || got["shown_as"] != "Tolu A." {
		t.Fatalf("an order not delivered: %v", got)
	}
	tolu.must(409, "POST", path(tChat, ref1), rateBody(5, "", jollof, 5))
	// Someone else's order: as if there were none.
	bayo.must(404, "GET", path(bChat, ref1), nil)
	bayo.must(404, "POST", path(bChat, ref1), rateBody(1, "", jollof, 1))

	w.delivered(t, ref1)
	var completed bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT completed_at IS NOT NULL FROM storefront_orders WHERE reference = $1`, ref1).Scan(&completed); err != nil || !completed {
		t.Fatalf("completed_at: %v %v", completed, err)
	}
	if got = tolu.must(200, "GET", path(tChat, ref1), nil); got["can_rate"] != true || got["business"] != "Mama's Kitchen" {
		t.Fatalf("a delivered order: %v", got)
	}
	tolu.must(400, "POST", path(tChat, ref1), rateBody(0, "Nice", jollof, 0))
	tolu.must(400, "POST", path(tChat, ref1), rateBody(6, ""))
	tolu.must(400, "POST", path(tChat, ref1), rateBody(5, strings.Repeat("a", 501)))
	tolu.must(409, "POST", path(tChat, ref1), rateBody(5, "", "not-on-it", 4))
	got = tolu.must(201, "POST", path(tChat, ref1), rateBody(5, "Big portion, still hot", jollof, 5, chapman, 4))
	if s := itemStars(got); s["Jollof rice"] != float64(5) || s["Chapman"] != float64(4) || got["business_stars"] != float64(5) || got["change_until"] == nil {
		t.Fatalf("rated: %v", got)
	}
	if w.audits(t, "customer.rate", personID(t, tolu)) != 1 {
		t.Fatalf("giving a rating is audited, reading it is not")
	}
	// A second POST changes it: still one rating, one row per item.
	got = tolu.must(200, "POST", path(tChat, ref1), rateBody(5, "Big portion, still hot", jollof, 4))
	if s := itemStars(got); s["Jollof rice"] != float64(4) || s["Chapman"] != nil {
		t.Fatalf("changed: %v", got)
	}
	var ratings, items int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM order_ratings), (SELECT count(*) FROM order_rating_items)`).Scan(&ratings, &items); err != nil || ratings != 1 || items != 1 {
		t.Fatalf("one rating, one item: %d %d %v", ratings, items, err)
	}

	// Under 3 ratings: no stars anywhere.
	w.discoverTick(t)
	tiles, _ := marketItems(t, tolu, "kind=product")
	if x, _ := marketItem(tiles, "Jollof rice"); x == nil || x["rating_avg"] != nil || x["rating_count"] != nil {
		t.Fatalf("one rating shows: %v", tiles)
	}

	// Two more: 4, 5 and 3 for the jollof (4.0 from 3); the business's 5, 4, 3.
	ref2 := w.order(t, tolu, tChat, "r2", "Jollof rice")
	ref3 := w.order(t, bayo, bChat, "r3", "Jollof rice")
	w.delivered(t, ref2)
	w.delivered(t, ref3)
	tolu.must(201, "POST", path(tChat, ref2), rateBody(4, "Tasty, a little too much pepper", jollof, 5))
	// Blocked by the business: the rating is still taken.
	thread := w.threadOf(t, personID(t, bayo))
	w.owner.must(204, "POST", "/v1/customer-chats/"+thread+"/block", nil)
	bayo.must(201, "POST", path(bChat, ref3), rateBody(3, "", jollof, 3))
	w.owner.must(204, "DELETE", "/v1/customer-chats/"+thread+"/block", nil)

	w.discoverTick(t)
	tiles, _ = marketItems(t, tolu, "kind=product")
	x, _ := marketItem(tiles, "Jollof rice")
	if x == nil || x["rating_avg"] != float64(4) || x["rating_count"] != float64(3) {
		t.Fatalf("the jollof's tile: %v", x)
	}
	if c, _ := marketItem(tiles, "Chapman"); c == nil || c["rating_avg"] != nil {
		t.Fatalf("the chapman has no ratings now: %v", c)
	}
	page := itemPage(t, tolu, w.biz.String(), "product", jollof)
	item, biz := page["item"].(map[string]any), page["business"].(map[string]any)
	reviews, _ := item["reviews"].([]any)
	if item["rating_avg"] != float64(4) || item["rating_count"] != float64(3) || len(reviews) != 2 || biz["rating_avg"] != float64(4) || biz["rating_count"] != float64(3) {
		t.Fatalf("the item's page: %v %v", item, biz)
	}
	if r := reviews[0].(map[string]any); r["name"] != "Tolu A." || r["words"] != "Tasty, a little too much pepper" || r["stars"] != float64(5) || r["date"] == nil {
		t.Fatalf("the newest review: %v", reviews)
	}
	found := tolu.must(200, "POST", "/v1/discover/search", map[string]any{"q": "Mama"})["results"].([]any)
	if len(found) != 1 || found[0].(map[string]any)["rating_avg"] != float64(4) || found[0].(map[string]any)["rating_count"] != float64(3) {
		t.Fatalf("the search: %v", found)
	}
	if p := tolu.must(200, "GET", "/v1/discover/"+w.biz.String(), nil); p["rating_avg"] != float64(4) {
		t.Fatalf("the profile: %v", p)
	}

	// The business: stars, words and the day; a name only with words, and
	// never the order.
	list := w.owner.must(200, "GET", "/v1/ratings", nil)
	rs := list["ratings"].([]any)
	if list["rating_avg"] != float64(4) || list["rating_count"] != float64(3) || len(rs) != 3 {
		t.Fatalf("the business's ratings: %v", list)
	}
	raw, _ := json.Marshal(list)
	for _, leak := range []string{ref1, ref2, ref3, "reference", "person"} {
		if strings.Contains(string(raw), leak) {
			t.Fatalf("the business's ratings name %q: %s", leak, raw)
		}
	}
	var bayoRating, toluSecond string
	for _, x := range rs {
		r := x.(map[string]any)
		switch r["words"] {
		case nil:
			if r["name"] != nil || r["stars"] != float64(3) {
				t.Fatalf("stars alone: %v", r)
			}
			bayoRating = r["id"].(string)
		case "Tasty, a little too much pepper":
			if r["name"] != "Tolu A." {
				t.Fatalf("words with their name: %v", r)
			}
			toluSecond = r["id"].(string)
		}
	}

	// Reported: hidden while Taskiem looks, from the tile and the page.
	w.owner.must(400, "POST", "/v1/ratings/"+bayoRating+"/report", map[string]any{"reason": ""})
	w.owner.must(404, "POST", "/v1/ratings/00000000-0000-0000-0000-000000000000/report", map[string]any{"reason": "Abusive"})
	if r := w.owner.must(200, "POST", "/v1/ratings/"+bayoRating+"/report", map[string]any{"reason": "Not about this order"}); r["review"] != "pending" {
		t.Fatalf("reported: %v", r)
	}
	w.owner.must(200, "POST", "/v1/ratings/"+bayoRating+"/report", map[string]any{"reason": "Not about this order"})
	w.owner.must(200, "POST", "/v1/ratings/"+toluSecond+"/report", map[string]any{"reason": "Abusive"})
	w.discoverTick(t)
	tiles, _ = marketItems(t, tolu, "kind=product")
	if x, _ := marketItem(tiles, "Jollof rice"); x["rating_avg"] != nil {
		t.Fatalf("reported ratings still count: %v", x)
	}
	if page = itemPage(t, tolu, w.biz.String(), "product", jollof); page["item"].(map[string]any)["reviews"] != nil {
		t.Fatalf("reviews under 3 shown ratings: %v", page["item"])
	}
	var review string
	var ids int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text, jsonb_array_length(detail -> 'ratings') FROM storefront_reviews WHERE tenant_id = $1 AND kind = 'ratings' AND status = 'pending'`,
		w.biz).Scan(&review, &ids); err != nil || ids != 2 {
		t.Fatalf("one review of the two reports: %d %v", ids, err)
	}

	// Taskiem keeps them: shown again. A kept rating is not reported again.
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	op, a := enrolOperator(t, w.world, "reviewer@taskiem.test")
	detail := op.must(200, "GET", "/v1/ops/storefront-reviews/"+review, nil)
	if len(detail["ratings"].([]any)) != 2 {
		t.Fatalf("the reviewer's view: %v", detail["ratings"])
	}
	op.must(200, "POST", "/v1/ops/storefront-reviews/"+review+"/approve", map[string]any{"note": "",
		"step_up": op.stepUp(a, "ops.storefront.review", review+"/approve")})
	w.discoverTick(t)
	tiles, _ = marketItems(t, tolu, "kind=product")
	if x, _ := marketItem(tiles, "Jollof rice"); x["rating_avg"] != float64(4) {
		t.Fatalf("kept ratings count again: %v", x)
	}
	w.owner.must(409, "POST", "/v1/ratings/"+bayoRating+"/report", map[string]any{"reason": "Again"})

	// Reported again (a new rating) and removed: gone for good.
	ref4 := w.order(t, bayo, bChat, "r4", "Jollof rice")
	w.delivered(t, ref4)
	bayo.must(201, "POST", path(bChat, ref4), rateBody(1, "Rubbish words", jollof, 1))
	var badID string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT r.id::text FROM order_ratings r JOIN storefront_orders o ON o.id = r.order_id WHERE o.reference = $1`, ref4).Scan(&badID); err != nil {
		t.Fatal(err)
	}
	w.owner.must(200, "POST", "/v1/ratings/"+badID+"/report", map[string]any{"reason": "Abusive"})
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM storefront_reviews WHERE tenant_id = $1 AND kind = 'ratings' AND status = 'pending'`, w.biz).Scan(&review); err != nil {
		t.Fatal(err)
	}
	op.must(200, "POST", "/v1/ops/storefront-reviews/"+review+"/reject", map[string]any{"note": "Abusive words",
		"step_up": op.stepUp(a, "ops.storefront.review", review+"/reject")})
	w.discoverTick(t)
	page = itemPage(t, tolu, w.biz.String(), "product", jollof)
	for _, r := range page["item"].(map[string]any)["reviews"].([]any) {
		if r.(map[string]any)["words"] == "Rubbish words" {
			t.Fatalf("a removed rating shows: %v", r)
		}
	}
	if page["item"].(map[string]any)["rating_count"] != float64(3) {
		t.Fatalf("a removed rating counts: %v", page["item"])
	}
	for _, x := range w.owner.must(200, "GET", "/v1/ratings", nil)["ratings"].([]any) {
		if r := x.(map[string]any); r["id"] == badID && r["review"] != "removed" {
			t.Fatalf("the business sees it removed: %v", r)
		}
	}

	// Two more reported: one removed, the other kept, in one decision.
	var two []string
	for _, x := range []struct{ key, words string }{{"r6", "Bad words here"}, {"r7", "It came cold"}} {
		ref := w.order(t, bayo, bChat, x.key, "Jollof rice")
		w.delivered(t, ref)
		bayo.must(201, "POST", path(bChat, ref), rateBody(2, x.words, jollof, 2))
		var id string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT r.id::text FROM order_ratings r JOIN storefront_orders o ON o.id = r.order_id WHERE o.reference = $1`, ref).Scan(&id); err != nil {
			t.Fatal(err)
		}
		w.owner.must(200, "POST", "/v1/ratings/"+id+"/report", map[string]any{"reason": "Abusive"})
		two = append(two, id)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM storefront_reviews WHERE tenant_id = $1 AND kind = 'ratings' AND status = 'pending'`, w.biz).Scan(&review); err != nil {
		t.Fatal(err)
	}
	one := func(want int, decision string, remove ...string) {
		t.Helper()
		op.must(want, "POST", "/v1/ops/storefront-reviews/"+review+"/"+decision, map[string]any{"note": "Words", "remove": remove, "step_up": op.stepUp(a, "ops.storefront.review", review+"/"+decision)})
	}
	one(422, "approve", badID) // not of this review
	one(422, "reject", two[0])
	one(200, "approve", two[0])
	left := map[string]any{}
	for _, x := range w.owner.must(200, "GET", "/v1/ratings", nil)["ratings"].([]any) {
		left[x.(map[string]any)["id"].(string)] = x.(map[string]any)["review"]
	}
	if left[two[0]] != "removed" || left[two[1]] != "kept" {
		t.Fatalf("one removed, one kept: %v", left)
	}

	// After 30 days a rating cannot be changed.
	w.sql(t, `UPDATE order_ratings SET created_at = now() - interval '31 days' WHERE order_id = (SELECT id FROM storefront_orders WHERE reference = $1)`, ref1)
	if e := tolu.must(409, "POST", path(tChat, ref1), rateBody(1, "", jollof, 1)); !strings.Contains(e["error"].(string), "30 days") {
		t.Fatalf("a change after 30 days: %v", e)
	}
	if got = tolu.must(200, "GET", path(tChat, ref1), nil); got["can_rate"] != false || itemStars(got)["Jollof rice"] != float64(4) {
		t.Fatalf("an old rating: %v", got)
	}
	// An order delivered over 30 days ago cannot be rated at all.
	ref5 := w.order(t, tolu, tChat, "r5", "Chapman")
	w.delivered(t, ref5)
	w.sql(t, `UPDATE storefront_orders SET completed_at = now() - interval '31 days' WHERE reference = $1`, ref5)
	tolu.must(409, "POST", path(tChat, ref5), rateBody(5, "", chapman, 5))
}

// The ask (taskiem-for-everyone §10.1): a rate card in the person's chat a
// day after an order was delivered or a booking took place, once; never
// for a booking cancelled or a no-show, nor before the day; and the card
// says "You rated it" with the stars and Change once rated.
func TestRatingAsk(t *testing.T) {
	ctx := context.Background()
	w := newRatingWorld(t)
	tolu, _ := w.personIn(t, "+2348031110071")
	chat := w.chatOf(t, tolu)
	ref := w.order(t, tolu, chat, "a1", "Jollof rice", "Chapman")
	booked := w.order(t, tolu, chat, "a2", "Chapman")
	noShow := w.order(t, tolu, chat, "a3", "Chapman")
	cancelled := w.order(t, tolu, chat, "a4", "Chapman")
	// Three made bookings, by hand: one that went ahead, one a no-show,
	// one cancelled; all started two days ago.
	for ref, status := range map[string]string{booked: "accepted", noShow: "no_show", cancelled: "cancelled"} {
		w.sql(t, `UPDATE storefront_orders SET kind = 'booking', status = $2, service_id = 'svc-1', service_name = 'Hair braiding',
			starts_at = now() - interval '2 days', ends_at = now() - interval '2 days' + interval '1 hour' WHERE reference = $1`, ref, status)
	}
	cards := func() []map[string]any {
		t.Helper()
		var out []map[string]any
		for _, m := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any) {
			if c, ok := m.(map[string]any)["card"].(map[string]any); ok && c["type"] == "rate" {
				out = append(out, c)
			}
		}
		return out
	}
	tick := func() {
		t.Helper()
		if err := w.srv.RatingAsksTick(ctx); err != nil {
			t.Fatal(err)
		}
	}

	// Delivered just now: not yet; a day later the card, once.
	w.delivered(t, ref)
	tick()
	if c := cards(); len(c) != 1 || c[0]["reference"] != booked || c[0]["title"] != "How was your booking?" {
		t.Fatalf("before the day, only the booking that went ahead: %v", c)
	}
	w.sql(t, `UPDATE storefront_orders SET completed_at = now() - interval '25 hours' WHERE reference = $1`, ref)
	tick()
	tick()
	c := cards()
	if len(c) != 2 {
		t.Fatalf("asked %d times: %v", len(c), c)
	}
	card := c[1]
	if card["reference"] != ref || card["title"] != "How was your order?" || card["line"] != ref+" · Jollof rice, Chapman" || card["rated"] != nil {
		t.Fatalf("the card: %v", card)
	}
	// The business's copy of the chat has it too, without "rated".
	thread := w.threadOf(t, personID(t, tolu))
	bm := w.owner.must(200, "GET", "/v1/customer-chats/"+thread+"/messages", nil)["messages"].([]any)
	if last := bm[len(bm)-1].(map[string]any); last["card"].(map[string]any)["type"] != "rate" {
		t.Fatalf("the business's copy: %v", last)
	}
	var asked int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM storefront_orders WHERE reference = ANY ($1) AND rating_asked_at IS NOT NULL`,
		[]string{noShow, cancelled}).Scan(&asked); err != nil || asked != 0 {
		t.Fatalf("a no-show or a cancelled booking asked: %d %v", asked, err)
	}

	// Rated: You rated it, with Change for 30 days.
	tolu.must(201, "POST", "/v1/me/chats/"+chat+"/ratings/"+ref, rateBody(0, "", w.items["Jollof rice"], 5, w.items["Chapman"], 4))
	card = cards()[1]
	if r, _ := card["rated"].(map[string]any); r == nil || r["stars"] != float64(5) || r["change"] != true {
		t.Fatalf("you rated it: %v", card)
	}
	w.sql(t, `UPDATE order_ratings SET created_at = now() - interval '31 days'`)
	if r := cards()[1]["rated"].(map[string]any); r["change"] != false {
		t.Fatalf("Change after 30 days: %v", r)
	}
	// Never asked again, whatever happens to the order after.
	w.sql(t, `UPDATE storefront_orders SET status = 'accepted' WHERE reference = $1`, ref)
	w.delivered(t, ref)
	w.sql(t, `UPDATE storefront_orders SET completed_at = now() - interval '25 hours' WHERE reference = $1`, ref)
	tick()
	if n := len(cards()); n != 2 {
		t.Fatalf("asked again: %d", n)
	}
}

// The review's fixes (PR #289): only an order or a booking is asked about
// or rated (never an enquiry, a quote, tickets…); a size's stars reach its
// product's tile and page; a kept rating changed is shown and open to a
// report again, a removed one cannot be changed (nor its card offer
// Change); and the business's count is of the ratings its average is of.
func TestRatingFixes(t *testing.T) {
	ctx := context.Background()
	w := newRatingWorld(t)
	// The catalogue takes sizes: an Ankara top in S and M.
	sf := w.owner.must(200, "GET", "/v1/storefront", nil)
	table := sf["catalogue_table"].(string)
	cols := sf["catalogue_columns"].(map[string]any)
	for _, col := range []string{"variant_of", "variant", "choices"} {
		if s, out := w.owner.do("POST", "/v1/tables/"+table+"/columns", map[string]any{"name": col, "type": "text"}); s != 200 && s != 201 {
			t.Fatalf("a %s column: %d %v", col, s, out)
		}
		cols[col] = col
	}
	w.owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": sf["slug"], "draft": sf["draft"], "catalogue_table": table, "catalogue_columns": cols})
	top := rowID(w.owner.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Ankara top", "price": 9000, "available": true,
		"choices": `[{"name":"Size","values":["S","M"]}]`}}, "Idempotency-Key", "top"))
	for _, z := range []string{"S", "M"} {
		w.owner.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Ankara top " + z, "price": 9000, "available": true,
			"variant_of": top, "variant": `{"Size":"` + z + `"}`}}, "Idempotency-Key", "top-"+z)
	}
	w.owner.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	w.owner.must(200, "POST", "/v1/storefront/publish", nil)
	w.discoverTick(t)
	path := func(chat, ref string) string { return "/v1/me/chats/" + chat + "/ratings/" + ref }

	// Three people order the top in M and rate it 5, 4 and 3: the
	// product's tile and page show 4.0 from 3, with the reviews.
	var people []*client
	var chats, refs []string
	for i, number := range []string{"+2348031110081", "+2348031110082", "+2348031110083"} {
		c, _ := w.personIn(t, number)
		chat := w.chatOf(t, c)
		sizeM := ""
		for _, x := range itemPage(t, c, w.biz.String(), "product", top)["item"].(map[string]any)["sizes"].([]any) {
			if z := x.(map[string]any); z["variant"].(map[string]any)["Size"] == "M" {
				sizeM = z["id"].(string)
			}
		}
		if sizeM == "" {
			t.Fatalf("no size M")
		}
		o := c.must(201, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": []any{map[string]any{"item_id": sizeM, "quantity": 1}}, "fulfilment": "pickup"},
			"Idempotency-Key", fmt.Sprintf("size-%d", i))["order"].(map[string]any)
		if err := w.srv.Orders.Drain(ctx); err != nil {
			t.Fatal(err)
		}
		ref := o["reference"].(string)
		w.delivered(t, ref)
		view := c.must(200, "GET", path(chat, ref), nil)
		items := view["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["item_id"] != top || items[0].(map[string]any)["name"] != "Ankara top" {
			t.Fatalf("a size is rated as its product: %v", view)
		}
		c.must(201, "POST", path(chat, ref), rateBody(5-i, fmt.Sprintf("Fits well %d", i), top, 5-i))
		people, chats, refs = append(people, c), append(chats, chat), append(refs, ref)
	}
	var underSize int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM order_rating_items WHERE item_id <> $1`, top).Scan(&underSize); err != nil || underSize != 0 {
		t.Fatalf("stars saved under a size: %d %v", underSize, err)
	}
	w.discoverTick(t)
	tiles, _ := marketItems(t, people[0], "kind=product&q=ankara")
	if x, _ := marketItem(tiles, "Ankara top"); x == nil || x["rating_avg"] != float64(4) || x["rating_count"] != float64(3) {
		t.Fatalf("the product's tile: %v", tiles)
	}
	item := itemPage(t, people[0], w.biz.String(), "product", top)["item"].(map[string]any)
	if reviews, _ := item["reviews"].([]any); item["rating_avg"] != float64(4) || item["rating_count"] != float64(3) || len(reviews) != 3 {
		t.Fatalf("the product's page: %v", item)
	}

	// The business's count is of the ratings with its stars: one more
	// rating of the item alone leaves it 3 (4.0), as the market's.
	ref4 := w.order(t, people[0], chats[0], "items-only", "Jollof rice")
	w.delivered(t, ref4)
	people[0].must(201, "POST", path(chats[0], ref4), rateBody(0, "", w.items["Jollof rice"], 1))
	if l := w.owner.must(200, "GET", "/v1/ratings", nil); l["rating_avg"] != float64(4) || l["rating_count"] != float64(3) || len(l["ratings"].([]any)) != 4 {
		t.Fatalf("the business's average and count: %v", l)
	}

	// Kept by Taskiem, then changed: shown as a new rating, and open to a
	// report again.
	idOf := func(ref string) string {
		var id string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT r.id::text FROM order_ratings r JOIN storefront_orders o ON o.id = r.order_id WHERE o.reference = $1`, ref).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	kept, removed := idOf(refs[0]), idOf(refs[1])
	w.sql(t, `UPDATE order_ratings SET review = 'kept', report_reason = 'Abusive', reported_by = 'x', reported_at = now(), reviewed_at = now() WHERE id = $1`, kept)
	w.owner.must(409, "POST", "/v1/ratings/"+kept+"/report", map[string]any{"reason": "Again"})
	people[0].must(200, "POST", path(chats[0], refs[0]), rateBody(1, "Now rude words", top, 1))
	var review *string
	var reportedAt *time.Time
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT review, reported_at FROM order_ratings WHERE id = $1`, kept).Scan(&review, &reportedAt); err != nil || review != nil || reportedAt != nil {
		t.Fatalf("a kept rating changed keeps its review: %v %v %v", review, reportedAt, err)
	}
	if r := w.owner.must(200, "POST", "/v1/ratings/"+kept+"/report", map[string]any{"reason": "Abusive"}); r["review"] != "pending" {
		t.Fatalf("a changed rating reported again: %v", r)
	}
	// Reported and waiting: changed, it stays hidden until Taskiem decides.
	people[0].must(200, "POST", path(chats[0], refs[0]), rateBody(2, "Changed while reported", top, 2))
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT review FROM order_ratings WHERE id = $1`, kept).Scan(&review); err != nil || review == nil || *review != "pending" {
		t.Fatalf("a pending rating changed leaves the queue: %v %v", review, err)
	}

	// Removed by Taskiem: it cannot be changed, and its card offers no
	// Change.
	w.sql(t, `UPDATE order_ratings SET review = 'removed', report_reason = 'Abusive', reported_by = 'x', reported_at = now(), reviewed_at = now() WHERE id = $1`, removed)
	if e := people[1].must(409, "POST", path(chats[1], refs[1]), rateBody(5, "Nice now", top, 5)); !strings.Contains(e["error"].(string), "Taskiem removed this rating") {
		t.Fatalf("a removed rating changed: %v", e)
	}
	if v := people[1].must(200, "GET", path(chats[1], refs[1]), nil); v["can_rate"] != false || v["removed"] != true {
		t.Fatalf("a removed rating's view: %v", v)
	}
	if err := w.srv.RatingAsksTick(ctx); err != nil {
		t.Fatal(err)
	}
	w.sql(t, `UPDATE storefront_orders SET completed_at = now() - interval '25 hours' WHERE reference = $1`, refs[1])
	if err := w.srv.RatingAsksTick(ctx); err != nil {
		t.Fatal(err)
	}
	// Rated already (from its own card, phase 6): never asked again; the
	// order's card says it is rated, with no Rate of its own.
	var asked bool
	var order map[string]any
	for _, m := range people[1].must(200, "GET", "/v1/me/chats/"+chats[1]+"/messages", nil)["messages"].([]any) {
		c, ok := m.(map[string]any)["card"].(map[string]any)
		switch {
		case ok && c["type"] == "rate" && c["reference"] == refs[1]:
			asked = true
		case ok && c["type"] == "order" && c["reference"] == refs[1]:
			order, _ = c["order"].(map[string]any)
		}
	}
	if asked || order == nil || order["rated"] != true || order["can_rate"] != nil {
		t.Fatalf("a rated order asked again, or its card: %v %v", asked, order)
	}

	// Not a purchase: never asked about, and not rated through the API.
	for _, kind := range []string{"enquiry", "callback", "quote", "trade", "hire", "space", "tickets", "class"} {
		ref := w.order(t, people[2], chats[2], "kind-"+kind, "Chapman")
		w.sql(t, `UPDATE storefront_orders SET kind = $2, status = 'completed' WHERE reference = $1`, ref, kind)
		w.sql(t, `UPDATE storefront_orders SET completed_at = now() - interval '25 hours' WHERE reference = $1`, ref)
		if err := w.srv.RatingAsksTick(ctx); err != nil {
			t.Fatal(err)
		}
		var asked bool
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT rating_asked_at IS NOT NULL FROM storefront_orders WHERE reference = $1`, ref).Scan(&asked); err != nil || asked {
			t.Fatalf("a %s asked about: %v %v", kind, asked, err)
		}
		people[2].must(404, "GET", path(chats[2], ref), nil)
		people[2].must(404, "POST", path(chats[2], ref), rateBody(5, "", w.items["Chapman"], 5))
	}
}
