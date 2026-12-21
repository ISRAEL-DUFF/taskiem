package api_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// Voice V2 (docs/spec/voice.md §27): several things said in one recording,
// each its own; numbers said in words; a question answered with its figure
// and page, or told it is not theirs to see; the names sent with each
// recording, never customers'.
func TestVoiceV2(t *testing.T) {
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	withStock(w.world)
	owner := w.tenant(t, "Ada's Kitchen", "ada@voicev2.test")

	var mu sync.Mutex
	words := map[string]string{}
	var prompts []string
	recording := func(n int, said string) []byte {
		data := voice.TestOgg(2, 120+n)
		mu.Lock()
		words[string(data)] = said
		mu.Unlock()
		return data
	}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		prompts = append(prompts, a.Prompt)
		return voice.Transcript{Text: words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 40, "unit": "bag", "price_kobo": 250000}, "Idempotency-Key", "rice")
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Beans", "quantity": 40, "unit": "bag", "price_kobo": 150000}, "Idempotency-Key", "beans")
	say := func(n int, said string) map[string]any {
		t.Helper()
		id := uuid.New()
		if code, got := owner.voiceSay(t, id, recording(n, said), time.Now()); code != 202 {
			t.Fatalf("%q: %d %v", said, code, got)
		}
		return owner.voiceEnded(t, id)
	}

	// Numbers said in words: read as figures, the words kept as said. A
	// figure said with no "naira" or "k" is the amount when it is the one
	// figure said (VF9); with another figure beside it, it waits.
	v := say(1, "spent four thousand five hundred on diesel")
	if v["state"] != "recorded" || !strings.Contains(v["line"].(string), "4,500") || v["words"] != "spent four thousand five hundred on diesel" {
		t.Fatalf("numbers in words: %v", v)
	}
	if two := say(11, "spent four thousand five hundred on diesel for 3 generators"); two["state"] != "waiting" {
		t.Fatalf("two figures: %v", two)
	}
	// A count is never the amount: "3 generators", "2 customers", ₦3.
	for k, said := range []string{"spent on diesel for 3 generators", "cash in 2 customers", "spent 3 on diesel"} {
		if v := say(12+k, said); v["state"] == "recorded" {
			t.Fatalf("%q recorded: %v", said, v)
		}
	}
	if v["part"].(float64) != 1 || v["parts"].(float64) != 1 || v["part_of"] != nil {
		t.Errorf("one thing: %v", v)
	}

	// The names sent with the recording: the products, never a customer's.
	mu.Lock()
	sent := strings.Join(prompts, "|")
	mu.Unlock()
	if !strings.Contains(sent, "Rice") || !strings.Contains(sent, "Beans") {
		t.Errorf("prompt: %q", sent)
	}
	names := owner.must(200, "GET", "/v1/voice/names", nil)
	if names["products_count"].(float64) < 2 || !strings.Contains(strings.Join(anyStrings(names["products"]), ","), "Rice") {
		t.Errorf("names: %v", names)
	}

	// Several things in one: a sale of two things and money spent, each its
	// own command, in the order said; one recording, counted once.
	first := uuid.New()
	owner.voiceSay(t, first, recording(2, "sold 2 rice and 1 beans 6500 cash, and spent 12k on diesel"), time.Now())
	owner.voiceEnded(t, first)
	var parts []map[string]any
	for range 100 {
		got := owner.must(200, "GET", "/v1/voice/commands?parts_of="+first.String(), nil)["commands"].([]any)
		parts = parts[:0]
		done := 0
		for _, x := range got {
			p := x.(map[string]any)
			parts = append(parts, p)
			if p["state"] != "heard" && p["state"] != "received" {
				done++
			}
		}
		if len(parts) == 2 && done == 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if len(parts) != 2 {
		t.Fatalf("parts: %v", parts)
	}
	// Newest first: the money spent, then the sale.
	spent, sale := parts[0], parts[1]
	if sale["id"] != first.String() || sale["part"].(float64) != 1 || sale["parts"].(float64) != 2 || sale["state"] != "recorded" || sale["made_kind"] != "sale" ||
		!strings.Contains(sale["words"].(string), "beans") {
		t.Fatalf("the sale: %v", sale)
	}
	if spent["part_of"] != first.String() || spent["part"].(float64) != 2 || spent["state"] != "recorded" || !strings.Contains(spent["line"].(string), "12,000") ||
		spent["has_recording"] != true || spent["can_undo"] != true {
		t.Fatalf("the money spent: %v", spent)
	}
	// The part plays the one recording.
	if code, _ := owner.do("GET", "/v1/voice/commands/"+spent["id"].(string)+"/recording", nil); code != 200 {
		t.Errorf("a part's recording: %d", code)
	}
	// Undoing one leaves the other.
	owner.must(200, "POST", "/v1/voice/commands/"+spent["id"].(string)+"/undo", nil)
	if v := owner.voiceEnded(t, first); v["state"] != "recorded" {
		t.Errorf("the sale after undoing the other: %v", v)
	}
	if set := owner.must(200, "GET", "/v1/voice/settings", nil)["month"].(map[string]any); set["commands"].(float64) != 6 { // the two above, and the four before
		t.Errorf("counted once: %v", set)
	}
	// Deleting the recording from a part deletes the one recording.
	owner.must(204, "DELETE", "/v1/voice/commands/"+spent["id"].(string)+"/recording", nil)
	if v := owner.voiceEnded(t, first); v["has_recording"] != false {
		t.Errorf("recording kept after delete: %v", v)
	}

	// One sale's list is one thing, not two.
	one := say(3, "sold 1 rice and 2 beans 5500 cash")
	if one["parts"].(float64) != 1 || one["state"] != "recorded" {
		t.Errorf("a list is one sale: %v", one)
	}

	// A question: answered, its figure and page kept; nothing recorded.
	q := say(4, "how much came in today?")
	ans, _ := q["answer"].(map[string]any)
	if q["state"] != "answered" || ans == nil || ans["see"] != "money" || !strings.HasPrefix(fmt.Sprint(ans["figure"]), "₦") || len(ans["lines"].([]any)) == 0 {
		t.Fatalf("answered: %v", q)
	}

	// Asked by someone who may not see it: told so, never the figure.
	vic := w.member(t, owner, "vic@voicev2.test", "approver")
	vid := uuid.New()
	vic.voiceSay(t, vid, recording(5, "how much came in today?"), time.Now())
	nv := vic.voiceEnded(t, vid)
	if nv["state"] != "answered" || !strings.Contains(nv["line"].(string), "can't see") || strings.Contains(nv["line"].(string), "₦") {
		t.Errorf("not theirs: %v", nv)
	}
	// The names shown: only what the person may see (the team to those who
	// manage it); the owner sees the team.
	if vn := vic.must(200, "GET", "/v1/voice/names", nil); vn["people_count"].(float64) != 0 || len(vn["people"].([]any)) != 0 {
		t.Errorf("names shown to an approver: %v", vn)
	}
	if on := owner.must(200, "GET", "/v1/voice/names", nil); on["people_count"].(float64) < 1 {
		t.Errorf("names shown to the owner: %v", on)
	}

	// The names are read afresh: a product added now is sent with the next
	// recording.
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Ofada", "quantity": 5, "unit": "bag", "price_kobo": 300000}, "Idempotency-Key", "ofada")
	say(6, "spent 2k on water")
	mu.Lock()
	lastPrompt := prompts[len(prompts)-1]
	mu.Unlock()
	if !strings.Contains(lastPrompt, "Ofada") {
		t.Errorf("a new product not in the prompt: %q", lastPrompt)
	}

	// A number said in words is never cut in two at its "and".
	big := uuid.New()
	owner.voiceSay(t, big, recording(7, "spent two hundred and fifty thousand naira on rent and sold 1 rice 2500 cash"), time.Now())
	owner.voiceEnded(t, big)
	bigParts := waitParts(t, owner, big, 2)
	if !strings.Contains(fmt.Sprint(bigParts[1]["line"]), "250,000") {
		t.Errorf("a number cut in two: %v", bigParts)
	}

	// A note deleted that was said with other things: the others stay, the
	// next one first now, counted once; the recording goes with the note.
	month := func() float64 {
		return owner.must(200, "GET", "/v1/voice/settings", nil)["month"].(map[string]any)["commands"].(float64)
	}
	asked := uuid.New()
	owner.voiceSay(t, asked, recording(8, "how much came in today? and spent 3k on diesel"), time.Now())
	owner.voiceEnded(t, asked)
	two := waitParts(t, owner, asked, 2)
	other := two[0]["id"].(string)
	before := month()
	owner.must(200, "POST", "/v1/voice/commands/"+asked.String()+"/keep", nil)
	owner.must(204, "DELETE", "/v1/voice/commands/"+asked.String(), nil)
	left := owner.must(200, "GET", "/v1/voice/commands?ids="+other, nil)["commands"].([]any)
	if len(left) != 1 {
		t.Fatalf("the other thing deleted with the note: %v", left)
	}
	o := left[0].(map[string]any)
	if o["part_of"] != nil || o["state"] != "recorded" || o["has_recording"] != false || o["can_undo"] != true {
		t.Errorf("the other thing after the note went: %v", o)
	}
	if after := month(); after != before {
		t.Errorf("month's count %v, was %v", after, before)
	}

	// A business without stock: a question about stock is not someone
	// else's to see.
	other2 := w.tenant(t, "Bola's Salon", "bola@voicev2.test")
	other2.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": false}})
	sid := uuid.New()
	other2.voiceSay(t, sid, recording(9, "how many rice do we have?"), time.Now())
	if v := other2.voiceEnded(t, sid); strings.Contains(fmt.Sprint(v["line"]), "can't see") {
		t.Errorf("an area that is off, told it is someone else's: %v", v)
	}
}

// waitParts are the things said in one recording, once each is read,
// newest first.
func waitParts(t *testing.T, c *client, first uuid.UUID, n int) []map[string]any {
	t.Helper()
	var parts []map[string]any
	for range 100 {
		got := c.must(200, "GET", "/v1/voice/commands?parts_of="+first.String(), nil)["commands"].([]any)
		parts = parts[:0]
		done := 0
		for _, x := range got {
			p := x.(map[string]any)
			parts = append(parts, p)
			if p["state"] != "heard" && p["state"] != "received" {
				done++
			}
		}
		if len(parts) == n && done == n {
			return parts
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("parts of %s: %v", first, parts)
	return nil
}

// Voice V3 (D11): staff. Those who check the records see everyone's
// commands and play them, but sort only their own; those who manage the
// business sort anyone's; undoing a record needs the right to make it.
func TestVoiceStaff(t *testing.T) {
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	withStock(w.world)
	owner := w.tenant(t, "Ada's Kitchen", "ada@voicev3.test")
	var mu sync.Mutex
	words := map[string]string{}
	recording := func(n int, said string) []byte {
		data := voice.TestOgg(2, 150+n)
		mu.Lock()
		words[string(data)] = said
		mu.Unlock()
		return data
	}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		return voice.Transcript{Text: words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 40, "unit": "bag", "price_kobo": 250000}, "Idempotency-Key", "rice")
	say := func(who *client, n int, said string) string {
		t.Helper()
		id := uuid.New()
		if code, got := who.voiceSay(t, id, recording(n, said), time.Now()); code != 202 {
			t.Fatalf("%q: %d %v", said, code, got)
		}
		who.voiceEnded(t, id)
		return id.String()
	}
	spent := say(owner, 1, "spent 12k on diesel")
	waiting := say(owner, 2, "spent four thousand five hundred on diesel for 3 generators")

	aud := w.member(t, owner, "aud@voicev3.test", "auditor")
	got := aud.voiceEnded(t, uuid.MustParse(spent))
	if got["can_sort"] != false || got["can_undo"] != false {
		t.Fatalf("an auditor's view: %v", got)
	}
	if code, _ := aud.do("GET", "/v1/voice/commands/"+spent+"/recording", nil); code != 200 {
		t.Errorf("an auditor plays it: %d", code)
	}
	aud.must(403, "POST", "/v1/voice/commands/"+spent+"/undo", nil)
	aud.must(403, "POST", "/v1/voice/commands/"+waiting+"/nothing", nil)
	note := say(owner, 5, "note Ada said she will pay on Friday")
	aud.must(403, "POST", "/v1/voice/commands/"+note+"/make", map[string]any{"words": "Ada owes 5k"})
	aud.must(404, "DELETE", "/v1/voice/commands/"+note, nil)
	if mine := owner.voiceEnded(t, uuid.MustParse(spent)); mine["can_sort"] != true || mine["can_undo"] != true {
		t.Errorf("the owner's view: %v", mine)
	}

	// A cashier records a sale and may undo it, but not money spent.
	cash := w.member(t, owner, "cash@voicev3.test", "cashier")
	sold := say(cash, 3, "sold 1 rice 2500 cash")
	cs := cash.voiceEnded(t, uuid.MustParse(sold))
	if cs["state"] != "recorded" || cs["can_sort"] != true || cs["can_undo"] != true {
		t.Fatalf("a cashier's sale: %v", cs)
	}
	money := say(cash, 4, "spent 3k on water")
	if cm := cash.voiceEnded(t, uuid.MustParse(money)); cm["state"] == "recorded" && cm["can_undo"] == true {
		t.Errorf("a cashier may undo money: %v", cm)
	}

	// Who manages the business sorts anyone's.
	adm := w.member(t, owner, "adm@voicev3.test", "admin")
	if v := adm.voiceEnded(t, uuid.MustParse(sold)); v["can_sort"] != true || v["can_undo"] != true {
		t.Errorf("an admin's view: %v", v)
	}
	adm.must(200, "POST", "/v1/voice/commands/"+sold+"/undo", nil)
	adm.must(200, "POST", "/v1/voice/commands/"+waiting+"/nothing", nil)
}
