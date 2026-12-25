package api_test

import (
	"strings"
	"testing"
)

// A business that keeps no stock list (VT11): how many were sold is never
// what they were sold for, a sale is never read as money spent, and one
// recorded as money in can be undone by voice.
func TestVoiceSoldNoStock(t *testing.T) {
	g := newVoiceRig(t, "Ada's Shop", "ada@nostock.test")
	o := g.owner
	str := func(v map[string]any, k string) string { s, _ := v[k].(string); return s }

	// No price said: asked, nothing recorded.
	for said, ask := range map[string]string{
		"sold 3 bags of rice":           "How much were the 3 bags of rice?",
		"I sold 5 bags of cement today": "How much were the 5 bags of cement?",
		"sold 3 rice":                   "How much were the 3 rice?",
		"sold 500 eggs":                 "How much were the 500 eggs?",
		"sold 1000 sachets of water":    "How much were the 1000 sachets of water?",
		"sold iphone 13":                "How much",
	} {
		v := g.say(t, o, said)
		if v["state"] != "unsorted" || !strings.HasPrefix(str(v, "question"), ask) {
			t.Errorf("%q: %v %v %q", said, v["state"], v["line"], v["question"])
		}
	}

	// The price said, each way it is said.
	for said, much := range map[string]string{
		"sold 3 bags of rice for 5000":       "₦5,000 in",
		"sold 2 bread 1000":                  "₦1,000 in",
		"sold rice 5k":                       "₦5,000 in",
		"sold 5000 naira bread":              "₦5,000 in",
		"sold 200 loaves of bread for 40000": "₦40,000 in",
	} {
		v := g.say(t, o, said)
		if v["state"] != "recorded" || !strings.Contains(str(v, "line"), much) {
			t.Errorf("%q: %v %v %q", said, v["state"], v["line"], v["question"])
		}
	}
	if v := g.say(t, o, "sold 5000 worth of fuel"); strings.Contains(str(v, "line"), "spent") {
		t.Errorf("a sale read as spending: %v", v)
	}

	// Answered, then undone: what it was goes with the money.
	v := g.say(t, o, "sold 3 bags of rice")
	v = o.must(200, "POST", "/v1/voice/commands/"+str(v, "id")+"/answer", map[string]any{"value": "90000"})
	if v["state"] != "recorded" || v["can_undo"] != true {
		t.Fatalf("answered: %v", v)
	}
	if got := o.must(200, "POST", "/v1/voice/commands/"+str(v, "id")+"/undo", nil); got["state"] != "undone" {
		t.Fatalf("undone: %v", got)
	}
}
