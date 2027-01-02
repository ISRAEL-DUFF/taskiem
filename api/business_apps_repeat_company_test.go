package api_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

func bizPrice(plan string, kobo int64, from time.Time) map[string]any {
	return map[string]any{"plan": plan, "amount_kobo": kobo, "from": from.Format(time.DateOnly), "why": "Two new trainers"}
}

// whoPays is the company's list, by what it is asked for: names, or the
// company's own number where there is none.
func (w *repeatWorld) whoPays(t *testing.T, query string) (who []string, page map[string]any) {
	t.Helper()
	page = w.owner.must(200, "GET", "/v1/app/agreements"+query, nil)
	for _, x := range page["agreements"].([]any) {
		g := x.(map[string]any)
		name, _ := g["name"].(string)
		if name == "" {
			name = g["ref"].(string)
		}
		who = append(who, name)
	}
	slices.Sort(who)
	return who, page
}

// The company sees who pays, by name only where they share it; asks a plan
// for a new price, reads the answers, and keeps the old one after all.
func TestBusinessAppRepeatCompany(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118061")
	plans := func(d map[string]any) {
		d["plans"] = []any{map[string]any{"name": "monthly", "for": "Monthly plan", "by": "date", "amount_kobo": 100_000, "every": "month", "months": 12}}
	}
	w.put(t, plans)
	join := func(phone, ref, name string) (*client, string) {
		c, person, _ := w.saver(t, phone)
		w.exec(t, `UPDATE users SET name = $2 WHERE id = $1`, person, name)
		w.agree = &bizapps.AgreeAsk{Plan: "monthly", Ref: ref, RepeatTerms: bizapps.RepeatTerms{}}
		id := agreeID(askWith(t, c, "save", map[string]any{"amount": 10}, "agree"))
		agreed(t, c, id)
		return c, id
	}
	tolu, toluID := join("+2348031118062", "m-204", "Tolu Adeyemi")
	bisi, bisiID := join("+2348031118063", "m-198", "Bisi Okafor")
	ada, adaID := join("+2348031118064", "m-187", "Ada Nwosu")
	w.due(t)
	ada.must(200, "PATCH", "/v1/me/apps/gorro", map[string]any{"sees": []string{}})

	who, page := w.whoPays(t, "")
	if !slices.Equal(who, []string{"Bisi Okafor", "Tolu Adeyemi", "m-187"}) || page["active"] != 3.0 || page["ended"] != 0.0 || page["unpaid"] != 0.0 {
		t.Fatalf("who pays: %v %v", who, page)
	}
	if p := page["plans"].([]any)[0].(map[string]any); p["plan"] != "monthly" || p["for"] != "Monthly plan" || p["paying"] != 3.0 || p["amount_kobo"] != 100_000.0 || p["price"] != nil {
		t.Fatalf("the plan: %v", p)
	}
	for q, want := range map[string][]string{"tolu": {"Tolu Adeyemi"}, "0803 111 8063": {"Bisi Okafor"}, "M-187": {"m-187"}, "ada": nil, "08031118064": nil, "%": nil, "agr_" + strings.ReplaceAll(toluID, "-", ""): {"Tolu Adeyemi"}} {
		if who, _ := w.whoPays(t, "?q="+url.QueryEscape(q)); !slices.Equal(who, want) {
			t.Fatalf("search %q: %v, not %v", q, who, want)
		}
	}
	w.owner.must(400, "GET", "/v1/app/agreements?answer=no", nil)
	w.owner.must(400, "GET", "/v1/app/agreements?status=late", nil)
	if g := w.owner.must(200, "GET", "/v1/app/agreements/agr_"+strings.ReplaceAll(toluID, "-", ""), nil); g["name"] != "Tolu Adeyemi" || g["phone"] != "+2348031118062" {
		t.Fatalf("one person: %v", g)
	}

	// A new price, for those who pay and for who joins. Tolu says yes, Bisi no.
	next := w.day(1, 15, 9)
	in := bizPrice("monthly", 150_000, next)
	in["who"] = "both"
	keyFor(t, w.owner, "", "app.answer").must(403, "POST", "/v1/app/agreements/price", in)
	rev := w.owner.must(200, "GET", "/v1/app", nil)["rev"].(float64)
	w.draft(t, func(d map[string]any) { plans(d); d["about"] = "Not published yet" })
	if out := w.owner.must(200, "POST", "/v1/app/agreements/price", in); out["asked"] != 3.0 || out["joiners"] != true {
		t.Fatalf("asked: %v", out)
	}
	now := w.owner.must(200, "GET", "/v1/app", nil)
	if d := now["document"].(map[string]any); d["plans"].([]any)[0].(map[string]any)["amount_kobo"] != 150_000.0 || d["about"] != "Not published yet" || now["rev"] != rev+2 || now["changed"] != true {
		t.Fatalf("the draft: %v", now)
	}
	if n := w.count(t, `SELECT count(*) FROM business_app_versions WHERE tenant_id = $1 AND state = 'live' AND document->'plans'->0->>'amount_kobo' = '150000' AND document->>'about' <> 'Not published yet'`, w.tenant); n != 1 {
		t.Fatal("what answers people has the new price, and nothing else that is new")
	}
	w.due(t)
	price := func(id string) string { return "/v1/me/app-agreements/" + id + "/price" }
	tolu.must(200, "POST", price(toluID), map[string]any{"agree": true, "amount_kobo": 150_000, "pin": fpPin})
	bisi.must(200, "POST", price(bisiID), map[string]any{"agree": false, "amount_kobo": 150_000})
	_, page = w.whoPays(t, "")
	if p := page["plans"].([]any)[0].(map[string]any)["price"].(map[string]any); p["amount_kobo"] != 150_000.0 || p["was_kobo"] != 100_000.0 || p["agreed"] != 1.0 || p["waiting"] != 1.0 || p["no"] != 1.0 || p["why"] != "Two new trainers" {
		t.Fatalf("the answers: %v", p)
	}
	for answer, want := range map[string]string{"waiting": "m-187", "agreed": "Tolu Adeyemi", "no": "Bisi Okafor"} {
		who, page := w.whoPays(t, "?plan=monthly&answer="+answer)
		if !slices.Equal(who, []string{want}) || page["agreements"].([]any)[0].(map[string]any)["price_asked_at"] == nil {
			t.Fatalf("answered %s: %v", answer, who)
		}
	}

	// Kept: every one of them is told, pays as before, and none ends.
	key := keyFor(t, w.owner, "", "app.answer")
	if out := key.must(200, "POST", "/v1/app/agreements/price/keep", map[string]any{"plan": "monthly"}); out["kept"] != 3.0 {
		t.Fatalf("kept: %v", out)
	}
	key.must(409, "POST", "/v1/app/agreements/price/keep", map[string]any{"plan": "monthly"})
	w.due(t)
	w.due(t)
	for _, c := range []*client{tolu, bisi, ada} {
		var said []string
		for _, x := range appCards(t, c.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
			if m, ok := x["repeat"].(map[string]any); ok && m["moment"] == "price" {
				said = append(said, x["words"].(string))
			}
		}
		if len(said) != 2 || !strings.Contains(said[0], "This price is off. You pay ₦1,000.") || !strings.Contains(said[1], "keeps the old price. You pay ₦1,000, as before.") {
			t.Fatalf("told once that it is off: %q", said)
		}
	}
	bisi.must(409, "POST", price(bisiID), map[string]any{"agree": true, "amount_kobo": 150_000, "pin": fpPin})
	w.at(t, next.AddDate(0, 0, -1))
	w.at(t, next)
	for c, id := range map[*client]string{tolu: toluID, bisi: bisiID, ada: adaID} {
		if g := agreement(t, c, id); g["state"] != "agreed" || g["paid_kobo"] != 200_000.0 {
			t.Fatalf("as before: %v", g)
		}
	}

	// A lower one was promised, and is not taken back.
	key.must(200, "POST", "/v1/app/agreements/price", bizPrice("monthly", 80_000, w.now.AddDate(0, 0, 8)))
	key.must(409, "POST", "/v1/app/agreements/price/keep", map[string]any{"plan": "monthly"})

	// Ended by the company: on the person's card, with what they paid.
	key.must(200, "POST", "/v1/app/agreements/agr_"+strings.ReplaceAll(toluID, "-", "")+"/end", nil)
	w.due(t)
	all := appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil))
	last := all[len(all)-1]
	if g := last["agree"].(map[string]any); g["ended_why"] != "company" || g["last_paid"] != next.Format(time.DateOnly) || !strings.Contains(last["words"].(string), "You paid twice, ₦2,000.") {
		t.Fatalf("ended: %v", last)
	}
	if h, _ := last["help"].(map[string]any); h["phone"] == nil && h["email"] == nil {
		t.Fatalf("whom to ask why: %v", last["help"])
	}
	if who, page := w.whoPays(t, "?status=ended"); !slices.Equal(who, []string{"Tolu Adeyemi"}) || page["active"] != 2.0 || page["ended"] != 1.0 {
		t.Fatalf("ended: %v %v", who, page)
	}
}

// Too little in the wallet: among the not paid, until the next is made.
func TestBusinessAppRepeatCompanyNotPaid(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118065")
	tolu, _, wallet := w.saver(t, "+2348031118066")
	w.agree = &bizapps.AgreeAsk{Ref: "m-1", RepeatTerms: monthly(100_000)}
	agreed(t, tolu, agreeID(askWith(t, tolu, "save", map[string]any{"amount": 10}, "agree")))
	w.due(t)
	had := w.sv.Balance(wallet)
	w.sv.SetBalance(wallet, 500)
	next := w.day(1, 15, 9)
	w.at(t, next.AddDate(0, 0, -1))
	w.at(t, next)
	who, page := w.whoPays(t, "?status=unpaid")
	if len(who) != 1 || page["unpaid"] != 1.0 || page["active"] != 1.0 {
		t.Fatalf("not paid: %v %v", who, page)
	}
	w.sv.SetBalance(wallet, had)
	w.at(t, next.Add(12*time.Hour))
	g := page["agreements"].([]any)[0].(map[string]any)
	g = w.owner.must(200, "GET", "/v1/app/agreements/"+g["agreement"].(string), nil)
	if p := g["before"].(map[string]any); p["status"] != "paid" || p["tries"].(float64) < 2 {
		t.Fatalf("on a later try: %v", g)
	}
	if _, page := w.whoPays(t, "?status=unpaid"); page["unpaid"] != 0.0 {
		t.Fatalf("paid since: %v", page)
	}
}

// What people who join pay is changed on its own, and refused where it
// would publish, or overwrite, something else.
func TestBusinessAppPriceJoiners(t *testing.T) {
	w := newRepeatWorld(t)
	w.twoWay(t, "+2348031118067")
	w.put(t, func(d map[string]any) {
		d["plans"] = []any{map[string]any{"name": "monthly", "for": "Monthly plan", "by": "date", "amount_kobo": 100_000, "every": "month", "months": 12}}
		d["commands"] = append(d["commands"].([]any), map[string]any{"name": "gym", "title": "Join the monthly plan", "about": "₦1,000 every month, for the gym", "plan": "monthly"})
	})
	join := func(kobo int64) map[string]any {
		return map[string]any{"plan": "monthly", "amount_kobo": kobo, "who": "joiners"}
	}
	w.owner.must(200, "POST", "/v1/app/agreements/price", join(120_000))
	if a := w.owner.must(200, "GET", "/v1/app", nil); a["changed"] == true || a["status"] != "live" {
		t.Fatalf("nothing is left to publish: %v", a["changed"])
	} else if got := fmt.Sprint(a["document"]); !strings.Contains(got, "₦1,200 every month, for the gym") {
		t.Fatalf("its command says the new price: %v", got)
	}
	tolu, _, _ := w.saver(t, "+2348031118068")
	if g := askWith(t, tolu, "gym", nil, "agree")["agree"].(map[string]any); g["amount_kobo"] != 120_000.0 {
		t.Fatalf("who joins: %v", g)
	}
	w.owner.must(409, "POST", "/v1/app/agreements/price", map[string]any{"plan": "yearly", "amount_kobo": 120_000, "who": "joiners"})
	w.owner.must(422, "POST", "/v1/app/agreements/price", map[string]any{"agreement": "agr_x", "amount_kobo": 120_000, "who": "joiners"})
	w.exec(t, `INSERT INTO business_app_versions (tenant_id, version, document, links, state, why, tried, published_by) SELECT tenant_id, version + 1, document, links, 'waiting', '{}', '[]', 'x' FROM business_app_versions WHERE tenant_id = $1 AND state = 'live'`, w.tenant)
	w.owner.must(409, "POST", "/v1/app/agreements/price", join(130_000))
}
