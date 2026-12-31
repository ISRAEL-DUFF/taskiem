//go:build e2e

package api_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// answerLines is a question's answer in full.
func answerLines(v map[string]any) string {
	a, _ := v["answer"].(map[string]any)
	lines, _ := a["lines"].([]any)
	return strings.Trim(fmt.Sprint(lines...), "[]")
}

func (g *voiceRig) one(t *testing.T, q string, args ...any) string {
	t.Helper()
	var out string
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&out); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return out
}

// saidWants says each sentence and checks what came of it: its state, its
// action, and words that must be in what is shown.
type saidWants struct {
	say, state, action string
	has                []string
}

func (g *voiceRig) wants(t *testing.T, list []saidWants) {
	t.Helper()
	for _, x := range list {
		v := g.say(t, g.owner, x.say)
		text := saidText(v) + "\n" + answerLines(v)
		if v["state"] != x.state || x.action != "" && v["action"] != x.action {
			t.Errorf("%q: %v/%v, want %s/%s: %s", x.say, v["state"], v["action"], x.state, x.action, text)
			continue
		}
		for _, h := range x.has {
			if !strings.Contains(text, h) {
				t.Errorf("%q: no %q in %s", x.say, h, text)
			}
		}
	}
}

// Products by voice (VT6): a price by how much it changes, one of several
// asked with each one's own new price, and nothing changed before the tap.
func TestVoiceProducts(t *testing.T) {
	g := saidShop(t, "ada@voiceproducts.test")
	o := g.owner
	price := func(name string) string {
		return fmt.Sprint(itemsByName(t, o.must(200, "GET", "/v1/stock", nil))[name]["price_kobo"])
	}
	v := g.say(t, o, "increase the price of rice by 2,000")
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "from ₦45,000 to ₦47,000") || price("Rice") != "4.5e+06" {
		t.Fatalf("by 2,000: %v %s, now %s", v["state"], saidText(v), price("Rice"))
	}
	if v = g.answer(t, v, "yes"); price("Rice") != "4.7e+06" {
		t.Fatalf("after the tap: %s %v", price("Rice"), v)
	}
	g.wants(t, []saidWants{
		{"rice has gone up by 3k", "waiting", "products.price", []string{"to ₦50,000"}},
		{"do 10 percent discount on indomie", "waiting", "products.price", []string{"to ₦8,100"}},
		{"take 500 naira off indomie", "waiting", "products.price", []string{"to ₦8,500"}},
		{"reduce the price of garri by 5,000", "unsorted", "products.price", []string{"is ₦800 now", "What should it be"}},
		{"increase all my prices by 10 percent", "answered", "products.price", []string{"one price at a time"}},
		{"change the price of yam to 2,000", "unsorted", "products.price", []string{"yam"}},
		{"show me my price list", "answered", "products.list", []string{"Rice: ₦47,000", "Indomie: ₦9,000", "Garri: ₦800"}},
		{"add rice to my shop at 50,000", "unsorted", "products.price", []string{"already in your shop, at ₦47,000", "Change to ₦50,000"}},
		{"hide yam from my shop", "unsorted", "products.hide", []string{"yam"}},
		{"add a service haircut", "unsorted", "products.service", []string{"How much is haircut, and how long"}},
	})
	// What is missing is asked, and its answer read with what was said.
	v = g.say(t, o, "add meat pie to my shop")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "How much is meat pie?") {
		t.Fatalf("no price: %v %s", v["state"], saidText(v))
	}
	o.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "1,500 naira"})
	if v = o.voiceEnded(t, voiceID(v)); v["state"] != "waiting" || !strings.Contains(saidText(v), "meat pie ₦1,500") {
		t.Fatalf("priced: %v %s", v["state"], saidText(v))
	}
	// Typed, the chat's own question asks it, and its answer is read.
	if r := taskiemSays(t, o, "add puff puff to my shop"); !strings.Contains(r, "What's its price?") {
		t.Errorf("typed, no price: %q", r)
	}
	if r := taskiemSays(t, o, "500"); !strings.Contains(r, "puff puff") || !strings.Contains(r, "₦500") {
		t.Errorf("typed, priced: %q", r)
	}
	taskiemSays(t, o, "cancel")
	v = g.say(t, o, "reduce the price of garri by 5,000")
	o.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "700 naira"})
	if v = o.voiceEnded(t, voiceID(v)); v["state"] != "waiting" || !strings.Contains(saidText(v), "Garri from ₦800 to ₦700") {
		t.Fatalf("what it should be: %v %s", v["state"], saidText(v))
	}
	// Another name in the place of one there is none of.
	v = g.say(t, o, "change the price of yam to 46,000")
	o.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "rice"})
	if v = o.voiceEnded(t, voiceID(v)); v["state"] != "waiting" || !strings.Contains(saidText(v), "Rice from ₦47,000 to ₦46,000") {
		t.Fatalf("another name: %v %s", v["state"], saidText(v))
	}
	// Two of the name: each with its own new price.
	for n, name := range []string{"Beans brown", "Beans white"} {
		o.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 5, "price_kobo": 100000 * (n + 2)}, "Idempotency-Key", fmt.Sprintf("beans%d", n))
	}
	v = g.say(t, o, "increase beans by 500 naira")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "Beans brown · ₦2,000 → ₦2,500") || !strings.Contains(saidText(v), "Beans white · ₦3,000 → ₦3,500") {
		t.Fatalf("two beans: %v %s", v["state"], saidText(v))
	}
	v = g.answer(t, v, v["choices"].([]any)[1].(map[string]any)["value"].(string))
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "Beans white from ₦3,000 to ₦3,500") {
		t.Fatalf("the white one: %v %s", v["state"], saidText(v))
	}
	// Goods are still goods, and no product is not one of ours.
	for _, said := range []string{"increase rice by 20 bags", "increase the light bill by 2,000"} {
		if v := g.say(t, o, said); v["action"] == "products.price" {
			t.Errorf("%q taken for a price: %s", said, saidText(v))
		}
	}
	// Typed in the same words.
	if r := taskiemSays(t, o, "rice has gone up by 3k"); !strings.Contains(r, "from ₦47,000 to ₦50,000") {
		t.Errorf("typed: %q", r)
	}
	taskiemSays(t, o, "cancel")
	if r := taskiemSays(t, o, "my prices"); !strings.Contains(r, "Garri: ₦800") {
		t.Errorf("my prices: %q", r)
	}
	// Who may not change the page is not told its prices.
	viewer := addMember(t, g.w.world, o, "vic", "viewer")
	if v := g.say(t, viewer, "increase the price of rice by 2,000"); v["state"] == "waiting" || strings.Contains(saidText(v), "47,000") {
		t.Errorf("a viewer: %v %s", v["state"], saidText(v))
	}
	if price("Rice") != "4.7e+06" {
		t.Errorf("changed with no tap: %s", price("Rice"))
	}
}

// The shop page by voice (VT6): the days said change and the others stay;
// closed till a day, it opens again by itself then.
func TestVoiceShopPage(t *testing.T) {
	g := saidShop(t, "ada@voicepage.test")
	o := g.owner
	hours := func(said, want string) {
		t.Helper()
		v := g.say(t, o, said)
		if v["state"] != "waiting" || v["action"] != "page.hours" || !strings.Contains(saidText(v), want) {
			t.Fatalf("%q: %v/%v %s", said, v["state"], v["action"], saidText(v))
		}
		g.answer(t, v, "yes")
	}
	hours("we open 8 to 6 on weekdays", "Mon–Fri 08:00–18:00; Sat–Sun closed")
	hours("we open 10 to 4 on Saturdays", "Mon–Fri 08:00–18:00; Sat 10:00–16:00; Sun closed")
	hours("we don't open on Mondays", "Mon closed; Tue–Fri 08:00–18:00; Sat 10:00–16:00; Sun closed")
	hours("we now close at 7pm", "Tue–Fri 08:00–19:00; Sat 10:00–19:00")
	hours("we close at 9 on Fridays", "Tue–Thu 08:00–19:00; Fri 08:00–21:00; Sat 10:00–19:00")
	hours("we open on Sundays", "Sat 10:00–19:00; Sun 08:00–19:00")
	hours("change my closing time to 8", "Tue–Fri 08:00–20:00")

	v := g.say(t, o, "close the shop till Monday")
	monday := time.Now().In(storefront.Lagos)
	for monday = monday.AddDate(0, 0, 1); monday.Weekday() != time.Monday; {
		monday = monday.AddDate(0, 0, 1)
	}
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "Closed until "+monday.Format("Monday 2 January")+".") {
		t.Fatalf("till Monday: %v %s", v["state"], saidText(v))
	}
	const at = `SELECT status || ' ' || COALESCE(to_char(reopen_at AT TIME ZONE 'Africa/Lagos', 'YYYY-MM-DD HH24:MI'), 'none') FROM storefronts`
	if got := g.one(t, at); got != "published none" {
		t.Fatalf("closed with no tap: %s", got)
	}
	g.answer(t, v, "yes")
	if got := g.one(t, at); got != "closed "+monday.Format("2006-01-02")+" 06:00" {
		t.Fatalf("closed: %s", got)
	}
	if v = g.say(t, o, "we are open again"); v["state"] != "waiting" || v["action"] != "page.shut" {
		t.Fatalf("open: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "yes")
	if got := g.one(t, at); got != "published none" {
		t.Fatalf("opened: %s", got)
	}
	g.wants(t, []saidWants{
		{"close the shop for 3 days", "waiting", "page.shut", []string{"Closed until " + time.Now().In(storefront.Lagos).AddDate(0, 0, 3).Format("Monday 2 January")}},
		{"close the shop till my mother comes", "unsorted", "page.shut", []string{"Till which day?"}},
		{"is my shop open?", "answered", "page.see", nil},
		// It closes from now: never today for a day to come.
		{"the shop will be closed tomorrow", "answered", "page.shut", []string{"When tomorrow comes"}},
	})
	// Till an hour, tapped once that hour has passed: asked again, never
	// closed till the same hour of the next day.
	v = g.say(t, o, "close the shop till 11:59pm")
	if v["state"] != "waiting" {
		t.Fatalf("till 11:59pm: %v %s", v["state"], saidText(v))
	}
	if _, err := g.w.env.DB.Admin.Exec(context.Background(), `UPDATE voice_commands SET said_at = said_at - interval '1 day' WHERE id = $1`, v["id"]); err != nil {
		t.Fatal(err)
	}
	if v = g.answer(t, v, "yes"); v["state"] == "recorded" || g.one(t, at) != "published none" {
		t.Fatalf("too late: %v %s, %s", v["state"], saidText(v), g.one(t, at))
	}
	// Another page of the shop, by its name; a page that is none is not ours.
	o.must(201, "POST", "/v1/storefront/fronts", map[string]any{"kind": "custom", "name": "Snacks"})
	const front = `SELECT enabled::text FROM storefront_fronts WHERE name = 'Snacks'`
	was := g.one(t, front)
	g.wants(t, []saidWants{{"turn off the snacks page", "waiting", "page.fronts", []string{"Snacks"}}})
	if r := taskiemSays(t, o, "turn on the snacks page"); !strings.Contains(r, "Turn on your Snacks page?") || g.one(t, front) != was {
		t.Errorf("typed, not asked first: %q", r)
	}
	if v := g.say(t, o, "close the accounts page"); v["action"] == "page.fronts" || v["action"] == "page.shut" {
		t.Errorf("no such page: %v %s", v["action"], saidText(v))
	}
	if r := taskiemSays(t, o, "close shop till Monday"); !strings.Contains(r, "Closed until Monday") {
		t.Errorf("typed: %q", r)
	}
	taskiemSays(t, o, "cancel")
	// With no page, nothing is set up by asking for it.
	bare := g.w.tenant(t, "Bola Stores", "bola@voicepage.test")
	if v := g.say(t, bare, "send me my shop link"); v["state"] != "answered" {
		t.Errorf("no page: %v %s", v["state"], saidText(v))
	}
}

// Suppliers by voice (VT6): what is owed is of the goods received; a
// payment is to their order, asked first; where an order goes.
func TestVoiceSuppliers(t *testing.T) {
	g := saidShop(t, "ada@voicesuppliers.test")
	o := g.owner
	g.wants(t, []saidWants{
		{"how much do I owe Dangote", "answered", "buying.bills", []string{"You owe Dangote ₦400,000", "10 mudus Garri"}},
		{"who do I owe", "answered", "buying.bills", []string{"You owe your suppliers ₦400,000", "Dangote: ₦400,000"}},
		{"how much do I owe Khalid", "answered", "buying.bills", []string{"Khalid is not one of your suppliers"}},
		{"what bills do I have to pay this week", "answered", "buying.bills", []string{"No bill is due this week", "Dangote: ₦400,000"}},
		{"add Mama Chidi as a supplier", "unsorted", "buying.add", []string{"Mama Chidi's phone number"}},
		{"add a new supplier, Mama Chidi, 0803 123 0000, she sells rice", "waiting", "buying.add", []string{"Mama Chidi", "Rice"}},
		{"order rice from Dangote", "unsorted", "buying.order", []string{"How many rice do you want from Dangote?"}},
		{"tell Dangote to send 20 bags of rice", "waiting", "buying.order", []string{"from Dangote: 20 bags Rice"}},
		{"what are Dangote's prices", "answered", "buying.list", []string{"not linked"}},
		{"tell Dangote that the rice was short", "answered", "links.ask", []string{"not linked"}},
	})
	paid := func() string { return g.one(t, `SELECT sum(paid_kobo)::text FROM purchase_orders`) }
	v := g.say(t, o, "I paid Dangote 150k")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "Was it cash or a transfer?") {
		t.Fatalf("how: %v %s", v["state"], saidText(v))
	}
	v = g.answer(t, v, v["choices"].([]any)[0].(map[string]any)["value"].(string))
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "Paid Dangote ₦150,000 in cash") || paid() != "0" {
		t.Fatalf("cash: %v %s, %s", v["state"], saidText(v), paid())
	}
	g.answer(t, v, "yes")
	if paid() != "15000000" {
		t.Fatalf("paid: %s", paid())
	}
	// All paid: what they are given after is money spent, on no order.
	g.answer(t, g.say(t, o, "I paid Dangote 250,000 cash"), "yes")
	if paid() != "40000000" {
		t.Fatalf("paid in full: %s", paid())
	}
	if v := g.say(t, o, "I paid Dangote 5,000 cash"); v["action"] == "buying.pay" {
		t.Errorf("nothing owed: %s", saidText(v))
	}
	// Someone who is no supplier.
	if v := g.say(t, o, "pay the light bill"); v["action"] == "buying.bills" {
		t.Errorf("light is no supplier: %s", saidText(v))
	}
	if v := g.say(t, o, "I paid Ali 5,000 cash"); v["action"] == "buying.pay" {
		t.Errorf("Ali is no supplier: %s", saidText(v))
	}
	// An order on its way, once it is sent: a draft is no order to them.
	rice := itemsByName(t, o.must(200, "GET", "/v1/stock", nil))["Rice"]["id"].(string)
	sup := o.must(200, "GET", "/v1/stock/suppliers", nil)["suppliers"].([]any)[0].(map[string]any)["id"].(string)
	po := o.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": 20, "cost_kobo": 4000000}}},
		"Idempotency-Key", "p2")["purchase"].(map[string]any)
	ref := po["reference"].(string)
	if v := g.say(t, o, "what did I order from Dangote"); strings.Contains(answerLines(v), ref) {
		t.Errorf("a draft said to be coming: %s", answerLines(v))
	}
	g.wants(t, []saidWants{{"deliver the Dangote order to the warehouse", "answered", "buying.deliver", []string{"not linked with you"}}})
	o.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/send", nil)
	g.wants(t, []saidWants{{"what did I order from Dangote", "answered", "buying.bills", []string{ref + ", 20 bags Rice: sent"}}})
	// Who may not see what is owed is not told.
	viewer := addMember(t, g.w.world, o, "vic", "viewer")
	if v := g.say(t, viewer, "how much do I owe Dangote"); regexp.MustCompile(`₦|\d,\d`).MatchString(saidText(v)) {
		t.Errorf("a viewer: %s", saidText(v))
	}
}

// Goods said to come from a supplier go to their open order: no more than
// is to come, at the order's price, and what could not be done is never
// said to be recorded.
func TestVoiceReceived(t *testing.T) {
	t.Parallel()
	g := saidShop(t, "ada@voicereceived.test")
	o := g.owner
	for n, name := range []string{"Beans brown", "Beans white"} {
		o.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 5, "price_kobo": 100000 * (n + 2)}, "Idempotency-Key", fmt.Sprintf("beans%d", n))
	}
	items := itemsByName(t, o.must(200, "GET", "/v1/stock", nil))
	sup := o.must(200, "GET", "/v1/stock/suppliers", nil)["suppliers"].([]any)[0].(map[string]any)["id"].(string)
	order := func(key, name string, n int) string {
		po := o.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": items[name]["id"], "quantity": n, "cost_kobo": 4000000}}},
			"Idempotency-Key", key)["purchase"].(map[string]any)
		o.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/send", nil)
		return po["reference"].(string)
	}
	ref, beans := order("r1", "Rice", 20), order("r2", "Beans white", 10)
	g.wants(t, []saidWants{
		{"Dangote delivered 30 bags of rice", "answered", "", []string{"Only 20 bags of Rice", ref}},
		{"received 5 bags of rice from Dangote at 50,000 each", "waiting", "buying.got", []string{ref, "The order says ₦40,000 each, not ₦50,000"}},
		{"received 2 cartons of rice from Dangote", "unsorted", "stock.add", []string{"How many bags is 1 carton?"}},
		{"received 5 bags of rice from Musa at 50,000 each", "waiting", "", []string{"Add 5 bags to Rice"}},
	})
	// Chosen of two, it is still from the supplier said.
	v := g.say(t, o, "received 5 beans from Dangote")
	v = g.answer(t, v, v["choices"].([]any)[1].(map[string]any)["value"].(string))
	wantCame(t, v, "waiting", "Beans white", beans)
	// Paid by hand between the asking and the tap.
	paid := func() string { return g.one(t, `SELECT sum(paid_kobo)::text FROM purchase_orders`) }
	// 800,000 fits the order for rice alone.
	first, second := g.say(t, o, "I paid Dangote 800,000 cash"), g.say(t, o, "I paid Dangote 800,000 cash")
	wantCame(t, g.answer(t, first, "yes"), "recorded")
	if v := g.answer(t, second, "yes"); v["state"] == "recorded" || paid() != "80000000" {
		t.Fatalf("paid twice over: %v %s, %s", v["state"], saidText(v), paid())
	}
}

// Several things listed with one verb are each done.
func TestVoiceEach(t *testing.T) {
	t.Parallel()
	g := saidShop(t, "ada@voiceeach.test")
	for said, want := range map[string][]string{
		"add zobo at 500 and chapman at 1,000 to the shop":                     {"add zobo at 500 to the shop", "add chapman at 1,000 to the shop"},
		"change rice to 47,000 and indomie to 9,500":                           {"change rice to 47,000", "change indomie to 9,500"},
		"Dangote delivered 10 bags of rice and 10 cartons of indomie":          {"Dangote delivered 10 bags of rice", "Dangote delivered 10 cartons of indomie"},
		"Dangote delivered 20 bags of rice and I sold 2 bags of rice":          {"Dangote delivered 20 bags of rice", "I sold 2 bags of rice"},
		"I paid the driver 5,000 for transport and collected 20,000 from Bisi": {"I paid the driver 5,000 for transport", "collected 20,000 from Bisi"},
		"Bisi and Bola paid 3,000 each cash":                                   {"Bisi paid 3,000 cash", "Bola paid 3,000 cash"},
		"Bisi, Emeka and Bola owe me 2,000 each":                               {"Bisi owes me 2,000", "Emeka owes me 2,000", "Bola owes me 2,000"},
		"I have finished sweeping, sold 2 bags of rice cash":                   {"I have finished sweeping", "sold 2 bags of rice cash"},
		"I have finished counting the stock, only 4 bags of rice remain":       {"I have finished counting the stock", "only 4 bags of rice remain"},
		"Rice is finished, hide it":                                            {"Rice is finished, hide it"},
	} {
		v := g.say(t, g.owner, said)
		var ids []uuid.UUID
		rows, err := g.w.env.DB.Admin.Query(context.Background(), `SELECT id FROM voice_commands WHERE id = $1 OR part_of = $1 ORDER BY said_at`, v["id"])
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		rows.Close()
		var got []string
		for _, id := range ids {
			got = append(got, fmt.Sprint(g.owner.voiceEnded(t, id)["words"]))
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}
	if r := taskiemSays(t, g.owner, "add zobo at 500 and chapman at 1,000 to the shop"); !strings.Contains(r, "one product at a time") {
		t.Errorf("typed: %q", r)
	}
}

// Linked businesses by voice (VT6): a message goes on the tap, said or
// typed in one's own words; one to nobody linked goes nowhere.
func TestVoiceLinked(t *testing.T) {
	g := saidShop(t, "ada@voicelinked.test")
	seller := g.w.tenant(t, "Honeywell Mills", "h@voicelinked.test")
	seller.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	g.owner.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, seller), "role": "supplier"})
	l := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)
	seller.must(200, "POST", "/v1/links/"+l["id"].(string)+"/accept", nil)
	g.w.srv.WaitBackground()
	link := g.owner.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	sent := func() string { return g.one(t, `SELECT count(*)::text FROM link_messages`) }
	before := sent()
	v := g.say(t, g.owner, "tell Honeywell that the last flour was short")
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "Send to Honeywell Mills: “the last flour was short”?") || sent() != before {
		t.Fatalf("said: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "yes")
	if sent() == before {
		t.Fatal("not sent on the tap")
	}
	before = sent()
	if r := taskiemSays(t, g.owner, "tell Honeywell to call me"); !strings.Contains(r, "Send this to Honeywell Mills? “Please call me”") || sent() != before {
		t.Fatalf("typed: %q", r)
	}
	g.wants(t, []saidWants{
		{"who am I linked with", "answered", "links.list", []string{"Honeywell Mills"}},
		{"how much do I owe Honeywell", "answered", "buying.bills", []string{"You owe Honeywell Mills nothing"}},
		{"deliver the Honeywell order to the warehouse", "unsorted", "buying.deliver", []string{"no order with Honeywell Mills"}},
	})
	// Their bill is what is owed to them, and when it is due.
	bill := func(due time.Time, key string) string {
		t.Helper()
		x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada Stores", "key": "link:" + tenantOf(t, g.owner)},
			"lines": []map[string]any{{"description": "Flour", "quantity": 5, "unit_kobo": 1000000}}, "due_on": due.Format(time.DateOnly)}, "Idempotency-Key", key)
		seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", key+"s")
		if _, err := g.w.srv.LinkMirrorTick(context.Background()); err != nil {
			t.Fatal(err)
		}
		g.w.srv.WaitBackground()
		return x["number"].(string)
	}
	today := time.Now().In(storefront.Lagos)
	now := bill(today, "b1")
	g.wants(t, []saidWants{{"pay Honeywell's bill", "answered", "buying.bills", []string{now, "₦50,000 to pay"}}})
	later := bill(today.AddDate(0, 1, 0), "b2")
	g.wants(t, []saidWants{
		{"pay the bill from Honeywell", "unsorted", "buying.bills", []string{"Which bill from Honeywell Mills", now + " · ₦50,000", later + " · ₦50,000"}},
		{"how much do I owe Honeywell", "answered", "buying.bills", []string{"You owe Honeywell Mills ₦100,000", now, later}},
		{"who do I owe", "answered", "buying.bills", []string{"You owe your suppliers ₦500,000", "Dangote: ₦400,000"}},
		{"what bills do I have to pay this week", "answered", "buying.bills", []string{"Due this week: ₦50,000", "Also owed, later or with no date"}},
	})
	// Where an order they do not have yet goes: asked first, typed or said.
	o := g.owner
	o.must(201, "POST", "/v1/saved", map[string]any{"kind": "place", "name": "warehouse", "title": "Warehouse", "details": map[string]any{"line": "4 Allen Avenue", "area": "Ikeja", "phone": "08031230009"}})
	rice := itemsByName(t, o.must(200, "GET", "/v1/stock", nil))["Rice"]["id"].(string)
	sup := o.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Honeywell Mills", "link_id": link})["supplier"].(map[string]any)["id"].(string)
	ref := o.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": 20, "cost_kobo": 4000000}}},
		"Idempotency-Key", "p2")["purchase"].(map[string]any)["reference"].(string)
	if r := taskiemSays(t, o, "deliver the Honeywell order to the warehouse"); !strings.Contains(r, "Which order should Honeywell Mills deliver to @warehouse?") {
		t.Errorf("typed, not asked first: %q", r)
	}
	v = g.say(t, o, "deliver the Honeywell order to the warehouse")
	const where = `SELECT (deliver_to IS NOT NULL)::text FROM purchase_orders WHERE reference = $1`
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "20 bags Rice") || g.one(t, where, ref) != "false" {
		t.Fatalf("deliver: %v %s", v["state"], saidText(v))
	}
	if g.answer(t, v, "yes"); g.one(t, where, ref) != "true" {
		t.Error("not set on the tap")
	}
	before = sent()
	if v := g.say(t, g.owner, "tell Bisi that her cake is ready"); strings.Contains(saidText(v), "Send to") || sent() != before {
		t.Errorf("Bisi is no linked business: %v %s", v["state"], saidText(v))
	}
}

func voiceID(v map[string]any) uuid.UUID { return uuid.MustParse(v["id"].(string)) }

// The chat's own command for the week still sets the whole week, typed: a
// sentence changes only the days it says (VT6).
func TestVoiceShopHoursCommand(t *testing.T) {
	g := saidShop(t, "ada@voicehours.test")
	taskiemSays(t, g.owner, "hours mon-sat 9-5")
	taskiemSays(t, g.owner, "yes")
	if r := taskiemSays(t, g.owner, "hours tue 10-4"); !strings.Contains(r, "Mon closed; Tue 10:00–16:00; Wed–Sun closed") {
		t.Errorf("the command: %q", r)
	}
	taskiemSays(t, g.owner, "cancel")
	if r := taskiemSays(t, g.owner, "we open 10 to 4 on Tuesdays"); !strings.Contains(r, "Mon 09:00–17:00; Tue 10:00–16:00; Wed–Sat 09:00–17:00") {
		t.Errorf("a sentence: %q", r)
	}
	// Where no order is taken (no order book), the shop is still kept by words.
	taskiemSays(t, g.owner, "cancel")
	g.w.srv.Orders = nil
	if r := taskiemSays(t, g.owner, "increase the price of rice by 2,000"); !strings.Contains(r, "₦47,000") {
		t.Errorf("without orders: %q", r)
	}
}

// A salon closed today takes a day off, as before: its bookings must stop.
func TestVoiceSalonClosedToday(t *testing.T) {
	say, _ := saidWorld(t, "bookings", "ada@voicesalon.test")
	if v := say("we are closed today"); v["action"] != "bookings.off" {
		t.Errorf("a salon: %v %s", v["action"], saidText(v))
	}
}

// A rider added with no number, typed: the number is asked, and the one
// typed next is read as theirs (VT5's "add Tunde as a rider").
func TestTypedRiderNumberAsked(t *testing.T) {
	g := newNamedRig(t)
	if r := taskiemSays(t, g.ada, "add Tunde as a rider"); !strings.Contains(r, "Tunde's phone number?") {
		t.Fatalf("asked: %q", r)
	}
	r := taskiemSays(t, g.ada, "0803 123 0077")
	if strings.Contains(r, "Which areas") {
		r = taskiemSays(t, g.ada, "skip")
	}
	if !strings.Contains(r, "Tunde") || strings.Contains(r, "I did not") {
		t.Fatalf("answered: %q", r)
	}
	taskiemSays(t, g.ada, "yes")
	if r := taskiemSays(t, g.ada, "riders"); !strings.Contains(r, "Tunde") {
		t.Fatalf("not added: %q", r)
	}
}

// One thing or several, ordered from a linked business at its own prices:
// drafted, and sent only on the tap.
func TestVoiceLinkedOrder(t *testing.T) {
	g := saidShop(t, "ada@voicelinkedorder.test")
	seller := g.w.tenant(t, "Honeywell Mills", "h@voicelinkedorder.test")
	seller.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	g.owner.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, seller), "role": "supplier"})
	l := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)
	seller.must(200, "POST", "/v1/links/"+l["id"].(string)+"/accept", nil)
	seller.must(200, "POST", "/v1/stock/setup", nil)
	var trade []any
	for name, price := range map[string]int{"Flour": 6000000, "Semolina": 300000} {
		id := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 40, "unit": "bag", "price_kobo": price}, "Idempotency-Key", name)["item"].(map[string]any)["id"]
		trade = append(trade, map[string]any{"item_id": id, "price_kobo": price})
	}
	list := seller.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": trade})
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []any{l["id"]}})
	g.w.srv.WaitBackground()
	sent := func() string { return g.one(t, `SELECT count(*)::text FROM purchase_orders WHERE status = 'sent'`) }
	before := sent()
	mine := g.owner.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"]
	g.owner.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Honeywell Mills", "link_id": mine})
	v := g.say(t, g.owner, "order 2 bags of flour and 3 bags of semolina from Honeywell")
	// Things not bought before: how each is kept, and its label, are asked
	// first, as in the chat.
	for range 4 {
		choices, _ := v["choices"].([]any)
		for _, x := range choices {
			if c := x.(map[string]any); v["state"] == "unsorted" && (c["label"] == "Just record it" || c["label"] == "No label") {
				v = g.answer(t, v, c["value"].(string))
				break
			}
		}
	}
	if x := saidText(v); v["state"] != "waiting" || !strings.Contains(x, "2 bags Flour") || !strings.Contains(x, "3 bags Semolina") || !strings.Contains(x, "₦129,000") || sent() != before {
		t.Fatalf("two things: %v %s", v["state"], x)
	}
	g.answer(t, v, "yes")
	if sent() == before {
		t.Fatal("not sent on the tap")
	}
	// Read again at each answer, and still one order: no draft left over.
	if n := g.one(t, `SELECT count(*)::text FROM purchase_orders WHERE status = 'drafted'`); n != "0" {
		t.Fatalf("drafts left: %s", n)
	}
	if v := g.say(t, g.owner, "buy 5 bags of flour from Honeywell"); v["state"] != "waiting" || !strings.Contains(saidText(v), "₦300,000") {
		t.Fatalf("one: %v %s", v["state"], saidText(v))
	}
}

// What a supplier brought is counted against their order on its way, on
// the tap; with none on its way, it is goods bought, as before.
func TestVoiceSupplierDelivered(t *testing.T) {
	g := saidShop(t, "ada@voicecame.test")
	o := g.owner
	rice := itemsByName(t, o.must(200, "GET", "/v1/stock", nil))["Rice"]["id"].(string)
	var dangote string
	for _, x := range o.must(200, "GET", "/v1/stock/suppliers", nil)["suppliers"].([]any) {
		if s := x.(map[string]any); s["name"] == "Dangote" {
			dangote = s["id"].(string)
		}
	}
	if v := g.say(t, o, "Dangote delivered 20 bags of rice"); v["action"] == "buying.got" {
		t.Errorf("nothing on its way: %v %s", v["action"], saidText(v))
	}
	po := o.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": dangote, "lines": []any{map[string]any{"item_id": rice, "quantity": 20, "cost_kobo": 4000000}}},
		"Idempotency-Key", "po-rice")["purchase"].(map[string]any)
	o.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/send", nil)
	const got = `SELECT received_kobo::text FROM purchase_orders WHERE id = $1`
	was := g.one(t, got, po["id"])
	v := g.say(t, o, "Dangote delivered 20 bags of rice")
	if v["state"] != "waiting" || v["action"] != "buying.got" || g.one(t, got, po["id"]) != was {
		t.Fatalf("on its way: %v/%v %s", v["state"], v["action"], saidText(v))
	}
	if !strings.Contains(saidText(v), "on order "+po["reference"].(string)+" from Dangote?") {
		t.Fatalf("which order: %s", saidText(v))
	}
	g.answer(t, v, "yes")
	if n := g.one(t, got, po["id"]); n != "80000000" {
		t.Fatalf("not counted against the order: %s, was %s", n, was)
	}
	// Typed, naming who brought it, with nothing more on its way: added.
	if r := taskiemSays(t, o, "received 5 bags of rice from Dangote"); !strings.Contains(r, "Add 5 bags to *Rice*") {
		t.Errorf("typed: %q", r)
	}
}

// A tap does what was shown: each of these is checked by what is so after
// it, and by nothing being so before it.
func TestVoiceShopTaps(t *testing.T) {
	g := saidShop(t, "ada@voicetaps.test")
	o := g.owner
	o.must(201, "POST", "/v1/storefront/fronts", map[string]any{"kind": "custom", "name": "Snacks"})
	fronts := o.must(200, "GET", "/v1/storefront/fronts", nil)["fronts"].([]any)
	for _, x := range fronts {
		if f := x.(map[string]any); f["name"] == "Snacks" && f["enabled"] == true {
			o.must(200, "PATCH", "/v1/storefront/fronts/"+f["id"].(string), map[string]any{"enabled": false})
		}
	}
	typed := func(cmd, want string) func() bool {
		return func() bool { return strings.Contains(taskiemSays(t, o, cmd), want) }
	}
	for _, c := range []struct {
		said string
		done func() bool
	}{
		{"hide indomie", typed("my prices", "Indomie: ₦9,000 (")},
		{"add meat pie to my shop at 1500", typed("my prices", "₦1,500")},
		{"add a service, haircut 3,000, 30 minutes", func() bool {
			_, out := o.do("GET", "/v1/storefront/services", nil)
			return strings.Contains(toJSON(out), "aircut")
		}},
		{"turn on the snacks page", func() bool {
			return g.one(t, `SELECT enabled::text FROM storefront_fronts WHERE name = 'Snacks'`) == "true"
		}},
		{"add a new supplier, Mama Chidi, 0803 123 0000, she sells rice", typed("suppliers", "Mama Chidi")},
		{"order 20 bags of rice from Dangote", func() bool {
			return g.one(t, `SELECT count(*)::text FROM purchase_orders WHERE status IN ('sent', 'confirmed')`) == "1" &&
				g.one(t, `SELECT count(*)::text FROM purchase_orders WHERE status = 'drafted'`) == "0"
		}},
	} {
		if c.done() {
			t.Fatalf("%q: so before it was said", c.said)
		}
		v := g.say(t, o, c.said)
		if v["state"] != "waiting" || c.done() {
			t.Errorf("%q: %v %s", c.said, v["state"], saidText(v))
			continue
		}
		if v = g.answer(t, v, "yes"); !c.done() {
			t.Errorf("%q: not done on the tap: %v %s", c.said, v["state"], saidText(v))
			t.Log(g.one(t, `SELECT string_agg(reference || ' ' || status || ' ' || key, ', ') FROM purchase_orders`))
		}
	}
}
