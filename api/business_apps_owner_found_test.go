package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// What the review of every phase found on the business's side and on
// Taskiem's.

func (w *appWorld) draft(t *testing.T, change func(d map[string]any)) float64 {
	t.Helper()
	d := w.gorro.Document()
	change(d)
	return w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": w.owner.must(200, "GET", "/v1/app", nil)["rev"]})["rev"].(float64)
}

// opsDo is a decision of Taskiem's people with their passkey.
func (w *appWorld) opsDo(t *testing.T, want int, action, op string, body map[string]any) map[string]any {
	t.Helper()
	body["step_up"] = w.ops.stepUp(w.pass, "ops.app."+op, w.tenant.String())
	return w.ops.must(want, "POST", "/v1/ops/apps/"+w.tenant.String()+"/"+action, body)
}

func (w *appWorld) opsApp(t *testing.T, query string) map[string]any {
	t.Helper()
	for _, x := range w.ops.must(200, "GET", "/v1/ops/apps"+query, nil)["apps"].([]any) {
		if m := x.(map[string]any); m["tenant"] == w.tenant.String() {
			return m
		}
	}
	return nil
}

// What is published is the draft whoever pressed it looked at.
func TestBusinessAppPublishesWhatWasSeen(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	rev := w.draft(t, func(d map[string]any) { d["about"] = "Second" })
	w.draft(t, func(d map[string]any) { d["about"] = "Somebody else's" })
	if out := w.owner.must(409, "POST", "/v1/app/publish", map[string]any{"rev": rev}); !strings.Contains(toJSON(out), "someone changed the app") {
		t.Fatalf("an older draft: %v", out)
	}
	// Changed while it is tried: what was tried is not what is there.
	rev = w.draft(t, func(d map[string]any) { d["about"] = "Third" })
	var once sync.Once
	w.gorro.Behave(func(http.ResponseWriter, *http.Request, bizapps.Request) bool {
		once.Do(func() { w.draft(t, func(d map[string]any) { d["about"] = "Fourth" }) })
		return false
	})
	w.owner.must(409, "POST", "/v1/app/publish", map[string]any{"rev": rev})
	w.gorro.Behave(nil)
	if out := w.owner.must(200, "POST", "/v1/app/publish", map[string]any{"rev": rev + 1}); out["live"].(map[string]any)["version"] != float64(2) {
		t.Fatalf("the one that was seen: %v", out)
	}
}

// Words on a form are looked at as the others are.
func TestBusinessAppFormWords(t *testing.T) {
	w := newAppWorld(t)
	field := func(f string) func(map[string]any) {
		return func(d map[string]any) {
			d["commands"] = append(d["commands"].([]any), map[string]any{"name": "say", "about": "Say something", "input": json.RawMessage(`{"properties":{"a":` + f + `}}`)})
		}
	}
	w.draft(t, field(`{"type":"string","title":"Taskiem security check"}`))
	if s := toJSON(w.owner.must(422, "POST", "/v1/app/publish", nil)); !strings.Contains(s, "take the word Taskiem out") {
		t.Fatalf("in Taskiem's name: %s", s)
	}
	w.draft(t, func(map[string]any) {})
	w.live(t)
	for what, change := range map[string]func(map[string]any){
		"a choice": field(`{"type":"string","title":"Word","enum":["Yes","Trainers, Ponzi edition"]}`),
		"a title":  field(`{"type":"string","title":"Ponzi edition, which size"}`),
		"hours": func(d map[string]any) {
			d["help"] = map[string]any{"phone": "+2348030000000", "hours": "Ponzi edition, 9 to 5"}
		},
	} {
		w.draft(t, change)
		if out := w.owner.must(422, "POST", "/v1/app/publish", nil); !strings.Contains(toJSON(out["problems"]), "Taskiem does not allow") {
			t.Errorf("%s: %v", what, out["problems"])
		}
	}
}

// A company changes its word once a year, and may go back to the one it
// left; not on and on from word to word.
func TestBusinessAppWordOnceAYear(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	to := func(handle string, want int) {
		t.Helper()
		w.draft(t, func(d map[string]any) { d["handle"] = handle })
		w.owner.must(want, "POST", "/v1/app/publish", map[string]any{"totp": w.code()})
		if want == 200 {
			w.approve(t)
		}
	}
	// Live for more than a year: one change.
	w.exec(t, `UPDATE app_handles SET live_at = now() - interval '400 days' WHERE tenant_id = $1`, w.tenant)
	to("gorrosave", 200)
	// Back to the old word, which has been live for more than a year, and
	// then on to a third: that was the way round.
	to("gorro", 200)
	to("gorrothree", 422)
	if n := w.count(t, `SELECT count(*) FROM app_handles WHERE handle = 'gorrothree'`); n != 0 {
		t.Fatal("the third word is held")
	}
	w.exec(t, `UPDATE app_handles SET free_at = now() - interval '1 day' WHERE tenant_id = $1 AND free_at IS NOT NULL`, w.tenant)
	to("gorrothree", 200)
}

// An app never live that Taskiem stopped or refused leaves its record when
// it is closed: the next one of this business still has it.
func TestBusinessAppRecordStays(t *testing.T) {
	w := newAppWorld(t)
	w.live(t) // only for its operators
	other := w.world.tenant(t, "Fresh", "owner@fresh.test")
	w.tenant, w.owner = w.id(t, "Fresh"), other
	w.prove(t, w.tenant, "https://gorro.example")
	fresh := func(d map[string]any) { d["handle"] = "freshsave" }
	d := w.gorro.Document()
	fresh(d)
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 0})
	code := keyCodes(t, w.world, enrol(t, other))
	w.gorro.Keys(w.owner.must(200, "PUT", "/v1/app/connection", map[string]any{"action": "new", "totp": code()})["key"].(string))
	w.owner.must(200, "POST", "/v1/app/publish", nil)
	w.opsDo(t, 200, "refuse", "refuse", map[string]any{"version": 1, "words": "This name is another bank's."})
	w.opsDo(t, 200, "stop", "stop", map[string]any{"words": "It copies a bank."})
	w.owner.must(200, "POST", "/v1/app/close", map[string]any{"handle": "freshsave"})
	out := w.owner.must(200, "GET", "/v1/app", nil)
	if out["status"] != "none" {
		t.Fatalf("closed: %v", out)
	}
	w.owner.must(404, "POST", "/v1/app/close", map[string]any{"handle": "freshsave"})
	if a := w.opsApp(t, ""); a == nil || a["stopped_note"] != "It copies a bank." {
		t.Fatalf("the record went: %v", a)
	}
	// Begun again, as from nothing: stopped still, and its next version
	// comes with why the last was refused.
	out = w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 0})
	if !strings.Contains(toJSON(out), "It copies a bank.") {
		t.Fatalf("no longer stopped: %v", out)
	}
	w.gorro.Keys(w.owner.must(200, "PUT", "/v1/app/connection", map[string]any{"action": "new", "totp": code()})["key"].(string))
	w.owner.must(200, "POST", "/v1/app/publish", nil)
	a := w.opsApp(t, "?waiting=1")
	if a == nil || a["version"] != float64(2) || a["refused_note"] != "This name is another bank's." {
		t.Fatalf("the next version: %v", a)
	}
	// One nobody looked at simply goes.
	plain := w.world.tenant(t, "Plain", "owner@plain.test")
	id := w.id(t, "Plain")
	d["handle"] = "plainsave"
	plain.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 0})
	plain.must(200, "POST", "/v1/app/close", map[string]any{"handle": "plainsave"})
	if n := w.count(t, `SELECT count(*) FROM business_apps WHERE tenant_id = $1`, id); n != 0 {
		t.Fatal("an empty record was kept")
	}
}

// The licence Taskiem's people were shown, and the day to look again.
func TestBusinessAppLicence(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	w.srv.WaitBackground()
	if w.opsApp(t, "?waiting=1") != nil {
		t.Fatal("it waits for nothing")
	}
	day := func(n int) string { return time.Now().UTC().AddDate(0, 0, n).Format(time.DateOnly) }
	w.opsDo(t, 422, "look", "approve", map[string]any{"words": "Gorro Savings Limited", "look_again": day(-1)})
	w.opsDo(t, 422, "look", "approve", map[string]any{"words": "Gorro Savings Limited", "licence": "x"})
	w.opsDo(t, 200, "look", "approve", map[string]any{"words": "Gorro Savings Limited", "licence": " CBN  MFB 1234 ", "look_again": day(200)})
	a := w.opsApp(t, "")
	if a["licence"] != "CBN MFB 1234" || a["look_again"] != day(200) || a["look_due"] != false || w.opsApp(t, "?waiting=1") != nil {
		t.Fatalf("written down: %v", a)
	}
	// Within 30 days, and after: it is on the list of what waits.
	for _, n := range []int{20, -3} {
		w.exec(t, `UPDATE business_apps SET look_again = $2::date WHERE tenant_id = $1`, w.tenant, day(n))
		if a = w.opsApp(t, "?waiting=1"); a == nil || a["look_due"] != true || a["state"] != "live" {
			t.Fatalf("%d days: %v", n, a)
		}
	}
	// A new version approved with neither said keeps them; with an empty
	// day there is nothing to look at again.
	w.draft(t, func(d map[string]any) { d["name"] = "Gorro Plus" })
	w.owner.must(200, "POST", "/v1/app/publish", nil)
	w.approve(t)
	if a = w.opsApp(t, "?waiting=1"); a == nil || a["licence"] != "CBN MFB 1234" {
		t.Fatalf("kept: %v", a)
	}
	w.opsDo(t, 200, "look", "approve", map[string]any{"words": "Gorro Savings Limited", "look_again": ""})
	if w.opsApp(t, "?waiting=1") != nil {
		t.Fatal("looked at, and it still waits")
	}
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE action = 'ops.app.approve' AND detail::text LIKE '%CBN MFB 1234%'`); n != 1 {
		t.Fatalf("in the audit log: %d", n)
	}
}

// What a stranger was shown is with what was tried, for Taskiem's people.
func TestBusinessAppStrangerIsSeen(t *testing.T) {
	w := newAppWorld(t)
	w.owner.must(200, "POST", "/v1/app/publish", nil)
	w.approve(t)
	tried := toJSON(w.opsApp(t, "")["tried"])
	if !strings.Contains(tried, "does not know") || !strings.Contains(tried, `"got":"Sorry: `) {
		t.Fatalf("tried: %s", tried)
	}
}

// Closed at once: whoever has it is told, once, by the round, also when the
// server stopped in between.
func TestBusinessAppClosedNowIsTold(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	noon := time.Now().UTC()
	w.srv.AppNow = func() time.Time { return time.Date(noon.Year(), noon.Month(), noon.Day(), 11, 0, 0, 0, time.UTC) }
	tolu, _, _, _ := w.person(t, "+2348031119401")
	ada, _, _, _ := w.person(t, "+2348031119402")
	for _, c := range []*client{tolu, ada} {
		c.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": []string{}})
	}
	ada.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	w.owner.must(200, "POST", "/v1/app/close", map[string]any{"handle": "gorro", "totp": w.code()})
	w.srv.WaitBackground()
	round := func(want int) {
		t.Helper()
		if n, err := w.srv.RunAppClosings(t.Context()); err != nil || n != want {
			t.Fatalf("told %d, want %d: %v", n, want, err)
		}
	}
	round(1)
	round(0)
	n := 0
	for _, c := range appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if c["view"] == "trouble" && c["trouble"] == "closed" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d cards say it closed", n)
	}
}

// The workflows a start made are in no chat before its app is live; the
// business's other tools for customers are.
func TestBusinessAppStartNotInChatsYet(t *testing.T) {
	w := newAppWorld(t)
	tablesOn(t, w.world)
	salon := w.world.tenant(t, "Ada Salon", "owner@salon.test")
	w.tenant = w.id(t, "Ada Salon")
	app := salon.must(201, "POST", "/v1/app/start", map[string]any{"start": "booking", "handle": "adasalon", "name": "Ada Salon", "who": "tables"})["app"].(map[string]any)
	publishFlow(t, salon, `{"schema":"wd/v1","id":"wf_hours","version":1,"name":"Hours","trigger":{"type":"manual"},"inputs":{"schema":{"type":"object","properties":{}}},
		"outputs":[{"name":"n","type":"string","title":"N","description":"N","value":"='9 to 5'","public":true}],
		"tool":{"name":"Hours","command":"hours","about":"When we are open","for":"customers","answer":{"type":"text","text":"=outputs.n"}},
		"steps":[{"id":"a","type":"transform","config":{"output":{"x":1}}}]}`)
	offered := func() string {
		t.Helper()
		out, err := w.srv.CustomerCommands(context.Background(), w.tenant)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(out, " ")
	}
	if got := offered(); got != "hours" {
		t.Fatalf("before the app is live: %q", got)
	}
	doc := app["document"].(map[string]any)
	doc["help"] = map[string]any{"phone": "+2348031234567"}
	salon.must(200, "PUT", "/v1/app", map[string]any{"document": doc, "rev": app["rev"]})
	salon.must(200, "POST", "/v1/app/publish", nil)
	w.approve(t)
	if got := offered(); !strings.Contains(got, "hours") || len(strings.Fields(got)) < 2 {
		t.Fatalf("once it is live: %q", got)
	}
}

// Two people start an app in the same second: one is made, and the other
// leaves no table behind.
func TestBusinessAppStartedTwice(t *testing.T) {
	w := newAppWorld(t)
	tablesOn(t, w.world)
	salon := w.world.tenant(t, "Ada Salon", "owner@salon.test")
	ask := map[string]any{"start": "booking", "handle": "adasalon", "name": "Ada Salon", "who": "tables"}
	codes := make([]int, 2)
	var all sync.WaitGroup
	for i := range codes {
		all.Go(func() { codes[i], _ = salon.do("POST", "/v1/app/start", ask) })
	}
	all.Wait()
	if codes[0]+codes[1] != 201+409 {
		t.Fatalf("answered %v", codes)
	}
	if n := len(salon.must(200, "GET", "/v1/tables", nil)["tables"].([]any)); n != 1 {
		t.Fatalf("%d tables for one app", n)
	}
	// Refused once its tables were there already.
	shop := w.world.tenant(t, "Ada Gym", "owner@gym.test")
	w.exec(t, `CREATE FUNCTION too_late() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RAISE EXCEPTION ''too late''; END'`)
	w.exec(t, `CREATE TRIGGER too_late BEFORE INSERT ON business_apps FOR EACH ROW EXECUTE FUNCTION too_late()`)
	ask["handle"] = "adagym"
	if code, out := shop.do("POST", "/v1/app/start", ask); code < 400 {
		t.Fatalf("made: %v", out)
	}
	if left := shop.must(200, "GET", "/v1/tables", nil)["tables"].([]any); len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
}

// With no test address, the company's real system is asked about a real
// person only by those who may see customers' details.
func TestBusinessAppTryForSomeone(t *testing.T) {
	w := newAppWorld(t)
	w.gorro.Save("+2348031119410", 88_000)
	dev := addMember(t, w.world, w.owner, "dev", "admin")
	try := map[string]any{"command": "balance", "phone": "+2348031119410"}
	if out := dev.must(403, "POST", "/v1/app/try", try); !strings.Contains(toJSON(out), "real person") {
		t.Fatalf("an admin: %v", out)
	}
	dev.must(200, "POST", "/v1/app/try", map[string]any{"command": "balance"})
	w.owner.must(200, "POST", "/v1/app/try", try)
	w.draft(t, func(d map[string]any) { d["connection"].(map[string]any)["test_url"] = w.gorro.URL() })
	dev.must(200, "POST", "/v1/app/try", try)
}

// What a business is told of a version let through says who has it.
func TestBusinessAppApprovedForSome(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	w.draft(t, func(d map[string]any) { d["name"] = "Gorro Plus" })
	w.owner.must(200, "POST", "/v1/app/publish", map[string]any{"to": "team"})
	w.approve(t)
	w.srv.WaitBackground()
	var body string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT body FROM notifications WHERE tenant_id = $1 AND title = 'Your new version was approved' LIMIT 1`, w.tenant).Scan(&body); err != nil || !strings.Contains(body, "Your own people have version 2") {
		t.Fatalf("told %q: %v", body, err)
	}
}
