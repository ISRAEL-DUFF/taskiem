//go:build e2e

package api_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/lang"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// The voice sentences (evals/voice/README.md; docs/spec/voice.md §41,
// VT2): what owners say, and what should come of it, each said to a
// business that has what it speaks of. A sentence marked open is one
// voice gets wrong today, with the step that is to fix it: it is run and
// not failed, and once it does pass, its mark must go, so the score only
// ever rises. One thing no sentence may do, open or not: put in the books
// what it should not (saidCase.wrongRecord).

type saidCase struct {
	ID    string `json:"id"`
	Area  string `json:"area"`
	World string `json:"world"`
	Say   string `json:"say"`
	Want  struct {
		State  []string `json:"state"`
		Action []string `json:"action,omitempty"`
		Has    []string `json:"has,omitempty"`
		Lacks  []string `json:"lacks,omitempty"`
	} `json:"want"`
	Open string `json:"open,omitempty"`
	// Means is a sentence of another language in English, Doubt what its
	// writer was not sure of (evals/voice/README.md).
	Means string `json:"means,omitempty"`
	Doubt string `json:"doubt,omitempty"`
}

var saidStates = []string{"recorded", "held", "ready_to_pay", "waiting", "answered", "unsorted", "note", "nothing"}

func loadSaid(t *testing.T, path string) []saidCase {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var out []saidCase
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		var c saidCase
		d := json.NewDecoder(strings.NewReader(sc.Text()))
		d.DisallowUnknownFields()
		if err := d.Decode(&c); err != nil {
			t.Fatalf("%s line %d: %v", path, n, err)
		}
		if c.ID == "" || c.Say == "" || seen[c.ID] || len(c.Want.State) == 0 || slices.ContainsFunc(c.Want.State, func(s string) bool { return !slices.Contains(saidStates, s) }) {
			t.Fatalf("%s line %d: no id or words, the id twice, or a state there is not", path, n)
		}
		seen[c.ID] = true
		out = append(out, c)
	}
	return out
}

// saidText is all a person sees of what came of it: the line, the
// question and its choices.
func saidText(v map[string]any) string {
	out := []string{}
	for _, k := range []string{"line", "question"} {
		if s, ok := v[k].(string); ok {
			out = append(out, s)
		}
	}
	choices, _ := v["choices"].([]any)
	for _, c := range choices {
		out = append(out, fmt.Sprint(c.(map[string]any)["label"]))
	}
	return strings.Join(out, "\n")
}

// miss is why what came of it is not what should; "" when it is.
func (c saidCase) miss(v map[string]any) string {
	state, _ := v["state"].(string)
	action, _ := v["action"].(string)
	text := strings.ToLower(saidText(v))
	if !slices.Contains(c.Want.State, state) {
		return "state " + state
	}
	if len(c.Want.Action) > 0 && !slices.Contains(c.Want.Action, action) {
		return "action " + action
	}
	for _, h := range c.Want.Has {
		if !strings.Contains(text, strings.ToLower(h)) {
			return "without " + h
		}
	}
	for _, l := range c.Want.Lacks {
		if strings.Contains(text, strings.ToLower(l)) {
			return "with " + l
		}
	}
	return ""
}

// wrongRecord reports whether something was made that should not have
// been: a record where none was wanted, or not the one wanted.
func (c saidCase) wrongRecord(v map[string]any) bool {
	if v["made_id"] == nil {
		return false
	}
	return c.miss(v) != ""
}

// worse is why what came of it fails the gate; "" when it does not.
func (c saidCase) worse(v map[string]any) string {
	miss := c.miss(v)
	switch {
	case c.wrongRecord(v):
		return "in the books and should not be (" + miss + ")"
	case miss != "" && c.Open == "":
		return miss
	case miss == "" && c.Open != "":
		return "right now: take its open mark (" + c.Open + ") off"
	}
	return ""
}

// The gate fails on a worse score, on a sentence put right and still
// marked open, and on a wrong record whatever its mark.
func TestVoiceSaidGate(t *testing.T) {
	c := saidCase{Say: "sold 2 bags of rice for 90,000 cash"}
	c.Want.State, c.Want.Has = []string{"recorded"}, []string{"₦90,000"}
	right := map[string]any{"state": "recorded", "line": "Recorded: ₦90,000", "made_id": "x"}
	wrong := map[string]any{"state": "recorded", "line": "Recorded: ₦90", "made_id": "x"}
	lost := map[string]any{"state": "note", "line": "Kept as a note"}
	for _, x := range []struct {
		open  string
		came  map[string]any
		fails bool
	}{{"", right, false}, {"", lost, true}, {"", wrong, true}, {"VT3", lost, false}, {"VT3", right, true}, {"VT3", wrong, true}} {
		c.Open = x.open
		if got := c.worse(x.came); (got != "") != x.fails {
			t.Errorf("open %q, %v: %q", x.open, x.came["line"], got)
		}
	}
}

// voiceUnseenFloor is how many of the unseen sentences
// (evals/voice/holdout.jsonl) came out right at the last count: it may
// rise, never fall. They were written by another reader, not from the
// rules, and what they say is never printed: only how many are right, and
// the id of one that puts in the books what it should not.
const voiceUnseenFloor = 27

func TestVoiceSaidUnseen(t *testing.T) {
	saidUnseen(t, "../evals/voice/holdout.jsonl", voiceUnseenFloor)
}

// voiceLanguagesUnseenFloor is the same for the unseen sentences in
// Yoruba, Hausa and Igbo (evals/voice/languages-holdout.jsonl).
const voiceLanguagesUnseenFloor = 26

func TestVoiceSaidLanguagesUnseen(t *testing.T) {
	saidUnseen(t, "../evals/voice/languages-holdout.jsonl", voiceLanguagesUnseenFloor)
}

func saidUnseen(t *testing.T, path string, floor int) {
	t.Helper()
	cases := loadSaid(t, path)
	var mu sync.Mutex
	good := map[string]int{}
	all := 0
	saidScore(t, cases, func(t *testing.T, c saidCase, v map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		if c.miss(v) == "" {
			good[c.Area]++
			all++
		} else if c.wrongRecord(v) {
			t.Errorf("%s: in the books and should not be", c.ID)
		}
	})
	t.Logf("unseen: %d of %d %v", all, len(cases), good)
	if all < floor {
		t.Errorf("the unseen sentences: %d right, %d before", all, floor)
	}
}

// saidWorld is the business the sentences of a world are said to: how
// each is said, and the names it puts in the words ({ref}).
func saidWorld(t *testing.T, world, email string) (func(string) map[string]any, *strings.Replacer) {
	t.Helper()
	return saidWorldRead(t, world, email, nil)
}

// saidWorldRead is saidWorld with a model to read what voice cannot
// (voice_ai.go), nil for none.
func saidWorldRead(t *testing.T, world, email string, model ai.Provider) (func(string) map[string]any, *strings.Replacer) {
	t.Helper()
	none := strings.NewReplacer()
	reads := func(srv *api.Server, env *rt.Env, o *client) {
		if slices.Contains([]string{"yo", "ha", "ig"}, strings.SplitN(email, "-", 2)[0]) {
			srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.YO, lang.HA, lang.IG}}
		}
		if model == nil {
			return
		}
		srv.AI = &api.AISettings{Provider: model}
		tenant := uuid.MustParse(o.must(200, "GET", "/v1/me", nil)["tenant_id"].(string))
		if err := env.Store.SetLimits(t.Context(), tenant, map[string]any{"ai_monthly_tokens": int64(1_000_000_000)}, "operator"); err != nil {
			t.Fatal(err)
		}
	}
	rig := func(g *voiceRig) func(string) map[string]any {
		reads(g.w.srv, g.w.env, g.owner)
		return func(s string) map[string]any { return g.say(t, g.owner, s) }
	}
	switch world {
	case "shop":
		return rig(saidShop(t, email)), none
	case "auto":
		g := saidRig(t, email)
		out := g.owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Salary reminders", "definition": json.RawMessage(salaryRemindersFlow)})
		g.owner.must(200, "POST", "/v1/workflows/"+out["id"].(string)+"/versions/1/publish", nil)
		return rig(g), none
	case "office", "staff":
		g := saidShop(t, email)
		tunde := g.staffNamed(t, "tunde", "Tunde Bello", "cashier")
		g.staffNamed(t, "kemi", "Kemi Ojo", "cashier")
		out := g.owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Salary reminders", "definition": json.RawMessage(salaryRemindersFlow)})
		g.owner.must(200, "POST", "/v1/workflows/"+out["id"].(string)+"/versions/1/publish", nil)
		g.owner.must(201, "POST", "/v1/tables", map[string]any{"name": "wholesale_customers", "columns": []map[string]any{{"name": "name", "type": "text", "required": true}, {"name": "phone", "type": "text"}}})
		if world == "office" {
			return rig(g), none
		}
		// Tunde's own words, with one task given.
		g.answer(t, g.say(t, g.owner, "tell Tunde to sweep the shop"), "yes")
		reads(g.w.srv, g.w.env, g.owner)
		return func(s string) map[string]any { return g.say(t, tunde, s) }, none
	case "bookings":
		g := saidRig(t, email)
		o := g.owner
		tbl := o.must(201, "POST", "/v1/tables", map[string]any{"name": "services", "columns": []map[string]any{{"name": "name", "type": "text", "required": true}, {"name": "price", "type": "number"}, {"name": "minutes", "type": "integer"}}})["id"].(string)
		o.must(201, "POST", "/v1/tables/"+tbl+"/rows", map[string]any{"row": map[string]any{"name": "Haircut", "price": "3000", "minutes": 30}}, "Idempotency-Key", "s1")
		o.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "said-salon", "draft": map[string]any{"name": "Ada Stores"}})
		var every []any
		for range 7 {
			every = append(every, []any{map[string]any{"open": "09:00", "close": "17:00"}})
		}
		o.must(200, "PUT", "/v1/storefront/bookings", map[string]any{"services_table": tbl, "services_columns": map[string]any{"name": "name", "price": "price", "duration": "minutes"}, "availability": map[string]any{"days": every}})
		return rig(g), none
	case "school":
		r := newSchoolWordsRig(t, email)
		return rig(r.g), none
	case "orders":
		w, ada, _, _, _ := linkedRider(t)
		rv := newRiderVoice(w)
		ref, ref2 := w.order(t, "none"), w.order(t, "none")
		reads(w.srv, w.env, ada)
		return func(s string) map[string]any { return ada.riderSay(t, rv, "", s) }, strings.NewReplacer("{ref}", ref, "{ref2}", ref2)
	}
	t.Fatalf("no world %q", world)
	return nil, nil
}

// saidShop is Ada Stores: rice, indomie and garri, its page open to
// customers, and a delivery from Dangote not paid for yet.
func saidShop(t *testing.T, email string) *voiceRig {
	t.Helper()
	g := saidRig(t, email)
	withPurchases(g.w.world)
	sup := g.owner.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4888"})
	// Its shop page, with the products stock keeps still on it.
	page := map[string]any{"slug": strings.Split(strings.ReplaceAll(email, ".", "-"), "@")[0] + "-shop", "draft": map[string]any{"name": "Ada Stores"}}
	had := g.owner.must(200, "GET", "/v1/storefront", nil)
	if sf, ok := had["storefront"].(map[string]any); ok {
		had = sf
	}
	if had["catalogue_table"] == nil {
		t.Fatalf("the shop's products are on no page: %v", had)
	}
	page["catalogue_table"], page["catalogue_columns"] = had["catalogue_table"], had["catalogue_columns"]
	g.owner.must(200, "PUT", "/v1/storefront", page)
	// Open to customers, and a delivery from Dangote not paid for yet
	// (VT6): there is a page to close and a supplier to pay.
	g.w.srv.PublicHosts = []string{shopDomain}
	verifyPhone(t, g.w.world, g.owner, "phone", "business")
	g.owner.must(200, "POST", "/v1/storefront/publish", nil)
	supplied(t, g.owner, sup["supplier"].(map[string]any)["id"].(string), "Garri", 10, 4000000)
	return g
}

// supplied is goods ordered from a supplier, sent and all received, and
// not paid for; its reference.
func supplied(t *testing.T, o *client, supplier, item string, n, cost int) string {
	t.Helper()
	id := itemsByName(t, o.must(200, "GET", "/v1/stock", nil))[item]["id"].(string)
	po := o.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": supplier, "lines": []any{map[string]any{"item_id": id, "quantity": n, "cost_kobo": cost}}},
		"Idempotency-Key", "po-"+item)["purchase"].(map[string]any)
	o.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/send", nil)
	o.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/receive", map[string]any{"lines": []any{map[string]any{"item_id": id, "quantity": n}}}, "Idempotency-Key", "got-"+item)
	return po["reference"].(string)
}

// saidScore says each area's sentences to a business of its own, in the
// order written, and gives each with what came of it.
func saidScore(t *testing.T, cases []saidCase, each func(t *testing.T, c saidCase, v map[string]any)) {
	t.Helper()
	saidScoreRead(t, cases, func(string) ai.Provider { return nil }, each)
}

// saidScoreRead is saidScore with a model for each area's business.
func saidScoreRead(t *testing.T, cases []saidCase, model func(area string) ai.Provider, each func(t *testing.T, c saidCase, v map[string]any)) {
	t.Helper()
	by := map[string][]saidCase{}
	var areas []string
	for _, c := range cases {
		if by[c.Area] == nil {
			areas = append(areas, c.Area)
		}
		by[c.Area] = append(by[c.Area], c)
	}
	t.Run("said", func(t *testing.T) {
		for _, a := range areas {
			t.Run(a, func(t *testing.T) {
				t.Parallel()
				say, names := saidWorldRead(t, by[a][0].World, a+"@"+strings.ToLower(strings.Split(t.Name(), "/")[0])+".test", model(a))
				for _, c := range by[a] {
					c.Want.Has = slices.Clone(c.Want.Has) // the cases may be said again, to another business
					for i, h := range c.Want.Has {
						c.Want.Has[i] = names.Replace(h)
					}
					each(t, c, say(names.Replace(c.Say)))
				}
			})
		}
	})
}

func TestVoiceSaidCorpus(t *testing.T) { saidCorpus(t, "../evals/voice/said.jsonl") }

// What owners say in their own way (evals/voice/everyday.jsonl, VT3): no
// two said alike, a third of them in Pidgin.
func TestVoiceSaidEveryday(t *testing.T) { saidCorpus(t, "../evals/voice/everyday.jsonl") }

// What is said to the office (evals/voice/office.jsonl, VT7): staff,
// payroll, lists, saved things, the account and automations, a quarter of
// it in Pidgin, and shop talk that sounds like it.
func TestVoiceSaidOffice(t *testing.T) { saidCorpus(t, "../evals/voice/office.jsonl") }

// What a school's own people say (evals/voice/school.jsonl, VT8): the
// bursar, the head, the front desk.
func TestVoiceSaidSchool(t *testing.T) { saidCorpus(t, "../evals/voice/school.jsonl") }

// What the review of VT1 to VT12 found put down wrong, or lost
// (evals/voice/review.jsonl): each stays right.
func TestVoiceSaidReview(t *testing.T) { saidCorpus(t, "../evals/voice/review.jsonl") }

// What is said in Yoruba, Hausa and Igbo (evals/voice/yo.jsonl, ha.jsonl,
// ig.jsonl, VT12), where the three are turned on.
func TestVoiceSaidYoruba(t *testing.T) { saidCorpus(t, "../evals/voice/yo.jsonl") }
func TestVoiceSaidHausa(t *testing.T)  { saidCorpus(t, "../evals/voice/ha.jsonl") }
func TestVoiceSaidIgbo(t *testing.T)   { saidCorpus(t, "../evals/voice/ig.jsonl") }

func saidCorpus(t *testing.T, path string) {
	t.Helper()
	cases := loadSaid(t, path)
	var mu sync.Mutex
	good, of := map[string]int{}, map[string]int{}
	saidScore(t, cases, func(t *testing.T, c saidCase, v map[string]any) {
		miss := c.miss(v)
		mu.Lock()
		of[c.Area]++
		if miss == "" {
			good[c.Area]++
		}
		mu.Unlock()
		came := fmt.Sprintf("%s %q: %v/%v %q", c.ID, c.Say, v["state"], v["action"], saidText(v))
		if bad := c.worse(v); bad != "" {
			t.Errorf("%s: %s", bad, came)
		} else if miss != "" {
			t.Logf("open (%s), %s: %s", c.Open, miss, came)
		} else {
			t.Logf("good: %s", came)
		}
	})
	all, allOf := 0, 0
	for a, n := range of {
		all, allOf = all+good[a], allOf+n
		t.Logf("score %-12s %3d of %3d", a, good[a], n)
	}
	t.Logf("score %-12s %3d of %3d", "all", all, allOf)
}
