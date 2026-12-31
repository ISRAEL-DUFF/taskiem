package schools

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// A card's code: eight of the letters and digits that can't be misread,
// typed in any case with spaces or dashes; what its check shows opens
// with the code and the card it was sealed for only.
func TestCardCodes(t *testing.T) {
	for range 50 {
		c := newCode()
		if got, ok := CardCode(ShowCode(c)); !ok || got != c {
			t.Fatalf("%q: %q %v", c, got, ok)
		}
	}
	for typed, want := range map[string]string{"7kq4-29xm": "7KQ429XM", " 7KQ4 29XM ": "7KQ429XM"} {
		if got, ok := CardCode(typed); !ok || got != want {
			t.Errorf("%q: %q %v", typed, got, ok)
		}
	}
	for _, bad := range []string{"7KQ429X", "7KQ429XMM", "7KQ4O9XM", "7KQ4I9XM", "7KQ4109X", "7KQ4/29X"} {
		if _, ok := CardCode(bad); ok {
			t.Errorf("%q read as a code", bad)
		}
	}
	card := uuid.New()
	avg := 76.3
	ct, err := SealCardCheck("7KQ429XM", card, CardCheck{Student: "Chidinma Okafor", Average: &avg})
	if err != nil {
		t.Fatal(err)
	}
	if v, err := OpenCardCheck("7KQ429XM", card, ct); err != nil || v.Student != "Chidinma Okafor" || *v.Average != 76.3 {
		t.Fatalf("opened: %+v %v", v, err)
	}
	if _, err := OpenCardCheck("7KQ429XN", card, ct); err == nil {
		t.Fatal("another code opened it")
	}
	if _, err := OpenCardCheck("7KQ429XM", uuid.New(), ct); err == nil {
		t.Fatal("it opened for another card")
	}
}

// A sample card draws, in a school's look, with and without positions.
func TestSampleCardDraws(t *testing.T) {
	setup := DefaultResultsSetup()
	for _, c := range []struct {
		pos  bool
		year []string
	}{{true, nil}, {false, nil}, {true, []string{"First term", "Second term", "Third term"}}, {false, []string{"First term", "Second term", "Third term"}}} {
		pos := c.pos
		setup.ShowPositions = pos
		d := sampleCard(setup, "First term", "2026/2027")
		sampleYear(&d, c.year)
		d.HeadName, d.HeadTitle, d.NextTerm = "Mrs A. Adeyemi", "Head teacher", "Monday 12 January 2027"
		out, err := renderCards("t", cardLook{name: "Bright Stars Academy", color: "#1d4ed8", address: "12 Adeola Odeku Street, Lagos"},
			[]drawnCard{{data: d, name: "Ada Example", code: "7KQ429XM"}}, "https://forms.taskiem.test")
		if err != nil || len(out) < 1000 || string(out[:5]) != "%PDF-" {
			t.Fatalf("positions %v: %v %d", pos, err, len(out))
		}
	}
}

// fullSetup is a set-up with as much on a card as there can be: six
// assessments and twelve ratings.
func fullSetup() ResultsSetup {
	setup := DefaultResultsSetup()
	setup.ShowPositions = true
	setup.Assessments = []Assessment{{"First test", 10}, {"Second test", 10}, {"Assignment", 10}, {"Project", 10}, {"Practical", 10}, {"Exam", 50}}
	setup.Ratings = []string{"Punctuality", "Neatness", "Politeness", "Honesty", "Relationship with others", "Self-control", "Leadership", "Attentiveness", "Handwriting", "Sports", "Music", "Crafts"}
	return setup
}

// fillCard gives a card long comments and many subjects.
func fillCard(d *CardData) {
	long := strings.Repeat("Ọlá has worked hard all term and shows real promise in every subject, though she must read more widely and take care with her handwriting. ", 4)
	d.Teacher, d.Head = long, long
	for len(d.Subjects) < 14 {
		sb := d.Subjects[len(d.Subjects)%6]
		sb.Name = "Yorùbá Language " + strconv.Itoa(len(d.Subjects))
		d.Subjects = append(d.Subjects, sb)
	}
}

// TestFullCardKeepsToThePage draws the fullest card there can be, with four
// terms in its session: it still draws.
func TestFullCardKeepsToThePage(t *testing.T) {
	d := sampleCard(fullSetup(), "Fourth term", "2026/2027")
	fillCard(&d)
	sampleYear(&d, []string{"First term", "Second term", "Third term", "Fourth term"})
	out, err := renderCards("t", cardLook{name: "Bright Stars Academy", color: "#1d4ed8"}, []drawnCard{{data: d, name: "Adébáyọ̀ Ọlá-Ṣàngó", code: "7KQ429XM"}}, "")
	if err != nil || string(out[:5]) != "%PDF-" {
		t.Fatal(err)
	}
}

// TestWriteSampleCard writes a sample card to look at, when asked.
func TestWriteSampleCard(t *testing.T) {
	out := os.Getenv("TASKIEM_CARD_OUT")
	if out == "" {
		t.Skip("set TASKIEM_CARD_OUT to write a sample card")
	}
	setup := DefaultResultsSetup()
	if os.Getenv("TASKIEM_CARD_FULL") != "" {
		setup = fullSetup()
	}
	d := sampleCard(setup, "First term", "2026/2027")
	if os.Getenv("TASKIEM_CARD_FULL") != "" {
		fillCard(&d)
	}
	d.HeadName, d.HeadTitle, d.NextTerm = "Mrs A. Adeyemi", "Head teacher", "Monday 12 January 2027"
	d.Subjects[2].Missed, d.Subjects[2].Counted, d.Subjects[2].Grade, d.Subjects[2].Word = true, false, "ABS", "Absent"
	d.Subjects[2].Scores[len(d.Subjects[2].Scores)-1] = nil
	if os.Getenv("TASKIEM_CARD_YEAR") != "" {
		d.Term = "Third term"
		sampleYear(&d, []string{"First term", "Second term", "Third term"})
		d.Subjects[2].Left[2] = true
		d.Subjects[2].Terms[2] = &d.Subjects[2].Total
	}
	pdfBytes, err := renderCards("t", cardLook{name: "Bright Stars Academy", color: "#1d4ed8", address: "12 Adeola Odeku Street, Victoria Island, Lagos · 0803 000 0000"},
		[]drawnCard{{data: d, name: "Chidinma Okafor", code: "7KQ429XM", made: time.Now()}, {data: d, name: "Chidinma Okafor", preview: true}}, "https://forms.taskiem.test")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, pdfBytes, 0o600); err != nil {
		t.Fatal(err)
	}
}

// Students who share a name get files of their own in a class's zip.
func TestUniqueNames(t *testing.T) {
	seen := map[string]bool{}
	var got []string
	for _, n := range []string{"Ada Obi.pdf", "Ada Obi.pdf", "Ada Obi.pdf", "Ada Obi (2).pdf", "Bola.pdf"} {
		got = append(got, uniqueName(seen, n))
	}
	if strings.Join(got, "|") != "Ada Obi.pdf|Ada Obi (2).pdf|Ada Obi (3).pdf|Ada Obi (2) (2).pdf|Bola.pdf" {
		t.Fatal(got)
	}
}

// A picture claiming more pixels than can be drawn is left out.
func TestDecodeImageRefusesHugePictures(t *testing.T) {
	// A PNG header saying 50000 by 50000, with nothing after it.
	huge := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\xc3\x50\x00\x00\xc3\x50\x08\x02\x00\x00\x00\x00\x00\x00\x00")
	if decodeImage(huge) != nil {
		t.Fatal("a huge picture was decoded")
	}
}

// A card is made again only for a change to the student's own result.
func TestSameCard(t *testing.T) {
	d := sampleCard(DefaultResultsSetup(), "First term", "2026/2027")
	kept, _ := json.Marshal(d)
	same := func(change func(*CardData)) bool {
		var e CardData
		_ = json.Unmarshal(kept, &e)
		change(&e)
		return sameCard(kept, e)
	}
	open := 61
	for name, c := range map[string]func(*CardData){
		"the class renamed":       func(e *CardData) { e.Class = "JSS 1 Gold" },
		"the term renamed":        func(e *CardData) { e.Term = "1st term" },
		"the admission number":    func(e *CardData) { e.Admission = "BSA/2026/001" },
		"the subjects reordered":  func(e *CardData) { e.Subjects[0], e.Subjects[1] = e.Subjects[1], e.Subjects[0] },
		"the days open":           func(e *CardData) { e.DaysOpen = &open },
		"a class average":         func(e *CardData) { v := 12.0; e.Subjects[0].Average = &v },
		"the head teacher's name": func(e *CardData) { e.HeadName = "Mr B. Bello" },
	} {
		if !same(c) {
			t.Errorf("%s remakes the card", name)
		}
	}
	for name, c := range map[string]func(*CardData){
		"a score":          func(e *CardData) { v := 1.0; e.Subjects[0].Scores[0] = &v },
		"a comment":        func(e *CardData) { e.Teacher = "Well done." },
		"the days present": func(e *CardData) { v := 3; e.DaysPresent = &v },
		"a subject gone":   func(e *CardData) { e.Subjects = e.Subjects[1:] },
	} {
		if same(c) {
			t.Errorf("%s leaves the card as it was", name)
		}
	}
}

// A family is told of a correction only when its own child's result
// changed: a classmate's move in one subject makes a new card, no message.
func TestSameOwnResult(t *testing.T) {
	avg := 60.0
	card := CardData{Positions: true, Position: 2, Of: 5, Average: &avg, Subjects: []CardSubject{{Name: "Mathematics", Total: 60, Grade: "B", Position: 1}}}
	kept, err := json.Marshal(card)
	if err != nil {
		t.Fatal(err)
	}
	with := func(f func(*CardData)) CardData {
		d := card
		d.Subjects = append([]CardSubject(nil), card.Subjects...)
		f(&d)
		return d
	}
	moved := with(func(d *CardData) { d.Subjects[0].Position = 2; d.Tied = true })
	if sameCard(kept, moved) || !sameOwnResult(kept, moved) {
		t.Fatal("a place in one subject makes a new card and messages no one")
	}
	for what, d := range map[string]CardData{
		"a score":            with(func(d *CardData) { d.Subjects[0].Total = 61 }),
		"a grade":            with(func(d *CardData) { d.Subjects[0].Grade = "A" }),
		"the average":        with(func(d *CardData) { a := 61.0; d.Average = &a }),
		"the place in class": with(func(d *CardData) { d.Position = 3 }),
	} {
		if sameOwnResult(kept, d) {
			t.Fatal(what + " changed: the family is told")
		}
	}
}
