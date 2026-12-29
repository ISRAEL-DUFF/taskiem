package lang_test

import (
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/lang"
)

// Every draft passes the checks a reviewed text is held to: else nobody could
// say yes to it.
func TestDraftsPassTheirOwnChecks(t *testing.T) {
	for _, info := range lang.All() {
		if info.Tag == lang.EN {
			continue
		}
		rows, err := lang.Rows(info.Tag, nil)
		if err != nil {
			t.Fatal(err)
		}
		lists := 0
		for _, r := range rows {
			if fault := lang.CheckText(info.Tag, r.ID, r.Text); fault != "" {
				t.Errorf("%s %s: %s", info.Tag, r.ID, fault)
			}
			if lang.IsList(r.ID) {
				lists++
				if strings.Contains(r.Where, "{x}") || strings.HasPrefix(r.Where, " ") {
					t.Errorf("%s: says nothing of what it is for: %q", r.ID, r.Where)
				}
			}
			if r.Reviewed {
				t.Errorf("%s %s is reviewed", info.Tag, r.ID)
			}
		}
		if lists < 60 {
			t.Errorf("%s: only %d word lists", info.Tag, lists)
		}
	}
}

func TestUseWhatWasReviewed(t *testing.T) {
	t.Cleanup(func() { _, _ = lang.Use(nil) })
	en := func(id string) string { return lang.Default().File(lang.EN).Messages[id].Text }
	now := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	before := lang.Default().Text(lang.YO, "menu.same_word")
	list := []lang.Checked{
		{Language: lang.YO, ID: "menu.now_keep", Text: "Tẹ́lẹ̀: {value}. Fi *same* ránṣẹ́.", English: en("menu.now_keep"), Reviewer: "Ada Obi", On: now},
		{Language: lang.YO, ID: "menu.same_word", Text: "bákan náà", English: "what it said once", Reviewer: "Ada Obi", On: now},
		{Language: lang.YO, ID: "lang.switched", Text: "no place for the value", English: en("lang.switched"), Reviewer: "Ada Obi", On: now},
		{Language: lang.YO, ID: "words.phrases.help", Text: "ẹ gbà mí o\nkí lo lè ṣe", Reviewer: "Ada Obi", On: now},
		{Language: lang.EN, ID: "menu.same_word", Text: "changed", English: "same", Reviewer: "Ada Obi", On: now},
		{Language: lang.YO, ID: "gone.message", Text: "x", English: "x", Reviewer: "Ada Obi", On: now},
	}
	left, err := lang.Use(list)
	if err != nil {
		t.Fatal(err)
	}
	why := map[string]string{}
	for _, l := range left {
		why[l.ID] = l.Why
	}
	if len(left) != 3 || !strings.Contains(why["menu.same_word"], "English changed") || !strings.Contains(why["lang.switched"], "missing") || !strings.Contains(why["gone.message"], "no longer sends") {
		t.Errorf("left out: %+v", left)
	}
	c := lang.Default()
	if got := c.Text(lang.YO, "menu.now_keep", "value", "5"); got != "Tẹ́lẹ̀: 5. Fi *same* ránṣẹ́." || !c.Reviewed(lang.YO, "menu.now_keep") {
		t.Errorf("reviewed text: %q", got)
	}
	if got := c.Text(lang.YO, "menu.same_word"); got != before || c.Reviewed(lang.YO, "menu.same_word") {
		t.Errorf("one whose English changed is used: %q", got)
	}
	if c.Reviewed(lang.YO, "lang.switched") || c.Text(lang.EN, "menu.same_word") != "same" {
		t.Error("a text that breaks a rule is used, or English is changed")
	}
	if m, ok := lang.MatchIntent("Ẹ gbà mí o!", []lang.Tag{lang.YO}); !ok || m.Intent != lang.IntentHelp {
		t.Errorf("the reviewed word is not known: %+v", m)
	}
	rows, err := lang.Rows(lang.YO, list)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]lang.Row{}
	for _, r := range rows {
		seen[r.ID] = r
	}
	if r := seen["words.phrases.help"]; !r.Reviewed || r.Text != "ẹ gbà mí o\nkí lo lè ṣe" {
		t.Errorf("the list is shown as %+v", r)
	}
	if r := seen["menu.same_word"]; !r.Changed || r.Reviewed {
		t.Errorf("one whose English changed: %+v", r)
	}
	if f := c.File(lang.YO); f.Reviewed || len(f.Reviewers) != 1 || f.Reviewers[0] != "Ada Obi, 2026-12-29" {
		t.Errorf("reviewers %v, all reviewed %v", f.Reviewers, f.Reviewed)
	}
	// All of it, every time: nothing is left of what is taken back.
	if _, err := lang.Use(nil); err != nil || lang.Default().Reviewed(lang.YO, "menu.now_keep") {
		t.Errorf("still reviewed (%v)", err)
	}
	if _, ok := lang.MatchIntent("ẹ gbà mí o", []lang.Tag{lang.YO}); ok {
		t.Error("the word is still known")
	}
}

func TestCheckText(t *testing.T) {
	for _, c := range []struct{ id, text, want string }{
		{"menu.now_keep", "Tẹ́lẹ̀. Fi *same* ránṣẹ́.", "{value} is missing"},
		{"menu.now_keep", "{value} {name} *same*", "{name} is not in the English"},
		{"menu.now_keep", "{value} {Value} *same*", "out of place"},
		{"menu.now_keep", "{value}. Fi bákan náà ránṣẹ́.", "*same* is missing"},
		{"menu.now_keep", "{value} *same", "a * is missing"},
		{"menu.now_keep", "{value} *same* \ufffd", "did not survive"},
		{"menu.now_keep", " ", "no words"},
		{"button.approve", "Ọ̀rọ̀ tó gùn jù fún bọ́tìnì kan", "a button holds 20"},
		{"rider.btn.accept", "Mo gbà láti gbé e lọ báyìí", "a button holds 20"},
		{"words.phrases.help", "\n", "no words"},
		{"words.phrases.help", "status", "in English already"},
		{"words.phrases.help", "a, b", "one on each line"},
		{"words.phrases.nothing", "a", "no longer uses"},
		{"no.such", "a", "no longer sends"},
	} {
		if got := lang.CheckText(lang.YO, c.id, c.text); !strings.Contains(got, c.want) {
			t.Errorf("%s %q: %q, want %q", c.id, c.text, got, c.want)
		}
	}
}

// Word lists are checked as they would all stand together, not against what is
// used just now: a word moves from one to another, and stays moved after a
// restart.
func TestWordListsStandTogether(t *testing.T) {
	t.Cleanup(func() { _, _ = lang.Use(nil) })
	rows, err := lang.Rows(lang.YO, nil)
	if err != nil {
		t.Fatal(err)
	}
	stands := map[string]string{}
	for _, r := range rows {
		stands[r.ID] = r.Text
	}
	const from, to = "words.phrases.help", "words.phrases.status"
	word, rest, _ := strings.Cut(stands[from], "\n")
	if rest == "" {
		t.Fatal("no two words to move one of")
	}
	moved := []lang.ListText{{ID: to, Text: stands[to] + "\n" + word}, {ID: from, Text: rest}}
	if w := lang.CheckLists(lang.YO, stands, moved); len(w) != 0 {
		t.Errorf("a word moved: %v", w)
	}
	// Without the list it leaves, it is in two.
	if w := lang.CheckLists(lang.YO, stands, moved[:1]); !strings.Contains(w[to], "already") {
		t.Errorf("a word in two lists: %v", w)
	}
	// The later of two that add one is wrong, and only that.
	both := []lang.ListText{{ID: from, Text: stands[from] + "\nọ̀rọ̀ tuntun"}, {ID: to, Text: stands[to] + "\nọ̀rọ̀ tuntun"}}
	if w := lang.CheckLists(lang.YO, stands, both); len(w) != 1 || w[to] == "" {
		t.Errorf("one word added to two: %v", w)
	}
	// Moved, it cannot be put back where it came from alone.
	after := map[string]string{from: rest, to: stands[to] + "\n" + word}
	if w := lang.CheckLists(lang.YO, after, []lang.ListText{{ID: from, Text: stands[from]}}); w[from] == "" {
		t.Error("a word put back into its first list is in two")
	}

	var list []lang.Checked
	for _, l := range moved {
		list = append(list, lang.Checked{Language: lang.YO, ID: l.ID, Text: l.Text, Reviewer: "Ada Obi", On: time.Now()})
	}
	means := func(when string, want lang.Intent) {
		t.Helper()
		if m, ok := lang.MatchIntent(word, []lang.Tag{lang.YO}); !ok || m.Intent != want {
			t.Errorf("%s: %q means %+v, want %s", when, word, m, want)
		}
	}
	// Used over what came with Taskiem (a restart), and over themselves.
	for _, when := range []string{"at first", "again"} {
		if left, err := lang.Use(list); err != nil || len(left) != 0 {
			t.Fatalf("%s: left out %+v (%v)", when, left, err)
		}
		means(when, lang.IntentStatus)
	}
	// What it moved from is taken back: the word is there again, and only there.
	left, err := lang.Use(list[:1])
	if err != nil || len(left) != 1 || left[0].ID != to {
		t.Fatalf("left out %+v (%v)", left, err)
	}
	means("taken back", lang.IntentHelp)
}
