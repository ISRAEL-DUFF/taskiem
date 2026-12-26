package schools

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// The words a teacher reads aloud, read as pairs of a name and a score
// (voice.md §29): numbers in words, halves, "ten over ten", absent, over
// the top mark, a name not in the class, a student said twice.
func TestReadingWords(t *testing.T) {
	show := func(ps []heardScore) string {
		var b []string
		for _, p := range ps {
			v := "ABS"
			if p.Value != nil {
				v = fmtScore(*p.Value)
			}
			b = append(b, p.Name+"="+v)
		}
		return strings.Join(b, "; ")
	}
	for _, c := range []struct{ said, want, tail string }{
		{"Amina Yusuf eight, Bola Ade nine", "Amina Yusuf=8; Bola Ade=9", ""},
		{"Amina Yusuf 7.5 and Bola Ade seven and a half", "Amina Yusuf=7.5; Bola Ade=7.5", ""},
		{"Kelechi seven point five. Tunde six and half", "Kelechi=7.5; Tunde=6.5", ""},
		{"Amina ten over ten, Bola nine out of ten, Chidi 10/10", "Amina=10; Bola=9; Chidi=10", ""},
		{"Amina absent. Bola not there, Chidi no show, Dayo didn't write, Ebube ABS", "Amina=ABS; Bola=ABS; Chidi=ABS; Dayo=ABS; Ebube=ABS", ""},
		{"Okay so CA2. eight. Amina Yusuf has got twelve", "Amina Yusuf=12", ""},
		{"Musa twenty five, Ngozi sixty-five, Obi a hundred", "Musa=25; Ngozi=65; Obi=100", ""},
		{"Amina eight Bola", "Amina=8", "Bola"},
		{"Amina zero, Bola half", "Amina=0; Bola=0.5", ""},
	} {
		got, tail := readingWords(c.said)
		if show(got) != c.want || tail != c.tail {
			t.Errorf("%q: %q (tail %q), want %q (tail %q)", c.said, show(got), tail, c.want, c.tail)
		}
	}
}

func TestReadingMatchesTheRegister(t *testing.T) {
	st := func(name string) enrolledStudent { return enrolledStudent{ID: uuid.New(), Name: name} }
	amina, bola, ebube, chidi, kele := st("Amina Yusuf"), st("Bola Adé"), st("Ebube Eze"), st("Chidi Eze"), st("Kelechi Chukwuemeka Umeh")
	class := []enrolledStudent{amina, bola, ebube, chidi, kele}
	for _, c := range []struct {
		heard string
		want  *enrolledStudent
		fits  int
	}{
		{"Amina Yusuf", &amina, 0},
		{"Yusuf Amina", &amina, 0},
		{"amina", &amina, 0},
		{"Yusuf", &amina, 0},
		{"Bola Ade", &bola, 0},      // accents
		{"BOLA", &bola, 0},          // case
		{"Aminah Yusuf", &amina, 0}, // one letter off
		{"Kelechi Umeh", &kele, 0},  // first and last
		{"Ebube Eze", &ebube, 0},
		{"Eze", nil, 2}, // two in the class
		{"Chinedu", nil, 0},
		{"okay next Chidi Eze", &chidi, 0},
		// VF1 vf-score-name: a first name not in the class is someone
		// else, never the classmate with the same surname: a doubt,
		// with that classmate offered.
		{"Halima Yusuf", nil, 1},
		{"Musa Ebube", nil, 1},
		{"okay Halima Yusuf", nil, 1},
	} {
		id, ok, fits := matchStudent(c.heard, class)
		switch {
		case c.want != nil && (!ok || id != c.want.ID):
			t.Errorf("%q: %v %v, want %s", c.heard, id, ok, c.want.Name)
		case c.want == nil && (ok || len(fits) != c.fits):
			t.Errorf("%q: matched %v, fits %d (want %d)", c.heard, ok, len(fits), c.fits)
		}
	}
}

func TestReadingDraftHears(t *testing.T) {
	st := func(name string) enrolledStudent { return enrolledStudent{ID: uuid.New(), Name: name} }
	amina, bola, kele := st("Amina Yusuf"), st("Bola Ade"), st("Kelechi Umeh")
	class := []enrolledStudent{amina, bola, kele}
	b := newReadingBody()
	b.hear(1, "Amina Yusuf eight Bola Ade twelve", class)
	b.hear(2, "Chinedu six. Amina Yusuf nine", class) // said twice: the later wins
	if r := b.Rows[amina.ID.String()]; r.Value == nil || *r.Value != 9 || r.Heard != "nine" {
		t.Fatalf("Amina said twice: %+v", r)
	}
	if r := b.Rows[bola.ID.String()]; r.Value == nil || *r.Value != 12 {
		t.Fatalf("Bola: %+v", r)
	}
	if len(b.Doubts) != 1 || b.Doubts[0].Name != "Chinedu" || *b.Doubts[0].Value != 6 || b.Doubts[0].After != "Bola Ade" {
		t.Fatalf("doubts: %+v", b.Doubts)
	}
	// Over the top mark: 1.2 (tenfold) or the top.
	if c := fmt.Sprint(overChoices(12, 10)); c != "[{1.2 1.2} {10 10}]" {
		t.Errorf("over 10: %s", c)
	}
	if c := fmt.Sprint(overChoices(150, 10)); c != "[{10 10}]" {
		t.Errorf("150 over 10: %s", c)
	}
	// A name not placed: those with no score yet, nearest first, then none.
	scored := map[uuid.UUID]bool{amina.ID: true, bola.ID: true}
	if c := nameChoices(b.Doubts[0], class, scored); len(c) != 2 || c[0].Value != kele.ID.String() || c[1].Value != "none" {
		t.Errorf("choices: %v", c)
	}
	// A name said at the end of a part, its score in the next.
	b.hear(3, "Kelechi", class)
	b.hear(4, "Umeh absent", class)
	if r := b.Rows[kele.ID.String()]; !r.Absent {
		t.Fatalf("carried over: %+v %q", r, b.Tail)
	}
}

// VF1 vf-score-name: a name not in the class is a doubt, so Submit waits,
// and it never overwrites the classmate it sounds like.
func TestReadingNameNotInClassIsADoubt(t *testing.T) {
	st := func(name string) enrolledStudent { return enrolledStudent{ID: uuid.New(), Name: name} }
	amina, bello := st("Amina Yusuf"), st("Bello Ahmed")
	class := []enrolledStudent{amina, bello}
	b := newReadingBody()
	b.hear(1, "Amina Yusuf twelve. Halima Yusuf eight", class)
	if r := b.Rows[amina.ID.String()]; r.Value == nil || *r.Value != 12 {
		t.Fatalf("Amina kept at 12: %+v", r)
	}
	if len(b.Doubts) != 1 || b.Doubts[0].Name != "Halima Yusuf" || len(b.Doubts[0].Fits) != 1 || b.Doubts[0].Fits[0] != amina.ID.String() {
		t.Fatalf("Halima Yusuf a doubt offering Amina: %+v", b.Doubts)
	}
}

// VF9 vf-gap-score-fix: corrections said inside a reading change the row:
// "no, Bola eight" keeps the later score; "clear Tunde" takes his out.
func TestReadingSpokenCorrections(t *testing.T) {
	st := func(name string) enrolledStudent { return enrolledStudent{ID: uuid.New(), Name: name} }
	bola, tunde, amina := st("Bola Ade"), st("Tunde Okafor"), st("Amina Yusuf")
	class := []enrolledStudent{bola, tunde, amina}
	b := newReadingBody()
	b.hear(1, "Bola seven, Tunde nine. No, Bola eight. Amina twelve", class)
	if r := b.Rows[bola.ID.String()]; r.Value == nil || *r.Value != 8 {
		t.Fatalf("no, Bola eight: %+v", r)
	}
	if len(b.Doubts) != 0 {
		t.Fatalf("a correction is no name: %+v", b.Doubts)
	}
	b.hear(2, "I mean Amina eleven. Clear Tunde", class)
	if r := b.Rows[amina.ID.String()]; r.Value == nil || *r.Value != 11 {
		t.Fatalf("I mean Amina eleven: %+v", r)
	}
	if _, ok := b.Rows[tunde.ID.String()]; ok || b.Tail != "" {
		t.Fatalf("clear Tunde: %+v %q", b.Rows, b.Tail)
	}
	// A clear with a score said after it: the first name out, the next scored.
	b.hear(3, "Tunde ten. Clear Tunde Bola Ade six", class)
	if _, ok := b.Rows[tunde.ID.String()]; ok {
		t.Fatalf("Tunde not cleared: %+v", b.Rows)
	}
	if r := b.Rows[bola.ID.String()]; r.Value == nil || *r.Value != 6 {
		t.Fatalf("Bola after the clear: %+v", r)
	}
	// A name not placed can be cleared too.
	b.hear(4, "Chinedu five. Remove Chinedu", class)
	if len(b.Doubts) != 0 {
		t.Fatalf("doubt not cleared: %+v", b.Doubts)
	}
}

// Review of VF9: a correction with no name scores the one heard last; a
// clear said last in a part keeps the name after it for the next part.
func TestReadingCorrectionsReviewed(t *testing.T) {
	st := func(name string) enrolledStudent { return enrolledStudent{ID: uuid.New(), Name: name} }
	bola, tunde := st("Bola Ade"), st("Tunde Okafor")
	class := []enrolledStudent{bola, tunde}
	for _, said := range []string{"Bola seven, no, eight. Tunde nine", "Bola seven, I mean eight. Tunde nine", "Bola seven sorry eight Tunde nine"} {
		b := newReadingBody()
		b.hear(1, said, class)
		if r := b.Rows[bola.ID.String()]; r.Value == nil || *r.Value != 8 {
			t.Fatalf("%q: Bola %+v", said, r)
		}
		if r := b.Rows[tunde.ID.String()]; r.Value == nil || *r.Value != 9 || len(b.Doubts) != 0 {
			t.Fatalf("%q: Tunde %+v, doubts %+v", said, r, b.Doubts)
		}
	}
	b := newReadingBody()
	b.hear(1, "Tunde nine. Clear Tunde, Bola", class)
	b.hear(2, "eight", class)
	if _, ok := b.Rows[tunde.ID.String()]; ok {
		t.Fatalf("Tunde not cleared: %+v", b.Rows)
	}
	if r := b.Rows[bola.ID.String()]; r.Value == nil || *r.Value != 8 {
		t.Fatalf("Bola carried to the next part: %+v %q", r, b.Tail)
	}
}

// Review of VF9: a clear before another name takes the longest name that
// fits, never leaving its surname on the next.
func TestReadingClearTakesTheWholeName(t *testing.T) {
	st := func(name string) enrolledStudent { return enrolledStudent{ID: uuid.New(), Name: name} }
	tunde, bola := st("Tunde Bakare"), st("Bola Ade")
	class := []enrolledStudent{tunde, bola}
	b := newReadingBody()
	b.hear(1, "Tunde Bakare nine. Clear Tunde Bakare Bola eight", class)
	if _, ok := b.Rows[tunde.ID.String()]; ok {
		t.Fatalf("Tunde not cleared: %+v", b.Rows)
	}
	if r := b.Rows[bola.ID.String()]; r.Value == nil || *r.Value != 8 || len(b.Doubts) != 0 {
		t.Fatalf("Bola's eight: %+v, doubts %+v", r, b.Doubts)
	}
	// Said last in a part, the next part its score.
	b = newReadingBody()
	b.hear(1, "Tunde Bakare nine. Clear Tunde Bakare, Bola", class)
	b.hear(2, "seven", class)
	if _, ok := b.Rows[tunde.ID.String()]; ok {
		t.Fatalf("Tunde not cleared at the end of a part: %+v", b.Rows)
	}
	if r := b.Rows[bola.ID.String()]; r.Value == nil || *r.Value != 7 || len(b.Doubts) != 0 {
		t.Fatalf("Bola carried on: %+v, doubts %+v", r, b.Doubts)
	}
}
