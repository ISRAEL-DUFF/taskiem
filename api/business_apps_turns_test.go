package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
)

// twoWay publishes the app with its commands of more than one turn, and
// gives a person who added it, with money there.
func (w *appWorld) twoWay(t *testing.T, phone string) *client {
	t.Helper()
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": w.gorro.TwoWayDocument(), "rev": 1})
	w.live(t)
	c, _, _, _ := w.person(t, phone)
	w.gorro.Save(phone, 10_000)
	c.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	w.gorro.Forget()
	return c
}

func askWith(t *testing.T, c *client, command string, in map[string]any, view string) map[string]any {
	t.Helper()
	if in == nil {
		in = map[string]any{}
	}
	return oneCard(t, c.must(200, "POST", "/v1/me/apps/gorro/commands/"+command, map[string]any{"input": in}), view)
}

func onRequest(t *testing.T, c *client, card map[string]any, what string, body map[string]any, view string) map[string]any {
	t.Helper()
	if body == nil {
		body = map[string]any{}
	}
	return oneCard(t, c.must(200, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/"+what, body), view)
}

// chatState is a card in the chat, as it stands now.
func chatState(t *testing.T, c *client, card map[string]any) any {
	t.Helper()
	for _, x := range appCards(t, c.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if x["message"] == card["message"] {
			return x["state"]
		}
	}
	t.Fatalf("not in the chat: %v", card)
	return nil
}

func lockFor(t *testing.T, w *appWorld, card map[string]any, pin string) string {
	t.Helper()
	var p struct {
		Key     bizapps.PinKey `json:"key"`
		Request string         `json:"request"`
	}
	if err := json.Unmarshal([]byte(toJSON(card["pin"])), &p); err != nil || p.Key != w.gorro.PINKey() {
		t.Fatalf("the PIN screen: %v %v", card, err)
	}
	jwe, err := bizapps.LockPIN(pin, p.Key, p.Request)
	if err != nil {
		t.Fatal(err)
	}
	return jwe
}

// anywhere is every table and column that has digits standing alone: a PIN
// that was written down by something nobody thought of.
func (w *appWorld) anywhere(t *testing.T, digits string) []string {
	t.Helper()
	ctx := context.Background()
	rows, err := w.env.DB.Admin.Query(ctx, `SELECT c.table_name, c.column_name FROM information_schema.columns c JOIN information_schema.tables b USING (table_schema, table_name)
		WHERE c.table_schema = 'public' AND b.table_type = 'BASE TABLE' AND c.data_type IN ('text', 'jsonb', 'json', 'ARRAY')`)
	if err != nil {
		t.Fatal(err)
	}
	type column struct{ Table, Column string }
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[column])
	if err != nil || len(list) < 500 {
		t.Fatalf("%d columns: %v", len(list), err)
	}
	by := map[string][]string{}
	for _, c := range list {
		by[c.Table] = append(by[c.Table], pgx.Identifier{c.Column}.Sanitize()+`::text`) //nolint:misspell // the name pgx gives it
	}
	var found []string
	for table, cols := range by {
		if w.count(t, `SELECT count(*) FROM `+pgx.Identifier{table}.Sanitize()+` WHERE concat_ws(' ', `+strings.Join(cols, ", ")+`) ~ $1`, `(^|[^0-9A-Za-z+/=_-])`+digits+`($|[^0-9A-Za-z+/=_-])`) > 0 { //nolint:misspell // the name pgx gives it
			found = append(found, table)
		}
	}
	return found
}

// keeps reports whether digits are anywhere in what is kept of requests,
// what is sealed opened first.
func (w *appWorld) keeps(t *testing.T, digits string) bool {
	t.Helper()
	found, sealed := false, 0
	if err := db.InTenantTx(context.Background(), w.env.DB.App, []uuid.UUID{w.tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(context.Background(), `SELECT x FROM app_requests, unnest(ARRAY[input, needs, asked, answer]) x WHERE tenant_id = $1 AND x IS NOT NULL`, w.tenant)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
		if err != nil {
			return err
		}
		alone := regexp.MustCompile(`\b` + digits + `\b`)
		for _, env := range list {
			v, err := w.env.Vault.OpenTx(context.Background(), tx, w.tenant, env)
			if err != nil {
				return err
			}
			sealed++
			found = found || alone.MatchString(toJSON(v))
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if sealed == 0 {
		t.Fatal("nothing was kept to look in")
	}
	return found
}

// A withdrawal: which savings, what will happen, yes, the Gorro PIN (wrong
// once), done once. The PIN is checked by the company, and is nowhere on
// Taskiem's side.
func TestBusinessAppAskAndPIN(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119081")
	ada, _, _, _ := w.person(t, "+2348031119082")
	ada.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	w.gorro.Forget()

	ask := askWith(t, tolu, "withdraw", map[string]any{"amount": 5000}, "ask")
	if q := toJSON(ask["ask"]); !strings.Contains(q, "Which savings?") || !strings.Contains(q, "₦50 fee") || ask["state"] != "needs" {
		t.Fatalf("the question: %v", ask)
	}
	id := ask["request"].(string)
	ada.must(404, "POST", "/v1/me/app-requests/"+id+"/answer", map[string]any{"value": "sv_2"})
	tolu.must(422, "POST", "/v1/me/app-requests/"+id+"/answer", map[string]any{"value": "sv_9"})
	tolu.must(409, "POST", "/v1/me/app-requests/"+id+"/confirm", nil)
	tolu.must(409, "POST", "/v1/me/app-requests/"+id+"/pin", map[string]any{"pin": "1"})
	yes := onRequest(t, tolu, ask, "answer", map[string]any{"value": "sv_2"}, "confirm")
	if !strings.Contains(toJSON(yes["pairs"]), "Everyday") || !strings.Contains(toJSON(yes["pairs"]), "₦5,000") || yes["request"] != id {
		t.Fatalf("what will happen: %v", yes)
	}
	tolu.must(409, "POST", "/v1/me/app-requests/"+id+"/answer", map[string]any{"value": "sv_1"})
	if s := chatState(t, tolu, ask); s != "answered" {
		t.Fatalf("the question once answered: %v", s)
	}
	pin := onRequest(t, tolu, yes, "confirm", nil, "pin")
	if p := toJSON(pin["pin"]); !strings.Contains(p, "Withdraw ₦5,000") || !strings.Contains(p, `"digits":4`) || !strings.Contains(p, `"command":"journey"`) || w.gorro.Taken() != 0 {
		t.Fatalf("the PIN screen: %v", pin)
	}
	if s := chatState(t, tolu, ask); s != "answered" {
		t.Fatalf("the question while the PIN is asked: %v", s)
	}
	// In the clear, for another request, or with another key: it goes nowhere.
	other, _ := bizapps.LockPIN("4821", w.gorro.PINKey(), "req_another")
	for _, bad := range []string{"4821", other, ""} {
		tolu.must(422, "POST", "/v1/me/app-requests/"+id+"/pin", map[string]any{"pin": bad})
	}
	wrong := lockFor(t, w, pin, "1111")
	again := onRequest(t, tolu, pin, "pin", map[string]any{"pin": wrong}, "pin")
	if p := again["pin"].(map[string]any); p["wrong"] != true || p["tries_left"] != 2.0 {
		t.Fatalf("a wrong one: %v", again)
	}
	tolu.must(422, "POST", "/v1/me/app-requests/"+id+"/pin", map[string]any{"pin": wrong}) // that one was for the turn before
	right := lockFor(t, w, again, "4821")
	done := onRequest(t, tolu, again, "pin", map[string]any{"pin": right}, "answer")
	if !strings.Contains(toJSON(done["answer"]), "on its way") || w.gorro.Taken() != 5000 {
		t.Fatalf("done: %v, taken %d", done, w.gorro.Taken())
	}
	tolu.must(409, "POST", "/v1/me/app-requests/"+id+"/pin", map[string]any{"pin": right})
	tolu.must(409, "POST", "/v1/me/app-requests/"+id+"/confirm", nil)
	if w.gorro.Taken() != 5000 {
		t.Fatal("taken twice")
	}
	w.srv.WaitBackground()
	for _, in := range w.anywhere(t, "4821") {
		t.Errorf("the PIN is in %s", in)
	}
	// Each turn had a number of its own, and said which was the first.
	seen, ids := w.gorro.Seen()
	real := strings.ReplaceAll("req_"+id, "-", "")
	if want := []string{real + "_preview", real + "_preview_2", real, real + "_2", real + "_3"}; !slices.Equal(ids, want) {
		t.Fatalf("the numbers: %v, want %v", ids, want)
	}
	if last := seen[len(seen)-1]; last.Turn != 3 || last.First != real || last.Input["from"] != "sv_2" || last.Pin != right {
		t.Fatalf("the last turn: %+v", last)
	}
	// Nowhere here: not in the table (sealed or not), the chat, what went
	// to Gorro, the company's list or the chain.
	sent := toJSON(tolu.must(200, "GET", "/v1/me/apps/gorro/sent", nil))
	if !strings.Contains(sent, "Which savings?") || !strings.Contains(sent, "Everyday") {
		t.Fatalf("what went to it: %s", sent)
	}
	all := sent + toJSON(tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)) + toJSON(w.owner.must(200, "GET", "/v1/app/requests/"+id, nil))
	var rows string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT (SELECT string_agg(r::text, ' ') FROM app_requests r) || (SELECT COALESCE(string_agg(a::text, ' '), '') FROM audit_log a) || (SELECT COALESCE(string_agg(c::text, ' '), '') FROM chat_history c)`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{right, wrong, `"4821"`} {
		if strings.Contains(all, secret) || strings.Contains(rows, secret) {
			t.Fatal("a PIN was kept")
		}
	}
	if w.count(t, `SELECT count(*) FROM app_requests WHERE id = $1 AND needs IS NOT NULL`, id) != 0 {
		t.Fatal("what it needed is still kept")
	}
}

// Leaving is a no, and one left open is over in half an hour.
func TestBusinessAppNeedsLeft(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119088")
	left := onRequest(t, tolu, onRequest(t, tolu, askWith(t, tolu, "withdraw", map[string]any{"amount": 1}, "ask"), "answer", map[string]any{"value": "sv_2"}, "confirm"), "confirm", nil, "pin")
	tolu.must(204, "POST", "/v1/me/app-requests/"+left["request"].(string)+"/cancel", nil)
	tolu.must(409, "POST", "/v1/me/app-requests/"+left["request"].(string)+"/pin", map[string]any{"pin": lockFor(t, w, left, "4821")})
	old := askWith(t, tolu, "withdraw", map[string]any{"amount": 1}, "ask")
	w.exec(t, `UPDATE app_requests SET needs_at = now() - interval '31 minutes' WHERE id = $1`, old["request"])
	tolu.must(409, "POST", "/v1/me/app-requests/"+old["request"].(string)+"/answer", map[string]any{"value": "sv_2"})
	if s := chatState(t, tolu, old); s != "expired" {
		t.Fatalf("one left open: %v", s)
	}
}

// Cut off after the PIN: asked about again with the same number and no
// PIN, and never done twice.
func TestBusinessAppPINUnsure(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119083")
	pin := onRequest(t, tolu, onRequest(t, tolu, askWith(t, tolu, "withdraw", map[string]any{"amount": 700}, "ask"), "answer", map[string]any{"value": "sv_2"}, "confirm"), "confirm", nil, "pin")
	w.gorro.Behave(func(rw http.ResponseWriter, r *http.Request, q bizapps.Request) bool {
		w.gorro.Do(r.Header.Get(bizapps.HeaderRequest), q)
		panic(http.ErrAbortHandler)
	})
	unsure := onRequest(t, tolu, pin, "pin", map[string]any{"pin": lockFor(t, w, pin, "4821")}, "unknown")
	w.gorro.Behave(nil)
	w.gorro.Forget()
	onRequest(t, tolu, unsure, "confirm", nil, "answer")
	seen, ids := w.gorro.Seen()
	if len(seen) != 1 || seen[0].Pin != "" || !strings.HasSuffix(ids[0], "_2") || w.gorro.Taken() != 700 {
		t.Fatalf("asked again: %v %+v, taken %d", ids, seen, w.gorro.Taken())
	}
}

// A company that never stops asking is stopped, and one that asks for a PIN
// before the person said yes is not shown.
func TestBusinessAppAsksTooMuch(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119084")
	n := 0
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		n++
		_, _ = fmt.Fprintf(rw, `{"ask":{"text":"And %d?","field":{"name":"f%d","schema":{"type":"string"}}}}`, n, n)
		return true
	})
	card := askWith(t, tolu, "rider", nil, "ask")
	for range 2 {
		card = onRequest(t, tolu, card, "answer", map[string]any{"value": "x"}, "ask")
	}
	if c := onRequest(t, tolu, card, "answer", map[string]any{"value": "x"}, "trouble"); c["trouble"] != "nonsense" {
		t.Fatalf("asked a fourth time: %v", c)
	}
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		_, _ = rw.Write([]byte(`{"pin":{"for":"Rider"}}`))
		return true
	})
	if c := askWith(t, tolu, "rider", nil, "trouble"); c["trouble"] != "nonsense" {
		t.Fatalf("a PIN before the yes: %v", c)
	}
}

// The done-when of phase A2: SwiftGo (Gorro here) looks for a rider, and
// says when it found one, with a key that does nothing else.
func TestBusinessAppAnswersLater(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119085")
	key := func(perms ...string) *client {
		return keyFor(t, w.owner, "", perms...)
	}
	own, wrong := key("app.answer"), key("run.read")
	own.must(403, "GET", "/v1/app", nil)

	wait := onRequest(t, tolu, askWith(t, tolu, "rider", nil, "confirm"), "confirm", nil, "waiting")
	if wait["note"] != "Gorro is looking for a rider. You can leave this chat." || wait["stop"] != "Stop looking" || wait["until"] == nil || wait["state"] != "waiting" {
		t.Fatalf("the wait: %v", wait)
	}
	no := w.gorro.Waits()[0]
	found := map[string]any{"answer": map[string]any{"type": "card", "title": "Musa is coming", "sub": "On a green motorbike, in about 8 minutes", "buttons": []any{map[string]any{"label": "Track", "command": "journey"}}}}
	wrong.must(403, "POST", "/v1/app/answers/"+no, found)
	own.must(404, "POST", "/v1/app/answers/req_0190000000007000800000000000abcd", found)
	own.must(422, "POST", "/v1/app/answers/"+no, map[string]any{"wait": map[string]any{"text": "Still looking"}})
	own.must(422, "POST", "/v1/app/answers/"+no, map[string]any{"answer": map[string]any{"type": "card", "title": "x", "buttons": []any{map[string]any{"label": "Go", "command": "nothing"}}}})
	own.must(204, "POST", "/v1/app/answers/"+no, found)
	own.must(204, "POST", "/v1/app/answers/"+no, found) // the same twice is once
	own.must(409, "POST", "/v1/app/answers/"+no, map[string]any{"sorry": map[string]any{"text": "No rider"}})
	var card map[string]any
	n := 0
	for _, c := range appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if strings.Contains(toJSON(c["answer"]), "Musa is coming") {
			card, n = c, n+1
		}
	}
	if n != 1 || chatState(t, tolu, wait) != "done" {
		t.Fatalf("%d cards say so; the wait is %v", n, chatState(t, tolu, wait))
	}
	btn := card["answer"].(map[string]any)["buttons"].([]any)[0].(map[string]any)
	oneCard(t, tolu.must(200, "POST", "/v1/me/app-buttons/"+btn["token"].(string), nil), "answer")

	// Stopping asks the company first.
	again := onRequest(t, tolu, askWith(t, tolu, "rider", nil, "confirm"), "confirm", nil, "waiting")
	stop := "/v1/me/app-requests/" + again["request"].(string) + "/cancel"
	w.gorro.OnTheWay(true)
	if out := tolu.must(409, "POST", stop, nil); !strings.Contains(toJSON(out), "already on the way") {
		t.Fatalf("too late to stop: %v", out)
	}
	w.gorro.OnTheWay(false)
	tolu.must(204, "POST", stop, nil)
	own.must(409, "POST", "/v1/app/answers/"+w.gorro.Waits()[1], found)
	if s := chatState(t, tolu, again); s != "cancelled" {
		t.Fatalf("stopped: %v", s)
	}
	seen, _ := w.gorro.Seen()
	if last := seen[len(seen)-1]; last.Kind != bizapps.KindStopped || last.First != w.gorro.Waits()[1] {
		t.Fatalf("the company hears: %+v", last)
	}

	// Late is said, and still welcome; after they removed the app it is not.
	late := onRequest(t, tolu, askWith(t, tolu, "rider", nil, "confirm"), "confirm", nil, "waiting")
	w.exec(t, `UPDATE app_requests SET wait_until = now() - interval '1 minute' WHERE id = $1`, late["request"])
	if s := chatState(t, tolu, late); s != "overdue" {
		t.Fatalf("late: %v", s)
	}
	own.must(204, "POST", "/v1/app/answers/"+w.gorro.Waits()[2], found)
	onRequest(t, tolu, askWith(t, tolu, "rider", nil, "confirm"), "confirm", nil, "waiting")
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	own.must(409, "POST", "/v1/app/answers/"+w.gorro.Waits()[3], found)
}

// The done-when of phase A2: an old customer brings their account with a
// code the company sent, and it is theirs only while their number is.
func TestBusinessAppBringsAccount(t *testing.T) {
	w := newAppWorld(t)
	tolu := w.twoWay(t, "+2348031119086")
	link := askWith(t, tolu, "passbook", nil, "link")
	code := oneCard(t, tolu.must(200, "POST", "/v1/me/apps/gorro/link", map[string]any{"request": link["request"]}), "code")
	if c := toJSON(code["code"]); !strings.Contains(c, "t•••@gmail.com") || !strings.Contains(c, "GR••• 4471") || !strings.Contains(c, `"digits":6`) {
		t.Fatalf("the code's sheet: %v", code)
	}
	tolu.must(422, "POST", "/v1/me/app-requests/"+code["request"].(string)+"/code", map[string]any{"code": "abc"})
	wrong := onRequest(t, tolu, code, "code", map[string]any{"code": "111111"}, "code")
	if c := wrong["code"].(map[string]any); c["wrong"] != true || c["tries_left"] != 2.0 || c["sent_to"] != "t•••@gmail.com" {
		t.Fatalf("a wrong code: %v", wrong)
	}
	got := onRequest(t, tolu, wrong, "code", map[string]any{"code": "491735"}, "answer")
	if !strings.Contains(toJSON(got["answer"]), "₦45,000") {
		t.Fatalf("what they first asked: %v", got)
	}
	if s := chatState(t, tolu, link); s != "cancelled" {
		t.Fatalf("the one before: %v", s)
	}
	askWith(t, tolu, "passbook", nil, "answer")
	if n := w.count(t, `SELECT count(*) FROM app_requests r WHERE r::text LIKE '%491735%'`); n != 0 || w.keeps(t, "491735") {
		t.Fatal("the code was kept")
	}
	if n := w.count(t, `SELECT count(*) FROM app_customers c WHERE account IS NOT NULL AND c::text NOT LIKE '%GR4471%'`); n != 1 {
		t.Fatal("the account is not kept sealed")
	}
	if s := toJSON(tolu.must(200, "GET", "/v1/me/apps/gorro/sent", nil)); !strings.Contains(s, `"account":"GR4471"`) || !strings.Contains(s, "Your account there") {
		t.Fatalf("what it sees: %s", s)
	}

	if a := tolu.must(200, "GET", "/v1/me/apps/gorro", nil)["app"].(map[string]any); a["accounts"] != true || a["linked_at"] == nil {
		t.Fatalf("the app's page: %v", a)
	}

	// Another number: it is not theirs until they bring it again.
	w.exec(t, `UPDATE user_phones SET number = '+2348031119087' WHERE number = '+2348031119086'`)
	w.gorro.Save("+2348031119087", 1)
	w.gorro.Forget()
	askWith(t, tolu, "passbook", nil, "link")
	w.srv.WaitBackground()
	seen, _ := w.gorro.Seen()
	if !slices.ContainsFunc(seen, func(q bizapps.Request) bool {
		return q.Kind == bizapps.KindUnlinked && q.Customer.Account == "GR4471" && q.Customer.Phone == ""
	}) {
		t.Fatalf("the company hears: %+v", seen)
	}
	// Too many codes asked for.
	for range 3 {
		tolu.must(200, "POST", "/v1/me/apps/gorro/link", nil)
	}
	tolu.must(429, "POST", "/v1/me/apps/gorro/link", nil)
}

// A PIN is looked at by Taskiem's people when it is new, and the key that
// opens it is changed by a person who proves it is them.
func TestBusinessAppPINChecked(t *testing.T) {
	w := newAppWorld(t)
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	w.live(t)
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": w.gorro.TwoWayDocument(), "rev": 1})
	w.owner.must(403, "POST", "/v1/app/publish", nil)
	out := w.owner.must(200, "POST", "/v1/app/publish", map[string]any{"totp": w.code()})
	if !strings.Contains(toJSON(out["waiting"]), `"pin"`) {
		t.Fatalf("a PIN waits: %v", out["waiting"])
	}
	w.approve(t)
	// Tried by the company, it is said what it asked for.
	try := w.owner.must(200, "POST", "/v1/app/try", map[string]any{"command": "withdraw", "input": map[string]any{"amount": 10}, "preview": true})
	if !strings.Contains(toJSON(try["more"]), "Which savings?") {
		t.Fatalf("a try: %v", try)
	}
}
