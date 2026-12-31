package api

import (
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// pickOf reads words as a rider's and picks among jobs: the reference
// picked, or the references asked about.
func pickOf(t *testing.T, jobs []riderJob, words string) (string, []string) {
	t.Helper()
	rs, ok := readRiderWords(understanding.SpokenNumbers(words))
	if !ok {
		t.Fatalf("%q: no rider words", words)
	}
	job, many := riderPick(jobs, rs, "")
	var refs []string
	for _, m := range many {
		refs = append(refs, m.ref)
	}
	return job.ref, refs
}

func riderJobOf(ref, business, area, customer, status string, door bool) riderJob {
	return riderJob{order: uuid.New(), delivery: uuid.New(), ref: ref, business: business, area: area, customer: customer, status: status, door: door}
}

// V6-2: a named delivery is matched against every open one first; named
// and not at a step the word moves from, it is the one all the same
// (dispatch refuses it), never the only unnamed one at that step.
func TestRiderPickNamedFirst(t *testing.T) {
	jobs := []riderJob{
		riderJobOf("TK-A1", "Ada Stores", "Yaba", "", "picked_up", false),
		riderJobOf("TK-B2", "Bisi Foods", "Ikeja", "", "accepted", false),
	}
	if got, many := pickOf(t, jobs, "picked up the Yaba one"); got != "TK-A1" || many != nil {
		t.Fatalf("the Yaba one, not at accepted: %q %v", got, many)
	}
	if got, _ := pickOf(t, jobs, "picked up"); got != "TK-B2" {
		t.Fatalf("unnamed, the only one at accepted: %q", got)
	}
	// Two named, one at the step: that one.
	jobs = append(jobs, riderJobOf("TK-C3", "Chi Kitchen", "Yaba", "", "accepted", false))
	if got, _ := pickOf(t, jobs, "picked up the Yaba one"); got != "TK-C3" {
		t.Fatalf("the Yaba one at accepted: %q", got)
	}
}

// V6-3: a business's first word names it only when it is distinctive:
// not a word like "the" or "mama", not one two deliveries share; step
// words are taken out first.
func TestRiderNamedDistinctive(t *testing.T) {
	jobs := []riderJob{
		riderJobOf("TK-K1", "The Kitchen", "Lekki", "", "picked_up", false),
		riderJobOf("TK-M2", "Musa Grill", "Lekki", "", "picked_up", false),
	}
	if got, many := pickOf(t, jobs, "I'm at the door"); got != "" || len(many) != 2 {
		t.Fatalf("I'm at the door: which one? got %q %v", got, many)
	}
	if got, _ := pickOf(t, jobs, "I'm at the door with The Kitchen's"); got != "TK-K1" {
		t.Fatalf("the whole name: %q", got)
	}
	if got, _ := pickOf(t, jobs, "at the door for Musa"); got != "TK-M2" {
		t.Fatalf("a distinctive first word: %q", got)
	}
	jobs = []riderJob{
		riderJobOf("TK-P1", "Mama Put", "Lekki", "", "picked_up", false),
		riderJobOf("TK-P2", "Mama Cass", "Lekki", "", "picked_up", false),
	}
	if got, many := pickOf(t, jobs, "mama don reach"); got != "" || len(many) != 2 {
		t.Fatalf("mama: which one? %q %v", got, many)
	}
	jobs = []riderJob{
		riderJobOf("TK-G1", "Grace Foods", "Lekki", "", "picked_up", false),
		riderJobOf("TK-G2", "Grace Bakery", "Lekki", "", "picked_up", false),
	}
	if got, many := pickOf(t, jobs, "I'm outside grace"); got != "" || len(many) != 2 {
		t.Fatalf("a word two share: which one? %q %v", got, many)
	}
}

// V6 gap: the customer's name, as the words come back, one letter off as
// typing is; cash said to be from someone no delivery goes to is not a
// rider's.
func TestRiderPickCustomer(t *testing.T) {
	jobs := []riderJob{
		riderJobOf("TK-N1", "Ada Stores", "Lekki", "Ngozi Okafor", "arrived", true),
		riderJobOf("TK-T2", "Ada Stores", "Lekki", "Tolu Ade", "arrived", true),
	}
	if got, _ := pickOf(t, jobs, "delivered Ngozi's"); got != "TK-N1" {
		t.Fatalf("Ngozi's: %q", got)
	}
	if got, _ := pickOf(t, jobs, "delivered ngozy"); got != "TK-N1" {
		t.Fatalf("one letter off: %q", got)
	}
	if got, _ := pickOf(t, jobs, "collected 6,500 from Tolu"); got != "TK-T2" {
		t.Fatalf("cash from the customer: %q", got)
	}
	if got, many := pickOf(t, jobs, "received 20,000 from Chidi"); got != "" || len(many) != 0 {
		t.Fatalf("cash from someone else: %q %v", got, many)
	}
	// Cash alone is for one paid at the door.
	jobs = []riderJob{riderJobOf("TK-P1", "Ada Stores", "Lekki", "", "arrived", false)}
	if got, many := pickOf(t, jobs, "received 20,000"); got != "" || len(many) != 0 {
		t.Fatalf("cash with none paid at the door: %q %v", got, many)
	}
	if rs, _ := readRiderWords("collected 6500 from the customer"); rs.payer != "" || rs.action != dispatch.Cash {
		t.Fatalf("from the customer names nobody: %+v", rs)
	}
}

// VF1 vf-rider-fixed: a word said on one delivery's page acts on that
// delivery only. When it is no longer open with the rider (delivered,
// taken back, cancelled), nothing is picked, never the only other one at
// that step.
func TestRiderPickFixedPageOnly(t *testing.T) {
	jobs := []riderJob{riderJobOf("TK-BBBB2", "Bisi Foods", "Ikeja", "", "picked_up", false)}
	rs, ok := readRiderWords(understanding.SpokenNumbers("delivered"))
	if !ok {
		t.Fatal("no rider words")
	}
	if job, many := riderPick(jobs, rs, "TK-AAAA1"); job.order != uuid.Nil || many != nil {
		t.Fatalf("page TK-AAAA1 no longer open: got %q %v, want nothing", job.ref, many)
	}
	// The page's own delivery, still open: that one.
	jobs = append(jobs, riderJobOf("TK-AAAA1", "Ada Stores", "Yaba", "", "picked_up", false))
	if job, _ := riderPick(jobs, rs, "tk-aaaa1"); job.ref != "TK-AAAA1" {
		t.Fatalf("page TK-AAAA1 open: got %q", job.ref)
	}
}

// A step said not to have happened never moves a delivery; a no that is of
// something else, or a step of its own ("not home", "can't take it"),
// is read as before.
func TestRiderNotYet(t *testing.T) {
	for _, w := range []string{"I have not picked up the Ikeja one", "I'm not at the door in Ikeja yet", "I no fit deliver am", "I haven't delivered it", "I could not deliver",
		"not delivered yet", "I never pick up, I don pick am? no, not yet delivered", "I will be at the door in 5 minutes", "I'm about to pick it up", "I never reached, not at the gate",
		"I go deliver am soon", "almost at the door", "I didn't get it, I have not collected 5,000", "delivered not yet", "I can't deliver it", "I wan deliver am"} {
		if rs, ok := readRiderWords(understanding.SpokenNumbers(w)); ok && !rs.not {
			t.Errorf("%q moves it: %+v", w, rs)
		}
	}
	for w, action := range map[string]string{"delivered, collected 6,500": dispatch.Cash, "I have delivered it": dispatch.Delivered, "I don deliver am": dispatch.Delivered,
		"delivered but he did not pay": dispatch.Delivered, "customer is not home": dispatch.NotHome, "customer not home, I could not deliver": dispatch.NotHome,
		"I'm at the door": dispatch.Arrived, "picked it up": dispatch.PickedUp, "collected 5,000 not complete": dispatch.Cash, "I'll take it": dispatch.Accept,
		"I'll take AD-NUA3Y2": dispatch.Accept, "I will take the Yaba one": dispatch.Accept, "I can't take the Yaba one": dispatch.Cant, "I can't take AD-NUA3Y2": dispatch.Cant,
		"not wasting time, delivered": dispatch.Delivered} {
		if rs, ok := readRiderWords(understanding.SpokenNumbers(w)); !ok || rs.not || rs.action != action {
			t.Errorf("%q: %+v, want %s", w, rs, action)
		}
	}
	if rs, ok := readRiderWords("i'll take a photo"); ok && rs.action == dispatch.Accept {
		t.Error("a photo taken is no offer accepted")
	}
	// The page sends the rider's own number for it.
	jobs := []riderJob{riderJobOf("AD-GXHMD7", "Ada Stores", "Yaba", "", "picked_up", false)}
	rs, _ := readRiderWords("at the door")
	for _, page := range []string{"AD-GXHMD7-D", "ad-gxhmd7-d7k", "AD-GXHMD7"} {
		if job, _ := riderPick(jobs, rs, page); job.ref != "AD-GXHMD7" {
			t.Errorf("page %s: got %q", page, job.ref)
		}
	}
	if job, _ := riderPick(jobs, rs, "AD-GXHMD8-D"); job.order != uuid.Nil {
		t.Error("another delivery's page picked it")
	}
}
