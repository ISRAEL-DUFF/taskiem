package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/bizapps/bizappstest"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// appWorld is a Taskiem with Gorro on it: a company with its own system
// (bizappstest), its web address proved, its key made.
type appWorld struct {
	*youPayWorld
	gorro  *bizappstest.Company
	owner  *client
	tenant uuid.UUID
	code   func() string
	key    string
	ops    *opsClient
	pass   *webauthntest.Authenticator
}

func newAppWorld(t *testing.T) *appWorld {
	t.Helper()
	y := newYouPayWorld(t)
	w := &appWorld{youPayWorld: y, gorro: bizappstest.New(t)}
	w.srv.AppsGuard = w.gorro.Guard()
	w.owner = w.world.tenant(t, "Gorro Savings", "owner@gorro.test")
	w.code = keyCodes(t, w.world, enrol(t, w.owner))
	w.tenant = w.id(t, "Gorro Savings")
	w.prove(t, w.tenant, "https://gorro.example")
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": w.gorro.Document(), "rev": 0})
	w.key = w.newKey(t, "new")
	w.gorro.Keys(w.key)
	return w
}

func (w *appWorld) id(t *testing.T, name string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT id FROM tenants WHERE name = $1`, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (w *appWorld) prove(t *testing.T, tenant uuid.UUID, site string) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO embed_sites (id, tenant_id, origin, method, token, verified_at, created_by) VALUES ($1, $2, $3, 'dns', 'taskiem-site-verify=' || repeat('a', 32), now(), 'test')`,
		uuid.New(), tenant, site); err != nil {
		t.Fatal(err)
	}
}

func (w *appWorld) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (w *appWorld) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), q, args...); err != nil {
		t.Fatal(err)
	}
}

func (w *appWorld) newKey(t *testing.T, action string) string {
	t.Helper()
	out := w.owner.must(200, "PUT", "/v1/app/connection", map[string]any{"action": action, "totp": w.code()})
	k, _ := out["key"].(string)
	return k
}

// live publishes the app and has Taskiem's people check the company.
func (w *appWorld) live(t *testing.T) {
	t.Helper()
	out := w.owner.must(200, "POST", "/v1/app/publish", nil)
	if out["waiting"] == nil || !strings.Contains(toJSON(out["waiting"]), `"first"`) || out["live"] != nil {
		t.Fatalf("the first one waits: %v", out)
	}
	w.approve(t)
}

func (w *appWorld) approve(t *testing.T) {
	t.Helper()
	if w.ops == nil {
		w.srv.RequireAdminPasskeys, w.srv.Ops = false, &api.OpsSettings{}
		w.ops, w.pass = enrolOperator(t, w.world, "op@taskiem.test")
	}
	apps := w.ops.must(200, "GET", "/v1/ops/apps?waiting=1", nil)["apps"].([]any)
	i := slices.IndexFunc(apps, func(x any) bool { return x.(map[string]any)["tenant"] == w.tenant.String() })
	if i < 0 {
		t.Fatalf("not waiting: %v", apps)
	}
	if n := toJSON(w.ops.must(200, "GET", "/v1/ops/home/needs", nil)["needs"]); !strings.Contains(n, `"key":"business_apps"`) {
		t.Fatalf("Home does not say one waits: %s", n)
	}
	target := w.tenant.String() + "/approve"
	body := map[string]any{"version": apps[i].(map[string]any)["version"], "words": "Gorro Savings Limited"}
	w.ops.must(403, "POST", "/v1/ops/apps/"+target, body)
	body["step_up"] = w.ops.stepUp(w.pass, "ops.app.approve", w.tenant.String())
	w.ops.must(200, "POST", "/v1/ops/apps/"+target, body)
}

// appCards are the app cards among messages.
func appCards(t *testing.T, out map[string]any) []map[string]any {
	t.Helper()
	var cards []map[string]any
	for _, x := range out["messages"].([]any) {
		m := x.(map[string]any)
		if m["kind"] != "app" {
			continue
		}
		var c map[string]any
		if err := json.Unmarshal([]byte(m["text"].(string)), &c); err != nil {
			t.Fatal(err)
		}
		c["message"] = m["id"]
		cards = append(cards, c)
	}
	return cards
}

func oneCard(t *testing.T, out map[string]any, view string) map[string]any {
	t.Helper()
	cs := appCards(t, out)
	if len(cs) != 1 || cs[0]["view"] != view {
		t.Fatalf("want one %s card: %v", view, out)
	}
	return cs[0]
}

func saysApp(t *testing.T, c *client, text, view string) map[string]any {
	t.Helper()
	return oneCard(t, c.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"text": text}), view)
}

var allSees = []string{"name", "phone"}

// The done-when of phase A1 (docs/spec/business-apps.md): a company with
// its own system answers /gorro for the right person, a wrong signature is
// refused, and a person who types another's number learns nothing.
func TestBusinessApp(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	tolu, toluID, _, _ := w.person(t, "+2348031119061")
	ada, _, _, _ := w.person(t, "+2348031119062")
	w.gorro.Save("+2348031119061", 45_000)
	w.gorro.Save("+2348031119062", 7_777)

	// Not added yet: what it is and what it would see, and nothing sent.
	w.gorro.Forget()
	add := saysApp(t, tolu, "/gorro", "add")
	if a := toJSON(add["app"]); !strings.Contains(a, "Gorro Savings Limited") || !strings.Contains(a, `"asks":["name","phone"]`) || strings.Contains(a, "gorro.example") {
		t.Fatalf("the add sheet: %s", a)
	}
	tolu.must(409, "POST", "/v1/me/apps/gorro/commands/balance", nil)
	if got, _ := w.gorro.Seen(); len(got) != 0 {
		t.Fatalf("sent before it was added: %+v", got)
	}
	// An unknown word says so; a near miss is not offered.
	if got, _, _ := youSays(t, tolu, "/gorrro"); !strings.Contains(got, "/gorrro") || strings.Contains(got, "Gorro") {
		t.Fatalf("a near miss: %q", got)
	}
	tolu.must(404, "GET", "/v1/me/apps/find?handle=gorrro", nil)

	// Added: the home card, from Gorro's own books, by who is signed in.
	home := oneCard(t, tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees}), "answer")
	if !strings.Contains(toJSON(home["answer"]), "₦45,000") {
		t.Fatalf("home: %v", home)
	}
	w.srv.WaitBackground()
	ada.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	w.srv.WaitBackground()
	seen, _ := w.gorro.Seen()
	kinds := ""
	ids := map[string]bool{}
	for _, q := range seen {
		kinds += q.Kind + " "
		ids[q.Customer.ID] = true
		if q.Mode != bizapps.ModeLive || q.Customer.PhoneVerifiedAt == nil {
			t.Errorf("what was sent: %+v", q)
		}
	}
	if !strings.Contains(kinds, "added") || len(ids) != 2 {
		t.Fatalf("told: %s, %d ids", kinds, len(ids))
	}
	if strings.Contains(toJSON(seen), toluID.String()) {
		t.Error("Taskiem's own id of a person was sent")
	}

	// Exact words, words of a command, and the name without "/".
	for _, say := range []string{"/gorro balance", "gorro balance", "/Gorro  balance."} {
		if c := saysApp(t, tolu, say, "answer"); !strings.Contains(toJSON(c["answer"]), "₦45,000") {
			t.Fatalf("%q: %v", say, c)
		}
	}
	// Ada's number typed by Tolu changes nothing: who is asking is who is
	// signed in. The command has no such field, so it is not even asked.
	w.gorro.Forget()
	tolu.do("POST", "/v1/me/apps/gorro/commands/balance", map[string]any{"input": map[string]any{"phone": "+2348031119062"}})
	saysApp(t, tolu, "/gorro balance 08031119062", "answer")
	seen, _ = w.gorro.Seen()
	for _, q := range seen {
		if q.Customer.Phone != "+2348031119061" {
			t.Fatalf("another's number: %+v", q)
		}
	}
	if all := toJSON(tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)); strings.Contains(all, "7,777") {
		t.Fatal("Tolu saw Ada's savings")
	}

	// What it said is drawn once and kept as it was.
	list := saysApp(t, tolu, "/gorro statement", "answer")
	if list["answer"].(map[string]any)["type"] != "list" {
		t.Fatalf("statement: %v", list)
	}
	if c := saysApp(t, tolu, "/gorro journey", "answer"); c["answer"].(map[string]any)["type"] != "steps" {
		t.Fatalf("steps: %v", c)
	}

	// What it does: the list, when the word after is none of its own.
	if c := saysApp(t, tolu, "/gorro dance for me", "pick"); len(c["options"].([]any)) != 5 {
		t.Fatalf("the list: %v", c)
	}

	// The business sees that it was asked, by whom only as cus_, and the
	// audit log says who opened one.
	reqs := w.owner.must(200, "GET", "/v1/app/requests", nil)
	if s := toJSON(reqs); strings.Contains(s, "803111") || strings.Contains(s, toluID.String()) || !strings.Contains(s, "cus_") {
		t.Fatalf("the business's list: %s", s)
	}
	first := reqs["requests"].([]any)[0].(map[string]any)["id"].(string)
	if one := w.owner.must(200, "GET", "/v1/app/requests/"+first, nil); one["kept"] != true {
		t.Fatalf("one request: %v", one)
	}
	if !strings.Contains(toJSON(w.owner.must(200, "GET", "/v1/audit", nil)), "app.request.open") {
		t.Error("opening one is not in the audit log")
	}
	if p := w.owner.must(200, "GET", "/v1/app/people", nil); p["added"] != float64(2) {
		t.Fatalf("people: %v", p)
	}
	// Another business sees none of it.
	other := w.world.tenant(t, "Bola Bakes", "bola@bola.test")
	other.must(404, "GET", "/v1/app/requests/"+first, nil)
	if o := other.must(200, "GET", "/v1/app", nil); o["status"] != "none" {
		t.Fatalf("another business: %v", o)
	}

	// Removed: the word asks to add it again, and nothing is sent.
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	w.srv.WaitBackground()
	seen, _ = w.gorro.Seen()
	if seen[len(seen)-1].Kind != bizapps.KindRemoved {
		t.Fatalf("not told of the removal: %+v", seen[len(seen)-1])
	}
	saysApp(t, tolu, "/gorro balance", "add")
}

// A wrong signature is refused by a system that checks, and one that does
// not check cannot be published; a key is changed with both working.
func TestBusinessAppKeys(t *testing.T) {
	w := newAppWorld(t)
	w.owner.must(403, "PUT", "/v1/app/connection", map[string]any{"action": "new"})

	// Its system does not accept our key yet.
	w.gorro.Keys("tka_not_this_one")
	if out := w.owner.must(200, "POST", "/v1/app/check", nil); out["ok"] != false || len(out["problems"].([]any)) != 0 {
		t.Fatalf("the wrong key: %v", out)
	}
	w.owner.must(422, "POST", "/v1/app/publish", nil)
	// One that answers whatever the signature is.
	w.gorro.Keys(w.key)
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		_, _ = rw.Write([]byte(`{"answer":{"type":"text","text":"Hello"}}`))
		return true
	})
	if out := w.owner.must(200, "POST", "/v1/app/check", nil); out["ok"] != false {
		t.Fatalf("a system that checks nothing: %v", out)
	}
	w.gorro.Behave(nil)
	if out := w.owner.must(200, "POST", "/v1/app/check", nil); out["ok"] != true {
		t.Fatalf("the check: %v", out)
	}
	w.live(t)

	tolu, _, _, _ := w.person(t, "+2348031119063")
	w.gorro.Save("+2348031119063", 100)
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	next := w.newKey(t, "new")
	for _, keys := range [][]string{{w.key}, {next}} {
		w.gorro.Keys(keys...)
		saysApp(t, tolu, "/gorro balance", "answer")
	}
	w.newKey(t, "finish")
	saysApp(t, tolu, "/gorro balance", "answer")
	w.gorro.Keys(w.key)
	if c := saysApp(t, tolu, "/gorro balance", "trouble"); c["trouble"] != "refused" {
		t.Fatalf("the old key: %v", c)
	}
	// Nowhere is a key read back.
	if s := toJSON(w.owner.must(200, "GET", "/v1/app", nil)) + toJSON(w.owner.must(200, "GET", "/v1/audit", nil)); strings.Contains(s, next) || strings.Contains(s, w.key) {
		t.Fatal("a key was shown twice")
	}
}

// A command that changes something: what will happen first, then once on
// the person's yes, however often it is sent; its values never sent to the
// phone; a yes nobody else can give.
func TestBusinessAppYes(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	tolu, _, _, _ := w.person(t, "+2348031119064")
	ada, _, _, _ := w.person(t, "+2348031119065")
	w.gorro.Save("+2348031119064", 10_000)
	home := oneCard(t, tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees}), "answer")
	ada.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})

	form := saysApp(t, tolu, "/gorro move", "form")
	if form["form"] == nil {
		t.Fatalf("the form: %v", form)
	}
	move := func(amount any) map[string]any {
		return tolu.must(200, "POST", "/v1/me/apps/gorro/commands/move", map[string]any{"input": map[string]any{"amount": amount, "to": "Rent"}})
	}
	w.gorro.Forget()
	card := oneCard(t, move(500), "confirm")
	req := card["request"].(string)
	seen, _ := w.gorro.Seen()
	if len(seen) != 1 || !seen[0].Preview || card["state"] != "asking" || !strings.Contains(toJSON(card["answer"]), "No fee") || !strings.Contains(toJSON(card["pairs"]), "500") {
		t.Fatalf("what will happen: %v %+v", card, seen)
	}
	ada.must(404, "POST", "/v1/me/app-requests/"+req+"/confirm", nil)
	done := oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+req+"/confirm", nil), "answer")
	if !strings.Contains(toJSON(done["answer"]), "₦9,500") {
		t.Fatalf("done: %v", done)
	}
	tolu.must(409, "POST", "/v1/me/app-requests/"+req+"/confirm", nil)
	// The card in the chat now says it was done.
	for _, c := range appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if c["message"] == card["message"] && c["state"] != "done" {
			t.Fatalf("the card after yes: %v", c)
		}
	}
	// Refused with a reason; no; and a button, whose values stay here.
	if c := oneCard(t, move(50_000), "sorry"); !strings.Contains(c["sorry"].(string), "₦9,500") {
		t.Fatalf("too much: %v", c)
	}
	no := oneCard(t, move(100), "confirm")["request"].(string)
	tolu.must(204, "POST", "/v1/me/app-requests/"+no+"/cancel", nil)
	tolu.must(409, "POST", "/v1/me/app-requests/"+no+"/confirm", nil)
	btn := home["answer"].(map[string]any)["buttons"].([]any)[1].(map[string]any)
	if btn["input"] != nil || btn["token"] == nil {
		t.Fatalf("the button: %v", btn)
	}
	ada.must(404, "POST", "/v1/me/app-buttons/"+btn["token"].(string), nil)
	if c := oneCard(t, tolu.must(200, "POST", "/v1/me/app-buttons/"+btn["token"].(string), nil), "confirm"); !strings.Contains(toJSON(c["answer"]), "Move ₦500 to Rent") {
		t.Fatalf("the button pressed: %v", c)
	}

	// The answer to a yes is lost: it is not known, and asking again is the
	// same request, done once.
	lost := oneCard(t, move(1_000), "confirm")["request"].(string)
	drop := true
	w.gorro.Behave(func(rw http.ResponseWriter, r *http.Request, q bizapps.Request) bool {
		if q.Command != "move" || q.Preview || !drop {
			return false
		}
		drop = false
		// Done at Gorro, and the line cut before it could say so.
		w.gorro.Do(r.Header.Get(bizapps.HeaderRequest), q)
		panic(http.ErrAbortHandler)
	})
	oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+lost+"/confirm", nil), "unknown")
	// Still down when asked again: still not known, never "it did not happen".
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		http.Error(rw, "no", http.StatusUnauthorized)
		return true
	})
	oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+lost+"/confirm", nil), "unknown")
	w.gorro.Behave(nil)
	again := oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+lost+"/confirm", nil), "answer")
	if !strings.Contains(toJSON(again["answer"]), "₦8,500") {
		t.Fatalf("asked again: %v", again)
	}
	if c := saysApp(t, tolu, "/gorro balance", "answer"); !strings.Contains(toJSON(c["answer"]), "₦8,500") {
		t.Fatalf("done more than once: %v", c)
	}
	sent := tolu.must(200, "GET", "/v1/me/apps/gorro/sent", nil)
	if s := toJSON(sent); !strings.Contains(s, "+2348031119064") || !strings.Contains(s, "1,000") {
		t.Fatalf("what was sent: %s", s)
	}
}

// A system that is down, slow or answers what cannot be shown: said in
// Taskiem's words with the last home card and its time; asked once a minute
// after five failures, and its owners told once.
func TestBusinessAppDown(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	tolu, _, _, _ := w.person(t, "+2348031119066")
	w.gorro.Save("+2348031119066", 900)
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	calls := 0
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		calls++
		http.Error(rw, "SECRET-STACK-TRACE", http.StatusInternalServerError)
		return true
	})
	for i := range 6 {
		c := saysApp(t, tolu, "/gorro balance", "trouble")
		if c["trouble"] != "down" || !strings.Contains(toJSON(c["last"]), "₦900") || c["last_at"] == nil || strings.Contains(toJSON(c), "SECRET") {
			t.Fatalf("down (%d): %v", i, c)
		}
	}
	at := calls
	saysApp(t, tolu, "/gorro balance", "trouble")
	if calls != at {
		t.Fatalf("asked %d times more inside the minute", calls-at)
	}
	w.srv.WaitBackground()
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE title LIKE '%system is not answering%'`); n != 1 {
		t.Fatalf("the owner told %d times of one outage", n)
	}
	if st := w.owner.must(200, "GET", "/v1/app", nil)["connection"].(map[string]any); st["failing_since"] == nil {
		t.Fatalf("its health: %v", st)
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE app_connections SET ask_after = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	w.gorro.Behave(nil)
	saysApp(t, tolu, "/gorro balance", "answer")
	if st := w.owner.must(200, "GET", "/v1/app", nil)["connection"].(map[string]any); st["fails"] != float64(0) {
		t.Fatalf("back: %v", st)
	}
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		_, _ = rw.Write([]byte(`{"answer":{"type":"text","text":"Enter your PIN here"}}`))
		return true
	})
	if c := saysApp(t, tolu, "/gorro balance", "trouble"); c["trouble"] != "nonsense" || strings.Contains(toJSON(c), "Enter your PIN") {
		t.Fatalf("one that asks for a PIN: %v", c)
	}
}

// A change of a name, the address or what it sees waits for Taskiem's
// people while the old version answers; another change is live at once;
// paused, stopped and closed say so.
func TestBusinessAppVersions(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	tolu, _, _, _ := w.person(t, "+2348031119067")
	w.gorro.Save("+2348031119067", 900)
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": []string{"phone"}})
	w.srv.WaitBackground()
	seen, _ := w.gorro.Seen()
	if last := seen[len(seen)-1]; last.Customer.Name != "" {
		t.Fatalf("a name they did not agree to: %+v", last)
	}
	tolu.must(409, "PATCH", "/v1/me/apps/gorro", map[string]any{"sees": []string{"phone", "email"}})

	put := func(change func(d map[string]any)) map[string]any {
		d := w.gorro.Document()
		change(d)
		rev := w.owner.must(200, "GET", "/v1/app", nil)["rev"]
		w.owner.must(409, "PUT", "/v1/app", map[string]any{"document": d, "rev": rev.(float64) + 1})
		w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": rev})
		return w.owner.must(200, "POST", "/v1/app/publish", nil)
	}
	if out := put(func(d map[string]any) { d["about"] = "Save with friends" }); out["waiting"] != nil || out["live"].(map[string]any)["version"] != float64(2) {
		t.Fatalf("a small change: %v", out)
	}
	out := put(func(d map[string]any) { d["sees"], d["name"] = []any{"name", "phone", "email"}, "Gorro Plus" })
	if s := toJSON(out["waiting"]); !strings.Contains(s, "sees") || !strings.Contains(s, "name") {
		t.Fatalf("a change people are asked about: %v", out)
	}
	if a := tolu.must(200, "GET", "/v1/me/apps/gorro", nil)["app"].(map[string]any); a["name"] != "Gorro" {
		t.Fatalf("live before it was checked: %v", a)
	}
	w.approve(t)
	a := tolu.must(200, "GET", "/v1/me/apps/gorro", nil)["app"].(map[string]any)
	if a["name"] != "Gorro Plus" || !strings.Contains(toJSON(a["asks"]), "email") || strings.Contains(toJSON(a["sees"]), "email") {
		t.Fatalf("once checked: %v", a)
	}

	// Its word is its own: another business cannot take it, nor one that
	// looks like it.
	other := w.world.tenant(t, "Fake Gorro", "fake@fake.test")
	d := w.gorro.Document()
	d["handle"] = "g0rro"
	if o := other.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 0}); !strings.Contains(toJSON(o["problems"]), "another company's") {
		t.Fatalf("a look-alike: %v", o["problems"])
	}
	other.must(422, "POST", "/v1/app/publish", nil)

	w.owner.must(200, "POST", "/v1/app/pause", map[string]any{"paused": true})
	if c := saysApp(t, tolu, "/gorro balance", "trouble"); c["trouble"] != "paused" {
		t.Fatalf("paused: %v", c)
	}
	w.owner.must(200, "POST", "/v1/app/pause", map[string]any{"paused": false})
	stop := w.tenant.String() + "/stop"
	w.ops.must(200, "POST", "/v1/ops/apps/"+stop, map[string]any{"words": "People told us of false messages.", "step_up": w.ops.stepUp(w.pass, "ops.app.stop", w.tenant.String())})
	if c := saysApp(t, tolu, "/gorro balance", "trouble"); c["trouble"] != "stopped" || !strings.Contains(c["note"].(string), "false messages") {
		t.Fatalf("stopped: %v", c)
	}
	tolu.must(409, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": []string{}})
	w.owner.must(409, "POST", "/v1/app/close", map[string]any{"handle": "gorroo"})
	w.owner.must(403, "POST", "/v1/app/close", map[string]any{"handle": "gorro"})
	w.owner.must(200, "POST", "/v1/app/close", map[string]any{"handle": "gorro", "totp": w.code()})
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	if n := w.count(t, `SELECT count(*) FROM app_handles WHERE handle = 'gorro' AND free_at > now() + interval '11 months'`); n != 1 {
		t.Fatalf("the word is not kept for 12 months: %d", n)
	}
}

// Plain words: the model is told only of the apps this person added,
// can answer only with one of their commands, and is never given what an
// app answered. An app not named is offered, not asked.
func TestBusinessAppWords(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	var prompts []string
	fake := &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		p := ai.PromptText(req)
		prompts = append(prompts, p)
		kind := `{"kind":"cannot","id":"","pick":"","values":[],"command":"","reply":"I cannot do that."}`
		if strings.Contains(p, "gorro.balance") {
			kind = `{"kind":"tool","id":"gorro.balance","pick":"","values":[],"command":"","reply":""}`
		}
		return &ai.Response{Text: kind}, nil
	}}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: fake}
	tolu, _, _, _ := w.person(t, "+2348031119068")
	w.gorro.Save("+2348031119068", 45_321)
	youSays(t, tolu, "abeg how far with wetin I don keep for that place")
	if len(prompts) != 1 || strings.Contains(prompts[0], "gorro") {
		t.Fatalf("told of an app not added: %v", prompts)
	}
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	for _, want := range []int{202, 202, 202, 429} {
		tolu.must(want, "POST", "/v1/me/apps/gorro/report", map[string]any{"reason": "scam", "note": "It asked for my PIN"})
	}
	tolu.must(400, "POST", "/v1/me/apps/gorro/report", map[string]any{"reason": "boring"})
	tolu.must(404, "POST", "/v1/me/apps/nobody/report", map[string]any{"reason": "scam"})
	if c := saysApp(t, tolu, "abeg how much I don save for gorro so far", "answer"); !strings.Contains(toJSON(c["answer"]), "₦45,321") {
		t.Fatalf("named: %v", c)
	}
	w.gorro.Forget()
	c := saysApp(t, tolu, "abeg how much money I don keep so far", "pick")
	if o := toJSON(c["options"]); !strings.Contains(o, "balance") {
		t.Fatalf("offered: %v", c)
	}
	if seen, _ := w.gorro.Seen(); len(seen) != 0 {
		t.Fatal("asked, though it was not named")
	}
	if all := strings.Join(prompts, "\n"); strings.Contains(all, "45,321") {
		t.Fatal("the model was given what an app answered")
	}
}

// Commands answered by a workflow: the person filled in by Taskiem as
// trigger.customer; one that looks people up by what they type is refused.
func TestBusinessAppWorkflow(t *testing.T) {
	w := newAppWorld(t)
	const where = `{"schema":"wd/v1","id":"wf_where","version":1,"name":"My card","trigger":{"type":"manual"},"inputs":{"schema":{"type":"object","properties":{}}},
		"outputs":[{"name":"who","type":"string","title":"Who","description":"Who","value":"=steps.look.output.who","public":true}],
		"tool":{"name":"My card","command":"my-card","about":"Where your card is","for":"customers","answer":{"type":"text","text":"='Card of ' + outputs.who"}},
		"steps":[{"id":"look","type":"transform","config":{"output":{"who":"=trigger.customer.phone == '+2348031119069' && has(trigger.customer.name) ? 'the right one' : 'someone else'"}}}]}`
	wf := publishFlow(t, w.owner, where)
	d := w.gorro.Document()
	d["commands"] = append(d["commands"].([]any), map[string]any{"name": "card", "about": "Where your card is", "workflow": wf})
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})
	w.live(t)
	tolu, _, _, _ := w.person(t, "+2348031119069")
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			default:
				w.env.Drain(t)
			}
		}
	}()
	defer func() { close(stop); <-stopped }()
	c := saysApp(t, tolu, "/gorro card", "answer")
	if !strings.Contains(toJSON(c["answer"]), "Card of the right one") {
		t.Fatalf("a workflow's answer: %v", c)
	}

	// One that looks people up by what they type is refused, in words.
	const typed = `{"schema":"wd/v1","id":"wf_typed","version":1,"name":"Look up","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","required":["phone"],"properties":{"phone":{"type":"string","title":"Phone number"}}}},
		"outputs":[{"name":"n","type":"string","title":"N","description":"N","value":"=string(steps.find.output.status)","public":true}],
		"tool":{"name":"Look up","command":"look-up","about":"Look someone up","for":"customers","answer":{"type":"text","text":"=outputs.n"}},
		"steps":[{"id":"find","type":"http","config":{"method":"GET","url":"='https://api.gorro.example/people/' + trigger.body.phone"}}]}`
	bad := publishFlow(t, w.owner, typed)
	d["commands"] = append(d["commands"].([]any), map[string]any{"name": "find", "about": "Look someone up", "workflow": bad})
	out := w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 2})
	if s := toJSON(out["problems"]); !strings.Contains(s, "Anyone could type someone else's") {
		t.Fatalf("a typed look-up: %s", s)
	}
	w.owner.must(422, "POST", "/v1/app/publish", nil)
}

// A person who deletes their account: their apps and what was kept of
// theirs go, and the company sees that they left.
func TestBusinessAppPersonGone(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	// With no wallet, which would have to be emptied first.
	tolu, _ := phoneIn(t, w.world, w.sms, "+2348031119070", appDevice(uuid.NewString()))
	w.gorro.Save("+2348031119070", 10)
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	saysApp(t, tolu, "/gorro balance", "answer")
	w.srv.WaitBackground()
	ctx := context.Background()
	// What they agreed to pay again and again ends with them too.
	w.exec(t, `INSERT INTO app_agreements (id, tenant_id, person_id, customer_id, request_id, handle, app_name, company, ref, what_for, starts, amount_kobo, every, months, state, until, agreed_at, agreed_with, joined_on, ends_on)
		SELECT gen_random_uuid(), tenant_id, person_id, customer_id, id, 'gorro', 'Gorro', 'Gorro', 'm-1', 'Plan', 'date', 1000, 'month', 12, 'active', now(), now(), 'pin', now(), now() + interval '300 days' FROM app_requests WHERE person_id IS NOT NULL LIMIT 1`)
	w.exec(t, `INSERT INTO app_agreement_payments (id, tenant_id, agreement_id, person_id, seq, on_day, amount_kobo, what_for, next_at) SELECT gen_random_uuid(), tenant_id, id, person_id, 1, now(), 1000, 'Plan', now() FROM app_agreements`)
	tolu.must(202, "POST", "/v1/me/delete/start", map[string]any{"via": "sms"})
	tolu.must(200, "POST", "/v1/me/delete", map[string]any{"confirm": true, "code": w.sms.code(t, "+2348031119070")})
	var apps, kept, here int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM person_apps), (SELECT count(*) FROM app_requests WHERE person_id IS NOT NULL OR input IS NOT NULL OR answer IS NOT NULL),
		(SELECT count(*) FROM app_customers WHERE removed_at IS NULL OR home IS NOT NULL)`).Scan(&apps, &kept, &here); err != nil || apps+kept+here != 0 {
		t.Fatalf("kept: %d apps, %d requests, %d customers: %v", apps, kept, here, err)
	}
	if n := w.count(t, `SELECT (SELECT count(*) FROM app_agreements WHERE state = 'ended' AND ended_why = 'removed' AND person_id IS NULL) + (SELECT count(*) FROM app_agreement_payments WHERE state = 'cancelled' AND next_at IS NULL AND person_id IS NULL)
		+ (SELECT count(*) FROM app_agreement_events WHERE what = 'ended')`); n != 3 {
		t.Fatalf("their repeated payment did not end: %d of 3", n)
	}
	w.srv.WaitBackground()
	if seen, _ := w.gorro.Seen(); seen[len(seen)-1].Kind != bizapps.KindRemoved {
		t.Fatalf("the company was not told they left: %+v", seen[len(seen)-1])
	}
	if r := w.owner.must(200, "GET", "/v1/app/requests", nil)["requests"].([]any); len(r) < 2 {
		t.Fatalf("that it was asked stays: %v", r)
	}
}

// What the review of phase A1 found: another spelling of its word waits
// for Taskiem as any change does; a no to one person does not switch the
// app off for all; one whose business is suspended can still be removed;
// what a person has not said yes to is not the company's to read; and a
// close wins over a publish on its way.
func TestBusinessAppReviewed(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	ctx := context.Background()
	tolu, _, _, _ := w.person(t, "+2348031119071")
	w.gorro.Save("+2348031119071", 900)
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})

	// Another spelling: the live one goes on until the new one is checked,
	// and is still found after.
	d := w.gorro.Document()
	d["handle"] = "gorr0"
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": w.owner.must(200, "GET", "/v1/app", nil)["rev"]})
	w.owner.must(403, "POST", "/v1/app/publish", nil)
	if out := w.owner.must(200, "POST", "/v1/app/publish", map[string]any{"totp": w.code()}); !strings.Contains(toJSON(out["waiting"]), "handle") {
		t.Fatalf("another spelling: %v", out)
	}
	saysApp(t, tolu, "/gorro balance", "answer")
	tolu.must(200, "GET", "/v1/me/apps/find?handle=gorro", nil)
	tolu.must(404, "GET", "/v1/me/apps/find?handle=gorr0", nil)
	w.approve(t)
	for _, word := range []string{"gorro", "gorr0"} {
		if a := tolu.must(200, "GET", "/v1/me/apps/"+word, nil)["app"].(map[string]any); a["handle"] != "gorr0" || a["added"] != true {
			t.Fatalf("%s: %v", word, a)
		}
	}

	// A no to one person, however often, is not a system that is down.
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		http.Error(rw, "no such thing", http.StatusNotFound)
		return true
	})
	for range 6 {
		tolu.must(200, "POST", "/v1/me/apps/gorr0/commands/balance", nil)
	}
	w.gorro.Behave(nil)
	oneCard(t, tolu.must(200, "POST", "/v1/me/apps/gorr0/commands/balance", nil), "answer")

	// What was filled in and not said yes to, and what an admin who may not
	// see customers' details is shown.
	card := oneCard(t, tolu.must(200, "POST", "/v1/me/apps/gorr0/commands/move", map[string]any{"input": map[string]any{"amount": 123, "to": "School fees"}}), "confirm")
	req := "/v1/app/requests/" + card["request"].(string)
	if s := toJSON(w.owner.must(200, "GET", req, nil)["input"]); s != "null" {
		t.Fatalf("not said yes to: %s", s)
	}
	tolu.must(200, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/confirm", nil)
	if s := toJSON(w.owner.must(200, "GET", req, nil)["input"]); !strings.Contains(s, "School fees") {
		t.Fatalf("said yes to: %s", s)
	}
	bob := addMember(t, w.world, w.owner, "bob", "admin")
	if o := bob.must(200, "GET", req, nil); o["hidden"] != true || o["answer"] != nil || strings.Contains(toJSON(o), "School fees") {
		t.Fatalf("an admin: %v", o)
	}

	// Closed while a publish is being tried: it stays closed.
	d["about"] = "Save with friends"
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": w.owner.must(200, "GET", "/v1/app", nil)["rev"]})
	// Its business suspended: it is still on their list, and goes.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, w.tenant); err != nil {
		t.Fatal(err)
	}
	if a := tolu.must(200, "GET", "/v1/me/apps/gorr0", nil)["app"].(map[string]any); a["status"] != "stopped" {
		t.Fatalf("suspended: %v", a)
	}
	tolu.must(204, "DELETE", "/v1/me/apps/gorr0", nil)
	if a := tolu.must(200, "GET", "/v1/me/apps", nil)["apps"].([]any); len(a) != 0 {
		t.Fatalf("still there: %v", a)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET status = 'active' WHERE id = $1`, w.tenant); err != nil {
		t.Fatal(err)
	}
	tolu.must(204, "DELETE", "/v1/me/apps/gorr0", nil) // again, from another device
	closed := false
	w.gorro.Behave(func(http.ResponseWriter, *http.Request, bizapps.Request) bool {
		if !closed {
			closed = true
			w.owner.must(200, "POST", "/v1/app/close", map[string]any{"handle": "gorr0", "totp": w.code()})
		}
		return false
	})
	w.owner.must(409, "POST", "/v1/app/publish", nil)
	if o := w.owner.must(200, "GET", "/v1/app", nil); !closed || o["status"] != "closed" {
		t.Fatalf("closed, then published: %v", o["status"])
	}
}

// A workflow that changes things: cut off after the yes, it is asked again
// under the same number and runs once; one that fails is not offered again;
// and its run names the person by their id at this company alone.
func TestBusinessAppWorkflowOnce(t *testing.T) {
	w := newAppWorld(t)
	const book = `{"schema":"wd/v1","id":"wf_book","version":1,"name":"Book","trigger":{"type":"manual"},"inputs":{"schema":{"type":"object","properties":{}}},
		"outputs":[{"name":"n","type":"string","title":"N","description":"N","value":"='done'","public":true}],
		"tool":{"name":"Book","command":"book","about":"Book a visit","for":"customers","answer":{"type":"text","text":"=outputs.n"}},
		"steps":[{"id":"book","type":"http","retry":{"max":0},"config":{"class":"unsafe_write","method":"POST","url":"https://nowhere.gorro.invalid/book"}}]}`
	d := w.gorro.Document()
	d["commands"] = append(d["commands"].([]any), map[string]any{"name": "book", "about": "Book a visit", "workflow": publishFlow(t, w.owner, book)})
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})
	w.live(t)
	tolu, toluID, _, _ := w.person(t, "+2348031119072")
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": []string{}})
	ctx := context.Background()
	id := oneCard(t, tolu.must(200, "POST", "/v1/me/apps/gorro/commands/book", nil), "confirm")["request"].(string)

	// The server stopped between the yes and the start.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE app_requests SET state = 'working', tries = 1, ended_at = now() - interval '5 minutes' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		found = found || c["request"] == id && c["view"] == "unknown" && c["state"] == "unknown"
	}
	if !found {
		t.Fatal("the card does not say that it is not known")
	}
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			default:
				w.env.Drain(t)
			}
		}
	}()
	defer func() { close(stop); <-stopped }()
	c := oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+id+"/confirm", nil), "trouble")
	if c["trouble"] != "unfinished" || c["help"] == nil {
		t.Fatalf("one that failed: %v", c)
	}
	tolu.must(409, "POST", "/v1/me/app-requests/"+id+"/confirm", nil)

	// The same, stopped after the start: the run it started is found.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE app_requests SET state = 'working', run_id = NULL, ended_at = now() - interval '5 minutes' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+id+"/confirm", nil), "trouble")
	var runs int
	var by string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), min(started_by) FROM runs WHERE tenant_id = $1`, w.tenant).Scan(&runs, &by); err != nil || runs != 1 || !strings.HasPrefix(by, "app:cus_") {
		t.Fatalf("%d runs, started by %s: %v", runs, by, err)
	}
	if s := toJSON(w.owner.must(200, "GET", "/v1/runs", nil)); strings.Contains(s, toluID.String()) {
		t.Fatalf("Taskiem's own id of a person: %s", s)
	}
}

// A business removed for good takes its app with it, and its word stays
// nobody's for 12 months: whoever took it would meet its customers.
func TestBusinessAppBusinessRemoved(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	ctx := context.Background()
	tolu, _, _, _ := w.person(t, "+2348031119072")
	w.gorro.Save("+2348031119072", 900)
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	saysApp(t, tolu, "/gorro balance", "answer")
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	claim := func() (out string) {
		t.Helper()
		other := uuid.New()
		exec(`INSERT INTO tenants (id, name, plan_id) SELECT $1, 'Another', plan_id FROM tenants WHERE id = $2`, other, w.tenant)
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{other}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT taskiem_app_handle_claim($1, 'gorro', $2)`, other, bizapps.FoldHandle("gorro")).Scan(&out)
		}); err != nil {
			t.Fatal(err)
		}
		return out
	}
	exec(`UPDATE tenants SET status = 'suspended' WHERE id = $1`, w.tenant)
	exec(`INSERT INTO tenant_closings (tenant_id, reason, closed_by, reminded_at, remove_at, try_at) VALUES ($1, 'They stopped trading', 'boss@taskiem.test', now(), now() - interval '1 minute', now() - interval '1 minute')`, w.tenant)
	if err := w.srv.ClosingSweep(ctx); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	for _, table := range []string{"business_apps", "business_app_versions", "app_connections", "person_apps", "app_customers", "app_requests"} {
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM `+table+` WHERE tenant_id = $1`, w.tenant).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s: %d left (%v)", table, n, err)
		}
	}
	if a := tolu.must(200, "GET", "/v1/me/apps", nil)["apps"].([]any); len(a) != 0 {
		t.Errorf("still on their list: %v", a)
	}
	if got := claim(); got != "taken" {
		t.Errorf("its word the next day: %s", got)
	}
	exec(`UPDATE tenant_closings SET removed_at = now() - interval '13 months' WHERE tenant_id = $1`, w.tenant)
	if got := claim(); got != "ok" {
		t.Errorf("its word a year on: %s", got)
	}
}

// What the review of the first phase found: each was wrong once.
func TestBusinessAppReviewFound(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	ctx := context.Background()
	const number = "+2348031119074"
	tolu, _, _, _ := w.person(t, number)
	w.gorro.Save(number, 9000)
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": " /Gorro ", "sees": allSees})
	w.srv.WaitBackground()
	move := func(amount any, more ...string) map[string]any {
		in := map[string]any{"input": map[string]any{"amount": amount, "to": "Rent"}}
		for _, k := range more {
			in[k] = true
		}
		return in
	}
	const ask = "/v1/me/apps/gorro/commands/move"

	// A value past its limit is said, field by field; on an open form, there.
	if c := oneCard(t, tolu.must(200, "POST", ask, move(0)), "form"); c["note"] != "How much: it must be 1 or more." {
		t.Fatalf("a form over its limit: %v", c["note"])
	}
	if out := tolu.must(422, "POST", ask, move(0, "form")); !strings.Contains(toJSON(out), "1 or more") {
		t.Fatalf("on the open form: %v", out)
	}

	// What was filled in is kept on the card, so trying again asks the same.
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		http.Error(rw, "down", http.StatusInternalServerError)
		return true
	})
	if c := oneCard(t, tolu.must(200, "POST", ask, move(500)), "trouble"); !strings.Contains(toJSON(c["values"]), "500") {
		t.Fatalf("trying again would send nothing: %v", c)
	}
	// One that cannot be shown is kept for the company, as it came.
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		_, _ = rw.Write([]byte(`{"answer":{"type":"party"}}`))
		return true
	})
	saysApp(t, tolu, "/gorro balance", "trouble")
	w.gorro.Behave(nil)
	first := w.owner.must(200, "GET", "/v1/app/requests", nil)["requests"].([]any)[0].(map[string]any)["id"].(string)
	if one := toJSON(w.owner.must(200, "GET", "/v1/app/requests/"+first, nil)["answer"]); !strings.Contains(one, "party") || !strings.Contains(one, "200") {
		t.Fatalf("what came back: %s", one)
	}
	if s := toJSON(tolu.must(200, "GET", "/v1/me/apps/gorro/sent", nil)["sent"]); !strings.Contains(s, `"trouble":"nonsense"`) || !strings.Contains(s, "You added it") {
		t.Fatalf("what the person sees went: %s", s)
	}

	// A detail taken back is no longer sent.
	tolu.must(200, "PATCH", "/v1/me/apps/gorro", map[string]any{"sees": []string{"name"}})
	saysApp(t, tolu, "/gorro balance", "sorry") // it no longer knows who asks
	seen, _ := w.gorro.Seen()
	if last := seen[len(seen)-1].Customer; last.Phone != "" || last.PhoneVerifiedAt != nil {
		t.Fatalf("sent after it was taken back: %+v", last)
	}
	tolu.must(200, "PATCH", "/v1/me/apps/gorro", map[string]any{"sees": allSees})

	// A yes nobody gave in time is over everywhere; the 7 days take what
	// was filled in, and one never known cannot be asked about after.
	old := oneCard(t, tolu.must(200, "POST", ask, move(700)), "confirm")["request"].(string)
	w.exec(t, `UPDATE app_requests SET created_at = now() - interval '31 minutes', needs_at = now() - interval '31 minutes' WHERE id = $1`, old)
	for _, at := range []struct {
		c    *client
		path string
	}{{tolu, "/v1/me/apps/gorro/sent"}, {w.owner, "/v1/app/requests"}} {
		if s := toJSON(at.c.must(200, "GET", at.path, nil)); !strings.Contains(s, `"state":"expired"`) {
			t.Fatalf("%s: %s", at.path, s)
		}
	}
	lost := oneCard(t, tolu.must(200, "POST", ask, move(800)), "confirm")["request"].(string)
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		http.Error(rw, "down", http.StatusInternalServerError)
		return true
	})
	oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+lost+"/confirm", nil), "unknown")
	w.gorro.Behave(nil)
	w.exec(t, `UPDATE app_requests SET created_at = now() - interval '8 days', ended_at = now() - interval '8 days' WHERE id = $1`, lost)
	if _, err := w.env.DB.App.Exec(ctx, `SELECT taskiem_app_sealed_purge()`); err != nil {
		t.Fatal(err)
	}
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE id = $1 AND input IS NULL AND answer IS NULL`, lost); n != 1 {
		t.Fatal("kept past 7 days")
	}
	if s := toJSON(tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)); !strings.Contains(s, `\"state\":\"lost\"`) {
		t.Fatal("a card 8 days old still offers to ask again")
	}
	tolu.must(409, "POST", "/v1/me/app-requests/"+lost+"/confirm", nil)

	// Removed while it waited for a yes: the yes does nothing.
	waits := oneCard(t, tolu.must(200, "POST", ask, move(900)), "confirm")["request"].(string)
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	w.srv.WaitBackground()
	w.gorro.Forget()
	if code, _ := tolu.do("POST", "/v1/me/app-requests/"+waits+"/confirm", nil); code < 400 {
		t.Fatalf("a yes after it was removed: %d", code)
	}
	if got, _ := w.gorro.Seen(); len(got) != 0 {
		t.Fatalf("done after it was removed: %+v", got)
	}

	// An address that is no longer the business's is sent nothing.
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	w.srv.WaitBackground()
	w.gorro.Forget()
	w.exec(t, `UPDATE embed_sites SET verified_at = NULL WHERE tenant_id = $1`, w.tenant)
	if c := saysApp(t, tolu, "/gorro balance", "trouble"); c["trouble"] != "down" {
		t.Fatalf("an address not proved: %v", c)
	}
	if got, _ := w.gorro.Seen(); len(got) != 0 {
		t.Fatalf("sent to an address not proved: %+v", got)
	}
	w.exec(t, `UPDATE embed_sites SET verified_at = now() WHERE tenant_id = $1`, w.tenant)

	// Its business suspended: said so to who has it, who may still report it.
	w.exec(t, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, w.tenant)
	if c := saysApp(t, tolu, "/gorro balance", "trouble"); c["trouble"] != "stopped" {
		t.Fatalf("suspended: %v", c)
	}
	tolu.must(202, "POST", "/v1/me/apps/gorro/report", map[string]any{"reason": "scam"})
	w.exec(t, `UPDATE tenants SET status = 'active' WHERE id = $1`, w.tenant)

	// The person is known by another id at another company.
	var here, there string
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT customer_id FROM app_customers LIMIT 1`).Scan(&here)
	}); err != nil {
		t.Fatal(err)
	}
	w.world.tenant(t, "Bola Bakes", "bola@bola.test")
	bola := w.id(t, "Bola Bakes")
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{bola}, func(tx pgx.Tx) error {
		var err error
		there, err = w.env.Vault.CustomerID(ctx, tx, bola, userID(t, tolu))
		return err
	}); err != nil || there == here {
		t.Fatalf("the same id at two companies: %v", err)
	}
}

// A form behind a workflow may not ask for a secret either, and what an app
// says is read before people see it.
func TestBusinessAppWordsChecked(t *testing.T) {
	w := newAppWorld(t)
	const pin = `{"schema":"wd/v1","id":"wf_pin","version":1,"name":"My card","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","required":["code"],"properties":{"code":{"type":"string","title":"Your PIN"}}}},
		"outputs":[{"name":"who","type":"string","title":"Who","description":"Who","value":"=steps.look.output.who","public":true}],
		"tool":{"name":"My card","command":"my-card","about":"Where your card is","for":"customers","answer":{"type":"text","text":"=outputs.who"}},
		"steps":[{"id":"look","type":"transform","config":{"output":{"who":"you"}}}]}`
	d := w.gorro.Document()
	own := d["commands"].([]any)
	d["commands"] = append(slices.Clone(own), map[string]any{"name": "card", "about": "Where your card is", "workflow": publishFlow(t, w.owner, pin)})
	if s := toJSON(w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})["problems"]); !strings.Contains(s, "No app may ask for a PIN") {
		t.Fatalf("a workflow that asks for a PIN: %s", s)
	}
	d["commands"], d["about"] = own, "Double your money here"
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 2})
	if out := w.owner.must(422, "POST", "/v1/app/publish", nil); out["code"] != "app_not_ready" || !strings.Contains(toJSON(out["problems"]), "Taskiem does not allow") {
		t.Fatalf("words Taskiem does not allow: %v", out)
	}
}
