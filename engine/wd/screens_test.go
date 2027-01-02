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
		money   = `{"type":"card","title":"Bill","lines":[{"label":"Paid","value":"=outputs.paid_kobo"},{"label":"Items","value":"=outputs.n"},{"label":"Due","value":"=outputs.due_kobo"}]}`
		welcome = `{"type":"home","text":"Welcome","tiles":[{"label":"Visits","value":"=outputs.visits"},{"label":"You owe","amount":"=outputs.owed","sub":"Due Friday"}]}`
	)
	type m = map[string]any
	for name, c := range map[string]struct {
		answer  string
		outputs m
		want    string
	}{
		"a stage, however it is written": {stages, m{"item": "Agbada", "stage": " cutting "}, `{"type":"steps","title":"Agbada","steps":[{"title":"Measured","state":"done"},{"title":"Cutting","state":"now"},{"title":"First fitting","state":"next"}]}`},
		"not one of the stages":          {stages, m{"item": "Agbada", "stage": "Lost"}, `{"type":"card","title":"Agbada","lines":[{"label":"Now","value":"Lost"}],"why":"where it is now is “Lost”, which is not one of the steps"}`},
		"no stage":                       {stages, m{"item": "Agbada"}, `{"type":"card","title":"Agbada","why":"nothing says which of the steps it is at now"}`},
		"steps of a list":                {listed, m{"steps": []any{m{"t": "Paid", "s": "Monday", "at": "done"}, m{"t": "Sent", "at": "now"}}}, `{"type":"steps","title":"Order","steps":[{"title":"Paid","sub":"Monday","state":"done"},{"title":"Sent","state":"now"}]}`},
		"a step's state not known":       {listed, m{"steps": []any{m{"t": "Paid", "s": "Monday", "at": "done"}, m{"t": "Sent", "s": "By bus", "at": "soon"}}}, `{"type":"card","title":"Order","lines":[{"label":"Paid","value":"Done · Monday"},{"label":"Sent","value":"By bus"}],"why":"step 2 is “soon”, and a step is done, now or next"}`},
		"no steps":                       {listed, m{"steps": []any{}}, `{"type":"card","title":"Order","why":"there are no steps to show"}`},
		"people":                         {group, m{"members": []any{m{"name": "Ada", "status": "paid", "collects": true}, m{"name": "Bola", "status": "Owing"}}}, `{"type":"people","title":"Week 4","people":[{"name":"Ada","state":"done","turn":true,"word":"paid"},{"name":"Bola","state":"late","word":"Owing"}]}`},
		"a word nobody explained":        {group, m{"members": []any{m{"name": "Ada", "status": "Paid"}, m{"name": "Bola", "status": "Travelled"}}}, `{"type":"card","title":"Week 4","lines":[{"label":"Ada","value":"Paid"},{"label":"Bola","value":"Travelled"}],"why":"person 2 is “Travelled”, and what that word means is not said"}`},
		"nobody":                         {group, m{}, `{"type":"card","title":"Week 4","why":"there is nobody to show"}`},
		"far along, in money":            {fees, m{"paid": 6000000, "total": 10000000}, `{"type":"progress","title":"Fees","lines":[{"label":"Child","value":"Ada"}],"progress":{"value":"₦60,000","target":"₦100,000","percent":60}}`},
		"billions, and past the end":     {fees, m{"paid": int64(250000000000050), "total": int64(100000000000000)}, `{"type":"progress","title":"Fees","lines":[{"label":"Child","value":"Ada"}],"progress":{"value":"₦2,500,000,000,000.50","target":"₦1,000,000,000,000","percent":100}}`},
		"57 of 100 is 57":                {visits, m{"paid": 57, "total": 100}, `{"type":"progress","title":"Visits","progress":{"value":"57","target":"100","percent":57}}`},
		"29 of 100, in money, is 29":     {fees, m{"paid": 2900, "total": 10000}, `{"type":"progress","title":"Fees","lines":[{"label":"Child","value":"Ada"}],"progress":{"value":"₦29","target":"₦100","percent":29}}`},
		"below nothing":                  {visits, m{"paid": -5, "total": 100}, `{"type":"progress","title":"Visits","progress":{"value":"−5","target":"100","percent":0}}`},
		"nearly there is not there":      {visits, m{"paid": 1999.5, "total": 2000}, `{"type":"progress","title":"Visits","progress":{"value":"1,999.5","target":"2,000","percent":99}}`},
		"nowhere to go":                  {fees, m{"paid": 100, "total": 0}, `{"type":"card","title":"Fees","lines":[{"label":"So far","value":"₦1"},{"label":"Out of","value":"₦0"},{"label":"Child","value":"Ada"}],"why":"where it goes is ₦0, so there is no way to say how far it is"}`},
		"not numbers":                    {visits, m{"paid": "a few", "total": 10}, `{"type":"card","title":"Visits","lines":[{"label":"Out of","value":"10"}],"why":"how far it is, or where it goes, is not a number"}`},
		"a line in kobo is money":        {money, m{"paid_kobo": 2500050, "n": 3, "due_kobo": "soon"}, `{"type":"card","title":"Bill","lines":[{"label":"Paid","value":"₦25,000.50"},{"label":"Items","value":"3"},{"label":"Due","value":"soon"}]}`},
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
		`{"type":"home","tiles":[{"label":"N","value":"1","amount":"=outputs.n"}]}`:                                                                                                            "not both",
		`{"type":"home","text":"Hi","tiles":[{"label":"N","value":"=outputs.zzz"}]}`:                                                                                                           `no output is called "zzz"`,
		`{"type":"list","from":"l","item":{"title":"=item.t","amount":"=item.kobo"}}`:                                                                                                          "",
		`{"type":"card","title":"T","lines":[` + strings.Repeat(`{"label":"a","value":"b"},`, 7) + `{"label":"a","value":"b"}]}`:                                                               "",
		`{"type":"card","title":"T","amount":"=outputs.n","lines":[` + strings.Repeat(`{"label":"a","value":"b"},`, 7) + `{"label":"a","value":"b"}]}`:                                         "the amount one of them",
		`{"type":"text","text":"Hi","photo":{"value":"=outputs.s","words":"A dress"},"buttons":[{"label":"Call us","call":"=outputs.s"},{"label":"Our page","link":"https://ada.example/x"}]}`: "",
		`{"type":"text","text":"Hi","photo":{"value":"=outputs.s"}}`:                                                                                                                           "schema",
		`{"type":"text","text":"Hi","photo":{"value":"http://ada.example/x.jpg","words":"A dress"}}`:                                                                                           "starting with https://",
		`{"type":"text","text":"Hi","photo":{"value":"=outputs.own","words":"A dress"}}`:                                                                                                       "not marked public",
		`{"type":"text","text":"Hi","buttons":[{"label":"Two","call":"0803","link":"https://ada.example"}]}`:                                                                                   "schema",
		`{"type":"text","text":"Hi","buttons":[{"label":"None"}]}`:                                                                                                                             "schema",
		`{"type":"text","text":"Hi","buttons":[{"label":"Call","call":"=outputs.own"}]}`:                                                                                                       "not marked public",
		`{"type":"text","text":"Hi","buttons":[{"label":"Call","call":"0803","once":true}]}`:                                                                                                   "only a button that opens a tool",
		`{"type":"text","text":"Hi","buttons":[{"label":"Go","link":"ada.example"}]}`:                                                                                                          "starting with https://",
		`{"type":"text","text":"Hi","buttons":[{"label":"Ask","share":{"title":"=outputs.s","progress":{"value":"=outputs.n","target":"10"},"buttons":[{"label":"Join","tool":"join"}]}}]}`:    "",
		`{"type":"text","text":"Hi","buttons":[{"label":"Ask","share":{"title":"=outputs.own","buttons":[{"label":"Join","tool":"join"}]}}]}`:                                                  "not marked public",
		`{"type":"text","text":"Hi","buttons":[{"label":"Ask","share":{"title":"T","buttons":[{"label":"Ring","call":"0803"}]}}]}`:                                                             "opens a tool or a page",
		`{"type":"text","text":"Hi","full":{"title":"All","sections":[{"type":"list","from":"l","item":{"title":"=item.t"}},{"type":"text","text":"=outputs.s"}]}}`:                            "",
		`{"type":"text","text":"Hi","full":{"title":"All","sections":[{"type":"text","text":"=outputs.own"}]}}`:                                                                                "/tool/answer/full/sections/0/text",
		`{"type":"text","text":"Hi","full":{"title":"All","sections":[{"type":"text","text":"Hi","full":{"title":"More","sections":[{"type":"text","text":"Hi"}]}}]}}`:                         "does not open to another",
		`{"type":"text","text":"Hi","full":{"title":"All","sections":[]}}`:                                                                                                                     "schema",
	} {
		probs := fmt.Sprint(Validate(doc(answer)))
		if want == "" && probs != "[]" || !strings.Contains(probs, want) {
			t.Errorf("%s: %s", answer, probs)
		}
	}
}

// A photo, a longer answer and buttons that call, open a page or share: a
// value that is not known leaves its part out.
func TestDrawParts(t *testing.T) {
	type m = map[string]any
	const all = `{"type":"card","title":"Agbada","photo":{"value":"=outputs.photo","words":"=outputs.what"},
		"buttons":[{"label":"Call us","call":"=outputs.phone"},{"label":"See it","link":"=outputs.page"},{"label":"Show it","share":{"title":"=outputs.what","lines":[{"label":"From","value":"=outputs.price"}],"progress":{"value":"=outputs.n","target":"4"},"buttons":[{"label":"Order","tool":"order","inputs":{"style":"=outputs.what"}}]}}],
		"full":{"title":"=outputs.what","sub":"Made to measure","sections":[{"type":"text","text":"=outputs.about"},{"type":"steps","title":"Steps","stages":["Cut","Sewn"],"now":"=outputs.at"}]}}`
	for name, c := range map[string]struct {
		outputs m
		want    string
	}{
		"all of it": {m{"photo": "https://a.example/1.jpg,https://a.example/2.jpg", "what": "Navy", "phone": " 08031234567 ", "page": "https://a.example/p?a=1,2", "price": "₦1", "n": 1, "about": "Long.", "at": "Cut"},
			`{"type":"card","title":"Agbada","buttons":[{"label":"Call us","call":"08031234567"},{"label":"See it","link":"https://a.example/p?a=1,2"},{"label":"Show it","share":{"title":"Navy","lines":[{"label":"From","value":"₦1"}],"progress":{"value":"1","target":"4","percent":25},"buttons":[{"label":"Order","tool":"order","inputs":{"style":"Navy"}}]}}],"photo":{"link":"https://a.example/1.jpg","words":"Navy"},"full":{"title":"Navy","sub":"Made to measure","sections":[{"type":"text","text":"Long."},{"type":"steps","title":"Steps","steps":[{"title":"Cut","state":"now"},{"title":"Sewn","state":"next"}]}]}}`},
		"a list of photos, and no words for it": {m{"photo": []any{"https://a.example/1.jpg"}, "at": "Lost"},
			`{"type":"card","title":"Agbada","full":{"title":"","sub":"Made to measure","sections":[{"type":"text"},{"type":"card","title":"Steps","lines":[{"label":"Now","value":"Lost"}],"why":"where it is now is “Lost”, which is not one of the steps"}]},"left":["its photo, since nothing says what it shows"]}`},
	} {
		if got := said(drawn(t, all, c.outputs)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", name, got, c.want)
		}
	}
	// A screen that comes out as a plain card keeps them.
	if got := drawn(t, `{"type":"home","tiles":[{"label":"N","value":"=outputs.n"}],"photo":{"value":"https://a.example/1.jpg","words":"Us"}}`, m{}); got.Type != "card" || got.Photo == nil {
		t.Errorf("a plain card lost its photo: %s", said(got))
	}
}
