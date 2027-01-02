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

// A number that is money is said as money.
func TestInputWordsInNaira(t *testing.T) {
	raw := json.RawMessage(`{"type":"object","properties":{"amount":{"type":"number","title":"How much","minimum":1000,"x-form":{"unit":"naira"}}}}`)
	c := bizapps.Command{Name: "save", Input: raw}
	in := map[string]any{"amount": 5.0}
	if w := strings.Join(bizapps.InputWords(c.Schema(), in, c.InputProblems(in)), " "); w != "How much: it must be ₦1,000 or more." {
		t.Fatal(w)
	}
	fs, err := c.Fields()
	if err != nil || len(fs) != 1 || !fs[0].Naira {
		t.Fatalf("%+v %v", fs, err)
	}
	for _, said := range []string{"5,000", "₦5,000", "N5000", "NGN 5,000", "5000 naira"} {
		if v, err := fs[0].Parse(said); err != nil || v != 5000.0 {
			t.Errorf("%q: %v %v", said, v, err)
		}
	}
	for _, said := range []string{"naira", "none", "₦"} {
		if v, err := fs[0].Parse(said); err == nil {
			t.Errorf("%q was read as %v", said, v)
		}
	}
}
