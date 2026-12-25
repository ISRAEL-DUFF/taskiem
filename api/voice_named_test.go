//go:build e2e

package api_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
	"github.com/israel-duff/taskiem/templates"
)

// namedRig is Ada's shop with Musa her rider, and orders of several
// customers, spoken to by voice.
type namedRig struct {
	w   *dispatchWorld
	ada *client
	rv  *riderVoice
}

func newNamedRig(t *testing.T) *namedRig {
	w, ada, _, _, _ := linkedRider(t)
	w.orders.Cancel = w.env.Store.CancelRun
	if err := w.env.Registry.Register(sfconn.New(w.orders)); err != nil {
		t.Fatal(err)
	}
	return &namedRig{w: w, ada: ada, rv: newRiderVoice(w)}
}

func (g *namedRig) say(t *testing.T, said string) map[string]any {
	t.Helper()
	return g.ada.riderSay(t, g.rv, "", said)
}

// new is an order just in, for delivery to Lekki.
func (g *namedRig) new(t *testing.T, who, thing string) string {
	t.Helper()
	ref := g.w.submitWith(t, func(s *storefront.Submission) {
		s.Customer.Name, s.Customer.Address = who, "12 Admiralty Way"
		s.Basket = []storefront.Line{{ID: "1", Name: thing, Quantity: 2, PriceKobo: 250000, LineKobo: 500000}}
		s.TotalKobo, s.Zone, s.DeliveryKobo, s.Fulfilment = 650000, "Lekki", 150000, "delivery"
	})
	g.w.env.Drain(t) // its workflow asks to accept it
	return ref
}

func (g *namedRig) taken(t *testing.T, who, thing string) string {
	t.Helper()
	ref := g.new(t, who, thing)
	if _, err := g.w.orders.Decide(context.Background(), g.w.biz, ref, "accept", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	return ref
}

// one is one value read from the database, as words.
func (g *namedRig) one(t *testing.T, q string, args ...any) string {
	t.Helper()
	var out string
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&out); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return out
}

// texts is how many messages were queued to customers.
func (g *namedRig) texts(t *testing.T) string {
	return g.one(t, `SELECT count(*)::text FROM platform_messages WHERE tenant_id = $1`, g.w.biz)
}

func (g *namedRig) status(t *testing.T, ref string) string {
	t.Helper()
	return g.one(t, `SELECT status FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, g.w.biz, ref)
}

func (g *namedRig) answer(t *testing.T, c *client, v map[string]any, body map[string]any) map[string]any {
	t.Helper()
	id := v["id"].(string)
	got := c.must(200, "POST", "/v1/voice/commands/"+id+"/answer", body)
	if got["state"] == "heard" {
		return c.voiceEnded(t, uuid.MustParse(id))
	}
	return got
}

func (g *namedRig) yes(t *testing.T, v map[string]any) map[string]any {
	t.Helper()
	defer g.w.env.Drain(t)
	if v["state"] == "held" {
		return g.ada.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/send", nil)
	}
	return g.answer(t, g.ada, v, map[string]any{"value": "yes"})
}

// VT5: an order by whose it is, by what was ordered, by "the last". One
// that fits goes to its question; two are asked; one only like the name is
// asked; none is said, with those it may be. No customer hears, and
// nothing changes, before the tap.
func TestVoiceNamedOrders(t *testing.T) {
	g := newNamedRig(t)
	bola, chidi := g.taken(t, "Bola Ade", "Jollof rice"), g.taken(t, "Chidi Okafor", "Fried yam")
	// For pickup, whose customer is told when it is ready.
	if _, err := g.w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_orders SET fulfilment = 'pickup' WHERE reference = $1`, bola); err != nil {
		t.Fatal(err)
	}
	texts := g.texts(t)

	v := g.say(t, "Bola's order is ready")
	wantCame(t, v, "held", bola, "Bola · 2 × Jollof rice")
	if g.texts(t) != texts {
		t.Fatal("the customer was told before Send")
	}
	if got := g.yes(t, v); got["state"] != "sent" && got["state"] != "recorded" {
		t.Fatalf("sent: %v %q", got["state"], saidText(got))
	}
	if g.texts(t) == texts {
		t.Fatalf("texts %s, were %s: the customer was not told", g.texts(t), texts)
	}

	// By what was ordered, and by the last to come.
	// For delivery, no message goes yet, and none is said to.
	wantCame(t, g.say(t, "the fried yam order is ready"), "held", chidi, "No message goes to the customer now")
	wantCame(t, g.say(t, "show me the last order"), "answered", chidi)

	// Two of one name: asked, and the tap goes on.
	bola2 := g.taken(t, "Bola Johnson", "Moi moi")
	v = g.say(t, "Bola's order is ready")
	wantCame(t, v, "unsorted", "Which order", bola+" · Bola · 2 × Jollof rice", bola2+" · Bola · 2 × Moi moi")
	wantCame(t, g.answer(t, g.ada, v, map[string]any{"value": tapFor(t, v, bola2)}), "held", bola2, "Moi moi")
	// The whole name says which.
	wantCame(t, g.say(t, "Bola Johnson's order is ready"), "held", bola2)

	// Only like the name: asked, never taken for it.
	v = g.say(t, "Chidu's order is ready")
	wantCame(t, v, "unsorted", "I can't find Chidu", chidi)
	// No one of the name: said, with those there are; the right name given
	// in answer finds it.
	v = g.say(t, "Ngozi's order is ready")
	wantCame(t, v, "unsorted", "can't find an open order for Ngozi", chidi+" · C•••")
	if txt := saidText(v); strings.Contains(txt, "Chidi") || strings.Contains(txt, "Bola") {
		t.Fatalf("other customers named to one who did not name them: %q", txt)
	}
	wantCame(t, g.answer(t, g.ada, v, map[string]any{"words": "Chidi"}), "held", chidi)

	// Paid: how is asked, or said.
	v = g.say(t, "Chidi paid cash for the order")
	wantCame(t, v, "waiting", chidi)
	g.yes(t, v)
	if n := g.one(t, `SELECT (paid_at IS NOT NULL)::text FROM storefront_orders WHERE reference = $1`, chidi); n != "true" {
		t.Fatalf("paid: %s", n)
	}
	for _, ref := range []string{bola, bola2, chidi} {
		if s := g.status(t, ref); s != "accepted" && s != "paid" {
			t.Fatalf("%s is %s: nothing was to change it", ref, s)
		}
	}

	// How it was paid, asked and tapped: of the one it was asked of, though
	// another of the name has come since.
	tunde := g.taken(t, "Tunde Bello", "Fried yam")
	v = g.say(t, "Tunde has paid for the order")
	wantCame(t, v, "unsorted", tunde)
	tunde2 := g.taken(t, "Tunde Bello", "Moi moi")
	v = g.answer(t, g.ada, v, map[string]any{"value": tapFor(t, v, "ash")})
	if v["state"] == "waiting" {
		v = g.yes(t, v)
	}
	paid := `SELECT (paid_at IS NOT NULL)::text FROM storefront_orders WHERE reference = $1`
	if a, b := g.one(t, paid, tunde), g.one(t, paid, tunde2); a != "true" || b != "false" {
		t.Fatalf("Tunde's paid %s, the later one %s: %v %q", a, b, v["state"], saidText(v))
	}

	// Asked of a time.
	wantCame(t, g.say(t, "how many orders did we get this week"), "answered", "This week: 5 orders, 5 still open")
	wantCame(t, g.say(t, "how many orders came in yesterday"), "answered", "Yesterday: no orders")
}

// VT5: a new order taken or turned down, one taken called off, each on the
// tap; one that moved on meanwhile is said to have, and left.
func TestVoiceNamedDecide(t *testing.T) {
	g := newNamedRig(t)
	wantCame(t, g.say(t, "decline the new order"), "unsorted", "")
	bola, chidi := g.new(t, "Bola Ade", "Jollof rice"), g.new(t, "Chidi Okafor", "Fried yam")

	v := g.say(t, "accept Bola's order")
	wantCame(t, v, "waiting", "Accept order "+bola, "Jollof rice")
	if s := g.status(t, bola); s != "received" {
		t.Fatalf("taken before the tap: %s", s)
	}
	wantCame(t, g.yes(t, v), "recorded", bola+" is accepted")
	if s := g.status(t, bola); s != "accepted" {
		t.Fatalf("after Yes: %s", s)
	}
	// "The new one" is the one still waiting.
	v = g.say(t, "accept the new order")
	wantCame(t, v, "waiting", chidi)
	if _, err := g.w.orders.Decide(context.Background(), g.w.biz, chidi, "decline", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	if got := g.yes(t, v); !strings.Contains(saidText(got), "declined") || g.status(t, chidi) != "declined" {
		t.Fatalf("moved on meanwhile: %q %s", saidText(got), g.status(t, chidi))
	}

	// Not taken yet: called off is turned down.
	ngozi := g.new(t, "Ngozi Eze", "Fried yam")
	v = g.say(t, "cancel Ngozi's order")
	wantCame(t, v, "waiting", "Decline order "+ngozi)
	g.yes(t, v)
	if s := g.status(t, ngozi); s != "declined" {
		t.Fatalf("Ngozi's: %s", s)
	}
	v = g.say(t, "cancel Bola's order")
	wantCame(t, v, "waiting", "Cancel order "+bola)
	g.yes(t, v)
	if s := g.status(t, bola); s != "cancelled" {
		t.Fatalf("Bola's: %s %q", s, saidText(v))
	}
	wantCame(t, g.say(t, "accept the new order"), "unsorted", "")
}

// VT5: riders by name: given an order, where they are, picked up and
// delivered as the business tells it, and taken back.
func TestVoiceNamedRiders(t *testing.T) {
	g := newNamedRig(t)
	bola, chidi := g.taken(t, "Bola Ade", "Jollof rice"), g.taken(t, "Chidi Okafor", "Fried yam")
	wantCame(t, g.say(t, "who is free to deliver"), "answered", "Free now", "Musa Bello")
	wantCame(t, g.say(t, "where is Musa"), "answered", "Musa Bello", "No order of yours")

	v := g.say(t, "give an order to Musa")
	if v["state"] == "recorded" || v["state"] == "sent" {
		t.Fatalf("given with no order named: %q", saidText(v))
	}
	v = g.say(t, "give Bola's order to Musa")
	wantCame(t, v, "waiting", "Bola · 2 × Jollof rice", bola, "Musa Bello")
	g.yes(t, v)
	if d := deliveryOf(t, g.ada, bola); d["status"] != "offered" {
		t.Fatalf("offered: %v", d)
	}
	wantCame(t, g.say(t, "where is Musa"), "answered", bola)
	// Not taken yet: it can't have been picked up.
	wantCame(t, g.say(t, "Musa has collected the order"), "answered", bola, "Musa Bello")

	id := uuid.MustParse(deliveryOf(t, g.ada, bola)["id"].(string))
	if _, err := g.w.srv.Dispatch.Press(context.Background(), g.w.biz, id, "accept"); err != nil {
		t.Fatal(err)
	}
	// With its rider and not picked up: not delivered.
	wantCame(t, g.say(t, "Bola's order has been delivered"), "answered", "Musa Bello")
	v = g.say(t, "Musa has collected the order")
	wantCame(t, v, "waiting", "Mark order "+bola+" as picked up by Musa Bello")
	wantCame(t, g.yes(t, v), "recorded", "on its way")
	if d := deliveryOf(t, g.ada, bola); d["status"] != "picked_up" {
		t.Fatalf("picked up: %v", d)
	}
	if n := g.one(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id = $1 AND action = 'dispatch.told_by_business'`, g.w.biz); n != "1" {
		t.Fatalf("audited %s times", n)
	}
	v = g.say(t, "Musa has delivered Bola's order")
	wantCame(t, v, "held", bola)
	g.yes(t, v)
	if d := deliveryOf(t, g.ada, bola); d["status"] != "delivered" || g.status(t, bola) != "completed" {
		t.Fatalf("delivered: %v, %s", d["status"], g.status(t, bola))
	}

	g.ada.must(200, "POST", "/v1/storefront/orders/"+chidi+"/offer", map[string]any{})
	v = g.say(t, "take the order back from Musa")
	wantCame(t, v, "waiting", chidi)
	g.yes(t, v)
	if d := deliveryOf(t, g.ada, chidi); d["status"] != "withdrawn" {
		t.Fatalf("taken back: %v", d)
	}

	// A new rider with no number: asked for it, and added with it.
	v = g.say(t, "add Sule as a rider")
	wantCame(t, v, "unsorted", "Sule's phone number")
	v = g.answer(t, g.ada, v, map[string]any{"words": "08031110099"})
	wantCame(t, v, "waiting", "Add Sule as a rider")
}

// VT5: who may not see the orders is told so; one who works at one place
// finds only its orders, by name as by number.
func TestVoiceNamedRights(t *testing.T) {
	g := newNamedRig(t)
	bola := g.taken(t, "Bola Ade", "Jollof rice")
	viewer := addMember(t, g.w.world, g.ada, "vic", "viewer")
	v := viewer.riderSay(t, g.rv, "", "Bola's order is ready")
	if txt := saidText(v); strings.Contains(txt, bola) || strings.Contains(txt, "Jollof") || v["state"] == "held" {
		t.Fatalf("a viewer: %v %q", v["state"], txt)
	}

	cashier := addMember(t, g.w.world, g.ada, "cash-yaba", "cashier")
	places := g.ada.must(201, "POST", "/v1/order-places", map[string]any{"name": "Yaba shop", "address": "1 Herbert Macaulay Way", "pickup": true})["places"].([]any)
	yaba := places[1].(map[string]any)["id"].(string)
	g.ada.must(200, "PUT", "/v1/order-staff/"+userID(t, cashier).String(), map[string]any{"place_ids": []string{yaba}})
	for _, said := range []string{"Bola's order is ready", "cancel Bola's order", "Bola paid cash for the order", "how many orders did we get today", "accept order " + bola} {
		v := cashier.riderSay(t, g.rv, "", said)
		if txt := saidText(v); strings.Contains(txt, "Jollof") || v["state"] == "held" || v["state"] == "waiting" || strings.Contains(txt, "1 order") {
			t.Fatalf("another place's: %q: %v %q", said, v["state"], txt)
		}
	}
}

// VT5: said of other things, never taken for an order.
func TestVoiceNamedLeaves(t *testing.T) {
	g := newNamedRig(t)
	bola := g.taken(t, "Bola Ade", "Jollof rice")
	for _, said := range []string{
		"where is my phone", "Bola hasn't paid for the order", "I will give Bola's order to Musa tomorrow", "don't cancel Bola's order", "if Bola pays cancel the order",
	} {
		v := g.say(t, said)
		if v["state"] == "held" || v["state"] == "waiting" || v["state"] == "recorded" || v["state"] == "sent" {
			t.Errorf("%q: %v %q", said, v["state"], saidText(v))
		}
	}
	if s := g.status(t, bola); s != "accepted" {
		t.Fatalf("Bola's order: %s", s)
	}
}

// VT5: the same by typing in the chat: the command found, whose order it
// is said first; two asked with buttons that are commands; other words are
// left as they were.
func TestChatNamedTyped(t *testing.T) {
	g := newNamedRig(t)
	bola, chidi := g.taken(t, "Bola Ade", "Jollof rice"), g.taken(t, "Chidi Okafor", "Fried yam")
	if r := taskiemSays(t, g.ada, "Bola's order is ready"); !strings.Contains(r, bola) || !strings.Contains(r, "Bola · 2 × Jollof rice") {
		t.Fatalf("ready: %q", r)
	}
	taskiemSays(t, g.ada, "cancel")
	msgs := g.ada.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "the order is ready"})["messages"].([]any)
	last := msgs[len(msgs)-1].(map[string]any)
	if !strings.Contains(last["text"].(string), "Which order") {
		t.Fatalf("two: %v", last)
	}
	var ids []string
	for _, b := range last["buttons"].([]any) {
		ids = append(ids, b.(map[string]any)["id"].(string))
	}
	if all := strings.Join(ids, "\n"); !strings.Contains(all, "order "+chidi+" ready") || !strings.Contains(all, "order "+bola+" ready") {
		t.Fatalf("buttons: %q", ids)
	}
	// Given to a rider, or taken back, in one's own words: asked first.
	if r := taskiemSays(t, g.ada, "give Bola's order to Musa"); !strings.Contains(r, bola+", Musa Bello") || !strings.Contains(r, "Bola · 2 × Jollof rice") {
		t.Fatalf("give: %q", r)
	}
	if n := g.one(t, `SELECT count(*)::text FROM deliveries`); n != "0" {
		t.Fatal("offered before Yes")
	}
	taskiemSays(t, g.ada, "yes")
	if d := deliveryOf(t, g.ada, bola); d["status"] != "offered" {
		t.Fatalf("offered: %v", d)
	}
	taskiemSays(t, g.ada, "take Bola's order back from Musa")
	if d := deliveryOf(t, g.ada, bola); d["status"] != "offered" {
		t.Fatalf("taken back before Yes: %v", d)
	}
	taskiemSays(t, g.ada, "yes")
	if d := deliveryOf(t, g.ada, bola); d["status"] != "withdrawn" {
		t.Fatalf("taken back: %v", d)
	}
	if r := taskiemSays(t, g.ada, "where is my phone"); strings.Contains(r, "rider") {
		t.Fatalf("a phone: %q", r)
	}
}

// VT5: someone else's words sent on are never taken for the person's own:
// nothing is asked of an order or recorded from them.
func TestChatNamedForwarded(t *testing.T) {
	g := newNamedRig(t)
	bola := g.taken(t, "Bola Ade", "Jollof rice")
	const adaWA = "+2348020000002"
	g.w.bindWA(t, g.ada, adaWA)
	for k, said := range []string{"give Bola's order to Musa", "Bola's order is ready", "I paid the electrician 15k"} {
		msg := whatsapptest.Text(said)
		msg["context"] = map[string]any{"forwarded": true}
		body := whatsapptest.Delivery(waPNID, adaWA, fmt.Sprintf("wamid.fwd-named-%d", k), msg)
		before := len(g.w.graph.Sent(adaWA))
		g.w.post(t, g.w.wa, body, "X-Hub-Signature-256", whatsapp.Sign(waSecret, body))
		for _, m := range g.w.graph.Sent(adaWA)[before:] {
			if strings.Contains(m.Text, bola) || strings.Contains(m.Text, "₦15,000") {
				t.Errorf("%q forwarded: %q", said, m.Text)
			}
		}
	}
}

// VT5: bookings by whose they are: moved keeping what was not said, called
// off, not come, a day off; and a booking made for a customer is not
// offered.
func TestVoiceNamedBookings(t *testing.T) {
	g := newNamedRig(t)
	ctx := context.Background()
	var days [7][]storefront.Span
	for i := range days {
		days[i] = []storefront.Span{{Open: "09:00", Close: "17:00"}}
	}
	if err := db.InTenantTx(ctx, g.w.env.DB.App, []uuid.UUID{g.w.biz}, func(tx pgx.Tx) error {
		table := uuid.New()
		if _, err := tx.Exec(ctx, `INSERT INTO data_tables (id, tenant_id, name, created_by) VALUES ($1, $2, 'services', 'test')`, table, g.w.biz); err != nil {
			return err
		}
		if _, err := storefront.SaveBookings(ctx, tx, g.w.biz, &table, storefront.Columns{Name: "name", Duration: "minutes"}, storefront.Availability{Days: days}); err != nil {
			return err
		}
		return storefront.SyncServices(ctx, tx, g.w.biz, []storefront.Item{{ID: "7", Name: "Haircut", PriceKobo: new(int64), Available: true, DurationMinutes: 30}})
	}); err != nil {
		t.Fatal(err)
	}
	tpl, _ := templates.Default().Get("storefront-booking")
	def, err := tpl.Instantiate(map[string]any{}, "Bookings")
	if err != nil {
		t.Fatal(err)
	}
	publishFlow(t, g.ada, string(def))
	g.w.bindWA(t, g.ada, "+2348010000019")
	g.w.srv.PublicHosts = []string{"shops.test"}
	g.ada.must(200, "PUT", "/v1/storefront/actions/booking", map[string]any{"enabled": true, "payment": "none"})
	if err := db.InTenantTx(ctx, g.w.env.DB.App, []uuid.UUID{g.w.biz}, func(tx pgx.Tx) error {
		var err error
		g.w.sf, err = storefront.Publish(ctx, tx, g.w.biz, "shops.test", "user:ada", false)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	const service = "7"
	book := func(who string, at time.Time) string {
		t.Helper()
		ref := storefront.NewReference("ada-stores")
		_, hash := storefront.NewStatusKey()
		b := &storefront.Booked{ServiceID: service, ServiceName: "Haircut", Start: at, End: at.Add(30 * time.Minute), Until: at.Add(30 * time.Minute), Capacity: 1}
		ct, err := storefront.SealSubmission(g.w.key, g.w.sf.ID, ref, storefront.Submission{Kind: "booking", Payment: "none", Channel: "direct", Submitted: time.Now(),
			Booking: b, Customer: storefront.Customer{Name: who, Phone: "+2348031234567"}})
		if err != nil {
			t.Fatal(err)
		}
		idem := bytes.Repeat([]byte{0}, 32)
		copy(idem, ref)
		var got *string
		if err := g.w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_book($1, $2, $3, $4, $5, $8, $6, $7, 1)`, g.w.sf.ID, ref, idem, hash, ct, b.Start, b.Until, service).Scan(&got); err != nil || got == nil {
			t.Fatalf("book: %v %v", got, err)
		}
		if err := g.w.orders.Drain(ctx); err != nil {
			t.Fatal(err)
		}
		return ref
	}
	now := time.Now().In(storefront.Lagos)
	day := time.Date(now.Year(), now.Month(), now.Day()+3, 10, 0, 0, 0, storefront.Lagos)
	bisi := book("Bisi Ojo", day)

	v := g.say(t, "move Bisi's booking to 3pm")
	wantCame(t, v, "waiting", bisi, "Bisi", day.Format("Mon 2 Jan")+", 15:00")
	wantCame(t, g.say(t, "bookings on "+day.Format("Monday")), "answered", bisi)
	wantCame(t, g.say(t, "Bisi didn't show up"), "unsorted", "Bisi", "last 3 days")
	wantCame(t, g.say(t, "move Bisi from 10am to 3pm"), "waiting", bisi, "15:00")
	wantCame(t, g.say(t, "move Bisi's 10am booking to 4pm"), "waiting", bisi, "16:00")
	// Not hers of today: never the one three days on.
	wantCame(t, g.say(t, "Bisi is not coming today"), "unsorted", "no booking for today", bisi)
	wantCame(t, g.say(t, "Bisi is not coming on "+day.Format("Monday")), "waiting", "Cancel booking "+bisi)

	v = g.say(t, "cancel Bisi's booking")
	wantCame(t, v, "waiting", "Cancel booking "+bisi)
	g.yes(t, v)
	if s := g.status(t, bisi); s != "cancelled" {
		t.Fatalf("called off: %s", s)
	}

	// Just past, and she did not come.
	ngozi := book("Ngozi Eze", day.Add(2*time.Hour))
	if _, err := g.w.orders.Decide(ctx, g.w.biz, ngozi, "accept", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET starts_at = now() - interval '2 hours', ends_at = now() - interval '90 minutes' WHERE reference = $1`, ngozi); err != nil {
		t.Fatal(err)
	}
	v = g.say(t, "Ngozi didn't show up")
	wantCame(t, v, "waiting", ngozi, "no-show")
	wantCame(t, g.yes(t, v), "recorded", "no-show")
	if s := g.status(t, ngozi); s != "no_show" {
		t.Fatalf("not come: %s", s)
	}

	books := g.one(t, `SELECT count(*)::text FROM storefront_orders WHERE kind = 'booking'`)
	wantCame(t, g.say(t, "book Tolu for a haircut on Friday 2pm"), "unsorted", "can't book Tolu", "https://")
	if n := g.one(t, `SELECT count(*)::text FROM storefront_orders WHERE kind = 'booking'`); n != books {
		t.Fatalf("a booking was made: %s, were %s", n, books)
	}
	wantCame(t, g.say(t, "I'm not working on "+day.AddDate(0, 0, 1).Format("Monday")), "waiting", "off?")
}
