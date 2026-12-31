package bizapps_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

func TestTermsPeopleProgressShare(t *testing.T) {
	d, _ := pinDoc(t)
	loan := func(without string) string {
		l := map[string]any{"received": "₦60,000", "repaid": "₦63,000", "interest": "₦3,000", "fees": "None", "yearly_rate": "60%", "due": "8 January 2027", "late": "₦200 a day"}
		delete(l, without)
		raw, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "terms", "title": "Your offer", "terms": map[string]any{"loan": l}}})
		return string(raw)
	}
	got, err := bizapps.ReadReply([]byte(loan("")), d, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a := got.Answer; a.Terms.Loan != nil || a.Terms.Give.Value != "₦63,000" || len(a.Pairs) != 5 || !strings.Contains(a.Words(), "If you pay late: ₦200 a day") {
		t.Fatalf("a loan: %+v", a)
	}
	// Every figure, or none is shown.
	for _, f := range []string{"received", "repaid", "interest", "fees", "yearly_rate", "due", "late"} {
		if _, err := bizapps.ReadReply([]byte(loan(f)), d, nil); err == nil || !strings.Contains(err.Error(), f) {
			t.Errorf("a loan without %s: %v", f, err)
		}
	}
	for name, c := range map[string]struct{ body, want string }{
		"a loan by another name": {`{"answer":{"type":"terms","title":"Your offer","terms":{"get":{"label":"You receive","value":"₦60,000"},"give":{"label":"You repay","value":"₦63,000"}}}}`, "terms.loan"},
		"terms with no price":    {`{"answer":{"type":"terms","title":"Gym","terms":{"get":{"label":"You get","value":"A year"}}}}`, "terms.give"},
		"a gym":                  {`{"answer":{"type":"terms","title":"Gym","terms":{"get":{"label":"You get","value":"A year"},"give":{"label":"You pay","value":"₦90,000"}}}}`, ""},
		"nobody":                 {`{"answer":{"type":"people","title":"Ajo"}}`, "1 to 30"},
		"another state":          {`{"answer":{"type":"people","title":"Ajo","people":[{"name":"Ada","state":"owing"}]}}`, "late"},
		"past the end":           {`{"answer":{"type":"progress","title":"Rent","progress":{"value":"₦1","target":"₦2","percent":101}}}`, "0 to 100"},
		"how far":                {`{"answer":{"type":"progress","title":"Rent","progress":{"value":"₦1","target":"₦2","percent":50}}}`, ""},
		"shared with no button":  {`{"answer":{"type":"text","text":"x","buttons":[{"label":"Share","share":{"title":"Ajo"}}]}}`, "1 or 2"},
		"shared twice over":      {`{"answer":{"type":"text","text":"x","buttons":[{"label":"Share","share":{"title":"Ajo","buttons":[{"label":"x","share":{"title":"y"}}]}}]}}`, "starts a command"},
		"shared and pressed":     {`{"answer":{"type":"text","text":"x","buttons":[{"label":"Share","command":"withdraw","share":{"title":"Ajo","buttons":[{"label":"Join","command":"withdraw"}]}}]}}`, "one thing"},
		"shared":                 {`{"answer":{"type":"text","text":"x","buttons":[{"label":"Share","share":{"title":"Ajo","buttons":[{"label":"Join","command":"withdraw"}]}}]}}`, ""},
	} {
		if _, err := bizapps.ReadReply([]byte(c.body), d, nil); (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

func TestLiveChoices(t *testing.T) {
	cmd := func(props string) bizapps.Command {
		return bizapps.Command{Name: "visit", About: "x", Input: json.RawMessage(`{"properties":{"day":{"type":"string","title":"Day"},"time":` + props + `}}`)}
	}
	ok := cmd(`{"type":"string","title":"Time","choices":"times","choices_after":["day"]}`)
	if _, err := ok.Fields(); err != nil {
		t.Fatal(err)
	}
	if l := ok.Live(); len(l) != 1 || l["time"].List != "times" || l["time"].After[0] != "day" {
		t.Fatalf("%+v", l)
	}
	if raw, _ := json.Marshal(ok.Schema()); !strings.Contains(string(raw), `"choices":"times"`) {
		t.Fatalf("the form a phone draws: %s", raw)
	}
	if p := ok.InputProblems(map[string]any{"time": "t9"}); len(p) != 0 {
		t.Fatal(p)
	}
	for name, props := range map[string]string{
		"a list in place of its name": `{"type":"string","title":"Time","choices":["a"]}`,
		"a number":                    `{"type":"number","title":"Time","choices":"times"}`,
		"both":                        `{"type":"string","title":"Time","choices":"times","enum":["a"]}`,
		"after nothing there is":      `{"type":"string","title":"Time","choices":"times","choices_after":["week"]}`,
		"after itself":                `{"type":"string","title":"Time","choices":"times","choices_after":["time"]}`,
		"after alone":                 `{"type":"string","title":"Time","choices_after":["day"]}`,
	} {
		if _, err := cmd(props).Fields(); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
	for body, good := range map[string]bool{
		`{"choices":[{"value":"a","label":"A"}]}`:                           true,
		`{"choices":[],"empty":"None"}`:                                     true,
		`{"choices":[]}`:                                                    false,
		`{"choices":[{"value":"a","label":"A"},{"value":"a","label":"B"}]}`: false,
		`{"choices":[{"value":"a"}]}`:                                       false,
		`{"answer":{"type":"text","text":"x"}}`:                             false,
		`{"sorry":{"text":"Closed"}}`:                                       true,
	} {
		if _, err := bizapps.ReadChoices([]byte(body), nil, nil); (err == nil) != good {
			t.Errorf("%s: %v", body, err)
		}
	}
}
