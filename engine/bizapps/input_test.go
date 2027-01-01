package bizapps_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// What does not fit a form is said in words a person can act on.
func TestInputWords(t *testing.T) {
	raw := json.RawMessage(`{"type":"object","required":["amount"],"properties":{
		"amount":{"type":"number","title":"How much","minimum":100,"maximum":5000},
		"day":{"type":"string","title":"From which day","format":"date"},
		"mail":{"type":"string","title":"Email","format":"email"}}}`)
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   map[string]any
		says string
	}{
		{map[string]any{"amount": 500.0, "day": "2027-01-31", "mail": "a@b.test"}, ""},
		{map[string]any{"amount": 5.0}, "How much"},
		{map[string]any{"amount": 9000.0}, "5,000"},
		{map[string]any{"amount": 500.0, "day": "31/01/2027"}, "From which day"},
		{map[string]any{"amount": 500.0, "mail": "nobody"}, "Email"},
	} {
		probs := (&bizapps.Command{Input: raw}).InputProblems(c.in)
		if (len(probs) == 0) != (c.says == "") {
			t.Fatalf("%v: %v", c.in, probs)
		}
		if w := bizapps.InputWords(schema, c.in, probs); !strings.Contains(strings.Join(w, " "), c.says) {
			t.Fatalf("%v: %q", c.in, w)
		}
	}
}
