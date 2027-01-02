package api_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// repeatWorld is a company whose app offers plans, and a clock.
type repeatWorld struct {
	*appWorld
	now    time.Time
	agree  *bizapps.AgreeAsk // what its system asks for, on the command save
	events []bizapps.Agreement
	paidOf []bizapps.Paid
	down   bool
}

func newRepeatWorld(t *testing.T) *repeatWorld {
	t.Helper()
	return repeatOn(newAppWorld(t))
}

// repeatOn is that world on a clock of the test's own, with a Gorro that
// asks for repeated payments.
func repeatOn(y *appWorld) *repeatWorld {
	w := &repeatWorld{appWorld: y}
	lagos, _ := time.LoadLocation("Africa/Lagos")
	// The 15th of the month after next: in the future, so nothing that goes
	// by the real time is over.
	n := time.Now().In(lagos)
	w.now = time.Date(n.Year(), n.Month()+2, 15, 10, 0, 0, 0, lagos)
	w.srv.AppNow = func() time.Time { return w.now }
	w.gorro.Behave(func(rw http.ResponseWriter, r *http.Request, q bizapps.Request) bool {
		switch {
		case w.down && (q.Kind == bizapps.KindAgreement || q.Kind == bizapps.KindPaid):
			http.Error(rw, "down", http.StatusInternalServerError)
			return true
		case q.Kind == bizapps.KindAgreement:
			w.events = append(w.events, *q.Agreement)
			_, _ = rw.Write([]byte(`{"v":1,"reply":"ok"}`))
			return true
		case q.Kind == bizapps.KindPaid && q.Paid.Agreement != "":
			w.paidOf = append(w.paidOf, *q.Paid)
			_, _ = rw.Write([]byte(`{"v":1,"reply":"ok"}`))
			return true
		case q.Command == "save" && w.agree != nil:
			_, _ = rw.Write([]byte(`{"v":1,"reply":"agree","agree":` + toJSON(w.agree) + `}`))
			return true
		}
		return false
	})
	return w
}

// at moves the clock, and does all that is due by then.
func (w *repeatWorld) at(t *testing.T, now time.Time) {
	t.Helper()
	w.now = now
	w.due(t)
}

func (w *repeatWorld) due(t *testing.T) {
	t.Helper()
	w.srv.WaitBackground()
	w.env.Drain(t)
	w.settle(t)
	w.exec(t, `UPDATE app_connections SET ask_after = NULL, fails = 0`)
	for range 2 {
		w.exec(t, `UPDATE app_agreement_payments SET next_at = now() WHERE next_at IS NOT NULL`)
		w.exec(t, `UPDATE app_agreement_events SET next_at = now() WHERE next_at IS NOT NULL`)
		w.exec(t, `UPDATE app_agreements SET look_at = now() WHERE look_at IS NOT NULL`)
		w.round(t)
		w.env.Drain(t)
		w.settle(t)
	}
}

func (w *repeatWorld) day(months, day, hour int) time.Time {
	return time.Date(w.now.Year(), w.now.Month()+time.Month(months), day, hour, 0, 0, 0, w.now.Location())
}

func (w *repeatWorld) whats() []string {
	out := []string{}
	for _, e := range w.events {
		out = append(out, strings.TrimSuffix(e.What+" "+e.Why, " "))
	}
	return out
}

func agreeID(card map[string]any) string { return card["agree"].(map[string]any)["id"].(string) }

func agreed(t *testing.T, c *client, id string) map[string]any {
	t.Helper()
	return c.must(200, "POST", "/v1/me/app-agreements/"+id+"/agree", map[string]any{"pin": fpPin})["agreement"].(map[string]any)
}

func agreement(t *testing.T, c *client, id string) map[string]any {
	t.Helper()
	return c.must(200, "GET", "/v1/me/app-agreements/"+id, nil)["agreement"].(map[string]any)
}

// moments are the cards about a repeated payment in the chat, as they stand:
// what each was sent for, and how its payment is now.
func moments(t *testing.T, c *client) []string {
	t.Helper()
	var out []string
	for _, x := range appCards(t, c.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if x["view"] != "repeat" {
			continue
		}
		m := x["repeat"].(map[string]any)
		s := m["moment"].(string)
		if p, ok := m["payment"].(map[string]any); ok {
			s += ":" + p["state"].(string)
		}
		out = append(out, s)
	}
	return out
}

func monthly(amount int64) bizapps.RepeatTerms {
	return bizapps.RepeatTerms{For: "Monthly plan", By: bizapps.ByDate, AmountKobo: amount, Every: bizapps.EveryMonth, Months: 3}
}

// A plan Taskiem starts on its date: one PIN, the first payment at once, a
// day's warning before each later one, and the last one ends it.
func TestBusinessAppRepeatByDate(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118001")
	tolu, _, wallet := w.saver(t, "+2348031118002")
	ada, _, _ := w.saver(t, "+2348031118003")
	w.agree = &bizapps.AgreeAsk{Ref: "member-1", RepeatTerms: monthly(300_000)}
	had := w.sv.Balance(wallet)

	card := askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree")
	g := card["agree"].(map[string]any)
	if g["state"] != "asked" || g["amount_kobo"] != 300000.0 || g["often"] != "Every month" || g["on"] != "on the 15th" || g["to"] != "Gorro Savings Limited" || g["first"].(map[string]any)["amount_kobo"] != 300000.0 {
		t.Fatalf("asked: %v", g)
	}
	id := agreeID(card)
	// Another person's is not there, and nothing goes without the PIN.
	ada.must(404, "POST", "/v1/me/app-agreements/"+id+"/agree", map[string]any{"pin": fpPin})
	ada.must(404, "GET", "/v1/me/app-agreements/"+id, nil)
	if out := tolu.must(403, "POST", "/v1/me/app-agreements/"+id+"/agree", nil); out["step_up"] != "required" || out["target"] != "agreement:"+id {
		t.Fatalf("how to confirm: %v", out)
	}
	if out := tolu.must(403, "POST", "/v1/me/app-agreements/"+id+"/agree", map[string]any{"pin": "0000"}); out["code"] != "pin_wrong" {
		t.Fatalf("a wrong PIN: %v", out)
	}
	if w.sv.Balance(wallet) != had {
		t.Fatal("money left with no yes")
	}
	g = agreed(t, tolu, id)
	if g["state"] != "agreed" || g["agreed_with"] != "pin" {
		t.Fatalf("agreed: %v", g)
	}
	agreed(t, tolu, id) // pressed twice
	w.due(t)
	if d := had - w.sv.Balance(wallet); d != 300_000 {
		t.Fatalf("the first payment: %d left", d)
	}
	g = agreement(t, tolu, id)
	next := w.day(1, 15, 9)
	if g["paid_times"] != 1.0 || g["next"].(map[string]any)["on"] != next.Format(time.DateOnly) || g["first"].(map[string]any)["state"] != "paid" {
		t.Fatalf("after the first: %v", g)
	}
	if got := w.whats(); !slices.Equal(got, []string{"agreed"}) || len(w.paidOf) != 1 || w.paidOf[0].Agreement != w.events[0].ID {
		t.Fatalf("the company heard: %v %+v", got, w.paidOf)
	}
	if n := moments(t, tolu); len(n) != 0 {
		t.Fatalf("the first is on the card they agreed on: %v", n)
	}
	// The payment cannot be made by hand, by them or through its number.
	var pay string
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT id FROM app_payments WHERE agreement_id = $1`, id).Scan(&pay); err != nil {
		t.Fatal(err)
	}
	tolu.must(404, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": pay}})

	// Two days before: nothing. The day before: told. On the day: paid.
	w.at(t, next.AddDate(0, 0, -2))
	if n := moments(t, tolu); len(n) != 0 {
		t.Fatalf("told too early: %v", n)
	}
	w.at(t, next.AddDate(0, 0, -1))
	if n := moments(t, tolu); !slices.Equal(n, []string{"notice:told"}) {
		t.Fatalf("the day before: %v", n)
	}
	if d := had - w.sv.Balance(wallet); d != 300_000 {
		t.Fatalf("taken early: %d", d)
	}
	w.at(t, next)
	if d := had - w.sv.Balance(wallet); d != 600_000 {
		t.Fatalf("on its day: %d", d)
	}
	if n := moments(t, tolu); !slices.Equal(n, []string{"notice:paid", "paid:paid"}) {
		t.Fatalf("paid: %v", n)
	}
	if len(w.paidOf) != 2 || w.paidOf[1].On != next.Format(time.DateOnly) || w.paidOf[1].Ref != "member-1:"+next.Format(time.DateOnly) {
		t.Fatalf("the company heard of it: %+v", w.paidOf)
	}
	var with []string
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT array_agg(confirmed_with ORDER BY created_at) FROM payments WHERE confirmed_with IS NOT NULL`).Scan(&with); err != nil || !slices.Equal(with, []string{"pin", "agreement"}) {
		t.Fatalf("how they were confirmed: %v %v", with, err)
	}
	// The third is the last: it ends by itself, and the company hears.
	last := time.Date(next.Year(), next.Month()+1, 15, 9, 0, 0, 0, next.Location())
	w.at(t, last.AddDate(0, 0, -1))
	w.at(t, last)
	g = agreement(t, tolu, id)
	if g["state"] != "ended" || g["ended_why"] != "finished" || g["paid_times"] != 3.0 || g["paid_kobo"] != 900000.0 || g["next"] != nil {
		t.Fatalf("finished: %v", g)
	}
	if got := w.whats(); !slices.Equal(got, []string{"agreed", "ended finished"}) {
		t.Fatalf("the company heard: %v", got)
	}
	w.at(t, last.AddDate(0, 1, 0))
	if d := had - w.sv.Balance(wallet); d != 900_000 {
		t.Fatalf("after the end: %d", d)
	}
	if l := tolu.must(200, "GET", "/v1/me/app-agreements", nil)["agreements"].([]any); len(l) != 1 {
		t.Fatalf("the list: %v", l)
	}
}

// Skipped, put back, skipped for good, and stopped: nothing is taken, and
// the company hears each.
func TestBusinessAppRepeatSkipAndStop(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118004")
	tolu, _, wallet := w.saver(t, "+2348031118005")
	ada, _, _ := w.saver(t, "+2348031118006")
	w.agree = &bizapps.AgreeAsk{Ref: "m-2", RepeatTerms: monthly(100_000)}
	w.agree.Months = 6
	id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	had := w.sv.Balance(wallet)
	next := w.day(1, 15, 9)
	w.at(t, next.AddDate(0, 0, -1))
	now := agreement(t, tolu, id)["now"].(map[string]any)
	if now["state"] != "told" || now["can_skip"] != true {
		t.Fatalf("told: %v", now)
	}
	pay := "/v1/me/app-agreement-payments/" + now["id"].(string)
	ada.must(404, "POST", pay+"/skip", nil)
	tolu.must(200, "POST", pay+"/skip", nil)
	tolu.must(200, "POST", pay+"/skip", nil)
	tolu.must(200, "POST", pay+"/unskip", nil)
	g := tolu.must(200, "POST", pay+"/skip", nil)["agreement"].(map[string]any)
	if x := g["now"].(map[string]any); x["state"] != "skipped" || x["can_undo"] != true || g["next"] == nil {
		t.Fatalf("skipped: %v", g)
	}
	w.at(t, next)
	if w.sv.Balance(wallet) != had {
		t.Fatal("a skipped one was taken")
	}
	tolu.must(409, "POST", pay+"/unskip", nil)
	if got := w.whats(); !slices.Equal(got, []string{"agreed", "skipped", "not_skipped", "skipped"}) {
		t.Fatalf("the company heard: %v", got)
	}
	if on := agreement(t, tolu, id)["next"].(map[string]any)["on"]; on != w.day(1, 15, 9).Format(time.DateOnly) {
		t.Fatalf("the one after: %v", on)
	}

	// Stopped after being told of one: that one does not go either.
	w.at(t, w.day(1, 14, 9))
	ada.must(404, "POST", "/v1/me/app-agreements/"+id+"/stop", nil)
	if g := tolu.must(200, "POST", "/v1/me/app-agreements/"+id+"/stop", nil)["agreement"].(map[string]any); g["state"] != "ended" || g["ended_why"] != "stopped" {
		t.Fatalf("stopped: %v", g)
	}
	w.at(t, w.day(0, 20, 9))
	if w.sv.Balance(wallet) != had {
		t.Fatal("taken after it was stopped")
	}
	if got := w.whats(); got[len(got)-1] != "ended stopped" {
		t.Fatalf("the company heard: %v", got)
	}
	// The same number may be agreed to again.
	id = agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	// Removing the app ends it.
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	w.due(t)
	if g := agreement(t, tolu, id); g["state"] != "ended" || g["ended_why"] != "removed" {
		t.Fatalf("removed: %v", g)
	}
}

// Too little in the wallet: nothing is taken, it is tried for two days, and
// then both sides are told. Money added in time pays it.
func TestBusinessAppRepeatShort(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118007")
	tolu, _, wallet := w.saver(t, "+2348031118008")
	w.agree = &bizapps.AgreeAsk{Ref: "m-3", RepeatTerms: monthly(200_000)}
	w.agree.Months = 6
	id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	all := w.sv.Balance(wallet)
	w.sv.SetBalance(wallet, 150_000)
	next := w.day(1, 15, 9)
	w.at(t, next.AddDate(0, 0, -1))
	w.at(t, next)
	g := agreement(t, tolu, id)["now"].(map[string]any)
	if g["state"] != "unpaid" || g["why"] != "no_money" || g["try_until"] != next.AddDate(0, 0, 2).Format(time.DateOnly) || w.sv.Balance(wallet) != 150_000 {
		t.Fatalf("too little: %v, %d", g, w.sv.Balance(wallet))
	}
	w.at(t, next.Add(5*time.Hour))
	if n := moments(t, tolu); !slices.Equal(n, []string{"notice:unpaid", "unpaid:unpaid"}) {
		t.Fatalf("said once: %v", n)
	}
	w.sv.SetBalance(wallet, all)
	w.at(t, next.Add(8*time.Hour))
	if d := all - w.sv.Balance(wallet); d != 200_000 {
		t.Fatalf("paid once there was enough: %d", d)
	}
	// The next one never finds enough.
	w.sv.SetBalance(wallet, 0)
	next = w.day(1, 15, 9)
	w.at(t, next.AddDate(0, 0, -1))
	w.at(t, next)
	w.at(t, next.Add(47*time.Hour))
	if got := w.whats(); slices.Contains(got, "unpaid no_money") {
		t.Fatalf("gave up too early: %v", got)
	}
	w.at(t, next.Add(49*time.Hour))
	if got := w.whats(); got[len(got)-1] != "unpaid no_money" {
		t.Fatalf("the company heard: %v", got)
	}
	n := moments(t, tolu)
	if n[len(n)-1] != "missed:missed" {
		t.Fatalf("the person heard: %v", n)
	}
	if g := agreement(t, tolu, id); g["state"] != "agreed" || g["next"] == nil {
		t.Fatalf("it goes on: %v", g)
	}
}

// The company asks each time: up to what was agreed, one a month, from
// tomorrow, and only on its own agreements.
func TestBusinessAppCollect(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118009")
	tolu, _, wallet := w.saver(t, "+2348031118010")
	w.agree = &bizapps.AgreeAsk{Ref: "power", RepeatTerms: bizapps.RepeatTerms{For: "Power used", By: bizapps.ByAsk, AmountKobo: 400_000, Every: bizapps.EveryMonth, Months: 3}}
	had := w.sv.Balance(wallet)
	card := askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree")
	if g := card["agree"].(map[string]any); g["first"] != nil || !strings.Contains(card["words"].(string), "Up to ₦4,000") {
		t.Fatalf("asked: %v", card)
	}
	id := agreeID(card)
	agr := "agr_" + strings.ReplaceAll(id, "-", "")
	key := keyFor(t, w.owner, "", "app.answer")
	ask := func(code int, in map[string]any) map[string]any {
		t.Helper()
		in["agreement"] = agr
		return key.must(code, "POST", "/v1/app/collect", in)
	}
	ask(404, map[string]any{"amount_kobo": 1000, "ref": "p1"}) // not agreed to yet
	agreed(t, tolu, id)
	w.due(t)
	if w.sv.Balance(wallet) != had {
		t.Fatal("nothing is due as they agree")
	}
	day := func(n int) string { return w.now.AddDate(0, 0, n).Format(time.DateOnly) }
	ask(409, map[string]any{"amount_kobo": 400_001, "ref": "p1"})
	ask(409, map[string]any{"amount_kobo": 1000, "ref": "p1", "on": day(0)})
	ask(409, map[string]any{"amount_kobo": 1000, "ref": "p1", "on": day(15)})
	ask(422, map[string]any{"amount_kobo": 1000, "ref": "no spaces"})
	ask(422, map[string]any{"amount_kobo": 1000, "ref": "p1", "on": "soon"})
	in := map[string]any{"amount_kobo": 123_400, "ref": "p1", "for": "42 units", "on": day(3)}
	if out := ask(200, in); out["status"] != "planned" || out["for"] != "42 units" {
		t.Fatalf("asked for: %v", out)
	}
	ask(200, in) // the same is one
	ask(409, map[string]any{"amount_kobo": 5000, "ref": "p1", "on": day(3)})
	ask(409, map[string]any{"amount_kobo": 5000, "ref": "p2", "on": day(4)})
	other := w.world.tenant(t, "Other Ltd", "owner@other.test")
	keyFor(t, other, "", "app.answer").must(404, "POST", "/v1/app/collect", map[string]any{"agreement": agr, "amount_kobo": 1000, "ref": "x"})
	keyFor(t, w.owner, "", "run.read").must(403, "POST", "/v1/app/collect", in)

	start := w.now
	w.at(t, w.day(0, start.Day()+2, 9))
	w.at(t, w.day(0, start.Day()+3, 9))
	if d := had - w.sv.Balance(wallet); d != 123_400 {
		t.Fatalf("paid: %d", d)
	}
	if out := ask(200, in); out["status"] != "paid" || out["payment"] != w.paidOf[0].Payment || w.paidOf[0].Ref != "p1" {
		t.Fatalf("paid: %v %+v", out, w.paidOf)
	}
	ask(409, map[string]any{"amount_kobo": 5000, "ref": "p2", "on": day(5)}) // one a month
	// The next month, skipped.
	w.now = time.Date(start.Year(), start.Month()+1, 20, 10, 0, 0, 0, start.Location())
	ask(200, map[string]any{"amount_kobo": 5000, "ref": "p2"})
	w.due(t)
	now := agreement(t, tolu, id)["now"].(map[string]any)
	tolu.must(200, "POST", "/v1/me/app-agreement-payments/"+now["id"].(string)+"/skip", nil)
	w.at(t, w.now.AddDate(0, 0, 1))
	if out := ask(409, map[string]any{"amount_kobo": 5000, "ref": "p3"}); !strings.Contains(toJSON(out), "skipped") {
		t.Fatalf("after a skip: %v", out)
	}
	if d := had - w.sv.Balance(wallet); d != 123_400 {
		t.Fatalf("a skipped one was taken: %d", d)
	}
	// After its last month, it ends, and nothing more can be asked for.
	w.at(t, time.Date(start.Year(), start.Month()+3, 15, 1, 0, 0, 0, start.Location()))
	if g := agreement(t, tolu, id); g["state"] != "ended" || g["ended_why"] != "finished" {
		t.Fatalf("over: %v", g)
	}
	ask(409, map[string]any{"amount_kobo": 5000, "ref": "p4"})
	if l := w.owner.must(200, "GET", "/v1/app/agreements", nil); l["active"] != 0.0 || len(l["agreements"].([]any)) != 1 {
		t.Fatalf("the company's list: %v", l)
	}
	if out := key.must(200, "GET", "/v1/app/agreements/"+agr, nil); out["paid_kobo"] != 123400.0 || len(out["payments"].([]any)) != 2 {
		t.Fatalf("the company's look: %v", out)
	}
}

// A new price: a higher one needs a yes with the PIN and starts on its day;
// with none, the payments end before it; a lower one needs no yes.
func TestBusinessAppRepeatPrice(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118011")
	tolu, _, wallet := w.saver(t, "+2348031118012")
	ada, _, _ := w.saver(t, "+2348031118013")
	w.agree = &bizapps.AgreeAsk{Ref: "m-4", RepeatTerms: monthly(100_000)}
	w.agree.Months = 6
	yes := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, yes)
	no := agreeID(askWith(t, ada, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, ada, no)
	w.due(t)
	had := w.sv.Balance(wallet)
	key := keyFor(t, w.owner, "", "app.answer")
	next := w.day(1, 15, 9)
	for _, id := range []string{yes, no} {
		in := map[string]any{"agreement": "agr_" + strings.ReplaceAll(id, "-", ""), "amount_kobo": 150_000, "from": w.now.AddDate(0, 0, 3).Format(time.DateOnly), "why": "Two new trainers"}
		key.must(422, "POST", "/v1/app/agreements/price", in)
		in["from"] = next.Format(time.DateOnly)
		if out := key.must(200, "POST", "/v1/app/agreements/price", in); out["asked"] != 1.0 {
			t.Fatalf("asked: %v", out)
		}
	}
	w.due(t)
	if n := moments(t, tolu); !slices.Equal(n, []string{"price"}) {
		t.Fatalf("asked once: %v", n)
	}
	price := "/v1/me/app-agreements/" + yes + "/price"
	tolu.must(409, "POST", price, map[string]any{"agree": true, "amount_kobo": 120_000, "pin": fpPin})
	if out := tolu.must(403, "POST", price, map[string]any{"agree": true, "amount_kobo": 150_000}); out["target"] != "agreement:"+yes+":price:150000" {
		t.Fatalf("how to confirm: %v", out)
	}
	tolu.must(200, "POST", price, map[string]any{"agree": true, "amount_kobo": 150_000, "pin": fpPin})
	w.at(t, next.AddDate(0, 0, -1))
	w.at(t, next)
	if d := had - w.sv.Balance(wallet); d != 150_000 {
		t.Fatalf("the new price: %d", d)
	}
	if g := agreement(t, tolu, yes); g["amount_kobo"] != 150000.0 || g["price"] != nil {
		t.Fatalf("started: %v", g)
	}
	if g := agreement(t, ada, no); g["state"] != "ended" || g["ended_why"] != "new_price" || g["paid_times"] != 1.0 {
		t.Fatalf("not agreed: %v", g)
	}
	key.must(200, "POST", "/v1/app/agreements/price", map[string]any{"agreement": "agr_" + strings.ReplaceAll(yes, "-", ""), "amount_kobo": 80_000, "from": w.now.AddDate(0, 0, 8).Format(time.DateOnly)})
	w.due(t)
	had = w.sv.Balance(wallet)
	next = w.day(1, 15, 9)
	w.at(t, next.AddDate(0, 0, -1))
	w.at(t, next)
	if d := had - w.sv.Balance(wallet); d != 80_000 {
		t.Fatalf("the lower price: %d", d)
	}
}

// A yes that comes the day before the new price starts is in time, and one
// lowered under what the company asked for takes nothing.
func TestBusinessAppRepeatPriceLate(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118031")
	tolu, _, wallet := w.saver(t, "+2348031118032")
	w.agree = &bizapps.AgreeAsk{Ref: "m-9", RepeatTerms: monthly(100_000)}
	id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	had := w.sv.Balance(wallet)
	key := keyFor(t, w.owner, "", "app.answer")
	next := w.day(1, 15, 9)
	price := func(id string, kobo int, from time.Time) {
		t.Helper()
		key.must(200, "POST", "/v1/app/agreements/price", map[string]any{"agreement": "agr_" + strings.ReplaceAll(id, "-", ""), "amount_kobo": kobo, "from": from.Format(time.DateOnly)})
		w.due(t)
	}
	price(id, 150_000, next)
	w.at(t, next.AddDate(0, 0, -1).Add(time.Hour))
	if g := agreement(t, tolu, id); g["state"] != "agreed" {
		t.Fatalf("ended before the price starts: %v", g)
	}
	tolu.must(200, "POST", "/v1/me/app-agreements/"+id+"/price", map[string]any{"agree": true, "amount_kobo": 150_000, "pin": fpPin})
	w.due(t)
	w.at(t, next.Add(26*time.Hour))
	if d := had - w.sv.Balance(wallet); d != 150_000 {
		t.Fatalf("agreed the day before: %d", d)
	}
	for _, x := range appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if m, ok := x["repeat"].(map[string]any); ok && m["moment"] == "price" {
			if p := x["agree"].(map[string]any)["price"].(map[string]any); p["started"] != true || !strings.Contains(x["words"].(string), "This is what you pay now.") {
				t.Fatalf("its card, once it started: %v", x)
			}
		}
	}

	w.agree = &bizapps.AgreeAsk{Ref: "power", RepeatTerms: bizapps.RepeatTerms{For: "Power used", By: bizapps.ByAsk, AmountKobo: 400_000, Every: bizapps.EveryMonth, Months: 3}}
	id = agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	had, on := w.sv.Balance(wallet), w.now.AddDate(0, 0, 10)
	key.must(200, "POST", "/v1/app/collect", map[string]any{"agreement": "agr_" + strings.ReplaceAll(id, "-", ""), "amount_kobo": 300_000, "ref": "p1", "on": on.Format(time.DateOnly)})
	price(id, 200_000, w.now.AddDate(0, 0, 8))
	w.at(t, on.AddDate(0, 0, -1))
	w.at(t, on.Add(time.Hour))
	if got := w.whats(); w.sv.Balance(wallet) != had || got[len(got)-1] != "unpaid not_possible" {
		t.Fatalf("over the lowered most: %v", got)
	}
}

// Stopped, and agreed to again the same day under the company's same
// number: each is its own payment, told and paid once.
func TestBusinessAppRepeatAgain(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118033")
	tolu, _, wallet := w.saver(t, "+2348031118034")
	w.agree = &bizapps.AgreeAsk{Ref: "m-10", RepeatTerms: monthly(100_000)}
	had := w.sv.Balance(wallet)
	for range 2 {
		id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
		agreed(t, tolu, id)
		w.due(t)
		tolu.must(200, "POST", "/v1/me/app-agreements/"+id+"/stop", nil)
		w.due(t)
	}
	day := "m-10:" + w.now.Format(time.DateOnly)
	if d := had - w.sv.Balance(wallet); d != 200_000 || len(w.paidOf) != 2 || w.paidOf[0].Ref != day || w.paidOf[1].Ref != day+":2" {
		t.Fatalf("each once: %d %+v", d, w.paidOf)
	}
}

// Ended by the company: the person is told, by the round when the server
// stopped before it did, and once.
func TestBusinessAppRepeatSaysEnded(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118035")
	tolu, _, _ := w.saver(t, "+2348031118036")
	w.agree = &bizapps.AgreeAsk{Ref: "m-11", RepeatTerms: monthly(100_000)}
	id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	w.exec(t, `UPDATE app_agreements SET state = 'ended', ended_why = 'company', ended_at = now(), say_ended = true, look_at = now() WHERE id = $1`, id)
	w.due(t)
	w.due(t)
	if n := moments(t, tolu); !slices.Equal(n, []string{"ended"}) {
		t.Fatalf("told once: %v", n)
	}
	if n := w.count(t, `SELECT count(*) FROM app_agreements WHERE say_ended OR look_at IS NOT NULL`); n != 0 {
		t.Fatal("still to be told")
	}
}

// "skip it", typed: the one payment they were told of.
func TestBusinessAppSkipTyped(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118014")
	tolu, _, _ := w.saver(t, "+2348031118015")
	w.agree = &bizapps.AgreeAsk{Ref: "m-5", RepeatTerms: monthly(100_000)}
	say := func(text string) string {
		return toJSON(tolu.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"text": text}))
	}
	if got := say("skip it"); !strings.Contains(got, "no one payment to skip") {
		t.Fatalf("with none: %s", got)
	}
	id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	w.at(t, w.day(1, 14, 9))
	if got := say("Skip it"); !strings.Contains(got, "Nothing will be taken on 15") {
		t.Fatalf("skipped: %s", got)
	}
	if n := moments(t, tolu); !slices.Equal(n, []string{"notice:skipped"}) {
		t.Fatalf("its card: %v", n)
	}
}

// A plan in the app's own document, for a company with no system: its
// command asks them to agree, and asked again shows the one they have.
func TestBusinessAppPlan(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118016")
	tolu, _, wallet := w.saver(t, "+2348031118017")
	w.put(t, func(d map[string]any) {
		d["plans"] = []any{map[string]any{"name": "monthly", "for": "Monthly plan", "by": "date", "amount_kobo": 310_000, "every": "month", "months": 12, "day": 1, "first": "days_left"}}
		d["commands"] = append(d["commands"].([]any), map[string]any{"name": "gym", "title": "Join the monthly plan", "about": "Pay for the gym each month", "plan": "monthly"})
	})
	card := askWith(t, tolu, "gym", nil, "agree")
	g := card["agree"].(map[string]any)
	first := g["first"].(map[string]any)["amount_kobo"].(float64)
	if g["on"] != "on the 1st" || first <= 0 || first >= 310_000 {
		t.Fatalf("the days left: %v", g)
	}
	had := w.sv.Balance(wallet)
	agreed(t, tolu, agreeID(card))
	w.due(t)
	if d := had - w.sv.Balance(wallet); d != int64(first) {
		t.Fatalf("the first payment: %d, not %v", d, first)
	}
	again := askWith(t, tolu, "gym", nil, "agree")
	if agreeID(again) != agreeID(card) || chatAgree(t, tolu, again)["state"] != "agreed" {
		t.Fatalf("asked again: %v", again)
	}
}

func chatAgree(t *testing.T, c *client, card map[string]any) map[string]any {
	t.Helper()
	return payCard(t, c, card)["agree"].(map[string]any)
}

// While a company's system confirms nothing, a payment that goes by itself
// waits, and goes once it does, after the person is told again. Who agrees
// to one just then is told, and its first payment goes.
func TestBusinessAppRepeatHeld(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118018")
	tolu, _, wallet := w.saver(t, "+2348031118019")
	w.agree = &bizapps.AgreeAsk{Ref: "m-6", RepeatTerms: monthly(100_000)}
	id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	had := w.sv.Balance(wallet)
	next := w.day(1, 15, 9)
	w.at(t, next.AddDate(0, 0, -1))
	w.exec(t, `UPDATE business_apps SET pay_held_at = now() WHERE tenant_id = $1`, w.tenant)
	w.at(t, next)
	if g := agreement(t, tolu, id); g["waiting"] != true || w.sv.Balance(wallet) != had {
		t.Fatalf("held: %v", g)
	}
	ada, _, hers := w.saver(t, "+2348031118059")
	w.agree = &bizapps.AgreeAsk{Ref: "m-6b", RepeatTerms: monthly(100_000)}
	asked := askWith(t, ada, "save", map[string]any{"amount": 10}, "agree")
	if g := asked["agree"].(map[string]any); g["state"] != "asked" || g["slow"] != true {
		t.Fatalf("asked while it is slow: %v", g)
	}
	full := w.sv.Balance(hers)
	agreed(t, ada, agreeID(asked))
	w.due(t)
	if d := full - w.sv.Balance(hers); d != 100_000 {
		t.Fatalf("the first payment, agreed to just now: %d", d)
	}
	w.exec(t, `UPDATE business_apps SET pay_held_at = now() WHERE tenant_id = $1`, w.tenant)
	w.agree = &bizapps.AgreeAsk{Ref: "m-6", RepeatTerms: monthly(100_000)}
	if card := askWith(t, tolu, "save", map[string]any{"amount": 10}, "trouble"); card["trouble"] != "nonsense" {
		t.Fatalf("the same number again: %v", card)
	}
	w.exec(t, `UPDATE business_apps SET pay_held_at = NULL WHERE tenant_id = $1`, w.tenant)
	w.at(t, next.Add(2*time.Hour))
	if w.sv.Balance(wallet) != had {
		t.Fatal("taken without a day's warning")
	}
	w.at(t, next.Add(27*time.Hour))
	if d := had - w.sv.Balance(wallet); d != 100_000 {
		t.Fatalf("once it is back: %d", d)
	}
}

// What the company could not be told is told later, in order.
func TestBusinessAppRepeatTold(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118020")
	tolu, _, _ := w.saver(t, "+2348031118021")
	w.agree = &bizapps.AgreeAsk{Ref: "m-7", RepeatTerms: monthly(100_000)}
	w.down = true
	id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	agreed(t, tolu, id)
	w.due(t)
	tolu.must(200, "POST", "/v1/me/app-agreements/"+id+"/stop", nil)
	w.due(t)
	if len(w.events) != 0 {
		t.Fatalf("heard while down: %v", w.whats())
	}
	if out := w.owner.must(200, "GET", "/v1/app/agreements", nil)["agreements"].([]any)[0].(map[string]any); out["untold"].(map[string]any)["what"] != "agreed" {
		t.Fatalf("its page: %v", out)
	}
	w.down = false
	w.due(t)
	if got := w.whats(); !slices.Equal(got, []string{"agreed", "ended stopped"}) {
		t.Fatalf("in order: %v", got)
	}
}

// Agreed to with the phone's fingerprint: its words are good for that yes,
// once, and within the fingerprint's limits.
func TestBusinessAppRepeatFingerprint(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118041")
	tolu, _, wallet := w.saver(t, "+2348031118042")
	k := newPhoneKey(t)
	key := tolu.must(201, "POST", "/v1/me/fingerprint", k.body(t, map[string]any{"pin": fpPin}))["device"].(map[string]any)["id"].(string)
	w.agree = &bizapps.AgreeAsk{Ref: "member-1", RepeatTerms: monthly(300_000)}
	had := w.sv.Balance(wallet)
	id := agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree"))
	at := "/v1/me/app-agreements/" + id
	sign := func(words string) map[string]any {
		return map[string]any{"fingerprint": map[string]any{"key_id": key, "challenge": words, "signature": k.sign(t, words)}}
	}
	tolu.must(403, "POST", at+"/fingerprint", map[string]any{"key_id": "0198f000-0000-7000-8000-000000000000"})
	tolu.must(409, "POST", at+"/fingerprint", map[string]any{"key_id": key, "price_kobo": 1})
	words := tolu.must(200, "POST", at+"/fingerprint", map[string]any{"key_id": key})["challenge"].(string)
	if out := tolu.must(403, "POST", at+"/agree", sign(words+"x")); out["code"] != "fingerprint_expired" {
		t.Fatalf("other words: %v", out)
	}
	words = tolu.must(200, "POST", at+"/fingerprint", map[string]any{"key_id": key})["challenge"].(string)
	g := tolu.must(200, "POST", at+"/agree", sign(words))["agreement"].(map[string]any)
	if g["state"] != "agreed" || g["agreed_with"] != "fingerprint" {
		t.Fatalf("agreed: %v", g)
	}
	w.due(t)
	if d := had - w.sv.Balance(wallet); d != 300_000 {
		t.Fatalf("the first payment: %d left", d)
	}
}
