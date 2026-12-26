package invoicing

import "testing"

// The name scores (docs/spec/app-finishing-touches.md, item 2): the one
// customer found whether typed in full, started, shortened, lengthened, in
// another order or with a small typo; and nothing for a name that differs.
func TestNameScore(t *testing.T) {
	for _, c := range []struct {
		typed, name string
		want        int
	}{
		{"Xenos", "xenos", scoreExact},
		{"  XENOS  ", "Xenos", scoreExact},
		{"xen", "Xenos cloud technologies", scoreStarts},
		{"cloud xenos", "Xenos cloud technologies", scoreWords},
		{"xenos tech", "Xenos cloud technologies", scoreWords},
		{"Xenos cloud technologies", "Xenos", scoreShorter},
		{"Xenos Cloud Tech", "Xenos", scoreShorter},
		{"technologies", "Xenos cloud technologies", scoreWords},
		{"oud tech", "Xenos cloud technologies", scoreHolds},
		{"ispnd", "ispend", scoreTypos},
		{"Sulaiman", "Suleiman", scoreTypos},
		{"vedhub phones", "Vedhub smart phones and accessories", scoreWords},
		{"vedhb fones", "Vedhub smart phones and accessories", scoreSomeWords}, // "fones" is two letters off: still offered
		{"Xenos Cloud Tecnology", "Xenos cloud technologies", scoreTypos},
		{"xenos bakery", "Xenos cloud technologies", scoreSomeWords},
		{"ada", "Bola", 0},
		{"ab", "Ada", 0},
		{"", "Ada", 0},
		{"chidi", "Xenos cloud technologies", 0},
	} {
		if got := NameScore(c.typed, c.name); got != c.want {
			t.Errorf("NameScore(%q, %q) = %d, want %d", c.typed, c.name, got, c.want)
		}
	}
}

// Two customers suggested as one by name (a shorter form, a start, the
// same), phone or email; a short name alone ("Ada", "Ada Obi") and names
// that differ are not.
func TestSuggestMerges(t *testing.T) {
	d := func(id, name, phone, email string) Debtor {
		return Debtor{CustomerID: id, Name: name, Phone: phone, Email: email}
	}
	list := []Debtor{
		d("a", "Suleiman", "", ""),
		d("b", "Xenos", "", ""),
		d("c", "Xenos cloud technologies", "+2348030000001", ""),
		d("d", "Ada", "", ""),
		d("e", "Ada Obi", "", ""),
		d("f", "Bola", "+2348030000001", ""),
		d("g", "ispend", "", "pay@ispend.test"),
		d("h", "iSpend Ltd", "", "PAY@ispend.test"),
	}
	got := SuggestMerges(list)
	want := []struct{ a, b, why string }{{"b", "c", "name"}, {"c", "f", "phone"}, {"g", "h", "email"}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, w := range want {
		if got[i].A.CustomerID != w.a || got[i].B.CustomerID != w.b || got[i].Why != w.why {
			t.Errorf("%d: %s+%s (%s), want %s+%s (%s)", i, got[i].A.CustomerID, got[i].B.CustomerID, got[i].Why, w.a, w.b, w.why)
		}
	}
}

// Students and linked businesses are who their keys say: never suggested,
// as a merge would refuse them.
func TestSuggestMergesNotKeys(t *testing.T) {
	list := []Debtor{
		{CustomerID: "key:student:1", Name: "Ada Obi"},
		{CustomerID: "key:student:2", Name: "Ada Obi Jr"},
		{CustomerID: "key:link:3", Name: "Bola Stores"},
		{CustomerID: "key:book:4", Name: "Bola Stores Ltd"},
	}
	if got := SuggestMerges(list); len(got) != 0 {
		t.Errorf("suggested: %+v", got)
	}
}
