package api_test

import (
	"encoding/json"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
)

// A typed request read by the model leaves with its account numbers and
// phones masked, and a list's line never takes ten digits cut from a code.
func TestPrivacyToolRequestMasked(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	var mu sync.Mutex
	var seen []string
	w.srv.AI = &api.AISettings{Provider: &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		mu.Lock()
		seen = append(seen, req.Messages[len(req.Messages)-1].Text)
		mu.Unlock()
		raw, _ := json.Marshal(map[string]any{"tool": "none", "thing": "", "price_naira": 0, "count": 0, "name": "", "minutes": 0})
		return &ai.Response{JSON: raw, Text: string(raw)}, nil
	}}}
	owner := w.tenant(t, "Bayo Rice", "bayo@privacy.test")
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	owner.must(200, "POST", "/v1/chat-tools/request", map[string]any{"text": "received 50k from 0123456789, call 08031234567"})
	mu.Lock()
	defer mu.Unlock()
	if len(seen) == 0 {
		t.Fatal("the model was not asked")
	}
	long := regexp.MustCompile(`\d{3}[\d\s.\-]{5,}\d`)
	for _, s := range seen {
		if long.MatchString(strings.NewReplacer("10 digits", "").Replace(s)) || strings.Contains(s, "0123456789") || strings.Contains(s, "8031234567") {
			t.Fatalf("a number reached the model: %q", s)
		}
	}

	lines := owner.must(200, "POST", "/v1/payment-batches/read", map[string]any{"text": "FT2611305566 Chidi GTB 5000\nChidi GTB 0123456789 45 000\nacct0123456789 gtb 5k"})["lines"].([]any)
	if l := lines[0].(map[string]any); l["account_number"] != nil && l["account_number"] != "" {
		t.Fatalf("a code read as an account: %v", l)
	}
	if l := lines[1].(map[string]any); l["amount_kobo"] != float64(4500000) {
		t.Fatalf("spaced thousands in a list: %v", l)
	}
	if l := lines[2].(map[string]any); l["account_number"] != "0123456789" {
		t.Fatalf("an account glued to its word: %v", l)
	}
}
