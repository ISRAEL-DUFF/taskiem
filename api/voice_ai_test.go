//go:build e2e

package api_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/billing"
)

// What voice cannot read, read by the model (voice_ai.go; docs/spec/voice.md
// §48, VT9).

// voiceModel stands in for the model: what it answers for each sentence,
// and the sentences it was asked about.
type voiceModel struct {
	mu      sync.Mutex
	answers map[string]string
	asked   []string
	// others are questions put to it that are not voice's own.
	others int
	fail   error
}

// picks is the answer that picks an act, with its values: k, v, k, v.
func picks(id string, kv ...string) string {
	vals := []map[string]string{}
	for i := 0; i < len(kv); i += 2 {
		vals = append(vals, map[string]string{"name": kv[i], "value": kv[i+1]})
	}
	b, _ := json.Marshal(map[string]any{"id": id, "values": vals})
	return string(b)
}

func (m *voiceModel) fake() *ai.Fake {
	return &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		m.mu.Lock()
		defer m.mu.Unlock()
		p := req.Messages[0].Text
		said := strings.TrimSuffix(strings.TrimPrefix(p, "<said>\n"), "\n</said>")
		if said == p {
			m.others++
			return nil, errors.New("not voice's own question")
		}
		m.asked = append(m.asked, said)
		if m.fail != nil {
			return nil, m.fail
		}
		a, ok := m.answers[said]
		if !ok {
			a = `{"id":"","values":[]}`
		}
		return &ai.Response{Text: a, Usage: ai.Usage{InputTokens: 100, OutputTokens: 10}}, nil
	}}
}

func (m *voiceModel) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.asked)
}

func voiceAIRig(t *testing.T, email string, answers map[string]string) (*voiceRig, *voiceModel) {
	t.Helper()
	g := saidShop(t, email)
	m := &voiceModel{answers: answers}
	g.w.srv.AI = &api.AISettings{Provider: m.fake()}
	return g, m
}

// Each thing the model may pick is a command voice's own readers read: one
// they do not would end as if the model had not answered.
func TestVoiceActsAreRead(t *testing.T) {
	by := map[string][]api.VoiceAct{}
	for _, a := range api.VoiceActs() {
		w := "office"
		switch top, _, _ := strings.Cut(a.Does, "."); top {
		case "school":
			w = "school"
		case "orders", "riders":
			w = "orders"
		case "bookings":
			w = "bookings"
		}
		by[w] = append(by[w], a)
	}
	for w, acts := range by {
		t.Run(w, func(t *testing.T) {
			t.Parallel()
			say, _ := saidWorld(t, w, w+"@acts.test")
			for _, a := range acts {
				if a.Eg == "" {
					t.Errorf("%s: its example lacks a value", a.ID)
					continue
				}
				v := say(a.Eg)
				action, _ := v["action"].(string)
				if v["reason"] == "Not understood" || slices.Contains([]any{"note", "nothing"}, v["state"]) {
					t.Errorf("%s, %q, is not read: %v %q", a.ID, a.Eg, v["state"], saidText(v))
				}
				if top, _, _ := strings.Cut(a.Does, "."); api.VoiceAtOnce(a.Does) && action != a.Does {
					t.Errorf("%s (%s), %q, is read as another record: %s", a.ID, top, a.Eg, action)
				}
			}
		})
	}
}

// Nothing the model read is recorded before the person's Yes; the Yes does
// the one shown, without asking the model again; what was said is what is
// kept.
func TestVoiceAIShowsFirst(t *testing.T) {
	const said = "That Bisi matter never clear from my eye, five thousand naira still dey outside"
	const read = "That Bisi matter never clear from my eye, 5,000 naira still dey outside"
	g, m := voiceAIRig(t, "ai-first@voice.test", map[string]string{
		read: picks("owe", "who", "Bisi", "amount", "5000 naira"),
	})
	debts := func() int { return g.count(t, `SELECT count(*) FROM customer_invoices`) }
	before := debts()
	v := g.say(t, g.owner, said)
	if m.count() != 1 {
		t.Fatalf("the model was asked %d times: %q %v", m.count(), m.asked, v)
	}
	if v["state"] != "waiting" || v["made_id"] != nil || v["words"] != said || v["reason"] != "Check it was read right" ||
		!strings.Contains(saidText(v), "₦5,000") || !strings.Contains(saidText(v), "Bisi") {
		t.Fatalf("shown first: %q %v", m.asked, v)
	}
	if n := debts(); n != before {
		t.Fatalf("%d debts before the Yes", n-before)
	}
	v = g.answer(t, v, "yes")
	if v["state"] != "recorded" || v["words"] != said || v["action"] != "owe.add" {
		t.Fatalf("after the Yes: %v", v)
	}
	if n := debts(); n != before+1 || m.count() != 1 {
		t.Fatalf("%d debts, the model asked %d times", n-before, m.count())
	}
	if n := g.count(t, `SELECT count(*) FROM ai_interactions WHERE kind = 'voice' AND outcome = 'valid' AND total_tokens = 110 AND messages = '[]'::jsonb AND response IS NULL`); n != 1 {
		t.Fatalf("%d calls recorded, with no words", n)
	}
}

// What it left out is asked for, and the answer completes what it read:
// still shown before it is recorded, the model not asked again. Words put
// right by hand are read from the start.
func TestVoiceAIAsksForTheRest(t *testing.T) {
	const said = "That Bisi matter never clear from my eye since last week"
	g, m := voiceAIRig(t, "ai-rest@voice.test", map[string]string{
		said: picks("invoice", "who", "Bisi", "amount", "8,000"),
	})
	v := g.say(t, g.owner, said)
	if v["state"] != "unsorted" || v["ask"] != "amount" || m.count() != 1 || strings.Contains(saidText(v), "8,000") {
		t.Fatalf("no amount: %v", v)
	}
	id := v["id"].(string)
	g.owner.must(200, "POST", "/v1/voice/commands/"+id+"/answer", map[string]any{"words": "7,000"})
	v = g.owner.voiceEnded(t, uuid.MustParse(id))
	if v["state"] != "waiting" || v["made_id"] != nil || v["words"] != said || !strings.Contains(saidText(v), "₦7,000") || m.count() != 1 {
		t.Fatalf("answered: %v", v)
	}
	g.owner.must(200, "POST", "/v1/voice/commands/"+id+"/text", map[string]any{"words": "Bisi owes me 4,000"})
	v = g.owner.voiceEnded(t, uuid.MustParse(id))
	if v["words"] != "Bisi owes me 4,000" || v["action"] != "owe.add" || v["state"] != "recorded" || m.count() != 1 {
		t.Fatalf("put right by hand: %v", v)
	}
}

// An invoice it read is made only on the Yes, and then held, not sent;
// money out stops at the PIN, and a message at Send.
func TestVoiceAIHoldsWhatGoesOut(t *testing.T) {
	const bill, pay, chase = "That Bisi cake own, her paper na 20,000, make she see am", "The Dangote side dey cry for 30,000 settle them", "That Bisi matter make she just remember am"
	g, m := voiceAIRig(t, "ai-out@voice.test", map[string]string{
		bill:  picks("invoice", "who", "Bisi", "amount", "20,000", "what", "cake"),
		pay:   picks("pay", "who", "Dangote", "amount", "30,000"),
		chase: picks("owe_remind", "who", "Bisi"),
	})
	v := g.say(t, g.owner, bill)
	if v["state"] != "waiting" || v["made_id"] != nil || !strings.Contains(saidText(v), "₦20,000") {
		t.Fatalf("an invoice is shown first: %q %v", m.asked, v)
	}
	if v = g.answer(t, v, "yes"); v["state"] != "held" || v["made_kind"] != "invoice" {
		t.Fatalf("made, not sent: %v", v)
	}
	if v = g.say(t, g.owner, chase); v["state"] != "held" || v["made_id"] != nil {
		t.Fatalf("a reminder is held: %v", v)
	}
	v = g.say(t, g.owner, pay)
	if v["state"] != "ready_to_pay" && v["state"] != "unsorted" || v["action"] != "pay.person" {
		t.Fatalf("a payment: %q %v", m.asked, v)
	}
	if n := g.count(t, `SELECT count(*) FROM payments WHERE status NOT IN ('prepared', 'cancelled')`); n != 0 {
		t.Fatalf("%d payments went out", n)
	}
	if m.count() != 3 {
		t.Fatalf("the model was asked %d times: %q", m.count(), m.asked)
	}
}

// It is never asked about what voice's readers read, what is kept as a
// note by its own words, a word or two, or what someone else said; and
// when it is not there, or fails, or the plan has no AI, what was said ends
// as it did before.
func TestVoiceAIComesLast(t *testing.T) {
	g, m := voiceAIRig(t, "ai-last@voice.test", nil)
	for _, x := range []string{"sold 2 bags of rice for 90,000 cash", "how did we do today", "note that Bisi matter never clear from my eye", "Good morning o", "Hmm okay", "spent on diesel"} {
		if v := g.say(t, g.owner, x); m.count() != 0 {
			t.Errorf("%q: the model was asked: %v", x, v)
		}
	}
	const said = "That Bisi matter never clear from my eye, 5,000 naira still dey outside"
	m.answers = map[string]string{said: picks("owe", "who", "Bisi", "amount", "5000")}
	g.w.srv.AI = nil
	was := g.say(t, g.owner, said)
	same := func(why string, asked int) {
		t.Helper()
		v := g.say(t, g.owner, said)
		if v["state"] != was["state"] || v["line"] != was["line"] || v["reason"] != was["reason"] || m.count() != asked {
			t.Errorf("%s: %v, %v before; asked %d", why, v, was, m.count())
		}
	}
	g.w.srv.AI = &api.AISettings{Provider: m.fake()}
	m.fail = errors.New("the model is away")
	same("it fails", 1)
	m.fail = nil
	if v := g.say(t, g.owner, said); v["state"] != "waiting" || m.count() != 2 {
		t.Fatalf("asked again once it is back: %v", v)
	}
	// The month's AI spent.
	tenant := uuid.MustParse(g.owner.must(200, "GET", "/v1/me", nil)["tenant_id"].(string))
	if err := g.w.env.Store.SetLimits(t.Context(), tenant, map[string]any{"ai_monthly_tokens": int64(10)}, "operator"); err != nil {
		t.Fatal(err)
	}
	same("no more AI this month", 2)
	if err := g.w.env.Store.SetLimits(t.Context(), tenant, map[string]any{"ai_monthly_tokens": int64(1_000_000)}, "operator"); err != nil {
		t.Fatal(err)
	}
	if v := g.say(t, g.owner, said); m.count() != 3 {
		t.Fatalf("with AI left: %v", v)
	}
	// A plan without AI.
	cfg, err := billing.LoadConfig("../deploy/plans.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := billing.Store(t.Context(), g.w.env.DB.App, cfg, "test"); err != nil {
		t.Fatal(err)
	}
	g.w.srv.Billing = &billing.Service{Pool: g.w.env.DB.App, Store: g.w.env.Store, Config: cfg, Enabled: true}
	if _, err := g.w.env.DB.Admin.Exec(t.Context(), `INSERT INTO subscriptions (tenant_id, plan_id, status, period_start, period_end, updated_by)
		VALUES ($1, 'shop', 'active', now(), now() + interval '30 days', 'test') ON CONFLICT (tenant_id) DO UPDATE SET plan_id = 'shop'`, tenant); err != nil {
		t.Fatal(err)
	}
	same("the plan has no AI", 3)
	if m.others != 0 {
		t.Errorf("%d questions of the typed chat's were put to it", m.others)
	}
}

// A long number is never shown to the model, and comes back as it was said.
func TestVoiceAIHidesNumbers(t *testing.T) {
	g, m := voiceAIRig(t, "ai-numbers@voice.test", nil)
	const said = "Hold on to this line for me, the generator repairer own, 08035550001"
	v := g.say(t, g.owner, said)
	if m.count() != 1 || strings.Contains(m.asked[0], "0803") {
		t.Fatalf("shown to the model: %q %v", m.asked, v)
	}
	m.answers = map[string]string{m.asked[0]: picks("keep", "who", "generator repairer", "field", "phone number", "what", "[PHONE_1]")}
	if v = g.say(t, g.owner, said); v["state"] != "waiting" || v["action"] != "saved.add" || !strings.Contains(saidText(v), "8035550001") {
		t.Fatalf("saved with its number: %q %v", m.asked[0], v)
	}
}

// A PIN, a password or a code sent by a bank is never shown to the model,
// whatever is said round it.
func TestVoiceAINeverSeesSecrets(t *testing.T) {
	g, m := voiceAIRig(t, "ai-secrets@voice.test", nil)
	for _, said := range []string{
		"Make you hold am for me, the pin na four four two one",
		"The password for that laptop matter na sunshine boy",
		"They don send one OTP come again, na 99 12 04",
		"That security code wey dey the back na 332 o",
	} {
		g.say(t, g.owner, said)
	}
	if m.count() != 0 {
		t.Errorf("shown to the model: %q", m.asked)
	}
}

// What the words do not hold is never taken from the model: the act without
// it is asked about, or not made at all, and what has not happened is never
// offered as done.
func TestVoiceAITakesOnlyWhatWasSaid(t *testing.T) {
	say := func(said, answer string) [2]string { return [2]string{said, answer} }
	refused := [][2]string{
		// Goods, a name, a thing nobody said.
		say("The boy just comot with everything like that", picks("sell", "what", "3 bags of rice", "amount", "90,000")),
		say("That woman still dey hold 5,000 of ours", picks("owe", "who", "Bisi", "amount", "5,000")),
		say("That woman still dey hold 6,000 of ours", picks("owe", "who", "That woman", "amount", "6,000")),
		// Not happened, or not the business's.
		say("If the lady show face she go carry 2 bags of rice, 90,000", picks("sell", "what", "2 bags of rice", "amount", "90,000")),
		say("The customer for corner almost carry 2 bags of rice for 90,000", picks("sell", "what", "2 bags of rice", "amount", "90,000")),
		say("Dangote never collect him 40,000 for our side", picks("owe_paid", "who", "Dangote", "amount", "40,000")),
		// On credit, a payment, said nowhere.
		say("2 bags of rice don enter Musa motor waka", picks("sell_credit", "what", "2 bags of rice", "who", "Musa")),
		say("Bisi and 5,000, I no understand the matter", picks("pay", "who", "Bisi", "amount", "5,000")),
		// Nothing it was told of, or no answer that can be used.
		say("The thing wey dey the back don tire me", picks("delete_everything")),
		say("The thing wey dey the front don tire me", "sure, I can help"),
	}
	answers := map[string]string{}
	for _, x := range refused {
		answers[x[0]] = x[1]
	}
	// What it picked, its commands do not read: as with no model.
	const loose = "This whole day don waka finish for my eye"
	answers[loose] = picks("message", "who", "eye", "what", "day")
	g, m := voiceAIRig(t, "ai-refused@voice.test", answers)
	made := func() int {
		return g.count(t, `SELECT (SELECT count(*) FROM stock_sales) + (SELECT count(*) FROM customer_invoices) + (SELECT count(*) FROM payments)`)
	}
	before := made()
	for i, x := range refused {
		v := g.say(t, g.owner, x[0])
		if n := m.count(); n != i+1 {
			t.Fatalf("%q: the model was asked %d times: %v", x[0], n, v)
		}
		if v["state"] == "waiting" || v["state"] == "held" || v["state"] == "recorded" || v["state"] == "ready_to_pay" || v["reason"] == "Check it was read right" {
			t.Errorf("%q, answered %s: %v %q", x[0], x[1], v["state"], saidText(v))
		}
	}
	if n := made(); n != before {
		t.Errorf("%d things made of them", n-before)
	}
	// An amount that was not said is asked for, never shown.
	m.answers["2 bags of rice don enter that madam motor comot"] = picks("sell", "what", "2 bags of rice", "amount", "70,000", "paid", "transfer")
	v := g.say(t, g.owner, "Two bags of rice don enter that madam motor comot")
	if text := saidText(v); strings.Contains(text, "70,000") || strings.Contains(strings.ToLower(text), "transfer.") || v["made_id"] != nil {
		t.Errorf("an amount not said: %v", v)
	}
	if m.others != 0 {
		t.Errorf("the model was asked %d questions of the chat's for words said", m.others)
	}
}

// What the rules answer is answered by them, a model there or not; and
// what nothing reads, asked as a question, may be one over the business's
// own tables, or voice asks what was meant, never "not in your tables".
func TestVoiceAILeavesQuestionsToTheRules(t *testing.T) {
	g, m := voiceAIRig(t, "ai-questions@voice.test", nil)
	for said, want := range map[string]string{
		"Abeg, garri wey dey shop now na how many?":   "Garri",
		"how much profit did I make this month":       "can't work out profit",
		"how many people visited my page today":       "visited your page",
		"Make I give you two cups of garri or three?": "What did you mean?",
	} {
		v := g.say(t, g.owner, said)
		if text := saidText(v); !strings.Contains(text, want) || strings.Contains(text, "your tables") {
			t.Errorf("%q: %q", said, text)
		}
	}
	if m.others > 1 {
		t.Errorf("%d questions put to the model over the tables", m.others)
	}
}

// No sentence voice is measured on is in what the model is told: its score
// would be of what it was shown.
func TestVoiceActsGiveNoSentenceAway(t *testing.T) {
	runs := map[string]bool{}
	for _, a := range api.VoiceActs() {
		w := strings.Fields(strings.ToLower(a.Eg))
		for i := 0; i+6 <= len(w); i++ {
			runs[strings.Join(w[i:i+6], " ")] = true
		}
	}
	for _, f := range []string{"everyday", "office", "school", "holdout"} {
		n := 0
		for _, c := range loadSaid(t, "../evals/voice/"+f+".jsonl") {
			w := strings.Fields(strings.ToLower(c.Say))
			for i := 0; i+6 <= len(w); i++ {
				if runs[strings.Join(w[i:i+6], " ")] {
					n++
					if f != "holdout" {
						t.Logf("%s: %q", c.ID, strings.Join(w[i:i+6], " "))
					}
					break
				}
			}
		}
		if n > 0 {
			t.Errorf("%s: %d sentences have six words running of an example the model is given", f, n)
		}
	}
}

// The model reads the words with the names put right, once; what it picks
// says who the name was taken for (VT10).
func TestVoiceAIMisheardName(t *testing.T) {
	const read = "Bisi came with that matter again, 5,000 naira still dey outside"
	g, m := voiceAIRig(t, "ai-misheard@voice.test", map[string]string{read: picks("owe", "who", "Bisi", "amount", "5000 naira")})
	v := g.say(t, g.owner, "Bissi came with that matter again, 5,000 naira still dey outside")
	if m.count() != 1 || v["state"] != "waiting" || !strings.Contains(fmt.Sprint(v["question"]), "I took “Bissi” for Bisi.") || !strings.Contains(saidText(v), "Bisi owes ₦5,000") {
		t.Errorf("%d asked (%v): %v %v", m.count(), m.asked, v["state"], saidText(v))
	}
	// Nothing of the model's to read: a note, and it is asked once.
	v = g.say(t, g.owner, "Bissi came with one long story about her brother")
	if m.count() != 2 || v["state"] != "note" && v["state"] != "unsorted" {
		t.Errorf("%d asked: %v %v", m.count(), v["state"], saidText(v))
	}
}
