package schools

import (
	"os"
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

// TestWriteSampleCard writes a sample card to look at, when asked.
func TestWriteSampleCard(t *testing.T) {
	out := os.Getenv("TASKIEM_CARD_OUT")
	if out == "" {
		t.Skip("set TASKIEM_CARD_OUT to write a sample card")
	}
	d := sampleCard(DefaultResultsSetup(), "First term", "2026/2027")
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
