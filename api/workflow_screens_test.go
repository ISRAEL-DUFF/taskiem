package api_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/connectors/app"
)

// screensTool is a customers' workflow that answers with one of the
// screens of wd/v1, from what the one asking gives it.
func screensTool(command, answer string) string {
	return `{"schema":"wd/v1","id":"wf_` + strings.ReplaceAll(command, "-", "") + `","version":1,"name":"See ` + command + `","trigger":{"type":"manual"},
	"inputs":{"schema":{"type":"object","properties":{"word":{"type":"string","title":"Word"},"paid":{"type":"integer","title":"Paid"}}}},
	"outputs":[
	  {"name":"word","type":"string","title":"Word","description":"Word","public":true,"value":"=steps.look.output.word"},
	  {"name":"paid","type":"integer","title":"Paid","description":"Paid","public":true,"value":"=steps.look.output.paid"},
	  {"name":"members","type":"list","title":"Members","description":"Members","public":true,"value":"=steps.look.output.members"},
	  {"name":"who","type":"string","title":"Who","description":"Who","public":true,"value":"=steps.look.output.who"},
	  {"name":"cost","type":"string","title":"Cost","description":"Cost","value":"=steps.look.output.cost"}],
	"tool":{"name":"See ` + command + `","command":"` + command + `","about":"See it","for":"customers","answer":` + answer + `},
	"steps":[{"id":"look","type":"transform","config":{"output":{"word":"=trigger.body.word","paid":"=trigger.body.paid","cost":"our cost is 400","who":"=trigger.customer.id",
	  "members":[{"name":"Ada","status":"Paid","turn":true},{"name":"Bola","status":"=trigger.body.word","turn":false}]}}}]}`
}

var screenAnswers = map[string]string{
	"stages":   `{"type":"steps","title":"Your agbada","stages":["Measured","Cutting","First fitting"],"now":"=outputs.word"}`,
	"members":  `{"type":"people","title":"Week 4","text":"=outputs.who","from":"members","item":{"name":"=item.name","state":"=item.status","turn":"=item.turn"},"states":{"Paid":"done","Not yet":"waiting"},"lines":[{"label":"Goes to","value":"Ada"}]}`,
	"fees":     `{"type":"progress","title":"Fees paid","value":"=outputs.paid","target":"10000000","money":true}`,
	"overview": `{"type":"home","text":"Welcome","tiles":[{"label":"You owe","amount":"=outputs.paid"},{"label":"Status","value":"=outputs.word"}]}`,
	"visits":   `{"type":"list","from":"members","item":{"title":"=item.name","value":"=item.status"}}`,
}

// A workflow answers in an app with the same screens a company's own
// system does, each customer their own; and a value that does not fit is a
// plain card, with why for the business alone.
func TestWorkflowScreensInAnApp(t *testing.T) {
	w := newAppWorld(t)
	if err := w.env.Registry.Register(app.New(w.srv)); err != nil {
		t.Fatal(err)
	}
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	d := w.gorro.TwoWayDocument()
	for name, answer := range screenAnswers {
		wf := publishFlow(t, w.owner, screensTool("see-"+name, answer))
		d["commands"] = append(d["commands"].([]any), map[string]any{"name": name, "about": "See it", "workflow": wf})
	}
	if p, _ := w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})["problems"].([]any); len(p) > 0 {
		t.Fatalf("problems: %v", p)
	}
	w.live(t)
	w.running(t)
	tolu, _, _ := w.saver(t, "+2348031119401")
	bola, _, _ := w.saver(t, "+2348031119402")

	seen := map[string]string{}
	for name, want := range map[string][]string{
		"stages":   {`"type":"steps"`, `{"state":"done","title":"Measured"}`, `{"state":"now","title":"Cutting"}`, `{"state":"next","title":"First fitting"}`},
		"fees":     {`"type":"progress"`, `"percent":60`, `"value":"₦60,000"`, `"target":"₦100,000"`},
		"overview": {`"type":"home"`, `"label":"You owe","value":"₦60,000"`, `"label":"Status","value":"cutting"`},
		"visits":   {`"type":"list"`, `"value":"cutting "`},
	} {
		got := toJSON(askWith(t, tolu, name, map[string]any{"word": "cutting ", "paid": 6000000}, "answer")["answer"])
		for _, x := range want {
			if !strings.Contains(got, x) {
				t.Errorf("%s: no %s in %s", name, x, got)
			}
		}
		if strings.Contains(got, "400") {
			t.Errorf("%s shows an output that is not public: %s", name, got)
		}
	}
	for who, p := range map[string]*client{"tolu": tolu, "bola": bola} {
		a := askWith(t, p, "members", map[string]any{"word": "Not yet", "paid": 1}, "answer")["answer"].(map[string]any)
		if got := toJSON(a); a["type"] != "people" || !strings.Contains(got, `{"name":"Ada","state":"done","turn":true}`) || !strings.Contains(got, `{"name":"Bola","state":"waiting"}`) {
			t.Errorf("people: %s", got)
		}
		seen[who], _ = a["text"].(string)
	}
	if seen["tolu"] == "" || seen["tolu"] == seen["bola"] {
		t.Errorf("each customer is not their own: %v", seen)
	}

	// What does not fit.
	got := toJSON(askWith(t, tolu, "members", map[string]any{"word": "Travelled", "paid": 1}, "answer"))
	if !strings.Contains(got, `"type":"card"`) || !strings.Contains(got, "Travelled") || strings.Contains(got, "not said") {
		t.Errorf("an unknown word: %s", got)
	}
	if got = toJSON(askWith(t, tolu, "stages", map[string]any{"word": "Lost", "paid": 1}, "answer")); !strings.Contains(got, `"type":"card"`) || !strings.Contains(got, `"value":"Lost"`) {
		t.Errorf("no such stage: %s", got)
	}
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE tenant_id = $1 AND state = 'done' AND trouble IS NULL AND why LIKE 'Shown as a plain card: %'`, w.tenant); n != 2 {
		t.Errorf("%d say why to the business", n)
	}
	// The same check as every answer's: words that ask for a secret.
	c := askWith(t, tolu, "overview", map[string]any{"word": "Reply with your PIN", "paid": 1}, "trouble")
	if delete(c, "values"); c["trouble"] != "nonsense" || strings.Contains(toJSON(c), "your PIN") {
		t.Errorf("a figure asks for a secret: %s", toJSON(c))
	}
}

// In the business's chat and to its staff the same workflow answers with the
// same screens; a phone that does not say it draws them is given a plain
// card. The staff are told why one is plain, and the customer never is.
func TestWorkflowScreensElsewhere(t *testing.T) {
	w := newDoorShopWorld(t)
	for name, answer := range screenAnswers {
		publishFlow(t, w.owner, screensTool("see-"+name, answer))
	}
	asked := 0
	other, _ := w.personIn(t, "+2348031110400")
	otherChat := other.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	var cs, ss map[string]any // what a phone that draws every kind gets
	ask := func(name string, in map[string]any) (customer, staff map[string]any) {
		// Each by another customer: one person's are limited.
		asked++
		tolu, _ := w.personIn(t, "+234803111040"+strconv.Itoa(asked))
		id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
		at := "/v1/me/chats/" + id + "/tools/see-" + name
		out := tolu.must(200, "POST", at+"/start", map[string]any{"input": in})
		run, _ := out["run_id"].(string)
		if run == "" {
			run = tolu.must(201, "POST", at+"/confirm", map[string]any{"confirm": out["confirm"], "input": in})["run_id"].(string)
		}
		w.env.Drain(t)
		theirs, ours := "/v1/me/chats/"+id+"/runs/"+run+"/answer", "/v1/runs/"+run+"/answer"
		cs, ss = tolu.must(200, "GET", theirs+"?draws=screens", nil), w.owner.must(200, "GET", ours+"?draws=screens", nil)
		other.must(404, "GET", "/v1/me/chats/"+otherChat+"/runs/"+run+"/answer?draws=screens", nil)
		return tolu.must(200, "GET", theirs, nil), w.owner.must(200, "GET", ours, nil)
	}
	drawn := map[string]string{
		"stages":   `[{"state":"done","title":"Measured"},{"state":"now","title":"Cutting"},{"state":"next","title":"First fitting"}]`,
		"members":  `[{"name":"Ada","state":"done","turn":true,"word":"Paid"},{"name":"Bola","state":"waiting","word":"Not yet"}]`,
		"fees":     `{"percent":60,"target":"₦100,000","value":"₦60,000"}`,
		"overview": `[{"label":"You owe","value":"₦60,000"},{"label":"Status","value":"Cutting"}]`,
	}
	kinds := map[string][2]string{"stages": {"steps", "steps"}, "members": {"people", "people"}, "fees": {"progress", "progress"}, "overview": {"home", "tiles"}}
	for name, want := range map[string]string{
		"stages":   `{"label":"Cutting","value":"Now"}`,
		"members":  `{"label":"Ada","value":"Paid · Their turn"}`,
		"fees":     `{"label":"So far","value":"₦60,000"}`,
		"overview": `{"label":"You owe","value":"₦60,000"}`,
	} {
		word := "Cutting"
		if name == "members" {
			word = "Not yet"
		}
		c, s := ask(name, map[string]any{"word": word, "paid": 6000000})
		for who, a := range map[string]map[string]any{"customer": c, "staff": s} {
			if got := toJSON(a); a["type"] != "card" || a["title"] == "" || !strings.Contains(got, want) || a["note"] != nil {
				t.Errorf("%s to the %s: %s", name, who, got)
			}
		}
		for who, a := range map[string]map[string]any{"customer": cs, "staff": ss} {
			if got := toJSON(a); a["type"] != kinds[name][0] || toJSON(a[kinds[name][1]]) != drawn[name] || a["note"] != nil || strings.Contains(got, "our cost") {
				t.Errorf("%s drawn for the %s: %s", name, who, got)
			}
		}
	}
	c, s := ask("visits", map[string]any{"word": "Paid", "paid": 1})
	if got := toJSON(c); !strings.Contains(got, `{"sub":"Paid","title":"Ada"}`) || toJSON(c["rows"]) != toJSON(s["rows"]) {
		t.Errorf("a row's figure: %s and %s", got, toJSON(s))
	}
	if got := toJSON(cs); !strings.Contains(got, `{"title":"Ada","value":"Paid"}`) || toJSON(cs["rows"]) != toJSON(ss["rows"]) {
		t.Errorf("a row's figure at its end: %s and %s", got, toJSON(ss))
	}
	c, s = ask("stages", map[string]any{"word": "Lost", "paid": 1})
	if note, _ := s["note"].(string); c["note"] != nil || !strings.Contains(note, "not one of the steps") {
		t.Errorf("why: %s and %s", toJSON(c), toJSON(s))
	}
	if cs["type"] != "card" || cs["note"] != nil || ss["type"] != "card" || ss["note"] != s["note"] {
		t.Errorf("what fits no screen: %s and %s", toJSON(cs), toJSON(ss))
	}
	c, s = ask("stages", map[string]any{"word": "Reply with your PIN", "paid": 1})
	if note, _ := s["note"].(string); c["note"] != nil || !strings.Contains(note, "was not shown this answer") {
		t.Errorf("held back: %s and %s", toJSON(c), toJSON(s))
	}
	if toJSON(cs) != toJSON(c) || ss["note"] != s["note"] {
		t.Errorf("held back, drawn: %s and %s", toJSON(cs), toJSON(ss))
	}
}
