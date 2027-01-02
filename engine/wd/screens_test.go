package wd

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func drawn(t *testing.T, answer string, outputs map[string]any) DrawnAnswer {
	t.Helper()
	var a Answer
	if err := json.Unmarshal([]byte(answer), &a); err != nil {
		t.Fatal(err)
	}
	// As read and written again: a step's state stays one value.
	raw, _ := json.Marshal(a)
	var b Answer
	if err := json.Unmarshal(raw, &b); err != nil {
		t.Fatal(err)
	}
	return DrawAnswer(&b, outputs, nil)
}

func said(a DrawnAnswer) string { raw, _ := json.Marshal(a); return string(raw) }

func TestDrawScreens(t *testing.T) {
	people := func(n int) []any {
		var out []any
		for i := range n {
			out = append(out, map[string]any{"name": fmt.Sprintf("P%d", i+1), "status": "Paid"})
		}
		return out
	}
	const (
		stages  = `{"type":"steps","title":"=outputs.item","stages":["Measured","Cutting","First fitting"],"now":"=outputs.stage"}`
		listed  = `{"type":"steps","title":"Order","from":"steps","item":{"title":"=item.t","sub":"=item.s","state":"=item.at"}}`
		group   = `{"type":"people","title":"Week 4","from":"members","item":{"name":"=item.name","state":"=item.status","turn":"=item.collects"},"states":{"Paid":"done","Not yet":"waiting","Owing":"late"}}`
		fees    = `{"type":"progress","title":"Fees","value":"=outputs.paid","target":"=outputs.total","money":true,"lines":[{"label":"Child","value":"Ada"}]}`
		visits  = `{"type":"progress","title":"Visits","value":"=outputs.paid","target":"=outputs.total"}`
		welcome = `{"type":"home","text":"Welcome","tiles":[{"label":"Visits","value":"=outputs.visits"},{"label":"You owe","amount":"=outputs.owed","sub":"Due Friday"}]}`
	)
	type m = map[string]any
	for name, c := range map[string]struct {
		answer  string
		outputs m
		want    string
	}{
		"a stage, however it is written": {stages, m{"item": "Agbada", "stage": " cutting "}, `{"type":"steps","title":"Agbada","steps":[{"title":"Measured","state":"done"},{"title":"Cutting","state":"now"},{"title":"First fitting","state":"next"}]}`},
		"not one of the stages":          {stages, m{"item": "Agbada", "stage": "Lost"}, `{"type":"card","title":"Agbada","lines":[{"label":"Now","value":"Lost"}],"why":"where it is now is \"Lost\", which is not one of the stages"}`},
		"no stage":                       {stages, m{"item": "Agbada"}, `{"type":"card","title":"Agbada","why":"where it is now is \"\", which is not one of the stages"}`},
		"steps of a list":                {listed, m{"steps": []any{m{"t": "Paid", "s": "Monday", "at": "done"}, m{"t": "Sent", "at": "now"}}}, `{"type":"steps","title":"Order","steps":[{"title":"Paid","sub":"Monday","state":"done"},{"title":"Sent","state":"now"}]}`},
		"a step's state not known":       {listed, m{"steps": []any{m{"t": "Paid", "s": "Monday", "at": "done"}, m{"t": "Sent", "s": "By bus", "at": "soon"}}}, `{"type":"card","title":"Order","lines":[{"label":"Paid","value":"Done · Monday"},{"label":"Sent","value":"By bus"}],"why":"step 2 is \"soon\", and a step is done, now or next"}`},
		"no steps":                       {listed, m{"steps": []any{}}, `{"type":"card","title":"Order","why":"there are no steps to show"}`},
		"people":                         {group, m{"members": []any{m{"name": "Ada", "status": "paid", "collects": true}, m{"name": "Bola", "status": "Owing"}}}, `{"type":"people","title":"Week 4","people":[{"name":"Ada","state":"done","turn":true},{"name":"Bola","state":"late"}]}`},
		"a word nobody explained":        {group, m{"members": []any{m{"name": "Ada", "status": "Paid"}, m{"name": "Bola", "status": "Travelled"}}}, `{"type":"card","title":"Week 4","lines":[{"label":"Ada","value":"Paid"},{"label":"Bola","value":"Travelled"}],"why":"person 2 is \"Travelled\", and what that word means is not said"}`},
		"nobody":                         {group, m{}, `{"type":"card","title":"Week 4","why":"there is nobody to show"}`},
		"far along, in money":            {fees, m{"paid": 6000000, "total": 10000000}, `{"type":"progress","title":"Fees","lines":[{"label":"Child","value":"Ada"}],"progress":{"value":"₦60,000","target":"₦100,000","percent":60}}`},
		"billions, and past the end":     {fees, m{"paid": int64(250000000000050), "total": int64(100000000000000)}, `{"type":"progress","title":"Fees","lines":[{"label":"Child","value":"Ada"}],"progress":{"value":"₦2,500,000,000,000.50","target":"₦1,000,000,000,000","percent":100}}`},
		"nearly there is not there":      {visits, m{"paid": 1999.5, "total": 2000}, `{"type":"progress","title":"Visits","progress":{"value":"1,999.5","target":"2,000","percent":99}}`},
		"nowhere to go":                  {fees, m{"paid": 100, "total": 0}, `{"type":"card","title":"Fees","lines":[{"label":"So far","value":"₦1"},{"label":"Out of","value":"₦0"},{"label":"Child","value":"Ada"}],"why":"where it goes is ₦0, so there is no way to say how far it is"}`},
		"not numbers":                    {visits, m{"paid": "a few", "total": 10}, `{"type":"card","title":"Visits","lines":[{"label":"Out of","value":"10"}],"why":"how far it is, or where it goes, is not a number"}`},
		"home, a figure not known":       {welcome, m{"owed": 1500000}, `{"type":"home","text":"Welcome","tiles":[{"label":"You owe","value":"₦15,000","sub":"Due Friday"}]}`},
	} {
		if got := said(drawn(t, c.answer, c.outputs)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", name, got, c.want)
		}
	}
	if a := drawn(t, group, m{"members": people(30)}); a.Type != "people" || len(a.People) != 30 {
		t.Errorf("30 people: %s", said(a))
	}
	a := drawn(t, group, m{"members": people(31)})
	if a.Type != "card" || len(a.Lines) != AnswerCardLines || a.Lines[7] != (DrawnLine{"And more", "24"}) || !strings.Contains(a.Why, "31 people") {
		t.Errorf("31 people: %s", said(a))
	}
	// Where a screen is not drawn yet: the business's own words, no colour
	// or state of ours.
	if got := said(drawn(t, group, m{"members": []any{m{"name": "Ada", "status": "Paid", "collects": true}}}).Plain()); got != `{"type":"card","title":"Week 4","lines":[{"label":"Ada","value":"Paid · Their turn"}]}` {
		t.Errorf("plain: %s", got)
	}
}

func TestScreenProblems(t *testing.T) {
	doc := func(answer string) []byte {
		return []byte(`{"schema":"wd/v1","id":"wf_x","version":1,"name":"X","trigger":{"type":"manual"},
			"inputs":{"schema":{"type":"object","properties":{}}},
			"outputs":[{"name":"n","type":"integer","title":"N","description":"N","public":true,"value":"=steps.a.output.n"},
			  {"name":"s","type":"string","title":"S","description":"S","public":true,"value":"=steps.a.output.s"},
			  {"name":"l","type":"list","title":"L","description":"L","public":true,"value":"=steps.a.output.l"},
			  {"name":"own","type":"list","title":"Own","description":"Own","value":"=steps.a.output.l"}],
			"tool":{"name":"X","command":"x-it","about":"X","for":"customers","answer":` + answer + `},
			"steps":[{"id":"a","type":"transform","config":{"output":{"n":1,"s":"a","l":[]}}}]}`)
	}
	for answer, want := range map[string]string{
		`{"type":"steps","title":"T","stages":["A","B"],"now":"=outputs.s"}`:                                            "",
		`{"type":"steps","title":"T","stages":["A","a"],"now":"=outputs.s"}`:                                            "is there twice",
		`{"type":"steps","title":"T","stages":["A","B"]}`:                                                               "which of the stages it is at now",
		`{"type":"steps","title":"T","stages":["A","B"],"now":"C"}`:                                                     `"C" is not one of the stages`,
		`{"type":"steps","title":"T"}`:                                                                                  "steps are stages with now, or a list",
		`{"type":"steps","title":"T","from":"s","item":{"title":"=item.t","state":"=item.s"}}`:                          `"s" is string`,
		`{"type":"people","title":"T","from":"l","item":{"name":"=item.n","state":"=item.s"},"states":{"Paid":"done"}}`: "",
		`{"type":"people","title":"T","from":"own","item":{"name":"=item.n"}}`:                                          "not marked public",
		`{"type":"people","title":"T","from":"l","item":{"name":"=item.n"},"states":{"Paid":"yes"}}`:                    "schema",
		`{"type":"progress","title":"T","value":"=outputs.n","target":"100"}`:                                           "",
		`{"type":"progress","title":"T","value":"=outputs.s","target":"100"}`:                                           `"s" is string, and this is a number`,
		`{"type":"progress","title":"T","value":"=outputs.n","target":"lots"}`:                                          `"lots" is not a number`,
		`{"type":"home","tiles":[{"label":"N","value":"=outputs.n"},{"label":"Owed","amount":"=outputs.n"}]}`:           "",
		`{"type":"home"}`:                         "shows some words or a figure",
		`{"type":"home","tiles":[{"label":"N"}]}`: `what figure "N" shows`,
		`{"type":"home","tiles":[{"label":"N","value":"1","amount":"=outputs.n"}]}`:                                                                    "not both",
		`{"type":"home","text":"Hi","tiles":[{"label":"N","value":"=outputs.zzz"}]}`:                                                                   `no output is called "zzz"`,
		`{"type":"list","from":"l","item":{"title":"=item.t","amount":"=item.kobo"}}`:                                                                  "",
		`{"type":"card","title":"T","lines":[` + strings.Repeat(`{"label":"a","value":"b"},`, 7) + `{"label":"a","value":"b"}]}`:                       "",
		`{"type":"card","title":"T","amount":"=outputs.n","lines":[` + strings.Repeat(`{"label":"a","value":"b"},`, 7) + `{"label":"a","value":"b"}]}`: "the amount one of them",
	} {
		probs := fmt.Sprint(Validate(doc(answer)))
		if want == "" && probs != "[]" || !strings.Contains(probs, want) {
			t.Errorf("%s: %s", answer, probs)
		}
	}
}
