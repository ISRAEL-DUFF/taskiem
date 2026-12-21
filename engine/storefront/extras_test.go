package storefront

import "testing"

// Extras that take several or none (shopping plan P7): read from the
// cell, chosen up to their most, each once, and priced again from the
// table; a group of one still takes one.
func TestExtras(t *testing.T) {
	opts := ParseOptions(`[{"name": "Size", "choices": ["Regular", {"name": "Large", "price": 500}]},
		{"name": "Extras", "any": true, "most": 2, "choices": [{"name": "Plantain", "price": 300}, {"name": "Egg", "price": 200}, {"name": "Chicken", "price": 1000}]},
		{"name": "Sauce", "any": true, "most": 9, "choices": ["Pepper", "Mild"]}]`)
	if len(opts) != 3 || opts[0].Any || !opts[1].Any || opts[1].Limit() != 2 || opts[2].Most != 0 || opts[2].Limit() != 2 {
		t.Fatalf("read: %+v", opts)
	}
	k := int64(150000)
	it := Item{ID: "1", Name: "Jollof rice", PriceKobo: &k, Available: true, Options: opts}
	lines, add, ok := it.ChooseAll([][]int{{1}, {0, 1}, nil})
	if !ok || add != 50000+30000+20000 || len(lines) != 3 || lines[1].Choice != "Plantain" || lines[2].Choice != "Egg" {
		t.Fatalf("chosen: %+v %d %v", lines, add, ok)
	}
	// None of the extras: the size alone, its first when not given.
	if lines, add, ok := it.ChooseAll(nil); !ok || add != 0 || len(lines) != 1 || lines[0].Choice != "Regular" {
		t.Fatalf("none: %+v %d %v", lines, add, ok)
	}
	for _, bad := range [][][]int{{{0}, {0, 1, 2}}, {{0}, {1, 1}}, {{0, 1}}, {{0}, {5}}} {
		if _, _, ok := it.ChooseAll(bad); ok {
			t.Errorf("taken: %v", bad)
		}
	}
	if add, ok := it.rechoose(lines); !ok || add != 100000 {
		t.Fatalf("again: %d %v", add, ok)
	}
	lines, _, _ = it.ChooseAll([][]int{{0}, {0, 2}, {1}})
	if add, ok := it.rechoose(lines); !ok || add != 30000+100000 {
		t.Fatalf("again with extras: %d %v", add, ok)
	}
	// The business allows one extra now: the line no longer reads.
	it.Options[1].Most = 1
	if _, ok := it.rechoose(lines); ok {
		t.Fatal("more extras than it takes now")
	}
	if s := Summary([]Line{{Name: "Jollof rice", Quantity: 2, Options: lines, Note: "no pepper"}}); s != "2 × Jollof rice (Regular, Plantain, Chicken, Mild) (note: no pepper)" {
		t.Fatalf("summary: %q", s)
	}
}

// P7 review fixes: a group's name typed twice in the table is told apart,
// so a line is priced again into its own group; a choice typed twice in a
// group is taken once; the item form refuses both, and a most below one
// or without "any".
func TestExtrasNamesApart(t *testing.T) {
	opts := ParseOptions(`[{"name": "Size", "choices": ["Small", "Large", "large"]}, {"name": "size", "choices": ["Cup", "Cone"]}]`)
	if len(opts) != 2 || opts[1].Name != "size 2" || len(opts[0].Choices) != 2 {
		t.Fatalf("read: %+v", opts)
	}
	it := Item{ID: "1", Name: "Ice cream", Available: true, Options: opts}
	lines, _, ok := it.ChooseAll([][]int{{1}, {1}})
	if !ok {
		t.Fatal("chosen")
	}
	if _, ok := it.rechoose(lines); !ok {
		t.Fatalf("priced again: %+v", lines)
	}
	if w := (Line{Name: "Ice cream", Options: lines, Note: "no nuts"}).LineWords(); w != "Ice cream (Large, Cone) (note: no nuts)" {
		t.Fatalf("words: %q", w)
	}
	for _, bad := range [][]ItemOption{
		{{Name: "Size", Choices: []OptionChoice{{Name: "S"}}}, {Name: "size", Choices: []OptionChoice{{Name: "M"}}}},
		{{Name: "Extras", Any: true, Most: -1, Choices: []OptionChoice{{Name: "Egg"}, {Name: "Plantain"}}}},
		{{Name: "Size", Most: 1, Choices: []OptionChoice{{Name: "S"}, {Name: "M"}}}},
	} {
		if _, err := OptionsCell(bad); err == nil {
			t.Errorf("taken: %+v", bad)
		}
	}
}
