package api_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// A question left unanswered does not take the next request as its answer,
// nor a No meant for that request (chat_let_go.go).
func TestWaitingQuestionLetsRequestsGo(t *testing.T) {
	w := newBillsWorld(t, "Ada Foods")
	owner := w.owner
	stockTables(t, w)
	owner.must(200, "POST", "/v1/stock/setup", nil)
	for _, n := range []string{"Rice 25kg", "Rice 50kg", "Jollof rice"} {
		owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": n, "quantity": 40, "unit": "bag", "price_kobo": 1500000}, "Idempotency-Key", strings.ReplaceAll(n, " ", "-"))
	}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test"}
	const on = "+2348010000941"
	w.bind(t, addMember(t, w.world, owner, "adm", "admin"), on)
	const other = "+2348010000942"
	w.bind(t, addMember(t, w.world, owner, "adm2", "admin"), other)
	from := on
	say := func(text string) string { t.Helper(); return w.waWorld.say(t, from, text) }
	has := func(text, want string) {
		t.Helper()
		if r := say(text); !strings.Contains(r, want) {
			t.Fatalf("%q: %q, want %q", text, r, want)
		}
	}
	items := func() (names string) {
		for _, x := range owner.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
			names += x.(map[string]any)["name"].(string) + ";"
		}
		return names
	}
	const left = "I left what I asked you before. Nothing was done for it."
	ask := func() { t.Helper(); has("add 50 cartons of Indomie at 8,500", "Do you sell it?") }

	// Each a request of its own: the question goes, saying so.
	for _, c := range []struct{ text, want string }{
		{"stock jollof rice", "*Jollof rice*: 40 bags"},
		{"balance", "Your Taskiem wallet holds"},
		{"how much is jollof rice", "Jollof rice"},
		{"sold 2 bags of jollof rice 30k", "Sold 2 bags Jollof rice for ₦30,000"},
	} {
		ask()
		if r := say(c.text); !strings.Contains(r, left) || !strings.Contains(r, c.want) {
			t.Fatalf("%q: %q, want %q", c.text, r, c.want)
		}
	}
	// The sale is what waits now: No is its answer, and Indomie is not
	// counted in.
	say("no")
	if n := items(); strings.Contains(n, "Indomie") {
		t.Fatalf("No to the sale counted Indomie in: %s", n)
	}

	// What does not start a request is still asked about, and answered.
	ask()
	has("hmm", "Do you sell *Indomie*?")
	has("yes", "Indomie")
	if n := items(); !strings.Contains(n, "Indomie") {
		t.Fatalf("yes did not count it in: %s", n)
	}

	// A list: by its number or a name on it; a new request lets it go. From
	// someone else, as one person sends only so many messages a minute.
	from = other
	has("stock rice", "1. ")
	has("rice 50kg", "*Rice 50kg*: 40 bags")
	has("stock rice", "1. ")
	has("no", "Cancelled")
	has("stock rice", "1. ")
	has("balance", "Your Taskiem wallet holds")
	has("invoice Ada 50k for rice", "What is Ada's phone number or email?")
	if r := say("balance"); !strings.Contains(r, left) || !strings.Contains(r, "Your Taskiem wallet holds") {
		t.Fatalf("balance while a phone number is asked: %q", r)
	}
	has("invoice Ada 50k for rice", "What is Ada's phone number or email?")
	has("0803 123 4567", "₦50,000")
	say("no")
}
