package api_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/voice"
)

// voiceSay sends one recording as the app does: the file, its own id,
// when it was said and where.
func (c *client) voiceSay(t *testing.T, id uuid.UUID, data []byte, saidAt time.Time) (int, map[string]any) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("file", "voice.ogg")
	_, _ = fw.Write(data)
	_ = mw.WriteField("id", id.String())
	_ = mw.WriteField("said_at", saidAt.UTC().Format(time.RFC3339Nano))
	_ = mw.WriteField("where", "today")
	_ = mw.Close()
	return c.rawPost(t, "/v1/voice/commands", mw.FormDataContentType(), b.Bytes())
}

// voiceEnded waits until the command is read, and answers it.
func (c *client) voiceEnded(t *testing.T, id uuid.UUID) map[string]any {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		got := c.must(200, "GET", "/v1/voice/commands?ids="+id.String(), nil)["commands"].([]any)
		if len(got) == 1 {
			v := got[0].(map[string]any)
			if s := v["state"]; s != "received" && s != "heard" {
				return v
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("command %s not read: %v", id, got)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Voice commands (docs/spec/voice.md, V1): stored first and answered at
// once; read in the background in the order said; a record made at once,
// a big figure held for a tap, not understood kept to sort; the same one
// sent twice stored once; played back, its words sealed, its recording
// deleted after its keeping time.
func TestVoiceCommands(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	withStock(w.world)
	owner := w.tenant(t, "Ada's Kitchen", "ada@voice.test")

	// Each recording says what the test makes it say.
	var mu sync.Mutex
	words := map[string]string{}
	recording := func(n int, said string) []byte {
		data := voice.TestOgg(2, 40+n)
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
	entries := func() int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_entries`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Money spent: recorded at once, no Yes asked of the person.
	spent := uuid.New()
	code, got := owner.voiceSay(t, spent, recording(1, "spent 12k on diesel at Total"), time.Now())
	if code != 202 || got["state"] != "received" {
		t.Fatalf("sent: %d %v", code, got)
	}
	v := owner.voiceEnded(t, spent)
	if v["state"] != "recorded" || !strings.Contains(v["line"].(string), "Recorded") || v["words"] != "spent 12k on diesel at Total" || v["has_recording"] != true {
		t.Fatalf("spent: %v", v)
	}
	if n := entries(); n != 1 {
		t.Fatalf("entries: %d", n)
	}
	// Sent again (the phone did not hear the answer): the same, nothing twice.
	if code, again := owner.voiceSay(t, spent, recording(1, "spent 12k on diesel at Total"), time.Now()); code != 202 || again["state"] != "recorded" {
		t.Fatalf("again: %d %v", code, again)
	}
	time.Sleep(200 * time.Millisecond)
	if n := entries(); n != 1 {
		t.Fatalf("entries after sending twice: %d", n)
	}
	// The words are sealed in the row.
	var plain int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_commands WHERE words::text LIKE '%diesel%'`).Scan(&plain); err != nil || plain != 0 {
		t.Errorf("sealed: %d %v", plain, err)
	}
	// Played back.
	if code, _ := owner.do("GET", "/v1/voice/commands/"+spent.String()+"/recording", nil); code != 200 {
		t.Errorf("play: %d", code)
	}

	// A big figure (over ₦100,000 for a new business) waits for a tap.
	big := uuid.New()
	owner.voiceSay(t, big, recording(2, "spent 2,500,000 on a generator"), time.Now())
	if v := owner.voiceEnded(t, big); v["state"] != "waiting" || !strings.Contains(v["reason"].(string), "big amount") {
		t.Fatalf("big: %v", v)
	}
	if n := entries(); n != 1 {
		t.Fatalf("a big figure recorded: %d", n)
	}
	list := owner.must(200, "GET", "/v1/voice/commands?tab=to_sort", nil)
	if list["to_sort"].(float64) != 1 || len(list["commands"].([]any)) != 1 {
		t.Fatalf("to sort: %v", list)
	}
	// Send: made as said.
	if v := owner.must(200, "POST", "/v1/voice/commands/"+big.String()+"/send", nil); v["state"] != "recorded" {
		t.Fatalf("sent big: %v", v)
	}
	if n := entries(); n != 2 {
		t.Fatalf("entries after Send: %d", n)
	}

	// Talk not meant for Taskiem: kept, nothing to do, never "not
	// understood" (§25.2); the words put right by hand are read again.
	odd := uuid.New()
	owner.voiceSay(t, odd, recording(3, "zzkq blorp wibble"), time.Now())
	if v := owner.voiceEnded(t, odd); v["state"] != "nothing" || v["line"] != "Kept, nothing to do" {
		t.Fatalf("odd: %v", v)
	}
	if v := owner.must(200, "POST", "/v1/voice/commands/"+odd.String()+"/text", map[string]any{"words": "spent 3k on water"}); v["state"] != "recorded" || v["words"] != "spent 3k on water" {
		t.Fatalf("changed: %v", v)
	}
	if n := entries(); n != 3 {
		t.Fatalf("entries after the words were changed: %d", n)
	}
	// Nothing heard: kept to sort; Nothing to do ends it.
	empty := uuid.New()
	owner.voiceSay(t, empty, recording(4, ""), time.Now())
	if v := owner.voiceEnded(t, empty); v["state"] != "unsorted" || v["reason"] != "Nothing was heard" {
		t.Fatalf("empty: %v", v)
	}
	if v := owner.must(200, "POST", "/v1/voice/commands/"+empty.String()+"/nothing", nil); v["state"] != "nothing" {
		t.Fatalf("nothing: %v", v)
	}
	owner.must(409, "POST", "/v1/voice/commands/"+empty.String()+"/nothing", nil)

	// In a rush: several said one after another, read in the order said;
	// the same sale twice within a minute is recorded twice and marked.
	start := time.Now()
	var rush []uuid.UUID
	for i := range 3 {
		id := uuid.New()
		rush = append(rush, id)
		said := "spent 1k on pure water"
		if i == 1 {
			said = "spent 2k on bread"
		}
		owner.voiceSay(t, id, recording(10+i, said), start.Add(time.Duration(i)*time.Second))
	}
	for _, id := range rush {
		if v := owner.voiceEnded(t, id); v["state"] != "recorded" {
			t.Fatalf("rush %s: %v", id, v)
		}
	}
	if n := entries(); n != 6 {
		t.Fatalf("entries after the rush: %d", n)
	}
	if v := owner.voiceEnded(t, rush[2]); v["twice"] != true {
		t.Errorf("said twice not marked: %v", v)
	}
	owner.must(200, "POST", "/v1/voice/commands/"+rush[2].String()+"/seen", nil)

	// A sale by voice: its record knows its command, and Today counts it.
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Bread", "quantity": 40, "unit": "piece", "price_kobo": 150000}, "Idempotency-Key", "bread")
	sale := uuid.New()
	owner.voiceSay(t, sale, recording(30, "sold 2 bread 3000 cash"), time.Now())
	sv := owner.voiceEnded(t, sale)
	if sv["state"] != "recorded" || sv["made_kind"] != "sale" || sv["made_id"] == nil {
		t.Fatalf("sale by voice: %v", sv)
	}
	byRecord := owner.must(200, "GET", "/v1/voice/commands?made="+sv["made_id"].(string), nil)
	if got := byRecord["commands"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != sale.String() {
		t.Fatalf("the sale's command: %v", byRecord)
	}
	if byRecord["sales_by_voice_today"].(float64) != 1 || owner.must(200, "GET", "/v1/stock/sales", nil)["by_voice"].(map[string]any)[sv["made_id"].(string)] != sale.String() {
		t.Errorf("sales by voice today: %v", byRecord["sales_by_voice_today"])
	}

	// Undo: the sale is marked undone, its stock goes back and its takings
	// are reversed; it is in no day's sales. Undone once only.
	breadCount := func() int64 {
		t.Helper()
		var n int64
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count FROM stock_items WHERE name = 'Bread'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if sv["can_undo"] != true || breadCount() != 38 {
		t.Fatalf("before undo: %v, %d bread", sv, breadCount())
	}
	if u := owner.must(200, "POST", "/v1/voice/commands/"+sale.String()+"/undo", nil); u["state"] != "undone" || u["can_undo"] != false || u["has_recording"] != true {
		t.Fatalf("undone: %v", u)
	}
	if n := breadCount(); n != 40 {
		t.Errorf("stock after undo: %d", n)
	}
	var reversed int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_entries WHERE status = 'reversed' AND corrects IS NOT NULL AND reference LIKE 'sale:%'`).Scan(&reversed); err != nil || reversed != 1 {
		t.Errorf("takings reversed: %d %v", reversed, err)
	}
	if got := owner.must(200, "GET", "/v1/stock/sales", nil)["sales"].([]any); len(got) != 0 {
		t.Errorf("an undone sale in the day's sales: %v", got)
	}
	owner.must(409, "POST", "/v1/voice/commands/"+sale.String()+"/undo", nil)
	// Nothing made: nothing to undo.
	owner.must(409, "POST", "/v1/voice/commands/"+empty.String()+"/undo", nil)

	// Record at once off: a sale waits for a tap; To sort says what waits.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "at_once": false, "keep_days": 90})
	tap := uuid.New()
	owner.voiceSay(t, tap, recording(31, "spent 2k on fuel"), time.Now())
	if v := owner.voiceEnded(t, tap); v["state"] != "waiting" || !strings.Contains(v["reason"].(string), "at once is off") {
		t.Fatalf("at once off: %v", v)
	}
	if by := owner.must(200, "GET", "/v1/voice/commands?tab=to_sort", nil)["to_sort_by"].(map[string]any); by["waiting"].(float64) != 1 || by["twice"] != nil {
		t.Errorf("to sort by: %v", by)
	}
	owner.must(200, "POST", "/v1/voice/commands/"+tap.String()+"/nothing", nil)
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"at_once": true})

	// Each person sees their own; another business nothing.
	viewer := addMember(t, w.world, owner, "vee", "viewer")
	if got := viewer.must(200, "GET", "/v1/voice/commands", nil)["commands"].([]any); len(got) != 0 {
		t.Errorf("another member's commands: %v", got)
	}
	// One who sees the business's money hears what made a money record
	// (A11), nothing else of another's.
	viewer.must(200, "GET", "/v1/voice/commands/"+spent.String()+"/recording", nil)
	if got := viewer.must(200, "GET", "/v1/voice/commands?ids="+spent.String(), nil)["commands"].([]any); len(got) != 1 ||
		got[0].(map[string]any)["can_sort"] != false || got[0].(map[string]any)["can_undo"] != false {
		t.Errorf("heard only: %v", got)
	}
	viewer.must(404, "GET", "/v1/voice/commands/"+empty.String()+"/recording", nil)
	other := w.tenant(t, "Bola Builders", "bola@voice.test")
	if got := other.must(200, "GET", "/v1/voice/commands", nil)["commands"].([]any); len(got) != 0 {
		t.Errorf("another business: %v", got)
	}

	// Settings: kept 30 days; off refuses new ones.
	if s := owner.must(200, "GET", "/v1/voice/settings", nil); s["on"] != true || s["at_once"] != true || s["keep_days"].(float64) != 90 ||
		s["big_figure_learnt_kobo"].(float64) != 10_000_000 || s["month"].(map[string]any)["commands"].(float64) != 9 || s["month"].(map[string]any)["people"].(float64) != 1 {
		t.Fatalf("settings: %v", s)
	}
	// The month's figures only for who manages the business (A4); the
	// languages' row only for who may change them.
	if s := owner.must(200, "GET", "/v1/voice/settings", nil); s["available"] != true || s["can_languages"] != true {
		t.Errorf("owner's settings: %v", s)
	}
	if s := viewer.must(200, "GET", "/v1/voice/settings", nil); s["month"] != nil || s["can_languages"] != false || s["available"] != true {
		t.Errorf("viewer's settings: %v", s)
	}
	owner.must(400, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 45})
	viewer.must(403, "PUT", "/v1/voice/settings", map[string]any{"on": false, "keep_days": 30})
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": false, "keep_days": 30})
	if code, _ := owner.voiceSay(t, uuid.New(), recording(20, "spent 1k on soap"), time.Now()); code != 409 {
		t.Errorf("voice off: %d", code)
	}
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 30})
	// Not audio: refused for good (415).
	if code, _ := owner.voiceSay(t, uuid.New(), []byte("#!/bin/sh\necho\n"), time.Now()); code != 415 {
		t.Errorf("a script: %d", code)
	}

	// An invoice said: made at once, its sending held (D12); Send sends that
	// invoice; another one held is undone (voided, never sent).
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "acme", "title": "Acme Ltd", "kind": "person", "details": map[string]any{"email": "pay@acme.ng"}})
	invoices := func(status string) int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM customer_invoices WHERE tenant_id = $1 AND coalesce(CASE WHEN voided_at IS NOT NULL THEN 'void' END, status) = $2`, tenantID(t, owner), status).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	held := uuid.New()
	owner.voiceSay(t, held, recording(40, "invoice @acme 25k for the October job"), time.Now())
	hv := owner.voiceEnded(t, held)
	if hv["state"] != "held" || hv["made_kind"] != "invoice" || !strings.Contains(hv["line"].(string), "made, not sent") || hv["can_undo"] != true {
		t.Fatalf("held invoice: %v", hv)
	}
	if n := invoices("draft"); n != 1 {
		t.Fatalf("invoices made before Send: %d", n)
	}
	held2 := uuid.New()
	owner.voiceSay(t, held2, recording(41, "invoice @acme 30k for the November job"), time.Now())
	if v := owner.voiceEnded(t, held2); v["state"] != "held" {
		t.Fatalf("second held: %v", v)
	}
	all := owner.must(200, "POST", "/v1/voice/commands/send", map[string]any{"ids": []string{held.String()}})
	if all["sent"].(float64) != 1 {
		t.Fatalf("send all: %v", all)
	}
	if v := owner.voiceEnded(t, held); v["state"] != "sent" || v["can_undo"] != false {
		t.Fatalf("sent: %v", v)
	}
	if n := invoices("sent"); n != 1 {
		t.Errorf("invoices sent: %d", n)
	}
	if u := owner.must(200, "POST", "/v1/voice/commands/"+held2.String()+"/undo", nil); u["state"] != "undone" {
		t.Fatalf("held undone: %v", u)
	}
	if n := invoices("draft"); n != 0 {
		t.Errorf("an undone invoice still open: %d", n)
	}

	// Over the business's month (the plan's minutes): kept, not read, to
	// fill in by hand; Fill it in done takes it out of To sort.
	tenant := tenantID(t, owner)
	if err := w.env.Store.SetLimits(ctx, tenant, map[string]any{"voice_minutes_monthly": 1}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(tenant)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET seconds = 59 WHERE id = $1`, spent); err != nil {
		t.Fatal(err)
	}
	overID := uuid.New()
	if code, got := owner.voiceSay(t, overID, recording(50, "spent 1k on soap"), time.Now()); code != 202 || got["state"] != "unsorted" || !strings.Contains(got["reason"].(string), "this month's voice") {
		t.Fatalf("over the month: %d %v", code, got)
	}
	if s := owner.must(200, "GET", "/v1/voice/settings", nil); s["month"].(map[string]any)["limit_minutes"].(float64) != 1 {
		t.Errorf("month's limit: %v", s["month"])
	}
	if v := owner.must(200, "POST", "/v1/voice/commands/"+overID.String()+"/filled", nil); v["state"] != "recorded" || v["line"] != "Filled in by hand" {
		t.Fatalf("filled: %v", v)
	}
	owner.must(409, "POST", "/v1/voice/commands/"+overID.String()+"/filled", nil)
	if err := w.env.Store.SetLimits(ctx, tenant, map[string]any{"voice_minutes_monthly": nil}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(tenant)

	// The evening notice, after closing (the test's clock is past it or
	// not: moved to tomorrow 23:00 Lagos), and the warning before a
	// recording to sort is deleted; each once.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET audio_until = now() + interval '3 days' WHERE id = $1`, held2); err != nil {
		t.Fatal(err)
	}
	stuck := uuid.New()
	owner.voiceSay(t, stuck, recording(60, "spent on diesel"), time.Now())
	if v := owner.voiceEnded(t, stuck); v["state"] != "unsorted" {
		t.Fatalf("stuck: %v", v)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET audio_until = now() + interval '3 days' WHERE id = $1`, stuck); err != nil {
		t.Fatal(err)
	}
	lagos := time.FixedZone("WAT", 3600)
	late := time.Now().In(lagos)
	w.srv.SetPreviewClock(func() time.Time { return time.Date(late.Year(), late.Month(), late.Day(), 23, 0, 0, 0, lagos) })
	for range 2 {
		if err := w.srv.WhatsAppTick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	w.srv.SetPreviewClock(nil)
	bell := owner.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any)
	kinds := map[string]int{}
	for _, n := range bell {
		n := n.(map[string]any)
		kinds[n["kind"].(string)] += int(n["count"].(float64))
		if n["kind"] == "voice_to_sort" && (n["title"] != "Taskiem has a question when you have a minute" || n["body"] != "1 to answer" || n["link"] != "/voice?tab=to_sort") {
			t.Errorf("evening notice: %v", n)
		}
	}
	// Patient (§25.5): no warning that a waiting recording goes.
	if kinds["voice_to_sort"] != 1 || kinds["voice_deleting"] != 0 {
		t.Errorf("bell: %v", bell)
	}

	// Notes (§25.2): kept at once, joined to what they are about, dated by
	// the day they are about; never a failure, never in the evening's
	// count. Talk not about the business is kept, nothing to do.
	note := func(n int, said string) map[string]any {
		t.Helper()
		id := uuid.New()
		owner.voiceSay(t, id, recording(n, said), time.Now())
		return owner.voiceEnded(t, id)
	}
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := w.srv.Invoices.NewBookCustomer(ctx, tx, tenant, "Acme Ltd", "", "test")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	acme := note(70, "Acme Ltd said they will pay on Friday")
	links, _ := acme["links"].([]any)
	if acme["state"] != "note" || len(links) != 1 || links[0].(map[string]any)["kind"] != "customer" || links[0].(map[string]any)["name"] != "Acme Ltd" ||
		acme["about_on"] == nil || !strings.HasPrefix(acme["line"].(string), "Kept as a note · about Acme Ltd · Friday") {
		t.Fatalf("a note about a customer: %v", acme)
	}
	bread := note(71, "bread is going up next week")
	links, _ = bread["links"].([]any)
	if bread["state"] != "note" || len(links) != 1 || links[0].(map[string]any)["kind"] != "product" || links[0].(map[string]any)["name"] != "Bread" {
		t.Fatalf("a note about a product: %v", bread)
	}
	self := note(72, "note to self, call the landlord")
	if self["state"] != "note" || self["line"] != "Kept as a note" {
		t.Fatalf("a note said as one: %v", self)
	}
	if v := note(73, "okay okay I go call you back"); v["state"] != "nothing" {
		t.Fatalf("talk: %v", v)
	}
	var sealedNames int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_note_links WHERE name::text LIKE '%Acme%'`).Scan(&sealedNames); err != nil || sealedNames != 0 {
		t.Errorf("the names are sealed: %d %v", sealedNames, err)
	}
	if got := owner.must(200, "GET", "/v1/voice/commands?tab=notes", nil); len(got["commands"].([]any)) != 3 || got["to_sort"].(float64) != 1 {
		t.Fatalf("notes: %v", got)
	}
	product := links[0].(map[string]any)["id"].(string)
	if got := owner.must(200, "GET", "/v1/voice/commands?about=product:"+product, nil)["commands"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != bread["id"] {
		t.Fatalf("notes about bread: %v", got)
	}
	owner.must(400, "GET", "/v1/voice/commands?about=lunch:1", nil)
	if got := owner.must(200, "GET", "/v1/voice/commands?tab=notes&q=LANDLORD", nil)["commands"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != self["id"] {
		t.Fatalf("notes found: %v", got)
	}
	// Just keep it: one waiting to be sorted kept as a note.
	if v := owner.must(200, "POST", "/v1/voice/commands/"+stuck.String()+"/keep", nil); v["state"] != "note" {
		t.Fatalf("kept: %v", v)
	}
	// A note is deleted, with its recording; a record's command is not.
	owner.must(204, "DELETE", "/v1/voice/commands/"+self["id"].(string), nil)
	owner.must(404, "POST", "/v1/voice/commands/"+self["id"].(string)+"/keep", nil)
	owner.must(409, "DELETE", "/v1/voice/commands/"+spent.String(), nil)
	viewer.must(404, "DELETE", "/v1/voice/commands/"+bread["id"].(string), nil)

	// Past its keeping time, the recording is deleted; the words stay.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET audio_until = now() - interval '1 minute' WHERE id = $1`, spent); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	if v := owner.voiceEnded(t, spent); v["has_recording"] != false || v["words"] != "spent 12k on diesel at Total" {
		t.Errorf("kept past its time: %v", v)
	}
	owner.must(410, "GET", "/v1/voice/commands/"+spent.String()+"/recording", nil)
	// Money spent undone: a reversed entry naming it; the command stays.
	if v := owner.voiceEnded(t, rush[1]); v["made_kind"] != "money" || v["can_undo"] != true {
		t.Fatalf("money by voice: %v", v)
	}
	owner.must(200, "POST", "/v1/voice/commands/"+rush[1].String()+"/undo", nil)
	var back string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT e.status FROM money_entries e JOIN voice_commands v ON e.corrects = v.made_id WHERE v.id = $1`, rush[1]).Scan(&back); err != nil || back != "reversed" {
		t.Errorf("money undone: %q %v", back, err)
	}
	// The speaker deletes a recording whenever they like.
	owner.must(204, "DELETE", "/v1/voice/commands/"+big.String()+"/recording", nil)
	if v := owner.voiceEnded(t, big); v["has_recording"] != false {
		t.Errorf("deleted: %v", v)
	}

	// Asking (§25.3): one question each, in a sentence, with likely answers
	// as taps; the answer finishes what was said.
	ask := func(n int, said string) (uuid.UUID, map[string]any) {
		t.Helper()
		id := uuid.New()
		owner.voiceSay(t, id, recording(n, said), time.Now())
		return id, owner.voiceEnded(t, id)
	}
	// A big figure: is that right? Yes, or it was a nought less.
	gen, v := ask(80, "spent 2,500,000 on a generator")
	if v["state"] != "waiting" || v["ask"] != "confirm" || !strings.HasPrefix(v["question"].(string), "₦2,500,000") || !strings.HasSuffix(v["question"].(string), "is that right?") {
		t.Fatalf("big figure asked: %v", v)
	}
	choices := v["choices"].([]any)
	if len(choices) != 2 || choices[0].(map[string]any)["value"] != "yes" || choices[1].(map[string]any)["label"] != "It was ₦250,000" {
		t.Fatalf("big figure taps: %v", choices)
	}
	before := entries()
	if v := owner.must(200, "POST", "/v1/voice/commands/"+gen.String()+"/answer", map[string]any{"value": choices[1].(map[string]any)["value"]}); v["state"] != "recorded" || v["ask"] != nil {
		t.Fatalf("it was ₦250,000: %v", v)
	}
	var kobo int64
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT e.amount_kobo FROM money_entries e JOIN voice_commands v ON e.id = v.made_id WHERE v.id = $1`, gen).Scan(&kobo); err != nil || kobo != 25000000 || entries() != before+1 {
		t.Errorf("recorded as answered: %d %v", kobo, err)
	}
	owner.must(409, "POST", "/v1/voice/commands/"+gen.String()+"/answer", map[string]any{"value": "yes"})
	// Said yes to: recorded as said.
	gen2, _ := ask(81, "spent 900,000 on a freezer")
	if v := owner.must(200, "POST", "/v1/voice/commands/"+gen2.String()+"/answer", map[string]any{"value": "yes"}); v["state"] != "recorded" {
		t.Fatalf("yes: %v", v)
	}
	// A sale with no amount: how much, in a sentence; the answer records it.
	indomie, v := ask(87, "sold three Indomie, uh, for")
	if v["state"] != "unsorted" || v["ask"] != "amount" || v["question"] != "How much were the 3 Indomie?" || v["line"] != "" {
		t.Fatalf("a sale with no price, not recorded but asked: %v", v)
	}
	if v := owner.must(200, "POST", "/v1/voice/commands/"+indomie.String()+"/answer", map[string]any{"words": "4,500"}); v["state"] != "recorded" || v["made_kind"] != "sale" ||
		!strings.Contains(v["line"].(string), "3 Indomie, ₦4,500") {
		t.Fatalf("how much, answered: %v", v)
	}
	// Half said: the chat's question, answered in words.
	half, v := ask(82, "spent on diesel")
	if v["state"] != "unsorted" || v["ask"] == nil || v["question"] == "" {
		t.Fatalf("half said asked: %v", v)
	}
	owner.must(400, "POST", "/v1/voice/commands/"+half.String()+"/answer", map[string]any{})
	if v := owner.must(200, "POST", "/v1/voice/commands/"+half.String()+"/answer", map[string]any{"words": "5k"}); v["state"] != "recorded" {
		t.Fatalf("answered in words: %v", v)
	}
	// Answered by voice: its own recording, never a new command.
	half2, _ := ask(83, "spent on gas")
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "answer.ogg")
	_, _ = fw.Write(recording(84, "3,000 naira"))
	_ = mw.Close()
	var commands int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_commands`).Scan(&commands)
	code, got = owner.rawPost(t, "/v1/voice/commands/"+half2.String()+"/answer", mw.FormDataContentType(), body.Bytes())
	if code != 200 || got["state"] != "recorded" {
		t.Fatalf("answered by voice: %d %v", code, got)
	}
	var after int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_commands`).Scan(&after)
	if after != commands {
		t.Errorf("an answer by voice made a command: %d → %d", commands, after)
	}
	// Nothing heard: asked again, in the buddy's words.
	_, v = ask(85, "")
	if v["state"] != "unsorted" || v["ask"] != "again" || v["question"] != "I didn't catch that one. Play it and tell me?" {
		t.Fatalf("nothing heard: %v", v)
	}
	// Patient (§25.5): a recording waiting for an answer is never deleted;
	// once answered, it is kept its time (30 days here) from then.
	wait, _ := ask(86, "spent on bread")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET audio_until = now() - interval '1 minute' WHERE id = $1`, wait); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	if v := owner.voiceEnded(t, wait); v["has_recording"] != true {
		t.Fatalf("a waiting recording deleted: %v", v)
	}
	owner.must(200, "POST", "/v1/voice/commands/"+wait.String()+"/keep", nil)
	var until time.Time
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT audio_until FROM voice_commands WHERE id = $1`, wait).Scan(&until); err != nil || until.Before(time.Now().Add(29*24*time.Hour)) {
		t.Errorf("kept from when it was answered: %v %v", until, err)
	}
	// The evening line is a setting.
	if got := owner.must(200, "GET", "/v1/voice/settings", nil); got["remind_evening"] != true {
		t.Errorf("remind on by default: %v", got)
	}
	if got := owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 90, "remind_evening": false}); got["remind_evening"] != false {
		t.Errorf("remind off: %v", got)
	}

	// Notes used (§25.2, B3). Asked of the notes: answered from them, with
	// the notes to play.
	_, v = ask(88, "what did Acme say about paying?")
	from, _ := v["from_notes"].([]any)
	if v["state"] != "answered" || len(from) != 1 || from[0] != acme["id"] || !strings.Contains(v["line"].(string), "“Acme Ltd said they will pay on Friday”") {
		t.Fatalf("answered from the notes: %v", v)
	}
	if _, v = ask(89, "what did I note about umbrellas?"); v["state"] != "answered" || v["from_notes"] != nil || v["line"] != "I have no notes that say that." {
		t.Fatalf("nothing noted: %v", v)
	}
	// Back on their day, and Monday's line: last week's notes.
	monday := time.Date(2026, 12, 14, 9, 0, 0, 0, storefront.Lagos)
	w.srv.SetPreviewClock(func() time.Time { return monday })
	// Every other note of this business said a month before, about no day:
	// what they said ("next week") was read against the real clock, which
	// may itself be the week before this Monday.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET about_on = NULL, said_at = $3
		WHERE tenant_id = (SELECT tenant_id FROM voice_commands WHERE id = $1) AND id <> $1 AND id <> $2`,
		acme["id"], bread["id"], monday.AddDate(0, -1, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET about_on = '2026-12-14', said_at = $2 WHERE id = $1`, acme["id"], monday.AddDate(0, 0, -3)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET about_on = NULL, said_at = $2 WHERE id = $1`, bread["id"], monday.AddDate(0, 0, -5)); err != nil {
		t.Fatal(err)
	}
	today := owner.must(200, "GET", "/v1/voice/today", nil)
	backs, _ := today["back"].([]any)
	week, _ := today["last_week"].(map[string]any)
	if len(backs) != 1 || backs[0].(map[string]any)["id"] != acme["id"] || week == nil || week["notes"] != 2.0 ||
		week["about"].(map[string]any)["customer"] != 1.0 || week["about"].(map[string]any)["product"] != 1.0 {
		t.Fatalf("today's notes: %v", today)
	}
	if got := owner.must(200, "GET", "/v1/voice/today?day=2026-12-15", nil); got["last_week"] != nil || len(got["back"].([]any)) != 0 {
		t.Errorf("a Tuesday: %v", got)
	}
	owner.must(400, "GET", "/v1/voice/today?day=2027-01-30", nil)
	if got := owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 90, "bring_back": false}); got["bring_back"] != false {
		t.Errorf("bring back off: %v", got)
	}
	if got := owner.must(200, "GET", "/v1/voice/today", nil); len(got["back"].([]any)) != 0 || got["last_week"] == nil {
		t.Errorf("not brought back: %v", got)
	}
	w.srv.SetPreviewClock(nil)
	// Made into something: the words read as said, keeping the note; the
	// note stays.
	made := owner.must(201, "POST", "/v1/voice/commands/"+acme["id"].(string)+"/make", map[string]any{"words": "Acme Ltd owes 5,000 for bread"})
	if made["from_note"] != acme["id"] || made["state"] == "note" || made["id"] == acme["id"] {
		t.Fatalf("made from a note: %v", made)
	}
	if got := owner.must(200, "GET", "/v1/voice/commands?from_note="+acme["id"].(string), nil)["commands"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != made["id"] {
		t.Fatalf("what the note made: %v", got)
	}
	if v := owner.voiceEnded(t, uuid.MustParse(acme["id"].(string))); v["state"] != "note" {
		t.Errorf("the note stays: %v", v)
	}
	owner.must(409, "POST", "/v1/voice/commands/"+gen.String()+"/make", map[string]any{"words": "Acme Ltd owes 5,000"})
	owner.must(400, "POST", "/v1/voice/commands/"+acme["id"].(string)+"/make", map[string]any{"words": " "})
	viewer.must(404, "POST", "/v1/voice/commands/"+acme["id"].(string)+"/make", map[string]any{"words": "Acme Ltd owes 5,000"})
}

// VF1 vf-made-kept: a reading that made a sale and then ended unsorted (an
// error, a deadline, a question after the record) keeps the sale with it:
// Undo is offered, and reading it again (Change the words, an answer)
// lets the first sale go before anything is made, never a second sale.
func TestVoiceMadeThenUnsortedNeverMadeTwice(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	withStock(w.world)
	owner := w.tenant(t, "Ada's Kitchen", "ada@made.test")
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: "sold 2 bread 3000 cash"}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Bread", "quantity": 40, "unit": "piece", "price_kobo": 150000}, "Idempotency-Key", "bread")
	sales := func() (live, undone int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE undone_at IS NULL), count(*) FILTER (WHERE undone_at IS NOT NULL) FROM stock_sales`).Scan(&live, &undone); err != nil {
			t.Fatal(err)
		}
		return
	}
	id := uuid.New()
	owner.voiceSay(t, id, voice.TestOgg(2, 77), time.Now())
	if v := owner.voiceEnded(t, id); v["state"] != "recorded" || v["made_kind"] != "sale" {
		t.Fatalf("sale by voice: %v", v)
	}
	// As a reading ends when it fails after the sale was made: unsorted,
	// the sale kept with it.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET state = 'unsorted', reason = 'Not finished: check whether it was recorded' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if v := owner.voiceEnded(t, id); v["can_undo"] != true || v["made_kind"] != "sale" {
		t.Fatalf("unsorted with its sale: Undo offered: %v", v)
	}
	// Change the words: the first sale let go, one sale made.
	if v := owner.must(200, "POST", "/v1/voice/commands/"+id.String()+"/text", map[string]any{"words": "sold 2 bread 3000 cash"}); v["state"] != "recorded" {
		t.Fatalf("read again: %v", v)
	}
	if live, undone := sales(); live != 1 || undone != 1 {
		t.Fatalf("after reading again: %d sales live, %d undone; want 1 and 1", live, undone)
	}
}

// VF2 vf-allow-delete: deleting a note does not give its minutes back,
// nor its place in the day's count: the next recording over the month is
// kept unsorted, and Settings still shows the minutes used.
func TestVoiceDeletedNoteStaysUsed(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada's Kitchen", "ada@deleted.test")
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: "note rice is going up next week"}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	tenant := tenantID(t, owner)
	if err := w.env.Store.SetLimits(ctx, tenant, map[string]any{"voice_minutes_monthly": 1}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(tenant)
	note := uuid.New()
	owner.voiceSay(t, note, voice.TestOgg(2, 81), time.Now())
	if v := owner.voiceEnded(t, note); v["state"] != "note" {
		t.Fatalf("a note: %v", v)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET seconds = 59 WHERE id = $1`, note); err != nil {
		t.Fatal(err)
	}
	owner.must(204, "DELETE", "/v1/voice/commands/"+note.String(), nil)
	if m := owner.must(200, "GET", "/v1/voice/settings", nil)["month"].(map[string]any); m["seconds"].(float64) < 59 || m["commands"].(float64) != 1 {
		t.Fatalf("the month after deleting: %v", m)
	}
	next := uuid.New()
	if code, got := owner.voiceSay(t, next, voice.TestOgg(2, 82), time.Now()); code != 202 || got["state"] != "unsorted" || !strings.Contains(got["reason"].(string), "this month's voice") {
		t.Fatalf("the next one, over the month: %d %v", code, got)
	}
	// Review of VF2: one kept over, then deleted, still holds its place in
	// the day's recordings kept over the allowance.
	user := userID(t, owner)
	if n, err := w.srv.VoiceOverToday(ctx, tenant, user); err != nil || n != 1 {
		t.Fatalf("kept over today: %d %v", n, err)
	}
	owner.must(200, "POST", "/v1/voice/commands/"+next.String()+"/nothing", nil)
	owner.must(204, "DELETE", "/v1/voice/commands/"+next.String(), nil)
	if n, err := w.srv.VoiceOverToday(ctx, tenant, user); err != nil || n != 1 {
		t.Fatalf("kept over today, after deleting it: %d %v", n, err)
	}
}

// VF2 vf-made-count: a record made from a note (Make it into something)
// has no recording: it is not a voice note of the day or the month.
func TestVoiceMadeFromNoteNotCounted(t *testing.T) {
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada's Kitchen", "ada@makecount.test")
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: "note diesel is now 1,200 a litre"}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	note := uuid.New()
	owner.voiceSay(t, note, voice.TestOgg(2, 91), time.Now())
	if v := owner.voiceEnded(t, note); v["state"] != "note" {
		t.Fatalf("a note: %v", v)
	}
	for i := range 3 {
		made := owner.must(201, "POST", "/v1/voice/commands/"+note.String()+"/make", map[string]any{"words": "spent " + strconv.Itoa(i+1) + "k on diesel"})
		owner.voiceEnded(t, uuid.MustParse(made["id"].(string)))
	}
	if m := owner.must(200, "GET", "/v1/voice/settings", nil)["month"].(map[string]any); m["commands"].(float64) != 1 {
		t.Fatalf("voice notes this month: %v; want 1, the note", m)
	}
}

// VF3 vf-store-first: a command is made only once its recording is kept.
// Storage failing leaves no command (the app keeps the recording and
// sends it again); the same recording sent again while the first is still
// being stored, the first having made the command meanwhile, gets that
// command back, never "someone else's", and its own copy is let go.
func TestVoiceStoredBeforeTheCommand(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	store := newProjectStorage(t)
	w.srv.Media = store.service()
	owner := w.tenant(t, "Ada's Kitchen", "ada@storefirst.test")
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Text: "note the freezer is noisy"}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	commands := func(id uuid.UUID) int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_commands WHERE id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	files := func() int {
		t.Helper()
		store.mu.Lock()
		defer store.mu.Unlock()
		return len(store.files)
	}
	// Storage refuses: an error, and no command.
	project := ""
	store.onPut = func(p string) { project = p }
	warm := uuid.New()
	owner.voiceSay(t, warm, voice.TestOgg(2, 95), time.Now())
	owner.voiceEnded(t, warm)
	store.onPut = nil
	before := files()
	store.mu.Lock()
	store.refuse = project
	store.mu.Unlock()
	id := uuid.New()
	if code, got := owner.voiceSay(t, id, voice.TestOgg(2, 96), time.Now()); code < 500 {
		t.Fatalf("storage refusing: %d %v; want a server error, kept on the phone", code, got)
	}
	if n := commands(id); n != 0 {
		t.Fatalf("a command with no recording: %d", n)
	}
	store.mu.Lock()
	store.refuse = ""
	store.mu.Unlock()
	if code, got := owner.voiceSay(t, id, voice.TestOgg(2, 96), time.Now()); code != 202 || got["has_recording"] != true {
		t.Fatalf("sent again: %d %v", code, got)
	}
	// The same recording made into a command by another upload while this
	// one was storing: that command, and this copy let go.
	user, tenant := userID(t, owner), tenantID(t, owner)
	other := uuid.New()
	store.onPut = func(string) {
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, said_at, state) VALUES ($1, $2, $3, now(), 'unsorted')`, other, tenant, user); err != nil {
			t.Error(err)
		}
	}
	code, got := owner.voiceSay(t, other, voice.TestOgg(2, 97), time.Now())
	store.onPut = nil
	if code != 202 || got["id"] != other.String() {
		t.Fatalf("made meanwhile: %d %v; want 202 and that command", code, got)
	}
	if n := files(); n != before+1 {
		t.Errorf("files kept: %d, want %d (the copy let go)", n, before+1)
	}
}

// VF7 vf-keep-parts: saving Settings › Voice moves no recording's keeping
// time unless the keeping time changed; when it does, a recording of
// several things counts from the last of them sorted.
func TestVoiceSettingsKeepPartsKept(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	owner := w.tenant(t, "Ada's Kitchen", "ada@keepparts.test")
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Text: "x"}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	user, tenant := userID(t, owner), tenantID(t, owner)
	first, part := uuid.New(), uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, said_at, received_at, state, audio_path, audio_until, part, parts)
		VALUES ($1, $2, $3, now() - interval '80 days', now() - interval '80 days', 'recorded', 'voice/x.m4a', now() + interval '90 days', 1, 2)`, first, tenant, user); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, said_at, received_at, state, part_of, part, parts, sorted_at)
		VALUES ($1, $2, $3, now() - interval '80 days', now() - interval '80 days', 'recorded', $4, 2, 2, now())`, part, tenant, user, first); err != nil {
		t.Fatal(err)
	}
	daysLeft := func() int {
		t.Helper()
		var d int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT round(extract(epoch FROM audio_until - now()) / 86400)::int FROM voice_commands WHERE id = $1`, first).Scan(&d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	// Another setting saved: kept 90 days from today still.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"remind_evening": false})
	if d := daysLeft(); d != 90 {
		t.Fatalf("after turning the evening reminder off: kept %d more days, want 90", d)
	}
	// The keeping time changed: from the last thing sorted, today.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"keep_days": 365})
	if d := daysLeft(); d != 365 {
		t.Fatalf("kept a year: %d more days, want 365", d)
	}
}
