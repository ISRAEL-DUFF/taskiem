package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ops"
)

// voiceKept is what is measured of a command, straight from the table.
type voiceKept struct {
	came                          string
	right                         bool
	sent, wait, heard, read, show *int
}

func (g *voiceRig) kept(t *testing.T, id string) voiceKept {
	t.Helper()
	var k voiceKept
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), `SELECT coalesce(came_to, ''), put_right, sent_ms, wait_ms, heard_ms, read_ms, shown_ms FROM voice_commands WHERE id = $1`, id).
		Scan(&k.came, &k.right, &k.sent, &k.wait, &k.heard, &k.read, &k.show); err != nil {
		t.Fatal(err)
	}
	return k
}

// TestVoiceMeasures: what each thing said first came to, whether it was
// put right or undone, and how long each part took, are kept as numbers;
// the app's own times once, from who said it only (voice.md §50, VT11).
func TestVoiceMeasures(t *testing.T) {
	g := newVoiceRig(t, "Ada's Shop", "ada@measure.test")
	o := g.owner
	id := func(v map[string]any) string { return v["id"].(string) }

	sold := g.say(t, o, "sold 2 bread 1000")
	k := g.kept(t, id(sold))
	if k.came != "recorded" || k.right || k.wait == nil || k.heard == nil || k.read == nil || k.sent != nil || k.show != nil {
		t.Fatalf("a sale: %+v (%v)", k, sold["state"])
	}
	shown := "/v1/voice/commands/" + id(sold) + "/shown"
	for _, bad := range []map[string]any{{"sent_ms": -1, "shown_ms": 5}, {"sent_ms": 500, "shown_ms": 400}, {"sent_ms": 1, "shown_ms": 600001}} {
		o.must(400, "POST", shown, bad)
	}
	other := g.w.tenant(t, "Bola's Shop", "bola@measure.test")
	other.must(204, "POST", shown, map[string]any{"sent_ms": 9, "shown_ms": 9})
	if k = g.kept(t, id(sold)); k.show != nil {
		t.Fatalf("another business timed it: %+v", k)
	}
	o.must(204, "POST", shown, map[string]any{"sent_ms": 400, "shown_ms": 2100})
	o.must(204, "POST", shown, map[string]any{"sent_ms": 1, "shown_ms": 2})
	if k = g.kept(t, id(sold)); *k.sent != 400 || *k.show != 2100 {
		t.Fatalf("the first said counts: %d %d", *k.sent, *k.show)
	}

	// Undone by a tap.
	spent := g.say(t, o, "spent 2000 on fuel")
	o.must(200, "POST", "/v1/voice/commands/"+id(spent)+"/undo", nil)
	if k = g.kept(t, id(spent)); k.came != "recorded" || k.right {
		t.Errorf("undone: %+v", k)
	}

	// Asked, then answered: it was still asked.
	asked := g.say(t, o, "sold 3 bags of rice")
	if k = g.kept(t, id(asked)); k.came != "asked" {
		t.Fatalf("asked: %+v (%v)", k, asked)
	}
	read := *k.read
	o.must(200, "POST", "/v1/voice/commands/"+id(asked)+"/answer", map[string]any{"value": "500000"})
	if k = g.kept(t, id(asked)); k.came != "asked" || k.right || *k.read != read {
		t.Fatalf("answered: %+v", k)
	}

	// Nothing heard; heard and not understood; its words put right.
	if k = g.kept(t, id(g.say(t, o, ""))); k.came != "not_heard" || k.read != nil {
		t.Errorf("nothing heard: %+v", k)
	}
	lost := g.say(t, o, "purple the seven whatever")
	if k = g.kept(t, id(lost)); k.came != "not_read" && k.came != "note" {
		t.Errorf("not understood: %+v (%v)", k, lost)
	}
	o.must(200, "POST", "/v1/voice/commands/"+id(lost)+"/text", map[string]any{"words": "sold 1 bread 500"})
	if n := g.kept(t, id(lost)); n.came != k.came || !n.right {
		t.Errorf("put right by hand: %+v", n)
	}

	// "No, it was 3": the first one is put right, not undone.
	wrong := g.say(t, o, "sold 2 buns 1000")
	fix := g.say(t, o, "no, it was 3 buns")
	if fix["state"] == "waiting" {
		o.must(200, "POST", "/v1/voice/commands/"+id(fix)+"/answer", map[string]any{"value": "yes"})
	}
	if k = g.kept(t, id(wrong)); !k.right {
		t.Errorf("put right by saying so: %+v (%v)", k, fix)
	}

	// Two things at once: each came to something, the recording has the times.
	two := g.say(t, o, "sold 1 bread 500 and I spent 2000 on fuel")
	parts := waitParts(t, o, uuid.MustParse(id(two)), 2)
	for _, p := range parts {
		pid := id(p)
		if k = g.kept(t, pid); k.came != "recorded" || (pid == id(two)) != (k.read != nil) {
			t.Errorf("part %s: %+v", pid, k)
		}
	}
}

// TestOpsVoice: the operator console's Voice page counts across
// businesses, by area and language, with the middle and the slowest in 20
// of each part, and has no word, name or figure of anyone's. Operators
// only.
func TestOpsVoice(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	owner := w.tenant(t, "Ada's Secret Shop", "ada@opsvoice.test")
	bola := w.tenant(t, "Bola's Shop", "bola@opsvoice.test")
	_, key := enrolOperator(t, w, "ops@taskiem.test")
	c := opsSignIn(t, w, key, 200)
	empty := c.must(200, "GET", "/v1/ops/voice", nil)
	if empty["days"] != 30.0 || empty["target_ms"] != 3000.0 || len(empty["places"].([]any)) != 0 || len(empty["areas"].([]any)) != 0 {
		t.Fatalf("nothing said yet: %v", empty)
	}
	if st, _ := owner.do("GET", "/v1/ops/voice", nil); st != 401 {
		t.Errorf("a business's session on the Voice page: %d", st)
	}

	put := func(cl *client, channel, state, came, action, language string, right bool, seconds, shown int, ago time.Duration) {
		t.Helper()
		me := cl.must(200, "GET", "/v1/me", nil)
		var sent, show any
		if shown > 0 {
			sent, show = 100, shown
		}
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_at, received_at, seconds, state, came_to, action, language, put_right,
				sent_ms, wait_ms, heard_ms, read_ms, shown_ms, line)
			VALUES ($1, $2, $3, $4, now(), now() - $5::interval, $6, $7, $8, nullif($9, ''), nullif($10, ''), $11, $12, 10, 200, 50, $13, 'Sale to Musa')`,
			uuid.New(), me["tenant_id"], me["user"].(map[string]any)["id"], channel, ago, seconds, state, came, action, language, right, sent, show); err != nil {
			t.Fatal(err)
		}
	}
	// 20 short ones on the phone, 1,000 to 2,900 ms; a long one on the web.
	for i := range 20 {
		put(owner, "app", "recorded", "recorded", "sales.sell", "en", false, 5, 1000+100*i, time.Hour)
	}
	put(bola, "web", "undone", "recorded", "stock.add", "pcm", false, 30, 9000, time.Hour)
	put(bola, "web", "undone", "asked", "sales.sell", "pcm", true, 5, 0, time.Hour)
	put(bola, "whatsapp", "unsorted", "not_heard", "", "", false, 5, 0, time.Hour)
	put(bola, "whatsapp", "unsorted", "not_read", "", "en", false, 5, 0, time.Hour)
	put(bola, "app", "recorded", "recorded", "sales.sell", "en", false, 5, 5000, 40*24*time.Hour)

	got := c.must(200, "GET", "/v1/ops/voice?days=30", nil)
	if got["businesses"] != 2.0 || got["people"] != 2.0 {
		t.Errorf("who used it: %v %v", got["businesses"], got["people"])
	}
	row := func(list, by, name string) map[string]any {
		t.Helper()
		for _, x := range got[list].([]any) {
			if m := x.(map[string]any); m[by] == name {
				return m
			}
		}
		t.Fatalf("%s has no %q: %v", list, name, got[list])
		return nil
	}
	short := row("places", "place", "short")
	if tot := short["total"].(map[string]any); short["said"] != 21.0 || short["timed"] != 20.0 || tot["mid"] != 1900.0 || tot["slow"] != 2800.0 {
		t.Errorf("short: %v", short)
	}
	if s := short["showing"].(map[string]any); s["mid"] != 1540.0 {
		t.Errorf("showing is what is left: %v", s)
	}
	// Too few for a slowest in 20; a chat tells nothing of its own times.
	if web := row("places", "place", "web")["total"].(map[string]any); web["mid"] != 9000.0 || web["slow"] != nil {
		t.Errorf("web: %v", web)
	}
	if chat := row("places", "place", "chat"); chat["total"].(map[string]any)["mid"] != nil || chat["hearing"].(map[string]any)["mid"] != 200.0 {
		t.Errorf("chat: %v", chat)
	}
	if a := row("areas", "name", "Sales"); a["said"] != 21.0 || a["recorded"] != 20.0 || a["asked"] != 1.0 || a["put_right"] != 1.0 || a["undone"] != 0.0 {
		t.Errorf("sales: %v", a)
	}
	if a := row("areas", "name", "Stock"); a["undone"] != 1.0 {
		t.Errorf("stock: %v", a)
	}
	if a := row("areas", "name", "Not understood"); a["not_heard"] != 1.0 || a["not_read"] != 1.0 {
		t.Errorf("not understood: %v", a)
	}
	if l := row("languages", "name", "Nigerian Pidgin"); l["said"] != 2.0 {
		t.Errorf("pidgin: %v", l)
	}
	row("languages", "name", "Not known")
	if tot := got["total"].(map[string]any); tot["said"] != 24.0 {
		t.Errorf("total: %v", tot)
	}
	// The older one counts over 90 days; more than 90 is 90.
	if all := c.must(200, "GET", "/v1/ops/voice?days=4000", nil); all["days"] != 90.0 || all["total"].(map[string]any)["said"] != 25.0 {
		t.Errorf("90 days: %v %v", all["days"], all["total"])
	}
	raw, _ := json.Marshal(got)
	for _, secret := range []string{"Musa", "Ada", "Bola", "@"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("the page has %q: %s", secret, raw)
		}
	}
	// Looking is recorded, as every page of the console.
	seen := false
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit_log WHERE tenant_id = $1 AND action = 'ops.view' AND target LIKE '%/ops/voice')`, ops.PlatformChain).Scan(&seen); err != nil {
		t.Fatal(err)
	}
	if !seen {
		t.Error("the view is not in the platform chain")
	}
}
