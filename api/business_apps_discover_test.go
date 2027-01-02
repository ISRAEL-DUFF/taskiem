package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// listed sends the app's listing and has Taskiem's people let it in.
func (w *appWorld) listed(t *testing.T, body map[string]any) {
	t.Helper()
	body["on"], body["send"] = true, true
	if out := w.owner.must(200, "PUT", "/v1/app/listing", body); out["waiting"] != true {
		t.Fatalf("sent: %v", out)
	}
	w.decideListing(t, "approve", "")
}

func (w *appWorld) decideListing(t *testing.T, action, words string) {
	t.Helper()
	l := w.ops.must(200, "GET", "/v1/ops/app-listings", nil)["listings"].([]any)[0].(map[string]any)
	path, body := "/v1/ops/app-listings/"+w.tenant.String()+"/"+action, map[string]any{"rev": l["sent_rev"], "words": words}
	w.ops.must(403, "POST", path, body)
	body["step_up"] = w.ops.stepUp(w.pass, "ops.app_listing."+action, w.tenant.String())
	w.ops.must(200, "POST", path, body)
}

func appsFound(t *testing.T, c *client, body map[string]any) string {
	t.Helper()
	if body == nil {
		body = map[string]any{}
	}
	return toJSON(c.must(200, "POST", "/v1/discover/apps", body))
}

func TestAppInDiscover(t *testing.T) {
	w := newAppWorld(t)
	w.srv.DiscoverAppsFrom = 1
	words := func() map[string]any {
		return map[string]any{"on": true, "kind": "money", "line": "Savings, loans and Ajo", "words": []any{"Esusu", "save money", "esusu"}, "shown": []any{}}
	}
	// Not live yet: it can be written, not sent.
	if out := w.owner.must(200, "GET", "/v1/app/listing", nil); out["on"] != false || out["app_live"] != false || !strings.Contains(toJSON(out["draft"]), "Save, and see what you have saved") {
		t.Fatalf("before: %v", out)
	}
	w.owner.must(200, "PUT", "/v1/app/listing", words())
	early := words()
	early["send"] = true
	w.owner.must(409, "PUT", "/v1/app/listing", early)
	w.live(t)
	tolu, _, _, _ := w.person(t, "+2348031119071")
	if got := appsFound(t, tolu, nil); !strings.Contains(got, `"shown":false`) || strings.Contains(got, "Gorro") {
		t.Fatalf("not listed yet: %s", got)
	}
	tolu.must(404, "GET", "/v1/discover/apps/gorro", nil)

	// Its system does not know the test customer: said, nothing kept.
	if out := w.owner.must(409, "POST", "/v1/app/listing/examples", nil); !strings.Contains(toJSON(out), "test customer") {
		t.Fatalf("no example: %v", out)
	}
	w.gorro.Save("+2348000000000", 45_000)
	w.gorro.Forget()
	out := w.owner.must(200, "POST", "/v1/app/listing/examples", nil)
	ex := toJSON(out["examples"])
	// Made with words still a draft: not sent, and not asked for.
	if w.count(t, `SELECT count(*) FROM app_listings WHERE tenant_id = $1 AND sent IS NULL`, w.tenant) != 1 {
		t.Fatal("sent by making examples")
	}
	if !strings.Contains(ex, "Your Gorro") || !strings.Contains(ex, "₦45,000") || strings.Contains(ex, `"buttons"`) || strings.Contains(ex, `"photo"`) || strings.Contains(ex, `"open"`) || strings.Contains(ex, `"move"`) {
		t.Fatalf("examples: %s", ex)
	}
	seen, _ := w.gorro.Seen()
	for _, q := range seen {
		if q.Mode != bizapps.ModeTest || q.Customer.ID != "cus_test0000000000000000" {
			t.Fatalf("asked for somebody: %+v", q)
		}
	}
	// What it may not say, or choose.
	for want, bad := range map[int]map[string]any{
		422: {"on": true, "kind": "banks", "line": "x", "words": []any{}, "shown": []any{}},
		409: {"on": true, "kind": "money", "line": "x", "words": []any{}, "shown": []any{"nothing"}},
	} {
		w.owner.must(want, "PUT", "/v1/app/listing", bad)
	}

	// Sent: nobody sees it before Taskiem's people did.
	body := words()
	body["shown"], body["send"] = []any{"home", "balance"}, true
	w.owner.must(200, "PUT", "/v1/app/listing", body)
	if got := appsFound(t, tolu, nil); strings.Contains(got, "Gorro") {
		t.Fatalf("seen before it was looked at: %s", got)
	}
	if n := toJSON(w.ops.must(200, "GET", "/v1/ops/home/needs", nil)["needs"]); !strings.Contains(n, `"key":"app_listings"`) {
		t.Fatalf("Home does not say one waits: %s", n)
	}
	w.decideListing(t, "refuse", "Say what a loan costs.")
	if out := w.owner.must(200, "GET", "/v1/app/listing", nil); out["note"] != "Say what a loan costs." || out["waiting"] != false {
		t.Fatalf("refused: %v", out)
	}
	w.listed(t, body)
	w.owner.must(409, "PUT", "/v1/app/listing", body) // what people see already

	// Found: by its words, by one near them, by kind; never by others.
	for _, q := range []map[string]any{nil, {"q": "find my app"}, {"q": "esusu"}, {"q": "savings"}, {"q": "gorro ajo"}, {"kind": "money"}} {
		if got := appsFound(t, tolu, q); !strings.Contains(got, `"line":"Savings, loans and Ajo"`) || !strings.Contains(got, `"added":false`) || !strings.Contains(got, `"known":false`) || strings.Contains(got, w.tenant.String()) {
			t.Fatalf("%v: %s", q, got)
		}
	}
	for _, q := range []map[string]any{{"q": "plumber"}, {"q": "x"}, {"q": "'; drop"}, {"kind": "health"}} {
		if got := appsFound(t, tolu, q); strings.Contains(got, "Gorro") {
			t.Fatalf("%v: %s", q, got)
		}
	}
	tolu.must(400, "POST", "/v1/discover/apps", map[string]any{"kind": "banks"})
	if got := toJSON(tolu.must(200, "POST", "/v1/discover/home", nil)); !strings.Contains(got, `"apps":[{`) {
		t.Fatalf("the first screen: %s", got)
	}
	// One for businesses only is not found on a person's own side.
	only := `UPDATE business_app_versions SET document = jsonb_set(document, '{for}', $2) WHERE tenant_id = $1`
	w.exec(t, only, w.tenant, `["businesses"]`)
	if got := appsFound(t, tolu, nil); strings.Contains(got, `"handle":"gorro"`) {
		t.Fatalf("for businesses only, found: %s", got)
	}
	w.exec(t, only, w.tenant, `["people","businesses"]`)
	one := toJSON(tolu.must(200, "GET", "/v1/discover/apps/gorro", nil))
	if !strings.Contains(one, "Gorro Savings Limited") || !strings.Contains(one, `"asks":["name","phone"]`) || !strings.Contains(one, "Your Gorro") || strings.Contains(one, "gorro.example") {
		t.Fatalf("one: %s", one)
	}

	// Theirs.
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	w.srv.WaitBackground()
	if got := appsFound(t, tolu, nil); !strings.Contains(got, `"added":true`) {
		t.Fatalf("theirs: %s", got)
	}

	// A change waits while people see what was looked at.
	body["line"] = "Save and borrow"
	w.owner.must(200, "PUT", "/v1/app/listing", body)
	if got := appsFound(t, tolu, nil); !strings.Contains(got, "Savings, loans and Ajo") {
		t.Fatalf("a change before it was looked at: %s", got)
	}
	// Written back to what people see: what was sent waits no more.
	body["line"] = "Savings, loans and Ajo"
	if out := w.owner.must(200, "PUT", "/v1/app/listing", body); out["waiting"] != false {
		t.Fatalf("taken back: %v", out)
	}
	if got := toJSON(w.ops.must(200, "GET", "/v1/ops/app-listings?waiting=1", nil)["listings"]); strings.Contains(got, "Save and borrow") {
		t.Fatalf("it still waits: %s", got)
	}
	w.owner.must(409, "PUT", "/v1/app/listing", body)
	body["line"] = "Save and borrow"
	w.owner.must(200, "PUT", "/v1/app/listing", body)
	w.decideListing(t, "approve", "")
	if got := appsFound(t, tolu, nil); !strings.Contains(got, "Save and borrow") {
		t.Fatalf("the change: %s", got)
	}

	// Paused, off, and too few: out at once, and back.
	gone := func(why string) {
		t.Helper()
		if got := appsFound(t, tolu, nil); strings.Contains(got, "Gorro") {
			t.Fatalf("%s: %s", why, got)
		}
		tolu.must(404, "GET", "/v1/discover/apps/gorro", nil)
	}
	back := func() {
		t.Helper()
		if got := appsFound(t, tolu, nil); !strings.Contains(got, "Gorro") {
			t.Fatalf("not back: %s", got)
		}
	}
	w.owner.must(200, "POST", "/v1/app/pause", map[string]any{"paused": true})
	gone("paused")
	w.owner.must(200, "POST", "/v1/app/pause", map[string]any{"paused": false})
	back()
	delete(body, "send")
	body["on"] = false
	w.owner.must(200, "PUT", "/v1/app/listing", body)
	gone("off")
	body["on"] = true
	w.owner.must(200, "PUT", "/v1/app/listing", body)
	back()
	w.srv.DiscoverAppsFrom = 0
	if got := appsFound(t, tolu, nil); !strings.Contains(got, `"shown":false`) || strings.Contains(got, "Gorro") {
		t.Fatalf("one of ten: %s", got)
	}
	if got := tolu.must(200, "POST", "/v1/discover/home", nil); got["apps"] != nil {
		t.Fatalf("one of ten, first screen: %v", got["apps"])
	}
	w.srv.DiscoverAppsFrom = 1

	// Who reported it does not see it; others do. Then Taskiem takes it out.
	tolu.must(202, "POST", "/v1/me/apps/gorro/report", map[string]any{"reason": "scam"})
	if got := appsFound(t, tolu, nil); strings.Contains(got, "Gorro") {
		t.Fatalf("reported: %s", got)
	}
	ada, _, _, _ := w.person(t, "+2348031119072")
	if got := appsFound(t, ada, nil); !strings.Contains(got, "Gorro") {
		t.Fatalf("another person: %s", got)
	}
	w.decideListing(t, "remove", "People told us of false messages.")
	ada.must(404, "GET", "/v1/discover/apps/gorro", nil)
	if out := w.owner.must(200, "GET", "/v1/app/listing", nil); out["live"] != nil || out["note"] != "People told us of false messages." {
		t.Fatalf("taken out: %v", out)
	}
	// The business's own role cannot put it in Discover.
	if n := w.count(t, `SELECT count(*) FROM information_schema.column_privileges WHERE grantee = 'taskiem_app' AND table_name = 'app_listings' AND privilege_type IN ('UPDATE', 'INSERT') AND column_name IN ('live', 'decided_note')`); n != 0 {
		t.Fatalf("the app's role writes what people see: %d", n)
	}
}

// A card's words are all looked at, and nothing on an example can be pressed.
func TestExampleIsBare(t *testing.T) {
	var a bizapps.Answer
	if err := json.Unmarshal([]byte(`{"type":"list","title":"Rides","open":true,"rows":[{"title":"Bike","sub":"Now","state":{"text":"Late","tone":"bad"},"button":{"label":"Go","link":"https://x.example"}}],
		"buttons":[{"label":"Pay","command":"pay"}],"photo":{"link":"https://x.example/a.png","words":"A bike"}}`), &a); err != nil {
		t.Fatal(err)
	}
	b := a.Bare()
	if b.Buttons != nil || b.Photo != nil || b.Open || b.Rows[0].Button != nil || a.Rows[0].Button == nil {
		t.Fatalf("not bare: %+v", b)
	}
	if got := strings.Join(b.Says(), "|"); got != "Late|Now|Bike|Rides" {
		t.Fatalf("says %q", got)
	}
}
