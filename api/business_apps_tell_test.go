package api_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// Messages a company starts: to those who have its app, until they mute it,
// within the limits, each once; and a yes or no that goes back.
func TestBusinessAppTells(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119091")
	lagos, _ := time.LoadLocation("Africa/Lagos")
	d := time.Now().In(lagos)
	clock := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, lagos)
	w.srv.AppNow = func() time.Time { return clock }
	own := keyFor(t, w.owner, "", "app.answer")
	cus := tolu.must(200, "GET", "/v1/me/apps/gorro/sent", nil)["customer"].(map[string]any)["id"].(string)
	msg := func(id, kind string, more map[string]any) map[string]any {
		m := map[string]any{"customer": cus, "id": id, "kind": kind, "answer": map[string]any{"type": "card", "title": "₦21,000 " + id, "sub": "Your last loan repayment",
			"state": map[string]any{"text": "Due tomorrow", "tone": "bad"}, "buttons": []any{map[string]any{"label": "Your journey", "command": "journey"}}}}
		if kind == bizapps.TellAsk {
			m["answer"] = map[string]any{"type": "card", "title": "Send ₦80,000 to Musa " + id}
		}
		for k, v := range more {
			m[k] = v
		}
		return m
	}
	tell := func(want int, m map[string]any) map[string]any {
		t.Helper()
		return own.must(want, "POST", "/v1/app/tell", m)
	}
	told := func(has string) []map[string]any {
		t.Helper()
		var out []map[string]any
		for _, c := range appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
			if c["view"] == "told" && strings.Contains(toJSON(c["answer"]), has) {
				out = append(out, c)
			}
		}
		return out
	}

	keyFor(t, w.owner, "", "run.read").must(403, "POST", "/v1/app/tell", msg("a", "due", nil))
	tell(404, msg("a", "due", map[string]any{"customer": "cus_aaaaaaaaaaaaaaaaaaaa"}))
	tell(422, msg("a", "news", nil))
	tell(204, msg("a", "due", nil))
	tell(204, msg("a", "due", nil)) // the same twice is once
	tell(409, msg("a", "due", map[string]any{"answer": map[string]any{"type": "text", "text": "Another"}}))
	c := told("₦21,000 a")
	if len(c) != 1 || c[0]["tell"].(map[string]any)["kind"] != "due" || c[0]["state"] != nil {
		t.Fatalf("the message: %v", c)
	}
	btn := c[0]["answer"].(map[string]any)["buttons"].([]any)[0].(map[string]any)
	oneCard(t, tolu.must(200, "POST", "/v1/me/app-buttons/"+btn["token"].(string), nil), "answer")
	// Not an app's yes or no: nothing to say to it.
	tolu.must(404, "POST", "/v1/me/app-requests/"+c[0]["request"].(string)+"/say", map[string]any{"yes": true})

	// One a day about what is due, and offers only when they asked for them.
	if s := toJSON(tell(429, msg("b", "due", nil))); !strings.Contains(s, "One a day") || !strings.Contains(s, "08:00") {
		t.Fatalf("a second about money in a day: %s", s)
	}
	tell(409, msg("o1", "offer", nil))
	tolu.must(200, "PATCH", "/v1/me/apps/gorro", map[string]any{"offers": true})
	if a := tolu.must(200, "GET", "/v1/me/apps/gorro", nil)["app"].(map[string]any); a["offers"] != true || a["reminders"] != true {
		t.Fatalf("offers are on: %v", a)
	}
	tell(204, msg("o1", "offer", nil))

	// An ask: said once, told to the company under one number.
	tell(204, msg("k1", "ask", map[string]any{"yes": "Agree", "no": "Not now", "for": "24h"}))
	ask := told("Musa k1")[0]
	if ask["state"] != "asking" || ask["until"] == nil || ask["tell"].(map[string]any)["yes"] != "Agree" {
		t.Fatalf("the ask: %v", ask)
	}
	say := "/v1/me/app-requests/" + ask["request"].(string) + "/say"
	ada, _, _, _ := w.person(t, "+2348031119092")
	ada.must(404, "POST", say, map[string]any{"yes": true})
	tolu.must(409, "POST", "/v1/me/app-requests/"+ask["request"].(string)+"/cancel", nil)
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		http.Error(rw, "broken", http.StatusInternalServerError)
		return true
	})
	tolu.must(409, "POST", say, map[string]any{"yes": true})
	if s := chatState(t, tolu, ask); s != "unknown" {
		t.Fatalf("a yes that may have arrived: %v", s)
	}
	tolu.must(409, "POST", say, map[string]any{"yes": false}) // never both
	w.gorro.Behave(nil)
	if c := oneCard(t, tolu.must(200, "POST", say, map[string]any{"yes": true}), "answer"); !strings.Contains(toJSON(c), "2 of 3") {
		t.Fatalf("what the company said: %v", c)
	}
	tolu.must(409, "POST", say, map[string]any{"yes": true})
	if e := w.gorro.Events(); len(e) != 1 || e[0].ID != "k1" || !e[0].Yes {
		t.Fatalf("the company was told: %v", e)
	}
	if a := told("Musa k1")[0]; a["state"] != "done" || a["tell"].(map[string]any)["said"] != true {
		t.Fatalf("the ask, answered: %v", a)
	}

	// Three a day is the most, but for their security; and not at night.
	tell(429, msg("x", "done", nil))
	tell(204, msg("s", "security", nil))
	clock = clock.Add(10 * time.Hour)
	tell(429, msg("y", "changed", nil))
	tell(204, msg("s2", "security", nil))
	clock = clock.Add(14 * time.Hour)
	tell(204, msg("k2", "ask", nil))
	no := told("Musa k2")[0]
	if c := oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+no["request"].(string)+"/say", map[string]any{"yes": false}), "answer"); !strings.Contains(toJSON(c), "Gorro has your answer") {
		t.Fatalf("a no: %v", c)
	}
	if s := toJSON(tolu.must(200, "GET", "/v1/me/apps/gorro/sent", nil)); !strings.Contains(s, "You answered Yes") || !strings.Contains(s, "You answered No") {
		t.Fatalf("what went to it: %s", s)
	}
	w.owner.must(200, "GET", "/v1/app/requests", nil)

	// Muted, and removed.
	tolu.must(200, "PATCH", "/v1/me/apps/gorro", map[string]any{"reminders": false})
	tell(409, msg("m", "security", nil))
	tolu.must(200, "PATCH", "/v1/me/apps/gorro", map[string]any{"reminders": true})
	w.owner.must(200, "POST", "/v1/app/pause", map[string]any{"paused": true})
	tell(409, msg("m", "done", nil))
	w.owner.must(200, "POST", "/v1/app/pause", map[string]any{"paused": false})
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	tell(404, msg("m", "done", nil))
}

// A workflow that ends after the person left the chat: they are told once,
// and what it answered is kept.
func TestBusinessAppRunTold(t *testing.T) {
	w := newAppWorld(t)
	const where = `{"schema":"wd/v1","id":"wf_where","version":1,"name":"My card","trigger":{"type":"manual"},"inputs":{"schema":{"type":"object","properties":{}}},
		"outputs":[{"name":"who","type":"string","title":"Who","description":"Who","value":"=steps.look.output.who","public":true}],
		"tool":{"name":"My card","command":"my-card","about":"Where your card is","for":"customers","answer":{"type":"text","text":"='Card ' + outputs.who"}},
		"steps":[{"id":"look","type":"transform","config":{"output":{"who":"is ready"}}}]}`
	d := w.gorro.Document()
	d["commands"] = append(d["commands"].([]any), map[string]any{"name": "card", "about": "Where your card is", "workflow": publishFlow(t, w.owner, where)})
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})
	w.live(t)
	tolu, _, _, _ := w.person(t, "+2348031119093")
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	c := saysApp(t, tolu, "/gorro card", "answer")
	round := func(want int) {
		t.Helper()
		if n, err := w.srv.TellAppRuns(t.Context()); err != nil || n != want {
			t.Fatalf("told %d, want %d: %v", n, want, err)
		}
	}
	// As it is when nobody was there to see its end.
	left := func(ago string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(t.Context(), `UPDATE app_requests SET state = 'working', answer = NULL, ended_at = NULL, created_at = now() - $2::interval WHERE id = $1`, c["request"], ago); err != nil {
			t.Fatal(err)
		}
	}
	left("10 seconds")
	round(0) // they may be looking still
	left("2 minutes")
	round(1)
	round(0)
	var state string
	var kept bool
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT state, answer IS NOT NULL FROM app_requests WHERE id = $1`, c["request"]).Scan(&state, &kept); err != nil || state != "done" || !kept {
		t.Fatalf("settled: %s %v %v", state, kept, err)
	}
	left("2 minutes")
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	round(0) // nobody's any more
}
