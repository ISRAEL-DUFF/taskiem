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
		{"", "ADEYEMI", false},
	} {
		if got := SamePerson(strings.Fields(c.saved), c.paid); got != c.want {
			t.Errorf("%q / %q: %v", c.saved, c.paid, got)
		}
	}
}
