package api_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// voiceRig is a business with voice on, whose recordings say what the
// test makes them say; heard counts what was put in words.
type voiceRig struct {
	w     *waTablesWorld
	owner *client
	mu    sync.Mutex
	words map[string]string
	heard atomic.Int32
	pad   int
}

func newVoiceRig(t *testing.T, name, email string) *voiceRig {
	t.Helper()
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	withStock(w.world)
	g := &voiceRig{w: w, words: map[string]string{}, pad: 300}
	g.owner = w.tenant(t, name, email)
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		g.heard.Add(1)
		g.mu.Lock()
		defer g.mu.Unlock()
		return voice.Transcript{Text: g.words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	return g
}

// rec is a new recording that says said.
func (g *voiceRig) rec(said string) []byte {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.pad++
	data := voice.TestOgg(2, g.pad)
	g.words[string(data)] = said
	return data
}

// say sends said as who, and waits until it is read.
func (g *voiceRig) say(t *testing.T, who *client, said string) map[string]any {
	t.Helper()
	id := uuid.New()
	if code, got := who.voiceSay(t, id, g.rec(said), time.Now()); code != 202 {
		t.Fatalf("%q: %d %v", said, code, got)
	}
	return who.voiceEnded(t, id)
}

// voiceForm posts a recording with its fields, as the app's form.
func (c *client) voiceForm(t *testing.T, path string, data []byte, fields map[string]string) (int, map[string]any) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("file", "voice")
	_, _ = fw.Write(data)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	_ = mw.Close()
	return c.rawPost(t, path, mw.FormDataContentType(), b.Bytes())
}

func (g *voiceRig) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

// Upload (A1, A3, A2; B18, B20, B27): the business it was said in, the
// length measured from the file whatever its container, refusals for good
// with their codes, an id another's stored nothing, the allowance's
// recordings kept over it capped for the day.
func TestVoiceReviewUpload(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vreview1.test")
	owner := g.owner
	tenant := tenantID(t, owner)
	commands := func() int { return g.count(t, `SELECT count(*) FROM voice_commands`) }

	// Said in another business: 409 other_business, nothing kept.
	n := commands()
	code, got := owner.voiceForm(t, "/v1/voice/commands", g.rec("spent 1k on soap"), map[string]string{"id": uuid.NewString(), "tenant_id": uuid.NewString()})
	if code != 409 || got["code"] != "other_business" || commands() != n {
		t.Fatalf("another business: %d %v", code, got)
	}
	// Its own business: taken.
	code, got = owner.voiceForm(t, "/v1/voice/commands", g.rec("note the gas man comes on Friday"), map[string]string{"id": uuid.NewString(), "tenant_id": tenant.String()})
	if code != 202 {
		t.Fatalf("its own business: %d %v", code, got)
	}

	// WebM, as a browser records it: measured from its blocks; the hint
	// counts only when more.
	webm := voice.TestWebM(10, 0)
	g.mu.Lock()
	g.words[string(webm)] = "note the shop opens late tomorrow"
	g.mu.Unlock()
	id := uuid.New()
	code, got = owner.voiceForm(t, "/v1/voice/commands", webm, map[string]string{"id": id.String(), "seconds": "1", "channel": "web"})
	if code != 202 || got["seconds"].(float64) != 10 {
		t.Fatalf("webm: %d %v", code, got)
	}
	webm2 := voice.TestWebM(10, 1)
	code, got = owner.voiceForm(t, "/v1/voice/commands", webm2, map[string]string{"id": uuid.NewString(), "seconds": "30"})
	if code != 202 || got["seconds"].(float64) != 30 {
		t.Fatalf("a longer hint: %d %v", code, got)
	}
	// Over a minute, whatever the hint says: 400 too_long.
	code, got = owner.voiceForm(t, "/v1/voice/commands", voice.TestWebM(75, 0), map[string]string{"id": uuid.NewString(), "seconds": "5"})
	if code != 400 || got["code"] != "too_long" || !strings.Contains(toJSON(got), "Nothing was recorded") {
		t.Fatalf("too long: %d %v", code, got)
	}
	// Its length unreadable (a WebM with no blocks): 400 length_unknown.
	head := voice.TestWebM(5, 0)
	if i := bytes.Index(head, []byte{0x1F, 0x43, 0xB6, 0x75}); i > 0 {
		head = head[:i]
	}
	code, got = owner.voiceForm(t, "/v1/voice/commands", head, map[string]string{"id": uuid.NewString(), "seconds": "5"})
	if code != 400 || got["code"] != "length_unknown" {
		t.Fatalf("length unknown: %d %v", code, got)
	}
	// Over 2 MB: 413.
	code, got = owner.voiceForm(t, "/v1/voice/commands", append(voice.TestOgg(2, 1), make([]byte, 2<<20)...), map[string]string{"id": uuid.NewString()})
	if code != 413 || got["code"] != "too_large" {
		t.Fatalf("too big: %d %v", code, got)
	}

	// The same id from another business: 409 id_taken, nothing stored, its
	// recording not kept.
	other := g.w.tenant(t, "Bola Builders", "bola@vreview1.test")
	n = commands()
	files := g.count(t, `SELECT count(*) FROM voice_commands WHERE audio_path IS NOT NULL`)
	code, got = other.voiceSay(t, id, g.rec("spent 5k on cement"), time.Now())
	if code != 409 || got["code"] != "id_taken" || commands() != n || g.count(t, `SELECT count(*) FROM voice_commands WHERE audio_path IS NOT NULL`) != files {
		t.Fatalf("another's id: %d %v", code, got)
	}
	if v := owner.voiceEnded(t, id); v["state"] != "note" {
		t.Fatalf("the first one after: %v", v)
	}

	// Over the day (300 today), kept unread; 200 kept so for the business
	// in a day, then 429 voice_limit. Those kept over count for nothing in
	// the month's figures.
	ctx := context.Background()
	user := userID(t, owner)
	before := owner.must(200, "GET", "/v1/voice/settings", nil)["month"].(map[string]any)["seconds"].(float64)
	if _, err := g.w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_where, said_at, seconds, bytes, state, over)
		SELECT gen_random_uuid(), $1, $2, 'app', 'today', now(), 0, 10, 'nothing', false FROM generate_series(1, 300)`, tenant, user); err != nil {
		t.Fatal(err)
	}
	code, got = owner.voiceSay(t, uuid.New(), g.rec("spent 1k on soap"), time.Now())
	if code != 202 || got["state"] != "unsorted" || !strings.Contains(got["reason"].(string), "today") {
		t.Fatalf("over the day: %d %v", code, got)
	}
	if _, err := g.w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_where, said_at, seconds, bytes, state, over)
		SELECT gen_random_uuid(), $1, $2, 'app', 'today', now(), 50, 10, 'unsorted', true FROM generate_series(1, 199)`, tenant, user); err != nil {
		t.Fatal(err)
	}
	if code, got = owner.voiceSay(t, uuid.New(), g.rec("spent 2k on soap"), time.Now()); code != 429 || got["code"] != "voice_limit" {
		t.Fatalf("over the cap: %d %v", code, got)
	}
	after := owner.must(200, "GET", "/v1/voice/settings", nil)["month"].(map[string]any)["seconds"].(float64)
	if after != before {
		t.Errorf("the month's seconds count those kept over the allowance: %v → %v", before, after)
	}
}

// Sorting (B2, B5, B6, B7, B8, B9, B12, B14, B16, B19, B22): answers and
// sorting as who said it, checked before anything is heard, counted in the
// allowance; Send once; what a held one made let go when changed.
func TestVoiceReviewSorting(t *testing.T) {
	ctx := context.Background()
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vreview2.test")
	owner := g.owner
	w := g.w
	tenant := tenantID(t, owner)

	// B14: amounts said in words are kept when the rest is answered.
	half := g.say(t, owner, "spent twelve k on")
	if half["state"] != "unsorted" && half["state"] != "waiting" {
		t.Fatalf("half said: %v", half)
	}
	done := owner.must(200, "POST", "/v1/voice/commands/"+half["id"].(string)+"/answer", map[string]any{"words": "diesel"})
	if done["state"] != "recorded" || !strings.Contains(done["line"].(string), "12,000") {
		t.Fatalf("answered: %v", done)
	}
	// B6: what it came to is sealed, as its words are.
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE id = $1 AND said IS NOT NULL AND coalesce(line, '') = '' AND said::text NOT LIKE '%diesel%'`, uuid.MustParse(done["id"].(string))); n != 1 {
		t.Errorf("line in clear")
	}

	// B2: one who may not sort it is refused before anything is heard.
	gas := g.say(t, owner, "spent on gas")
	aud := w.member(t, owner, "aud@vreview2.test", "auditor")
	heard := g.heard.Load()
	if code, _ := aud.voiceForm(t, "/v1/voice/commands/"+gas["id"].(string)+"/answer", g.rec("3,000 naira"), nil); code != 403 || g.heard.Load() != heard {
		t.Fatalf("an auditor's answer by voice: %d, heard %d → %d", code, heard, g.heard.Load())
	}
	// B8, B22: the auditor sees it, but neither marks it seen nor counts it
	// to sort.
	if got := aud.must(200, "GET", "/v1/voice/commands?tab=to_sort", nil); got["to_sort"].(float64) != 0 || len(got["commands"].([]any)) == 0 {
		t.Errorf("an auditor's to sort: %v", got)
	}
	aud.must(403, "POST", "/v1/voice/commands/"+gas["id"].(string)+"/seen", nil)
	// B5: no customers' names offered to one who may not see the book.
	cash := w.member(t, owner, "cash@vreview2.test", "cashier")
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "adaeze", "title": "Adaeze Obi", "kind": "person", "details": map[string]any{"email": "ada@obi.ng"}})

	// An answer by voice is counted in the allowance (voice_answers_heard).
	if code, got := owner.voiceForm(t, "/v1/voice/commands/"+gas["id"].(string)+"/answer", g.rec("3,000 naira"), map[string]string{"seconds": "4"}); code != 200 || got["state"] != "recorded" {
		t.Fatalf("answered by voice: %d %v", code, got)
	}
	if n := g.count(t, `SELECT coalesce(sum(seconds), 0) FROM voice_answers_heard WHERE tenant_id = $1`, tenant); n != 4 {
		t.Errorf("the answer's seconds: %d", n)
	}
	// Over the day: the day's words, nothing heard.
	soap := g.say(t, owner, "spent on soap")
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_answers_heard (tenant_id, user_id, seconds) VALUES ($1, $2, 600), ($1, $2, 600), ($1, $2, 600), ($1, $2, 600), ($1, $2, 600), ($1, $2, 600)`,
		tenant, userID(t, owner)); err != nil {
		t.Fatal(err)
	}
	heard = g.heard.Load()
	code, got := owner.voiceForm(t, "/v1/voice/commands/"+soap["id"].(string)+"/answer", g.rec("2,000"), nil)
	if code != 409 || !strings.Contains(got["error"].(string), "today") || g.heard.Load() != heard {
		t.Fatalf("over the day: %d %v", code, got)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM voice_answers_heard WHERE seconds = 600`); err != nil {
		t.Fatal(err)
	}
	// Answers by voice are limited a minute for one person: 429.
	last := 0
	for range 12 {
		last, _ = owner.voiceForm(t, "/v1/voice/commands/"+soap["id"].(string)+"/answer", g.rec("2,000"), nil)
	}
	if last != 429 {
		t.Errorf("many answers by voice at once: %d", last)
	}

	// B7: who manages the business answers another's: read as who said
	// it, the manager kept as who sorted it. Once who said it is gone, 409.
	staff := w.member(t, owner, "staff@vreview2.test", "operator")
	theirs := g.say(t, staff, "spent on water")
	got = owner.must(200, "POST", "/v1/voice/commands/"+theirs["id"].(string)+"/answer", map[string]any{"words": "2k"})
	if got["by"].(map[string]any)["id"] != userID(t, staff).String() {
		t.Fatalf("read as the manager: %v", got)
	}
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE id = $1 AND sorted_by = $2 AND user_id = $3`, uuid.MustParse(theirs["id"].(string)), userID(t, owner), userID(t, staff)); n != 1 {
		t.Errorf("sorted_by")
	}
	gone := g.say(t, staff, "spent on bread")
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`, tenant, userID(t, staff)); err != nil {
		t.Fatal(err)
	}
	if code, got := owner.do("POST", "/v1/voice/commands/"+gone["id"].(string)+"/answer", map[string]any{"words": "1k"}); code != 409 || !strings.Contains(got["error"].(string), "no longer in the business") {
		t.Errorf("who said it gone: %d %v", code, got)
	}
	_ = cash

	// B19: Just keep it, claimed as any sorting: a note.
	keep := g.say(t, owner, "spent on rice")
	if got := owner.must(200, "POST", "/v1/voice/commands/"+keep["id"].(string)+"/keep", nil); got["state"] != "note" {
		t.Errorf("kept: %v", got)
	}
	owner.must(409, "POST", "/v1/voice/commands/"+keep["id"].(string)+"/keep", nil)

	// B9, B12: an invoice held; changing its words voids what was made;
	// two Sends at once send it once.
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "acme", "title": "Acme Ltd", "kind": "person", "details": map[string]any{"email": "pay@acme.ng"}})
	// A field left out stays as it is (A4): only the big figure changes.
	if set := owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"big_figure_kobo": 100_000_000}); set["on"] != true || set["keep_days"].(float64) != 90 {
		t.Fatalf("a partial change: %v", set)
	}
	invoices := func(status string) int {
		return g.count(t, `SELECT count(*) FROM customer_invoices WHERE tenant_id = $1 AND coalesce(CASE WHEN voided_at IS NOT NULL THEN 'void' END, status) = $2`, tenant, status)
	}
	held := g.say(t, owner, "invoice @acme 25k for the October job")
	if held["state"] != "held" || held["made_kind"] != "invoice" {
		t.Fatalf("held: %v", held)
	}
	voided := invoices("void")
	again := owner.must(200, "POST", "/v1/voice/commands/"+held["id"].(string)+"/text", map[string]any{"words": "invoice @acme 26k for the October job"})
	if invoices("void") != voided+1 || again["state"] != "held" {
		t.Fatalf("changed: %d void, %v", invoices("void"), again)
	}
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = owner.do("POST", "/v1/voice/commands/"+held["id"].(string)+"/send", nil)
		}()
	}
	wg.Wait()
	if (codes[0] == 200) == (codes[1] == 200) || codes[0]+codes[1] != 200+409 {
		t.Errorf("two Sends: %v", codes)
	}
	if n := g.count(t, `SELECT count(*) FROM audit_log WHERE action = 'voice.send' AND target = $1`, held["id"].(string)); n != 1 {
		t.Errorf("sent %d times", n)
	}
	// Nothing to do on a held one voids what it made.
	other := g.say(t, owner, "invoice @acme 7k for the November job")
	voided = invoices("void")
	owner.must(200, "POST", "/v1/voice/commands/"+other["id"].(string)+"/nothing", nil)
	if invoices("void") != voided+1 {
		t.Errorf("nothing to do left the invoice")
	}

	// B16: sales by voice today, not those undone.
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Bread", "quantity": 40, "unit": "piece", "price_kobo": 150000}, "Idempotency-Key", "bread")
	sale := g.say(t, owner, "sold 2 bread 3000 cash")
	if got := owner.must(200, "GET", "/v1/voice/commands", nil); got["sales_by_voice_today"].(float64) != 1 {
		t.Fatalf("sales today: %v", got["sales_by_voice_today"])
	}
	owner.must(200, "POST", "/v1/voice/commands/"+sale["id"].(string)+"/undo", nil)
	if got := owner.must(200, "GET", "/v1/voice/commands", nil); got["sales_by_voice_today"].(float64) != 0 {
		t.Errorf("an undone sale counted today: %v", got["sales_by_voice_today"])
	}
	// B10: a cash sale whose takings were corrected since can't be undone.
	sale2 := g.say(t, owner, "sold 1 bread 1500 cash")
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_entries SELECT (jsonb_populate_record(NULL::money_entries,
		to_jsonb(e) || jsonb_build_object('id', gen_random_uuid(), 'corrects', e.id, 'reference', e.reference || ':fix', 'entry_key', gen_random_uuid()::text))).*
		FROM money_entries e WHERE e.id = (SELECT entry_id FROM stock_sales WHERE id = $1)`, uuid.MustParse(sale2["made_id"].(string))); err != nil {
		t.Fatal(err)
	}
	if v := owner.voiceEnded(t, uuid.MustParse(sale2["id"].(string))); v["can_undo"] != false {
		t.Errorf("a sale whose takings changed: %v", v)
	}
}

// Recordings of several things (B4, B17, B23, B24) and notes (B26, B28):
// heard only alone, kept while any of them waits, all that was said on
// each, numbered again when one goes; notes found past the newest, and
// joined by hand.
func TestVoiceReviewParts(t *testing.T) {
	ctx := context.Background()
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vreview3.test")
	owner, w := g.owner, g.w
	tenant := tenantID(t, owner)
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 40, "unit": "bag", "price_kobo": 250000}, "Idempotency-Key", "rice")

	said := "spent 3k on water, and spent 1k on soap, and spent 2,500,000 on a new oven"
	first := uuid.New()
	owner.voiceSay(t, first, g.rec(said), time.Now())
	owner.voiceEnded(t, first)
	var parts []map[string]any
	for range 200 {
		parts = parts[:0]
		ready := 0
		for _, x := range owner.must(200, "GET", "/v1/voice/commands?parts_of="+first.String(), nil)["commands"].([]any) {
			p := x.(map[string]any)
			parts = append(parts, p)
			if p["state"] != "heard" && p["state"] != "received" {
				ready++
			}
		}
		if len(parts) == 3 && ready == 3 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if len(parts) != 3 {
		t.Fatalf("parts: %v", parts)
	}
	byPart := map[float64]map[string]any{}
	for _, p := range parts {
		byPart[p["part"].(float64)] = p
		// B23: all that was said, on each.
		if p["all_words"] != said {
			t.Errorf("all words on part %v: %v", p["part"], p["all_words"])
		}
	}
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE all_words::text LIKE '%oven%'`); n != 0 {
		t.Errorf("all words in clear")
	}
	// B4: a viewer hears nothing of a recording of several things.
	viewer := w.member(t, owner, "vee@vreview3.test", "viewer")
	if code, _ := viewer.do("GET", "/v1/voice/commands/"+byPart[1]["id"].(string)+"/recording", nil); code != 404 {
		t.Errorf("a viewer plays several things: %d", code)
	}
	if got := viewer.must(200, "GET", "/v1/voice/commands?ids="+byPart[1]["id"].(string), nil)["commands"].([]any); len(got) != 0 {
		t.Errorf("a viewer sees several things: %v", got)
	}

	// B17: the recording is kept while the oven waits, though its time is
	// up; once all are sorted, it goes.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET audio_until = now() - interval '1 day' WHERE id = $1`, first); err != nil {
		t.Fatal(err)
	}
	due := func() int {
		return g.count(t, `SELECT count(*) FROM taskiem_voice_recordings_due() WHERE id = $1`, first)
	}
	if due() != 0 {
		t.Fatalf("swept while a part waits")
	}
	// B24: the second deleted (kept as a note, as if Just keep it), the
	// rest numbered 1 to 2.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET state = 'note', made_kind = NULL, made_id = NULL WHERE id = $1`, uuid.MustParse(byPart[2]["id"].(string))); err != nil {
		t.Fatal(err)
	}
	owner.must(204, "DELETE", "/v1/voice/commands/"+byPart[2]["id"].(string), nil)
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE (id = $1 OR part_of = $1) AND parts = 2 AND part IN (1, 2)`, first); n != 2 {
		t.Errorf("numbered again: %d", n)
	}
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE part_of = $1 AND part = 2`, first); n != 1 {
		t.Errorf("the oven is 2 of 2: %d", n)
	}
	// One part sorted keeps the recording its time from then.
	owner.must(200, "POST", "/v1/voice/commands/"+byPart[3]["id"].(string)+"/nothing", nil)
	if due() != 0 {
		t.Errorf("swept as soon as the last was sorted")
	}

	// B28: a note joined by hand to a product, and to a customer by their
	// conversation's id or by the book's; unjoined; kept-with-nothing
	// becomes a note once joined.
	note := g.say(t, owner, "note the gas man was rude")
	nid := note["id"].(string)
	var rice string
	for _, it := range owner.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
		if m := it.(map[string]any); m["name"] == "Rice" {
			rice = m["id"].(string)
		}
	}
	got := owner.must(200, "POST", "/v1/voice/commands/"+nid+"/links", map[string]any{"kind": "product", "id": rice})
	if l := got["links"].([]any); len(l) != 1 || l[0].(map[string]any)["name"] != "Rice" {
		t.Fatalf("joined to rice: %v", got)
	}
	got = owner.must(200, "POST", "/v1/voice/commands/"+nid+"/links", map[string]any{"kind": "product", "id": rice, "remove": true})
	if got["links"] != nil && len(got["links"].([]any)) != 0 {
		t.Fatalf("unjoined: %v", got)
	}
	// A customer in the book, by its id.
	var bookID uuid.UUID
	var key string
	if err := w.env.DB.Admin.QueryRow(ctx, `WITH n AS (SELECT gen_random_uuid() AS id)
		INSERT INTO invoice_customers (id, tenant_id, subject_id, customer_id, name, search, created_by)
		SELECT n.id, $1, 'test-subject', 'key:book:' || n.id::text, '{"$pii": "x"}', 'chidi okafor', 'test' FROM n
		RETURNING id, customer_id`, tenant).Scan(&bookID, &key); err != nil {
		t.Fatal(err)
	}
	got = owner.must(200, "POST", "/v1/voice/commands/"+nid+"/links", map[string]any{"kind": "customer", "id": bookID.String()})
	if l := got["links"].([]any); len(l) != 1 || l[0].(map[string]any)["id"] != key || l[0].(map[string]any)["name"] != "Chidi Okafor" {
		t.Fatalf("joined to a customer in the book: %v", got)
	}
	if about := owner.must(200, "GET", "/v1/voice/commands?tab=notes&about=customer:"+key, nil)["commands"].([]any); len(about) != 1 {
		t.Errorf("on the customer's page: %v", about)
	}
	// A customer by their conversation, joined by its key.
	var conv uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM customer_conversations WHERE tenant_id = $1 LIMIT 1`, tenant).Scan(&conv); err == nil {
		got = owner.must(200, "POST", "/v1/voice/commands/"+nid+"/links", map[string]any{"kind": "customer", "id": conv.String()})
		if len(got["links"].([]any)) != 2 {
			t.Errorf("joined by a conversation: %v", got)
		}
	} else {
		owner.must(400, "POST", "/v1/voice/commands/"+nid+"/links", map[string]any{"kind": "customer", "id": uuid.NewString()})
	}
	// Who may only check the records may not join; the viewer sees no book.
	aud := w.member(t, owner, "aud@vreview3.test", "auditor")
	aud.must(403, "POST", "/v1/voice/commands/"+nid+"/links", map[string]any{"kind": "product", "id": rice})
	nothing := g.say(t, owner, "hmm")
	if nothing["state"] == "nothing" {
		if got := owner.must(200, "POST", "/v1/voice/commands/"+nothing["id"].(string)+"/links", map[string]any{"kind": "product", "id": rice}); got["state"] != "note" {
			t.Errorf("nothing joined: %v", got)
		}
	}

	// B26: notes found past the newest 500.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_where, said_at, seconds, bytes, state)
		SELECT gen_random_uuid(), $1, $2, 'app', 'today', now() - interval '1 minute', 0, 10, 'note' FROM generate_series(1, 520)`, tenant, userID(t, owner)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET said_at = now() - interval '1 day' WHERE id = $1`, uuid.MustParse(nid)); err != nil {
		t.Fatal(err)
	}
	if found := owner.must(200, "GET", "/v1/voice/commands?tab=notes&q=rude", nil)["commands"].([]any); len(found) != 1 {
		t.Errorf("an older note searched: %d", len(found))
	}
}

// A note joined to a customer by their conversation's id, as the chat's
// tags give it (B28): joined by the key the customer's page uses.
func TestVoiceReviewLinkConversation(t *testing.T) {
	w := newDoorShopWorld(t)
	owner := w.owner
	words := map[string]string{}
	var mu sync.Mutex
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		return voice.Transcript{Text: words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	tolu, _ := w.personIn(t, "+2348031120071")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	tolu.must(201, "POST", "/v1/me/chats/"+chat+"/messages", map[string]any{"text": "Hello"})
	var conv string
	for _, x := range owner.must(200, "GET", "/v1/chat-refs?kind=customer", nil)["refs"].([]any) {
		if r := x.(map[string]any); r["kind"] == "customer" {
			conv = r["id"].(string)
		}
	}
	if conv == "" {
		t.Fatal("no customer in the chat's tags")
	}
	data := voice.TestOgg(2, 77)
	mu.Lock()
	words[string(data)] = "note Tolu wants the jollof less spicy"
	mu.Unlock()
	id := uuid.New()
	owner.voiceSay(t, id, data, time.Now())
	if v := owner.voiceEnded(t, id); v["state"] != "note" {
		t.Fatalf("the note: %v", v)
	}
	got := owner.must(200, "POST", "/v1/voice/commands/"+id.String()+"/links", map[string]any{"kind": "customer", "id": conv})
	customers := func(v map[string]any) []map[string]any {
		var out []map[string]any
		links, _ := v["links"].([]any)
		for _, l := range links {
			if m := l.(map[string]any); m["kind"] == "customer" {
				out = append(out, m)
			}
		}
		return out
	}
	links := customers(got)
	if len(links) != 1 || links[0]["name"] != "Tolu Ade" {
		t.Fatalf("joined by the conversation: %v", got)
	}
	key := links[0]["id"].(string)
	var subject string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT subject_id FROM customer_conversations WHERE id = $1`, uuid.MustParse(conv)).Scan(&subject); err != nil || key != subject {
		t.Fatalf("joined by %q, the conversation's key %q (%v)", key, subject, err)
	}
	if about := owner.must(200, "GET", "/v1/voice/commands?tab=notes&about=customer:"+key, nil)["commands"].([]any); len(about) != 1 {
		t.Errorf("about the customer: %v", about)
	}
	// Unjoined by the same id.
	if got := owner.must(200, "POST", "/v1/voice/commands/"+id.String()+"/links", map[string]any{"kind": "customer", "id": conv, "remove": true}); len(customers(got)) != 0 {
		t.Errorf("unjoined: %v", got)
	}
}

// WhatsApp (B1, B3, B11, B25): a voice note on a business's own app is
// read with the rights capped as typed words there are; a forwarded one
// is never recorded at once; an answer's button pins its choice; what it
// came to is said by an alert outside the 24 hours, else in the bell.
func TestVoiceReviewWhatsApp(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	withStock(w.world)
	var mu sync.Mutex
	words := map[string]string{}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		return voice.Transcript{Text: words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	n := 0
	media := func(said string) string {
		mu.Lock()
		defer mu.Unlock()
		n++
		data := voice.TestOgg(2, 500+n)
		words[string(data)] = said
		id := "m-review-" + uuid.NewString()
		w.graph.AddMedia(id, "audio/ogg; codecs=opus", data, 0)
		return id
	}
	latest := func(num string) (uuid.UUID, string, bool, bool) {
		t.Helper()
		var id uuid.UUID
		var st string
		var own, fwd bool
		for range 200 {
			err := w.env.DB.Admin.QueryRow(ctx, `SELECT id, state, own_app, forwarded FROM voice_commands WHERE chat_addr = $1 ORDER BY received_at DESC LIMIT 1`, num).Scan(&id, &st, &own, &fwd)
			if err == nil && st != "received" && st != "heard" {
				return id, st, own, fwd
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("%s: not read", num)
		return id, st, own, fwd
	}
	next := func(num string, before int) whatsapptest.Sent {
		t.Helper()
		for range 200 {
			if got := w.graph.Sent(num); len(got) > before {
				return got[before]
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("%s: nothing said back", num)
		return whatsapptest.Sent{}
	}

	// B1: on the business's own app, an invitation said is not done, even
	// with Send tapped there or in the app.
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	alpha := w.tenant(t, "Alpha", "owner@vreview-wa.test")
	const ownerNum, attacker = "+2348011120001", "+2348099920009"
	w.bind(t, alpha, ownerNum)
	alpha.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	alpha.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "app_secret": secA, "verify_token": vtA})
	before := len(w.graph.Sent(ownerNum))
	w.sendTo(t, "/channels/whatsapp/n/"+pnA, pnA, secA, ownerNum, whatsapptest.Audio(media("invite "+attacker+" as admin"), "audio/ogg; codecs=opus", true))
	id, st, own, _ := latest(ownerNum)
	if !own {
		t.Fatalf("own app not kept: %s", st)
	}
	got := next(ownerNum, before)
	for _, b := range got.Buttons {
		if strings.HasPrefix(b.ID, "vc:s:") {
			w.sendTo(t, "/channels/whatsapp/n/"+pnA, pnA, secA, ownerNum, whatsapptest.ButtonReply(b.ID, b.Title))
		}
	}
	alpha.do("POST", "/v1/voice/commands/"+id.String()+"/send", nil)
	var invites int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM chat_invites WHERE address = $1`, attacker).Scan(&invites); err != nil || invites != 0 {
		t.Fatalf("invited from the own app by voice: %d %v (%s, %+v)", invites, err, st, got)
	}

	// The shared number, from here on.
	owner := w.tenant(t, "Ada's Kitchen", "ada@vreview-wa.test")
	const num = "+2348010000177"
	w.bind(t, owner, num)
	owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})

	// B3: forwarded, money spent is not recorded at once.
	before = len(w.graph.Sent(num))
	fwd := whatsapptest.Audio(media("spent 12k on diesel"), "audio/ogg; codecs=opus", true)
	fwd["context"] = map[string]any{"forwarded": true}
	w.send(t, num, fwd)
	if _, st, _, f := latest(num); st == "recorded" || !f {
		t.Fatalf("forwarded: %s %v", st, f)
	}
	next(num, before)

	// B11: an answer's button pins its choice; one that no longer matches
	// says the question changed, and does nothing.
	before = len(w.graph.Sent(num))
	w.send(t, num, whatsapptest.Audio(media("spent 2,500,000 on a generator"), "audio/ogg; codecs=opus", true))
	asked := next(num, before)
	if len(asked.Buttons) < 2 || len(strings.Split(asked.Buttons[1].ID, ":")) != 5 {
		t.Fatalf("asked: %+v", asked)
	}
	changed := asked.Buttons[1].ID[:len(asked.Buttons[1].ID)-8] + "00000000"
	if out := w.send(t, num, whatsapptest.ButtonReply(changed, asked.Buttons[1].Title)); len(out) != 1 || !strings.Contains(out[0].Text, "That question changed") {
		t.Fatalf("a changed question: %+v", out)
	}
	if _, st, _, _ := latest(num); st != "waiting" {
		t.Fatalf("answered by a stale button: %s", st)
	}

	// B25: the person works in another of their businesses now; the
	// button is still the first's, and answers there.
	second := w.tenant(t, "Ada's Second", "ada2@vreview-wa.test")
	second.must(201, "POST", "/v1/members", map[string]any{"email": "ada@vreview-wa.test", "roles": []string{"admin"}})
	inv := owner.must(200, "GET", "/v1/me/invitations", nil)["invitations"].([]any)
	owner.must(200, "POST", "/v1/me/invitations/"+inv[0].(map[string]any)["tenant_id"].(string)+"/accept", nil)
	if r := w.say(t, num, "switch Ada's Second"); !strings.Contains(r, "now working in Ada's Second") {
		t.Fatalf("switch: %q", r)
	}
	if out := w.send(t, num, whatsapptest.ButtonReply(asked.Buttons[1].ID, asked.Buttons[1].Title)); len(out) != 1 || !strings.Contains(out[0].Text, "250,000") ||
		!strings.HasPrefix(out[0].Text, "[Ada's Kitchen] ") {
		t.Fatalf("the tap from the other business: %+v", out)
	}
	// A reply quoting a question already sorted goes on as a message.
	quoted := whatsapptest.Text("status")
	quoted["context"] = map[string]any{"from": "15550001111", "id": askedMsg(t, w, num)}
	if out := w.send(t, num, quoted); len(out) == 0 || strings.Contains(out[0].Text, "already sorted") {
		t.Fatalf("a reply to a sorted question: %+v", out)
	}
	w.say(t, num, "switch Ada's Kitchen")

	// B25: outside the 24 hours, an alert says it; when nothing can be
	// sent, the bell does.
	w.graph.SetFail(131047)
	before = len(w.graph.Sent(num))
	w.send(t, num, whatsapptest.Audio(media("spent 3k on water"), "audio/ogg; codecs=opus", true))
	if alert := next(num, before); alert.Type != "template" || !strings.Contains(alert.Text, "voice note") {
		t.Fatalf("outside the window: %+v", alert)
	}
	w.graph.SetFail(0)
	w.graph.SetFailTo(num, 131047)
	w.send(t, num, whatsapptest.Audio(media("spent 4k on soap"), "audio/ogg; codecs=opus", true))
	lost, _, _, _ := latest(num)
	var untold, bell int
	for range 200 {
		_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_commands WHERE id = $1 AND untold_at IS NOT NULL`, lost).Scan(&untold)
		_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE kind = 'voice_untold'`).Scan(&bell)
		if untold == 1 && bell >= 1 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if untold != 1 || bell < 1 {
		t.Fatalf("nothing could be sent: untold %d, bell %d", untold, bell)
	}
	w.graph.SetFailTo(num, 0)
}

// askedMsg is the message that asked the newest question in a chat.
func askedMsg(t *testing.T, w *waTablesWorld, num string) string {
	t.Helper()
	var msg string
	for range 200 {
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT asked_msg FROM voice_commands WHERE chat_addr = $1 AND asked_msg IS NOT NULL ORDER BY received_at DESC LIMIT 1`, num).Scan(&msg); err == nil {
			return msg
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("no question's message kept")
	return ""
}

// A reading keeps what it came to only while it holds the command (B13):
// one that lost it (taken again since) is dropped; one whose request went
// still finishes.
func TestVoiceReviewFinishClaim(t *testing.T) {
	ctx := context.Background()
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vreview4.test")
	owner, w := g.owner, g.w
	v := g.say(t, owner, "spent on gas")
	id := uuid.MustParse(v["id"].(string))
	tenant, user := tenantID(t, owner), userID(t, owner)
	now, old := uuid.New(), uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET state = 'heard', claim = $2, claimed_at = now() WHERE id = $1`, id, now); err != nil {
		t.Fatal(err)
	}
	gone, cancel := context.WithCancel(ctx)
	cancel()
	w.srv.VoiceFinish(gone, tenant, user, id, old, "recorded", "From an older reading")
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE id = $1 AND state = 'heard'`, id); n != 1 {
		t.Fatalf("an older reading kept over the newer")
	}
	w.srv.VoiceFinish(gone, tenant, user, id, now, "nothing", "Kept")
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE id = $1 AND state = 'nothing' AND claim IS NULL`, id); n != 1 {
		t.Fatalf("the reading holding it not kept (its request gone)")
	}
}

// Commands kept before what they came to was sealed (B6): the sweep seals
// their line, reason, question and choices, and they read as before.
func TestVoiceReviewSealOld(t *testing.T) {
	ctx := context.Background()
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vreview5.test")
	owner, w := g.owner, g.w
	v := g.say(t, owner, "spent on gas")
	id := uuid.MustParse(v["id"].(string))
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET state = 'waiting', said = NULL, unsealed = true,
		line = 'Paid Chidi Okafor for gas', reason = 'Which Chidi?', question = 'Which Chidi did you pay?',
		choices = '[{"label":"Chidi Okafor","value":"c1"},{"label":"Chidi Eze","value":"c2"}]' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	before := owner.voiceEnded(t, id)
	if before["line"] != "Paid Chidi Okafor for gas" {
		t.Fatalf("an old row not read as it is: %v", before)
	}
	if err := w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE id = $1 AND said IS NOT NULL AND NOT unsealed
		AND line = '' AND reason = '' AND question IS NULL AND choices IS NULL`, id); n != 1 {
		t.Fatalf("the old row not sealed")
	}
	if n := g.count(t, `SELECT count(*) FROM voice_commands WHERE id = $1 AND said::text LIKE '%Chidi%'`, id); n != 0 {
		t.Fatalf("a name left plain in the sealed copy")
	}
	after := owner.voiceEnded(t, id)
	for _, k := range []string{"line", "reason", "question"} {
		if after[k] != before[k] {
			t.Errorf("%s: %v, was %v", k, after[k], before[k])
		}
	}
	if c, _ := after["choices"].([]any); len(c) != 2 {
		t.Errorf("choices: %v", after["choices"])
	}
	if n := g.count(t, `SELECT count(*) FROM taskiem_voice_unsealed() WHERE id = $1`, id); n != 0 {
		t.Fatalf("still listed to seal")
	}
}

// Debts by voice (B10, B5): "Ada paid 6,000 cash" is recorded at once,
// the chat's own "Reply yes or cancel" said for the person; its Undo is
// offered until the credit it left pays another debt, then refused. The
// customers a "Who is …?" offers only to who may see the customer book.
func TestVoiceReviewDebts(t *testing.T) {
	ctx := context.Background()
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vreview6.test")
	owner, w := g.owner, g.w
	chat := func(text, want string) {
		t.Helper()
		out := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any)
		if got, _ := out[len(out)-1].(map[string]any)["text"].(string); !strings.Contains(got, want) {
			t.Fatalf("%q: %q, want %q", text, got, want)
		}
	}
	chat("Ada owes 5,000", "Ada is new")
	chat("skip", "How long do you give customers to pay")
	chat("2", "Record that Ada owes ₦5,000?")
	chat("yes", "Recorded: Ada owes ₦5,000")

	paid := g.say(t, owner, "Ada paid 6,000 cash")
	if paid["state"] != "recorded" || paid["made_kind"] != "debt_payment" || paid["can_undo"] != true ||
		!strings.Contains(paid["line"].(string), "Credit kept for them: ₦1,000") {
		t.Fatalf("a debt payment by voice: %v", paid)
	}
	id := uuid.MustParse(paid["id"].(string))
	// A new debt by voice: the credit pays it.
	debt := g.say(t, owner, "Ada owes 500")
	if debt["state"] != "recorded" || debt["made_kind"] != "debt" {
		t.Fatalf("a debt by voice: %v", debt)
	}
	if v := owner.voiceEnded(t, id); v["can_undo"] != false {
		t.Fatalf("Undo offered after its credit paid another debt: %v", v)
	}
	owner.must(409, "POST", "/v1/voice/commands/"+id.String()+"/undo", nil)
	if n := g.count(t, `SELECT count(*) FROM money_entries WHERE corrects = $1`, uuid.MustParse(paid["made_id"].(string))); n != 0 {
		t.Fatalf("the payment reversed anyway")
	}

	// Names offered: the owner sees Ada; a cashier (no invoice.manage)
	// none.
	tenant := tenantID(t, owner)
	if got := w.srv.VoiceCloseNames(ctx, tenant, userID(t, owner), "Adda"); len(got) == 0 {
		t.Fatalf("no names for the owner")
	}
	cashier := addMember(t, w.world, owner, "vcash", "cashier")
	if got := w.srv.VoiceCloseNames(ctx, tenant, userID(t, cashier), "Adda"); len(got) != 0 {
		t.Fatalf("customer names offered to a cashier: %v", got)
	}
}

// VF9 vf-gap-new: a customer not in the book is asked about, "Who is
// Adaeze?", with the closest names and Someone new; Someone new makes
// them as said, with no phone; a name tapped records it on them.
func TestVoiceSomeoneNew(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vnew.test")
	owner := g.owner
	chat := func(text, want string) {
		t.Helper()
		out := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any)
		if got, _ := out[len(out)-1].(map[string]any)["text"].(string); !strings.Contains(got, want) {
			t.Fatalf("%q: %q, want %q", text, got, want)
		}
	}
	chat("Ada owes 5,000", "Ada is new")
	chat("skip", "How long do you give customers to pay")
	chat("2", "Record that Ada owes ₦5,000?")
	chat("yes", "Recorded: Ada owes ₦5,000")

	v := g.say(t, owner, "Adaeze owes 4,000")
	if v["state"] != "unsorted" || v["ask"] != "customer" || !strings.HasPrefix(v["question"].(string), "Who is Adaeze?") {
		t.Fatalf("asked who: %v", v)
	}
	var labels []string
	for _, c := range v["choices"].([]any) {
		labels = append(labels, c.(map[string]any)["label"].(string))
	}
	if len(labels) != 3 || labels[0] != "Ada" || labels[1] != "Someone new" || labels[2] != "Continue in chat" {
		t.Fatalf("choices: %v", labels)
	}
	got := owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "new"})
	if got["state"] != "recorded" || got["made_kind"] != "debt" || !strings.Contains(got["line"].(string), "Adaeze") {
		t.Fatalf("someone new: %v", got)
	}
	// A name tapped: recorded on Ada, no one new made.
	v = g.say(t, owner, "Adda owes 1,000")
	if v["ask"] != "customer" {
		t.Fatalf("asked who: %v", v)
	}
	got = owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "Ada"})
	if got["state"] != "recorded" || !strings.Contains(got["line"].(string), "Ada owes") {
		t.Fatalf("Ada tapped: %v", got)
	}
}

// VF9 vf-gap-which: "paid Tunde 5,000", no one said before "paid", is
// read two ways as likely: asked which, nothing done; each tap reads it
// that way.
func TestVoiceWhichDidYouMean(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vwhich.test")
	owner := g.owner
	v := g.say(t, owner, "paid Tunde five thousand cash")
	if v["state"] != "unsorted" || v["ask"] != "which" || v["question"] != "Did Tunde pay you, or did you pay Tunde?" || v["made_id"] != nil {
		t.Fatalf("asked which: %v", v)
	}
	choices := v["choices"].([]any)
	if len(choices) != 2 || choices[0].(map[string]any)["label"] != "Tunde paid you ₦5,000" || choices[1].(map[string]any)["label"] != "You paid Tunde ₦5,000" {
		t.Fatalf("choices: %v", choices)
	}
	got := owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": choices[1].(map[string]any)["value"]})
	if got["state"] != "recorded" || got["action"] != "money.spent" || got["made_kind"] != "money" || !strings.Contains(got["line"].(string), "₦5,000 out") {
		t.Fatalf("you paid Tunde: money out, never Tunde paying: %v", got)
	}
	if n := g.count(t, `SELECT count(*) FROM money_entries WHERE direction = 'out' AND amount_kobo = 500000`); n != 1 {
		t.Fatalf("money out recorded: %d", n)
	}
	// Answered in words: which way the money went, never words in place
	// of what was said.
	v = g.say(t, owner, "paid Tunde six thousand cash")
	owner.must(400, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "the usual"})
	owner.must(400, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "spent 900000 on cars"})
	got = owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "Tunde paid me"})
	if got["action"] != "owe.paid" || !strings.Contains(got["words"].(string), "6000") {
		t.Fatalf("Tunde paid me: %v", got)
	}
	// Said with who first: read as said, never asked.
	if v := g.say(t, owner, "Tunde paid five thousand cash"); v["ask"] == "which" {
		t.Fatalf("asked which of a plain one: %v", v)
	}
}

// Review of VF7: while the first things of one recording are read, the
// rest stay claimed, so another upload's sweep never takes one for stuck
// and has it made with nothing kept on its command.
func TestVoicePartsStayClaimed(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vparts.test")
	ctx := context.Background()
	stop := api.VoiceBeforePart(func(tenant uuid.UUID, part int) {
		switch part {
		case 1:
			// The first took long: every part waiting looks old.
			if _, err := g.w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET claimed_at = now() - interval '4 minutes' WHERE tenant_id = $1 AND state = 'heard'`, tenant); err != nil {
				t.Error(err)
			}
		case 2:
			// Another upload's sweep, as voiceClaim's.
			if _, err := g.w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET state = 'unsorted', claim = NULL WHERE tenant_id = $1 AND state = 'heard' AND claimed_at <= now() - interval '3 minutes'`, tenant); err != nil {
				t.Error(err)
			}
		}
	})
	defer stop()
	v := g.say(t, g.owner, "spent 12k on diesel, spent 3k on water, spent 2k on bread")
	parts := g.owner.must(200, "GET", "/v1/voice/commands", nil)["commands"].([]any)
	made := 0
	for _, c := range parts {
		c := c.(map[string]any)
		if c["id"] == v["id"] || c["part_of"] == v["id"] {
			c = g.owner.voiceEnded(t, uuid.MustParse(c["id"].(string)))
			if c["state"] != "recorded" || c["made_id"] == nil {
				t.Fatalf("a part lost its record: %v", c)
			}
			made++
		}
	}
	if made != 3 {
		t.Fatalf("three things recorded: %d", made)
	}
	if n := g.count(t, `SELECT count(*) FROM money_entries WHERE direction = 'out'`); n != 3 {
		t.Fatalf("money out: %d", n)
	}
}

// Review of VF1: a record undone where it is kept is let go when its
// command is read again, never a refusal that leaves only Nothing to do.
func TestVoiceRecordGoneElsewhereReadsAgain(t *testing.T) {
	ctx := context.Background()
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vgone.test")
	owner := g.owner
	chat := func(text, want string) {
		t.Helper()
		out := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any)
		if got, _ := out[len(out)-1].(map[string]any)["text"].(string); !strings.Contains(got, want) {
			t.Fatalf("%q: %q, want %q", text, got, want)
		}
	}
	chat("Ada owes 5,000", "Ada is new")
	chat("skip", "How long do you give customers to pay")
	chat("2", "Record that Ada owes ₦5,000?")
	chat("yes", "Recorded: Ada owes ₦5,000")
	v := g.say(t, owner, "Ada owes 700")
	if v["made_kind"] != "debt" {
		t.Fatalf("a debt by voice: %v", v)
	}
	// The reading ended unsorted after the debt was made; the debt is then
	// voided on its own page.
	if _, err := g.w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET state = 'unsorted' WHERE id = $1`, v["id"]); err != nil {
		t.Fatal(err)
	}
	owner.must(200, "POST", "/v1/invoices/"+v["made_id"].(string)+"/void", map[string]any{"reason": "Said twice"})
	got := owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/text", map[string]any{"words": "Ada owes 800"})
	if got["state"] != "recorded" || got["made_kind"] != "debt" || got["made_id"] == v["made_id"] {
		t.Fatalf("read again after the debt was voided: %v", got)
	}
}
