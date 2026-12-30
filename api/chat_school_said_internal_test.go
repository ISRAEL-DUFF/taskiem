package api

import (
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/schools"
)

// saidSchool is Greenfield as the by-parts reader sees it: two students
// named Ada Obi, and the two children of one family.
func saidSchool() schoolWorld {
	id := func(n byte) uuid.UUID { return uuid.UUID{15: n} }
	j1, j2, j2b := schools.Class{ID: id(1), Name: "JSS 1", Arm: "A", Label: "JSS 1 A"}, schools.Class{ID: id(2), Name: "JSS 2", Arm: "A", Label: "JSS 2 A"}, schools.Class{ID: id(3), Name: "JSS 2", Arm: "B", Label: "JSS 2 B"}
	st := func(n byte, name, adm string, c schools.Class) schools.Student {
		return schools.Student{ID: id(n), Name: name, AdmissionNumber: adm, ClassID: c.ID}
	}
	w := schoolWorld{classes: []schools.Class{j1, j2, j2b}}
	w.students = []schools.Student{st(11, "Ada Obi", "GCA/001", j2), st(12, "Ada Obi", "GCA/002", j1), st(13, "Tolu Okafor", "GCA/003", j2b), st(14, "Ike Okafor", "GCA/004", j2)}
	return w
}

func TestSchoolLoose(t *testing.T) {
	w := saidSchool()
	for _, c := range []struct {
		say, do, name, show, how, in string
		amount                       int64
		whole                        bool
	}{
		{say: "The printer man is asking, JSS 2A is how many heads?", do: "students", in: "JSS 2 A"},
		{say: "I wan arrange chairs for exam hall, na how many pikin we get for all the class join together", do: "students", whole: true},
		{say: "Read me the names in JSS2B, I'm filling the register", do: "students", show: "names", in: "JSS 2 B"},
		{say: "uncleared students, JSS 1A, let me see them", do: "clear", show: "not", in: "JSS 1 A"},
		{say: "abeg Ike don clear? invigilator dey ask me", do: "clear", name: "Ike Okafor"},
		{say: "Ada Obi, the JSS1 one, is she good to sit for her papers tomorrow?", do: "clear", name: "Ada Obi"},
		{say: "Ike Okafor don bring seventy k, na POS dem use", do: "cash", name: "GCA/004", how: "pos", amount: 70_000_00},
		{say: "Ike papa don pay half of the fees, seventy five thousand, he give me the money for hand", do: "cash", name: "GCA/004", how: "cash", amount: 75_000_00},
		{say: "dem don pay Ike school fees finish, one fifty K, e enter our account now now", do: "cash", name: "GCA/004", how: "transfer", amount: 150_000_00},
		{say: "Please put down forty five thousand naira for Tolu, first term fees, he brought it himself", do: "cash", name: "GCA/003", amount: 45_000_00},
		{say: "All the people wey dey hold our school fees, show me their names one by one", do: "owes", whole: true},
		{say: "What have we made today in fees, I want to go to the bank", do: "today"},
	} {
		sd, _, ok := schoolLoose(c.say, w)
		if !ok || sd.Do != c.do || c.show != "" && sd.Show != c.show || c.how != sd.How || sd.AmountKobo != c.amount || sd.Class != c.in || sd.Whole != c.whole && c.do == "students" {
			t.Errorf("%q: %+v %v", c.say, sd, ok)
			continue
		}
		if c.name != "" && sd.Name != c.name && (c.do != "clear" || sd.Name[:3] != c.name[:3]) {
			t.Errorf("%q: name %q", c.say, sd.Name)
		}
	}
	// What is none of the school's to do: promised, not come, given out by
	// the school, planned, told, or of two students.
	for _, say := range []string{
		"Tolu Okafor promised she'll bring fifty thousand on Friday, let's see",
		"Ike Okafor say him send forty thousand since yesterday but I never see any alert",
		"I gave Tolu two thousand naira for transport home because nobody came to pick him",
		"Tolu Okafor won five thousand naira prize for the quiz",
		"If Ike's mother had paid the hundred thousand last week like she said we would have fixed the roof by now",
		"Next term we're thinking of raising the fees to one hundred and eighty thousand",
		"Ike too like play, but the boy sabi book well well",
		"Tolu and Ike brought twenty thousand and thirty thousand",
		"rain don spoil the assembly ground, we go use the hall tomorrow",
	} {
		if sd, _, ok := schoolLoose(say, w); ok {
			t.Errorf("%q read as %+v", say, sd)
		}
	}
	// A shop with a school: only words that are the school's.
	w.shop = true
	for _, say := range []string{"Tolu paid 5,000 cash", "how much is Tolu owing", "how many people bought today"} {
		if sd, _, ok := schoolLoose(say, w); ok {
			t.Errorf("shop: %q read as %+v", say, sd)
		}
	}
}

func TestSchoolClassSaid(t *testing.T) {
	for said, want := range map[string]string{
		"students in J S S two": "students in JSS 2", "J S S 2 B, quickly": "JSS 2 B, quickly", "JSS2A": "JSS 2A",
		"JSS 2, the A arm": "JSS 2 A", "we sold two bags": "we sold two bags",
	} {
		if got := schoolClassSaid(said); schoolKey(got) != schoolKey(want) {
			t.Errorf("%q: %q", said, got)
		}
	}
}

// Money asked for is not spent, and money given back did not come in.
func TestVoiceNotIn(t *testing.T) {
	for _, c := range []struct {
		say, action string
		not         bool
	}{
		{"the maths teacher is asking for salary advance, 30k", "money.spent", true},
		{"I paid the maths teacher salary advance, 30k", "money.spent", false},
		{"Ngozi Obi paid us twice for the uniform so I returned her five thousand", "owe.paid", true},
		{"we refunded Musa 5,000 he paid", "money.cash", true},
		{"Ngozi paid 5,000 when she returned", "owe.paid", false},
	} {
		if got := voiceNotDone(c.say, c.action); got != c.not {
			t.Errorf("%q as %s: %v", c.say, c.action, got)
		}
	}
}
