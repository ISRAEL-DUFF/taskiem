//go:build e2e

package api_test

import (
	"strings"
	"testing"
)

// answer answers a command's question with a tap.
func (r *schoolWordsRig) answer(t *testing.T, v map[string]any, value string) map[string]any {
	t.Helper()
	return r.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": value})
}

func seeOf(v map[string]any) (string, string) {
	a, _ := v["answer"].(map[string]any)
	see, _ := a["see"].(string)
	q, _ := a["see_query"].(string)
	return see, q
}

// VT8: students in a class, clearance, and what a school cannot do yet,
// by voice, each opening its own page.
func TestSchoolSaidAnswers(t *testing.T) {
	r := newSchoolWordsRig(t, "proprietor@ssanswers.test")
	owner, g := r.owner, r.g
	j2a, j2b := r.classes["JSS 2 A"], r.classes["JSS 2 B"]
	for _, c := range []struct{ say, has, see, query string }{
		{"how many students are in JSS 2A", "JSS 2 A has 2 students.", "school_students", "class=" + j2a},
		{"how many students are in J S S two B", "JSS 2 B has 1 student.", "school_students", "class=" + j2b},
		{"how many students do we have", "Greenfield has 4 students.", "school_students", ""},
		{"read me the names in JSS 2B", "• Tolu Okafor", "school_students", "class=" + j2b},
		{"who owes in JSS 2B", "JSS 2 B owes ₦150,000: 1 student, 1 overdue.", "school_debtors", "class=" + j2b},
		{"is Ike Okafor cleared for exams", "Ike Okafor (JSS 2 A) is not cleared for First term 2026/2027: nothing paid, ₦150,000 owed.", "school_student", "id=" + r.ids["GCA/004"]},
		{"is Ada Obi in JSS 1 cleared for exams", "Ada Obi (JSS 1 A) is not cleared", "school_student", "id=" + r.ids["GCA/002"]},
		{"who can't write exams in JSS 2A", "JSS 2 A: 0 of 2 students cleared", "school_clearance", "class=" + j2a},
		{"which students are cleared for exams", "Greenfield: 0 of 4 students cleared", "school_clearance", ""},
	} {
		v := g.say(t, owner, c.say)
		see, q := seeOf(v)
		if v["state"] != "answered" || !strings.Contains(saidText(v), c.has) || see != c.see || q != c.query {
			t.Errorf("%q: %v %s %s %q", c.say, v["state"], see, q, saidText(v))
		}
	}
	// Paid in full: cleared, and no longer among those who are not.
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true, "cash_threshold_naira": 1000000})
	if v := g.say(t, owner, "Tolu Okafor paid 150,000 transfer for school fees"); v["state"] == "waiting" {
		r.answer(t, v, "yes")
	}
	if v := g.say(t, owner, "can Tolu Okafor write exams"); !strings.Contains(saidText(v), "Tolu Okafor (JSS 2 B) is cleared for First term 2026/2027: fees fully paid.") {
		t.Errorf("paid in full: %q", saidText(v))
	}
	if v := g.say(t, owner, "who is not cleared for exams"); !strings.Contains(saidText(v), "1 of 4 students cleared") || strings.Contains(saidText(v), "Tolu") {
		t.Errorf("who is not cleared: %q", saidText(v))
	}
	// What it cannot do is said, and nothing is done.
	for say, has := range map[string]string{
		"mark Tolu Okafor absent today":                            "I don't keep a daily register, so nothing was marked for Tolu Okafor.",
		"tell all the JSS 2A parents that there's PTA on Friday":   "I can't write to all the parents of JSS 2",
		"send a message to all parents that we resume next Monday": "I can't write to all the parents yet.",
	} {
		if v := g.say(t, owner, say); v["state"] != "unsorted" || v["made_id"] != nil || !strings.Contains(saidText(v), has) {
			t.Errorf("%q: %v %q", say, v["state"], saidText(v))
		}
	}
	// One who may not see the school's fees is told so.
	cashier := addMember(t, g.w.world, owner, "sscash", "cashier")
	for _, say := range []string{"how many students are in JSS 2A", "is Ike Okafor cleared for exams"} {
		v := g.say(t, cashier, say)
		if see, _ := seeOf(v); see != "" || !strings.Contains(saidText(v), "can't see") || strings.Contains(saidText(v), "150,000") {
			t.Errorf("cashier, %q: %q", say, saidText(v))
		}
	}
}

// Clearance before any term has started.
func TestSchoolSaidNoTerm(t *testing.T) {
	g := newVoiceRig(t, "Hilltop", "proprietor@ssnoterm.test")
	owner := g.owner
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})
	csv := "Name,Admission number,Class,Guardian name,Phone\nAda Obi,HT/001,JSS 1 A,Ngozi Obi,08031234567\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv, "confirm": plan["hash"]})
	if v := g.say(t, owner, "is Ada Obi cleared for exams"); !strings.Contains(saidText(v), "No term has started") {
		t.Errorf("no term: %q", saidText(v))
	}
}

// Two students of one name, a payer who is the parent, and a payment told
// in one's own words: shown first, in the books once.
func TestSchoolSaidPayments(t *testing.T) {
	r := newSchoolWordsRig(t, "proprietor@sspay.test")
	owner, g := r.owner, r.g
	tenant := tenantID(t, owner)
	books := func() int {
		return g.count(t, `SELECT count(*) FROM school_pending_postings WHERE tenant_id = $1`, tenant)
	}

	// The class says which.
	v := g.say(t, owner, "Ada Obi in JSS 1 paid 5,000 cash for school fees")
	if v["state"] != "recorded" || !strings.Contains(saidText(v), "JSS 1 A") && g.count(t, `SELECT count(*) FROM school_pending_postings p JOIN school_students s ON s.id = p.student_id WHERE p.tenant_id = $1 AND s.admission_number = 'GCA/002'`, tenant) != 1 {
		t.Fatalf("by class: %v %q", v["state"], saidText(v))
	}
	// Not said: asked, and answered in words.
	v = g.say(t, owner, "Ada Obi paid 5,000 transfer for school fees")
	if v["question"] != "Which Ada Obi?" {
		t.Fatalf("which: %v", v)
	}
	v = owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "the one in JSS 2"})
	if v["state"] != "recorded" || !strings.Contains(saidText(v), "JSS 2 A") {
		t.Fatalf("answered by class: %v %q", v["state"], saidText(v))
	}

	// In one's own words: nothing until the tap, then once.
	was := books()
	v = g.say(t, owner, "Mrs Ngozi came this morning, she brought ten thousand cash for her daughter's school fees")
	if v["state"] != "waiting" || v["action"] != "school.pay" || !strings.Contains(saidText(v), "₦10,000") || !strings.Contains(saidText(v), "Ada Obi (JSS 2 A)") || books() != was {
		t.Fatalf("told: %v %q", v["state"], saidText(v))
	}
	done := r.answer(t, v, "yes")
	if done["state"] != "recorded" || done["made_kind"] != "school_payment" || books() != was+1 {
		t.Fatalf("yes: %v %q (%d, was %d)", done["state"], saidText(done), books(), was)
	}
	owner.do("POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "yes"})
	if books() != was+1 {
		t.Fatalf("yes twice: %d", books())
	}

	// Paid by the parent, what it is for no part of the payer's name.
	v = g.say(t, owner, "yesterday evening, ninety thousand transfer from Chika Okafor, school fees for Ike")
	if strings.Contains(saidText(v), "Okafor, school fees") || !strings.Contains(saidText(v), "from Chika Okafor") {
		t.Fatalf("payer: %q", saidText(v))
	}

	// Not come in: nothing in the books, as fees, a sale or an expense.
	was = books()
	spent := g.count(t, `SELECT count(*) FROM voice_commands WHERE tenant_id = $1 AND made_id IS NOT NULL`, tenant)
	for _, say := range []string{
		"Chika Okafor promised she'll bring fifty thousand on Friday",
		"Emeka Obi say him send forty thousand since yesterday but I never see any alert",
		"Ngozi Obi paid us twice for the uniform so I returned her five thousand this afternoon",
		"if Ada's mother had paid the hundred thousand last week we would have fixed the roof",
	} {
		if v := g.say(t, owner, say); v["state"] != "note" || v["made_id"] != nil {
			t.Errorf("%q: %v/%v %q", say, v["state"], v["action"], saidText(v))
		}
	}
	if books() != was || g.count(t, `SELECT count(*) FROM voice_commands WHERE tenant_id = $1 AND made_id IS NOT NULL`, tenant) != spent {
		t.Errorf("something was recorded")
	}
}

// A reminder to the whole school, and to one child's parent: held, asked
// of by whom it goes to, and sent once.
func TestSchoolSaidReminders(t *testing.T) {
	r := newSchoolWordsRig(t, "proprietor@ssremind.test")
	owner, g := r.owner, r.g
	tenant := tenantID(t, owner)
	sent := func() int {
		return g.count(t, `SELECT count(*) FROM school_reminders WHERE tenant_id = $1`, tenant)
	}
	v := g.say(t, owner, "abeg remind Ike's mother say the school fees never complete")
	if v["state"] != "held" || !strings.Contains(saidText(v), "Send it to Chika Okafor?") || strings.Contains(saidText(v), "Send it to Ike") {
		t.Fatalf("one: %v %q", v["state"], saidText(v))
	}
	v = g.say(t, owner, "remind all the parents that are owing")
	rem, _ := v["reminder"].(map[string]any)
	if v["state"] != "held" || rem == nil || rem["families"] != float64(3) || !strings.Contains(saidText(v), "Send them?") || sent() != 0 {
		t.Fatalf("all: %v %v %q", v["state"], rem, saidText(v))
	}
	owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/send", nil)
	owner.do("POST", "/v1/voice/commands/"+v["id"].(string)+"/send", nil)
	// One for each of the four students owing, once however often Send is
	// tapped.
	if n := sent(); n != 4 {
		t.Fatalf("%d sent", n)
	}
}
