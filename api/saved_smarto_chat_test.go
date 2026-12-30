package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// smartoCards says text in the Taskiem chat: the smarto cards it was
// answered with, and what else was said.
func smartoCards(t *testing.T, c *client, text string) ([]map[string]any, string) {
	t.Helper()
	var cards []map[string]any
	said := ""
	for _, x := range c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any) {
		m := x.(map[string]any)
		if m["inbound"] == true {
			continue
		}
		if m["kind"] != "smarto" {
			said += m["text"].(string) + "\n"
			continue
		}
		card := map[string]any{}
		if err := json.Unmarshal([]byte(m["text"].(string)), &card); err != nil {
			t.Fatalf("%q: %v", m["text"], err)
		}
		cards = append(cards, card)
	}
	return cards, said
}

func oneSmarto(t *testing.T, c *client, text string) map[string]any {
	t.Helper()
	cards, said := smartoCards(t, c, text)
	if len(cards) != 1 {
		t.Fatalf("%q: %d cards, said %q", text, len(cards), said)
	}
	return cards[0]
}

// /smarto in the Taskiem chat: made of one detail, added to, seen, listed,
// changed and removed, each a card holding what is so now, masked.
func TestSmartoCommandInTheChat(t *testing.T) {
	w := newWAWorld(t)
	b := w.tenant(t, "Bisi Cleaning Services", "b@smarto.test")
	say := func(text string, want ...string) string {
		t.Helper()
		w.srv.ResetLimiters()
		return saysAll(t, b, text, want...)
	}

	if c := oneSmarto(t, b, "/smarto"); c["view"] != "list" || c["count"] != nil {
		t.Fatalf("none yet: %v", c)
	}
	if c := oneSmarto(t, b, "/smarto new Tunde Bello"); c["view"] != "new" || c["open"] != "new" || c["name"] != "tunde-bello" || c["title"] != "Tunde Bello" {
		t.Fatalf("new: %v", c)
	}

	// Made of one thing known.
	say("/smarto new ade: 08031234567", "@ade")
	cards, said := smartoCards(t, b, "yes")
	if len(cards) != 1 || !strings.Contains(said, "Made the Smarto @ade") {
		t.Fatalf("made: %v %q", cards, said)
	}
	one := cards[0]
	part := one["parts"].([]any)[0].(map[string]any)
	if one["view"] != "one" || one["owner"] != "business" || part["group"] != "phone" || part["name"] != "ade-mtn" || part["main"] != true {
		t.Fatalf("made: %v", one)
	}
	if hint := part["hint"].(string); strings.Contains(hint, "0803123") || !strings.Contains(hint, "4567") {
		t.Fatalf("a phone in full: %q", hint)
	}

	// Added to, in each order the words come.
	for _, x := range []string{"/smarto add ade GTBank 0123455432", "/smarto add ade@oluwaseun.example to ade", "smarto add ade: 12 Allen Avenue, Ikeja"} {
		say(x, "@ade")
		say("yes", "Grouped under @ade")
	}
	one = oneSmarto(t, b, "/smarto ade")
	groups := map[string]bool{}
	for _, p := range one["parts"].([]any) {
		groups[p.(map[string]any)["group"].(string)] = true
	}
	if len(one["parts"].([]any)) != 4 || !groups["account"] || !groups["phone"] || !groups["email"] || !groups["address"] || one["to_change"] != true {
		t.Fatalf("ade: %v", one)
	}
	for _, can := range []string{"pay", "airtime"} {
		if !strings.Contains(strings.Join(strs(one["can"]), " "), can) {
			t.Fatalf("can %v, not %s", one["can"], can)
		}
	}
	// "@ade" alone, "Ade" by title and "show smarto ade" are the same card.
	for _, x := range []string{"@ade", "/smarto Ade", "show smarto ade", "smarto @ade", "/smarto show ade"} {
		if c := oneSmarto(t, b, x); c["id"] != one["id"] || c["open"] != nil {
			t.Fatalf("%q: %v", x, c)
		}
	}
	if c := oneSmarto(t, b, "/smarto edit ade"); c["open"] != "edit" || c["id"] != one["id"] {
		t.Fatalf("edit: %v", c)
	}
	if c := oneSmarto(t, b, "/smarto add ade"); c["open"] != "add" || c["id"] != one["id"] {
		t.Fatalf("add: %v", c)
	}
	// A new one by his name is his, to add to.
	if cs, said := smartoCards(t, b, "/smarto new ade"); len(cs) != 1 || cs[0]["open"] != "add" || !strings.Contains(said, "already have the Smarto @ade") {
		t.Fatalf("new, taken: %v %q", cs, said)
	}

	// One's own beside the business's.
	b.must(201, "POST", "/v1/me/saved/group", map[string]any{"name": "mum", "new": true, "title": "Mum",
		"saved": map[string]any{"kind": "person", "title": "Mum", "details": map[string]any{"phone": "08021112222"}}})
	for _, x := range []string{"/smarto", "/smarto list", "my smartos", "show me all my smartos", "smartos"} {
		c := oneSmarto(t, b, x)
		if c["view"] != "list" || c["count"] != float64(2) {
			t.Fatalf("%q: %v", x, c)
		}
	}
	mum := oneSmarto(t, b, "/smarto mum")
	if mum["owner"] != "mine" || strings.Contains(mum["words"].(string), "08021112222") {
		t.Fatalf("mum: %v", mum)
	}

	// Its name taken: refused, with nothing saved by the way.
	b.must(409, "POST", "/v1/me/saved/group", map[string]any{"name": "mum", "new": true, "title": "Mum",
		"saved": map[string]any{"kind": "person", "title": "Mum", "details": map[string]any{"phone": "08023334444"}}})
	if n := len(b.must(200, "GET", "/v1/me/saved", nil)["saved"].([]any)); n != 2 {
		t.Fatalf("%d of one's own, not 2", n)
	}

	// One saved thing is no Smarto yet; nobody by a name can be made.
	b.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "landlord", "title": "Landlord", "details": map[string]any{"phone": "08035556666"}})
	if c := oneSmarto(t, b, "/smarto landlord"); c["view"] != "add" || c["name"] != "landlord" {
		t.Fatalf("landlord: %v", c)
	}
	say("/smarto nobody", "There is no Smarto called nobody")
	// Not a Smarto's name: read as anything else is.
	if r := say("smarto is really great today"); strings.Contains(r, "There is no Smarto") {
		t.Fatalf("ordinary words: %q", r)
	}

	// Removed after Yes, its parts kept; the card kept before says so.
	say("/smarto delete ade", "Remove the Smarto @ade", "@ade-mtn")
	say("no", "@ade stays")
	say("/smarto remove ade", "Remove the Smarto @ade")
	say("yes", "@ade is removed", "@ade-gtb")
	gone, kept := 0, 0
	for _, x := range b.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		m := x.(map[string]any)
		if m["kind"] != "smarto" {
			continue
		}
		c := map[string]any{}
		_ = json.Unmarshal([]byte(m["text"].(string)), &c)
		switch {
		case c["id"] == one["id"] && c["gone"] == true && c["parts"] == nil:
			gone++
		case c["id"] == one["id"]:
			t.Fatalf("a card of what is gone: %v", c)
		case c["view"] == "list" && c["count"] != float64(1):
			t.Fatalf("a list as it was: %v", c)
		default:
			kept++
		}
	}
	if gone == 0 || kept == 0 {
		t.Fatalf("%d gone, %d kept", gone, kept)
	}
	say("@ade-gtb", "••5432")
}

// Names of two words, a person with several details in one saved thing, and
// what is refused leaving nothing behind.
func TestSmartoCommandNames(t *testing.T) {
	w := newWAWorld(t)
	b := w.tenant(t, "Bisi Cleaning Services", "b@smartonames.test")
	say := func(text string, want ...string) string {
		t.Helper()
		w.srv.ResetLimiters()
		return saysAll(t, b, text, want...)
	}
	groups := func(card map[string]any) map[string]string {
		out := map[string]string{}
		for _, p := range card["parts"].([]any) {
			m := p.(map[string]any)
			out[m["group"].(string)] = m["hint"].(string)
		}
		return out
	}
	say("/smarto new Bola Stores 08021234567", "@bola-stores", "Bola Stores")
	say("yes", "Made the Smarto @bola-stores")
	// To her, not a new @bola, whichever way it is said.
	for _, x := range []string{"/smarto add bola stores GTBank 0123455432", "/smarto add 12 Allen Avenue, Ikeja to Bola Stores"} {
		say(x, "group them under @bola-stores", "Bola Stores")
		say("yes", "Grouped under @bola-stores")
	}
	one := oneSmarto(t, b, "/smarto bola stores")
	if g := groups(one); one["title"] != "Bola Stores" || g["account"] != "GTBank ••5432" || g["phone"] != "••4567" || g["address"] != "12 Allen Avenue, Ikeja" {
		t.Fatalf("bola stores: %v", one)
	}
	// More said than her name: her sheet, and nothing removed.
	for _, x := range []string{"/smarto edit bola stores 08099999999", "/smarto rename bola stores to Bola Foods", "/smarto delete bola stores account"} {
		if c := oneSmarto(t, b, x); c["open"] != "edit" || c["id"] != one["id"] {
			t.Fatalf("%q: %v", x, c)
		}
	}
	// Another who shares her first word is somebody else.
	say("/smarto add bola stores okafor 08021112222", "Save this as @bola-stores-okafor?")
	say("no")
	say("/smarto delete bola stores okafor", "There is no Smarto called bola stores okafor")
	// Nobody by the name said: made by it.
	say("/smarto add GTBank 0123455432 to mama nkechi", "Save this as @mama-nkechi?", "Mama Nkechi")
	say("no")

	// One saved person with a phone, an email and an address: a tile each.
	id := b.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "ngozi-all", "title": "Ngozi",
		"details": map[string]any{"phone": "08035556666", "email": "ngozi@x.example", "address": "4 Broad Street"}})["saved"].(map[string]any)["id"]
	b.must(201, "POST", "/v1/saved", map[string]any{"kind": "smart", "name": "ngozi", "title": "Ngozi", "parts": []any{map[string]any{"id": id}}})
	if g := groups(oneSmarto(t, b, "/smarto ngozi")); g["phone"] != "••6666" || g["email"] != "n•••@x.example" || g["address"] != "4 Broad Street" {
		t.Fatalf("ngozi: %v", g)
	}

	// "to ngozi" is where a thing is added, not whom a new name is for.
	if c := oneSmarto(t, b, "/smarto rename bola stores to ngozi"); c["open"] != "edit" || c["id"] != one["id"] {
		t.Fatalf("rename: %v", c)
	}

	// Five of a kind held: the sixth refused, and not kept under a name of
	// its own.
	count := func() int { return len(b.must(200, "GET", "/v1/saved", nil)["saved"].([]any)) }
	add := map[string]any{"name": "ngozi", "saved": map[string]any{"kind": "person", "title": "Ngozi", "details": map[string]any{"phone": "08035550000"}}}
	for range 4 {
		b.must(201, "POST", "/v1/saved/group", add)
	}
	was := count()
	b.must(400, "POST", "/v1/saved/group", add)
	if n := count(); n != was {
		t.Fatalf("%d saved after a refusal, not %d", n, was)
	}
}

// On WhatsApp, with no cards: the same in words, with what to type next.
func TestSmartoCommandOnWhatsApp(t *testing.T) {
	w := newWAWorld(t)
	c := w.tenant(t, "Bisi Cleaning Services", "b@smartowa.test")
	on := "+2348031230099"
	w.bind(t, c, on)
	say := func(text string, want ...string) string {
		t.Helper()
		got := w.say(t, on, text)
		for _, x := range want {
			if !strings.Contains(got, x) {
				t.Fatalf("%q: %q lacks %q", text, got, x)
			}
		}
		return got
	}
	say("/smarto", "no Smarto yet", "/smarto new tunde: 08031234567")
	say("/smarto new ade", "one thing you know", "/smarto new ade: 08031234567")
	say("/smarto new ade: 08031234567", "@ade")
	say("yes", "Made the Smarto @ade")
	say("/smarto add ade GTBank 0123455432", "@ade")
	say("yes", "Grouped under @ade")
	if got := say("/smarto", "Your Smartos (1)", "Ade (@ade): MTN · GTB", "/smarto ade"); strings.Contains(got, "{") {
		t.Fatalf("a card's JSON on WhatsApp: %q", got)
	}
	say("/smarto ade", "/smarto edit ade")
	say("/smarto edit ade", "make @ade-mtn main", "/smarto delete ade")
	say("/smarto delete ade", "Remove the Smarto @ade")
	say("yes", "@ade is removed")
}

// strs is a JSON list as strings.
func strs(v any) []string {
	var out []string
	xs, _ := v.([]any)
	for _, x := range xs {
		out = append(out, x.(string))
	}
	return out
}
