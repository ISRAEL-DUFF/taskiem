package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// deaf has Gorro's system answer everything but that it was paid, or
// everything again.
func (w *appWorld) deaf(on bool) {
	if !on {
		w.gorro.Behave(nil)
		return
	}
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, q bizapps.Request) bool {
		if q.Kind != bizapps.KindPaid {
			return false
		}
		http.Error(rw, "down", http.StatusInternalServerError)
		return true
	})
}

// paidAgo has every payment not answered for as paid so long ago, due to be
// told, and told.
func (w *appWorld) paidAgo(t *testing.T, ago string) {
	t.Helper()
	w.exec(t, `UPDATE app_payments SET tell_next_at = now(), paid_at = now() - $1::interval WHERE state = 'paid' AND told_at IS NULL`, ago)
	w.exec(t, `UPDATE app_connections SET ask_after = NULL, fails = 0`)
	w.round(t)
}

func (w *appWorld) held(t *testing.T) bool {
	t.Helper()
	return w.count(t, `SELECT count(*) FROM business_apps WHERE tenant_id = $1 AND pay_held_at IS NOT NULL`, w.tenant) == 1
}

func (w *appWorld) buys(t *testing.T, c *client, naira int) map[string]any {
	t.Helper()
	card := save(t, c, naira)
	if p := w.paid(t, c, prepareApp(t, c, card)["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	w.settle(t)
	return card
}

// A company whose system confirms nothing for anyone: people can still pay it,
// and are told that it is slow. One it confirms ends that, whoever's payment
// is still waiting.
func TestBusinessAppSlow(t *testing.T) {
	w := newAppWorld(t)
	w.twoWay(t, "+2348031119061")
	tolu, _, wallet := w.saver(t, "+2348031119062")
	ada, _, _ := w.saver(t, "+2348031119063")
	w.deaf(true)

	// Three of one person for an hour say nothing of everybody's; of two
	// people they do.
	w.buys(t, tolu, 1000)
	w.buys(t, tolu, 1000)
	w.buys(t, tolu, 1000)
	w.paidAgo(t, "2 hours")
	if w.held(t) {
		t.Fatal("slow for one person's payments")
	}
	waits := save(t, tolu, 5000)
	if waits["slow"] != nil {
		t.Fatalf("slow too early: %v", waits)
	}
	w.buys(t, ada, 1000)
	w.paidAgo(t, "30 minutes")
	if w.held(t) {
		t.Fatal("slow before an hour")
	}
	w.paidAgo(t, "61 minutes")
	if !w.held(t) {
		t.Fatal("not slow for four payments of two people")
	}
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title = 'Your system is not confirming payments' AND body LIKE '4 payments wait%can still pay%stops.'`, w.tenant); n == 0 {
		t.Fatal("its people were not told")
	}

	// One asked before, and one asked now: both say so, and can be paid.
	if now := payCard(t, tolu, waits); now["state"] != "asked" || now["slow"] != true || !strings.Contains(now["words"].(string), "slow to confirm payments right now") {
		t.Fatalf("asked before: %v", now)
	}
	if card := askWith(t, ada, "save", map[string]any{"amount": 700}, "pay"); card["state"] != "asked" || card["slow"] != true {
		t.Fatalf("asked now: %v", card)
	}
	had := w.sv.Balance(wallet)
	w.paid(t, tolu, prepareApp(t, tolu, waits)["id"].(string))
	w.settle(t)
	if w.sv.Balance(wallet) != had-500000 {
		t.Fatal("not paid")
	}
	if now := payCard(t, tolu, waits); now["state"] == "asked" || now["slow"] != nil {
		t.Fatalf("once paid: %v", now)
	}
	home := saysApp(t, tolu, "/gorro", "answer")
	if home["slow"] != true {
		t.Fatalf("the home card: %v", home)
	}
	if x := w.owner.must(200, "GET", "/v1/app", nil)["not_confirming"].(map[string]any); x["unanswered"] != 5.0 || x["stops_at"] == nil {
		t.Fatalf("its own page: %v", x)
	}

	// Once a day its people are reminded, and not more.
	again := func() int {
		return w.count(t, `SELECT count(DISTINCT title || body) FROM notifications WHERE tenant_id = $1 AND title LIKE 'Your system is still%'`, w.tenant)
	}
	w.exec(t, `UPDATE business_apps SET pay_look_at = now()`)
	w.round(t)
	if again() != 0 {
		t.Fatal("reminded too early")
	}
	w.exec(t, `UPDATE business_apps SET pay_look_at = now(), pay_told_at = now() - interval '25 hours'`)
	w.round(t)
	if again() != 1 {
		t.Fatal("not reminded")
	}

	// It confirms one payment, and not Tolu's: over for everyone.
	w.owner.must(200, "POST", "/v1/app/payments/ask", nil)
	if !w.held(t) {
		t.Fatal("over, and it confirmed nothing")
	}
	stuck := ""
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, q bizapps.Request) bool {
		if q.Kind != bizapps.KindPaid || q.Paid == nil || stuck != "" && q.Paid.Payment != stuck {
			return false
		}
		stuck = q.Paid.Payment
		http.Error(rw, "down", http.StatusInternalServerError)
		return true
	})
	w.exec(t, `UPDATE app_connections SET ask_after = NULL, fails = 0`)
	w.exec(t, `UPDATE app_payments SET tell_next_at = now() WHERE told_at IS NULL AND state = 'paid'`)
	w.round(t)
	left := func() int {
		return w.count(t, `SELECT count(*) FROM app_payments WHERE tenant_id = $1 AND state = 'paid' AND told_at IS NULL`, w.tenant)
	}
	if w.held(t) || left() == 0 {
		t.Fatalf("it confirmed some: slow %v, %d left", w.held(t), left())
	}
	if x := w.owner.must(200, "GET", "/v1/app", nil); x["not_confirming"] != nil {
		t.Fatalf("its own page: %v", x["not_confirming"])
	}
	if now := payCard(t, tolu, home); now["slow"] != nil {
		t.Fatalf("the home card, after: %v", now)
	}
	// What waited before it spoke is not counted against it again, however
	// long and however many.
	w.exec(t, `UPDATE app_payments SET told_at = NULL WHERE tenant_id = $1 AND state = 'paid'`, w.tenant)
	w.deaf(true)
	w.paidAgo(t, "30 hours")
	if w.held(t) {
		t.Fatal("slow for payments made before the last it confirmed")
	}
}

// One payment not answered for a day, and nothing confirmed since: slow; sent
// back whole, nobody waits. A week of silence, and the app stops, until
// Taskiem's people let it go on.
func TestBusinessAppSlowStops(t *testing.T) {
	w := newAppWorld(t)
	w.twoWay(t, "+2348031119064")
	tolu, _, _ := w.saver(t, "+2348031119065")
	key := keyFor(t, w.owner, "", "app.answer")
	w.deaf(true)

	card := w.buys(t, tolu, 1000)
	w.paidAgo(t, "25 hours")
	if !w.held(t) {
		t.Fatal("not slow after a day")
	}
	number := "pay_" + strings.ReplaceAll(payID(card), "-", "")
	key.must(202, "POST", "/v1/app/payments/"+number+"/refund", map[string]any{"ref": "rf_1", "amount_kobo": 40000})
	w.srv.WaitBackground()
	if !w.held(t) {
		t.Fatal("over for a part sent back")
	}
	key.must(202, "POST", "/v1/app/payments/"+number+"/refund", map[string]any{"ref": "rf_2"})
	w.round(t)
	if now := payCard(t, tolu, card); w.held(t) || now["state"] != "paid" || !strings.Contains(now["words"].(string), "sending this money back") {
		t.Fatalf("sent back whole: %v", now)
	}

	card = w.buys(t, tolu, 2000)
	w.paidAgo(t, "25 hours")
	week := func(held, heard string) {
		w.exec(t, `UPDATE business_apps SET pay_look_at = now(), pay_held_at = now() - $1::interval, pay_heard_at = now() - $2::interval`, held, heard)
		w.round(t)
	}
	stopped := func() bool {
		return w.count(t, `SELECT count(*) FROM business_apps WHERE tenant_id = $1 AND stopped_at IS NOT NULL`, w.tenant) == 1
	}
	if week("6 days", "9 days"); stopped() {
		t.Fatal("stopped before a week")
	}
	if week("8 days", "3 days"); stopped() || w.held(t) {
		t.Fatal("stopped or slow, and it confirmed another three days ago")
	}
	if week("8 days", "9 days"); !stopped() {
		t.Fatal("not stopped after a week")
	}
	if now := payCard(t, tolu, card); now["state"] != "untold" || now["pay"].(map[string]any)["payment"] == nil {
		t.Fatalf("the payment: %v", now)
	}
	off := saysApp(t, tolu, "/gorro", "trouble")
	if off["trouble"] != "unheard" || !strings.Contains(off["words"].(string), "for a week, so we stopped its app") || !strings.Contains(toJSON(off["pairs"]), "₦2,000") {
		t.Fatalf("the app: %v", off)
	}
	if n := w.count(t, `SELECT count(*) FROM money_alarms WHERE kind = 'app_untold' AND ref LIKE 'stopped:%'`); n != 1 {
		t.Fatalf("%d alarms", n)
	}
	// The server stopped before everyone was told: told when it is back, and
	// not again after that.
	told := func() int {
		return w.count(t, `SELECT count(*) FROM business_apps WHERE tenant_id = $1 AND pay_told_at IS NOT NULL`, w.tenant)
	}
	if told() != 1 {
		t.Fatal("not kept that they were told")
	}
	w.exec(t, `DELETE FROM notifications WHERE tenant_id = $1`, w.tenant)
	w.exec(t, `UPDATE business_apps SET pay_told_at = NULL, pay_look_at = now() WHERE tenant_id = $1`, w.tenant)
	w.round(t)
	heard := func() int { return w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1`, w.tenant) }
	if n := heard(); told() != 1 || n == 0 {
		t.Fatalf("not told once it was back: %d", n)
	}
	n := heard()
	w.exec(t, `UPDATE business_apps SET pay_look_at = now() WHERE tenant_id = $1`, w.tenant)
	if w.round(t); heard() != n {
		t.Fatal("told again")
	}

	// Let go on by Taskiem's people, it has a week again, and is asked again.
	w.opsDo(t, 200, "resume", "resume", map[string]any{})
	if stopped() || !w.held(t) {
		t.Fatal("it goes on, still slow")
	}
	w.deaf(false)
	w.round(t)
	if now := payCard(t, tolu, card); w.held(t) || now["state"] != "paid" {
		t.Fatalf("answered at last: %v", now)
	}
}

// On Telegram and WhatsApp the same: they are told, and can pay.
func TestBusinessAppSlowInChats(t *testing.T) {
	const acct, on = int64(7399), "+2348031119092"
	const says = "Gorro is slow to confirm payments right now. You can still pay."
	tg := newTGApps(t)
	tg.twoWay(t, "+2348031119081")
	_, person, _ := tg.saver(t, "+2348031119082")
	tg.bind(t, person, acct)
	page := tg.page(t, acct)
	tg.exec(t, `UPDATE business_apps SET pay_held_at = now()`)
	if home := tg.one(t, acct, "/gorro"); !strings.Contains(home.Text, "Slow to confirm payments right now. You can still pay.") {
		t.Fatalf("Telegram, home: %+v", home)
	}
	card := oneCard(t, page(200, "POST", "/v1/me/apps/gorro/commands/save", map[string]any{"input": map[string]any{"amount": 5000}}), "pay")
	if got := toJSON(page(200, "GET", "/v1/me/app-cards/"+card["message"].(string), nil)); !strings.Contains(got, `\"state\":\"asked\"`) || !strings.Contains(got, `\"slow\":true`) {
		t.Fatalf("its page: %v", got)
	}

	w := newWAApps(t)
	w.twoWay(t, "+2348031119091")
	_, person, _ = w.saver(t, on)
	w.link(t, person, on)
	w.onWhatsApp(t, true)
	w.exec(t, `UPDATE business_apps SET pay_held_at = now()`)
	if home := w.one(t, on, whatsapptest.Text("/gorro")); !strings.Contains(home.Text, "Slow to confirm payments right now. You can still pay.") {
		t.Fatalf("WhatsApp, home: %s", waBrief([]whatsapptest.Sent{home}))
	}
	form := w.one(t, on, whatsapptest.Text("/gorro save"))
	if screen, d := w.fills(t, form, "DETAILS", map[string]any{"n1": "5000"}); screen != "CHECK" || !strings.Contains(toJSON(d), says) {
		t.Fatalf("the page with the PIN: %s %v", screen, d)
	}
}
