package saved

import (
	"slices"
	"strings"
	"testing"
)

// Who a title names: its leading name words, folded, before a word that
// says what it is.
func TestPersonWords(t *testing.T) {
	for _, c := range []struct{ title, want, shown string }{
		{"Adeyemi GTB", "adeyemi", "Adeyemi"},
		{"Adeyemi", "adeyemi", "Adeyemi"},
		{"adeyemi-opay", "adeyemi", "adeyemi"},
		{"Ádéyẹmí Guaranty Trust Bank", "adeyemi", "Ádéyẹmí"},
		{"Mum home", "mum", "Mum"},
		{"My mum's shop", "mum", "mum"},
		{"Adeyemi Bello First Bank", "adeyemi bello", "Adeyemi Bello"},
		{"BELLO ADEYEMI JOHN", "bello adeyemi john", "BELLO ADEYEMI JOHN"},
		{"GTB Adeyemi", "adeyemi", "Adeyemi"},
		{"Unity Bello", "unity bello", "Unity Bello"}, // an everyday bank word, at the start: a name
		{"Bola Access", "bola", "Bola"},
		{"Mr Adeyemi MTN line", "adeyemi", "Adeyemi"},
		{"Home", "", ""},
		{"GTB 2", "", ""},
		{"Office (Lekki)", "", ""}, // a place, not a person
		// Relationship and role words: about someone related, never the
		// person (the founder's word, 6 December 2026).
		{"Chidi's wife", "chidi ~wife", "Chidi wife"},
		{"Chidi's wife GTB", "chidi ~wife", "Chidi wife"},
		{"Tunde driver", "tunde ~driver", "Tunde driver"},
		{"Mama Chi", "chi ~mama", "Mama Chi"},
		{"Iya Bisi Opay", "bisi ~iya", "Iya Bisi"},
		{"Uncle Tunde", "tunde ~uncle", "Uncle Tunde"},
		{"Mama", "mama", "Mama"},
		{"Landlord", "landlord", "Landlord"},
		{"Mr. & Mrs. Bello", "bello ~couple", "Bello"},
		{"Tunde and Bisi", "tunde bisi ~couple", "Tunde Bisi"},
		{"Alhaji Bello", "bello", "Bello"}, // an honorific: the person
		// Banks' names that are also given names.
		{"Taj Bello", "taj bello", "Taj Bello"},
		{"Kuda Musa", "kuda musa", "Kuda Musa"},
		{"Kuda Bank Musa", "musa", "Musa"},
		{"Kuda", "", ""},
		{"Musa Kuda", "musa", "Musa"},
		{"O'Brien", "obrien", "O'Brien"},
		{"Sean O'Brien's GTB", "sean obrien", "Sean O'Brien"},
	} {
		k, s := PersonWords(c.title)
		if got := strings.Join(k, " "); got != c.want || s != c.shown {
			t.Errorf("%q: %q (%q), want %q (%q)", c.title, got, s, c.want, c.shown)
		}
	}
}

func ids(ss []Suggestion) []string {
	var out []string
	for _, s := range ss {
		out = append(out, s.Name+":"+strings.Join(s.Things, ","))
	}
	return out
}

func TestSuggest(t *testing.T) {
	t.Run("one person's things", func(t *testing.T) {
		got := Suggest([]Thing{
			{ID: "1", Name: "adeyemi", Title: "Adeyemi", Kind: KindBankAccount},
			{ID: "2", Name: "ade-gtb", Title: "Adeyemi GTB", Kind: KindBankAccount},
			{ID: "3", Name: "mum", Title: "Mum", Kind: KindPerson},
			{ID: "4", Name: "mum-house", Title: "Mum home", Kind: KindPlace},
			{ID: "5", Name: "home", Title: "Home", Kind: KindPlace},
		})
		if len(got) != 2 {
			t.Fatalf("%v", ids(got))
		}
		if got[0].Name != "adeyemi" || got[0].Holder != "1" || got[0].Title != "Adeyemi" || got[0].Key != "1,2" {
			t.Errorf("%+v", got[0])
		}
		if got[1].Name != "mum" || got[1].Holder != "3" || !slices.Equal(got[1].Things, []string{"3", "4"}) {
			t.Errorf("%+v", got[1])
		}
	})
	t.Run("different people with one first name", func(t *testing.T) {
		got := Suggest([]Thing{
			{ID: "1", Name: "adeyemi-bello", Title: "Adeyemi Bello", Kind: KindBankAccount},
			{ID: "2", Name: "adeyemi-okafor", Title: "Adeyemi Okafor", Kind: KindBankAccount},
			{ID: "3", Name: "adeyemi", Title: "Adeyemi", Kind: KindPerson},
		})
		if len(got) != 0 {
			t.Errorf("offered: %v", ids(got))
		}
	})
	t.Run("one word joins the only longer one", func(t *testing.T) {
		got := Suggest([]Thing{
			{ID: "1", Name: "adeyemi-bello", Title: "Adeyemi Bello GTB", Kind: KindBankAccount},
			{ID: "3", Name: "adeyemi", Title: "Adeyemi", Kind: KindPerson},
		})
		if len(got) != 1 || got[0].Name != "adeyemi" || got[0].Holder != "3" {
			t.Errorf("%v", ids(got))
		}
	})
	t.Run("relationship words make different people", func(t *testing.T) {
		for _, pair := range [][2]string{{"Chidi", "Chidi's wife"}, {"Tunde", "Tunde driver"}, {"Mama", "Mama Chi"}, {"Bello", "Mr. & Mrs. Bello"}, {"Chi", "Mama Chi"}, {"Baba", "Baba Tunde GTB"}} {
			got := Suggest([]Thing{
				{ID: "1", Name: "a", Title: pair[0], Kind: KindBankAccount},
				{ID: "2", Name: "b", Title: pair[1], Kind: KindPerson},
			})
			if len(got) != 0 {
				t.Errorf("%q and %q offered: %v", pair[0], pair[1], ids(got))
			}
		}
		// The same relation twice is one person.
		got := Suggest([]Thing{
			{ID: "1", Name: "chidi-wife", Title: "Chidi's wife", Kind: KindPerson},
			{ID: "2", Name: "cw-gtb", Title: "Chidi's wife GTB", Kind: KindBankAccount},
			{ID: "3", Name: "chidi", Title: "Chidi", Kind: KindBankAccount},
		})
		if len(got) != 1 || got[0].Name != "chidi-wife" || !slices.Equal(got[0].Things, []string{"1", "2"}) {
			t.Errorf("%v", ids(got))
		}
	})
	t.Run("a longer name joins the only one it starts", func(t *testing.T) {
		got := Suggest([]Thing{
			{ID: "1", Name: "ab", Title: "Adeyemi Bello", Kind: KindPerson},
			{ID: "2", Name: "abj", Title: "Adeyemi Bello John GTB", Kind: KindBankAccount},
			{ID: "3", Name: "adeyemi", Title: "Adeyemi", Kind: KindPlace},
		})
		if len(got) != 1 || len(got[0].Things) != 3 {
			t.Errorf("%v", ids(got))
		}
		got = Suggest([]Thing{
			{ID: "1", Name: "ab", Title: "Adeyemi Bello", Kind: KindPerson},
			{ID: "2", Name: "abj", Title: "Adeyemi Bello John GTB", Kind: KindBankAccount},
			{ID: "3", Name: "abk", Title: "Adeyemi Bello Kola", Kind: KindBankAccount},
		})
		if len(got) != 0 {
			t.Errorf("two longer ones, offered: %v", ids(got))
		}
	})
	t.Run("into a Smarto", func(t *testing.T) {
		got := Suggest([]Thing{
			{ID: "s", Name: "adeyemi", Title: "Adeyemi", Kind: KindSmart, PartKinds: []string{KindBankAccount}},
			{ID: "1", Name: "adeyemi-gtb", Title: "Adeyemi", Kind: KindBankAccount, PartOf: true},
			{ID: "2", Name: "adeyemi-opay", Title: "Adeyemi Opay", Kind: KindBankAccount},
		})
		if len(got) != 1 || got[0].Into != "s" || !slices.Equal(got[0].Things, []string{"2"}) || got[0].Key != "2,s" {
			t.Errorf("%+v", got)
		}
	})
	t.Run("two Smartos, a part, another kind", func(t *testing.T) {
		got := Suggest([]Thing{
			{ID: "s", Name: "adeyemi", Title: "Adeyemi", Kind: KindSmart},
			{ID: "t", Name: "adeyemi-2", Title: "Adeyemi", Kind: KindSmart},
			{ID: "1", Name: "adeyemi-opay", Title: "Adeyemi Opay", Kind: KindBankAccount},
			{ID: "2", Name: "bola", Title: "Bola", Kind: KindBankAccount, PartOf: true},
			{ID: "3", Name: "bola-car", Title: "Bola car", Kind: KindCustom},
			{ID: "4", Name: "bola-gtb", Title: "Bola GTB", Kind: KindBankAccount},
		})
		if len(got) != 0 {
			t.Errorf("offered: %v", ids(got))
		}
	})
	t.Run("limits", func(t *testing.T) {
		th := []Thing{{ID: "s", Name: "ade", Title: "Ade", Kind: KindSmart, PartKinds: []string{KindBankAccount, KindBankAccount, KindBankAccount, KindBankAccount, KindBankAccount}}}
		th = append(th, Thing{ID: "1", Name: "ade-x", Title: "Ade Kuda", Kind: KindBankAccount}, Thing{ID: "2", Name: "ade-home", Title: "Ade home", Kind: KindPlace})
		got := Suggest(th)
		if len(got) != 1 || !slices.Equal(got[0].Things, []string{"2"}) {
			t.Errorf("%+v", got)
		}
	})
	t.Run("the name taken by another", func(t *testing.T) {
		got := Suggest([]Thing{
			{ID: "1", Name: "tolu-gtb", Title: "Tolu GTB", Kind: KindBankAccount},
			{ID: "2", Name: "tolu-opay", Title: "Tolu Opay", Kind: KindBankAccount},
			{ID: "3", Name: "tolu", Title: "Tolu's recipe", Kind: KindCustom},
		})
		if len(got) != 0 {
			t.Errorf("offered: %v", ids(got))
		}
	})
}

func TestSamePerson(t *testing.T) {
	for _, c := range []struct {
		saved, paid string
		want        bool
	}{
		{"adeyemi", "ADEYEMI BELLO", true},
		{"adeyemi bello", "BELLO ADEYEMI JOHN", true},
		{"adeyemi bello", "ADEYEMI OKAFOR", false},
		{"mum", "FOLAKE ADEBAYO", false},
		{"mama", "MAMA CHI KITCHEN", false},    // a relation word alone
		{"chi", "MAMA CHI KITCHEN", false},     // one word, not first or last
		{"john", "JOHN OKAFOR", true},          // one word, the first
		{"okafor", "JOHN OKAFOR", true},        // or the last
		{"chidi ~wife", "CHIDI OKAFOR", false}, // about someone related
		{"", "ADEYEMI", false},
	} {
		if got := SamePerson(strings.Fields(c.saved), c.paid); got != c.want {
			t.Errorf("%q / %q: %v", c.saved, c.paid, got)
		}
	}
}

func TestSharesWord(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"Bola", "ADA OBI STORES", false},
		{"Ádé Bello", "BELLO JOHN ADEYEMI", true},
		{"Bayo (rice)", "BAYO RICE MILLS", true},
		{"Mum", "FUNKE ADEYEMI", false},
		{"", "FUNKE ADEYEMI", true},
		{"M", "FUNKE ADEYEMI", true},
	} {
		if got := SharesWord(c.a, c.b); got != c.want {
			t.Errorf("SharesWord(%q, %q) = %v", c.a, c.b, got)
		}
	}
}
