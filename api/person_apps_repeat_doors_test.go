package api_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Repeated payments from Telegram: a picture of what is asked, agreed to on
// the page with the PIN, then the day before with Skip and Undo as taps.
func TestTelegramAppRepeat(t *testing.T) {
	const acct = int64(7321)
	tg := newTGApps(t)
	w := repeatOn(tg.appWorld)
	w.srv.PublicURL = waPublicURL
	w.twoWay(t, "+2348031117321")
	_, person, wallet := w.saver(t, "+2348031117322")
	tg.bind(t, person, acct)
	page := tg.page(t, acct)
	w.agree = &bizapps.AgreeAsk{Ref: "tg-1", RepeatTerms: monthly(300_000)}
	said := func(n int) []telegramtest.Call {
		w.srv.WaitBackground()
		return tg.bot.Said(acct)[n:]
	}

	card := oneCard(t, page(200, "POST", "/v1/me/apps/gorro/commands/save", map[string]any{"input": map[string]any{"amount": 10}}), "agree")
	id := agreeID(card)
	tg.one(t, acct, "/gorro") // the chat it goes on in
	// A PIN has no place in the chat while it waits.
	if got := tg.one(t, acct, fpPin); strings.Contains(got.Text, "did not understand") || !strings.Contains(strings.ToLower(got.Text), "pin") {
		t.Fatalf("a typed PIN: %s", brief([]telegramtest.Call{got}))
	}
	had := w.sv.Balance(wallet)
	at := "/v1/me/app-agreements/" + id
	if e := page(403, "POST", at+"/agree", nil); toJSON(e["methods"]) != `["pin"]` {
		t.Fatalf("how: %v", e)
	}
	w.exec(t, `UPDATE whatsapp_pins SET locked_until = now() + interval '10 minutes' WHERE user_id = $1`, person)
	if e := page(403, "POST", at+"/agree", nil); e["code"] != "in_taskiem" || strings.Contains(e["error"].(string), "passkey") {
		t.Fatalf("locked: %v", e)
	}
	w.exec(t, `UPDATE whatsapp_pins SET locked_until = NULL WHERE user_id = $1`, person)
	n := len(said(0))
	page(200, "POST", at+"/agree", map[string]any{"pin": fpPin})
	w.due(t)
	if d := had - w.sv.Balance(wallet); d != 300_000 {
		t.Fatalf("the first payment: %d", d)
	}
	got := said(n)
	if len(got) != 1 {
		t.Fatalf("agreed on the page: %s", brief(got))
	}
	isPicture(t, got[0])
	if b := tgButton(t, got[0], "See the plan"); !strings.HasSuffix(b.URL, "/tg/plan/"+id) {
		t.Fatalf("the plan: %+v", b)
	}
	// Its receipt can be read there.
	first := page(200, "GET", at, nil)["agreement"].(map[string]any)["first"].(map[string]any)
	page(200, "GET", "/v1/me/payments/"+first["payment"].(string), nil)

	next := w.day(1, 15, 9)
	n = len(said(0))
	w.at(t, next.AddDate(0, 0, -1))
	got = said(n)
	if len(got) != 1 {
		t.Fatalf("the day before: %s", brief(got))
	}
	isPicture(t, got[0])
	skipped := tg.tap(t, acct, got[0], "Skip this one")
	if len(skipped) != 1 || !strings.Contains(skipped[0].Text, "You skipped") {
		t.Fatalf("skipped: %s", brief(skipped))
	}
	if back := tg.tap(t, acct, skipped[0], "Undo"); len(back) != 1 {
		t.Fatalf("undone: %s", brief(back))
	}
	had = w.sv.Balance(wallet)
	n = len(said(0))
	w.at(t, next)
	if d := had - w.sv.Balance(wallet); d != 300_000 {
		t.Fatalf("the second: %d", d)
	}
	if got = said(n); len(got) != 1 {
		t.Fatalf("paid: %s", brief(got))
	}
	isPicture(t, got[0])
	tgButton(t, got[0], "Receipt")
}

// Repeated payments from WhatsApp: agreed to in the form with the one box,
// a new price the same way, and a no as a tap.
func TestWhatsAppAppRepeat(t *testing.T) {
	const on = "+2348031118202"
	wa := newWAApps(t)
	w := repeatOn(wa.appWorld)
	w.twoWay(t, "+2348031118201")
	tolu, person, wallet := w.saver(t, on)
	wa.onWhatsApp(t, true)
	wa.link(t, person, on)
	w.agree = &bizapps.AgreeAsk{Ref: "wa-1", RepeatTerms: monthly(300_000)}
	w.agree.Months = 6

	asks := func() (whatsapptest.Sent, string) {
		t.Helper()
		form := wa.one(t, on, whatsapptest.Text("/gorro save"))
		n := len(wa.since(on, 0))
		wa.fills(t, form, "DETAILS", map[string]any{"n1": "10"})
		got := wa.since(on, n)
		if len(got) != 1 {
			t.Fatalf("asked: %s", waBrief(got))
		}
		drawn(t, got[0])
		cards := appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil))
		return got[0], agreeID(cards[slices.IndexFunc(cards, func(c map[string]any) bool {
			return c["view"] == "agree" && c["agree"].(map[string]any)["state"] == "asked"
		})])
	}
	card, no := asks()
	if !strings.Contains(card.Text, "We tell you a day before each one") || len(card.Buttons) != 2 {
		t.Fatalf("asked: %s", waBrief([]whatsapptest.Sent{card}))
	}
	if got := wa.tap(t, on, card, "Not now"); !strings.Contains(got.Text, "did not agree") {
		t.Fatalf("not now: %s", waBrief([]whatsapptest.Sent{got}))
	}
	if g := agreement(t, tolu, no); g["state"] != "declined" {
		t.Fatalf("declined: %v", g)
	}

	w.agree.Ref = "wa-2"
	card, id := asks()
	had := w.sv.Balance(wallet)
	form := wa.tap(t, on, card, "Agree")
	lines := fmt.Sprint(form.FlowData["lines"])
	if form.Flow != whatsapp.FlowAppPin || form.FlowData["label"] != "Your Taskiem PIN" || form.FlowData["title"] != "Agree to pay Gorro" ||
		!strings.Contains(lines, "Gorro Savings Limited") || !strings.Contains(lines, "Every month, on the 15th") || !strings.Contains(lines, "without your PIN") {
		t.Fatalf("the form: %s %v", waBrief([]whatsapptest.Sent{form}), form.FlowData)
	}
	if screen, d := wa.fills(t, form, "CHECK", map[string]any{"pin": "0000"}); screen != "CHECK" || !strings.Contains(fmt.Sprint(d["error"]), "tries left") {
		t.Fatalf("a wrong PIN: %s %v", screen, d)
	}
	n := len(wa.since(on, 0))
	if screen, _ := wa.fills(t, form, "CHECK", map[string]any{"pin": fpPin}); screen != "SUCCESS" {
		t.Fatalf("agreed: %s", screen)
	}
	w.due(t)
	if d := had - w.sv.Balance(wallet); d != 300_000 {
		t.Fatalf("the first payment: %d", d)
	}
	got := wa.since(on, n)
	if len(got) != 1 {
		t.Fatalf("agreed: %s", waBrief(got))
	}
	drawn(t, got[0])
	hasLink(t, wa.tap(t, on, got[0], "See the plan"), "/you/repeated-payments/"+id)
	if n := w.count(t, `SELECT count(*) FROM whatsapp_flows WHERE data::text LIKE '%'||$1||'%'`, fpPin); n != 0 {
		t.Fatal("a PIN is in a form's row")
	}

	// A new price: nothing without the PIN, and the old button is over after.
	n = len(wa.since(on, 0))
	keyFor(t, w.owner, "", "app.answer").must(200, "POST", "/v1/app/agreements/price", map[string]any{"agreement": "agr_" + strings.ReplaceAll(id, "-", ""), "amount_kobo": 350_000, "from": w.day(1, 15, 9).Format(time.DateOnly), "why": "Two new trainers"})
	w.due(t)
	got = wa.since(on, n)
	if len(got) != 1 || len(got[0].Picture) == 0 {
		t.Fatalf("a new price: %s", waBrief(got))
	}
	form = wa.tap(t, on, got[0], "Agree to ₦3,500")
	if !strings.Contains(fmt.Sprint(form.FlowData["lines"]), "3,500") {
		t.Fatalf("the new price's form: %v", form.FlowData)
	}
	wa.fills(t, form, "CHECK", map[string]any{"pin": fpPin})
	w.srv.WaitBackground()
	if p := agreement(t, tolu, id)["price"].(map[string]any); p["agreed"] != true {
		t.Fatalf("the price: %v", p)
	}
	if again := wa.taps(t, on, got[0], "Don’t agree"); len(again) != 1 || !strings.Contains(again[0].Text, "answered already") {
		t.Fatalf("a no after the yes: %s", waBrief(again))
	}
}
