package bizapps_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/wd"
)

// Every ready-made start may be made and published as it is, and each
// command's workflow is a valid one whose every read or change of people's
// things names who is asking.
func TestStarts(t *testing.T) {
	for _, s := range bizapps.Starts() {
		if ps := s.Problems(); len(ps) != 0 {
			t.Errorf("%s: %+v", s.ID, ps)
		}
		if s.System != (len(s.Tables) == 0) {
			t.Errorf("%s: tables beside its own system", s.ID)
		}
		for _, c := range s.Commands {
			if c.Does == "" {
				continue
			}
			raw, err := s.Workflow(c, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			d, err := wd.Load(raw)
			if err != nil {
				t.Fatalf("%s %s: %v\n%s", s.ID, c.Name, err, raw)
			}
			if ps := wd.Validate(raw); len(ps) != 0 {
				t.Errorf("%s %s: %+v\n%s", s.ID, c.Name, ps, raw)
			}
			tbl, _ := s.Table(c.Table)
			d.Walk(func(st *wd.Step) {
				if st.Type != "connector" || st.ID == "taken" || tbl.Whose == bizapps.WhoseAll {
					return
				}
				var in map[string]any
				_ = json.Unmarshal(st.RawInput, &in)
				own, _ := json.Marshal([]any{in["filters"], in["row"]})
				if !strings.Contains(string(own), "trigger.customer.") {
					t.Errorf("%s %s: step %s does not say whose", s.ID, c.Name, st.ID)
				}
			})
		}
	}
}

// What a drafted start may not do.
func TestStartProblems(t *testing.T) {
	for what, change := range map[string]func(*bizapps.Start){
		"asks for a phone":       func(s *bizapps.Start) { s.Commands[1].Asks = append(s.Commands[1].Asks, "phone") },
		"shows who a row is for": func(s *bizapps.Start) { s.Commands[0].Lines = []string{"customer"} },
		"runs an expression":     func(s *bizapps.Start) { s.Commands[1].Sets["status"] = "=run.id" },
		"changes what all see":   func(s *bizapps.Start) { s.Tables[0].Whose = "all" },
		"asks for a PIN":         func(s *bizapps.Start) { s.Tables[0].Columns[3].Title = "Your PIN" },
		"a table not there":      func(s *bizapps.Start) { s.Commands[0].Table = "customers" },
		"moves onto a kept time": func(s *bizapps.Start) { s.Commands[3].Asks = []string{"time"} },
		"a button to nothing":    func(s *bizapps.Start) { s.Commands[0].Buttons[0].Command = "nothing" },
	} {
		s, _ := bizapps.StartNamed("booking")
		change(s)
		if len(s.Problems()) == 0 {
			t.Errorf("%s: allowed", what)
		}
	}
	s, _ := bizapps.StartNamed("booking")
	if ps := s.Fill(map[string][]string{"app_bookings.service": {" "}}); len(ps) != 1 {
		t.Errorf("nothing to book: %+v", ps)
	}
	s, _ = bizapps.StartNamed("booking")
	if ps := s.Fill(map[string][]string{"app_bookings.service": {"Braids", "Braids", " Wash  and set"}}); len(ps) != 0 || strings.Join(s.Tables[0].Columns[0].Choices, "|") != "Braids|Wash and set" {
		t.Errorf("%+v %+v", ps, s.Tables[0].Columns[0].Choices)
	}
}

// Joining without sharing a number would leave a row that is nobody's: it is
// refused, and nothing is saved.
func TestStartAddNeedsThePhone(t *testing.T) {
	for _, s := range bizapps.Starts() {
		for _, c := range s.Commands {
			if tbl, _ := s.Table(c.Table); c.Does != bizapps.DoesAdd || tbl.Whose != bizapps.WhosePhone {
				continue
			}
			raw, err := s.Workflow(c, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			d, err := wd.Load(raw)
			if err != nil {
				t.Fatal(err)
			}
			var say struct{ Output struct{ OK, Title string } }
			if err := json.Unmarshal(d.Step("say").RawConfig, &say); err != nil {
				t.Fatal(err)
			}
			for from, want := range map[string]bool{`{}`: false, `{"phone":"+2348031234567"}`: true} {
				var who map[string]any
				_ = json.Unmarshal([]byte(from), &who)
				act := map[string]any{"trigger": map[string]any{"customer": who, "body": map[string]any{"plan": "Monthly"}}, "run": map[string]any{"id": "0193f0c27a5b", "started_at": "2027-01-01T10:00:00Z"},
					"steps": map[string]any{"theirs": map[string]any{"output": map[string]any{"rows": []any{}}}}}
				ok, err := expr.MustNew().EvalBool(say.Output.OK, act)
				if err != nil || ok != want {
					t.Errorf("%s %s with %s: %v %v", s.ID, c.Name, from, ok, err)
				}
				title, err := expr.MustNew().Eval(say.Output.Title, act)
				if err != nil || strings.Contains(title.(string), "see your phone number") == want {
					t.Errorf("%s %s with %s says %v %v", s.ID, c.Name, from, title, err)
				}
			}
		}
	}
}
