package api_test

import (
	"bytes"
	"cmp"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/people"
	"github.com/israel-duff/taskiem/engine/peoplechats"
)

// The choices of a field come from the company's system, for the person who
// asks, and what was chosen is read back in words.
func TestBusinessAppChoices(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119181")
	at := "/v1/me/apps/gorro/commands/visit/choices/time"

	got := tolu.must(200, "POST", at, map[string]any{"input": map[string]any{"day": "Monday", "time": "t2", "who": "x"}})
	if s := toJSON(got); !strings.Contains(s, "9 in the morning") || !strings.Contains(s, `"note":"Free"`) {
		t.Fatalf("the choices: %s", s)
	}
	seen, _ := w.gorro.Seen()
	q := seen[len(seen)-1]
	if q.Kind != bizapps.KindChoices || q.Command != "visit" || q.Choices.Field != "time" || q.Customer.ID == "" || len(q.Input) != 1 || q.Input["day"] != "Monday" {
		t.Fatalf("what the company was asked: %+v", q)
	}
	if e := tolu.must(200, "POST", at, map[string]any{"input": map[string]any{"day": "Sunday"}}); e["empty"] != "We are closed on Sundays." {
		t.Fatalf("none: %v", e)
	}
	tolu.must(409, "POST", "/v1/me/apps/gorro/commands/visit/choices/day", nil)
	ada, _, _, _ := w.person(t, "+2348031119182")
	ada.must(409, "POST", at, nil) // not added

	// The words of it are what the person says yes to.
	yes := askWith(t, tolu, "visit", nil, "form")
	if !strings.Contains(toJSON(yes["form"]), `"choices":"times"`) {
		t.Fatalf("the form: %v", yes)
	}
	card := oneCard(t, tolu.must(200, "POST", "/v1/me/apps/gorro/commands/visit", map[string]any{"input": map[string]any{"day": "Monday", "time": "t2"}, "labels": map[string]any{"time": "2 in the afternoon", "day": "Never"}}), "confirm")
	if p := toJSON(card["pairs"]); !strings.Contains(p, "2 in the afternoon") || strings.Contains(p, "Never") {
		t.Fatalf("what will happen: %s", p)
	}
	if d := onRequest(t, tolu, card, "confirm", nil, "answer"); !strings.Contains(toJSON(d["answer"]), "Come at t2") {
		t.Fatalf("done: %v", d)
	}
	if s := toJSON(tolu.must(200, "GET", "/v1/me/apps/gorro/sent", nil)); !strings.Contains(s, "2 in the afternoon") {
		t.Fatalf("what went to it: %s", s)
	}

	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, q bizapps.Request) bool {
		if q.Kind != bizapps.KindChoices {
			return false
		}
		_, _ = rw.Write([]byte(`{"choices":[{"value":"a"}]}`))
		return true
	})
	tolu.must(503, "POST", at, map[string]any{"input": map[string]any{"day": "Monday"}})
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE kind = 'choices' AND why LIKE '%label%'`); n != 1 {
		t.Fatalf("why, for the company: %d", n)
	}
}

// A card of an app in a group: anybody there joins as themselves, after
// adding the app, and the company is told nothing of the chat.
func TestBusinessAppShare(t *testing.T) {
	w := newAppWorld(t)
	w.srv.People = peoplechats.JoinPeople(&people.People{Pool: w.env.DB.App, Key: bytes.Repeat([]byte{7}, 32), Base: w.base})
	bola := w.twoWay(t, "+2348031119183")
	ngozi, ngoziID, _, _ := w.person(t, "+2348031119184")
	other, _, _, _ := w.person(t, "+2348031119185")

	circle := askWith(t, bola, "circle", nil, "answer")
	button := circle["answer"].(map[string]any)["buttons"].([]any)[0].(map[string]any)
	token, _ := button["token"].(string)
	if token == "" || strings.Contains(toJSON(circle), "K7Q2") || !strings.Contains(toJSON(button), "₦10,000 a week") {
		t.Fatalf("the button: %v", button)
	}
	bola.must(409, "POST", "/v1/me/app-buttons/"+token, nil)
	chat := chatWith(t, bola, ngoziID)
	msg := bola.must(201, "POST", "/v1/me/people/"+chat+"/messages", map[string]any{"card": map[string]any{"type": "app", "app": token}})
	if s := toJSON(msg); strings.Contains(s, "K7Q2") || strings.Contains(s, "tenant") || !strings.Contains(s, "₦10,000 a week") {
		t.Fatalf("the message: %s", s)
	}
	// Another person's button is not theirs to share.
	ngozi.must(404, "POST", "/v1/me/people/"+chat+"/messages", map[string]any{"card": map[string]any{"type": "app", "app": token}})

	in := requestOf(t, ngozi)
	ngozi.must(200, "POST", "/v1/me/people/"+in+"/accept", nil)
	got := messagesOf(t, ngozi, in)
	last := got[len(got)-1]
	if strings.Contains(toJSON(last), "K7Q2") {
		t.Fatalf("her copy: %v", last)
	}
	press := map[string]any{"chat": in, "message": last["id"], "button": 0}
	add := ngozi.must(200, "POST", "/v1/me/app-shares", press)
	if a, _ := add["add"].(map[string]any); a == nil || a["handle"] != "gorro" || a["added"] != false {
		t.Fatalf("not added yet: %v", add)
	}
	other.must(404, "POST", "/v1/me/app-shares", press)
	ngozi.must(400, "POST", "/v1/me/app-shares", map[string]any{"chat": in, "message": last["id"], "button": 4})
	ngozi.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	w.gorro.Forget()
	terms := oneCard(t, ngozi.must(200, "POST", "/v1/me/app-shares", press), "confirm")
	if s := toJSON(terms["answer"]); !strings.Contains(s, `"type":"terms"`) || !strings.Contains(s, "₦10,000 a week") {
		t.Fatalf("the terms: %s", s)
	}
	if len(w.gorro.Joined()) != 0 {
		t.Fatal("joined before the yes")
	}
	onRequest(t, ngozi, terms, "confirm", nil, "answer")
	seen, _ := w.gorro.Seen()
	if j := w.gorro.Joined(); len(j) != 1 || j[0] != seen[0].Customer.ID {
		t.Fatalf("who joined: %v", j)
	}
	if s := toJSON(seen); strings.Contains(s, chat) || strings.Contains(s, in) || strings.Contains(s, "Bola") {
		t.Fatalf("told of the chat: %s", s)
	}

	// In a group, the same; and it is not forwarded.
	adds(t, bola, ngozi)
	group, _ := newGroup(t, bola, "Market women", ngoziID)
	gm := bola.must(201, "POST", "/v1/me/groups/"+group+"/messages", map[string]any{"card": map[string]any{"type": "app", "app": token}})
	if strings.Contains(toJSON(gm), "K7Q2") || strings.Contains(toJSON(gmessages(t, ngozi, group)), "K7Q2") {
		t.Fatal("the invitation's code is in the group")
	}
	oneCard(t, ngozi.must(200, "POST", "/v1/me/app-shares", map[string]any{"group": group, "message": gm["id"], "button": 0}), "confirm")
	other.must(404, "POST", "/v1/me/app-shares", map[string]any{"group": group, "message": gm["id"]})
}

// A company that did not hear that somebody left is told again, under the
// same number.
func TestBusinessAppRemovedAgain(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119186")
	down, first := true, ""
	w.gorro.Behave(func(rw http.ResponseWriter, r *http.Request, _ bizapps.Request) bool {
		if down {
			first = cmp.Or(first, r.Header.Get(bizapps.HeaderRequest))
			rw.WriteHeader(http.StatusBadGateway)
		}
		return down
	})
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	for i := 0; w.count(t, `SELECT count(*) FROM app_requests WHERE kind = 'removed' AND state = 'trouble'`) != 1; i++ {
		if i > 100 {
			t.Fatal("that it did not hear is not kept")
		}
		time.Sleep(50 * time.Millisecond)
	}
	retell := func(want int) {
		t.Helper()
		if n, err := w.srv.RetellAppRemovals(t.Context()); err != nil || n != want {
			t.Fatalf("told again: %d %v, want %d", n, err, want)
		}
	}
	retell(0) // too soon
	w.exec(t, `UPDATE app_requests SET ended_at = now() - interval '11 minutes' WHERE kind = 'removed'`)
	w.exec(t, `UPDATE app_connections SET fails = 0, ask_after = NULL`)
	retell(0) // still down
	w.exec(t, `UPDATE app_requests SET ended_at = now() - interval '25 minutes' WHERE kind = 'removed'`)
	down = false
	retell(1)
	retell(0)
	_, ids := w.gorro.Seen()
	if first == "" || ids[len(ids)-1] != first {
		t.Fatalf("another number: %v, first %s", ids, first)
	}
}
