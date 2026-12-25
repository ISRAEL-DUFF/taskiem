package tongues

import (
	"bufio"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"

	"github.com/israel-duff/taskiem/engine/lang"
)

// Numbers as each language says them, with marks and without.
func TestNumbers(t *testing.T) {
	for _, x := range []struct {
		in   lang.Tag
		said string
		n    int64
	}{
		{lang.YO, "ẹgbẹ̀rún márùn-ún", 5000},
		{lang.YO, "egberun marun-un", 5000},
		{lang.YO, "ẹgbẹ̀rún lọ́nà àádọ́rùn-ún", 90_000},
		{lang.YO, "ẹgbẹ̀rún méjì àti ẹ̀ẹ́dẹ́gbẹ̀ta", 2500},
		{lang.YO, "ẹgbẹ̀rún márùndínláàádọ́ta", 45_000},
		{lang.YO, "ẹgbẹ̀rún méjìdínlógún", 18_000},
		{lang.YO, "ẹgbẹ̀rún lọ́nà ọgọ́rùn-ún", 100_000},
		{lang.YO, "ogún ẹgbẹ̀rún", 20_000},
		{lang.YO, "márùndínlọ́gọ́rùn-ún", 95},
		{lang.HA, "dubu ashirin da biyar", 25_000},
		{lang.HA, "dubu casa'in", 90_000},
		{lang.HA, "dubu casain", 90_000},
		{lang.HA, "dubu biyu da ɗari biyar", 2500},
		{lang.HA, "dubu biyu da dari biyar", 2500},
		{lang.HA, "dubu goma sha takwas", 18_000},
		{lang.HA, "dubu ɗari biyu da hamsin", 250_000},
		{lang.HA, "ɗari takwas", 800},
		{lang.IG, "puku iri itoolu", 90_000},
		{lang.IG, "puku naira iri anọ na ise", 45_000},
		{lang.IG, "otu puku na narị ise", 1500},
		{lang.IG, "puku abuo na nari ise", 2500},
		{lang.IG, "narị puku naira", 100_000},
		{lang.IG, "puku narị abụọ na iri ise", 250_000},
		{lang.IG, "iri na abụọ", 12},
	} {
		l := lists[x.in]
		w := l.split(x.said)
		if n, next, _, ok := l.number(w, 0); !ok || n != x.n || next != len(w) {
			t.Errorf("%s %q: %d, %d of %d words, %v; want %d", x.in, x.said, n, next, len(w), ok, x.n)
		}
	}
}

// A number that may be two is not read.
func TestNumbersInDoubt(t *testing.T) {
	for in, said := range map[lang.Tag]string{
		lang.HA: "Bisi ta biya ni dubu goma da biyar",      // 10,005, or 15,000 said short
		lang.IG: "anyị rere mudu garri iri puku anọ, cash", // ten and 4,000, or 40,000
	} {
		if got := Read(said, []lang.Tag{in}); len(got) != 1 || got[0].Kind != Unsure {
			t.Errorf("%s %q: %+v", in, said, got)
		}
	}
}

// What is said, as Taskiem's command: each language, and which way round a
// debt is.
func TestRead(t *testing.T) {
	for _, x := range []struct {
		in   lang.Tag
		said string
		kind Kind
		say  string
	}{
		{lang.YO, "Mo ta àpò ìrẹsì méjì, ẹgbẹ̀rún lọ́nà àádọ́rùn-ún, cash", Record, "sold 2 bags of rice for 90,000 cash"},
		{lang.HA, "Na sayar da buhu biyu na shinkafa a kan dubu casa'in", Record, "sold 2 bags of rice for 90,000"},
		{lang.IG, "E rere m akpa osikapa abụọ puku iri itoolu", Record, "sold 2 bags of rice for 90,000"},
		{lang.IG, "E resiri m Bisi otu akpa osikapa n'ụgwọ, puku iri anọ na ise", Record, "sold 1 bag of rice for 45,000 credit to Bisi"},
		{lang.HA, "bisi ta dauki kaya na dubu hudu, za ta biya gobe", Record, "Bisi owes 4,000 for goods"},

		// Who owes whom.
		{lang.YO, "Bisi jẹ mí ní ẹgbẹ̀rún méjì náírà", Record, "Bisi owes 2,000"},
		{lang.YO, "Mo jẹ Bisi ní ẹgbẹ̀rún méjì náírà", Mine, ""},
		{lang.HA, "Ina bin Bisi dubu uku", Record, "Bisi owes 3,000"},
		{lang.HA, "Bisi tana bina dubu uku", Mine, ""},
		{lang.IG, "Bisi ji m ụgwọ puku iri", Record, "Bisi owes 10,000"},
		{lang.IG, "E ji m Bisi ụgwọ puku iri", Mine, ""},

		// What has not happened.
		{lang.YO, "Mo máa ta àpò ìrẹsì méjì lọ́la", NotDone, ""},
		{lang.YO, "mi o ta iresi kankan lonii", NotDone, ""},
		{lang.HA, "Gobe zan sayar da buhun shinkafa biyu", NotDone, ""},
		{lang.HA, "ban sayar da shinkafa ba yau", NotDone, ""},
		{lang.HA, "idan Bisi ta biya dubu shida zan sayi kaya", NotDone, ""},
		{lang.IG, "M ga-ere akpa osikapa abụọ echi", NotDone, ""},
		{lang.IG, "anyi erebeghi garri taa", NotDone, ""},

		{lang.YO, "Èló ni mo tà lónìí?", Ask, "how much did i sell today?"},
		{lang.HA, "Nawa nake bin Bisi?", Ask, "how much does Bisi owe me?"},
		{lang.IG, "akpa osikapa ole ka o foro", Ask, "how many bags of rice are left?"},
		{lang.YO, "fagi lé e", Undo, "undo that"},
		{lang.HA, "soke shi", Undo, "undo that"},
		{lang.IG, "kagbuo ya", Undo, "undo that"},
		{lang.HA, "Ina kwana", Talk, ""},

		// What turns it into something else (the review of VT12): given
		// back, sent to, borrowed from, half of one, another day, only said.
		{lang.HA, "Na sayar da buhu biyu na shinkafa dubu casa'in amma ya mayar da su", Unsure, ""},
		{lang.YO, "Mo ta àpò ìrẹsì méjì, ẹgbẹ̀rún lọ́nà àádọ́rùn-ún, ó dá wọn padà", Unsure, ""},
		{lang.IG, "E rere m akpa osikapa abụọ puku iri itoolu, o weghachiri ya", Unsure, ""},
		{lang.YO, "Bisi ti dá ẹgbẹ̀rún méjì náírà padà", Record, "Bisi paid 2,000"},
		{lang.YO, "Mo fi ẹgbẹ̀rún márùn-ún ránṣẹ́ sí Bisi", Unsure, ""},
		{lang.YO, "Mo yá ẹgbẹ̀rún márùn-ún lọ́wọ́ Bisi", Mine, ""},
		{lang.YO, "Mo yá Bisi ní ẹgbẹ̀rún márùn-ún", Record, "Bisi owes 5,000"},
		{lang.HA, "Na sayar da buhu ɗaya da rabi na shinkafa dubu saba'in", Unsure, ""},
		{lang.YO, "Mo ta àpò ìrẹsì kan àti ààbọ̀, ẹgbẹ̀rún lọ́nà àádọ́rin", Unsure, ""},
		{lang.YO, "Mo ta àpò ìrẹsì kan, ẹgbẹ̀rún méjì ààbọ̀", Record, "sold 1 bag of rice for 2,500"},
		{lang.IG, "Akwụrụ m otu nde na ọkara maka rent", Record, "spent 1,500,000 on rent"},
		{lang.IG, "E rere m akpa osikapa abụọ puku iri itoolu na Mọnde", Unsure, ""},
		{lang.HA, "Na sayar da buhu biyu na shinkafa dubu casa'in ranar Litinin", Unsure, ""},
		{lang.HA, "Sunday ya biya ni dubu biyu", Record, "Sunday paid 2,000"},
		{lang.HA, "Tunde yace Bisi ta biya ni dubu biyu", Unsure, ""},
	} {
		got := Read(x.said, Languages)
		if len(got) != 1 || got[0].Language != x.in || got[0].Kind != x.kind || got[0].Say != x.say || got[0].Unknown != "" {
			t.Errorf("%s %q: %+v; want %v %q", x.in, x.said, got, x.kind, x.say)
		}
		// Spelt with letters made of parts, it is the same.
		if apart := Read(norm.NFD.String(x.said), Languages); len(apart) != 1 || apart[0].Say != x.say || apart[0].Kind != x.kind {
			t.Errorf("%s %q, its letters in parts: %+v", x.in, x.said, apart)
		}
	}
}

// One word not known is said; two, and it is not read.
func TestReadUnknown(t *testing.T) {
	got := Read("Na sayar da buhu biyu na shinkafa a kan dubu casa'in zumbuli", Languages)
	if len(got) != 1 || got[0].Kind != Record || got[0].Unknown != "zumbuli" {
		t.Errorf("one: %+v", got)
	}
	got = Read("Na sayar da buhu biyu na shinkafa zumbuli a kan dubu casa'in kwarto", Languages)
	if len(got) != 1 || got[0].Kind != Unsure {
		t.Errorf("two: %+v", got)
	}
}

// Several things said together are each read, and read the same alone.
func TestReadSeveral(t *testing.T) {
	got := Read("Na sayar da buhun shinkafa biyu dubu casa'in, na kashe dubu biyar a kan fetur", Languages)
	if len(got) != 2 || got[0].Say != "sold 2 bags of rice for 90,000" || got[1].Say != "spent 5,000 on fuel" || !Apart(got, Languages) {
		t.Errorf("%+v", got)
	}
}

// Nothing of English or Pidgin is taken for one of the three: every
// sentence of voice's own tests, and every message Taskiem has.
func TestEnglishIsNotRead(t *testing.T) {
	n := 0
	check := func(where, said string) {
		n++
		if got := Read(said, Languages); got != nil {
			t.Errorf("%s: %q is read as %+v", where, said, got)
		}
	}
	for _, f := range []string{"said", "everyday", "office", "school"} {
		h, err := os.Open("../../../evals/voice/" + f + ".jsonl")
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(h)
		for sc.Scan() {
			var c struct{ Say string }
			if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
				t.Fatal(err)
			}
			check(f, c.Say)
		}
		_ = h.Close()
	}
	for _, f := range []string{"en", "pcm"} {
		b, err := os.ReadFile("../../lang/messages/" + f + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			Messages map[string]struct{ Text string } `json:"messages"`
		}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		for id, x := range m.Messages {
			// One that shows a word of the languages is of them.
			if id != "" && !strings.ContainsFunc(x.Text, func(r rune) bool { return strings.ContainsRune("ẹọṣịụṅɗƙɓ", r) }) {
				check(f+" "+id, x.Text)
			}
		}
	}
	if n < 6000 {
		t.Fatalf("only %d sentences looked at", n)
	}
}

// The word lists are drafts until a named native speaker has been through
// them, and use only the tags there are.
func TestWordLists(t *testing.T) {
	for _, tag := range Languages {
		l := lists[tag]
		if l.Reviewed && len(l.Reviewers) == 0 {
			t.Errorf("%s: reviewed by no one named", tag)
		}
		if !l.Reviewed && !strings.HasPrefix(l.Status, "DRAFT, NOT REVIEWED") {
			t.Errorf("%s: a draft that does not say so", tag)
		}
		for k := range l.Words {
			if !slices.Contains(tags, k) {
				t.Errorf("%s: no tag %q", tag, k)
			}
		}
		// The same words, spelt the same, mean one thing: said twice, the
		// second is never read.
		seen := map[string]string{}
		for _, k := range slices.Sorted(maps.Keys(l.Words)) {
			for _, w := range l.Words[k] {
				if was, ok := seen[w]; ok {
					t.Errorf("%s: %q is under %s and %s", tag, w, was, k)
				}
				seen[w] = k
			}
		}
	}
}

// moreRead are how many of the more sentences (evals/voice/README.md) are
// read in each language. It only rises.
var moreRead = map[lang.Tag]int{lang.YO: 34, lang.HA: 41, lang.IG: 38}

// Sentences of many shapes, most of them not all known: what is read has
// the money that was said, and what did not happen is never a record.
func TestReadMore(t *testing.T) {
	h, err := os.Open("../../../evals/voice/languages-more.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = h.Close() }()
	read := map[lang.Tag]int{}
	sc := bufio.NewScanner(h)
	for sc.Scan() {
		var c struct {
			ID, Kind, Say, Means string
			Language             lang.Tag
			Naira                int64
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		var kinds []Kind
		var say []string
		for _, x := range Read(c.Say, Languages) {
			kinds = append(kinds, x.Kind)
			say = append(say, x.Say)
		}
		all := strings.Join(say, " + ")
		record := slices.Contains(kinds, Record)
		switch c.Kind {
		case "ask":
			if record {
				t.Errorf("%s: a question recorded: %q (%s) as %q", c.ID, c.Say, c.Means, all)
			}
			if slices.Contains(kinds, Ask) || slices.Contains(kinds, NotDone) {
				read[c.Language]++
			}
		case "no":
			if record {
				t.Errorf("%s: what did not happen recorded: %q (%s) as %q", c.ID, c.Say, c.Means, all)
			}
			if slices.Contains(kinds, NotDone) {
				read[c.Language]++
			}
		default:
			if !record || slices.Contains(kinds, Unsure) || slices.Contains(kinds, NotDone) {
				continue
			}
			if c.Naira > 0 && !strings.Contains(all, figures(c.Naira)) && !strings.Contains(all, "each") {
				t.Errorf("%s: %q (%s) as %q, without ₦%s", c.ID, c.Say, c.Means, all, figures(c.Naira))
				continue
			}
			read[c.Language]++
		}
	}
	for l, n := range moreRead {
		if read[l] < n {
			t.Errorf("%s: %d read, was %d", l, read[l], n)
		} else if read[l] > n {
			t.Logf("%s: %d read now: raise moreRead", l, read[l])
		}
	}
}
