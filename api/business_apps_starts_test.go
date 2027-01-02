package api_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/ai/builder"
	"github.com/israel-duff/taskiem/engine/bizapps"
)

// running runs what is started until the test ends.
func (w *appWorld) running(t *testing.T) {
	t.Helper()
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			default:
				w.env.Drain(t)
				time.Sleep(5 * time.Millisecond)
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-stopped })
}

// The done-when of phase A4: a business with no developer has a booking
// app. Made from the start with its own services, published, and used: a
// time taken is refused with what is free, a person sees and cancels their
// own only, and the business sees it all in its table.
func TestBusinessAppFromAStart(t *testing.T) {
	w := newAppWorld(t)
	tb := tablesOn(t, w.world)
	salon := w.world.tenant(t, "Ada Salon", "owner@salon.test")
	w.tenant = w.id(t, "Ada Salon")

	list := salon.must(200, "GET", "/v1/app/starts", nil)
	if n := len(list["starts"].([]any)); n != 5 || list["describe"] != false {
		t.Fatalf("starts: %v", list)
	}
	ask := map[string]any{"start": "booking", "handle": "adasalon", "name": "Ada Salon", "who": "tables",
		"choices": map[string]any{"app_bookings.service": []string{"Braids", "Wash and set"}, "app_bookings.time": []string{"00:00", "10:00", "11:00"}}}
	bad := func(k string, v any, want string) {
		t.Helper()
		m := map[string]any{}
		for x, y := range ask {
			m[x] = y
		}
		m[k] = v
		if out := salon.must(422, "POST", "/v1/app/start", m); !strings.Contains(toJSON(out), want) {
			t.Errorf("%s: %v", k, out)
		}
	}
	bad("handle", "taskiem", "/handle")
	bad("name", "", "/name")
	bad("choices", map[string]any{"app_bookings.service": []string{}}, "at least one")
	bad("start", "balance", "system of your own")
	if len(tb.pg.Requests) != 0 {
		t.Fatal("a table was made for an app that was refused")
	}

	made := salon.must(201, "POST", "/v1/app/start", ask)
	app := made["app"].(map[string]any)
	if app["status"] != "draft" || made["waiting"] != nil || len(made["tools"].([]any)) != 4 {
		t.Fatalf("made: %v", made)
	}
	// Only how to reach them is left to say.
	if ps := app["problems"].([]any); len(ps) != 1 || ps[0].(map[string]any)["path"] != "/help" {
		t.Fatalf("problems: %v", ps)
	}
	salon.must(409, "POST", "/v1/app/start", ask)
	doc := app["document"].(map[string]any)
	doc["help"] = map[string]any{"phone": "+2348031234567"}
	salon.must(200, "PUT", "/v1/app", map[string]any{"document": doc, "rev": app["rev"]})
	salon.must(200, "POST", "/v1/app/publish", nil)
	w.approve(t)
	w.running(t)

	tolu, _, _, _ := w.person(t, "+2348031119091")
	bola, _, _, _ := w.person(t, "+2348031119092")
	home := oneCard(t, tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "adasalon", "sees": allSees}), "answer")
	if a := toJSON(home["answer"]); !strings.Contains(a, "You have no booking yet") || !strings.Contains(a, `"Book"`) || strings.Contains(a, "Cancel it") {
		t.Fatalf("home: %s", a)
	}
	bola.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "adasalon", "sees": allSees})

	day := time.Now().Add(72 * time.Hour).Format(time.DateOnly)
	book := func(c *client, day, at string) string {
		t.Helper()
		card := oneCard(t, c.must(200, "POST", "/v1/me/apps/adasalon/commands/book", map[string]any{"input": map[string]any{"service": "Braids", "day": day, "time": at}}), "confirm")
		return toJSON(oneCard(t, c.must(200, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/confirm", nil), "answer")["answer"])
	}
	if a := book(tolu, day, "10:00"); !strings.Contains(a, "You are booked") || !strings.Contains(a, "10:00") || !strings.Contains(a, "Braids") {
		t.Fatalf("booked: %s", a)
	}
	if a := book(bola, day, "10:00"); !strings.Contains(a, "Time 10:00 is taken. Free: 00:00, 11:00") {
		t.Fatalf("taken: %s", a)
	}
	if a := book(bola, "2020-01-01", "10:00"); !strings.Contains(a, "has passed") {
		t.Fatalf("a day gone: %s", a)
	}
	if a := book(bola, time.Now().UTC().Add(time.Hour).Format(time.DateOnly), "00:00"); !strings.Contains(a, "That time has passed") {
		t.Fatalf("a time gone today: %s", a)
	}
	tables := salon.must(200, "GET", "/v1/tables", nil)["tables"].([]any)
	id := tables[0].(map[string]any)["id"].(string)
	rows := salon.must(200, "GET", "/v1/tables/"+id+"/rows", nil)["rows"].([]any)
	if len(rows) != 1 {
		t.Fatalf("rows: %v", rows)
	}
	ref := rows[0].(map[string]any)["ref"].(string)

	// Another the same day, earlier: it is the next one.
	if a := book(tolu, day, "00:00"); !strings.Contains(a, "You are booked") {
		t.Fatalf("a second: %s", a)
	}
	next := toJSON(saysApp(t, tolu, "/adasalon", "answer")["answer"])
	if !strings.Contains(next, "00:00") || strings.Contains(next, "10:00") {
		t.Fatalf("the next booking: %s", next)
	}
	for _, x := range salon.must(200, "GET", "/v1/tables/"+id+"/rows", nil)["rows"].([]any) {
		if m := x.(map[string]any); m["time"] == "00:00" {
			salon.must(200, "DELETE", "/v1/tables/"+id+"/rows/"+fmt.Sprint(m["id"]), nil)
		}
	}

	// Bola sees nothing of Tolu's, and cannot cancel it by its number.
	if a := toJSON(saysApp(t, bola, "/adasalon bookings", "answer")["answer"]); strings.Contains(a, ref) || !strings.Contains(a, "no booking") {
		t.Fatalf("another's: %s", a)
	}
	cancel := func(c *client, ref string) string {
		t.Helper()
		card := oneCard(t, c.must(200, "POST", "/v1/me/apps/adasalon/commands/cancel", map[string]any{"input": map[string]any{"ref": ref}}), "confirm")
		return toJSON(oneCard(t, c.must(200, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/confirm", nil), "answer")["answer"])
	}
	if a := cancel(bola, ref); !strings.Contains(a, "no booking with that number") {
		t.Fatalf("cancelled another's: %s", a)
	}
	if a := toJSON(saysApp(t, tolu, "/adasalon bookings", "answer")["answer"]); !strings.Contains(a, ref) || !strings.Contains(a, "Booked") {
		t.Fatalf("theirs: %s", a)
	}
	// From the home card's button, its number filled in.
	home = saysApp(t, tolu, "/adasalon", "answer")
	var token string
	for _, b := range home["answer"].(map[string]any)["buttons"].([]any) {
		if m := b.(map[string]any); m["label"] == "Cancel it" {
			token = m["token"].(string)
		}
	}
	// The app opens on a home card, its figures each in a place of its own.
	if a := home["answer"].(map[string]any); a["type"] != "home" || a["title"] != "Next booking" || a["text"] != "Braids" || !strings.Contains(toJSON(a["tiles"]), `{"label":"Time","value":"10:00"}`) || !strings.Contains(toJSON(a["tiles"]), ref) {
		t.Fatalf("home: %s", toJSON(a))
	}
	card := oneCard(t, tolu.must(200, "POST", "/v1/me/app-buttons/"+token, nil), "confirm")
	if a := toJSON(oneCard(t, tolu.must(200, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/confirm", nil), "answer")["answer"]); !strings.Contains(a, "Your booking is cancelled") {
		t.Fatalf("cancelled: %s", a)
	}
	// The time is free again.
	if a := book(bola, day, "10:00"); !strings.Contains(a, "You are booked") {
		t.Fatalf("free again: %s", a)
	}
}

// What the business writes about people is theirs by their phone, however
// the business wrote it.
func TestBusinessAppStartByPhone(t *testing.T) {
	w := newAppWorld(t)
	tablesOn(t, w.world)
	school := w.world.tenant(t, "Greenfield", "owner@greenfield.test")
	w.tenant = w.id(t, "Greenfield")
	app := school.must(201, "POST", "/v1/app/start", map[string]any{"start": "school", "handle": "greenfield", "name": "Greenfield", "who": "tables"})["app"].(map[string]any)
	doc := app["document"].(map[string]any)
	doc["help"] = map[string]any{"email": "hello@greenfield.test"}
	school.must(200, "PUT", "/v1/app", map[string]any{"document": doc, "rev": app["rev"]})
	school.must(200, "POST", "/v1/app/publish", nil)
	w.approve(t)
	w.running(t)
	for _, x := range school.must(200, "GET", "/v1/tables", nil)["tables"].([]any) {
		if m := x.(map[string]any); m["name"] == "app_children" {
			school.must(201, "POST", "/v1/tables/"+m["id"].(string)+"/rows", map[string]any{"rows": []map[string]any{
				{"child": "Ada", "class": "Basic 4", "phone": "08031119093", "fees_left": 1_235_000.5, "due": "2027-01-08"},
				{"child": "Uche", "class": "Basic 2", "phone": "+2348031119093"},
				{"child": "Musa", "class": "Basic 1", "phone": "+2348031119094", "fees_left": 5}}})
		}
	}
	tolu, _, _, _ := w.person(t, "+2348031119093")
	a := toJSON(oneCard(t, tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "greenfield", "sees": allSees}), "answer")["answer"])
	for _, want := range []string{"Ada", "Uche", "Basic 4", "Fees left ₦1,235,000.50", "Due Friday 8 January"} {
		if !strings.Contains(a, want) {
			t.Errorf("lacks %q: %s", want, a)
		}
	}
	if strings.Contains(a, "Musa") {
		t.Errorf("another's child: %s", a)
	}
	// Someone whose number the app may not see is told that, not that there
	// is nothing.
	bola, _, _, _ := w.person(t, "+2348031119095")
	if a := toJSON(oneCard(t, bola.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "greenfield", "sees": []string{"name"}}), "answer")["answer"]); !strings.Contains(a, "Let this app see your phone number") {
		t.Errorf("no number: %s", a)
	}
}

// The business's own system answers: the forms alone, no table and no
// workflow.
func TestBusinessAppStartOwnSystem(t *testing.T) {
	w := newAppWorld(t)
	bank := w.world.tenant(t, "Kora", "owner@kora.test")
	made := bank.must(201, "POST", "/v1/app/start", map[string]any{"start": "balance", "handle": "/Kora", "name": "Kora", "who": "system"})
	doc := toJSON(made["app"].(map[string]any)["document"])
	if len(made["tables"].([]any))+len(made["tools"].([]any)) != 0 || !strings.Contains(doc, `"handle":"kora"`) || !strings.Contains(doc, `"answers_at_once":true`) || strings.Contains(doc, "workflow") {
		t.Fatalf("made: %v", made)
	}
}

// Describe it (a stand-in model): the goal alone is told, a draft that
// would ask for a phone number is sent back, and the one that passes is
// made as a ready-made one is.
func TestBusinessAppDescribed(t *testing.T) {
	w := newAppWorld(t)
	tablesOn(t, w.world)
	st, _ := bizapps.StartNamed("booking")
	w.srv.AI = &api.AISettings{Provider: &ai.Fake{Models: "claude-opus-5-5", Respond: func(req ai.Request) (*ai.Response, error) {
		if strings.Contains(req.Messages[0].Text, "Fit House") || !strings.Contains(builder.GoalFrom(req.Messages[0].Text), "gym") {
			t.Errorf("told: %s", req.Messages[0].Text)
		}
		d := *st
		d.Commands = append([]bizapps.StartCommand{}, st.Commands...)
		if len(req.Messages) == 1 {
			d.Commands[1].Asks = append(append([]string{}, d.Commands[1].Asks...), "phone")
		}
		app, _ := json.Marshal(d)
		env, _ := json.Marshal(map[string]any{"summary": "People book a class and cancel it.", "app": string(app)})
		return &ai.Response{Text: string(env)}, nil
	}}}
	gym := w.world.tenant(t, "Fit House", "owner@fit.test")
	id := gym.must(202, "POST", "/v1/app/builds", map[string]any{"goal": "People at my gym book a class"})["id"].(string)
	w.srv.WaitBackground()
	b := gym.must(200, "GET", "/v1/app/builds/"+id, nil)
	if b["status"] != "proposed" || len(b["problems"].([]any)) != 0 || !strings.Contains(toJSON(b["makes"]), `"reads":true`) {
		t.Fatalf("drafted: %v", b)
	}
	gym.must(404, "GET", "/v1/page-builds/"+id, nil)
	made := gym.must(201, "POST", "/v1/app/start", map[string]any{"build": id, "handle": "fithouse", "name": "Fit House", "who": "tables"})
	if len(made["tools"].([]any)) != 4 {
		t.Fatalf("made: %v", made)
	}
}
