//go:build e2e

package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func linkNames(v map[string]any) []string {
	var out []string
	links, _ := v["links"].([]any)
	for _, l := range links {
		out = append(out, l.(map[string]any)["name"].(string))
	}
	return out
}

// "Note" and no more asks what to note; the answer is kept as the note,
// never recorded, though it sounds like a sale.
func TestVoiceNoteBare(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vnotebare.test")
	v := g.say(t, g.owner, "Note.")
	if v["state"] != "unsorted" || v["question"] != "What should I note?" {
		t.Fatalf("note alone: %v", v)
	}
	path := "/v1/voice/commands/" + v["id"].(string)
	if v = g.owner.must(200, "POST", path+"/answer", map[string]any{"words": "spent 5,000 on gas"}); v["state"] != "note" || !strings.Contains(v["words"].(string), "gas") {
		t.Fatalf("answered: %v", v)
	}
	w := g.say(t, g.owner, "remember")
	if w["state"] != "unsorted" {
		t.Fatalf("remember alone: %v", w)
	}
	// Just keep it still keeps it.
	if w = g.owner.must(200, "POST", "/v1/voice/commands/"+w["id"].(string)+"/keep", nil); w["state"] != "note" {
		t.Errorf("just kept: %v", w)
	}
}

// Change the words keeps the names joined by hand and finds the others
// again; a customer no longer in the book is taken off as the note has them.
func TestVoiceNoteJoinedByHand(t *testing.T) {
	ctx := context.Background()
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vnotehand.test")
	owner := g.owner
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 40, "unit": "bag", "price_kobo": 250000}, "Idempotency-Key", "rice")
	var key string
	if err := g.w.env.DB.Admin.QueryRow(ctx, `WITH n AS (SELECT gen_random_uuid() AS id)
		INSERT INTO invoice_customers (id, tenant_id, subject_id, customer_id, name, search, created_by)
		SELECT n.id, $1, 'test-subject', 'key:book:' || n.id::text, '{"$pii": "x"}', 'chidi okafor', 'test' FROM n
		RETURNING customer_id`, tenantID(t, owner)).Scan(&key); err != nil {
		t.Fatal(err)
	}
	v := g.say(t, owner, "note the rice is spoiled")
	path := "/v1/voice/commands/" + v["id"].(string)
	if n := linkNames(v); len(n) != 1 || n[0] != "Rice" {
		t.Fatalf("found by its words: %v", v)
	}
	v = owner.must(200, "POST", path+"/links", map[string]any{"kind": "customer", "id": key})
	if n := linkNames(v); len(n) != 2 {
		t.Fatalf("joined: %v", v)
	}
	// Rice is not said any more; Chidi was joined by hand.
	v = owner.must(200, "POST", path+"/text", map[string]any{"words": "note the freezer is bad"})
	if n := linkNames(v); v["state"] != "note" || len(n) != 1 || n[0] != "Chidi Okafor" {
		t.Fatalf("the words changed: %v", v)
	}
	// Gone from the book since: still taken off.
	if _, err := g.w.env.DB.Admin.Exec(ctx, `DELETE FROM invoice_customers WHERE customer_id = $1`, key); err != nil {
		t.Fatal(err)
	}
	owner.must(400, "POST", path+"/links", map[string]any{"kind": "customer", "id": key})
	if v = owner.must(200, "POST", path+"/links", map[string]any{"kind": "customer", "id": key, "remove": true}); len(linkNames(v)) != 0 {
		t.Errorf("taken off: %v", v)
	}
	owner.must(400, "POST", path+"/links", map[string]any{"kind": "customer", "id": uuid.NewString(), "remove": true})
}

// An answer from the notes names who said it when it was not the asker.
func TestVoiceNoteSaidBy(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vnoteby.test")
	sam := g.w.member(t, g.owner, "sam@vnoteby.test", "cashier")
	id := sam.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"]
	if _, err := g.w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET name = 'Sam Eze' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	g.say(t, sam, "note the generator needs oil")
	v := g.say(t, g.owner, "what was noted about the generator?")
	if s := v["line"].(string); !strings.HasPrefix(s, "Sam Eze noted today") {
		t.Errorf("said by somebody else: %q", s)
	}
	if v = g.say(t, sam, "what did I note about the generator?"); !strings.HasPrefix(v["line"].(string), "You noted today") {
		t.Errorf("said by the asker: %v", v["line"])
	}
}

// "Make it into something" starts with these words (web voiceMakeStart,
// phone voiceMakeStart): each is made what it says.
func TestVoiceNoteMade(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vnotemade.test")
	g.staffNamed(t, "sam@vnotemade.test", "Sam Eze", "cashier")
	v := g.say(t, g.owner, "note the freezer man is coming on Friday")
	if v["state"] != "note" {
		t.Fatalf("a note: %v", v)
	}
	owe := func(words string) map[string]any {
		made := g.owner.must(201, "POST", "/v1/voice/commands/"+v["id"].(string)+"/make", map[string]any{"words": words})
		return g.owner.voiceEnded(t, uuid.MustParse(made["id"].(string)))
	}
	// A name not among the customers is asked, never guessed.
	if got := owe("Chidi Okafor owes 5,000"); got["action"] != "owe.add" || !strings.Contains(fmt.Sprint(got["question"]), "Chidi Okafor") {
		t.Errorf("a debt: %v", got)
	}
	for words, want := range map[string]string{
		"Tell Sam Eze to the freezer man is coming on Friday": "the freezer man is coming",
		"Remind me on 5 January: the freezer man is coming":   "the freezer man is coming",
		"Remind me to the freezer man is coming on Friday":    "the freezer man is coming",
	} {
		got := owe(words)
		if got["state"] != "waiting" || !strings.Contains(fmt.Sprint(got["line"]), want) {
			t.Errorf("%s: %v %v", words, got["state"], got["line"])
		}
	}
}
