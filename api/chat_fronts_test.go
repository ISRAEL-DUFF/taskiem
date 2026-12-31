package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Fronts from chat (docs/spec/fronts.md F4): "add front" asks the kind,
// or takes it named; the front is made off with its table; dishes and
// items go to its own list, by "to <front>" or the one Food front; price,
// sold out and the rest find an item on any list, naming the front when
// a name is on more than one; "front … on" publishes the page again;
// "turn on orders for …" makes and publishes the front's own order
// workflow; "orders …" lists one front's orders. Messages are spread over
// several numbers, as each number gets twenty, then one every three
// seconds.
func TestChatFronts(t *testing.T) {
	w := shopWorld(t)
	ctx := context.Background()
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault}
	if err := w.env.Registry.Register(sfconn.New(w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Ada's Kitchen", "ada@ada.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on, vn = "+2348010000049", "+2348010000045"
	w.bind(t, owner, on)
	w.bind(t, w.member(t, owner, "vic@ada.test", "viewer"), vn)
	admins := []string{"+2348010000041", "+2348010000042", "+2348010000043", "+2348010000044"}
	for i, n := range admins {
		w.bind(t, w.member(t, owner, fmt.Sprintf("adm%d@ada.test", i), "admin"), n)
	}
	an, bn, cn, dn := admins[0], admins[1], admins[2], admins[3]

	if r := w.say(t, vn, "fronts"); !strings.Contains(r, "does not include this") {
		t.Errorf("viewer: %q", r)
	}
	if r := w.say(t, on, "fronts"); !strings.Contains(r, "no page yet") {
		t.Errorf("no page: %q", r)
	}
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "ada-kitchen", "draft": map[string]any{"name": "Ada's Kitchen"}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	if r := w.say(t, on, "fronts"); !strings.Contains(r, "Your fronts:") || !strings.Contains(r, "*Ada's Kitchen* · Shop · on · home page https://ada-kitchen."+shopDomain) {
		t.Fatalf("fronts: %q", r)
	}

	// The kind asked as a list, then shown and made on yes.
	r := w.say(t, on, "add front Snacks")
	if !strings.Contains(r, "What is *Snacks* for?") || !strings.Contains(r, "1. *Shop*") || !strings.Contains(r, "2. *Food*") || !strings.Contains(r, "3. *Hire*") || !strings.Contains(r, "4. *Spaces*") || !strings.Contains(r, "5. *Tickets*") || !strings.Contains(r, "6. *Classes*") || !strings.Contains(r, "7. *Quotes*") || !strings.Contains(r, "10. *Custom*") {
		t.Fatalf("kinds: %q", r)
	}
	if r := w.say(t, on, "rockets"); !strings.Contains(r, "What is *Snacks* for?") {
		t.Errorf("not a kind: %q", r)
	}
	r = w.say(t, on, "2")
	if !strings.Contains(r, "Add *Snacks*, a Food front?") || !strings.Contains(r, "its own list, Menu") || !strings.Contains(r, "*Order now*") || !strings.Contains(r, "starts off") {
		t.Fatalf("confirm: %q", r)
	}
	r = w.yes(t, on)
	if !strings.Contains(r, "Made *Snacks*, a Food front. It is off for now.") || !strings.Contains(r, "*add dish Jollof rice 2500 to Snacks*") ||
		!strings.Contains(r, "*turn on orders for Snacks*") || !strings.Contains(r, "*front Snacks on*") {
		t.Fatalf("made: %q", r)
	}
	var slug string
	var enabled bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT slug, enabled FROM storefront_fronts WHERE name = 'Snacks'`).Scan(&slug, &enabled); err != nil || slug != "snacks" || enabled {
		t.Fatalf("front: %v %q %v", err, slug, enabled)
	}
	if r := w.say(t, on, "add front snacks"); !strings.Contains(r, "a front called *Snacks* already") {
		t.Errorf("twice: %q", r)
	}
	// The kind named; a front with no list.
	if r := w.say(t, on, "add questions front Ask us"); !strings.Contains(r, "Add *Ask us*, a Questions front?") || strings.Contains(r, "its own list") {
		t.Fatalf("questions: %q", r)
	}
	if r := w.yes(t, on); !strings.Contains(r, "Made *Ask us*") || !strings.Contains(r, "*turn on questions for Ask us*") || strings.Contains(r, "add item") {
		t.Fatalf("made questions: %q", r)
	}
	// "add product Front door mat" is a product, not a front.
	if r := w.say(t, an, "add product Front door mat 3000"); !strings.Contains(r, "Add this product?") {
		t.Errorf("a product: %q", r)
	}
	w.say(t, an, "no")

	// A dish goes to the one Food front; an item names its front.
	r = w.say(t, an, "add dish Puff puff 500")
	if !strings.Contains(r, "Add this to *Snacks*?") || !strings.Contains(r, "*Puff puff* ₦500") {
		t.Fatalf("dish: %q", r)
	}
	if r := w.yes(t, an); !strings.Contains(r, "Added *Puff puff* at ₦500 to *Snacks*.") || !strings.Contains(r, "*front Snacks on*") {
		t.Fatalf("dish added: %q", r)
	}
	if r := w.say(t, an, "add item Chin chin 300 to snacks"); !strings.Contains(r, "Add this to *Snacks*?") || !strings.Contains(r, "*Chin chin* ₦300") {
		t.Fatalf("item: %q", r)
	}
	w.yes(t, an)
	rows := w.rows(t, "menu")
	if len(rows) != 2 || rows[0]["name"] != "Puff puff" || fmt.Sprint(rows[0]["price"]) != "500" || rows[0]["available"] != true {
		t.Fatalf("menu: %v", rows)
	}
	if r := w.say(t, an, "add dish Puff puff 600"); !strings.Contains(r, "*Puff puff* is on Snacks already, at ₦500") {
		t.Errorf("twice: %q", r)
	}
	if r := w.say(t, an, "add item Zobo 300 to Ask us"); !strings.Contains(r, "*Ask us* has no list of items") {
		t.Errorf("no list: %q", r)
	}
	if r := w.say(t, an, "add item Zobo 300"); !strings.Contains(r, "Say which front") || !strings.Contains(r, "*Snacks*") {
		t.Errorf("which front: %q", r)
	}
	if r := w.say(t, vn, "add dish Akara 200"); !strings.Contains(r, "does not include this") {
		t.Errorf("viewer dish: %q", r)
	}

	// Changes find the item on its front; sold out hides it.
	if r := w.say(t, bn, "price chin chin 350"); !strings.Contains(r, "*Chin chin*") || !strings.Contains(r, "₦300") || !strings.Contains(r, "₦350") {
		t.Fatalf("price: %q", r)
	}
	if r := w.yes(t, bn); !strings.Contains(r, "Done: *Chin chin* on Snacks is updated.") {
		t.Fatalf("priced: %q", r)
	}
	if r := w.say(t, bn, "sold out puff puff"); !strings.Contains(r, "*Puff puff*") {
		t.Fatalf("sold out: %q", r)
	}
	w.yes(t, bn)
	rows = w.rows(t, "menu")
	if fmt.Sprint(rows[1]["price"]) != "350" || rows[0]["available"] != false {
		t.Fatalf("changed: %v", rows)
	}
	// A name on two lists: the pick names each one's front.
	w.say(t, cn, "add product Puff puff 450")
	w.yes(t, cn)
	r = w.say(t, cn, "show puff puff")
	if !strings.Contains(r, "Puff puff (home page)") || !strings.Contains(r, "Puff puff (Snacks)") {
		t.Fatalf("pick: %q", r)
	}
	n := "2"
	if strings.Index(r, "Puff puff (Snacks)") < strings.Index(r, "Puff puff (home page)") {
		n = "1"
	}
	if r := w.say(t, cn, n); !strings.Contains(r, "*Puff puff*") {
		t.Fatalf("picked: %q", r)
	}
	if r := w.yes(t, cn); !strings.Contains(r, "on Snacks is updated") {
		t.Fatalf("shown: %q", r)
	}
	if w.rows(t, "menu")[0]["available"] != true {
		t.Fatal("the Snacks one is shown again")
	}
	if r := w.say(t, cn, "stock chin chin 5"); !strings.Contains(r, "Only your home page's products keep stock") {
		t.Errorf("stock: %q", r)
	}

	// On and off: the page published again.
	if r := w.say(t, dn, "front Nowhere on"); !strings.Contains(r, "No front is called Nowhere") || !strings.Contains(r, "*Snacks*") {
		t.Errorf("no front: %q", r)
	}
	if r := w.say(t, dn, "front Ada's Kitchen off"); !strings.Contains(r, "always on") {
		t.Errorf("home: %q", r)
	}
	if r := w.say(t, dn, "front snacks on"); !strings.Contains(r, "Turn on *Snacks*?") {
		t.Fatalf("on asked: %q", r)
	}
	r = w.yes(t, dn)
	if !strings.Contains(r, "*Snacks* is on. https://ada-kitchen."+shopDomain+"/snacks") || !strings.Contains(r, "*turn on orders for Snacks*") {
		t.Fatalf("on: %q", r)
	}
	if r := w.say(t, dn, "front Snacks on"); !strings.Contains(r, "on already") {
		t.Errorf("again: %q", r)
	}
	var snapshot string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT n.model::text FROM storefront_snapshots n JOIN storefronts s ON s.id = n.storefront_id AND n.version = s.published_version WHERE s.slug = 'ada-kitchen'`).Scan(&snapshot); err != nil || !strings.Contains(snapshot, `"snacks"`) {
		t.Fatalf("published: %v %s", err, snapshot)
	}

	// The front's own order form: its workflow made, naming it, published.
	if r := w.say(t, on, "turn on orders for Ask us"); !strings.Contains(r, "*Ask us* has no form for orders") {
		t.Errorf("no form: %q", r)
	}
	if r := w.say(t, on, "turn on orders for snacks"); !strings.Contains(r, "Turn on *Order now* on *Snacks*?") {
		t.Fatalf("turn on asked: %q", r)
	}
	r = w.yes(t, on)
	if !strings.Contains(r, "*Snacks* takes orders now") {
		t.Fatalf("turned on: %q", r)
	}
	var action string
	var actionOn bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT a.id::text, a.enabled FROM storefront_actions a JOIN storefront_fronts f ON f.id = a.front_id
		JOIN triggers t ON t.storefront_action_id = a.id AND t.environment = 'prod' WHERE f.name = 'Snacks' AND a.kind = 'order'`).Scan(&action, &actionOn); err != nil || !actionOn {
		t.Fatalf("the action's workflow: %v %v", err, actionOn)
	}
	if r := w.say(t, on, "turn on orders for Snacks"); !strings.Contains(r, "on already") {
		t.Errorf("again: %q", r)
	}
	if r := w.say(t, on, "turn on deliveries for Snacks"); !strings.Contains(r, "not available here") {
		t.Errorf("deliveries without riders: %q", r)
	}

	// Orders by front.
	if r := w.say(t, on, "orders Snacks"); !strings.Contains(r, "No open orders on *Snacks*.") {
		t.Errorf("orders: %q", r)
	}
	if r := w.say(t, on, "orders Nowhere"); !strings.Contains(r, "No front is called Nowhere") {
		t.Errorf("orders, no front: %q", r)
	}
	r = w.say(t, an, "fronts")
	if !strings.Contains(r, "*Snacks* · Food · on · https://ada-kitchen."+shopDomain+"/snacks · 2 items · 1 forms on") || !strings.Contains(r, "*Ask us* · Questions · off") {
		t.Errorf("fronts: %q", r)
	}
	if r := w.say(t, an, "front Snacks off"); !strings.Contains(r, "Turn off *Snacks*?") {
		t.Fatalf("off asked: %q", r)
	}
	if r := w.yes(t, an); !strings.Contains(r, "*Snacks* is off.") {
		t.Fatalf("off: %q", r)
	}
	if r := w.say(t, an, "help all"); !strings.Contains(r, "*add front Snacks*") {
		t.Errorf("help: %q", r)
	}
}

// Fronts in Pidgin (F4): the list, adding one, switching one and its
// orders by the Pidgin words, answered in Pidgin.
func TestChatFrontsInPidgin(t *testing.T) {
	w := shopWorld(t)
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.PCM}}
	owner := w.tenant(t, "Mama Put", "ada@mama.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on = "+2348010000059"
	w.bind(t, owner, on)
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mama-put", "draft": map[string]any{"name": "Mama Put"}})
	w.say(t, on, "language pidgin")
	if r := w.say(t, on, "make new front Snacks"); !strings.Contains(r, "Wetin *Snacks* dey for?") || !strings.Contains(r, "2. *Food*") {
		t.Fatalf("add front: %q", r)
	}
	if r := w.say(t, on, "food"); !strings.Contains(r, "Make I add *Snacks*, Food front?") {
		t.Fatalf("confirm: %q", r)
	}
	if r := w.yes(t, on); !strings.Contains(r, "We don make *Snacks*, Food front.") {
		t.Fatalf("made: %q", r)
	}
	if r := w.say(t, on, "my fronts"); !strings.Contains(r, "Your fronts:") || !strings.Contains(r, "*Snacks* · Food · off") {
		t.Fatalf("fronts: %q", r)
	}
	if r := w.say(t, on, "on front Snacks"); !strings.Contains(r, "Make I on *Snacks*?") {
		t.Fatalf("on: %q", r)
	}
	if r := w.yes(t, on); !strings.Contains(r, "*Snacks* don on.") || !strings.Contains(r, "*publish*") {
		t.Fatalf("on, a draft page: %q", r)
	}
	if r := w.say(t, on, "orders for Snacks"); !strings.Contains(r, "No open orders for *Snacks*.") {
		t.Fatalf("orders: %q", r)
	}
}

// "turn on orders" turns on a form that was set up before as it is: its
// areas and fees, its name, its deposit and how it is paid are kept. One
// never set up is paid on collection until the money can be taken online.
func TestChatTurnOnOrdersKeepsTheForm(t *testing.T) {
	w := shopWorld(t)
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault}
	if err := w.env.Registry.Register(sfconn.New(w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Ada's Kitchen", "ada@ada.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on = "+2348010000051"
	w.bind(t, owner, on)
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "ada-kitchen", "draft": map[string]any{"name": "Ada's Kitchen"}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	form := func() map[string]any {
		t.Helper()
		for _, a := range owner.must(200, "GET", "/v1/storefront/actions", nil)["actions"].([]any) {
			if m := a.(map[string]any); m["kind"] == "order" {
				return m
			}
		}
		t.Fatal("no order form")
		return nil
	}
	if r := w.say(t, on, "turn on orders"); !strings.Contains(r, "Turn on") {
		t.Fatalf("asked: %q", r)
	}
	if r := w.yes(t, on); !strings.Contains(r, "Customers pay when they collect") {
		t.Fatalf("new, no Paystack: %q", r)
	}
	if a := form(); a["enabled"] != true || a["payment"] != "none" {
		t.Fatalf("new: %v", a)
	}
	// Set up on the web, then turned off, then on again in chat.
	paystackConnected(t, w.world, owner)
	set := map[string]any{"enabled": false, "label": "Buy now", "payment": "at_order", "options": map[string]any{"pickup": true, "delivery": true, "deposit_percent": 30,
		"zones": []any{map[string]any{"name": "Yaba", "fee_kobo": 200000}}}}
	owner.must(200, "PUT", "/v1/storefront/actions/order", set)
	w.say(t, on, "turn on orders")
	if r := w.yes(t, on); strings.Contains(r, "Paystack") {
		t.Fatalf("paid online, connected: %q", r)
	}
	a := form()
	if o := toJSON(a["options"]); a["enabled"] != true || a["label"] != "Buy now" || a["payment"] != "at_order" ||
		!strings.Contains(o, `"Yaba"`) || !strings.Contains(o, `"deposit_percent":30`) || !strings.Contains(o, "200000") {
		t.Fatalf("turned on again: %v", a)
	}
}

// Hire, Spaces, Tickets and Classes fronts from chat (fronts F5, F6): made with their tables and
// calendars, an item added with a count to start from, and their forms
// turned on with their workflows.
func TestChatHireAndSpaceFronts(t *testing.T) {
	w := shopWorld(t)
	ctx := context.Background()
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault}
	if err := w.env.Registry.Register(sfconn.New(w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Ada's Events", "ada@ada.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on, an, tk = "+2348010000049", "+2348010000041", "+2348010000052"
	w.bind(t, owner, on)
	w.bind(t, w.member(t, owner, "tik@ada.test", "admin"), tk)
	// Three people, so no number sends more than chat's burst allows.
	w.bind(t, w.member(t, owner, "adm@ada.test", "admin"), an)
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "ada-events", "draft": map[string]any{"name": "Ada's Events"}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)

	for _, c := range []struct{ by, make, title, item, added, turnOn, kind string }{
		{on, "add hire front Tools", "a Hire front", "add item Canopy 5000 to Tools", "Added *Canopy* at ₦5,000 to *Tools*.", "turn on hire for Tools", "hire"},
		{on, "add spaces front Halls", "a Spaces front", "add item Main hall 150000 to Halls", "Added *Main hall* at ₦150,000 to *Halls*.", "turn on bookings for Halls", "space"},
		{tk, "add tickets front Concerts", "a Tickets front", "add item Owambe night 5000 to Concerts", "Added *Owambe night* at ₦5,000 to *Concerts*.", "turn on tickets for Concerts", "tickets"},
		{an, "add class front Courses", "a Classes front", "add item Baking class 30000 to Courses", "Added *Baking class* at ₦30,000 to *Courses*.", "turn on enrolment for Courses", "class"},
	} {
		if r := w.say(t, c.by, c.make); !strings.Contains(r, c.title) {
			t.Fatalf("%s: %q", c.make, r)
		}
		if r := w.yes(t, c.by); !strings.Contains(r, "Made *") {
			t.Fatalf("%s, made: %q", c.make, r)
		}
		if r := w.say(t, c.by, c.item); !strings.Contains(r, "Add this to *") {
			t.Fatalf("%s: %q", c.item, r)
		}
		if r := w.yes(t, c.by); !strings.Contains(r, c.added) {
			t.Fatalf("%s, added: %q", c.item, r)
		}
		if r := w.say(t, c.by, c.turnOn); !strings.Contains(r, "Turn on *") {
			t.Fatalf("%s: %q", c.turnOn, r)
		}
		r := w.yes(t, c.by)
		if c.kind == "tickets" {
			// Paid for as they are taken, with no way to pay: not turned
			// on, and why.
			if !strings.Contains(r, "Not turned on: customers can't pay for these yet") {
				t.Fatalf("tickets nobody could pay for: %q", r)
			}
			paystackConnected(t, w.world, owner)
			w.say(t, c.by, c.turnOn)
			r = w.yes(t, c.by)
		}
		var enabled bool
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT a.enabled FROM storefront_actions a JOIN triggers t ON t.storefront_action_id = a.id AND t.environment = 'prod'
			WHERE a.kind = $1 AND t.storefront_action = $1`, c.kind).Scan(&enabled); err != nil || !enabled {
			t.Fatalf("%s: %v %v %q", c.turnOn, err, enabled, r)
		}
	}
	// At the door and for the owner (fronts F6): what is left, and a code
	// checked in.
	if r := w.say(t, an, "tickets left"); !strings.Contains(r, "Tickets left:") || !strings.Contains(r, "*Owambe night* (Concerts): 1 of 1 left, 0 in") {
		t.Errorf("tickets left: %q", r)
	}
	if r := w.say(t, an, "places left"); !strings.Contains(r, "*Baking class* (Courses): 1 of 1 places left") {
		t.Errorf("places left: %q", r)
	}
	if r := w.say(t, an, "check in AD-ZZZZZZ-1"); !strings.Contains(r, "No ticket has the code *AD-ZZZZZZ-1*") {
		t.Errorf("no such ticket: %q", r)
	}
	var payment string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT payment FROM storefront_actions WHERE kind = 'tickets'`).Scan(&payment); err != nil || payment != "at_order" {
		t.Errorf("tickets are paid when bought: %q %v", payment, err)
	}
	// Quotes (fronts F7): no list; priced by reference.
	if r := w.say(t, an, "add quotes front Tailoring"); !strings.Contains(r, "a Quotes front") {
		t.Fatalf("quotes front: %q", r)
	}
	w.yes(t, an)
	if r := w.say(t, an, "quotes"); !strings.Contains(r, "No quote request is waiting for a price.") {
		t.Errorf("quotes: %q", r)
	}
	if r := w.say(t, an, "quote AD-ZZZZZZ 45k"); !strings.Contains(r, "No quote request has the reference *AD-ZZZZZZ*.") {
		t.Errorf("no such request: %q", r)
	}
	if r := w.say(t, an, "quote AD-ZZZZZZ lots"); !strings.Contains(r, "Say the price for *AD-ZZZZZZ* in naira") {
		t.Errorf("no price: %q", r)
	}
	var grain string
	var setup int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT b.config->'calendar'->>'grain', (b.config->'calendar'->>'setup_minutes')::int FROM storefront_blocks b
		JOIN storefront_fronts f ON f.id = b.front_id WHERE f.name = 'Halls'`).Scan(&grain, &setup); err != nil || grain != "days" || setup != 60 {
		t.Fatalf("the halls' calendar: %q %d %v", grain, setup, err)
	}
}

// A price typed for a quote request is shown and asked about first, and
// is not sent while the business has no way to be paid; what they asked
// for is on the order, for those who set prices.
func TestChatQuoteAsksFirst(t *testing.T) {
	ctx := context.Background()
	w := orderWaitWorld(t)
	var action uuid.UUID
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		f, err := storefront.CreateFront(ctx, tx, w.biz, storefront.NewFront{Name: "Tailoring", Kind: "quotes"})
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `UPDATE storefront_fronts SET enabled = true WHERE id = $1 RETURNING (SELECT id FROM storefront_actions WHERE front_id = $1 AND kind = 'quote')`, f.ID).Scan(&action); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE storefront_actions SET enabled = true WHERE id = $1`, action)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	ref := storefront.NewReference("ada-stores")
	key, hash := storefront.NewStatusKey()
	ct, err := storefront.SealSubmission(w.key, w.sf.ID, ref, storefront.Submission{Kind: "quote", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"},
		Answers: map[string]any{"details": "Aso ebi for 6, green lace", "needed_by": "2027-01-20"}, Channel: "direct", Submitted: time.Now(), StatusKey: key})
	if err != nil {
		t.Fatal(err)
	}
	idem := make([]byte, 32)
	copy(idem, ref)
	if _, err := w.env.DB.PublicPool(t, 1).Exec(ctx, `SELECT taskiem_public_submit_action($1, $2, $3, $4, $5)`, action, ref, idem, hash, ct); err != nil {
		t.Fatal(err)
	}
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	status := func() string {
		t.Helper()
		var s string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM storefront_orders WHERE reference = $1`, ref).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	asked, _ := w.ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["asked"].(map[string]any)
	if asked["details"] != "Aso ebi for 6, green lace" || asked["needed_by"] != "2027-01-20" {
		t.Errorf("what they asked for: %v", asked)
	}
	w.ada.must(201, "PUT", "/v1/roles/counter", map[string]any{"permissions": []string{"order.handle"}})
	cas := addMember(t, w.world, w.ada, "cas", "counter")
	if code, o := cas.do("GET", "/v1/storefront/orders/"+ref, nil); code == 200 && o["asked"] != nil {
		t.Errorf("shown to one who sets no prices: %v", o["asked"])
	}
	if r := taskiemSays(t, w.ada, "order "+ref); !strings.Contains(r, "Aso ebi for 6, green lace") || strings.Contains(r, "₦0") {
		t.Errorf("order on a quote: %q", r)
	}
	if r := taskiemSays(t, w.ada, "orders settings"); !strings.Contains(r, "/orders/settings") {
		t.Errorf("orders settings: %q", r)
	}

	w.orders.TakesMoney = storefront.TakesMoneyTx
	if r := taskiemSays(t, w.ada, "quote "+ref+" 45k"); !strings.Contains(r, "No price was sent for *"+ref+"*") || status() != "received" {
		t.Errorf("no way to be paid: %q, %s", r, status())
	}
	paystackConnected(t, w.world, w.ada)
	if r := taskiemSays(t, w.ada, "quote "+ref+" 45k"); !strings.Contains(r, "₦45,000") || status() != "received" {
		t.Errorf("asked first: %q, %s", r, status())
	}
	if r := taskiemSays(t, w.ada, "yes"); !strings.Contains(r, "₦45,000") || status() != "price_changed" {
		t.Errorf("sent on yes: %q, %s", r, status())
	}
	if r := taskiemSays(t, w.ada, "quote "+ref+" 50k"); !strings.Contains(r, "its price was sent already") || strings.Contains(r, "price_changed") {
		t.Errorf("a second price: %q", r)
	}
}
