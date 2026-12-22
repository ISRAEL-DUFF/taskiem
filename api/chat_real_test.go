package api_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/xenibase"
	"github.com/israel-duff/taskiem/connectors/xenibase/xenibasetest"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/sender"
)

// The real-message suite (docs/spec/chat-understanding-plan.md, PR 1):
// messages people sent, sent through the Taskiem chat exactly as the app
// sends them, the whole of the chat's reading (taskiemRun, waCommand), to
// a business with invoices, the debtor book, stock and suppliers. Kept in
// evals/understanding/chat/real.jsonl, one case a line.
//
// It runs two ways here: with the model's recorded answers (each turn's
// model, given only when the chat asks; a turn the chat should not ask
// about has none, and asking then fails), and with no model at all (each
// turn's rules, where the case says what the rules alone should do).
// tools/aieval -mode messages runs the same cases against the real model.
//
// A case marked open (rules_open with no model, where that differs) is
// one the chat gets wrong today: it is run, its
// failures logged, not failed; once it passes it fails, to be marked
// done.

type realCase struct {
	ID   string `json:"id"`
	From string `json:"from"`
	Open string `json:"open,omitempty"`
	// RulesOpen is open with no model, when that differs.
	RulesOpen string `json:"rules_open,omitempty"`
	// Scripted cases test the chat's own handling of a given answer (its
	// window, a number only Taskiem said): skipped with the real model.
	Scripted bool `json:"scripted,omitempty"`
	// RealOnly cases have no recorded answer: run with the real model
	// only (TASKIEM_REAL_MODEL), what it does with everyday words checked.
	RealOnly bool `json:"real_only,omitempty"`
	// RealOpen is open with the real model only, when that differs.
	RealOpen string `json:"real_open,omitempty"`
	// Role is the sender's (admin when not said): "owner" for what only
	// those who may pay can do (airtime, a payment).
	Role  string     `json:"role,omitempty"`
	Turns []realTurn `json:"turns"`
}

type realTurn struct {
	Say   string     `json:"say"`
	Model *realModel `json:"model,omitempty"`
	Want  *realWant  `json:"want,omitempty"`
	Rules *realWant  `json:"rules,omitempty"`
}

// realModel is the model's answer, as understand.ParseWith reads it.
type realModel struct {
	Kind    string            `json:"kind"`
	ID      string            `json:"id,omitempty"`
	Values  map[string]string `json:"values,omitempty"`
	Command string            `json:"command,omitempty"`
	Reply   string            `json:"reply,omitempty"`
}

// realWant is what the chat should answer: words it has and lacks, the
// kinds of its messages (a card's kind), and whether it asked the model.
type realWant struct {
	Has   []string `json:"has,omitempty"`
	Lacks []string `json:"lacks,omitempty"`
	Kinds []string `json:"kinds,omitempty"`
	Model *bool    `json:"model,omitempty"`
	// EarlierHas and EarlierLacks: words the earlier messages given to the
	// model must hold, and must not (PR 2, the conversation).
	EarlierHas   []string `json:"earlier_has,omitempty"`
	EarlierLacks []string `json:"earlier_lacks,omitempty"`
}

func loadRealCases(t *testing.T) []realCase {
	t.Helper()
	f, err := os.Open("../evals/understanding/chat/real.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var cases []realCase
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		var c realCase
		d := json.NewDecoder(strings.NewReader(line))
		d.DisallowUnknownFields()
		if err := d.Decode(&c); err != nil {
			t.Fatalf("real.jsonl line %d: %v", n, err)
		}
		if c.ID == "" || len(c.Turns) == 0 || seen[c.ID] {
			t.Fatalf("real.jsonl line %d: no id, no turns, or the id %q twice", n, c.ID)
		}
		seen[c.ID] = true
		cases = append(cases, c)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return cases
}

// realWorld is the suite's business: Ada Foods, with invoices (ispend
// sent one by email only, as the tester's), stock (rice, indomie) and a
// supplier.
type realWorld struct {
	*billsWorld
	model *realFake
}

// realFake answers the chat's question about a message with the turn's
// recorded answer, and notes that it was asked.
type realFake struct {
	// real, when set (TASKIEM_REAL_MODEL), answers instead of the recorded
	// answer: the whole chat with the real model (realModelProvider).
	real  ai.Provider
	turn  *realTurn
	asked []string
	// earlier is what the last request held as earlier messages.
	earlier string
}

func (f *realFake) respond(req ai.Request) (*ai.Response, error) {
	p := ai.PromptText(req)
	msg := ""
	if i, j := strings.Index(p, "<message>\n"), strings.Index(p, "\n</message>"); i >= 0 && j > i {
		msg = p[i+len("<message>\n") : j]
	}
	f.asked = append(f.asked, msg)
	f.earlier = ""
	if i, j := strings.Index(p, "<earlier>\n"), strings.Index(p, "\n</earlier>"); i >= 0 && j > i {
		f.earlier = p[i+len("<earlier>\n") : j]
	}
	if f.real != nil {
		return f.real.Complete(context.Background(), req)
	}
	m := f.turn.Model
	if m == nil {
		return &ai.Response{Text: `{"kind":"cannot","reply":"(no recorded answer)"}`}, nil
	}
	out := map[string]any{"kind": m.Kind, "id": m.ID, "command": m.Command, "reply": m.Reply}
	var values []map[string]string
	for k, v := range m.Values {
		values = append(values, map[string]string{"field": k, "value": v})
	}
	out["values"] = values
	b, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	return &ai.Response{Text: string(b)}, nil
}

// realModelProvider is the real model, when TASKIEM_REAL_MODEL is set:
// the provider TASKIEM_AI_* describe (for OpenRouter, TASKIEM_AI_PROVIDER
// selfhosted, TASKIEM_AI_BASE_URL https://openrouter.ai/api/v1,
// TASKIEM_AI_MODEL anthropic/claude-opus-5.5). Its answers are not
// recorded: each case's wants are checked against what the model does.
// nil otherwise: the recorded answers.
func realModelProvider(t *testing.T) ai.Provider {
	t.Helper()
	if os.Getenv("TASKIEM_REAL_MODEL") == "" {
		return nil
	}
	cfg, err := ai.ConfigFromEnv(os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	p, err := ai.New(cfg)
	if err != nil || p == nil {
		t.Fatalf("TASKIEM_REAL_MODEL: no provider (%v)", err)
	}
	return p
}

func newRealWorld(t *testing.T, withModel bool) *realWorld {
	t.Helper()
	w := newBillsWorld(t, "Ada Foods")
	pg := xenibasetest.New(t)
	pg.AddToken(xenibasetest.Token{Secret: tablesPlatformToken, Name: "platform", Scopes: []string{"read", "write", "admin"}, ExpiresAt: time.Now().Add(365 * 24 * time.Hour)})
	if err := w.env.Registry.Register(xenibase.New(xenibase.Options{BaseURL: pg.URL})); err != nil {
		t.Fatal(err)
	}
	w.srv.Tables = &datatables.Service{Pool: w.env.DB.App, Vault: w.env.Vault, Egress: w.env.Egress, Logger: w.srv.Logger,
		Platform: datatables.Platform{URL: pg.URL, Token: tablesPlatformToken, Org: pg.OrgID}, ConnectorURL: pg.URL, PollInterval: time.Millisecond}
	withStock(w.world)
	withPurchases(w.world)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	rw := &realWorld{billsWorld: w}
	if withModel {
		rw.model = &realFake{real: realModelProvider(t)}
		w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: &ai.Fake{Respond: rw.model.respond}}
	} else {
		w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}}
	}
	owner := w.owner
	owner.must(200, "POST", "/v1/stock/setup", nil)
	for _, it := range []map[string]any{
		{"name": "Rice", "quantity": 40, "unit": "bag", "price_kobo": 1500000},
		{"name": "Indomie", "quantity": 25, "unit": "carton", "price_kobo": 850000},
	} {
		owner.must(201, "POST", "/v1/stock/items", it, "Idempotency-Key", it["name"].(string))
	}
	owner.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote Depot", "phone": "+2348031234567"})
	// A group of saved things (a Smarto): Israel's phone and his shop.
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "israel", "title": "Israel", "details": map[string]any{"phone": "08035550123"}})
	owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "israel",
		"saved": map[string]any{"kind": "place", "name": "israel", "title": "Israel's shop", "details": map[string]any{"line": "4 Allen Avenue", "area": "Ikeja"}}})
	// Payees: @chidi, one account; @mum, a group of two (asked which).
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Guaranty Trust Bank", "code": "058"}, {"name": "Access Bank", "code": "044"}, {"name": "OPay", "code": "999992"}}, nil
	}
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "chidi", "title": "Chidi Okeke", "bank_name": "Guaranty Trust Bank", "account_number": "0123456789"})
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "mum", "title": "Mum", "bank_name": "OPay", "account_number": "8012345678"})
	owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "mum", "saved": map[string]any{"name": "mum", "title": "Mum", "bank_name": "Access Bank", "account_number": "2222222222"}})
	// The tester's: ispend sent an invoice by email only.
	x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "ispend", "email": "pay@ispend.test"},
		"amount_kobo": 1680000, "description": "Ear cleaner"})
	owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil)
	return rw
}

// realSaid is what the chat answered one message: its words and the kinds
// of its messages.
type realSaid struct {
	words string
	kinds []string
}

func (w *realWorld) send(t *testing.T, c *client, text string) realSaid {
	t.Helper()
	var got realSaid
	var words []string
	for _, x := range c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any) {
		m := x.(map[string]any)
		if m["inbound"] == true {
			continue
		}
		k, _ := m["kind"].(string)
		got.kinds = append(got.kinds, k)
		s, _ := m["text"].(string)
		words = append(words, s)
	}
	got.words = strings.Join(words, "\n")
	return got
}

// check answers what a reply gets wrong, "" when nothing; earlier is
// what the model was given as earlier messages.
func (want *realWant) check(got realSaid, asked bool, earlier string) string {
	var wrong []string
	for _, h := range want.EarlierHas {
		if !strings.Contains(earlier, h) {
			wrong = append(wrong, fmt.Sprintf("earlier lacks %q (earlier %q)", h, earlier))
		}
	}
	for _, l := range want.EarlierLacks {
		if strings.Contains(earlier, l) {
			wrong = append(wrong, fmt.Sprintf("earlier has %q", l))
		}
	}
	// With the real model, words are matched whatever their capitals: it
	// keeps the person's ("fried rice"), the recorded answers capitalise.
	contains := strings.Contains
	if os.Getenv("TASKIEM_REAL_MODEL") != "" {
		contains = func(a, b string) bool { return strings.Contains(strings.ToLower(a), strings.ToLower(b)) }
	}
	for _, h := range want.Has {
		if !contains(got.words, h) {
			wrong = append(wrong, fmt.Sprintf("lacks %q", h))
		}
	}
	for _, l := range want.Lacks {
		if contains(got.words, l) {
			wrong = append(wrong, fmt.Sprintf("has %q", l))
		}
	}
	for _, k := range want.Kinds {
		found := false
		for _, g := range got.kinds {
			found = found || g == k
		}
		if !found {
			wrong = append(wrong, fmt.Sprintf("no %q message (kinds %v)", k, got.kinds))
		}
	}
	if want.Model != nil && *want.Model != asked {
		if asked {
			wrong = append(wrong, "asked the model")
		} else {
			wrong = append(wrong, "did not ask the model")
		}
	}
	if len(wrong) == 0 {
		return ""
	}
	return strings.Join(wrong, "; ")
}

func TestChatRealMessages(t *testing.T) {
	cases := loadRealCases(t)
	for _, mode := range []struct {
		name  string
		model bool
	}{{"model", true}, {"rules", false}} {
		t.Run(mode.name, func(t *testing.T) {
			w := newRealWorld(t, mode.model)
			passed, opened := 0, 0
			real := mode.model && os.Getenv("TASKIEM_REAL_MODEL") != ""
			for i, c := range cases {
				if real && c.Scripted || !real && c.RealOnly {
					continue
				}
				// TASKIEM_REAL_CASES: only the cases whose ids start so
				// (a comma list), to look at one again.
				if only := os.Getenv("TASKIEM_REAL_CASES"); only != "" && !slices.ContainsFunc(strings.Split(only, ","), func(p string) bool { return strings.HasPrefix(c.ID, p) }) {
					continue
				}
				// Each case in a chat of its own: a member of its own, so
				// one case's waiting question or the chat's hourly limit
				// never reaches the next.
				role := c.Role
				if role == "" {
					role = "admin"
				}
				by := addMember(t, w.world, w.owner, fmt.Sprintf("real%d%s", i, mode.name), role)
				var wrong []string
				checked := false
				for n := range c.Turns {
					turn := &c.Turns[n]
					want := turn.Want
					if !mode.model {
						want = turn.Rules
					}
					asked := 0
					if w.model != nil {
						w.model.turn = turn
						asked = len(w.model.asked)
					}
					got := w.send(t, by, turn.Say)
					if w.model != nil && turn.Model != nil && len(w.model.asked) == asked && want != nil && want.Model == nil {
						// A recorded answer the chat never asked for: the
						// case expects the model to read it.
						wrong = append(wrong, fmt.Sprintf("turn %d %q: did not ask the model", n+1, turn.Say))
					}
					if want == nil {
						continue
					}
					checked = true
					earlier := ""
					if w.model != nil && len(w.model.asked) > asked {
						earlier = w.model.earlier
					}
					if w := want.check(got, w.model != nil && len(w.model.asked) > asked, earlier); w != "" {
						wrong = append(wrong, fmt.Sprintf("turn %d %q: %s; got %q", n+1, turn.Say, w, got.words))
					}
				}
				open := c.Open
				if !mode.model && c.RulesOpen != "" {
					open = c.RulesOpen
				}
				if real && c.RealOpen != "" {
					open = c.RealOpen
				}
				switch {
				case !checked:
				case open != "" && len(wrong) == 0:
					t.Errorf("%s: passes now; mark it done (remove open)", c.ID)
				case open != "":
					opened++
					t.Logf("open %s (%s): %s", c.ID, open, strings.Join(wrong, "\n\t"))
				case len(wrong) > 0:
					t.Errorf("%s: %s", c.ID, strings.Join(wrong, "\n\t"))
				default:
					passed++
				}
			}
			t.Logf("%d passed, %d open, of %d", passed, opened, len(cases))
		})
	}
}

// Your invoices in the chat with more than it lists: every one not paid
// counted and added up, however many; the late first, the longest late
// first; the rest counted, not shown.
func TestChatYourInvoicesCountsThemAll(t *testing.T) {
	w := newRealWorld(t, false)
	owner := w.owner
	for i := range 10 {
		body := map[string]any{"customer": map[string]any{"name": fmt.Sprintf("Customer %d", i), "email": fmt.Sprintf("c%d@invoices.test", i)},
			"amount_kobo": 100000, "description": "Rice"}
		if i == 7 {
			body["due_on"] = time.Now().AddDate(0, 0, -20).Format(time.DateOnly)
		}
		if i == 3 {
			body["due_on"] = time.Now().AddDate(0, 0, -2).Format(time.DateOnly)
		}
		x := owner.must(201, "POST", "/v1/invoices", body)
		owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil)
	}
	got := w.send(t, owner, "/invoices").words
	// ispend's (₦16,800) and the ten (₦1,000 each).
	if !strings.Contains(got, "Your invoices not paid yet: 11, ₦26,800 still due.") || !strings.Contains(got, "And 3 more on the Invoices page.") {
		t.Fatalf("counted: %q", got)
	}
	lines := strings.Split(got, "\n")
	if len(lines) < 3 || !strings.Contains(lines[1], "Customer 7") || !strings.Contains(lines[1], "late") || !strings.Contains(lines[2], "Customer 3") {
		t.Fatalf("the late first: %q", got)
	}
}

// The conversation given to the model is the channel's own: what was said
// in the app is never given with a WhatsApp message, and the other way
// round; signing out clears it (chat-understanding-plan.md, PR 2, chosen
// 18 December 2026).
func TestChatWindowIsTheChannelsOwn(t *testing.T) {
	w := newRealWorld(t, true)
	w.model.turn = &realTurn{}
	owner := addMember(t, w.world, w.owner, "window-admin", "admin")
	const on = "+2348010000941"
	w.bind(t, owner, on)
	w.send(t, owner, "the generator took 12,000 diesel this morning")
	w.waWorld.say(t, on, "our shop sign fell down in the rain today")

	asked := func(say func()) string {
		t.Helper()
		n := len(w.model.asked)
		say()
		if len(w.model.asked) == n {
			t.Fatal("the model was not asked")
		}
		return w.model.earlier
	}
	web := asked(func() { w.send(t, owner, "record that as money spent please") })
	if !strings.Contains(web, "generator took 12,000 diesel") || strings.Contains(web, "shop sign") {
		t.Fatalf("the app's: %q", web)
	}
	wa := asked(func() { w.waWorld.say(t, on, "record that as money spent please") })
	if !strings.Contains(wa, "shop sign fell down") || strings.Contains(wa, "generator") {
		t.Fatalf("WhatsApp's: %q", wa)
	}

	// Signed out, then in again: nothing said before is given.
	owner.must(204, "POST", "/v1/auth/logout", nil)
	again := w.login(t, "window-admin@acme.test", pw)
	if got := asked(func() { w.send(t, again, "record that as money spent please") }); got != "" {
		t.Fatalf("after signing out: %q", got)
	}
}

// The question under a card (chat-understanding-plan.md, PR 2), when the
// model cannot read what is typed (here, no longer there): words that do
// not fit are asked again, as before, never dropped with the values read.
func TestChatCardQuestionStaysWithoutTheModel(t *testing.T) {
	w := newRealWorld(t, true)
	by := addMember(t, w.world, w.owner, "card-admin", "admin")
	w.model.turn = &realTurn{Model: &realModel{Kind: "action", ID: "products.add", Values: map[string]string{"name": "Fried yam"}}}
	if got := w.send(t, by, "can you put a new product on my page called fried yam").words; !strings.Contains(got, "What's its price?") {
		t.Fatalf("asked: %q", got)
	}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}}
	if got := w.send(t, by, "it will be two thousand five hundred naira only").words; !strings.Contains(got, "Send an amount, like 12,000 or 12k.") {
		t.Fatalf("without the model: %q", got)
	}
	if got := w.send(t, by, "₦2,500").words; !strings.Contains(got, "Add a product: Fried yam, ₦2,500.") {
		t.Fatalf("answered after: %q", got)
	}
}

// Change on WhatsApp asks each question again with what was read, and
// "same" keeps it (review fix: never asked from nothing).
func TestChatChangeKeepsWhatWasRead(t *testing.T) {
	w := newRealWorld(t, true)
	by := addMember(t, w.world, w.owner, "change-admin", "admin")
	const on = "+2348010000942"
	w.bind(t, by, on)
	w.model.turn = &realTurn{Model: &realModel{Kind: "action", ID: "products.add", Values: map[string]string{"name": "Egg roll", "price": "500"}}}
	if got := w.waWorld.say(t, on, "can you put a new product on my page, egg roll for ₦500"); !strings.Contains(got, "Add a product: Egg roll, ₦500.") {
		t.Fatalf("read back: %q", got)
	}
	if got := w.waWorld.say(t, on, "change"); !strings.Contains(got, "Let's change it.") || !strings.Contains(got, "Now: Egg roll. Send *same* to keep it.") {
		t.Fatalf("change: %q", got)
	}
	if got := w.waWorld.say(t, on, "same"); !strings.Contains(got, "Now: ₦500. Send *same* to keep it.") {
		t.Fatalf("the name kept: %q", got)
	}
	if got := w.waWorld.say(t, on, "₦700"); !strings.Contains(got, "Add a product: Egg roll, ₦700.") {
		t.Fatalf("the price changed: %q", got)
	}
}
