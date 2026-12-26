package api_test

import (
	"context"
	"strings"
	"testing"
	"time"
)

// VC4 (docs/spec/build-plan-voice-more.md): stock in people's words, typed
// and said: counts, losses with why, the price, what is low; something new
// asks Do you sell it? with its two taps, never a Yes said for the person.
func TestStockWords(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vc4.test")
	owner := g.owner
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 20, "unit": "bag", "price_kobo": 4500000, "reorder_level": 5}, "Idempotency-Key", "rice")
	say := func(text string) string {
		t.Helper()
		time.Sleep(200 * time.Millisecond)
		return taskiemSays(t, owner, text)
	}
	for _, c := range []struct{ said, want string }{
		{"we counted 18 bags of rice", "20 → 18"},
		{"we have 17 bags of rice left", "→ 17"},
		{"rice is 16 bags now", "→ 16"},
		{"used 3 bags of rice", "3"},
		{"2 bags of rice spoilt", "2"},
		{"how much is rice?", "₦45,000 a bag"},
		{"what's running low?", "reorder level"},
	} {
		if s := say(c.said); !strings.Contains(s, c.want) {
			t.Fatalf("%q: %q", c.said, s)
		}
		say("cancel")
	}
	// Said: a count recorded at once.
	if v := g.say(t, owner, "we counted 15 bags of rice"); v["state"] != "recorded" {
		t.Fatalf("a count said: %v", v)
	}
	if v := g.say(t, owner, "how much is rice"); v["state"] != "answered" || !strings.Contains(v["line"].(string), "₦45,000") {
		t.Fatalf("the price said: %v", v)
	}
	// Something new said: Do you sell it? with its taps; nothing added yet.
	v := g.say(t, owner, "add 10 cartons of milo at 3,000")
	var sells string
	for _, c := range anyList(v["choices"]) {
		if c.(map[string]any)["label"] == "Yes, I sell it" {
			sells = c.(map[string]any)["value"].(string)
		}
	}
	if v["state"] != "unsorted" || sells == "" {
		t.Fatalf("Do you sell it? asked with taps: %v", v)
	}
	var milo int
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM stock_items WHERE lower(name) = 'milo'`).Scan(&milo); err != nil || milo != 0 {
		t.Fatalf("added before the answer: %d %v", milo, err)
	}
	got := owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": sells})
	if got["state"] != "recorded" {
		t.Fatalf("Yes, I sell it: %v", got)
	}
}

// VC4 (VD6): a sale said while no stock is kept is money in, and the offer
// to keep stock is said once.
func TestSaleWithNoStock(t *testing.T) {
	g := newVoiceRig(t, "Bola's Shop", "bola@vc4b.test")
	first := taskiemSays(t, g.owner, "sold 2 bags of rice for 90,000 cash")
	if !strings.Contains(first, "₦90,000") || !strings.Contains(first, "Keep count of your stock too?") {
		t.Fatalf("the first sale: %q", first)
	}
	taskiemSays(t, g.owner, "yes")
	time.Sleep(200 * time.Millisecond)
	second := taskiemSays(t, g.owner, "sold 1 bag of beans for 30,000 cash")
	if !strings.Contains(second, "₦30,000") || strings.Contains(second, "Keep count of your stock too?") {
		t.Fatalf("the second sale: %q", second)
	}
}
